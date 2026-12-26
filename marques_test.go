package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// --- Fausses lampes : elles répondent comme les vraies et gardent ce qu'elles reçoivent ---

type fausseLampe struct {
	mu       sync.Mutex
	allumee  bool
	lumiere  int
	images   [][]byte // dernières images reçues
	ordres   []string
	muetteMu bool // Yeelight : pare-feu qui bloque le mode musique
}

func (f *fausseLampe) noter(b []byte) {
	f.mu.Lock()
	f.images = append(f.images, append([]byte(nil), b...))
	f.mu.Unlock()
}

func (f *fausseLampe) recu() (int, []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.images) == 0 {
		return 0, nil
	}
	return len(f.images), f.images[len(f.images)-1]
}

func (f *fausseLampe) allume() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.allumee }

func ecouterUDP(t *testing.T, port int, f func([]byte) []byte) int {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	go func() {
		buf := make([]byte, 4096)
		for {
			n, de, err := c.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if r := f(buf[:n]); r != nil {
				c.WriteToUDP(r, de)
			}
		}
	}()
	return c.LocalAddr().(*net.UDPAddr).Port
}

func fauxWled(t *testing.T, leds, w, h int, rgbw bool) (*fausseLampe, string) {
	f := &fausseLampe{lumiere: 128}
	portDDP = ecouterUDP(t, 0, func(b []byte) []byte { f.noter(b); return nil })
	info := map[string]any{"name": "Étagère", "brand": "WLED", "product": "FOSS", "mac": "60019423B441", "leds": map[string]any{"count": leds, "rgbw": rgbw}}
	if w > 0 {
		info["leds"].(map[string]any)["matrix"] = map[string]int{"w": w, "h": h}
	}
	s := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch r.Method + r.URL.Path {
		case "GET/json/info":
			json.NewEncoder(rw).Encode(info)
		case "GET/json/si":
			json.NewEncoder(rw).Encode(map[string]any{"state": map[string]any{"on": f.allumee, "bri": f.lumiere}, "info": info})
		case "POST/json/state":
			var q struct {
				On  *bool
				Bri *int
			}
			json.NewDecoder(r.Body).Decode(&q)
			if q.On != nil {
				f.allumee = *q.On
			}
			if q.Bri != nil {
				f.lumiere = *q.Bri
			}
			rw.Write([]byte(`{"success":true}`))
		default:
			rw.WriteHeader(404)
		}
	}))
	t.Cleanup(s.Close)
	return f, strings.TrimPrefix(s.URL, "http://")
}

func fauxLifx(t *testing.T, pid uint32, mineur uint16, nb int, tuiles [][2]int) *fausseLampe {
	f := &fausseLampe{}
	mac := []byte{0xD0, 0x73, 0xD5, 1, 2, 3}
	le := binary.LittleEndian
	portLifx = ecouterUDP(t, 0, func(b []byte) []byte {
		if len(b) < 36 || int(le.Uint16(b)) != len(b) {
			t.Error("trame LIFX mal formée")
			return nil
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		rep := func(g uint16, d []byte) []byte { r := trameLifx(mac, g, false, d); return r }
		genre, data := le.Uint16(b[32:]), b[36:]
		tailles := map[uint16]int{102: 13, 117: 6, 119: 25, 501: 15, 510: 664, 715: 522, 716: 15}
		if v, ok := tailles[genre]; ok && len(data) != v {
			t.Errorf("message %d : %d octets au lieu de %d", genre, len(data), v)
		}
		switch genre {
		case 2:
			return rep(3, []byte{1, 0x7c, 0xdd, 0, 0})
		case 14:
			d := make([]byte, 20)
			le.PutUint16(d[16:], mineur)
			le.PutUint16(d[18:], 2)
			return rep(15, d)
		case 32:
			return rep(33, le.AppendUint32(le.AppendUint32(le.AppendUint32(nil, 1), pid), 0))
		case 101:
			d := make([]byte, 52)
			if f.allumee {
				d[10], d[11] = 255, 255
			}
			copy(d[12:], "Salon")
			return rep(107, d)
		case 502:
			return rep(506, append([]byte{byte(nb), 0}, make([]byte, 64)...))
		case 511:
			return rep(512, append(le.AppendUint16(nil, uint16(nb)), make([]byte, 659)...))
		case 701:
			d := make([]byte, 882)
			for i, x := range tuiles {
				le.PutUint32(d[1+55*i+8:], math.Float32bits(float32(i)))
				d[1+55*i+16], d[1+55*i+17] = byte(x[0]), byte(x[1])
			}
			d[881] = byte(len(tuiles))
			return rep(702, d)
		case 117:
			f.allumee = data[0] == 255
		default:
			f.images = append(f.images, append([]byte(nil), b[32:]...))
		}
		if b[22]&2 > 0 {
			return rep(45, nil)
		}
		return nil
	})
	return f
}

func fauxWiz(t *testing.T, module string) *fausseLampe {
	f := &fausseLampe{}
	portWiz = ecouterUDP(t, 0, func(b []byte) []byte {
		var q struct {
			Method string
			Params map[string]any
		}
		json.Unmarshal(b, &q)
		f.mu.Lock()
		defer f.mu.Unlock()
		r := map[string]any{"mac": "a8bb50000001"}
		switch q.Method {
		case "getSystemConfig":
			r["moduleName"] = module
		case "getPilot":
			r["state"], r["dimming"] = f.allumee, 80
		case "setPilot":
			if v, ok := q.Params["state"].(bool); ok {
				f.allumee = v
			} else {
				f.allumee = true
				f.images = append(f.images, append([]byte(nil), b...))
			}
			r["success"] = true
		}
		x, _ := json.Marshal(map[string]any{"method": q.Method, "env": "pro", "result": r})
		return x
	})
	return f
}

func fauxYeelight(t *testing.T, bloque bool) *fausseLampe {
	f := &fausseLampe{muetteMu: bloque}
	portAppelYeelight = ecouterUDP(t, 0, func(b []byte) []byte {
		if !strings.Contains(string(b), "wifi_bulb") {
			return nil
		}
		return []byte("HTTP/1.1 200 OK\r\nCache-Control: max-age=3600\r\nLocation: yeelight://127.0.0.1:55443\r\nid: 0x00000000015243F\r\nmodel: stripe\r\nsupport: get_prop set_power set_bright set_rgb set_scene set_music\r\npower: on\r\nname: Bureau\r\n")
	})
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	portYeelight = l.Addr().(*net.TCPAddr).Port
	traiter := func(c net.Conn, musique bool) {
		defer c.Close()
		s := bufio.NewScanner(c)
		for s.Scan() {
			var q struct {
				ID     int
				Method string
				Params []any
			}
			json.Unmarshal(s.Bytes(), &q)
			f.mu.Lock()
			res := `["ok"]`
			switch q.Method {
			case "get_prop":
				res = `["off"]`
				if f.allumee {
					res = `["on"]`
				}
			case "set_power":
				f.allumee = q.Params[0] == "on"
			case "set_music":
				if !f.muetteMu {
					go func() {
						if x, err := net.Dial("tcp4", fmt.Sprintf("%v:%v", q.Params[1], q.Params[2])); err == nil {
							buf := bufio.NewScanner(x)
							for buf.Scan() {
								f.noter(buf.Bytes())
							}
						}
					}()
				}
			default:
				f.images = append(f.images, append([]byte(nil), s.Bytes()...))
			}
			f.mu.Unlock()
			if !musique {
				fmt.Fprintf(c, "{\"method\":\"props\",\"params\":{\"power\":\"on\"}}\r\n{\"id\":%d,\"result\":%s}\r\n", q.ID, res)
			}
		}
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go traiter(c, false)
		}
	}()
	return f
}

func fauxNanoleaf(t *testing.T, bouton *bool) *fausseLampe {
	f := &fausseLampe{lumiere: 60}
	portFluxNanoleaf = ecouterUDP(t, 0, func(b []byte) []byte { f.noter(b); return nil })
	choisi := "Forest"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.URL.Path == "/api/v1/new" {
			if !*bouton {
				w.WriteHeader(403)
				return
			}
			w.Write([]byte(`{"auth_token":"secretNanoleaf"}`))
			return
		}
		p, ok := strings.CutPrefix(r.URL.Path, "/api/v1/secretNanoleaf/")
		if !ok {
			w.WriteHeader(401)
			return
		}
		switch r.Method + p {
		case "GET":
			var l []map[string]any
			for i, x := range []int{200, 0, 100, 300} { // l'ordre des numéros n'est pas celui du mur
				l = append(l, map[string]any{"panelId": 10 + i, "x": x, "y": 50 * (i % 2), "o": 0, "shapeType": 7})
			}
			l = append(l, map[string]any{"panelId": 0, "x": 0, "y": 0, "shapeType": 12})
			json.NewEncoder(w).Encode(map[string]any{"name": "Shapes 1A2B", "serialNo": "S19124C0001", "model": "NL42", "effects": map[string]any{"select": choisi},
				"state":       map[string]any{"on": map[string]any{"value": f.allumee}, "brightness": map[string]any{"value": f.lumiere}},
				"panelLayout": map[string]any{"globalOrientation": map[string]any{"value": 0}, "layout": map[string]any{"positionData": l}}})
		case "PUTstate":
			var q struct {
				On         *struct{ Value bool }
				Brightness *struct{ Value int }
				Hue, CT    *struct{ Value int }
			}
			json.NewDecoder(r.Body).Decode(&q)
			if q.On != nil {
				f.allumee = q.On.Value
			}
			if q.Brightness != nil {
				f.lumiere = q.Brightness.Value
			}
			if q.Hue != nil || q.CT != nil {
				choisi = "*Solid*"
			}
			w.WriteHeader(204)
		case "PUTeffects":
			choisi = "*ExtControl*"
			w.WriteHeader(204)
		}
	}))
	t.Cleanup(s.Close)
	portNanoleaf = s.Listener.Addr().(*net.TCPAddr).Port
	return f
}

func lancerTest(t *testing.T, a *Appareil, c Contenu) {
	t.Helper()
	if err := jouer([]cible{{a: a, contenu: c}}, false)[a.ID]; err != nil {
		t.Fatal(err)
	}
}

// attendreImages attend n images de plus et rend la dernière.
func attendreImages(t *testing.T, f *fausseLampe, n int) []byte {
	t.Helper()
	debut, _ := f.recu()
	for fin := time.Now().Add(5 * time.Second); time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
		if k, b := f.recu(); k >= debut+n {
			return b
		}
	}
	t.Fatal("aucune image reçue")
	return nil
}

// verifierLampe déroule ce que toutes les marques doivent savoir faire.
func verifierLampe(t *testing.T, a *Appareil, f *fausseLampe) {
	t.Helper()
	t.Cleanup(func() { a.di.direct.arreter() })
	if !a.EnLigne || a.Allume {
		t.Fatalf("après l'ajout : %+v", vue(a))
	}
	lancerTest(t, a, Contenu{"effet", "guirlande/arcligne"})
	if !f.allume() {
		t.Error("la lampe est restée éteinte")
	}
	attendreImages(t, f, 3)
	if code, msg := changerLumiere(a.ID, 40); msg != "" {
		t.Error(code, msg)
	}
	attendreImages(t, f, 2)
	lancerTest(t, a, Contenu{"playlist", "waouh"})
	attendreImages(t, f, 2)
	lancerTest(t, a, Contenu{"couleur", "#ff0000"})
	lancerTest(t, a, Contenu{"couleur", "k2700"})
	if n, _ := f.recu(); n < 7 && a.Marque != "nanoleaf" {
		t.Error("couleurs unies :", n)
	}
	lancerTest(t, a, Contenu{"effet", "guirlande/arcligne"})
	attendreImages(t, f, 2)
	if err := a.reperer(); err != nil {
		t.Error(err)
	}
	// Éteinte depuis une autre application : l'animation s'arrête au lieu de la rallumer.
	f.mu.Lock()
	f.allumee = false
	f.mu.Unlock()
	if a.Marque != "wiz" { // une WiZ se rallume à chaque couleur : l'arrêt ne se voit pas
		for fin := time.Now().Add(4 * time.Second); a.di.joue() && time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
		}
		if a.di.joue() {
			t.Error("l'animation continue sur une lampe éteinte ailleurs")
		}
	}
	lancerTest(t, a, Contenu{"effet", "guirlande/vagueor"})
	attendreImages(t, f, 1)
	if err := a.eteindre(); err != nil || f.allume() {
		t.Error("extinction :", err)
	}
	n, _ := f.recu()
	time.Sleep(300 * time.Millisecond)
	if k, _ := f.recu(); k != n {
		t.Error("des images partent encore après l'extinction")
	}
}

func preparerMarques(t *testing.T) {
	preparerTest(t)
	garde, reponse := delaiGarde, delaiReponse
	delaiGarde, delaiReponse, attenteMusique = 200*time.Millisecond, 200*time.Millisecond, 300*time.Millisecond
	t.Cleanup(func() { delaiGarde, delaiReponse = garde, reponse })
}

func ajouterTest(t *testing.T, marque, ip string) *Appareil {
	t.Helper()
	a, err := ajouterManuel(marque, ip)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestWled(t *testing.T) {
	preparerMarques(t)
	f, ip := fauxWled(t, 600, 0, 0, false)
	a := ajouterTest(t, "wled", ip)
	if a.ID != "wl-60019423b441" || a.LEDs != 600 || a.Genre != "guirlande" || a.Lumiere != 50 || a.NomUsine != "Étagère" {
		t.Fatalf("%+v", vue(a))
	}
	verifierLampe(t, a, f)
	f.mu.Lock()
	defer f.mu.Unlock()
	for k := 1; k < len(f.images); k += 2 { // 600 LED : deux paquets, le second demande l'affichage
		x, y := f.images[k-1], f.images[k]
		if len(x) != 1450 || x[0] != 0x40 || len(y) != 10+360 || y[0] != 0x41 || binary.BigEndian.Uint32(y[4:]) != 1440 || y[1] != x[1] {
			t.Fatalf("paquets DDP : %d % x, %d % x", len(x), x[:10], len(y), y[:10])
		}
	}
}

func TestWledMatriceEtBlanc(t *testing.T) {
	preparerMarques(t)
	f, ip := fauxWled(t, 256, 32, 8, true)
	a := ajouterTest(t, "wled", ip)
	t.Cleanup(func() { a.di.direct.arreter() })
	if a.Genre != "rideau" {
		t.Error("type conseillé :", a.Genre)
	}
	lancerTest(t, a, Contenu{"effet", "rideau/texte"})
	if b := attendreImages(t, f, 4); b[2] != 0x1B || len(b) != 10+1024 {
		t.Errorf("image RGBW : % x, %d octets", b[:10], len(b))
	}
}

func TestLifx(t *testing.T) {
	for _, c := range []struct {
		nom    string
		pid    uint32
		mineur uint16
		n      int
		tuiles [][2]int
		leds   int
		genre  uint16
		type_  string
	}{
		{"ampoule", 27, 80, 0, nil, 0, 102, "guirlande"},
		{"ruban", 117, 80, 100, nil, 100, 510, "guirlande"},
		{"ancien ruban", 31, 50, 24, nil, 24, 501, "guirlande"},
		{"tuiles", 55, 50, 0, [][2]int{{8, 8}, {8, 8}}, 128, 715, "rideau"},
		{"plafonnier", 176, 50, 0, [][2]int{{8, 16}}, 128, 716, "rideau"},
	} {
		t.Run(c.nom, func(t *testing.T) {
			preparerMarques(t)
			f := fauxLifx(t, c.pid, c.mineur, c.n, c.tuiles)
			a := ajouterTest(t, "lifx", "127.0.0.1")
			if a.ID != "lx-d073d5010203" || a.LEDs != c.leds || a.Genre != c.type_ || a.NomUsine != "Salon" {
				t.Fatalf("%+v", vue(a))
			}
			a.Genre = "guirlande"
			verifierLampe(t, a, f)
			f.mu.Lock()
			defer f.mu.Unlock()
			vu := false
			for _, b := range f.images {
				vu = vu || binary.LittleEndian.Uint16(b) == c.genre
			}
			if !vu {
				t.Errorf("aucun message %d", c.genre)
			}
		})
	}
	preparerMarques(t)
	fauxLifx(t, 50, 50, 0, nil)
	if _, err := ajouterManuel("lifx", "127.0.0.1"); err != errBlanc {
		t.Error("ampoule blanche :", err)
	}
}

func TestWiz(t *testing.T) {
	preparerMarques(t)
	f := fauxWiz(t, "ESP01_SHRGB1C_31")
	verifierLampe(t, ajouterTest(t, "wiz", "127.0.0.1"), f)
	fauxWiz(t, "ESP01_SHTW1C_31")
	if _, err := ajouterManuel("wiz", "127.0.0.1"); err != errBlanc {
		t.Error("ampoule blanche :", err)
	}
}

func TestYeelight(t *testing.T) {
	preparerMarques(t)
	f := fauxYeelight(t, false)
	a := ajouterTest(t, "yeelight", "127.0.0.1")
	verifierLampe(t, a, f)
	f.mu.Lock()
	for _, b := range f.images {
		if strings.Contains(string(b), "start_cf") {
			t.Error("mode lent utilisé sans raison")
			break
		}
	}
	f.muetteMu = true // le pare-feu bloque la connexion de la lampe
	f.mu.Unlock()
	lancerTest(t, a, Contenu{"effet", "guirlande/arcligne"})
	debut := time.Now()
	if b := attendreImages(t, f, 3); !strings.Contains(string(b), "start_cf") || time.Since(debut) < 2500*time.Millisecond {
		t.Errorf("mode lent : %s en %v", b, time.Since(debut))
	}
}

func TestNanoleaf(t *testing.T) {
	preparerMarques(t)
	bouton := false
	f := fauxNanoleaf(t, &bouton)
	if _, err := ajouterManuel("nanoleaf", "127.0.0.1"); err == nil || !strings.Contains(err.Error(), "5 à 7 secondes") {
		t.Fatal(err)
	}
	bouton = true
	a := ajouterTest(t, "nanoleaf", "127.0.0.1")
	if a.ID != "nl-s19124c0001" || a.LEDs != 4 || a.Lumiere != 60 {
		t.Fatalf("%+v", vue(a))
	}
	if b, _ := json.Marshal(etatComplet()); strings.Contains(string(b), "secretNanoleaf") {
		t.Error("le jeton sort par l'API")
	}
	verifierLampe(t, a, f)
	if _, b := f.recu(); len(b) != 2+4*8 || b[1] != 4 || b[3] != 10 {
		t.Errorf("trame : % x", b)
	}
	if cfg.Appareils[0].Cle != "secretNanoleaf" {
		t.Error("jeton non conservé")
	}
}

func TestHsbk(t *testing.T) {
	le := binary.LittleEndian
	for _, c := range []struct {
		q       px
		h, s, b int
	}{{px{255, 0, 0}, 0, 65535, 65535}, {px{0, 255, 0}, 21845, 65535, 65535}, {px{0, 0, 128}, 43690, 65535, 32896}, {px{255, 255, 255}, 0, 0, 65535}, {px{}, 0, 0, 0}, {px{255, 0, 255}, 54612, 65535, 65535}} {
		b := hsbk(c.q, 1)
		for i, veut := range []int{c.h, c.s, c.b} {
			if v := int(le.Uint16(b[2*i:])); v < veut-2 || v > veut+2 {
				t.Errorf("%v : champ %d = %d au lieu de %d", c.q, i, v, veut)
			}
		}
	}
}

// Chaque LED doit recevoir un point existant, dans toutes les dispositions et pour tous les effets.
func TestZones(t *testing.T) {
	mur := zones{n: 9, pas: 87, rang: true}
	for i := range 9 {
		mur.pos = append(mur.pos, coord{X: float64(i%3) * 100, Y: float64(i/3)*87 + float64(i%2)*30})
	}
	for nom, z := range map[string]zones{"fil": {n: 30}, "grand fil": {n: 3000}, "8 × 8": grilleLED(8, 8), "64 × 64": grilleLED(64, 64), "ligne": grilleLED(40, 1), "mur": mur, "bougie": grilleLED(5, 6)} {
		for _, g := range genres {
			f, index := z.forme(g.ID, false, false)
			for _, k := range index {
				if k < 0 || k >= len(f.leds) {
					t.Fatalf("%s, %s : point %d sur %d", nom, g.ID, k, len(f.leds))
				}
			}
			if len(index) != z.n || len(f.leds) > pointsMax+400 {
				t.Errorf("%s, %s : %d LED, %d points", nom, g.ID, len(index), len(f.leds))
			}
			for i := range effets {
				if effets[i].Genre != g.ID || len(f.leds) > 300 {
					continue
				}
				an := nouvelleAnimation(&effets[i], f, "Bonne année", 4)
				vif := 0.0
				for range min(an.nb, 40) {
					for _, q := range an.suivante() {
						for _, v := range q {
							if math.IsNaN(v) {
								t.Fatalf("%s : couleur invalide pour %s", nom, effets[i].ID)
							}
							vif = max(vif, v)
						}
					}
				}
				if vif < 30 {
					t.Errorf("%s : %s reste noir", nom, effets[i].ID)
				}
			}
		}
	}
	// Une matrice garde le haut en haut et la gauche à gauche.
	f, index := grilleLED(8, 4).forme("rideau", false, false)
	if a, b := f.leds[index[0]], f.leds[index[31]]; f.C != 8 || f.R != 4 || a.h != 1 || a.a != 0 || a.r != 0 || b.h != 0 || b.a != 1 || b.c != 7 {
		t.Errorf("coins : %+v %+v", a, b)
	}
}

// Une image doit être prête bien avant la suivante, même sur un grand panneau.
func BenchmarkImage(b *testing.B) {
	for _, id := range []string{"rideau/galaxie", "rideau/neige", "rideau/feu", "rideau/confettis"} {
		b.Run(id, func(b *testing.B) {
			f, _ := grilleLED(40, 40).forme("rideau", false, false)
			an := nouvelleAnimation(effetParID(id), f, "", 20)
			for b.Loop() {
				an.suivante()
			}
		})
	}
}
