package main

import (
	"context"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func creationVive(vitesse int) Creation {
	return Creation{ID: "perso-0123456789", Nom: "Vif", Duree: 4, Couches: []Couche{
		{Motif: "bandes", Couleurs: []string{"#ffffff", "#000000", "#ff3000", "#000000"}, Vitesse: vitesse, Taille: 3, Sens: "haut", Force: 100, Melange: "normal"}}}
}

// clignotant change toutes les LED n fois par seconde, sans aucune transition.
func clignotant(n float64) *effet {
	return &effet{Genre: "guirlande", ID: "guirlande/flash", Nom: "Flash", Duree: 4, FPS: 20, recette: fmt.Sprint(n), fn: func(leds []led, enr bool, t, dur float64, s *state) []px {
		p := make([]px, len(leds))
		if fract(t*n) < 0.5 {
			for i := range p {
				p[i] = px{255, 255, 255, 0}
			}
		}
		return p
	}}
}

func TestMesureDesEclats(t *testing.T) {
	f := formeApercu("guirlande", 0)
	for _, n := range []float64{0.5, 1, 2, 4, 5, 10} {
		if e := animationReglee(clignotant(n), f, "", 20, 1).eclats(1); e < n-0.1 || e > max(1, n)+0.1 {
			t.Errorf("%g éclats par seconde mesurés %g", n, e)
		}
	}
}

// Aucun effet ne dépasse trois éclats par seconde en mode doux, et les effets calmes ne changent pas du tout.
func TestModeDoux(t *testing.T) {
	var l []*effet
	for i := range effets {
		if e := &effets[i]; e.Genre == "guirlande" || i%4 == 0 {
			l = append(l, e)
		}
	}
	for _, n := range []float64{4, 5, 10} {
		l = append(l, clignotant(n))
	}
	for _, v := range []int{4, 7, 10} {
		c := creationVive(v)
		for _, g := range genres {
			e := c.effet(g.ID)
			l = append(l, &e)
		}
	}
	calmes, changes := 0, 0
	for _, e := range l {
		formes := []forme{formeApercu(e.Genre, 210)}
		if e.Genre == "guirlande" {
			formes = append(formes, formeUnie(e, false))
		}
		for _, f := range formes {
			gain := 1.0
			if f.uni {
				gain = gainUni(e, f, "", 20)
			}
			for _, vit := range []float64{1, 2} {
				r := calmer(e, f, "", vit)
				if r.vit == 1 && !r.lisser {
					calmes++
				} else {
					changes++
				}
				if n := animationDouce(e, f, "", 20, vit, true).eclats(gain); n > eclatsMax {
					t.Errorf("%s à %g, uni %v : %g éclats, %+v", e.ID, vit, f.uni, n, r)
				}
			}
		}
	}
	if calmes < 60 || changes < 15 {
		t.Errorf("%d calmes, %d adoucis", calmes, changes)
	}
}

func TestLissageGardeLaLumiere(t *testing.T) {
	l := nouveauLissage(20, false)
	haut := 0.0
	for i := range 40 {
		p := l.appliquer([]px{{255 * float64(i/2%2)}})
		haut = max(haut, p[0][0])
	}
	if haut < 250 {
		t.Errorf("lumière au plus à %g", haut)
	}
}

func TestAdoucirCreation(t *testing.T) {
	c := creationVive(10)
	ctx := context.Background()
	_, n, _ := c.jauger(ctx, false)
	d, m, err := c.jauger(ctx, true)
	if err != nil || n <= eclatsMax || m > eclatsMax || d.Duree <= c.Duree || c.Couches[0].Vitesse != 10 {
		t.Errorf("%g puis %g : %+v", n, m, d)
	}
}

// Seuls les effets adoucis demandent un nouveau film.
func TestFilmsDoux(t *testing.T) {
	preparerTest(t)
	f := &fausse{leds: 100, source: "3d", libre: 5000}
	s := httptest.NewServer(f)
	defer s.Close()
	a := inscrire(sonder(strings.TrimPrefix(s.URL, "http://")))
	a.rejoindre()
	publierCreations([]Creation{creationVive(10)})
	vif, calme := Contenu{"effet", "arbre/perso-0123456789"}, Contenu{"effet", effets[0].ID}
	jouerTout := func() int {
		lancerTest(t, a, calme)
		lancerTest(t, a, vif)
		return f.envois
	}
	if n := jouerTout(); n != 2 {
		t.Fatalf("%d films", n)
	}
	modeDoux.Store(true)
	defer modeDoux.Store(false)
	if n := jouerTout(); n != 3 {
		t.Errorf("%d films, un seul devait changer", n)
	}
	modeDoux.Store(false)
	if n := jouerTout(); n != 3 {
		t.Errorf("%d films : l'ancien devait resservir", n)
	}
	modeDoux.Store(true)
	rejouer()
	for fin := time.Now().Add(5 * time.Second); f.dernierJournal() != "mode movie" && time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
	}
	mu.Lock()
	defer mu.Unlock()
	if a.Joue != vif || a.Erreur != "" || !slices.Contains([]string{"arbre", "rideau"}, a.Genre) {
		t.Errorf("%+v", vue(a))
	}
}

func (f *fausse) dernierJournal() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.journal) == 0 {
		return ""
	}
	return f.journal[len(f.journal)-1]
}

// Un son qui bat dix fois par seconde ne fait pas clignoter les lampes en mode doux.
func TestMusiqueDouce(t *testing.T) {
	for _, g := range genres {
		formes := []forme{formeApercu(g.ID, 210)}
		if g.ID == "guirlande" {
			formes = append(formes, formePoints(false))
		}
		for _, f := range formes {
			l := nouveauLissage(20, f.uni)
			e := &effet{Genre: g.ID, ID: g.ID + "/son", Duree: 10, FPS: 20, fn: func(leds []led, enr bool, t, dur float64, s *state) []px {
				var n niveaux
				if int(t*20+0.5)%2 == 0 {
					n = niveaux{1, 1, 1}
				}
				return l.appliquer(dessinerMusique(g.ID, f, n, t))
			}}
			gain := 1.0
			if f.uni {
				gain = 1.8
			}
			if n := animationReglee(e, f, "", 20, 1).eclats(gain); n > eclatsMax {
				t.Errorf("%s, uni %v : %g éclats", g.ID, f.uni, n)
			}
		}
	}
}
