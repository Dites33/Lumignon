package main

// « Essayer » un horaire ou une date : ses effets jouent une minute, puis chaque guirlande reprend.

import (
	"sync"
	"time"
)

var dureeEssai = time.Minute

type avantEssai struct {
	a             *Appareil
	joue, dernier Contenu
	texte         string
	allume        bool
	lumiere       int
	essaye        Contenu // ce que l'essai a lancé
}

var essai struct {
	sync.Mutex
	avant []*avantEssai
	stop  chan struct{}
}

func essaiEnCours() bool {
	essai.Lock()
	defer essai.Unlock()
	return essai.stop != nil
}

func essayerRegle(r Regle) string {
	arreterEssai()
	var l []cible
	var avant []*avantEssai
	mu.Lock()
	for _, c := range r.Cibles {
		if a := appareilParID(c.Appareil); a != nil {
			l = append(l, cible{a: a, contenu: c.Contenu, lumiere: r.Lumiere, texte: r.Texte, date: true, programme: true})
			avant = append(avant, &avantEssai{a: a, joue: a.Joue, dernier: a.Dernier, texte: a.texteJoue, allume: a.Allume, lumiere: a.Lumiere})
			a.Etape, a.Erreur, a.Code = "En attente", "", ""
		}
	}
	mu.Unlock()
	if len(l) == 0 {
		return "Choisissez au moins une guirlande."
	}
	stop := make(chan struct{})
	essai.Lock()
	essai.avant, essai.stop = avant, stop
	essai.Unlock()
	go func() {
		jouer(l, false)
		mu.Lock()
		for _, v := range avant {
			v.essaye = v.a.Joue
		}
		mu.Unlock()
		select {
		case <-stop:
		case <-time.After(dureeEssai):
			essai.Lock()
			if essai.stop == stop {
				essai.stop, essai.avant = nil, nil
			}
			essai.Unlock()
		}
		rendreEssai(avant)
	}()
	return ""
}

// arreterEssai remet les guirlandes comme avant, sans attendre la fin de la minute.
func arreterEssai() {
	essai.Lock()
	defer essai.Unlock()
	if essai.stop != nil {
		close(essai.stop)
		essai.stop, essai.avant = nil, nil
	}
}

func rendreEssai(avant []*avantEssai) {
	var l []cible
	var non []*Appareil
	mu.Lock()
	for _, v := range avant {
		switch {
		case !v.a.Allume || v.a.Joue != v.essaye || v.a.Dernier != v.dernier: // changée entre-temps, à la main ou par un horaire
		case v.allume && v.joue.Type != "":
			l = append(l, cible{a: v.a, contenu: v.joue, texte: v.texte, lumiere: v.lumiere, date: true, programme: true})
		default:
			if v.lumiere != v.a.Lumiere {
				v.a.LumiereARendre = v.lumiere
			}
			non = append(non, v.a)
		}
	}
	mu.Unlock()
	jouer(l, false)
	for _, a := range non {
		a.eteindre()
	}
}
