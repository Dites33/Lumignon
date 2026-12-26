package main

import (
	"fmt"
	"testing"
	"time"
)

// jusqua attend qu'une condition devienne vraie, deux secondes au plus.
func jusqua(t *testing.T, quoi string, f func() bool) {
	t.Helper()
	for fin := time.Now().Add(2 * time.Second); !f(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(fin) {
			t.Fatal("attendu en vain : ", quoi)
		}
	}
}

func TestBoutonsIkea(t *testing.T) {
	preparerMarques(t)
	pp, rr, mm := pauseSocket, repetition, minuteDeclencheur
	pauseSocket, repetition, minuteDeclencheur = 20*time.Millisecond, 0, 400*time.Millisecond
	d := fauxIkea(t)
	d.bouton.Store(true)
	a := ajouterTest(t, "ikea", "127.0.0.1")
	veillerIkea()
	t.Cleanup(func() {
		cfg.Appareils = nil
		veillerIkea()
		close(d.annonces)
		time.Sleep(30 * time.Millisecond)
		pauseSocket, repetition, minuteDeclencheur = pp, rr, mm
	})
	jusqua(t, "la connexion", func() bool { _, _, ok := etatCommandes(); return ok })
	l, _, _ := etatCommandes()
	if len(l) != 3 || l[0].Type != "bouton" || l[1].Pile != 8 || l[2].Type != "ouverture" {
		t.Fatalf("%+v", l)
	}
	appui := func(id, type_, reste string) {
		d.annonces <- fmt.Sprintf(`{"type":%q,"data":{"id":%q,%s}}`, type_, id, reste)
	}
	joue := func(s string) func() bool {
		return func() bool { mu.Lock(); defer mu.Unlock(); return a.Allume && a.Joue.ID == s && a.Etape == "" }
	}
	eteinte := func() bool { mu.Lock(); defer mu.Unlock(); return !a.Allume }
	regle := func(id, source, geste, action, contenu string, duree int) Declencheur {
		return Declencheur{ID: id, Active: true, Source: source, Geste: geste, Action: action, Duree: duree, Cibles: []CibleRegle{{a.ID, Contenu{"couleur", contenu}}}}
	}
	cfg.Declencheurs = []Declencheur{regle("a", "ff_1", "simple", "basculer", "#ff0000", 0), regle("b", "gg_1", "mouvement", "jouer", "#00ff00", 1), regle("c", "hh_1", "ouvert", "eteindre", "#00ff00", 0)}
	if err := verifierDeclencheurs(cfg.Declencheurs); err != nil {
		t.Fatal(err)
	}
	// Un appui allume, le suivant éteint.
	appui("ff_1", "remotePressEvent", `"clickPattern":"singlePress"`)
	jusqua(t, "le rouge", joue("#ff0000"))
	time.Sleep(30 * time.Millisecond)
	appui("ff_1", "remotePressEvent", `"clickPattern":"doublePress"`) // rien de prévu
	appui("ff_1", "remotePressEvent", `"clickPattern":"singlePress"`)
	jusqua(t, "l'extinction", eteinte)
	// La connexion se ferme : elle revient toute seule.
	d.annonces <- "fin"
	time.Sleep(60 * time.Millisecond)
	jusqua(t, "la reconnexion", func() bool { _, _, ok := etatCommandes(); return ok })
	// Un mouvement allume pour un moment ; isOn seul ne compte pas quand le capteur sait dire isDetected.
	appui("ff_1", "remotePressEvent", `"clickPattern":"singlePress"`)
	jusqua(t, "le rouge", joue("#ff0000"))
	appui("gg_1", "deviceStateChanged", `"attributes":{"isOn":true}`)
	time.Sleep(50 * time.Millisecond)
	if !joue("#ff0000")() {
		t.Error("isOn pris pour un mouvement")
	}
	appui("gg_1", "deviceStateChanged", `"attributes":{"isDetected":true}`)
	jusqua(t, "le vert", joue("#00ff00"))
	debut := time.Now()
	time.Sleep(250 * time.Millisecond)
	appui("gg_1", "deviceStateChanged", `"attributes":{"isDetected":true}`) // prolonge
	jusqua(t, "le retour au rouge", joue("#ff0000"))
	if x := time.Since(debut); x < 600*time.Millisecond {
		t.Error("pas prolongé :", x)
	}
	if a.Dernier.ID != "#ff0000" {
		t.Error("« Reprendre » a changé")
	}
	// Changée à la main pendant ce temps : elle garde le choix.
	appui("gg_1", "deviceStateChanged", `"attributes":{"isDetected":true}`)
	jusqua(t, "le vert", joue("#00ff00"))
	lancerTest(t, a, Contenu{"couleur", "#0000ff"})
	time.Sleep(500 * time.Millisecond)
	if !joue("#0000ff")() {
		t.Error("choix à la main perdu")
	}
	appui("hh_1", "deviceStateChanged", `"attributes":{"isOpen":true}`)
	jusqua(t, "l'extinction", eteinte)
	if _, g, _ := etatCommandes(); g.ID != "hh_1" || g.Geste != "ouvert" {
		t.Error(g)
	}
	for _, x := range []Declencheur{{Source: "", Geste: "simple", Action: "jouer"}, {Source: "x", Geste: "autre", Action: "jouer"}, {Source: "x", Geste: "simple", Action: "rm"}} {
		if verifierDeclencheurs([]Declencheur{x}) == nil {
			t.Errorf("accepté : %+v", x)
		}
	}
}

func TestBlancSoleil(t *testing.T) {
	jour := func(h, m int) time.Time { return time.Date(2026, 6, 1, h, m, 0, 0, time.Local) }
	for _, c := range []struct{ h, m, k int }{{3, 0, 2200}, {6, 0, 2200}, {13, 0, 5000}, {20, 0, 2200}, {23, 0, 2200}, {9, 30, 4300}} {
		if k := kelvinsAu(jour(c.h, c.m), jour(6, 0), jour(20, 0), 2200, 5000); k != c.k {
			t.Errorf("%d h %d : %d K", c.h, c.m, k)
		}
	}
	preparerMarques(t)
	d := fauxIkea(t)
	d.bouton.Store(true)
	ajouterTest(t, "ikea", "127.0.0.1")
	a := cfg.Appareils[1] // blanc réglable
	kelvinsSoleil.Store(2300)
	lancerTest(t, a, contenuSoleil)
	n, _ := d.blanche.recu()
	suivreSoleil(jour(13, 30)) // sans lieu : 7 h à 20 h, le plus froid à 13 h 30
	jusqua(t, "le blanc de midi", func() bool { k, x := d.blanche.recu(); return k == n+1 && string(x) == `{"colorTemperature":4000}` })
	time.Sleep(20 * time.Millisecond)
	suivreSoleil(jour(13, 35))
	time.Sleep(50 * time.Millisecond)
	if k, _ := d.blanche.recu(); k != n+1 {
		t.Error("ordre inutile")
	}
	// Éteinte ailleurs : elle le reste.
	d.blanche.mu.Lock()
	d.blanche.allumee = false
	d.blanche.mu.Unlock()
	suivreSoleil(jour(2, 0))
	jusqua(t, "l'oubli", func() bool { mu.Lock(); defer mu.Unlock(); return !a.Allume })
	if d.blanche.allume() {
		t.Error("rallumée par le soleil")
	}
}
