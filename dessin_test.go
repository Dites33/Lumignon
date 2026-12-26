package main

import (
	"math"
	"testing"
)

// Un dessin à la taille de la guirlande : chaque point garde sa couleur exacte sur sa LED.
func TestDessinSurGrille(t *testing.T) {
	preparerTest(t)
	for _, g := range []struct {
		genre string
		L, H  int
		f     forme
	}{{"rideau", 20, 20, nouvelleForme("rideau", rideauSimule(20, 20), "2d", false, false)}, {"rideau", 10, 21, nouvelleForme("rideau", rideauSimule(10, 21), "2d", false, false)},
		{"guirlande", 100, 1, nouvelleForme("guirlande", make([]coord, 100), "linear", false, false)}} {
		m := Image{L: g.L, H: g.H, N: 1, Points: make([]byte, g.L*g.H*4)}
		for i := range g.L * g.H {
			copy(m.Points[i*4:], []byte{byte(i * 7), byte(i * 13), byte(i * 29), 255})
		}
		id, err := garderImage(m)
		if err != nil {
			t.Fatal(err)
		}
		c := Creation{Nom: "Dessin", Duree: 4, Couches: []Couche{{Motif: "image", Image: id, Grille: true, Couleurs: []string{"#ffffff"}, Taille: 10, Sens: "haut", Force: 100, Melange: "normal"}}}
		if err := c.verifier(); err != nil {
			t.Fatal(err)
		}
		p := c.dessin(g.genre)(g.f.leds, false, 0, 4, nil)
		for i, d := range g.f.leds {
			k := i
			if g.genre == "rideau" {
				k = d.r*g.L + d.c
			}
			for j := range 3 {
				if math.Abs(p[i][j]-float64(m.Points[k*4+j])) > 0.01 {
					t.Fatalf("%s %d×%d, LED %d : %v", g.genre, g.L, g.H, i, p[i])
				}
			}
		}
	}
	for _, m := range []Image{{L: 251, H: 1, N: 1}, {L: 33, H: 32, N: 1}, {L: 0, H: 9, N: 1}} {
		m.Points = make([]byte, m.L*m.H*4)
		if m.valide() {
			t.Errorf("accepté : %d×%d", m.L, m.H)
		}
	}
}
