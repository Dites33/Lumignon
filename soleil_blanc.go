package main

// Blanc qui suit le soleil : le contenu « couleur » nommé « soleil » donne un blanc chaud la nuit, plus froid à midi.

import (
	"math"
	"sync/atomic"
	"time"
)

const (
	blancSoleil        = "soleil"
	chaudDefaut        = 2200
	froidDefaut        = 5000
	ecartKelvins       = 60 // en dessous, le changement ne se voit pas
	leverSansLieu      = 7
	coucherSansLieu    = 20
	reveilBlancsSoleil = 30 * time.Second
)

var (
	contenuSoleil = Contenu{"couleur", blancSoleil}
	kelvinsSoleil atomic.Int32 // valeur du moment
)

// heuresSoleil : lever et coucher du jour ; sans lieu connu, 7 h et 20 h. mu doit être tenu.
func heuresSoleil(now time.Time) (time.Time, time.Time) {
	if j, ok := soleilConfig()(now); ok {
		return j.Lever.In(now.Location()), j.Coucher.In(now.Location())
	}
	h := func(n int) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day(), n, 0, 0, 0, now.Location())
	}
	return h(leverSansLieu), h(coucherSansLieu)
}

// kelvinsAu suit une parabole : chaud au lever et au coucher, froid à mi-journée.
func kelvinsAu(now, lever, coucher time.Time, chaud, froid int) int {
	demi := coucher.Sub(lever).Seconds() / 2
	if demi <= 0 {
		return chaud
	}
	x := (now.Sub(lever).Seconds() - demi) / demi
	return chaud + int(math.Round(float64(froid-chaud)*max(0, 1-x*x)/10))*10
}

// bornesSoleil : les deux blancs choisis dans les réglages. mu doit être tenu.
func bornesSoleil() (chaud, froid int) {
	chaud, froid = cfg.SoleilChaud, cfg.SoleilFroid
	if chaud < blancMin || chaud > blancMax {
		chaud = chaudDefaut
	}
	if froid < blancMin || froid > blancMax {
		froid = froidDefaut
	}
	return min(chaud, froid), max(chaud, froid)
}

// calculerBlanc met à jour la valeur du moment. mu doit être tenu.
func calculerBlanc(now time.Time) int {
	l, c := heuresSoleil(now)
	chaud, froid := bornesSoleil()
	k := kelvinsAu(now, l, c, chaud, froid)
	kelvinsSoleil.Store(int32(k))
	return k
}

// suivreSoleil avance les lampes qui suivent le soleil. Une lampe éteinte ailleurs le reste.
func suivreSoleil(now time.Time) {
	mu.Lock()
	k := calculerBlanc(now)
	var l []*Appareil
	for _, a := range cfg.Appareils {
		if a.Joue == contenuSoleil && a.Allume && a.Etape == "" && math.Abs(float64(a.blancPose-k)) >= ecartKelvins {
			l = append(l, a)
		}
	}
	mu.Unlock()
	for _, a := range l {
		go func() {
			defer rattraper(nil)
			if a.op.TryLock() {
				defer a.op.Unlock()
				a.poserBlanc(k)
			}
		}()
	}
}

// poserBlanc change le blanc d'une lampe déjà allumée, sans rien relancer. a.op est tenu.
func (a *Appareil) poserBlanc(k int) {
	allume, err := true, error(nil)
	switch {
	case a.di != nil:
		var s etatLampe
		if s, err = a.di.lampe.etat(); err == nil {
			if allume = s.Allume; allume {
				err = a.di.poserCouleur(a, s.Zones, octets(blanc(k)), k)
			}
		}
	case a.Marque == "govee":
		s, ok := a.gv.etat()
		if !ok {
			return
		}
		if allume = s.Allume; allume {
			err = a.gv.blanc(k)
		}
	default:
		var m struct {
			Mode string `json:"mode"`
		}
		if err = a.tw.appel("GET", "led/mode", nil, &m); err == nil {
			if allume = m.Mode == "color"; allume {
				err = a.tw.couleur(octets(versLED(blanc(k))))
			}
		}
	}
	a.maj(func() {
		if err == nil && allume {
			a.blancPose = k
		} else if err == nil {
			a.Joue, a.Allume = Contenu{}, false
		}
	})
}

func boucleSoleil() {
	for {
		suivreSoleil(horloge())
		time.Sleep(reveilBlancsSoleil)
	}
}
