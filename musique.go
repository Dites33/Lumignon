package main

// Musique : l'interface écoute le micro et envoie huit niveaux, des graves aux aigus, vingt fois par
// seconde. Le son lui-même ne quitte jamais la page. Les guirlandes suivent en direct : une Twinkly par
// son mode temps réel (UDP 7777), une Govee comme pour les autres effets.

import (
	"encoding/base64"
	"math"
	"net"
	"strconv"
	"sync"
	"time"
)

const (
	cadenceMusique = 20
	finSilence     = 10 * time.Second // l'interface n'envoie plus rien : fenêtre fermée ou micro coupé
)

var portDirect = 7777

type niveaux [8]float64

var son struct {
	sync.Mutex
	n    niveaux
	recu time.Time
}

func noterSon(n niveaux) {
	for i := range n {
		n[i] = max(0, min(1, n[i])) // un nombre invalide ne passe pas la lecture du JSON
	}
	son.Lock()
	son.n, son.recu = n, time.Now()
	son.Unlock()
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
func suivreMusique(genre string, f forme, cadence int, stop chan struct{}, montrer func([]px) bool) bool {
	debut := time.Now()
	tic := time.NewTicker(time.Second / time.Duration(cadence))
	defer tic.Stop()
	var lisse niveaux
	monte, baisse := 1-math.Pow(0.5, 20/float64(cadence)), 1-math.Pow(0.88, 20/float64(cadence))
	for {
		select {
		case <-stop:
			return false
		case <-tic.C:
		}
		son.Lock()
		n, recu := son.n, son.recu
		son.Unlock()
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
		if !montrer(dessinerMusique(genre, f, lisse, time.Since(debut).Seconds())) {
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
	go func() { defer close(fini); f(stop) }()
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
func (d *twinkly) lancerMusique(a *Appareil, f forme) error {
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
	genre, rgbw := a.Genre, d.rgbw
	d.direct.demarrer(func(stop chan struct{}) {
		defer conn.Close()
		controle := time.Now()
		if suivreMusique(genre, f, cadenceMusique, stop, func(p []px) bool {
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
		}) {
			go finirMusique(a)
		}
	})
	return nil
}

// --- Govee ---

func (g *govee) lancerMusique(a *Appareil, f forme, seg int) {
	g.arreter()
	g.mu.Lock()
	defer g.mu.Unlock()
	stop, fini := make(chan struct{}), make(chan struct{})
	g.stop, g.fini = stop, fini
	go func() {
		defer close(fini)
		cadence := 10
		if seg < 1 {
			cadence = 5
		} else {
			g.envoyer("razer", map[string]string{"pt": trameSegments(0xB1, []byte{1})})
			defer g.envoyer("razer", map[string]string{"pt": trameSegments(0xB1, []byte{0})})
		}
		if suivreMusique("guirlande", f, cadence, stop, func(p []px) bool {
			teinte := float64(g.teinte.Load()) / 100
			if seg > 0 {
				data := []byte{1, byte(len(p))}
				for _, q := range p {
					c := octets(teinter(couleurGovee(q), teinte))
					data = append(data, c[:]...)
				}
				g.image("razer", map[string]string{"pt": trameSegments(0xB0, data)})
				return true
			}
			c := octets(teinter(mul(moyenneGovee(p), 1.8), teinte))
			g.image("colorwc", map[string]any{"color": map[string]int{"r": int(c[0]), "g": int(c[1]), "b": int(c[2])}, "colorTemInKelvin": 0})
			return true
		}) {
			go finirMusique(a)
		}
	}()
}
