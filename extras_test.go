package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func imageTest(n int) Image {
	m := Image{L: 2, H: 2, N: n, Points: make([]byte, 16*n)}
	for i := range n {
		copy(m.Points[i*16:], []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 0, 0, 0, 0}) // rouge, vert ; bleu, vide
	}
	return m
}

func TestImagesEtPartage(t *testing.T) {
	preparerTest(t)
	id, err := garderImage(imageTest(1))
	if err != nil {
		t.Fatal(err)
	}
	c := creationTest("image", "normal")
	c.Couches[1].Image, c.Couches[1].Taille, c.Couches[1].Vitesse, c.Couches[1].Force = id, 10, 0, 100
	if c, err = garderCreation(c); err != nil {
		t.Fatal(err)
	}
	f := nouvelleForme("rideau", rideauSimule(11, 16), "2d", false, false)
	p := effetParID("rideau/"+c.ID).fn(f.leds, f.enr, 0, 6, nil)
	for i, l := range f.leds {
		if veut := map[[2]int]int{{0, 0}: 0, {10, 0}: 1, {0, 15}: 2}; l.c%10 == 0 && l.r%15 == 0 {
			if v, ok := veut[[2]int{l.c, l.r}]; ok && p[i][v] < 250 {
				t.Errorf("coin %d,%d : %v", l.c, l.r, p[i])
			} else if !ok && p[i][0] != 32 { // point vide : la couche du dessous
				t.Errorf("transparence : %v", p[i])
			}
		}
	}
	// Une image pleine couvre tout le rideau, sans être étirée.
	m := imageTest(1)
	m.Points[15] = 255
	f = nouvelleForme("rideau", rideauSimule(20, 20), "2d", false, false)
	for _, l := range f.leds {
		if _, a := (&calque{Couche: Couche{Motif: "image", Taille: 10}, img: &m}).dessin(l, "rideau", 0); a < 0.99 {
			t.Fatalf("LED %d,%d hors de l'image", l.c, l.r)
		}
	}
	// Un aller-retour par un fichier, sur un autre PC.
	b, _ := json.Marshal(exporterCreation(c.ID))
	preparerTest(t)
	imagesLues = map[string]*Image{}
	var q partage
	if err := json.Unmarshal(b, &q); err != nil {
		t.Fatal(err)
	}
	r, err := importerCreation(q)
	if err != nil || r.ID == c.ID || r.Couches[1].Image != id {
		t.Fatal(r, err)
	}
	imagesLues = map[string]*Image{}
	charger()
	if len(cfg.Creations) != 1 {
		t.Fatal("image perdue au redémarrage")
	}
	if err := oublierCreation(r.ID); err != nil {
		t.Fatal(err)
	}
	charger()
	if l, _ := filepath.Glob(filepath.Join(dossierImages(), "*")); len(l) != 0 {
		t.Error("image orpheline", l)
	}
	for nom, m := range map[string]func(*partage){
		"autre":   func(p *partage) { p.Lumignon = "x" },
		"image":   func(p *partage) { p.Images = nil },
		"points":  func(p *partage) { x := imageTest(1); x.L = 30; p.Images = map[string]Image{id: x} },
		"couches": func(p *partage) { p.Creation.Couches = make([]Couche, 9) },
	} {
		var x partage
		json.Unmarshal(b, &x)
		m(&x)
		if _, err := importerCreation(x); err == nil {
			t.Error("accepté :", nom)
		}
	}
	if lireImage("../config") != nil {
		t.Error("chemin accepté")
	}
	if _, err := os.Stat(filepath.Join(dossier, "config.json")); err != nil {
		t.Error(err)
	}
}

func TestVitesseEtCouleurs(t *testing.T) {
	preparerTest(t)
	fs := &fausse{leds: 40, source: "3d", libre: 4000}
	a := brancher(t, fs)
	e := effetParID("arbre/or") // 12 s à 20 images par seconde
	f := nouvelleForme("arbre", sapinSimule(40), "3d", false, false)
	for _, x := range []struct {
		vitesse, images int
		duree           float64
	}{{100, 20, 12}, {200, 30, 6}, {50, 10, 24}} {
		a.Vitesse = x.vitesse
		v, s := a.rendu(e)
		fps := min(30, int(math.Round(20*v)))
		if _, nb := filmRegle(e, f, "", false, 1, fps, v, s, false); fps != x.images || math.Abs(float64(nb)/float64(fps)-x.duree) > 0.1 {
			t.Errorf("vitesse %d : %d images à %d", x.vitesse, nb, fps)
		}
	}
	a.Vitesse = 200
	if v, _ := a.rendu(effetParID("arbre/decompte")); v != 1 {
		t.Error("compte à rebours accéléré")
	}
	a.Vitesse, a.Saturation = 100, 100
	origine := (&twinkly{}).signature(a, e, "", 20)
	a.Vitesse, a.Saturation = 0, 0
	if (&twinkly{}).signature(a, e, "", 20) != origine {
		t.Error("films d'origine à recharger pour rien")
	}
	if a.Saturation = 150; (&twinkly{}).signature(a, e, "", 20) == origine {
		t.Error("nouveau réglage ignoré")
	}
	q := px{200, 100, 50, 40}
	if fort, pale := saturer(q, 1.5), saturer(q, 0.5); math.Abs(fort[0]-200) > 0.1 || fort[2] >= 50 || fort[3] >= 40 || pale[2] <= 50 {
		t.Error(fort, pale)
	}
	if g := saturer(px{80, 80, 80, 0}, 1.5); math.Abs(g[1]-80) > 0.1 {
		t.Error("gris modifié", g)
	}
}

func TestBlancs(t *testing.T) {
	for s, ok := range map[string]bool{"#a0B1c2": true, "k2700": true, "k1500": false, "k9000": false, "k27000": false, "2700": false} {
		if couleurValide(s) != ok {
			t.Error(s)
		}
	}
	chaud, froid := octets(blanc(2700)), octets(blanc(6500))
	if chaud[1] < 160 || chaud[1] > 175 || chaud[2] < 75 || chaud[2] > 100 || froid[2] < 245 {
		t.Error(chaud, froid)
	}
}

func TestEssai(t *testing.T) {
	preparerTest(t)
	dureeEssai = 150 * time.Millisecond
	defer func() { dureeEssai = time.Minute }()
	a, b := brancher(t, &fausse{leds: 30, source: "3d", libre: 4000}), brancher(t, &fausse{leds: 30, source: "linear", libre: 4000})
	jouer([]cible{{a: a, contenu: Contenu{"effet", "arbre/or"}}}, false)
	b.eteindre()
	b.Dernier = Contenu{}
	r := Regle{Lumiere: 40, Cibles: []CibleRegle{{a.ID, Contenu{"couleur", "k3000"}}, {b.ID, Contenu{"couleur", "#ff0000"}}}}
	attendreQue := func(quoi string, f func() bool) {
		t.Helper()
		for range 200 {
			mu.Lock()
			ok := f()
			mu.Unlock()
			if ok {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(quoi, a.Joue, a.Allume, b.Joue, b.Allume)
	}
	if msg := essayerRegle(r); msg != "" {
		t.Fatal(msg)
	}
	attendreQue("pas lancé", func() bool { return a.Joue.ID == "k3000" && b.Allume && a.Lumiere == 40 })
	attendreQue("pas rendu", func() bool { return a.Joue.ID == "arbre/or" && !b.Allume && a.Lumiere != 40 })
	if a.Dernier.ID != "arbre/or" || b.Dernier.Type != "" || essaiEnCours() {
		t.Error("« Reprendre » modifié", a.Dernier, b.Dernier)
	}
	// Un effet choisi pendant l'essai reste.
	dureeEssai = time.Minute
	essayerRegle(r)
	attendreQue("pas relancé", func() bool { return a.Joue.ID == "k3000" && b.Allume })
	time.Sleep(50 * time.Millisecond)
	jouer([]cible{{a: a, contenu: Contenu{"effet", "arbre/neige"}}}, false)
	arreterEssai()
	attendreQue("pas arrêté", func() bool { return !b.Allume })
	time.Sleep(50 * time.Millisecond)
	if a.Joue.ID != "arbre/neige" {
		t.Error("choix manuel écrasé", a.Joue)
	}
}

// Chaque module lié à l'exe a sa licence dans l'application.
func TestLicences(t *testing.T) {
	l, _ := os.ReadFile("ui/licences.txt")
	m, _ := os.ReadFile("go.mod")
	for _, x := range regexp.MustCompile(`(?m)^\t(\S+) v`).FindAllStringSubmatch(string(m), -1) {
		if x[1] != "github.com/godbus/dbus/v5" && !strings.Contains(string(l), x[1]) { // dbus : Linux seulement
			t.Error("licence absente :", x[1])
		}
	}
}
