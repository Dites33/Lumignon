package main

import (
	"slices"
	"testing"
)

func TestProduits(t *testing.T) {
	m, vus, nb := mots(), map[string]bool{}, map[string]int{}
	for _, e := range effets {
		if e.nouveau() {
			nb[e.Genre]++
		}
	}
	for _, p := range produits {
		for _, r := range p.Modeles {
			if vus[r] {
				t.Error("référence en double :", r)
			}
			vus[r] = true
			if g := genreTwinkly(r, "", "linear"); p.Marque == "twinkly" && p.Famille != fCordons && g != p.Genre {
				t.Errorf("%s : %s au lieu de %s", r, g, p.Genre)
			}
		}
		if nb[p.Genre] < 10 {
			t.Errorf("%s : %d effets conçus pour ce type", p.Nom, nb[p.Genre])
		}
		if _, ok := m[p.Famille]; !ok {
			t.Errorf("famille sans traduction : %q", p.Famille)
		}
		if !slices.Contains([]string{essaye, documente, communaute, probable, limite, nonPilote}, p.Etat) || len(p.Modeles) == 0 {
			t.Errorf("fiche incomplète : %+v", p)
		}
	}
	if len(produits) < 100 {
		t.Error(len(produits), "produits")
	}
}

func TestGenreTwinkly(t *testing.T) {
	for _, c := range [][4]string{{"TWS250STP-BEU", "", "3d", "arbre"}, {"TWS250STP", "", "2d", "rideau"}, {"TWC400STP", "", "linear", "guirlande"}, {"TWW400SPP-TEU", "", "3d", "rideau"},
		{"TWWT050SPP", "", "2d", "arbre"}, {"TWPL072", "", "2d", "guirlande"}, {"TWP500SPP", "", "", "arbre"}, {"TWI190STP", "", "2d", "guirlande"}, {"", "Mon rideau", "", "rideau"}} {
		if g := genreTwinkly(c[0], c[1], c[2]); g != c[3] {
			t.Errorf("%v : %s", c, g)
		}
	}
}

func TestMatrix(t *testing.T) {
	for _, c := range [][3]int{{480, 24, 20}, {500, 10, 50}, {400, 20, 20}, {210, 10, 21}} {
		if f := nouvelleForme("rideau", rideauSuppose(c[0]), "2d", false, false); f.C != c[1] || f.R != c[2] {
			t.Errorf("%d LED : %d × %d", c[0], f.C, f.R)
		}
	}
	if l, h := proportions(10, 50); h/l < 5.4 || h/l > 5.5 {
		t.Error("Matrix 500 :", l, h)
	}
}

// Une lampe d'une seule couleur ne reste ni noire ni figée avec les nouveaux effets.
func TestNouveauxSurUneLampe(t *testing.T) {
	for i := range effets {
		e := &effets[i]
		if e.Genre != "guirlande" || !e.nouveau() {
			continue
		}
		an := nouvelleAnimation(e, formeUnie(e, false), "", 4)
		noires, change, avant := 0, 0, [3]byte{}
		for k := range an.nb {
			c := rgb(an.suivante()[0])
			if max(c[0], c[1], c[2]) < 12 {
				noires++
			}
			if k > 0 && !proches(c, avant) {
				change++
			}
			avant = c
		}
		if noires*4 > an.nb || change == 0 {
			t.Errorf("%s : %d images noires, %d changements sur %d", e.ID, noires, change, an.nb)
		}
	}
}
