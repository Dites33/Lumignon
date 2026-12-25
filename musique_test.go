package main

import (
	"bytes"
	"errors"
	"math"
	"net"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestTramesDirect(t *testing.T) {
	l := tramesDirect([]byte("jeton678"), make([]byte, 400*4))
	if len(l) != 2 || len(l[0]) != 912 || len(l[1]) != 712 || l[1][11] != 1 || !bytes.Equal(l[0][:12], append([]byte("\x03jeton678"), 0, 0, 0)) {
		t.Errorf("%d trames, % x", len(l), l[0][:12])
	}
}

func TestMusique(t *testing.T) {
	preparerTest(t)
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	portDirect = c.LocalAddr().(*net.UDPAddr).Port
	var recues, eclat atomic.Int64
	go func() {
		b := make([]byte, 2048)
		for {
			n, _, err := c.ReadFromUDP(b)
			if err != nil {
				return
			}
			s := int64(0)
			for _, v := range b[12:n] {
				s += int64(v)
			}
			recues.Add(1)
			eclat.Store(s)
		}
	}()
	f := &fausse{leds: 100, source: "3d", libre: 4000}
	a := brancher(t, f)
	jouer([]cible{{a: a, contenu: Contenu{"effet", "arbre/or"}}}, false)
	if err := jouer([]cible{{a: a, contenu: Contenu{Type: "musique"}}}, false)[a.ID]; err != nil || f.mode != "rt" {
		t.Fatalf("%v, %s", err, f.mode)
	}
	time.Sleep(300 * time.Millisecond)
	calme := eclat.Load()
	for range 8 {
		sonPage.noter(niveaux{1, 1, 1, 1, 1, 1, 1, 1})
		time.Sleep(50 * time.Millisecond)
	}
	if n := recues.Load(); n < 8 || eclat.Load() < 5*calme {
		t.Errorf("%d images, %d puis %d", n, calme, eclat.Load())
	}
	if a.Dernier.ID != "arbre/or" {
		t.Error("« Reprendre » oublié")
	}
	jouer([]cible{{a: a, contenu: Contenu{Type: "reprendre"}}}, false)
	time.Sleep(60 * time.Millisecond)
	n := recues.Load()
	time.Sleep(200 * time.Millisecond)
	if recues.Load() != n || f.mode != "movie" || a.Joue.ID != "arbre/or" {
		t.Errorf("pas arrêtée : %s", f.mode)
	}
	jouer([]cible{{a: a, contenu: Contenu{Type: "musique"}}}, false)
	a.eteindre()
	if f.mode != "off" {
		t.Error("pas éteinte")
	}
}

func TestAnalyse(t *testing.T) {
	for i, hz := range []float64{70, 800, 5500} {
		a := &analyseur{taux: 48000}
		ech := make([]float64, 2400)
		var n niveaux
		for tour := range 6 {
			for k := range ech {
				ech[k] = 0
				for h := hz; h < hz*[]float64{1.1, 1.6, 1.7}[i]; h += 100 { // la bande aiguë est large : plusieurs notes
					ech[k] += 0.05 * math.Sin(2*math.Pi*h*float64(tour*2400+k)/48000)
				}
			}
			a.ajouter(ech)
			n = a.mesurer()
		}
		if veut := []int{0, 4, 7}[i]; slices.Max(n[:]) != n[veut] || n[veut] < 0.9 {
			t.Errorf("%v Hz : %.2f", hz, n)
		}
		for range 20 {
			a.ajouter(make([]float64, 2400))
			n = a.mesurer()
		}
		if n != (niveaux{}) {
			t.Errorf("silence : %v", n)
		}
	}
	if x := melanger([]byte{0, 0x40, 0, 0xC0, 0, 0x40, 0, 0x40}, 2, 16, false); x[0] != 0 || x[1] != 0.5 {
		t.Error(x)
	}
	if x := melanger([]byte{0, 0, 0xC0}, 1, 24, false); x[0] != -0.5 {
		t.Error(x)
	}
	if x := melanger([]byte{0, 0, 0, 0x3F}, 1, 32, true); x[0] != 0.5 {
		t.Error(x)
	}
}

func TestRetard(t *testing.T) {
	var e filSonore
	e.noter(niveaux{1})
	if n, recu := e.lire(80 * time.Millisecond); n[0] != 0 || recu.IsZero() {
		t.Error("trop tôt", n, recu)
	}
	time.Sleep(100 * time.Millisecond)
	e.noter(niveaux{0.5})
	if n, _ := e.lire(80 * time.Millisecond); n[0] != 1 {
		t.Error("retard", n)
	}
	if n, _ := e.lire(0); n[0] != 0.5 {
		t.Error("direct", n)
	}
}

func TestSonDuPC(t *testing.T) {
	preparerTest(t)
	vrai := capterPC
	defer func() { capterPC = vrai }()
	var ouvertes, total atomic.Int32
	capterPC = func(stop chan struct{}, pret chan<- error) {
		ouvertes.Add(1)
		total.Add(1)
		pret <- nil
		<-stop
		ouvertes.Add(-1)
	}
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	portDirect = c.LocalAddr().(*net.UDPAddr).Port
	a, b := brancher(t, &fausse{leds: 50, source: "3d", libre: 4000}), brancher(t, &fausse{leds: 50, source: "linear", libre: 4000})
	pc := Contenu{Type: "musique", ID: "pc"}
	for id, err := range jouer([]cible{{a: a, contenu: pc}, {a: b, contenu: pc}}, false) {
		if err != nil {
			t.Fatal(id, err)
		}
	}
	if total.Load() != 1 || ouvertes.Load() != 1 {
		t.Error("une seule capture attendue", total.Load())
	}
	a.eteindre()
	if ouvertes.Load() != 1 {
		t.Error("la seconde guirlande écoute encore")
	}
	b.eteindre()
	if ouvertes.Load() != 0 {
		t.Error("capture encore ouverte")
	}
	capterPC = func(_ chan struct{}, pret chan<- error) { pret <- errors.New("Rien à jouer.") }
	if err := jouer([]cible{{a: a, contenu: pc}}, false)[a.ID]; err == nil || capture.suivie != 0 {
		t.Error("refus attendu")
	}
	if err := jouer([]cible{{a: a, contenu: Contenu{Type: "musique", ID: "x"}}}, false)[a.ID]; err == nil {
		t.Error("source inconnue acceptée")
	}
}
