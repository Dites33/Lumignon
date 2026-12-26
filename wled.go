package main

// WLED : logiciel libre des contrôleurs de rubans à LED adressables. L'état passe par son API JSON, les images par DDP
// (UDP 4048), une couleur par LED. Quand les images s'arrêtent, WLED revient seul à son propre effet.
// Source : https://kno.wled.ge et le code de WLED (e131.cpp).

import (
	"encoding/binary"
	"net"
	"strings"
)

type wled struct{ d *directe }

var portDDP = 4048

type infoWled struct {
	Nom     string `json:"name"`
	Marque  string `json:"brand"`
	Produit string `json:"product"`
	MAC     string `json:"mac"`
	LEDs    struct {
		N       int  `json:"count"`
		RGBW    bool `json:"rgbw"`
		Matrice struct {
			W int `json:"w"`
			H int `json:"h"`
		} `json:"matrix"`
	} `json:"leds"`
}

func (i *infoWled) valide() bool {
	return i.Marque == "WLED" && len(i.MAC) >= 12 && len(i.MAC) < 32 && i.LEDs.N > 0 && i.LEDs.N <= 10000
}

func (i *infoWled) zones() zones {
	if w, h := i.LEDs.Matrice.W, i.LEDs.Matrice.H; w > 1 && h > 1 && w <= 1000 && h <= 1000 && w*h <= 10000 {
		return grilleLED(w, h)
	}
	return zones{n: i.LEDs.N}
}

func sonderWled(ip string) *Appareil {
	if !adresseLocale(hoteSeul(ip)) {
		return nil
	}
	var i infoWled
	if _, err := appelJSON("GET", "http://"+ip+"/json/info", nil, &i); err != nil || !i.valide() {
		return nil
	}
	z := i.zones()
	return &Appareil{ID: "wl-" + strings.ToLower(i.MAC), Marque: "wled", IP: ip, NomUsine: court(i.Nom), Modele: court(i.Produit), LEDs: z.n, Genre: z.genreConseille()}
}

// court borne un nom reçu du réseau.
func court(s string) string { return couper(s, 40) }

func couper(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func (w *wled) lire() (i infoWled, s etatLampe, err error) {
	var r struct {
		State struct {
			On  bool `json:"on"`
			Bri int  `json:"bri"`
		} `json:"state"`
		Info infoWled `json:"info"`
	}
	if _, err = appelJSON("GET", "http://"+w.d.adresse()+"/json/si", nil, &r); err != nil {
		return
	}
	if !r.Info.valide() || "wl-"+strings.ToLower(r.Info.MAC) != w.d.id {
		return i, s, errMuette // l'adresse a changé de propriétaire
	}
	return r.Info, etatLampe{Allume: r.State.On, Lumiere: max(1, (r.State.Bri*100+127)/255), Zones: r.Info.zones()}, nil
}

func (w *wled) etat() (etatLampe, error) {
	_, s, err := w.lire()
	return s, err
}

func (w *wled) regler(v map[string]any) error {
	_, err := appelJSON("POST", "http://"+w.d.adresse()+"/json/state", v, nil)
	return err
}

// lor 0 : accepter de nouveau les images, si l'utilisateur les avait refusées dans l'interface de WLED.
func (w *wled) allumer(on bool) error {
	if on {
		return w.regler(map[string]any{"on": true, "lor": 0})
	}
	return w.regler(map[string]any{"on": false})
}

func (w *wled) lumiere(v int) error { return w.regler(map[string]any{"bri": max(1, v*255/100)}) }

// fixe : changer la couleur dans WLED écraserait les réglages de l'utilisateur. Elle passe par le flux.
func (w *wled) fixe([3]byte, int) error { return errFlux }

func (w *wled) ouvrir() (flux, error) {
	i, _, err := w.lire()
	if err != nil {
		return flux{}, err
	}
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(hoteSeul(w.d.adresse())), Port: portDDP})
	if err != nil {
		return flux{}, errMuette
	}
	seq := byte(0)
	return flux{cadence: 20, montrer: func(p []px) {
		seq = seq%15 + 1
		for _, b := range tramesDDP(p, i.LEDs.RGBW, seq) {
			c.Write(b)
		}
	}, fermer: func() { c.Close() }}, nil
}

// tramesDDP découpe une image en paquets de 1 440 octets au plus ; le dernier demande l'affichage.
func tramesDDP(p []px, rgbw bool, seq byte) (out [][]byte) {
	var img []byte
	genre := byte(0x0B)
	if rgbw {
		genre = 0x1B
	}
	for _, q := range p {
		if rgbw {
			v := versLED(q)
			c := octets(px{v[0], v[1], v[2]})
			img = append(img, c[0], c[1], c[2], octet(q[3]))
		} else {
			c := octets(versLED(couleurGovee(q)))
			img = append(img, c[0], c[1], c[2])
		}
	}
	for k := 0; k < len(img); k += 1440 {
		b := make([]byte, 10, 1450)
		n := min(1440, len(img)-k)
		b[0], b[1], b[2], b[3] = 0x40, seq, genre, 1
		if k+n == len(img) {
			b[0] |= 1
		}
		binary.BigEndian.PutUint32(b[4:], uint32(k))
		binary.BigEndian.PutUint16(b[8:], uint16(n))
		out = append(out, append(b, img[k:k+n]...))
	}
	return
}
