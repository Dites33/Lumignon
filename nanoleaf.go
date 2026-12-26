package main

// Nanoleaf : panneaux Light Panels, Canvas, Shapes, Elements et Lines, par leur API locale (HTTP 16021) et leur flux
// d'images (UDP 60222, « extControl » v2). Il faut une association : un appui long sur le bouton du contrôleur.
// Les ampoules et rubans Essentials n'ont pas cette API.
// Sources : documentation Nanoleaf, Hyperion (LedDeviceNanoleaf), aionanoleaf2, openHAB (types de panneaux).

import (
	"encoding/binary"
	"errors"
	"math"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type nanoleaf struct {
	d *directe

	mu  sync.Mutex
	ids []uint16 // panneaux, dans l'ordre des zones
}

var portNanoleaf, portFluxNanoleaf = 16021, 60222

// sansLumiere : contrôleurs et connecteurs présents dans la disposition, sans LED.
var sansLumiere = []int{1, 12, 16, 19, 20}

type infoNanoleaf struct {
	Nom    string `json:"name"`
	Serie  string `json:"serialNo"`
	Modele string `json:"model"`
	State  struct {
		On struct {
			Value bool `json:"value"`
		} `json:"on"`
		Lumiere struct {
			Value int `json:"value"`
		} `json:"brightness"`
	} `json:"state"`
	Effets struct {
		Choisi string `json:"select"`
	} `json:"effects"`
	Pose struct {
		Orientation struct {
			Value float64 `json:"value"`
		} `json:"globalOrientation"`
		Layout struct {
			Panneaux []struct {
				ID    int     `json:"panelId"`
				X     float64 `json:"x"`
				Y     float64 `json:"y"`
				Forme int     `json:"shapeType"`
			} `json:"positionData"`
		} `json:"layout"`
	} `json:"panelLayout"`
}

func urlNanoleaf(ip, chemin string) string {
	return "http://" + net.JoinHostPort(ip, strconv.Itoa(portNanoleaf)) + "/api/v1/" + chemin
}

func (i *infoNanoleaf) disposer() (zones, []uint16) {
	z, ids := zones{rang: true}, []uint16{}
	a := i.Pose.Orientation.Value * math.Pi / 180
	for _, p := range i.Pose.Layout.Panneaux {
		if slices.Contains(sansLumiere, p.Forme) || p.ID < 1 || p.ID > 65535 || len(ids) >= 1000 {
			continue
		}
		ids = append(ids, uint16(p.ID))
		z.pos = append(z.pos, coord{X: p.X*math.Cos(a) + p.Y*math.Sin(a), Y: p.Y*math.Cos(a) - p.X*math.Sin(a)})
	}
	z.n, z.pas = len(ids), math.Inf(1)
	for i, a := range z.pos {
		for _, b := range z.pos[:i] {
			if d := math.Hypot(a.X-b.X, a.Y-b.Y); d > 1 {
				z.pas = min(z.pas, d)
			}
		}
	}
	if z.n < 2 || math.IsInf(z.pas, 1) {
		z.pos, z.pas = nil, 0
	}
	return z, ids
}

func (i *infoNanoleaf) valide() bool { return i.Serie != "" && len(i.Serie) <= 64 }

func (n *nanoleaf) url(chemin string) string {
	return urlNanoleaf(n.d.adresse(), url.PathEscape(n.d.jeton())+"/"+chemin)
}

func (n *nanoleaf) appel(methode, chemin string, in, out any) error {
	code, err := appelJSON(methode, n.url(chemin), in, out)
	if code == 401 || code == 403 {
		return errors.New("Ce Nanoleaf ne reconnaît plus Lumignon. Retirez-le de la liste, puis associez-le de nouveau.")
	}
	return err
}

func (n *nanoleaf) etat() (etatLampe, error) {
	var i infoNanoleaf
	if err := n.appel("GET", "", nil, &i); err != nil {
		return etatLampe{}, err
	}
	if "nl-"+strings.ToLower(i.Serie) != n.d.id {
		return etatLampe{}, errMuette
	}
	z, ids := i.disposer()
	n.mu.Lock()
	n.ids = ids
	n.mu.Unlock()
	return etatLampe{Allume: i.State.On.Value, Lumiere: i.State.Lumiere.Value, Zones: z,
		Repris: i.Effets.Choisi == "*Solid*" || i.Effets.Choisi != "" && i.Effets.Choisi[0] != '*'}, nil // en flux : « *ExtControl* »
}

func (n *nanoleaf) allumer(on bool) error {
	return n.appel("PUT", "state", map[string]any{"on": map[string]bool{"value": on}}, nil)
}

func (n *nanoleaf) lumiere(v int) error {
	return n.appel("PUT", "state", map[string]any{"brightness": map[string]int{"value": v}}, nil)
}

func (n *nanoleaf) fixe(c [3]byte, kelvin int) error {
	if kelvin > 0 {
		return n.appel("PUT", "state", map[string]any{"ct": map[string]int{"value": kelvin}}, nil)
	}
	h := hsbk(n.d.teindre(px{float64(c[0]), float64(c[1]), float64(c[2])}), 1)
	return n.appel("PUT", "state", map[string]any{
		"hue": map[string]int{"value": int(binary.LittleEndian.Uint16(h[0:])) * 359 / 65535},
		"sat": map[string]int{"value": int(binary.LittleEndian.Uint16(h[2:])) * 100 / 65535}}, nil)
}

func (n *nanoleaf) ouvrir() (flux, error) {
	if err := n.appel("PUT", "effects", map[string]any{"write": map[string]string{"command": "display", "animType": "extControl", "extControlVersion": "v2"}}, nil); err != nil {
		return flux{}, err
	}
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(n.d.adresse()), Port: portFluxNanoleaf})
	if err != nil {
		return flux{}, errMuette
	}
	n.mu.Lock()
	ids := n.ids
	n.mu.Unlock()
	return flux{cadence: 10, montrer: func(p []px) { c.Write(trameNanoleaf(ids, p)) }, fermer: func() { c.Close() }}, nil
}

// trameNanoleaf : nombre de panneaux, puis pour chacun son numéro, sa couleur, un blanc inutilisé et un fondu de 0,1 s.
func trameNanoleaf(ids []uint16, p []px) []byte {
	b := binary.BigEndian.AppendUint16(nil, uint16(len(ids)))
	for i, id := range ids {
		c := octets(couleurGovee(p[min(i, len(p)-1)]))
		b = append(binary.BigEndian.AppendUint16(b, id), c[0], c[1], c[2], 0, 0, 1)
	}
	return b
}

// --- Recherche et association ---

var (
	nanoleafMu sync.Mutex
	nanoleafs  []string // trouvés, pas encore associés
)

func nanoleafAAssocier() []string {
	nanoleafMu.Lock()
	defer nanoleafMu.Unlock()
	return append([]string{}, nanoleafs...)
}

// chercherNanoleaf parcourt les réseaux. Un Nanoleaf déjà associé est reconnu à son jeton, même s'il a changé d'adresse.
func chercherNanoleaf(reseaux []string) []*Appareil {
	mu.Lock()
	connus := map[string]string{} // jeton -> adresse
	for _, a := range cfg.Appareils {
		if a.Marque == "nanoleaf" && a.Cle != "" {
			connus[a.Cle] = a.IP
		}
	}
	mu.Unlock()
	nets := reseauxDuPC()
	for _, r := range reseaux {
		if p, err := lireReseau(r); err == nil {
			nets = append(nets, p)
		}
	}
	var l, inconnus []string
	for _, n := range nets {
		for _, ip := range adresses(n) {
			if !slices.Contains(l, ip) {
				l = append(l, ip)
			}
		}
	}
	var m sync.Mutex
	chacun(l, func(ip string) *Appareil {
		c, err := (&net.Dialer{Timeout: 400 * time.Millisecond}).Dial("tcp", net.JoinHostPort(ip, strconv.Itoa(portNanoleaf)))
		if err != nil {
			return nil
		}
		c.Close()
		// Sans jeton valable, un Nanoleaf refuse avec ce code ; un autre appareil répondrait autre chose.
		if code, _ := appelJSON("GET", urlNanoleaf(ip, "lumignon/"), nil, nil); code == 401 || code == 403 {
			m.Lock()
			inconnus = append(inconnus, ip)
			m.Unlock()
		}
		return nil
	})
	var out []*Appareil
	for cle, ip := range connus {
		if a := lireNanoleaf(ip, cle); a != nil {
			out = append(out, a)
			inconnus = slices.DeleteFunc(inconnus, func(x string) bool { return x == ip })
			continue
		}
		for _, x := range slices.Clone(inconnus) {
			if a := lireNanoleaf(x, cle); a != nil {
				out = append(out, a)
				inconnus = slices.DeleteFunc(inconnus, func(y string) bool { return y == x })
				break
			}
		}
	}
	slices.Sort(inconnus)
	nanoleafMu.Lock()
	nanoleafs = inconnus[:min(len(inconnus), 20)]
	nanoleafMu.Unlock()
	return out
}

func lireNanoleaf(ip, cle string) *Appareil {
	var i infoNanoleaf
	if _, err := appelJSON("GET", urlNanoleaf(ip, url.PathEscape(cle)+"/"), nil, &i); err != nil || !i.valide() {
		return nil
	}
	z, _ := i.disposer()
	return &Appareil{ID: "nl-" + strings.ToLower(i.Serie), Marque: "nanoleaf", IP: ip, NomUsine: court(i.Nom), Modele: court(i.Modele), LEDs: z.n, Genre: "guirlande", Cle: cle}
}

// associerNanoleaf demande un jeton : le contrôleur n'en donne que pendant 30 secondes, après un appui long sur son bouton.
func associerNanoleaf(ip string) (*Appareil, error) {
	var r struct {
		Jeton string `json:"auth_token"`
	}
	code, err := appelJSON("POST", urlNanoleaf(ip, "new"), nil, &r)
	switch {
	case code == 0:
		return nil, errors.New("Aucun Nanoleaf ne répond à cette adresse. Les ampoules et rubans Essentials ne sont pas pilotables.")
	case err != nil || r.Jeton == "" || len(r.Jeton) > 200:
		return nil, errors.New("Maintenez le bouton marche du contrôleur Nanoleaf 5 à 7 secondes, jusqu'à ce que ses voyants clignotent, puis réessayez dans les 30 secondes.")
	}
	a := lireNanoleaf(ip, r.Jeton)
	if a == nil {
		return nil, errMuette
	}
	nanoleafMu.Lock()
	nanoleafs = slices.DeleteFunc(nanoleafs, func(x string) bool { return x == ip })
	nanoleafMu.Unlock()
	return a, nil
}
