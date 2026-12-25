package main

import (
	"strings"
	"testing"
)

func creationTexte(s string, vitesse int) Creation {
	c := creationTest("texte", "normal")
	c.Couches[1].Texte, c.Couches[1].Vitesse, c.Couches[1].Force = s, vitesse, 100
	return c
}

func TestCreationTexte(t *testing.T) {
	preparerTest(t)
	for _, s := range []string{"", "   ", strings.Repeat("A", 81)} {
		if c := creationTexte(s, 3); c.verifier() == nil {
			t.Errorf("texte %q accepté", s)
		}
	}
	// Immobile : « NOEL » est entier et centré, une couleur par lettre.
	c := creationTexte("Noël", 0)
	if err := c.verifier(); err != nil {
		t.Fatal(err)
	}
	f := nouvelleForme("rideau", rideauSimule(20, 20), "2d", false, false)
	e := c.effet("rideau")
	n, gauche, droite := 0, 20, 0
	for i, p := range e.fn(f.leds, f.enr, 1, e.Duree, nil) {
		if p[0] > 200 || p[1] > 200 || p[2] > 200 {
			n, gauche, droite = n+1, min(gauche, f.leds[i].c), max(droite, f.leds[i].c)
		}
	}
	veut := 0
	for _, l := range "NOEL" {
		for _, r := range police[byte(l)] {
			veut += strings.Count(r, "#")
		}
	}
	if n != veut || gauche < 1 || droite > 18 {
		t.Errorf("%d points au lieu de %d, des fils %d à %d", n, veut, gauche, droite)
	}
	// Un long texte rallonge la boucle d'un nombre entier de fois, sans dépasser une centaine de secondes.
	for _, v := range []int{1, 3, 10} {
		c = creationTexte(strings.Repeat("BONNE ANNEE ", 6), v)
		if d := c.effet("rideau").Duree; d <= 6 || d > 100 || int(d)%6 != 0 {
			t.Errorf("vitesse %d : boucle de %v s", v, d)
		}
		if d := c.effet("arbre").Duree; d != 6 {
			t.Errorf("sapin : boucle de %v s", d)
		}
	}
	// Le texte voyage avec l'effet partagé.
	c, err := garderCreation(creationTexte("Vive nous", 3))
	if err != nil {
		t.Fatal(err)
	}
	if r, err := importerCreation(*exporterCreation(c.ID)); err != nil || r.Couches[1].Texte != "Vive nous" {
		t.Error(r, err)
	}
}
