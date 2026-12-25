package main

import (
	"math"
	"strings"
	"testing"
)

func creationTest(motif, melange string) Creation {
	return Creation{Nom: "Essai", Duree: 6, Couches: []Couche{
		{Motif: "uni", Couleurs: []string{"#200010"}, Taille: 5, Sens: "haut", Force: 100, Melange: "normal"},
		{Motif: motif, Couleurs: []string{"#ff0000", "#00FF00", "#0000ff"}, Vitesse: 2, Taille: 4, Sens: "droite", Force: 80, Melange: melange},
	}}
}

// Chaque motif, sur chaque genre : des couleurs valides, du mouvement et une boucle sans saut.
func TestMotifs(t *testing.T) {
	preparerTest(t)
	m2 := imageTest(4)
	copy(m2.Points[16:], []byte{0, 0, 255, 255, 255, 0, 0, 255, 255, 255, 255, 255, 0, 255, 0, 255}) // un deuxième dessin, différent
	img, err := garderImage(m2)
	if err != nil {
		t.Fatal(err)
	}
	formes := map[string]forme{
		"arbre":     nouvelleForme("arbre", sapinSimule(120), "3d", false, false),
		"rideau":    nouvelleForme("rideau", rideauSimule(10, 12), "2d", false, false),
		"guirlande": nouvelleForme("guirlande", make([]coord, 50), "linear", false, false),
	}
	for i, m := range motifs {
		c := creationTest(m, melanges[i%len(melanges)])
		if m == "image" {
			c.Couches[1].Image = img
		}
		if m == "texte" {
			c.Couches[1].Texte = "Vive Noël"
		}
		if err := c.verifier(); err != nil {
			t.Fatal(m, err)
		}
		for g, f := range formes {
			e := c.effet(g)
			ecart := func(a, b float64) (s float64) {
				x, y := e.fn(f.leds, f.enr, a, 6, nil), e.fn(f.leds, f.enr, b, 6, nil)
				for k := range x {
					for v := range 3 {
						if math.IsNaN(x[k][v]) || x[k][v] < 0 || x[k][v] > 255.01 {
							t.Fatalf("%s sur %s : %v", m, g, x[k])
						}
						s += math.Abs(x[k][v] - y[k][v])
					}
				}
				return s / float64(len(x))
			}
			if d := ecart(0, 6); d > 0.5 {
				t.Errorf("%s sur %s : saut de %.1f en fin de boucle", m, g, d)
			}
			if d := ecart(0, 1.1); d < 0.5 {
				t.Errorf("%s sur %s : immobile", m, g)
			}
		}
	}
}

func TestCreations(t *testing.T) {
	preparerTest(t)
	f := &fausse{leds: 60, source: "3d", libre: 4000}
	a := brancher(t, f)
	c, err := garderCreation(creationTest("vague", "ajout"))
	if err != nil || !idPerso.MatchString(c.ID) || c.Couches[1].Couleurs[1] != "#00ff00" {
		t.Fatal(c, err)
	}
	if l := ligneAccordee("arbre/" + c.ID); len(l) != 3 || l["rideau"] != "rideau/"+c.ID {
		t.Error(l)
	}
	lancer := func(n int) {
		t.Helper()
		if err := jouer([]cible{{a: a, contenu: Contenu{"effet", "guirlande/" + c.ID}}}, false)[a.ID]; err != nil || len(a.Films) != n {
			t.Fatal(err, a.Films)
		}
	}
	lancer(1)
	lancer(1) // déjà dans la guirlande
	c.Couches[0].Couleurs = []string{"#000020"}
	if _, err := garderCreation(c); err != nil {
		t.Fatal(err)
	}
	lancer(2) // recette changée : film renvoyé
	charger()
	if len(cfg.Creations) != 1 || effetParID("rideau/"+c.ID) == nil {
		t.Fatal("perdue au redémarrage")
	}
	cfg.Playlists = []Playlist{{ID: "p", Etapes: []map[string]string{ligneAccordee("arbre/" + c.ID), {"arbre": "arbre/or", "rideau": "rideau/" + c.ID}}}}
	cfg.Regles = []Regle{{ID: "r", Cibles: []CibleRegle{{a.ID, Contenu{"effet", "arbre/" + c.ID}}}}}
	if err := oublierCreation(c.ID); err != nil {
		t.Fatal(err)
	}
	if p := cfg.Playlists[0].Etapes; len(p) != 1 || len(p[0]) != 1 || cfg.Regles[0].Cibles[0].Contenu.Type != "reprendre" || cfg.Appareils[0].Dernier.ID != "" || effetParID("arbre/"+c.ID) != nil {
		t.Error("encore utilisée", p, cfg.Regles[0].Cibles)
	}
	for nom, m := range map[string]func(*Creation){
		"nom":     func(c *Creation) { c.Nom = " " },
		"long":    func(c *Creation) { c.Nom = strings.Repeat("é", 41) },
		"vide":    func(c *Creation) { c.Couches = nil },
		"motif":   func(c *Creation) { c.Couches[0].Motif = "x" },
		"couleur": func(c *Creation) { c.Couches[0].Couleurs[0] = `red"` },
		"inconnu": func(c *Creation) { c.ID = "perso-0123456789" },
	} {
		x := creationTest("uni", "normal")
		m(&x)
		if _, err := garderCreation(x); err == nil {
			t.Error("accepté :", nom)
		}
	}
}
