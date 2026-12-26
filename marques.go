package main

// Socle commun aux lumières animées en direct : WLED, LIFX, Nanoleaf, Yeelight, WiZ et IKEA. Comme une Govee, elles ne gardent
// pas l'effet : Lumignon calcule chaque image et l'envoie. Chaque marque ne décrit que son protocole.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// lampe est le protocole d'une marque.
type lampe interface {
	// etat dit si la lampe est allumée et comment ses LED sont placées. Lumiere vaut 0 quand Lumignon la tient lui-même.
	etat() (etatLampe, error)
	allumer(on bool) error
	lumiere(v int) error
	// fixe affiche une couleur que la lampe garde seule ; errFlux si elle ne sait pas le faire.
	fixe(c [3]byte, kelvin int) error
	// ouvrir prépare l'animation. montrer affiche une image, une couleur par LED ou par zone.
	ouvrir() (f flux, err error)
}

type flux struct {
	cadence int
	montrer func([]px)
	fermer  func()
}

type etatLampe struct {
	Allume  bool
	Lumiere int
	Repris  bool // une autre application affiche autre chose
	Zones   zones
}

type fluxSeul struct{}

func (fluxSeul) Error() string { return "" }

// errFlux n'est jamais montrée : la couleur passe alors par le flux.
var errFlux error = fluxSeul{}

// fabriques : les marques qui passent par ce socle.
var fabriques = map[string]func(*directe) lampe{
	"wled":     func(d *directe) lampe { return &wled{d: d} },
	"lifx":     func(d *directe) lampe { return &lifx{d: d} },
	"nanoleaf": func(d *directe) lampe { return &nanoleaf{d: d} },
	"yeelight": func(d *directe) lampe { return &yeelight{d: d} },
	"wiz":      func(d *directe) lampe { return &wiz{d: d} },
	"ikea":     func(d *directe) lampe { return &ikea{d: d} },
}

// directe anime une lampe.
type directe struct {
	lampe  lampe
	direct direct

	id          string
	teinte, lum atomic.Int32 // réglages de l'appareil, suivis en direct

	mu      sync.Mutex
	ip, cle string
	zones   zones
}

func (d *directe) adresse() string { d.mu.Lock(); defer d.mu.Unlock(); return d.ip }

func (d *directe) jeton() string { d.mu.Lock(); defer d.mu.Unlock(); return d.cle }

func nouvelleDirecte(a *Appareil) *directe {
	d := &directe{id: a.ID, ip: a.IP, cle: a.Cle}
	d.teinte.Store(int32(a.Teinte))
	d.lum.Store(int32(max(1, a.Lumiere)))
	d.lampe = fabriques[a.Marque](d)
	return d
}

func (d *directe) joue() bool {
	return !d.direct.libre()
}

func (d *directe) regler(v int) error {
	d.lum.Store(int32(v))
	return d.lampe.lumiere(v)
}

// rejoindre lit l'état de la lampe. a.op est tenu.
func (d *directe) rejoindre(a *Appareil) {
	var ip, cle string
	a.maj(func() { ip, cle = a.IP, a.Cle })
	d.mu.Lock()
	d.ip, d.cle = ip, cle
	d.mu.Unlock()
	s, err := d.lampe.etat()
	if err == nil {
		d.mu.Lock()
		d.zones = s.Zones
		d.mu.Unlock()
	}
	a.maj(func() {
		if a.EnLigne = err == nil; err != nil {
			return
		}
		a.Erreur = ""
		if a.Allume = s.Allume; s.Lumiere > 0 {
			a.Lumiere = s.Lumiere
			d.lum.Store(int32(s.Lumiere))
		}
		if a.LEDs = s.Zones.n; a.LEDs < 2 {
			a.LEDs = 0 // une seule couleur à la fois : rien à compter
		}
	})
}

func (d *directe) preparer(a *Appareil, p piste) (func() error, error) {
	s, err := d.lampe.etat()
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	d.zones = s.Zones
	z := s.Zones
	d.mu.Unlock()
	if _, lente := d.lampe.(*ikea); lente && p.musique {
		return nil, errors.New("Les lampes IKEA changent trop lentement pour suivre la musique.")
	}
	if !s.Allume {
		if err := d.lampe.allumer(true); err != nil {
			return nil, err
		}
	}
	if p.couleur != "" {
		k := kelvins(p.couleur)
		c := lireCouleur(p.couleur)
		if k > 0 {
			c = octets(blanc(k))
		}
		return func() error {
			d.direct.arreter()
			return d.poserCouleur(a, z, c, k)
		}, nil
	}
	if p.musique {
		return func() error { return d.lancerMusique(a, z, p.source) }, nil
	}
	return func() error {
		return d.lancer(a, func(f flux, stop chan struct{}) bool { return d.animer(a, p, z, f, stop) })
	}, nil
}

// poserCouleur affiche une couleur unie, par le flux si la lampe ne sait pas la garder.
func (d *directe) poserCouleur(a *Appareil, z zones, c [3]byte, k int) error {
	if err := d.lampe.fixe(c, k); err != errFlux {
		return err
	}
	q := px{float64(c[0]), float64(c[1]), float64(c[2])}
	return d.lancer(a, func(f flux, stop chan struct{}) bool {
		return d.tenir(vide(max(1, z.n), q), f, stop)
	})
}

// lancer ouvre le flux puis anime. jouer renvoie faux si la lampe a été éteinte ou reprise ailleurs.
func (d *directe) lancer(a *Appareil, jouer func(flux, chan struct{}) bool) error {
	d.direct.arreter()
	f, err := d.lampe.ouvrir()
	if err != nil {
		return err
	}
	d.direct.demarrer(func(stop chan struct{}) {
		defer f.fermer()
		if !jouer(f, stop) {
			a.maj(func() { a.Joue, a.Allume = Contenu{}, false })
		}
	})
	return nil
}

func (d *directe) teindre(q px) px { return teinter(q, float64(d.teinte.Load())/100) }

// tenir affiche une image immobile : une lampe en flux revient à son propre effet dès que le flux s'arrête.
func (d *directe) tenir(p []px, f flux, stop chan struct{}) bool {
	tic, garde := time.NewTicker(500*time.Millisecond), d.garde()
	defer tic.Stop()
	for {
		q := slices.Clone(p)
		for i := range q {
			q[i] = d.teindre(q[i])
		}
		f.montrer(q)
		select {
		case <-stop:
			return true
		case <-tic.C:
		}
		if !garde() {
			return false
		}
	}
}

func (d *directe) animer(a *Appareil, p piste, z zones, f flux, stop chan struct{}) bool {
	garde := d.garde()
	var inverser, miroir bool
	var genre string
	a.maj(func() { inverser, miroir, genre = a.Inverser, a.Miroir, a.Genre })
	return derouler(a, p, p.texte, f.cadence, stop, func(e *effet) (forme, func([]px, float64) bool) {
		if z.n < 2 {
			fo := formeUnie(e, inverser)
			gain := gainUni(e, fo, p.texte, f.cadence)
			return fo, func(pix []px, sat float64) bool {
				f.montrer([]px{d.teindre(saturer(mul(moyenneGovee(pix), gain), sat))})
				return garde()
			}
		}
		fo, index := z.forme(genre, inverser, miroir)
		groupe := 1
		if genre == "guirlande" && len(fo.leds) <= 60 {
			fo, groupe = formeSegments(e, len(fo.leds), inverser)
		}
		return fo, func(pix []px, sat float64) bool {
			pix = regrouper(pix, groupe)
			img := make([]px, z.n)
			for i, k := range index {
				img[i] = d.teindre(saturer(pix[k], sat))
			}
			f.montrer(img)
			return garde()
		}
	})
}

func (d *directe) lancerMusique(a *Appareil, z zones, source string) error {
	if err := ouvrirSource(source); err != nil {
		return err
	}
	var inverser, miroir bool
	var genre string
	a.maj(func() { inverser, miroir, genre = a.Inverser, a.Miroir, a.Genre })
	var fo forme
	var index []int
	if z.n < 2 {
		genre, fo = "guirlande", formePoints(false)
	} else {
		fo, index = z.forme(genre, inverser, miroir)
	}
	garde := d.garde()
	err := d.lancer(a, func(f flux, stop chan struct{}) bool {
		defer fermerSource(source)
		present := true
		if suivreMusique(source, genre, fo, f.cadence, stop, func(p []px) bool {
			if z.n < 2 {
				f.montrer([]px{d.teindre(mul(moyenneGovee(p), 1.8))})
			} else {
				img := make([]px, z.n)
				for i, k := range index {
					img[i] = d.teindre(p[k])
				}
				f.montrer(img)
			}
			present = garde()
			return present
		}) && present { // plus de son : l'effet d'avant revient
			go finirMusique(a)
		}
		return present
	})
	if err != nil {
		fermerSource(source)
	}
	return err
}

// delaiGarde sépare deux vérifications ; raccourci dans les tests.
var delaiGarde = 5 * time.Second

// garde vérifie de temps en temps, sans retarder les images, que personne n'a éteint ou repris la lampe.
func (d *directe) garde() func() bool {
	var perdu, occupe atomic.Bool
	dernier := time.Now()
	return func() bool {
		if time.Since(dernier) >= delaiGarde && occupe.CompareAndSwap(false, true) {
			dernier = time.Now()
			go func() {
				defer occupe.Store(false)
				if s, err := d.lampe.etat(); err == nil && (!s.Allume || s.Repris) {
					perdu.Store(true)
				}
			}()
		}
		return !perdu.Load()
	}
}

// --- Disposition des LED ---

// zones décrit les couleurs qu'une lampe sait afficher à la fois.
type zones struct {
	n    int     // 0 ou 1 : une seule couleur
	pos  []coord // positions réelles, y vers le haut ; vide : les zones se suivent sur un fil
	pas  float64 // écart entre deux voisines
	rang bool    // panneaux posés librement : sur une guirlande, ils se suivent de gauche à droite
}

// Au-delà, une image coûterait trop cher à calculer : plusieurs LED partagent alors un point.
const pointsMax = 1600

func bornes(l []coord) (x0, x1, y0, y1 float64) {
	x0, x1, y0, y1 = l[0].X, l[0].X, l[0].Y, l[0].Y
	for _, c := range l {
		x0, x1, y0, y1 = min(x0, c.X), max(x1, c.X), min(y0, c.Y), max(y1, c.Y)
	}
	return
}

// forme donne les points à calculer, et pour chaque LED de la lampe le point qui la colore.
func (z zones) forme(genre string, inverser, miroir bool) (forme, []int) {
	index := make([]int, z.n)
	if !coordsSaines(z.pos) {
		z.pos = nil
	}
	if len(z.pos) == 0 {
		n := min(z.n, pointsMax)
		for i := range index {
			index[i] = i * n / z.n
		}
		return nouvelleForme(genre, make([]coord, n), "linear", inverser, miroir), index
	}
	x0, x1, y0, y1 := bornes(z.pos)
	pas := z.pas
	for max(x1-x0, y1-y0)/pas > 2*pointsMax { // éléments très écartés : une grille trop fine coûterait trop cher
		pas *= 2
	}
	if genre == "guirlande" {
		large := x1-x0 >= y1-y0
		le := func(c coord) float64 { // du bas vers le haut pour une lampe haute
			if large {
				return c.X - x0
			}
			return c.Y - y0
		}
		n := z.n
		if z.rang {
			ordre := make([]int, z.n)
			for i := range ordre {
				ordre[i] = i
			}
			sort.SliceStable(ordre, func(a, b int) bool { return le(z.pos[ordre[a]]) < le(z.pos[ordre[b]]) })
			for k, i := range ordre {
				index[i] = k
			}
		} else {
			n = int(math.Round(max(x1-x0, y1-y0)/pas)) + 1
			for i, c := range z.pos {
				index[i] = min(n-1, int(math.Round(le(c)/pas)))
			}
		}
		return nouvelleForme("guirlande", make([]coord, n), "linear", inverser, miroir), index
	}
	// Rideau ou sapin : une grille aux proportions réelles, réduite si elle est trop fine.
	for g := ((x1-x0)/pas + 1) * ((y1-y0)/pas + 1); g > pointsMax && z.n > pointsMax || g > 25*pointsMax; g = ((x1-x0)/pas + 1) * ((y1-y0)/pas + 1) {
		pas *= 2
	}
	C, R := max(2, int(math.Round((x1-x0)/pas))+1), max(2, int(math.Round((y1-y0)/pas))+1)
	l, h := max(x1-x0, pas), max(y1-y0, pas)
	petit := min(l, h)
	f := forme{genre: genre, C: C, R: R, kx: l / petit, ky: h / petit, enr: false}
	vus := map[[2]int]int{}
	for i, p := range z.pos {
		x, y := (p.X-x0)/l, (p.Y-y0)/h
		if x1 == x0 {
			x = 0.5
		}
		if y1 == y0 {
			y = 0.5
		}
		c, r := min(C-1, int(math.Round(x*float64(C-1)))), min(R-1, int(math.Round((1-y)*float64(R-1))))
		if pas != z.pas {
			if k, ok := vus[[2]int{c, r}]; ok {
				index[i] = k
				continue
			}
			vus[[2]int{c, r}] = len(f.leds)
		}
		if inverser {
			y, r = 1-y, R-1-r
		}
		if miroir && genre == "rideau" {
			x, c = 1-x, C-1-c
		}
		index[i] = len(f.leds)
		f.leds = append(f.leds, led{i: len(f.leds), h: y, a: x, c: c, r: r, x: (x - 0.5) * f.kx, y: (y - 0.5) * f.ky, cote: max(f.kx, f.ky)})
	}
	return f, index
}

// grilleLED : w colonnes de h LED, rangée par rangée depuis le coin en haut à gauche.
func grilleLED(w, h int) zones {
	z := zones{n: w * h, pas: 1}
	for i := range w * h {
		z.pos = append(z.pos, coord{X: float64(i % w), Y: float64(h - 1 - i/w)})
	}
	return z
}

// genreConseille : un panneau assez grand montre les effets du rideau.
func (z zones) genreConseille() string {
	if len(z.pos) > 0 && !z.rang {
		if x0, x1, y0, y1 := bornes(z.pos); x1-x0 >= 7 && y1-y0 >= 7 {
			return "rideau"
		}
	}
	return "guirlande"
}

// --- Couleurs ---

// teinteEclat sépare la couleur de sa force : octets de la couleur la plus vive, et force de 0 à 1.
func teinteEclat(q px) ([3]byte, float64) {
	q = couleurGovee(q)
	m := max(q[0], q[1], q[2])
	if m <= 0 {
		return [3]byte{255, 255, 255}, 0
	}
	return octets(mul(q, 255/m)), min(1, m/255)
}

// --- Réseau ---

type reponse struct {
	ip   string
	data []byte
}

// crier envoie un message sur le réseau et rassemble les réponses. groupe est une adresse multicast ; vide : diffusion
// générale. Les adresses connues et les autres réseaux sont interrogés un par un, car ces messages ne passent pas les routeurs.
func crier(port int, groupe string, msg []byte, ips, reseaux []string, attente time.Duration) []reponse {
	var dests []*net.UDPAddr
	for _, ip := range ips {
		dests = append(dests, &net.UDPAddr{IP: net.ParseIP(ip), Port: port})
	}
	for _, r := range reseaux {
		if p, err := lireReseau(r); err == nil {
			for _, ip := range adresses(p) {
				dests = append(dests, &net.UDPAddr{IP: net.ParseIP(ip), Port: port})
			}
		}
	}
	var out []reponse
	var m sync.Mutex
	var wg sync.WaitGroup
	un := func(local net.IP, dests []*net.UDPAddr) {
		defer wg.Done()
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: local})
		if err != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 4096)
		for range 2 { // l'UDP peut se perdre : deux envois
			for i, d := range dests {
				c.WriteToUDP(msg, d)
				if i%32 == 31 {
					time.Sleep(time.Millisecond)
				}
			}
			fin := time.Now().Add(attente / 2)
			c.SetReadDeadline(fin)
			for time.Now().Before(fin) {
				n, de, err := c.ReadFromUDP(buf)
				if err != nil {
					continue // sous Windows, une adresse absente peut faire échouer une lecture
				}
				m.Lock()
				if len(out) < 1000 { // un réseau hostile ne doit pas remplir la mémoire
					out = append(out, reponse{de.IP.String(), bytes.Clone(buf[:n])})
				}
				m.Unlock()
			}
		}
	}
	if len(dests) > 0 {
		wg.Add(1)
		go un(nil, dests)
	}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		ads, _ := i.Addrs()
		for _, ad := range ads {
			n, ok := ad.(*net.IPNet)
			if !ok || n.IP.To4() == nil {
				continue
			}
			dest := net.ParseIP(groupe)
			if groupe == "" {
				ip := n.IP.To4()
				dest = make(net.IP, 4)
				for k := range dest {
					dest[k] = ip[k] | ^n.Mask[len(n.Mask)-4+k]
				}
			}
			wg.Add(1)
			go un(n.IP, []*net.UDPAddr{{IP: dest, Port: port}})
		}
	}
	wg.Wait()
	return out
}

// demander envoie un message à une adresse et attend la réponse que lire accepte ; trois essais.
func demander(ip string, port int, msg []byte, lire func([]byte) bool) bool {
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(ip), Port: port})
	if err != nil {
		return false
	}
	defer c.Close()
	buf := make([]byte, 4096)
	for range 3 {
		c.Write(msg)
		fin := time.Now().Add(delaiReponse)
		c.SetReadDeadline(fin)
		for time.Now().Before(fin) {
			n, err := c.Read(buf)
			if err != nil {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			if lire(buf[:n]) {
				return true
			}
		}
	}
	return false
}

var delaiReponse, delaiCherche = 700 * time.Millisecond, 2500 * time.Millisecond

var httpLampe = &http.Client{Timeout: 5 * time.Second, CheckRedirect: sansRedirection, Transport: transport}

// appelJSON parle à une lampe par HTTP. Le code vaut 0 quand elle ne répond pas.
func appelJSON(methode, url string, in, out any) (int, error) {
	var corps io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		corps = bytes.NewReader(b)
	}
	req, err := http.NewRequest(methode, url, corps)
	if err != nil {
		return 0, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := httpLampe.Do(req)
	if err != nil {
		return 0, errMuette
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return 0, errMuette
	}
	if res.StatusCode/100 != 2 {
		return res.StatusCode, errRefus
	}
	if out != nil && json.Unmarshal(b, out) != nil {
		return res.StatusCode, errRefus
	}
	return res.StatusCode, nil
}

var (
	errMuette = errors.New("La lampe ne répond pas.")
	errRefus  = errors.New("La lampe a refusé la commande.")
	errBlanc  = errors.New("Cette lampe ne fait que du blanc : Lumignon ne peut pas l'animer.")
)

// hoteSeul enlève le port d'une adresse : les tests en ajoutent un.
func hoteSeul(ip string) string {
	if h, _, err := net.SplitHostPort(ip); err == nil {
		return h
	}
	return ip
}

// aAssocier : lampes et boîtiers trouvés, qui attendent un appui sur leur bouton.
type aAssocier struct {
	Marque string `json:"marque"`
	IP     string `json:"ip"`
}

var (
	associerMu sync.Mutex
	attente    = map[string][]string{} // marque -> adresses
)

func poserAAssocier(marque string, ips []string) {
	associerMu.Lock()
	attente[marque] = ips[:min(len(ips), 20)]
	associerMu.Unlock()
}

func retirerAAssocier(marque, ip string) {
	associerMu.Lock()
	attente[marque] = slices.DeleteFunc(slices.Clone(attente[marque]), func(x string) bool { return x == ip })
	associerMu.Unlock()
}

func resteAAssocier() []aAssocier {
	associerMu.Lock()
	defer associerMu.Unlock()
	out := []aAssocier{}
	for _, m := range []string{"nanoleaf", "ikea"} {
		for _, ip := range attente[m] {
			out = append(out, aAssocier{m, ip})
		}
	}
	return out
}

// sonderMarque interroge une adresse saisie par l'utilisateur.
func sonderMarque(marque, ip string) (*Appareil, error) {
	switch marque {
	case "wled":
		if a := sonderWled(ip); a != nil {
			return a, nil
		}
		return nil, errors.New("Aucun contrôleur WLED ne répond à cette adresse.")
	case "lifx":
		return sonderLifx(ip)
	case "nanoleaf":
		return associerNanoleaf(ip)
	case "yeelight":
		return sonderYeelight(ip)
	}
	return sonderWiz(ip)
}

// chacun appelle f pour chaque adresse, en parallèle, et réunit les lampes trouvées.
func chacun(l []string, f func(string) *Appareil) (out []*Appareil) {
	var m sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 64)
	for _, ip := range l {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if a := f(ip); a != nil {
				m.Lock()
				out = append(out, a)
				m.Unlock()
			}
		}()
	}
	wg.Wait()
	return
}

// repondants : adresses locales, sans doublon, dont la réponse convient.
func repondants(l []reponse, ok func([]byte) bool) (out []string) {
	for _, r := range l {
		if adresseLocale(r.ip) && !slices.Contains(out, r.ip) && ok(r.data) {
			out = append(out, r.ip)
		}
	}
	return
}
