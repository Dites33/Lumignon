package main

import (
	"math"
	"math/rand"
	"testing"
)

// Un relevé fait au téléphone n'est jamais d'équerre : la grille doit quand même être retrouvée.
func TestGrilleIrreguliere(t *testing.T) {
	for _, g := range [][2]int{{20, 20}, {10, 21}, {30, 20}, {8, 25}} {
		C, R := g[0], g[1]
		for _, serpentin := range []bool{true, false} {
			rnd := rand.New(rand.NewSource(1))
			var l []coord
			for i := range C * R {
				c, r := i/R, i%R
				if serpentin && c%2 == 1 {
					r = R - 1 - r
				}
				x, y := float64(c)/float64(C-1), 1-float64(r)/float64(R-1)
				l = append(l, coord{X: x + 0.03*y + 0.4*(rnd.Float64()-0.5)/float64(C), Y: y + 0.6*(rnd.Float64()-0.5)/float64(R)})
			}
			for _, miroir := range []bool{false, true} {
				f := nouvelleForme("rideau", l, "2d", false, miroir)
				if f.C != C || f.R != R {
					t.Fatalf("%dx%d (serpentin %v) : grille %dx%d", C, R, serpentin, f.C, f.R)
				}
				for i, d := range f.leds {
					c, r := i/R, i%R
					if serpentin && c%2 == 1 {
						r = R - 1 - r
					}
					if miroir {
						c = C - 1 - c
					}
					if d.c != c || d.r != r || math.Abs(d.a-float64(c)/float64(C-1)) > 0.06 {
						t.Fatalf("%dx%d LED %d : %d,%d au lieu de %d,%d", C, R, i, d.c, d.r, c, r)
					}
				}
			}
		}
	}
	// Des positions sans ordre ne doivent pas donner une grille inventée.
	rnd := rand.New(rand.NewSource(2))
	d := make([]led, 400)
	for i := range d {
		d[i] = led{i: i, a: rnd.Float64(), h: rnd.Float64()}
	}
	if C, R := parFils(d); C != 0 {
		t.Errorf("grille %dx%d inventée", C, R)
	}
}

func TestTailleSupposee(t *testing.T) {
	for n, g := range map[int][2]int{210: {10, 21}, 400: {20, 20}, 600: {20, 30}} {
		if f := nouvelleForme("rideau", make([]coord, n), "linear", false, false); f.C != g[0] || f.R != g[1] || len(f.leds) != n {
			t.Errorf("%d LED : %dx%d", n, f.C, f.R)
		}
	}
}

// Sur 20 fils, au moins quatre lettres doivent tenir pour qu'un mot se lise.
func TestTexteLisible(t *testing.T) {
	for k, l := range police {
		for _, r := range l {
			if len(r) != len(l[0]) {
				t.Errorf("lettre %q de travers", k)
			}
		}
	}
	if n := largeurTexte("NOEL") * tailleTexte(20, 20); n > 20 {
		t.Errorf("NOEL prend %d fils", n)
	}
	if tailleTexte(60, 40) != 2 {
		t.Error("un très grand rideau doit garder de grandes lettres")
	}
	e, f := effetParID("rideau/texte"), nouvelleForme("rideau", rideauSimule(20, 20), "2d", false, false)
	if d := e.duree("Joyeux anniversaire à toute la famille", f); d < 30 || d > 60 {
		t.Errorf("durée du texte long : %v", d)
	}
}
