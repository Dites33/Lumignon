package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func preparerTest(t *testing.T) {
	dossier = t.TempDir()
	pause = time.Millisecond
	portsGovee = [3]int{14001, 14002, 14003} // une seule écoute pour tous les tests
	adresseLocale = func(string) bool { return true }
	charger()
	prochainEssai = map[string]time.Time{}
}

// --- Rendu ---

func TestEffetsValides(t *testing.T) {
	vus := map[string]bool{}
	for i := range effets {
		e := &effets[i]
		if vus[e.ID] || !strings.HasPrefix(e.ID, e.Genre+"/") {
			t.Errorf("identifiant %s", e.ID)
		}
		vus[e.ID] = true
		for _, g := range genres {
			p := effetParID(accorde(e.ID, g.ID))
			if e.Genre == "arbre" && p == nil {
				t.Errorf("%s n'a pas de partenaire %s", e.ID, g.ID)
			}
			if p != nil && p.Genre != g.ID {
				t.Errorf("%s -> %s", e.ID, p.ID)
			}
		}
		f := nouvelleForme(e.Genre, map[string][]coord{"arbre": sapinSimule(250), "rideau": rideauSimule(20, 20), "guirlande": make([]coord, 100)}[e.Genre],
			map[string]string{"arbre": "3d", "rideau": "2d", "guirlande": "linear"}[e.Genre], false, false)
		b, nb := film(e, f, "", true, 1, 0)
		if len(b) != nb*len(f.leds)*4 {
			t.Errorf("%s : taille", e.ID)
		}
		max, somme := byte(0), 0
		for _, v := range b {
			somme += int(v)
			if v > max {
				max = v
			}
		}
		if max < 100 || somme == 0 {
			t.Errorf("%s : trop sombre (%d)", e.ID, max)
		}
	}
	for _, l := range accords {
		for i, c := range l {
			if effetParID(genres[i].ID+"/"+c) == nil {
				t.Errorf("accord inconnu %s/%s", genres[i].ID, c)
			}
		}
	}
}

// Le rendu doit rester identique à celui du script PHP, déjà validé sur les vraies guirlandes.
func TestIdentiqueAuPHP(t *testing.T) {
	if _, err := exec.LookPath("php"); err != nil {
		t.Skip("php absent")
	}
	php, _ := filepath.Abs("php/twinkly-magie.php")
	for _, g := range []struct{ php, go_ string }{{"sapin", "arbre"}, {"rideau", "rideau"}} {
		f := nouvelleForme("arbre", sapinSimule(250), "3d", false, false)
		if g.go_ == "rideau" {
			f = nouvelleForme("rideau", rideauSimule(20, 20), "2d", false, false)
		}
		for i := range effets {
			e := &effets[i]
			if e.Genre != g.go_ || e.cle() == "decompte" || e.nouveau() || e.direct() { // propre à Lumignon
				continue
			}
			d := t.TempDir()
			c := exec.Command("php", php, g.php, e.cle(), "--dry-run", "--luminosite=1")
			c.Dir = d
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("%s : %s", e.ID, out)
			}
			veut, _ := os.ReadFile(filepath.Join(d, g.php+"-"+e.cle()+".bin"))
			a, _ := film(e, f, "", true, 1, 0)
			if len(a) != len(veut) {
				t.Errorf("%s : %d octets au lieu de %d", e.ID, len(a), len(veut))
				continue
			}
			ecarts := 0
			for k := range a {
				if math.Abs(float64(a[k])-float64(veut[k])) > 1 {
					ecarts++
				}
			}
			if ecarts > 0 {
				t.Errorf("%s : %d valeurs différentes sur %d", e.ID, ecarts, len(a))
			}
		}
	}
}

// --- Fausse guirlande Twinkly ---

type fausse struct {
	mu        sync.Mutex
	leds      int
	source    string
	films     []map[string]any
	suivant   int
	mode      string
	attendu   map[string]any
	entrees   []any
	jeton     string
	libre     int
	vols      int // nombre de sessions volées pendant un envoi
	refus     int // nombre de « verify » refusés ensuite
	courant   float64
	luminance float64
	envois    int
	teinte    map[string]any
	panne     bool     // refuse tout nouveau film
	journal   []string // demandes qui changent quelque chose, dans l'ordre
}

func (f *fausse) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/xled/v1/")
	body, _ := io.ReadAll(r.Body)
	if p == "movies/full" && f.vols > 0 {
		f.vols--
		f.jeton = "volé"
	}
	if p != "login" && p != "gestalt" && r.Header.Get("X-Auth-Token") != f.jeton {
		w.WriteHeader(401)
		w.Write([]byte("Invalid Token"))
		return
	}
	var in map[string]any
	json.Unmarshal(body, &in)
	out := map[string]any{"code": 1000}
	if r.Method != "GET" && p != "login" && p != "verify" {
		x := p
		if p == "led/mode" {
			x = "mode " + in["mode"].(string)
		}
		f.journal = append(f.journal, x)
	}
	switch r.Method + " " + p {
	case "GET movies/current":
		out["id"] = f.courant
	case "POST led/color":
		f.teinte = in
	case "GET gestalt":
		out["device_name"], out["number_of_led"], out["led_profile"], out["mac"], out["product_code"] = "Test "+f.source, f.leds, "RGBW", f.source, "TWX"
	case "POST login":
		f.jeton = base64.StdEncoding.EncodeToString([]byte(nouvelID()[:8]))
		out["authentication_token"], out["challenge-response"], out["authentication_token_expires_in"] = f.jeton, "x", 14400
	case "POST verify":
		if f.refus > 0 && f.envois > 0 {
			f.refus--
			out["code"] = 1102
		}
	case "GET led/layout/full":
		c := sapinSimule(f.leds)
		if f.source == "2d" {
			c = rideauSimule(20, f.leds/20)
		}
		var l []map[string]float64
		for _, k := range c {
			l = append(l, map[string]float64{"x": k.X, "y": k.Y, "z": k.Z})
		}
		out["source"], out["coordinates"] = f.source, l
	case "GET led/out/brightness":
		out["value"], out["mode"] = 100, "enabled"
		if f.luminance > 0 {
			out["value"] = f.luminance
		}
	case "POST led/out/brightness":
		f.luminance = in["value"].(float64)
	case "GET movies":
		out["movies"], out["available_frames"] = f.films, f.reste()
	case "POST movies/new":
		if f.panne {
			out["code"] = 1104
			break
		}
		if strings.ToLower(in["unique_id"].(string)) != in["unique_id"] {
			out["code"] = 1111
			break
		}
		f.attendu = in
	case "POST movies/full":
		f.envois++
		if len(body) != int(f.attendu["leds_per_frame"].(float64)*f.attendu["frames_number"].(float64))*4 || int(f.attendu["frames_number"].(float64)) > f.reste() {
			out["code"] = 1102
			break
		}
		f.films = append(f.films, map[string]any{"id": f.suivant, "name": f.attendu["name"], "unique_id": strings.ToUpper(f.attendu["unique_id"].(string)), "frames_number": f.attendu["frames_number"]})
		f.suivant++
	case "DELETE movies":
		f.films = nil
	case "POST movies/current":
		f.courant = in["id"].(float64)
	case "POST playlist":
		f.entrees = in["entries"].([]any)
	case "DELETE playlist":
		f.entrees = nil
	case "POST led/mode":
		f.mode = in["mode"].(string)
	case "GET led/mode":
		out["mode"] = f.mode
	}
	json.NewEncoder(w).Encode(out)
}

func (f *fausse) reste() int {
	n := f.libre
	for _, x := range f.films {
		if v, ok := x["frames_number"].(float64); ok {
			n -= int(v)
		}
	}
	return n
}

func brancher(t *testing.T, f *fausse) *Appareil {
	s := httptest.NewServer(f)
	t.Cleanup(s.Close)
	a, err := ajouterManuel("twinkly", strings.TrimPrefix(s.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestTwinkly(t *testing.T) {
	preparerTest(t)
	fs, fr := &fausse{leds: 250, source: "3d", libre: 4000}, &fausse{leds: 400, source: "2d", libre: 4000}
	s, r := brancher(t, fs), brancher(t, fr)
	if s.Genre != "arbre" || r.Genre != "rideau" {
		t.Fatalf("types devinés : %s, %s", s.Genre, r.Genre)
	}
	deux := func(c Contenu) []cible { return []cible{{a: s, contenu: c}, {a: r, contenu: c}} }
	verifier := func(m map[string]error) {
		t.Helper()
		for k, e := range m {
			if e != nil {
				t.Fatalf("%s : %v", k, e)
			}
		}
	}
	// Accord automatique : l'effet du sapin donne celui du rideau.
	verifier(jouer(deux(Contenu{"effet", "arbre/scanner"}), false))
	if fs.films[0]["name"] != "Scanner" || fr.films[0]["name"] != "Dessin" || fs.mode != "movie" || fr.mode != "movie" {
		t.Fatalf("accord : %v %v", fs.films, fr.films)
	}
	// Relancer ne renvoie rien ; changer le sens oblige à recalculer.
	n := fs.envois
	verifier(jouer(deux(Contenu{"effet", "arbre/scanner"}), false))
	if fs.envois != n {
		t.Fatal("effet renvoyé alors qu'il est déjà en mémoire")
	}
	s.Inverser = true
	verifier(jouer([]cible{{a: s, contenu: Contenu{"effet", "arbre/scanner"}}}, false))
	if fs.envois != n+1 {
		t.Fatal("réglage modifié ignoré")
	}
	// Playlist : mêmes durées des deux côtés, malgré une session volée et deux refus de connexion.
	fr.vols, fr.refus = 1, 2
	verifier(jouer(deux(Contenu{"playlist", "doux"}), false))
	if fs.mode != "playlist" || fr.mode != "playlist" {
		t.Fatalf("modes %s %s", fs.mode, fr.mode)
	}
	a, _ := json.Marshal(durees(fs.entrees))
	b, _ := json.Marshal(durees(fr.entrees))
	if !bytes.Equal(a, b) || len(fs.entrees) != 5 {
		t.Fatalf("durées différentes : %s %s", a, b)
	}
}

func durees(l []any) (o []float64) {
	for _, e := range l {
		o = append(o, e.(map[string]any)["duration"].(float64))
	}
	return
}

func TestMemoirePleine(t *testing.T) {
	preparerTest(t)
	f := &fausse{leds: 250, source: "3d", libre: 1000}
	a := brancher(t, f)
	f.films = []map[string]any{{"id": 90, "name": "Mon effet", "unique_id": "ABC", "frames_number": 950.0}}
	c := []cible{{a: a, contenu: Contenu{"effet", "arbre/neige"}}}
	var em errMemoire
	if err := jouer(c, false)[a.ID]; !errors.As(err, &em) || len(f.films) != 1 || a.Code != "memoire" {
		t.Fatalf("les effets d'une autre appli ne doivent pas être effacés sans accord : %v", err)
	}
	if err := jouer(c, true)[a.ID]; err != nil || len(f.films) != 1 || f.films[0]["name"] != "Neige" {
		t.Fatalf("après accord : %v %v", err, f.films)
	}
	// Les effets de Lumignon laissent la place sans rien demander, avec moins d'images s'il le faut.
	if err := jouer([]cible{{a: a, contenu: Contenu{"playlist", "noel"}}}, false)[a.ID]; err != nil || len(f.films) != 7 {
		t.Fatalf("%v, %d films", err, len(f.films))
	}
}

// Deux demandes croisées ne doivent pas se bloquer.
func TestSansBlocage(t *testing.T) {
	preparerTest(t)
	a, b := brancher(t, &fausse{leds: 50, source: "3d", libre: 9000}), brancher(t, &fausse{leds: 60, source: "2d", libre: 9000})
	fini := make(chan bool)
	go func() {
		var wg sync.WaitGroup
		for i := 0; i < 6; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				l := []cible{{a: a, contenu: Contenu{"effet", "arbre/disco"}}, {a: b, contenu: Contenu{"effet", "arbre/disco"}}}
				if i%2 == 1 {
					l[0], l[1] = l[1], l[0]
				}
				jouer(l, false)
			}()
		}
		wg.Wait()
		close(fini)
	}()
	select {
	case <-fini:
	case <-time.After(20 * time.Second):
		t.Fatal("bloqué")
	}
}

// --- Fausse lampe Govee ---

func TestGovee(t *testing.T) {
	preparerTest(t)
	var mu sync.Mutex
	recus := map[string]int{}
	var pt string
	repondre := func(b []byte) { udp("127.0.0.1", 14002, b) }
	ecouter := func(port int) {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		go func() {
			buf := make([]byte, 4096)
			for {
				n, _, err := c.ReadFromUDP(buf)
				if err != nil {
					return
				}
				var m struct {
					Msg struct {
						Cmd  string
						Data map[string]any
					}
				}
				json.Unmarshal(buf[:n], &m)
				mu.Lock()
				recus[m.Msg.Cmd]++
				if s, ok := m.Msg.Data["pt"].(string); ok {
					if b, _ := base64.StdEncoding.DecodeString(s); len(b) > 3 && b[3] == 0xB0 {
						pt = s
					}
				}
				mu.Unlock()
				switch m.Msg.Cmd {
				case "scan":
					repondre(trameGovee("scan", map[string]any{"ip": "127.0.0.1", "device": "AA:BB", "sku": "H619A"}))
				case "devStatus":
					repondre(trameGovee("devStatus", map[string]any{"onOff": 1, "brightness": 70}))
				}
			}
		}()
	}
	ecouter(14001)
	ecouter(14003)
	a, err := ajouterManuel("govee", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if a.Modele != "H619A" || a.Segments != 10 || a.Lumiere != 70 || !a.EnLigne {
		t.Fatalf("%+v", vue(a))
	}
	a.Segments = 0
	if err := jouer([]cible{{a: a, contenu: Contenu{"effet", "arbre/arcenciel"}}}, false)[a.ID]; err != nil {
		t.Fatal(err)
	}
	time.Sleep(1200 * time.Millisecond)
	mu.Lock()
	if recus["colorwc"] < 2 {
		t.Errorf("couleurs envoyées : %v", recus)
	}
	mu.Unlock()
	a.Segments = 10
	jouer([]cible{{a: a, contenu: Contenu{"playlist", "waouh"}}}, false)
	time.Sleep(1100 * time.Millisecond)
	a.maj(func() { a.Modele = "H618A" }) // sans « razer » : commandes par masque
	jouer([]cible{{a: a, contenu: Contenu{"effet", "guirlande/sucreligne"}}}, false)
	time.Sleep(700 * time.Millisecond)
	mu.Lock()
	if recus["ptReal"] < 2 {
		t.Errorf("segments par masque : %v", recus)
	}
	mu.Unlock()
	if err := a.eteindre(); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	b, _ := base64.StdEncoding.DecodeString(pt)
	var x byte
	for _, v := range b {
		x ^= v
	}
	if len(b) != 4+2+30+1 || b[2] != 32 || b[5] != 10 || x != 0 {
		t.Errorf("trame de segments : % x", b)
	}
	if trameSegments(0xB1, []byte{1}) != "uwABsQEK" {
		t.Error("trame d'activation")
	}
}

// Les teintes chaudes doivent le rester sur une lampe sans canal blanc.
func TestTeintesGovee(t *testing.T) {
	f := nouvelleForme("guirlande", make([]coord, 12), "linear", false, false)
	e := effetParID("guirlande/bougie")
	gain := gainUni(e, f, "", 4)
	an := nouvelleAnimation(e, f, "", 4)
	bas, haut := 255.0, 0.0
	for k := 0; k < an.nb; k++ {
		pix := an.suivante()
		for _, q := range append(pix, mul(moyenneGovee(pix), gain)) {
			c := octetsGovee(couleurGovee(q), 0)
			if r := float64(c[0]); r > 60 && (float64(c[1]) > 0.25*r || float64(c[1]) < 0.1*r || float64(c[2]) > 0.05*r) {
				t.Fatalf("flamme trop pâle : %v", c)
			}
		}
		s := moyenneGovee(pix)
		bas, haut = min(bas, s[0]*gain), max(haut, s[0]*gain)
	}
	if haut > 255.5 || bas > 0.9*haut {
		t.Errorf("la flamme ne vacille plus : %.0f à %.0f", bas, haut)
	}
	if c := octetsGovee(px{255, 255, 255}, 0); c != [3]byte{255, 255, 255} {
		t.Errorf("blanc modifié : %v", c)
	}
	if c := octets(teinter(px{0, 0, 255}, 1)); c != [3]byte{0, 0, 255} {
		t.Errorf("bleu pur modifié : %v", c)
	}
	n, ch, fr := px{255, 168, 87}, teinter(px{255, 168, 87}, 1), teinter(px{255, 168, 87}, -1)
	if ch[0] != 255 || ch[2] >= n[2] || fr[2]/fr[0] <= n[2]/n[0] {
		t.Errorf("chaude %v, froide %v", ch, fr)
	}
}

// --- Horaires et soleil ---

func TestSoleilCalcule(t *testing.T) {
	paris, _ := time.LoadLocation("Europe/Paris")
	for _, c := range []struct{ d, l, c string }{ // Paris, almanach : 21 décembre et 21 juin
		{"2026-12-21", "08:41", "16:56"}, {"2026-06-21", "05:47", "21:58"},
	} {
		d, _ := time.ParseInLocation("2006-01-02", c.d, paris)
		l, co, ok := calculSoleil(48.8566, 2.3522, d)
		for i, p := range []struct {
			t time.Time
			s string
		}{{l, c.l}, {co, c.c}} {
			v, _ := time.ParseInLocation("2006-01-02 15:04", c.d+" "+p.s, paris)
			if !ok || p.t.Sub(v).Abs() > 3*time.Minute {
				t.Errorf("%s (%d) : %s au lieu de %s", c.d, i, p.t.Format("15:04"), p.s)
			}
		}
	}
	d := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	if _, _, ok := calculSoleil(78.2, 15.6, d); ok {
		t.Error("nuit polaire non reconnue")
	}
}

func TestSoleilServices(t *testing.T) {
	paris, _ := time.LoadLocation("Europe/Paris")
	now := time.Date(2026, 12, 25, 18, 0, 0, 0, paris)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/libre":
			w.Write([]byte(`{"days":[{"date":"2026-12-24","sunrise":"2026-12-24T08:19:00+01:00","sunset":"2026-12-24T17:00:00+01:00"},{"date":"2026-12-25","sunrise":"2026-12-25T08:20:00+01:00","sunset":"2026-12-25T17:01:00+01:00"},{"date":"2026-12-26","sunrise":null,"sunset":null}]}`))
		case r.URL.Query().Get("apiKey") != "bonne":
			w.WriteHeader(401)
		default:
			w.Write([]byte(`{"location":{},"astronomy":{"date":"` + r.URL.Query().Get("date") + `","sunrise":"08:21","sunset":"17:02"}}`))
		}
	}))
	defer s.Close()
	urlLibre, urlCle = s.URL+"/libre", s.URL+"/cle"
	p := Position{45.85, 4.88, "", true}
	if err := actualiserSoleil(p, "libre", "", now, false); err != nil {
		t.Fatal(err)
	}
	if j, ok := soleil(p, "libre", "", now); !ok || j.Source != "libre" || j.Coucher.Format("15:04") != "17:01" {
		t.Errorf("%+v", j)
	}
	if err := actualiserSoleil(p, "cle", "mauvaise", now, true); err == nil {
		t.Error("mauvaise clé acceptée")
	}
	if j, ok := soleil(p, "cle", "mauvaise", now); !ok || j.Source != "calcul" {
		t.Errorf("repli sur le calcul : %+v", j)
	}
	if err := actualiserSoleil(p, "cle", "bonne", now, true); err != nil {
		t.Fatal(err)
	}
	if j, _ := soleil(p, "cle", "bonne", now); j.Coucher.Format("15:04") != "17:02" {
		t.Errorf("%+v", j)
	}
}

func TestEvaluer(t *testing.T) {
	paris, _ := time.LoadLocation("Europe/Paris")
	s := func(d time.Time) (Jour, bool) {
		at := func(h, m int) time.Time { return time.Date(d.Year(), d.Month(), d.Day(), h, m, 0, 0, paris) }
		return Jour{at(8, 20), at(17, 0), "calcul"}, true
	}
	h := func(x string) Moment { return Moment{Type: "heure", Heure: x} }
	semaine := [7]bool{true, true, true, true, true}
	r := []Regle{{ID: "r", Active: true, Jours: semaine, Cibles: []CibleRegle{{"a", Contenu{"effet", "x"}}}, Plages: []Plage{
		{h("06:30"), Moment{Type: "lever", Decalage: 15}},
		{Moment{Type: "coucher", Decalage: -10}, h("01:00")},
	}}, {ID: "s", Active: true, Jours: [7]bool{5: true, 6: true}, Cibles: []CibleRegle{{"a", Contenu{"effet", "y"}}}, Plages: []Plage{
		{Moment{Type: "coucher"}, Moment{Type: "lever"}},
	}}}
	for _, c := range []struct{ q, veut string }{
		{"2026-12-25 06:29", ""}, {"2026-12-25 06:30", "x"}, {"2026-12-25 08:34", "x"}, {"2026-12-25 08:35", ""}, // vendredi, première plage
		{"2026-12-25 16:49", ""}, {"2026-12-25 16:50", "x"}, {"2026-12-26 00:59", "x"}, {"2026-12-26 01:00", ""}, // reprise, au-delà de minuit
		{"2026-12-26 17:00", "y"}, {"2026-12-27 08:19", "y"}, {"2026-12-27 08:20", ""}, // week-end, toute la nuit
		{"2026-12-28 05:00", "y"}, {"2026-12-28 06:45", "y"}, // la nuit de dimanche court jusqu'à lundi matin, mais la règle « r » passe devant
	} {
		now, _ := time.ParseInLocation("2006-01-02 15:04", c.q, paris)
		veut := c.veut
		if c.q == "2026-12-28 06:45" {
			veut = "x"
		}
		if g := evaluer(r, now, s)["a"].contenu.ID; g != veut {
			t.Errorf("%s : %q au lieu de %q", c.q, g, veut)
		}
	}
}

func TestTour(t *testing.T) {
	preparerTest(t)
	f := &fausse{leds: 50, source: "3d", libre: 9000}
	a := brancher(t, f)
	tous := [7]bool{true, true, true, true, true, true, true}
	cfg.Regles = []Regle{{ID: "r", Active: true, Jours: tous, Lumiere: 40, Cibles: []CibleRegle{{a.ID, Contenu{"effet", "arbre/bougie"}}},
		Plages: []Plage{{Moment{Type: "heure", Heure: "18:00"}, Moment{Type: "heure", Heure: "23:00"}}}}}
	at := func(h, m int) time.Time { return time.Date(2026, 12, 25, h, m, 0, 0, time.Local) }
	tour(at(17, 59))
	if f.mode != "" {
		t.Fatal("trop tôt")
	}
	tour(at(18, 0))
	if f.mode != "movie" || f.luminance != 40 {
		t.Fatalf("début : %s, %v", f.mode, f.luminance)
	}
	a.eteindre() // à la main : respecté jusqu'à la fin de la plage
	tour(at(18, 5))
	if f.mode != "off" {
		t.Fatal("réglage manuel écrasé")
	}
	jouer([]cible{{a: a, contenu: Contenu{"effet", "arbre/or"}}}, false)
	charger() // redémarrage de l'application au milieu de la plage
	cfg.Appareils[0].rejoindre()
	tour(at(22, 59))
	if f.mode != "movie" {
		t.Fatal("éteint trop tôt")
	}
	tour(at(23, 0))
	if f.mode != "off" {
		t.Fatal("fin ignorée")
	}
	if len(cfg.Applique) != 0 {
		t.Fatalf("%v", cfg.Applique)
	}
	// Guirlande absente : nouvel essai une minute plus tard.
	ip := cfg.Appareils[0].tw.ip
	cfg.Appareils[0].tw.ip = "127.0.0.1:1"
	jour2 := func(h, m int) time.Time { return at(h, m).AddDate(0, 0, 1) }
	tour(jour2(18, 0))
	cfg.Appareils[0].tw.ip = ip
	tour(jour2(18, 1))
	if f.mode != "movie" {
		t.Fatal("pas de nouvel essai")
	}
}

// --- Interface locale ---

func TestAcces(t *testing.T) {
	preparerTest(t)
	s := httptest.NewServer(routes())
	defer s.Close()
	essai := func(methode, chemin, corps string, h map[string]string) int {
		r, _ := http.NewRequest(methode, s.URL+chemin, strings.NewReader(corps))
		for k, v := range h {
			if k == "Host" {
				r.Host = v
			} else {
				r.Header.Set(k, v)
			}
		}
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	ok := map[string]string{"X-Lumignon": "1"}
	for _, c := range []struct {
		m, p, b string
		h       map[string]string
		veut    int
	}{
		{"GET", "/", "", nil, 200}, {"GET", "/api/etat", "", nil, 200},
		{"GET", "/api/etat", "", map[string]string{"Host": "pirate.example"}, 403},
		{"GET", "/api/etat", "", map[string]string{"Origin": "https://pirate.example"}, 403},
		{"GET", "/api/apercu?id=arbre/or", "", map[string]string{"Sec-Fetch-Site": "cross-site"}, 403},
		{"GET", "/api/etat", "", map[string]string{"Sec-Fetch-Site": "same-origin"}, 200},
		{"GET", "/api/apercu?id=rideau/texte&texte=" + strings.Repeat("A", 81), "", nil, 400},
		{"POST", "/api/reglages", `{"reseaux":["192.168.2.0/255.255.255.0","10.0.4.9/23"]}`, ok, 200},
		{"POST", "/api/reglages", `{"reseaux":["8.8.8.0/24"]}`, ok, 400},
		{"POST", "/api/reglages", `{"langue":"it"}`, ok, 400},
		{"POST", "/api/reglages", `{"langue":"de"}`, ok, 200},
		{"POST", "/api/quitter", "", nil, 403},
		{"POST", "/api/eteindre", `{"appareils":["*"]}`, nil, 403},
		{"POST", "/api/eteindre", `{"appareils":["*"]}`, ok, 200},
		{"POST", "/api/playlists", `[{"nom":"x","etapes":[{"rideau":"arbre/neige"}]}]`, ok, 400},
		{"POST", "/api/reglages", `{"cleSoleil":"secrete"}`, ok, 200},
	} {
		if g := essai(c.m, c.p, c.b, c.h); g != c.veut {
			t.Errorf("%s %s %v : %d au lieu de %d", c.m, c.p, c.h, g, c.veut)
		}
	}
	if strings.Join(cfg.Reseaux, " ") != "192.168.2.0/24 10.0.4.0/23" {
		t.Errorf("réseaux enregistrés : %v", cfg.Reseaux) // une liste refusée ne doit rien changer
	}
	b, _ := json.Marshal(etatComplet())
	if cfg.CleSoleil != "secrete" || strings.Contains(string(b), "secrete") {
		t.Error("la clé API ne doit jamais ressortir en clair")
	}
}

func TestReseaux(t *testing.T) {
	for s, veut := range map[string]string{
		"192.168.2.0": "192.168.2.0/24", "192.168.2.37/24": "192.168.2.0/24", "10.1.2.3 / 255.255.252.0": "10.1.0.0/22", "172.16.5.0/28": "172.16.5.0/28",
		"8.8.8.0/24": "", "127.0.0.0/24": "", "10.0.0.0/8": "", "192.168.1.0/255.0.255.0": "", "192.168.1.300": "", "fe80::/24": "", "": "", "maison": "",
	} {
		p, err := lireReseau(s)
		if (err != nil) != (veut == "") || err == nil && p.String() != veut {
			t.Errorf("%q : %v, %v", s, p, err)
		}
	}
	p, _ := lireReseau("192.168.2.0/30")
	if l := adresses(p); len(l) != 2 || l[0] != "192.168.2.1" || l[1] != "192.168.2.2" {
		t.Errorf("%v", l)
	}
	p, _ = lireReseau("192.168.2.0")
	if n := len(adresses(p)); n != 254 {
		t.Errorf("%d adresses", n)
	}
	if _, err := lireReseaux(strings.Split("10.0.1.0,10.0.2.0,10.0.3.0,10.0.4.0,10.0.5.0,10.0.6.0,10.0.7.0,10.0.8.0,10.0.9.0", ",")); err == nil {
		t.Error("neuf réseaux acceptés")
	}
	for s, veut := range map[string]bool{"192.168.0.30": true, "10.0.0.1": true, "8.8.8.8": false, "127.0.0.1": false, "192.168.0.30:80": false, "192.168.0.30/x": false, "exemple.fr": false, "": false} {
		if estLocale(s) != veut {
			t.Errorf("%q", s)
		}
	}
}

func TestLangues(t *testing.T) {
	m := mots()
	if len(m) < 300 {
		t.Fatalf("%d textes seulement", len(m))
	}
	champs := regexp.MustCompile(`\{\d\}`)
	for k, v := range m {
		veut := champs.FindAllString(k, -1)
		sort.Strings(veut)
		for i, s := range v {
			a := champs.FindAllString(s, -1)
			sort.Strings(a)
			if strings.TrimSpace(s) == "" || strings.Join(a, "") != strings.Join(veut, "") || strings.ContainsAny(s, "\"<>&`") {
				t.Errorf("%s : %q -> %q", langues[i+1], k, s)
			}
		}
	}
	verifier := func(s, ou string) {
		if _, ok := m[s]; !ok {
			t.Errorf("sans traduction (%s) : %q", ou, s)
		}
	}
	for _, e := range effets {
		verifier(e.Nom, e.ID)
		verifier(e.Description, e.ID)
		verifier(e.Categorie, e.ID)
	}
	for _, g := range genres {
		verifier(g.Nom, "genre")
	}
	for _, p := range configParDefaut().Playlists {
		verifier(p.Nom, "playlist")
	}
	js, _ := os.ReadFile("ui/app.js")
	tel, _ := os.ReadFile("ui/telephone.js")
	lec, _ := os.ReadFile("ui/lecteur.js")
	cre, _ := os.ReadFile("ui/createur.js")
	pro, _ := os.ReadFile("ui/produits.js")
	js = append(append(append(append(js, tel...), lec...), cre...), pro...)
	for _, f := range []string{"dessin", "boutons", "inventaire"} {
		b, err := os.ReadFile("ui/" + f + ".js")
		if err != nil {
			t.Fatal(err)
		}
		js = append(js, b...)
	}
	for _, l := range regexp.MustCompile(`(?m)^const (?:GESTES|TYPES_IKEA|OUTILS) = .*$`).FindAll(js, -1) { // traduits par leur variable
		for _, x := range regexp.MustCompile(`'(\p{Lu}[^']+)'`).FindAllStringSubmatch(string(l), -1) {
			verifier(x[1], "listes")
		}
	}
	for _, x := range regexp.MustCompile(`\['[a-z]+', '([A-Z][^']+)'\]`).FindAllStringSubmatch(string(cre), -1) { // noms des motifs
		verifier(x[1], "createur.js")
	}
	for _, x := range regexp.MustCompile(`\btr\('((?:[^'\\]|\\.)*)'\)`).FindAllStringSubmatch(string(js), -1) {
		if x[1] != "texte" { // exemple dans un commentaire
			verifier(strings.ReplaceAll(x[1], `\'`, "'"), "app.js")
		}
	}
	valeur := regexp.MustCompile(`\$\{(?:[^{}]|\{[^{}]*\})*\}`)
	for _, x := range regexp.MustCompile("\\btr`([^`]*)`").FindAllStringSubmatch(string(js), -1) {
		i := -1
		s := valeur.ReplaceAllStringFunc(x[1], func(string) string { i++; return "{" + strconv.Itoa(i) + "}" })
		if s != "texte {0}" {
			verifier(s, "app.js")
		}
	}
	// Messages du moteur
	fichiers, _ := filepath.Glob("*.go")
	msg := regexp.MustCompile(`(?:errors\.New|\bdit|fmt\.Errorf|etape|return [45]\d\d,|refuser\(w, \d+,)\(? ?("(?:[^"\\]|\\.)*")( \+)?`)
	for _, f := range fichiers {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, x := range msg.FindAllStringSubmatch(string(b), -1) {
			s, _ := strconv.Unquote(x[1])
			if s == "" || strings.HasPrefix(s, "%s (") { // progression : nom de l'effet, déjà traduit
				continue
			}
			for i := 0; strings.Contains(s, "%"); i++ {
				j := strings.Index(s, "%")
				if s[j+1] == '%' { // un vrai signe pour cent
					s, i = s[:j]+"\x00"+s[j+2:], i-1
					continue
				}
				s = s[:j] + "{" + strconv.Itoa(i) + "}" + s[j+2:]
			}
			s = strings.ReplaceAll(s, "\x00", "%")
			if x[2] != "" {
				ok := false
				for k := range m {
					ok = ok || strings.HasPrefix(k, s+"{0}")
				}
				if ok {
					continue
				}
			}
			verifier(s, f)
		}
	}
	if choisirLangue([]string{"it-IT", "de-AT"}) != "de" || choisirLangue([]string{"ja-JP"}) != "en" || choisirLangue(nil) != "en" {
		t.Error("langue du système")
	}
	if s := traduire("en", "Tout éteindre"); s != "Turn everything off" {
		t.Error(s)
	}
}
