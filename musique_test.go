package main

import (
	"bytes"
	"net"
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
		noterSon(niveaux{1, 1, 1, 1, 1, 1, 1, 1})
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
