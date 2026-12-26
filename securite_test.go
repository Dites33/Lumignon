package main

// Fausses lampes et demandes hostiles : Lumignon doit y survivre.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDispositionPiegee(t *testing.T) {
	preparerTest(t)
	f := &fausse{leds: 60, source: "3d", libre: 9000}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "layout/full") {
			fmt.Fprintf(w, `{"code":1000,"source":"3d","coordinates":[%s{"x":1e308,"y":1e308,"z":0},{"x":-1e308,"y":-1e308,"z":0}]}`, strings.Repeat(`{"x":0.1,"y":0.2,"z":0.3},`, 58))
			return
		}
		f.ServeHTTP(w, r)
	}))
	defer s.Close()
	a, err := ajouterManuel("twinkly", strings.TrimPrefix(s.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	if a.tw.source != "linear" {
		t.Errorf("disposition gardée : %s", a.tw.source)
	}
	lancerTest(t, a, Contenu{"effet", "arbre/scanner"})
	if coordsSaines([]coord{{X: math.NaN()}}) || coordsSaines([]coord{{Z: math.Inf(-1)}}) || !coordsSaines(rideauSuppose(400)) {
		t.Error("coordonnées mal jugées")
	}
}

// Un calcul qui échoue s'arrête à sa lampe, et rend le verrou.
func TestCalculInterrompu(t *testing.T) {
	preparerTest(t)
	a := brancher(t, &fausse{leds: 60, source: "3d", libre: 9000})
	casse := effet{Genre: "arbre", ID: "arbre/perso-ffffffffff", Nom: "Cassé", Duree: 1, FPS: 10, fn: func([]led, bool, float64, float64, *state) []px { panic("essai") }}
	perso.Store(&[]effet{casse})
	defer perso.Store(nil)
	if err := jouer([]cible{{a: a, contenu: Contenu{"effet", casse.ID}}}, false)[a.ID]; err != errCalcul {
		t.Fatal(err)
	}
	if a.Erreur != errCalcul.Error() || a.Etape != "" {
		t.Errorf("%+v", vue(a))
	}
	lancerTest(t, a, Contenu{"effet", "arbre/scanner"})
}

func TestTextesBornes(t *testing.T) {
	preparerTest(t)
	long := strings.Repeat("x", 100000)
	mac := "aa"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "gestalt") {
			json.NewEncoder(w).Encode(map[string]any{"code": 1000, "device_name": long, "product_code": long, "number_of_led": 10, "mac": mac})
			return
		}
		w.Write([]byte(long))
	}))
	defer s.Close()
	ip := strings.TrimPrefix(s.URL, "http://")
	a := sonder(ip)
	if a == nil || len(a.NomUsine) > 40 || len(a.Modele) > 40 {
		t.Fatalf("%.200v", a)
	}
	if err := (&twinkly{ip: ip}).requete("GET", "movies", nil, nil, nil); err == nil || len(err.Error()) > 300 {
		t.Errorf("%.400v", err)
	}
	mac = long
	if sonder(ip) != nil {
		t.Error("identifiant démesuré accepté")
	}
}

// Des panneaux très éloignés ne donnent pas une grille géante.
func TestGrilleBornee(t *testing.T) {
	z := zones{n: 4, rang: true, pas: 2, pos: []coord{{}, {X: 2}, {X: 90000, Y: 90000}, {Y: 5000}}}
	for _, g := range genres {
		f, index := z.forme(g.ID, false, false)
		if f.C*f.R > 26*pointsMax || len(f.leds) > 26*pointsMax || len(index) != 4 {
			t.Errorf("%s : %d × %d, %d points", g.ID, f.C, f.R, len(f.leds))
		}
	}
	z.pos[0].X = math.Inf(1)
	if f, _ := z.forme("rideau", false, false); len(f.leds) != 4 {
		t.Errorf("%d points", len(f.leds))
	}
}

func TestMesureAbandonnee(t *testing.T) {
	c := creationVive(10)
	c.Duree = 20
	for range 4 {
		c.Couches = append(c.Couches, Couche{Motif: "texte", Texte: strings.Repeat("W", 80), Couleurs: []string{"#000000", "#ffffff"}, Vitesse: 10, Taille: 1, Sens: "haut", Force: 100, Melange: "ajout"})
	}
	ctx, fin := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer fin()
	debut := time.Now()
	if _, _, err := c.jauger(ctx, true); err != errMesure || time.Since(debut) > 2*time.Second {
		t.Errorf("%v après %v", err, time.Since(debut))
	}
	// Écran fermé pendant le calcul : le serveur s'arrête aussi.
	s := httptest.NewServer(routes())
	defer s.Close()
	b, _ := json.Marshal(map[string]any{"creation": c, "adoucir": true})
	ctx2, fin2 := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer fin2()
	r, _ := http.NewRequestWithContext(ctx2, "POST", s.URL+"/api/eclats", bytes.NewReader(b))
	r.Header.Set("X-Lumignon", "1")
	if _, err := http.DefaultClient.Do(r); err == nil {
		t.Fatal("la mesure était trop rapide pour cet essai")
	}
	for fin := time.Now().Add(2 * time.Second); len(mesureLibre) != 0 && time.Now().Before(fin); time.Sleep(10 * time.Millisecond) {
	}
	if len(mesureLibre) != 0 {
		t.Error("la place n'est pas rendue")
	}
}

// Un téléphone qui ne lit pas la réponse ne tient pas le verrou.
type lenteur struct {
	http.ResponseWriter
	libre bool
}

func (l *lenteur) Write(b []byte) (int, error) {
	if l.libre = mu.TryLock(); l.libre {
		mu.Unlock()
	}
	return l.ResponseWriter.Write(b)
}

func TestTelephoneLent(t *testing.T) {
	preparerTest(t)
	jeton := strings.Repeat("a", 64)
	cfg.Telephones = []Telephone{{ID: "1", Empreinte: hache(jeton)}}
	r := httptest.NewRequest("GET", "http://192.168.1.2:48632/api/etat", nil)
	r.RemoteAddr = "192.168.1.3:5000"
	r.AddCookie(&http.Cookie{Name: cookieTel, Value: jeton})
	w := httptest.NewRecorder()
	l := &lenteur{ResponseWriter: w}
	routesTelephone().ServeHTTP(l, r)
	if w.Code != 200 || !l.libre {
		t.Errorf("code %d, verrou libre %v", w.Code, l.libre)
	}
}
