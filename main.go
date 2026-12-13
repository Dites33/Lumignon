package main

import (
	_ "embed"
	"encoding/json"
	"math"
	"net/http"
	"sort"
	"sync"
)

//go:embed index.html
var indexHTML []byte

var (
	mu      sync.Mutex
	devices = map[string]*Device{}
)

func list() []Device {
	mu.Lock()
	defer mu.Unlock()
	out := make([]Device, 0, len(devices))
	for _, d := range devices {
		out = append(out, Device{IP: d.IP, Name: d.Name, LEDs: d.LEDs, Effect: d.Effect,
			Brightness: d.Brightness, Busy: d.Busy, Error: d.Error})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func scan() {
	for _, d := range discover() {
		mu.Lock()
		if _, ok := devices[d.IP]; !ok {
			devices[d.IP] = d
		}
		mu.Unlock()
	}
}

func set(d *Device, f func()) {
	mu.Lock()
	f()
	mu.Unlock()
}

type request struct {
	IPs    []string `json:"ips"`
	Effect string   `json:"effect"`
	Value  int      `json:"value"`
}

func selected(r *http.Request) ([]*Device, request) {
	var q request
	json.NewDecoder(r.Body).Decode(&q)
	var out []*Device
	mu.Lock()
	for _, ip := range q.IPs {
		if d, ok := devices[ip]; ok {
			out = append(out, d)
		}
	}
	mu.Unlock()
	return out, q
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// Aperçus : chaque effet rendu sur un sapin simulé.
var (
	previewMu    sync.Mutex
	previewCache = map[string][]byte{}
)

func preview(id string) []byte {
	previewMu.Lock()
	defer previewMu.Unlock()
	if b, ok := previewCache[id]; ok {
		return b
	}
	e := effectByID(id)
	if e == nil {
		return nil
	}
	const n = 150
	coords := sapinSimule(n)
	leds, enr := positions(coords, "3d", false)
	fps := 12
	bin, nb := film(e, leds, enr, true, 1, fps)
	rgb := make([]byte, 0, nb*n*3)
	for i := 0; i+3 < len(bin); i += 4 {
		w, r, g, b := float64(bin[i]), float64(bin[i+1]), float64(bin[i+2]), float64(bin[i+3])
		rgb = append(rgb, c255(r+w), c255(g+w*0.85), c255(b+w*0.6))
	}
	pts := make([][3]float64, n)
	for i, c := range coords {
		pts[i] = [3]float64{c.X, c.Y, c.Z}
	}
	out, _ := json.Marshal(map[string]any{"fps": fps, "leds": n, "coords": pts, "frames": rgb})
	previewCache[id] = out
	return out
}

func c255(v float64) byte { return byte(math.Min(255, math.Max(0, v))) }

func routes() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})
	m.HandleFunc("/api/catalog", func(w http.ResponseWriter, r *http.Request) {
		var pl []map[string]any
		for _, id := range playlistOrder {
			pl = append(pl, map[string]any{"id": id, "name": playlists[id].Name, "effects": playlists[id].Effects})
		}
		writeJSON(w, map[string]any{"effects": effects, "categories": categories, "playlists": pl})
	})
	m.HandleFunc("/api/preview", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(preview(r.URL.Query().Get("id")))
	})
	m.HandleFunc("/api/devices", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, list()) })
	m.HandleFunc("POST /api/scan", func(w http.ResponseWriter, r *http.Request) { scan(); writeJSON(w, list()) })
	m.HandleFunc("POST /api/play", func(w http.ResponseWriter, r *http.Request) {
		ds, q := selected(r)
		var ids []string
		if p, ok := playlists[q.Effect]; ok {
			ids = p.Effects
		} else if effectByID(q.Effect) != nil {
			ids = []string{q.Effect}
		}
		for _, d := range ds {
			set(d, func() { d.Busy, d.Error = true, "" })
			go func() {
				d.mu.Lock()
				defer d.mu.Unlock()
				var err error
				if q.Effect == "off" {
					err = d.setMode("off")
				} else if ids != nil {
					err = d.load(ids, 45)
				}
				set(d, func() {
					d.Busy = false
					if err != nil {
						d.Error = err.Error()
					} else {
						d.Effect = q.Effect
					}
				})
			}()
		}
		writeJSON(w, list())
	})
	m.HandleFunc("POST /api/brightness", func(w http.ResponseWriter, r *http.Request) {
		ds, q := selected(r)
		for _, d := range ds {
			set(d, func() { d.Brightness = q.Value })
			go func() {
				d.mu.Lock()
				defer d.mu.Unlock()
				d.setBrightness(q.Value)
			}()
		}
		writeJSON(w, list())
	})
	return m
}
