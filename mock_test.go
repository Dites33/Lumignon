package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Faux contrôleur Twinkly (firmware 2.x) pour tester le chargement de films.
type fake struct {
	mu     sync.Mutex
	movies []map[string]any
	next   int
	mode   string
	pend   map[string]any
	calls  []string
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/xled/v1/")
	f.calls = append(f.calls, r.Method+" "+p)
	if p != "login" && p != "gestalt" && r.Header.Get("X-Auth-Token") != "dG9rZW4xMjM=" {
		w.WriteHeader(401)
		return
	}
	var in map[string]any
	body, _ := io.ReadAll(r.Body)
	json.Unmarshal(body, &in)
	out := map[string]any{"code": 1000}
	switch r.Method + " " + p {
	case "GET gestalt":
		out["device_name"], out["number_of_led"], out["led_profile"] = "Sapin", 250, "RGBW"
	case "POST login":
		out["authentication_token"], out["challenge-response"], out["authentication_token_expires_in"] = "dG9rZW4xMjM=", "x", 14400
	case "GET led/layout/full":
		var c []map[string]float64
		for _, k := range sapinSimule(250) {
			c = append(c, map[string]float64{"x": k.X, "y": k.Y, "z": k.Z})
		}
		out["source"], out["coordinates"] = "3d", c
	case "GET movies":
		out["movies"], out["available_frames"] = f.movies, 15000
	case "POST movies/new":
		f.pend = in
	case "POST movies/full":
		f.next++
		n := int(f.pend["leds_per_frame"].(float64)) * int(f.pend["frames_number"].(float64)) * 4
		if len(body) != n {
			w.WriteHeader(400)
			return
		}
		f.movies = append(f.movies, map[string]any{"id": f.next, "name": f.pend["name"], "unique_id": f.pend["unique_id"]})
	case "POST led/mode":
		f.mode = in["mode"].(string)
	case "DELETE movies":
		f.movies = nil
	case "GET led/mode":
		out["mode"] = f.mode
	}
	json.NewEncoder(w).Encode(out)
}

func TestLoad(t *testing.T) {
	f := &fake{}
	srv := httptest.NewServer(f)
	defer srv.Close()
	d := probe(strings.TrimPrefix(srv.URL, "http://"))
	if d == nil {
		t.Fatal("probe")
	}
	d.setup()
	if err := d.load([]string{"neige"}, 45); err != nil {
		t.Fatal(err)
	}
	if f.mode != "movie" || len(f.movies) != 1 {
		t.Fatalf("mode %s, %d films", f.mode, len(f.movies))
	}
	n := len(f.calls)
	if err := d.load([]string{"neige"}, 45); err != nil {
		t.Fatal(err)
	}
	for _, c := range f.calls[n:] {
		if strings.Contains(c, "movies/full") {
			t.Fatal("film renvoyé alors qu'il existe déjà")
		}
	}
	if err := d.load(playlists["noel"].Effects, 45); err != nil {
		t.Fatal(err)
	}
	if f.mode != "playlist" || len(f.movies) != 7 {
		t.Fatalf("mode %s, %d films", f.mode, len(f.movies))
	}
}
