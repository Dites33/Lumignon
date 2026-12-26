package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"
)

// DEMO=1 go test -run TestDemo -timeout 0 : ouvre l'interface avec de fausses guirlandes sur http://127.0.0.1:48631/
func TestDemo(t *testing.T) {
	if os.Getenv("DEMO") == "" {
		t.Skip("démo")
	}
	preparerTest(t)
	pause = time.Second
	for _, f := range []struct {
		f   *fausse
		nom string
	}{{&fausse{leds: 250, source: "3d", libre: 9000}, "Sapin"}, {&fausse{leds: 400, source: "2d", libre: 9000}, "Rideau du salon"}, {&fausse{leds: 100, source: "linear", libre: 9000}, "Contour maison"}} {
		s := httptest.NewServer(f.f)
		defer s.Close()
		a, err := ajouterManuel("twinkly", strings.TrimPrefix(s.URL, "http://"))
		if err != nil {
			t.Fatal(err)
		}
		a.Nom = f.nom
	}
	// Une lampe de chaque autre marque.
	bouton := true
	_, ip := fauxWled(t, 256, 32, 8, true)
	fauxLifx(t, 117, 80, 60, nil)
	fauxWiz(t, "ESP01_SHRGB1C_31")
	fauxYeelight(t, false)
	fauxNanoleaf(t, &bouton)
	dirigera := fauxIkea(t)
	dirigera.bouton.Store(true)
	poserAAssocier("nanoleaf", []string{"192.168.1.40"})
	poserAAssocier("ikea", []string{"192.168.1.41"})
	for _, m := range []string{"wled", "lifx", "wiz", "yeelight", "nanoleaf", "ikea"} {
		x := "127.0.0.1"
		if m == "wled" {
			x = ip
		}
		if _, err := ajouterManuel(m, x); err != nil {
			t.Fatal(err)
		}
	}
	reseauxLocaux = func() []netip.Prefix { return []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")} }
	explorer = rafraichir
	go boucleProgrammation()
	go boucleSoleil()
	veillerIkea()
	go func() { // quelqu'un appuie deux fois sur le bouton, toutes les trois secondes
		for {
			time.Sleep(3 * time.Second)
			dirigera.annonces <- `{"type":"remotePressEvent","data":{"id":"ff_1","clickPattern":"doublePress"}}`
		}
	}()
	fmt.Println(http.ListenAndServe("127.0.0.1:48631", routes()))
}
