package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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
	go boucleProgrammation()
	fmt.Println(http.ListenAndServe("127.0.0.1:48631", routes()))
}
