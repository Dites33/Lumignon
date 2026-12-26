package main

import (
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// dessinCadran rend le texte en caractères, pour le voir d'un coup d'œil avec -v.
func dessinCadran(txt string, C, R int) (string, int) {
	kx, ky := proportions(C, R)
	k := nouveauCadran(txt, C, R, kx, ky)
	var b strings.Builder
	n := 0
	for r := range R {
		for c := range C {
			if _, ok := k.allume(c, r, true); ok {
				b.WriteByte('#')
				n++
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String(), n
}

func TestCadran(t *testing.T) {
	for _, g := range [][2]int{{20, 20}, {10, 21}, {24, 20}, {10, 50}, {32, 8}, {16, 16}} {
		vus := map[string]string{}
		for _, txt := range []string{"10:08", "23:59", "7", "10", "6J", "12T"} {
			s, n := dessinCadran(txt, g[0], g[1])
			t.Logf("%s sur %v\n%s", txt, g, s)
			if n < 5 {
				t.Errorf("%s sur %v : illisible", txt, g)
			}
			if vus[s] != "" {
				t.Errorf("%s et %s identiques sur %v", txt, vus[s], g)
			}
			vus[s] = txt
		}
	}
}

func TestChiffres(t *testing.T) {
	fr := "fr"
	langueAffichee.Store(&fr)
	for _, c := range []struct {
		d       time.Duration
		rebours bool
		veut    string
	}{{0, false, "00:00"}, {83 * time.Second, false, "01:23"}, {3*time.Hour + 7*time.Minute, false, "03:07"}, {100 * time.Hour, false, "4J"},
		{9500 * time.Millisecond, true, "10"}, {time.Second, true, "1"}, {-time.Second, true, "00:00"}, {61 * time.Second, true, "01:01"},
		{23 * time.Hour, true, "23:00"}, {5*24*time.Hour + 13*time.Hour, true, "6J"}, {5000 * 24 * time.Hour, true, "999J"}} {
		if s := chiffres(c.d, c.rebours); s != c.veut {
			t.Errorf("%v : %s au lieu de %s", c.d, s, c.veut)
		}
	}
	for _, r := range []string{"", "@", "=", "@x", "=-4", "@99999999999999999999"} {
		if x := reglageDepart(effetParID("rideau/chrono"), r); !strings.HasPrefix(x, "@") || len(x) != 14 {
			t.Errorf("%q devient %q", r, x)
		}
	}
	for s, veut := range map[string]bool{"+600": true, "+0": false, "+x": false, "2027-01-01T00:00": true, "2027-13-01T00:00": false, "": false} {
		if butValide(s) != veut {
			t.Error(s)
		}
	}
}

// L'heure part en direct vers la guirlande, sans film, et s'arrête avec l'effet suivant.
func TestCompteurTwinkly(t *testing.T) {
	preparerTest(t)
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	portDirect = c.LocalAddr().(*net.UDPAddr).Port
	var recues atomic.Int64
	go func() {
		b := make([]byte, 2048)
		for {
			if _, _, err := c.ReadFromUDP(b); err != nil {
				return
			}
			recues.Add(1)
		}
	}()
	f := &fausse{leds: 400, source: "2d", libre: 4000}
	a := brancher(t, f)
	a.Genre = "rideau"
	for _, id := range []string{"rideau/heure", "rideau/chrono=83", "rideau/rebours"} {
		n := recues.Load()
		lancerTest(t, a, Contenu{"effet", id})
		time.Sleep(400 * time.Millisecond)
		if f.mode != "rt" || recues.Load() < n+4 || a.Joue.ID != id || len(f.films) != 0 {
			t.Errorf("%s : mode %s, %d trames, %d films", id, f.mode, recues.Load()-n, len(f.films))
		}
	}
	p, err := preparerPiste(a, Contenu{"effet", "rideau/chrono=83"})
	if err != nil || p.reglage != "=83" {
		t.Error(p.reglage, err)
	}
	// Une création avec l'heure suit le même chemin sur un rideau ; ailleurs, elle reste un film.
	x := creationTest("compteur", "normal")
	x.Couches[1].Compteur, x.Couches[1].But = "rebours", "+90"
	x, err = garderCreation(x)
	if err != nil {
		t.Fatal(err)
	}
	if !effetParID("rideau/"+x.ID).direct() || effetParID("arbre/"+x.ID).direct() {
		t.Error("création mal classée")
	}
	lancerTest(t, a, Contenu{"effet", "arbre/" + x.ID})
	if f.mode != "rt" {
		t.Error(f.mode)
	}
	lancerTest(t, a, Contenu{"effet", "rideau/neige"})
	time.Sleep(50 * time.Millisecond)
	n := recues.Load()
	time.Sleep(250 * time.Millisecond)
	if f.mode != "movie" || recues.Load() != n {
		t.Errorf("toujours en direct : %s", f.mode)
	}
}
