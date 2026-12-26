package main

// Yeelight : commandes JSON en TCP (55443), à autoriser dans l'appli Yeelight (« Contrôle LAN »). La lampe limite les
// commandes à 60 par minute, sauf en mode musique : c'est alors elle qui se connecte à Lumignon. Si le pare-feu l'en
// empêche, l'animation continue plus lentement. Source : python-yeelight, Hyperion (LedDeviceYeelight).

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type yeelight struct {
	d  *directe
	mu sync.Mutex // une commande à la fois
}

var portYeelight, portAppelYeelight = 55443, 1982

const rechercheYeelight = "M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1982\r\nMAN: \"ssdp:discover\"\r\nST: wifi_bulb\r\n\r\n"

// lireYeelight comprend la réponse à une recherche. Une lampe blanche est reconnue mais refusée.
func lireYeelight(ip string, b []byte) (*Appareil, error) {
	c := map[string]string{}
	for l := range strings.SplitSeq(string(b), "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok {
			c[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}
	if !strings.HasPrefix(string(b), "HTTP/1.1 200") || c["id"] == "" || len(c["id"]) > 32 || c["support"] == "" {
		return nil, errMuette
	}
	if !strings.Contains(" "+c["support"]+" ", " set_rgb ") {
		return nil, errBlanc
	}
	nom := court(c["name"])
	if nom == "" {
		nom = "Yeelight"
	}
	return &Appareil{ID: "yl-" + strings.ToLower(c["id"]), Marque: "yeelight", IP: ip, NomUsine: nom, Modele: court(c["model"]), Genre: "guirlande"}, nil
}

func chercherYeelight(ips, reseaux []string) (out []*Appareil) {
	vus := map[string]bool{}
	for _, r := range crier(portAppelYeelight, "239.255.255.250", []byte(rechercheYeelight), ips, reseaux, delaiCherche) {
		if a, err := lireYeelight(r.ip, r.data); err == nil && adresseLocale(r.ip) && !vus[a.ID] {
			vus[a.ID] = true
			out = append(out, a)
		}
	}
	return
}

func sonderYeelight(ip string) (a *Appareil, err error) {
	if !demander(ip, portAppelYeelight, []byte(rechercheYeelight), func(b []byte) bool {
		a, err = lireYeelight(ip, b)
		return err != errMuette
	}) {
		return nil, errors.New("Aucune réponse. Dans l'appli Yeelight, activez « Contrôle LAN » dans les réglages de la lampe, puis réessayez.")
	}
	return a, err
}

func ordreYeelight(methode string, params []any) []byte {
	b, _ := json.Marshal(map[string]any{"id": 1, "method": methode, "params": params})
	return append(b, '\r', '\n')
}

// commande ouvre une connexion, envoie un ordre et lit sa réponse. suite reçoit la connexion avant qu'elle se ferme.
func (y *yeelight) commande(suite func(net.Conn) error, methode string, params ...any) ([]any, error) {
	y.mu.Lock()
	defer y.mu.Unlock()
	c, err := net.DialTimeout("tcp4", net.JoinHostPort(y.d.adresse(), strconv.Itoa(portYeelight)), 3*time.Second)
	if err != nil {
		return nil, errors.New("La lampe Yeelight ne répond pas. Vérifiez que « Contrôle LAN » est activé dans l'appli Yeelight.")
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if methode == "" {
		return nil, suite(c)
	}
	return echangeYeelight(c, methode, params...)
}

func echangeYeelight(c net.Conn, methode string, params ...any) ([]any, error) {
	if _, err := c.Write(ordreYeelight(methode, params)); err != nil {
		return nil, errMuette
	}
	l := bufio.NewScanner(c)
	for l.Scan() { // la lampe envoie aussi ses changements d'état
		var r struct {
			ID     int             `json:"id"`
			Result []any           `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(l.Bytes(), &r) != nil || r.ID != 1 {
			continue
		}
		if len(r.Error) > 0 {
			return nil, errRefus
		}
		return r.Result, nil
	}
	return nil, errMuette
}

func (y *yeelight) etat() (etatLampe, error) {
	r, err := y.commande(nil, "get_prop", "power")
	if err != nil {
		return etatLampe{}, err
	}
	if len(r) < 1 {
		return etatLampe{}, errRefus
	}
	return etatLampe{Allume: r[0] == "on", Zones: zones{n: 1}}, nil
}

func (y *yeelight) allumer(on bool) error {
	v := "off"
	if on {
		v = "on"
	}
	_, err := y.commande(nil, "set_power", v, "smooth", 300)
	return err
}

func (y *yeelight) lumiere(v int) error {
	if y.d.joue() {
		return nil // l'image suivante l'applique
	}
	_, err := y.commande(nil, "set_bright", v, "smooth", 300)
	return err
}

func (y *yeelight) fixe(c [3]byte, kelvin int) error {
	lum := int(y.d.lum.Load())
	if kelvin > 0 {
		_, err := y.commande(nil, "set_scene", "ct", kelvin, lum)
		return err
	}
	t, v := y.couleur(y.d.teindre(px{float64(c[0]), float64(c[1]), float64(c[2])}))
	_, err := y.commande(nil, "set_scene", "color", t, v)
	return err
}

// couleur sépare la teinte de la luminosité : la lampe ignore l'éclat d'une couleur.
func (y *yeelight) couleur(q px) (int, int) {
	c, v := teinteEclat(q)
	return int(c[0])<<16 | int(c[1])<<8 | int(c[2]), max(1, int(v*float64(y.d.lum.Load())+0.5))
}

var attenteMusique = 3 * time.Second

// musique demande à la lampe de se connecter à Lumignon. Seule cette lampe est acceptée, puis l'écoute se ferme.
func (y *yeelight) musique() (conn net.Conn) {
	y.commande(func(c net.Conn) error {
		ici := c.LocalAddr().(*net.TCPAddr)
		l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: ici.IP})
		if err != nil {
			return err
		}
		defer l.Close()
		if _, err := echangeYeelight(c, "set_music", 1, ici.IP.String(), l.Addr().(*net.TCPAddr).Port); err != nil {
			return err
		}
		l.SetDeadline(time.Now().Add(attenteMusique))
		for {
			x, err := l.Accept()
			if err != nil {
				return err
			}
			if x.RemoteAddr().(*net.TCPAddr).IP.String() == y.d.adresse() {
				conn = x
				return nil
			}
			x.Close()
		}
	}, "")
	return
}

func (y *yeelight) ouvrir() (flux, error) {
	conn := y.musique()
	if conn == nil {
		return y.lent(), nil
	}
	var avant [2]int
	var essai time.Time
	return flux{cadence: 8, montrer: func(p []px) {
		t, v := y.couleur(p[0])
		if avant == [2]int{t, v} {
			return
		}
		if conn == nil {
			if time.Since(essai) < 10*time.Second {
				return
			}
			essai = time.Now()
			if conn = y.musique(); conn == nil {
				return
			}
		}
		conn.SetWriteDeadline(time.Now().Add(time.Second))
		if _, err := conn.Write(ordreYeelight("set_scene", []any{"color", t, v})); err != nil {
			conn.Close() // lampe débranchée : nouvel essai plus tard
			conn = nil
			return
		}
		avant = [2]int{t, v}
	}, fermer: func() {
		if conn != nil {
			conn.Close()
		}
	}}, nil
}

// lent : sans mode musique, une couleur toutes les 1,5 s, avec un fondu que la lampe calcule. La limite est de 60 par minute.
func (y *yeelight) lent() flux {
	var dernier time.Time
	return flux{cadence: 4, montrer: func(p []px) {
		if time.Since(dernier) < 1500*time.Millisecond {
			return
		}
		dernier = time.Now()
		t, v := y.couleur(p[0])
		y.commande(nil, "start_cf", 1, 1, "1400,1,"+strconv.Itoa(t)+","+strconv.Itoa(v))
	}, fermer: func() {}}
}
