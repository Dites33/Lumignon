package main

// Pilote Govee par l'API locale (UDP), à activer dans l'appli Govee Home : « Contrôle LAN ».
// Contrairement à Twinkly, la lampe ne garde pas l'effet : Lumignon l'anime en direct.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type govee struct {
	ip   string
	mu   sync.Mutex
	stop chan struct{}
	fini chan struct{}

	teinte atomic.Int32 // réglage de l'appareil, suivi en direct

	tour     sync.Mutex // espace les commandes
	derniere time.Time
}

// segmentsGovee : nombres vus sur de vraies lampes par le projet govee-lights-app (licence MIT, Saarthur R).
// Ils sont proposés, jamais appliqués seuls.
var segmentsGovee = map[string]int{"H16C0": 7, "H6056": 12, "H608B": 15, "H610A": 24, "H612B": 10, "H616D": 15, "H61D3": 7, "H7038": 30}

type etatGovee struct {
	Allume  bool
	Lumiere int
}

type msgGovee struct {
	Msg struct {
		Cmd  string `json:"cmd"`
		Data struct {
			IP      string `json:"ip"`
			Device  string `json:"device"`
			SKU     string `json:"sku"`
			OnOff   int    `json:"onOff"`
			Lumiere int    `json:"brightness"`
		} `json:"data"`
	} `json:"msg"`
}

// Les réponses arrivent toutes sur le port 4002 : une seule écoute pour toute l'application.
var (
	ecouteMu    sync.Mutex
	ecoute      *net.UDPConn
	abonnes     = map[chan recuGovee]bool{}
	erreurGovee string
	portsGovee  = [3]int{4001, 4002, 4003}
)

type recuGovee struct {
	de  string
	msg msgGovee
}

func ouvrirEcoute() error {
	ecouteMu.Lock()
	defer ecouteMu.Unlock()
	if ecoute != nil {
		return nil
	}
	c, err := net.ListenUDP("udp4", &net.UDPAddr{Port: portsGovee[1]})
	if err != nil {
		erreurGovee = "Le port 4002 est déjà pris, sans doute par Govee Desktop ou un autre programme : les lampes Govee restent invisibles tant qu'il est ouvert."
		return err
	}
	erreurGovee, ecoute = "", c
	go func() {
		buf := make([]byte, 4096)
		for {
			n, de, err := c.ReadFromUDP(buf)
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}
				continue
			}
			var m msgGovee
			if json.Unmarshal(buf[:n], &m) != nil {
				continue
			}
			ecouteMu.Lock()
			for ch := range abonnes {
				select {
				case ch <- recuGovee{de.IP.String(), m}:
				default:
				}
			}
			ecouteMu.Unlock()
		}
	}()
	return nil
}

func abonner() (chan recuGovee, func()) {
	ch := make(chan recuGovee, 64)
	ecouteMu.Lock()
	abonnes[ch] = true
	ecouteMu.Unlock()
	return ch, func() { ecouteMu.Lock(); delete(abonnes, ch); ecouteMu.Unlock() }
}

func trameGovee(cmd string, data any) []byte {
	b, _ := json.Marshal(map[string]any{"msg": map[string]any{"cmd": cmd, "data": data}})
	return b
}

func udp(ip string, port int, b []byte) error {
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(ip), Port: port})
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.Write(b)
	return err
}

// chercherGovee interroge le groupe multicast sur chaque carte réseau, et les adresses connues.
func chercherGovee(ips, reseaux []string, attente time.Duration) []*Appareil {
	if ouvrirEcoute() != nil {
		return nil
	}
	ch, fin := abonner()
	defer fin()
	scan := trameGovee("scan", map[string]string{"account_topic": "reserve"})
	groupe := &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: portsGovee[0]}
	var lointaines []string
	for _, r := range reseaux {
		if p, err := lireReseau(r); err == nil {
			lointaines = append(lointaines, adresses(p)...)
		}
	}
	envoyer := func() {
		ifs, _ := net.Interfaces()
		for _, i := range ifs {
			if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
				continue
			}
			ads, _ := i.Addrs()
			for _, ad := range ads {
				if n, ok := ad.(*net.IPNet); ok && n.IP.To4() != nil {
					if c, err := net.DialUDP("udp4", &net.UDPAddr{IP: n.IP}, groupe); err == nil {
						c.Write(scan)
						c.Close()
					}
				}
			}
		}
		for _, ip := range ips {
			udp(ip, portsGovee[0], scan)
		}
		// Le multicast ne traverse pas les routeurs : les autres réseaux sont interrogés adresse par adresse.
		for i, ip := range lointaines {
			udp(ip, portsGovee[0], scan)
			if i%32 == 31 {
				time.Sleep(time.Millisecond)
			}
		}
	}
	envoyer()
	vus := map[string]*Appareil{}
	fini := time.After(attente)
	encore := time.After(attente / 2) // l'UDP peut se perdre : deux envois
	for {
		select {
		case r := <-ch:
			d := r.msg.Msg.Data
			if r.msg.Msg.Cmd != "scan" || d.Device == "" || len(d.Device) > 64 || len(d.SKU) > 32 {
				continue
			}
			if !adresseLocale(d.IP) {
				d.IP = r.de
			}
			if !adresseLocale(d.IP) {
				continue
			}
			vus[d.Device] = &Appareil{ID: "gv-" + strings.ToLower(d.Device), Marque: "govee", IP: d.IP, Modele: d.SKU,
				NomUsine: "Govee " + d.SKU, Genre: "guirlande", Films: map[string]string{}}
		case <-encore:
			envoyer()
		case <-fini:
			var out []*Appareil
			for _, a := range vus {
				out = append(out, a)
			}
			return out
		}
	}
}

// ecartGovee : une lampe perd les commandes qui se suivent de trop près.
const ecartGovee = 120 * time.Millisecond

// envoyer espace les commandes ; les images d'une animation passent par « image ».
func (g *govee) envoyer(cmd string, data any) error {
	g.tour.Lock()
	defer g.tour.Unlock()
	if d := ecartGovee - time.Since(g.derniere); d > 0 {
		time.Sleep(d)
	}
	defer func() { g.derniere = time.Now() }()
	return g.image(cmd, data)
}

func (g *govee) image(cmd string, data any) error {
	if udp(g.ip, portsGovee[2], trameGovee(cmd, data)) != nil {
		return errors.New("La lampe Govee ne répond pas.")
	}
	return nil
}

// etat demande à la lampe où elle en est.
func (g *govee) etat() (etatGovee, bool) {
	if ouvrirEcoute() != nil {
		return etatGovee{}, false
	}
	ch, fin := abonner()
	defer fin()
	for essai := 0; essai < 3; essai++ {
		g.envoyer("devStatus", struct{}{})
		t := time.After(700 * time.Millisecond)
	attente:
		for {
			select {
			case r := <-ch:
				if r.msg.Msg.Cmd == "devStatus" && r.de == g.ip {
					return etatGovee{r.msg.Msg.Data.OnOff == 1, r.msg.Msg.Data.Lumiere}, true
				}
			case <-t:
				break attente
			}
		}
	}
	return etatGovee{}, false
}

// envoyerVerifie s'assure d'abord que la lampe est là : l'UDP ne signale pas les échecs.
func (g *govee) envoyerVerifie(cmd string, data any) error {
	if _, ok := g.etat(); !ok {
		if erreurGovee != "" {
			return errors.New(erreurGovee)
		}
		return errors.New("La lampe Govee ne répond pas. Vérifiez que « Contrôle LAN » est activé dans l'appli Govee Home.")
	}
	return g.envoyer(cmd, data)
}

func (g *govee) arreter() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.stop != nil {
		close(g.stop)
		<-g.fini
		g.stop = nil
	}
}

// trameSegments : protocole non officiel (celui de Razer Chroma), une couleur par segment.
func trameSegments(cmd byte, data []byte) string {
	b := append([]byte{0xBB, 0x00, byte(len(data)), cmd}, data...)
	var x byte
	for _, v := range b {
		x ^= v
	}
	return base64.StdEncoding.EncodeToString(append(b, x))
}

func (g *govee) preparer(a *Appareil, p piste) (func() error, error) {
	avant, _ := g.etat()
	if err := g.envoyerVerifie("turn", map[string]int{"value": 1}); err != nil {
		return nil, err
	}
	if k := kelvins(p.couleur); k > 0 { // la lampe a son propre réglage de blanc
		c := octets(blanc(k))
		return func() error {
			g.arreter()
			return g.envoyer("colorwc", map[string]any{"color": map[string]int{"r": int(c[0]), "g": int(c[1]), "b": int(c[2])}, "colorTemInKelvin": k})
		}, nil
	}
	if p.couleur != "" {
		u := lireCouleur(p.couleur)
		c := octetsGovee(px{float64(u[0]), float64(u[1]), float64(u[2])}, float64(a.Teinte)/100)
		return func() error {
			g.arreter()
			return g.envoyer("colorwc", map[string]any{"color": map[string]int{"r": int(c[0]), "g": int(c[1]), "b": int(c[2])}, "colorTemInKelvin": 0})
		}, nil
	}
	if !avant.Allume && a.Segments > 0 {
		time.Sleep(1500 * time.Millisecond) // le mode par segments est ignoré juste après l'allumage
	}
	g.teinte.Store(int32(a.Teinte))
	seg := a.Segments
	n := seg
	if n < 1 {
		n = 12 // calculé finement puis moyenné en une seule couleur
	}
	texte := p.texte
	f := nouvelleForme("guirlande", make([]coord, n), "linear", a.Inverser, false)
	if p.musique {
		return func() error { return g.lancerMusique(a, f, seg, p.source) }, nil
	}
	return func() error {
		g.arreter()
		g.mu.Lock()
		stop, fini := make(chan struct{}), make(chan struct{})
		g.stop, g.fini = stop, fini
		g.mu.Unlock()
		go func() {
			defer close(fini)
			g.animer(a, p, f, texte, seg, stop)
		}()
		return nil
	}, nil
}

func (g *govee) animer(a *Appareil, p piste, f forme, texte string, seg int, stop chan struct{}) {
	cadence := 10
	if seg < 1 {
		cadence = 4 // une couleur unie à la fois : inutile d'inonder la lampe
	}
	activer := func(on byte) { g.envoyer("razer", map[string]string{"pt": trameSegments(0xB1, []byte{on})}) }
	if seg > 0 {
		activer(1) // une seule fois : le répéter pendant l'animation peut éteindre le ruban
		defer activer(0)
	}
	tic := time.NewTicker(time.Second / time.Duration(cadence))
	defer tic.Stop()
	var avant [3]byte
	for k := 0; ; k = (k + 1) % len(p.effets) {
		mu.Lock()
		vit, sat := a.rendu(p.effets[k])
		mu.Unlock()
		an := animationReglee(p.effets[k], f, texte, cadence, vit)
		gain := 1.0
		if seg < 1 {
			gain = gainUni(p.effets[k], f, texte, cadence)
		}
		debut := time.Now()
		depart := p.depart
		if depart.IsZero() {
			depart = horloge()
		}
		for {
			select {
			case <-stop:
				return
			case <-tic.C:
			}
			if p.effets[k].cle() == "decompte" { // calé sur l'horloge : une image perdue ne décale pas minuit
				an.i = min(max(int(horloge().Sub(depart).Seconds()*float64(cadence)), 0), an.nb-1)
			}
			pix, teinte := an.suivante(), float64(g.teinte.Load())/100
			if seg > 0 {
				data := []byte{1, byte(len(pix))}
				for _, q := range pix {
					c := octetsGovee(saturer(couleurGovee(q), sat), teinte)
					data = append(data, c[:]...)
				}
				g.image("razer", map[string]string{"pt": trameSegments(0xB0, data)})
			} else {
				c := octetsGovee(saturer(mul(moyenneGovee(pix), gain), sat), teinte)
				if c != avant {
					avant = c
					g.image("colorwc", map[string]any{"color": map[string]int{"r": int(c[0]), "g": int(c[1]), "b": int(c[2])}, "colorTemInKelvin": 0})
				}
			}
			if len(p.effets) > 1 && time.Since(debut) >= time.Duration(p.secondes[k])*time.Second {
				break
			}
		}
	}
}

// couleurGovee remplace le canal blanc chaud, absent ici, par un blanc de 2700 K.
func couleurGovee(q px) px {
	return px{q[0] + q[3], q[1] + q[3]*0.66, q[2] + q[3]*0.34}
}

func moyenneGovee(pix []px) px {
	var s px
	for _, q := range pix {
		ajoute(&s, couleurGovee(q), 1/float64(len(pix)))
	}
	return s
}

// gainUni ravive la moyenne d'un effet, terne sinon. Il est le même pour toute la boucle :
// les variations d'éclat (flamme, respiration) restent visibles.
func gainUni(e *effet, f forme, texte string, cadence int) float64 {
	an, crete := nouvelleAnimation(e, f, texte, cadence), 1.0
	for k := 0; k < an.nb; k++ {
		s := moyenneGovee(an.suivante())
		crete = max(crete, s[0], s[1], s[2])
	}
	return min(255/crete, 1.8)
}

// octetsGovee : couleur d'écran, corrigée pour les LED puis par le curseur « Teinte ».
func octetsGovee(q px, teinte float64) [3]byte { return octets(teinter(versLED(q), teinte)) }

// versLED : un écran assombrit les valeurs moyennes, une LED non. Sans correction, l'orange de l'écran
// (255, 128, 46) devient jaune pâle sur le ruban (constaté sur H619A et H618A). Seules les proportions
// changent : la valeur la plus forte, donc la luminosité, reste la même.
func versLED(q px) px {
	m := max(q[0], q[1], q[2])
	if m <= 0 {
		return q
	}
	for i := range 3 {
		q[i] = m * math.Pow(max(0, q[i])/m, 1.8)
	}
	return q
}

// teinter règle la balance des blancs, de -1 (froide) à 1 (chaude), sans changer l'éclat.
func teinter(q px, t float64) px {
	avant := max(q[0], q[1], q[2])
	if t > 0 {
		q[1] *= 1 - 0.35*t
		q[2] *= 1 - 0.65*t
	} else {
		q[0] *= 1 + 0.3*t
		q[1] *= 1 + 0.1*t
	}
	if m := max(q[0], q[1], q[2]); m > 0 {
		return mul(q, avant/m)
	}
	return q
}

// octets réduit les trois canaux ensemble quand l'un dépasse 255. Les couper un par un
// faisait virer les teintes chaudes au jaune pâle.
func octets(q px) [3]byte {
	q = mul(q, min(1, 255/max(q[0], q[1], q[2], 1)))
	return [3]byte{octet(q[0]), octet(q[1]), octet(q[2])}
}

// lireCouleur lit #rrggbb, déjà vérifié.
func lireCouleur(s string) (c [3]byte) {
	fmt.Sscanf(s, "#%02x%02x%02x", &c[0], &c[1], &c[2])
	return
}
