package main

// Musique : le son devient huit niveaux, des graves aux aigus, vingt fois par seconde. La fenêtre les
// envoie pour le micro et les fichiers ; le moteur les calcule lui-même pour le son du PC. Le son n'est
// jamais enregistré. Les guirlandes suivent en direct : une Twinkly par
// son mode temps réel (UDP 7777), une Govee comme pour les autres effets.

import (
	"encoding/base64"
	"encoding/binary"
	"math"
	"math/cmplx"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	cadenceMusique = 20
	finSilence     = 10 * time.Second // l'interface n'envoie plus rien : fenêtre fermée ou micro coupé
)

var portDirect = 7777

type niveaux [8]float64

// filSonore garde la dernière seconde de niveaux d'une source, pour pouvoir retarder les lumières.
type filSonore struct {
	mu    sync.Mutex
	suite []mesure
}

type mesure struct {
	n niveaux
	t time.Time
}

const retardMax = 1000 // ms

var (
	sonPage, sonPC filSonore    // envoyé par la fenêtre (micro, fichiers) ; joué par le PC
	retardSon      atomic.Int32 // ms : une enceinte Bluetooth joue en retard
)

func (e *filSonore) noter(n niveaux) {
	for i := range n {
		n[i] = max(0, min(1, n[i])) // un nombre invalide ne passe pas la lecture du JSON
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	for len(e.suite) > 0 && now.Sub(e.suite[0].t) > (retardMax+500)*time.Millisecond {
		e.suite = e.suite[1:]
	}
	e.suite = append(e.suite, mesure{n, now})
}

// lire donne les niveaux d'il y a `retard`, et l'heure de la dernière mesure reçue.
func (e *filSonore) lire(retard time.Duration) (n niveaux, recu time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := len(e.suite) - 1; i >= 0; i-- {
		if recu.IsZero() {
			recu = e.suite[i].t
		}
		if time.Since(e.suite[i].t) >= retard {
			return e.suite[i].n, recu
		}
	}
	return
}

// Sources d'un contenu « musique » : "" le micro, "fichiers" un dossier lu par la fenêtre, "pc" le son du PC.
func sourceMusique(id string) bool { return id == "" || id == "fichiers" || id == "pc" }

// Le son du PC n'est capté que tant qu'une guirlande le suit.
var capture struct {
	mu     sync.Mutex
	suivie int
	stop   chan struct{}
	fini   chan struct{}
}

// ouvrirSource démarre la capture si la source en a besoin. Chaque succès appelle un fermerSource.
func ouvrirSource(id string) error {
	if id != "pc" {
		return nil
	}
	capture.mu.Lock()
	defer capture.mu.Unlock()
	if capture.suivie == 0 {
		stop, fini, pret := make(chan struct{}), make(chan struct{}), make(chan error, 1)
		go func() { defer close(fini); capterPC(stop, pret) }()
		if err := <-pret; err != nil {
			<-fini
			return err
		}
		capture.stop, capture.fini = stop, fini
	}
	capture.suivie++
	return nil
}

func fermerSource(id string) {
	if id != "pc" {
		return
	}
	capture.mu.Lock()
	defer capture.mu.Unlock()
	if capture.suivie--; capture.suivie == 0 {
		close(capture.stop)
		<-capture.fini
	}
}

// --- Analyse du son du PC : mêmes calculs que ui/musique.js ---

const tailleFFT = 2048

type analyseur struct {
	taux  float64
	tampo [tailleFFT]float64 // derniers échantillons, le plus ancien d'abord
	lisse [tailleFFT / 2]float64
	haut  niveaux
}

func (a *analyseur) ajouter(ech []float64) {
	if len(ech) >= tailleFFT {
		copy(a.tampo[:], ech[len(ech)-tailleFFT:])
		return
	}
	copy(a.tampo[:], a.tampo[len(ech):])
	copy(a.tampo[tailleFFT-len(ech):], ech)
}

func (a *analyseur) mesurer() (n niveaux) {
	var x [tailleFFT]complex128
	for i, v := range a.tampo {
		p := 2 * math.Pi * float64(i) / tailleFFT
		x[i] = complex(v*(0.42-0.5*math.Cos(p)+0.08*math.Cos(2*p)), 0) // fenêtre de Blackman
	}
	fourier(x[:])
	for k := range a.lisse {
		a.lisse[k] = 0.3*a.lisse[k] + 0.7*cmplx.Abs(x[k])/tailleFFT
	}
	pas := a.taux / tailleFFT
	borne := func(i int) int { // de 50 Hz à 10 kHz
		return min(tailleFFT/2-1, max(1, int(math.Round(50*math.Pow(200, float64(i)/8)/pas))))
	}
	for i := range n {
		d := borne(i)
		f := max(borne(i+1), d+1)
		s := 0.0
		for k := d; k < f; k++ {
			s += max(0, min(255, (20*math.Log10(a.lisse[k]+1e-12)+100)/70*255))
		}
		s /= float64(f - d)
		a.haut[i] = max(60, s, a.haut[i]*0.998) // le volume du moment sert de référence
		n[i] = math.Pow(max(0, (s/a.haut[i]-0.35)/0.65), 1.5)
	}
	return
}

// melanger réunit les canaux d'un bloc de son (flottants 32 bits, ou entiers 16, 24 ou 32 bits).
func melanger(b []byte, canaux, bits int, flottant bool) []float64 {
	o := bits / 8
	ech := make([]float64, len(b)/(o*canaux))
	for i := range ech {
		for c := range canaux {
			x := b[(i*canaux+c)*o:]
			switch {
			case flottant:
				ech[i] += float64(math.Float32frombits(binary.LittleEndian.Uint32(x)))
			case bits == 16:
				ech[i] += float64(int16(binary.LittleEndian.Uint16(x))) / (1 << 15)
			case bits == 24:
				ech[i] += float64(int32(x[0])<<8|int32(x[1])<<16|int32(x[2])<<24) / (1 << 31)
			default:
				ech[i] += float64(int32(binary.LittleEndian.Uint32(x))) / (1 << 31)
			}
		}
		if ech[i] /= float64(canaux); math.IsNaN(ech[i]) || math.IsInf(ech[i], 0) {
			ech[i] = 0
		}
	}
	return ech
}

// fourier : transformée rapide sur place, longueur puissance de deux.
func fourier(x []complex128) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		b := n >> 1
		for ; j&b != 0; b >>= 1 {
			j ^= b
		}
		if j ^= b; i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for l := 2; l <= n; l <<= 1 {
		w := cmplx.Rect(1, -2*math.Pi/float64(l))
		for i := 0; i < n; i += l {
			t := complex(1, 0)
			for k := i; k < i+l/2; k++ {
				u, v := x[k], x[k+l/2]*t
				x[k], x[k+l/2] = u+v, u-v
				t *= w
			}
		}
	}
}

// dessinerMusique : égaliseur sur un rideau, hauteur qui suit les graves ailleurs. L'appelant lisse les
// niveaux : la lumière bat avec la musique, sans clignoter brutalement.
func dessinerMusique(genre string, f forme, n niveaux, t float64) []px {
	p := vide(len(f.leds), px{5, 4, 16, 0})
	graves, aigus := (n[0]+n[1])/2, (n[6]+n[7])/2
	for i, l := range f.leds {
		h, teinte, niveau := l.h, l.h*0.35+t/20, graves
		switch {
		case genre == "rideau" && f.C > 0:
			b := min(7, l.c*8/f.C)
			h, niveau, teinte = l.h, n[b], float64(b)/9+t/40
		case genre == "guirlande":
			h = math.Abs(l.h-0.5) * 2 // part du milieu
		}
		bord := max(0, min(1, (niveau*1.05-h)*10))
		c := hsvp(fract(teinte), 1, 1)
		ajoute(&p[i], c, 0.9*bord+0.12*(n[2]+n[3])/2)
		if hasard(l.i, int(t*6), 401) > 1-0.12*aigus {
			ajoute(&p[i], blancChaud, 0.6*aigus)
		}
	}
	return p
}

// suivreMusique dessine jusqu'à l'arrêt ; renvoie vrai si la musique s'est tue d'elle-même.
func suivreMusique(source, genre string, f forme, cadence int, stop chan struct{}, montrer func([]px) bool) bool {
	debut, e := time.Now(), &sonPage
	if source == "pc" {
		e = &sonPC
	}
	tic := time.NewTicker(time.Second / time.Duration(cadence))
	defer tic.Stop()
	var lisse niveaux
	doux := nouveauLissage(cadence, f.uni)
	monte, baisse := 1-math.Pow(0.5, 20/float64(cadence)), 1-math.Pow(0.88, 20/float64(cadence))
	for {
		select {
		case <-stop:
			return false
		case <-tic.C:
		}
		retard := time.Duration(retardSon.Load()) * time.Millisecond
		if source == "" { // le micro entend déjà l'enceinte
			retard = 0
		}
		n, recu := e.lire(retard)
		if recu.Before(debut) {
			recu = debut
		}
		if age := time.Since(recu); age > finSilence {
			return true
		} else if age > time.Second {
			n = niveaux{}
		}
		for i := range lisse {
			k := baisse
			if n[i] > lisse[i] {
				k = monte
			}
			lisse[i] += (n[i] - lisse[i]) * k
		}
		p := dessinerMusique(genre, f, lisse, time.Since(debut).Seconds())
		if modeDoux.Load() {
			p = doux.appliquer(p)
		}
		if !montrer(p) {
			return true
		}
	}
}

// finirMusique revient à l'effet d'avant quand la musique s'arrête seule.
func finirMusique(a *Appareil) {
	mu.Lock()
	encore, avant := a.Joue.Type == "musique" && a.Allume, a.Dernier.Type != ""
	mu.Unlock()
	switch {
	case !encore:
	case avant:
		jouer([]cible{{a: a, contenu: Contenu{Type: "reprendre"}, programme: true}}, false)
	default:
		a.eteindre()
	}
}

// --- Temps réel Twinkly ---

// direct : l'envoi d'images en cours, s'il y en a un.
type direct struct {
	mu   sync.Mutex
	stop chan struct{}
	fini chan struct{}
}

func (x *direct) arreter() {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.stop != nil {
		close(x.stop)
		<-x.fini
		x.stop = nil
	}
}

func (x *direct) demarrer(f func(stop chan struct{})) {
	x.arreter()
	x.mu.Lock()
	defer x.mu.Unlock()
	stop, fini := make(chan struct{}), make(chan struct{})
	x.stop, x.fini = stop, fini
	go func() { defer close(fini); defer rattraper(nil); f(stop) }()
}

// tramesDirect découpe une image en datagrammes de 900 octets au plus (format 3, firmware 2.4.14 ou plus récent).
func tramesDirect(jeton []byte, image []byte) (out [][]byte) {
	for k := 0; len(image) > 0; k++ {
		n := min(900, len(image))
		b := append(append([]byte{3}, jeton...), 0, 0, byte(k))
		out = append(out, append(b, image[:n]...))
		image = image[n:]
	}
	return
}

// lancerMusique passe la guirlande en temps réel. a.op est tenu.
func (d *twinkly) lancerMusique(a *Appareil, f forme, source string) error {
	if err := ouvrirSource(source); err != nil {
		return err
	}
	genre := a.Genre
	err := d.enDirect(a, func(stop chan struct{}, montrer func([]px) bool) {
		defer fermerSource(source)
		if suivreMusique(source, genre, f, cadenceMusique, stop, montrer) {
			go finirMusique(a)
		}
	})
	if err != nil {
		fermerSource(source)
	}
	return err
}

const cadenceDirect = 10 // images par seconde d'un compteur

// lancerDirect joue un effet qui suit l'horloge. a.op est tenu.
func (d *twinkly) lancerDirect(a *Appareil, p piste, f forme) error {
	return d.enDirect(a, func(stop chan struct{}, montrer func([]px) bool) {
		derouler(a, p, p.texte, cadenceDirect, stop, func(e *effet) (forme, func([]px, float64) bool) {
			return f, func(pix []px, sat float64) bool {
				for i := range pix {
					if e.recette != "" { // comme dans filmRegle
						pix[i] = versLED(pix[i])
					}
					pix[i] = saturer(pix[i], sat)
				}
				return montrer(pix)
			}
		})
	})
}

// enDirect ouvre le mode temps réel, puis confie à jouer de quoi montrer ses images. montrer renvoie faux quand la
// guirlande a été éteinte ou reprise ailleurs. a.op est tenu.
func (d *twinkly) enDirect(a *Appareil, jouer func(stop chan struct{}, montrer func([]px) bool)) error {
	if err := d.appel("POST", "led/mode", map[string]string{"mode": "rt"}, nil); err != nil {
		return err
	}
	jeton, err := base64.StdEncoding.DecodeString(d.jeton)
	if err != nil {
		return errSession
	}
	hote := d.ip
	if h, _, err := net.SplitHostPort(hote); err == nil {
		hote = h
	}
	conn, err := net.Dial("udp4", net.JoinHostPort(hote, strconv.Itoa(portDirect)))
	if err != nil {
		return errAbsente
	}
	rgbw := d.rgbw
	d.direct.demarrer(func(stop chan struct{}) {
		defer conn.Close()
		controle := time.Now()
		jouer(stop, func(p []px) bool {
			img := make([]byte, 0, len(p)*4)
			for _, q := range p {
				if rgbw {
					img = append(img, octet(q[3]), octet(q[0]), octet(q[1]), octet(q[2]))
				} else {
					c := rgb(q)
					img = append(img, c[0], c[1], c[2])
				}
			}
			for _, b := range tramesDirect(jeton, img) {
				conn.Write(b) // une image perdue ne se voit pas
			}
			if time.Since(controle) < 5*time.Second || !a.op.TryLock() {
				return true
			}
			defer a.op.Unlock()
			controle = time.Now()
			var m struct {
				Mode string `json:"mode"`
			}
			if d.appel("GET", "led/mode", nil, &m) != nil || m.Mode != "rt" { // éteinte ou reprise par une autre application
				a.maj(func() { a.Joue, a.Allume = Contenu{}, m.Mode != "off" && m.Mode != "" })
				return false
			}
			if j, err := base64.StdEncoding.DecodeString(d.jeton); err == nil {
				jeton = j // la session a pu être renouvelée
			}
			return true
		})
	})
	return nil
}

// --- Govee ---

func (g *govee) lancerMusique(a *Appareil, f forme, seg int, source string) error {
	g.arreter()
	if err := ouvrirSource(source); err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	stop, fini := make(chan struct{}), make(chan struct{})
	g.stop, g.fini = stop, fini
	go func() {
		defer close(fini)
		defer fermerSource(source)
		defer rattraper(nil)
		cadence := 5
		var peindre func([][3]byte)
		if seg > 0 {
			var fermer func()
			cadence, peindre, fermer = g.ouvrirSegments(a)
			defer fermer()
		}
		if suivreMusique(source, "guirlande", f, cadence, stop, func(p []px) bool {
			teinte := float64(g.teinte.Load()) / 100
			if seg > 0 {
				var c [][3]byte
				for _, q := range p {
					c = append(c, octetsGovee(couleurGovee(q), teinte))
				}
				peindre(c)
				return true
			}
			c := octetsGovee(mul(moyenneGovee(p), 1.8), teinte)
			g.image("colorwc", map[string]any{"color": map[string]int{"r": int(c[0]), "g": int(c[1]), "b": int(c[2])}, "colorTemInKelvin": 0})
			return true
		}) {
			go finirMusique(a)
		}
	}()
	return nil
}
