package main

// WiZ : commandes JSON en UDP (38899), sans compte. L'appli WiZ doit laisser « Autoriser la communication locale ».
// Une seule couleur à la fois. Protocole non documenté par la marque ; source : pywizlight.

import (
	"encoding/json"
	"errors"
	"net"
	"strings"
)

type wiz struct{ d *directe }

var portWiz = 38899

type reponseWiz struct {
	Methode string `json:"method"`
	Result  struct {
		MAC     string `json:"mac"`
		Module  string `json:"moduleName"`
		State   bool   `json:"state"`
		Dimming int    `json:"dimming"`
		Success bool   `json:"success"`
		RSSI    int    `json:"rssi"` // signal Wi-Fi, en dBm
	} `json:"result"`
	Error json.RawMessage `json:"error"`
}

func ordreWiz(methode string, params map[string]any) []byte {
	if params == nil {
		params = map[string]any{}
	}
	b, _ := json.Marshal(map[string]any{"method": methode, "params": params})
	return b
}

func demanderWiz(ip, methode string, params map[string]any) (r reponseWiz, err error) {
	if !demander(ip, portWiz, ordreWiz(methode, params), func(b []byte) bool {
		r = reponseWiz{}
		return json.Unmarshal(b, &r) == nil && r.Methode == methode
	}) {
		return r, errMuette
	}
	if len(r.Error) > 0 {
		return r, errRefus
	}
	return r, nil
}

func chercherWiz(ips, reseaux []string) []*Appareil {
	l := repondants(crier(portWiz, "", ordreWiz("getPilot", nil), ips, reseaux, delaiCherche), func(b []byte) bool {
		var r reponseWiz
		return json.Unmarshal(b, &r) == nil && r.Result.MAC != ""
	})
	return chacun(l, func(ip string) *Appareil { a, _ := sonderWiz(ip); return a })
}

func sonderWiz(ip string) (*Appareil, error) {
	r, err := demanderWiz(ip, "getSystemConfig", nil)
	if err != nil || r.Result.MAC == "" || len(r.Result.MAC) > 32 {
		return nil, errors.New("Aucune lampe WiZ ne répond à cette adresse. Dans l'appli WiZ, autorisez la communication locale.")
	}
	if !strings.Contains(r.Result.Module, "RGB") { // ESP01_SHRGB1C_31 : le nom du module dit ce que la lampe sait faire
		return nil, errBlanc
	}
	return &Appareil{ID: "wz-" + strings.ToLower(r.Result.MAC), Marque: "wiz", IP: ip, NomUsine: "WiZ", Modele: court(r.Result.Module), Genre: "guirlande"}, nil
}

func (w *wiz) etat() (etatLampe, error) {
	r, err := demanderWiz(w.d.adresse(), "getPilot", nil)
	if err != nil {
		return etatLampe{}, err
	}
	if "wz-"+strings.ToLower(r.Result.MAC) != w.d.id {
		return etatLampe{}, errMuette
	}
	return etatLampe{Allume: r.Result.State, Zones: zones{n: 1}}, nil
}

func (w *wiz) regler(p map[string]any) error {
	_, err := demanderWiz(w.d.adresse(), "setPilot", p)
	return err
}

func (w *wiz) allumer(on bool) error { return w.regler(map[string]any{"state": on}) }

// eclat : la lampe ne descend pas sous 10 %. En dessous, c'est la couleur qui s'assombrit.
func (w *wiz) eclat() (dimming int, k float64) {
	lum := int(w.d.lum.Load())
	return max(10, lum), min(1, float64(lum)/10)
}

func (w *wiz) lumiere(int) error {
	if w.d.joue() {
		return nil // l'image suivante l'applique
	}
	v, _ := w.eclat()
	return w.regler(map[string]any{"dimming": v})
}

func (w *wiz) couleur(q px) map[string]any {
	v, k := w.eclat()
	c := octets(mul(versLED(couleurGovee(q)), k))
	return map[string]any{"r": int(c[0]), "g": int(c[1]), "b": int(c[2]), "dimming": v}
}

func (w *wiz) fixe(c [3]byte, kelvin int) error {
	if kelvin > 0 {
		v, _ := w.eclat()
		return w.regler(map[string]any{"temp": max(2200, kelvin), "dimming": v})
	}
	return w.regler(w.couleur(w.d.teindre(px{float64(c[0]), float64(c[1]), float64(c[2])})))
}

func (w *wiz) ouvrir() (flux, error) {
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(w.d.adresse()), Port: portWiz})
	if err != nil {
		return flux{}, errMuette
	}
	avant := ""
	return flux{cadence: 5, montrer: func(p []px) {
		b := ordreWiz("setPilot", w.couleur(p[0]))
		if string(b) != avant {
			avant = string(b)
			c.Write(b)
		}
	}, fermer: func() { c.Close() }}, nil
}
