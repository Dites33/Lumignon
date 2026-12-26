package main

// Fondus : un horaire peut monter lentement au début et baisser à la fin.
// Un réglage fait à la main l'emporte toujours : le fondu s'arrête.

import (
	"errors"
	"math"
	"time"
)

const fonduMax = 120 // minutes

var errTouche = errors.New("La luminosité a été changée ailleurs.")

// etapesFondu : les deux dernières valeurs envoyées, pour reconnaître un réglage venu d'ailleurs.
// Une lampe Govee peut perdre une commande : elle affiche alors l'avant-dernière. Protégé par mu.
var etapesFondu = map[string][2]int{}

func (v *voulu) fond() bool { return v.monte > 0 || v.baisse > 0 }

// niveau donne la luminosité à l'instant now, de 1 à cible. L'œil est plus sensible aux faibles
// lumières : la courbe est douce en bas.
func (v *voulu) niveau(now time.Time, cible int) int {
	f := 1.0
	if v.monte > 0 {
		f = min(f, now.Sub(v.heure).Seconds()/v.monte.Seconds())
	}
	if v.baisse > 0 {
		f = min(f, v.fin.Sub(now).Seconds()/v.baisse.Seconds())
	}
	f = max(f, 0)
	return 1 + int(math.Round(float64(cible-1)*f*f))
}

// fondre passe à la luminosité n, sauf si quelqu'un a éteint ou réglé la lampe entre-temps.
func (a *Appareil) fondre(n int, vues [2]int) error {
	a.op.Lock()
	defer a.op.Unlock()
	allumee, lum := false, 0
	if a.di != nil {
		s, err := a.di.lampe.etat()
		if err != nil {
			return errAbsente
		}
		if allumee, lum = s.Allume, s.Lumiere; lum == 0 { // luminosité tenue par Lumignon
			lum = int(a.di.lum.Load())
		}
	} else if a.Marque == "govee" {
		s, ok := a.gv.etat()
		if !ok {
			return errAbsente
		}
		allumee, lum = s.Allume, s.Lumiere
	} else {
		var m struct {
			Mode string `json:"mode"`
		}
		var b struct {
			Valeur int    `json:"value"`
			Mode   string `json:"mode"`
		}
		if err := a.tw.appel("GET", "led/mode", nil, &m); err != nil {
			return err
		}
		if err := a.tw.appel("GET", "led/out/brightness", nil, &b); err != nil {
			return err
		}
		if allumee, lum = m.Mode != "off", b.Valeur; b.Mode != "enabled" {
			lum = 100
		}
	}
	proche := func(v int) bool { return lum >= v-1 && lum <= v+1 }
	if !allumee || vues[1] > 0 && !proche(vues[0]) && !proche(vues[1]) {
		return errTouche
	}
	return a.reglerLumiere(n)
}

// suivreFondu avance d'un pas si la luminosité doit changer ; mu doit être tenu.
func suivreFondu(a *Appareil, v voulu, now time.Time, lancer func(func())) bool {
	ap := cfg.Applique[a.ID]
	if !v.fond() || ap.Annule || ap.Cible < 1 {
		return false
	}
	n, vues := v.niveau(now, ap.Cible), etapesFondu[a.ID]
	if n == vues[1] || (vues[1] == 0 && n == a.Lumiere) {
		return false
	}
	occupes[a.ID] = true
	lancer(func() {
		err := a.fondre(n, vues)
		mu.Lock()
		defer mu.Unlock()
		delete(occupes, a.ID)
		x, ok := cfg.Applique[a.ID]
		if !ok || x.Cle != ap.Cle || x.Annule { // changé pendant l'envoi
			return
		}
		switch err {
		case nil:
			a.Lumiere, etapesFondu[a.ID] = n, [2]int{vues[1], n}
			avant := a.LumiereARendre
			if a.LumiereARendre = 0; n < ap.Cible {
				a.LumiereARendre = ap.Cible
			}
			if avant != a.LumiereARendre { // au début et à la fin seulement, pas à chaque pas
				enregistrer()
			}
		case errTouche:
			annulerFondu(a)
			a.LumiereARendre = 0
			enregistrer()
		}
	})
	return true
}

// annulerFondu : l'utilisateur a repris la main ; mu doit être tenu.
func annulerFondu(a *Appareil) {
	delete(etapesFondu, a.ID)
	if x, ok := cfg.Applique[a.ID]; ok {
		x.Annule = true
		cfg.Applique[a.ID] = x
	}
}
