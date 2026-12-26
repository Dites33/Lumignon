package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fausseDirigera struct {
	couleur, blanche, simple, coupee *fausseLampe
	bouton                           atomic.Bool
	annonces                         chan string // messages envoyés sur la connexion ouverte
}

// fauxIkea : un boîtier, une lampe couleur, une à blanc réglable, une sans variateur, une coupée au mur, et un capteur.
func fauxIkea(t *testing.T) *fausseDirigera {
	pas, ecart, att := pasIkea, ecartIkea, attenteIkea
	pasIkea, ecartIkea, attenteIkea = 40*time.Millisecond, time.Millisecond, 600*time.Millisecond
	t.Cleanup(func() { pasIkea, ecartIkea, attenteIkea = pas, ecart, att })
	d := &fausseDirigera{&fausseLampe{lumiere: 70}, &fausseLampe{lumiere: 30}, &fausseLampe{}, &fausseLampe{}, atomic.Bool{}, make(chan string, 8)}
	lampes := map[string]*fausseLampe{"Aa_1": d.couleur, "bb_1": d.blanche, "cc_1": d.simple, "dd_1": d.coupee}
	noms := map[string]string{"Aa_1": "Lampadaire", "bb_1": "Cuisine", "cc_1": "Couloir", "dd_1": "Cave"}
	recoit := map[string][]string{"Aa_1": {"isOn", "lightLevel", "colorTemperature", "colorHue", "colorSaturation"}, "bb_1": {"isOn", "lightLevel", "colorTemperature"}, "cc_1": {"isOn"}, "dd_1": {"isOn", "lightLevel"}}
	modeles := map[string]string{"Aa_1": "TRADFRI bulb E27 CWS 806lm", "bb_1": "TRADFRI bulb E27 WS opal 1000lm", "cc_1": "Lampe", "dd_1": "STOFTMOLN ceiling/wall lamp WW37"}
	decrire := func(id string) map[string]any {
		f := lampes[id]
		f.mu.Lock()
		defer f.mu.Unlock()
		return map[string]any{"id": id, "type": "light", "isReachable": id != "dd_1", "capabilities": map[string]any{"canReceive": recoit[id]},
			"attributes": map[string]any{"customName": noms[id], "model": modeles[id], "isOn": f.allumee, "lightLevel": f.lumiere, "colorTemperatureMin": 250, "colorTemperatureMax": 454}} // mireds, comme une KAJPLATS
	}
	var defi atomic.Value
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/oauth/authorize":
			defi.Store(r.URL.Query().Get("code_challenge"))
			w.Write([]byte(`{"code":"c1"}`))
			return
		case "/v1/oauth/token":
			h := sha256.Sum256([]byte(r.FormValue("code_verifier")))
			if !d.bouton.Load() || r.FormValue("code") != "c1" || base64.RawURLEncoding.EncodeToString(h[:]) != defi.Load() {
				w.WriteHeader(403)
				return
			}
			w.Write([]byte(`{"access_token":"secretIkea"}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer secretIkea" {
			w.WriteHeader(401)
			return
		}
		if r.URL.Path == "/v1" {
			h := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
			c, rw, _ := w.(http.Hijacker).Hijack()
			defer c.Close()
			fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(h[:]))
			rw.Flush()
			go io.Copy(io.Discard, rw)
			for m := range d.annonces {
				if m == "fin" {
					return
				}
				n := len(m) / 2 // en deux morceaux, comme la norme le permet
				for i, b := range []string{m[:n], m[n:]} {
					rw.Write([]byte{[]byte{1, 0x80}[i], 126, byte(len(b) >> 8), byte(len(b))})
					rw.WriteString(b)
				}
				rw.Write([]byte{0x89, 2, 'o', 'k'})
				rw.Flush()
			}
			return
		}
		if r.URL.Path == "/v1/devices" {
			json.NewEncoder(w).Encode([]any{decrire("Aa_1"), decrire("bb_1"), decrire("cc_1"), decrire("dd_1"), map[string]any{"id": "ee_1", "type": "sensor", "attributes": map[string]any{"model": "VINDSTYRKA"}},
				map[string]any{"id": "ff_1", "type": "controller", "deviceType": "shortcutController", "isReachable": true, "attributes": map[string]any{"customName": "Bouton du salon", "model": "TRADFRI SHORTCUT Button", "batteryPercentage": 80, "isOn": false}, "room": map[string]any{"name": "Salon"}},
				map[string]any{"id": "gg_1", "type": "sensor", "deviceType": "motionSensor", "isReachable": true, "attributes": map[string]any{"customName": "Détecteur du couloir", "model": "VALLHORN Wireless Motion Sensor", "batteryPercentage": 8, "isOn": false, "isDetected": false}, "room": map[string]any{"name": "Couloir"}},
				map[string]any{"id": "hh_1", "type": "sensor", "deviceType": "openCloseSensor", "isReachable": true, "attributes": map[string]any{"customName": "Porte d'entrée", "model": "PARASOLL Door/Window Sensor", "batteryPercentage": 92, "isOpen": false}, "room": map[string]any{"name": "Entrée"}}})
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/v1/devices/")
		f := lampes[id]
		if f == nil {
			w.WriteHeader(404)
			return
		}
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(decrire(id))
			return
		}
		var q []struct {
			Attributes     map[string]any
			TransitionTime int
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil || len(q) != 1 {
			t.Error("ordre illisible")
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		for k, v := range q[0].Attributes {
			if !slices.Contains(recoit[id], k) {
				t.Errorf("%s ne connaît pas %s", id, k)
			}
			switch k {
			case "isOn":
				f.allumee = v.(bool)
			case "lightLevel":
				f.lumiere = int(v.(float64))
			case "colorHue", "colorTemperature":
				b, _ := json.Marshal(q[0].Attributes)
				f.images = append(f.images, b)
			}
		}
		w.WriteHeader(202)
	}))
	t.Cleanup(s.Close)
	portIkea = s.Listener.Addr().(*net.TCPAddr).Port
	return d
}

func TestIkea(t *testing.T) {
	preparerMarques(t)
	d := fauxIkea(t)
	if _, err := ajouterManuel("ikea", "127.0.0.1"); err == nil || !strings.Contains(err.Error(), "n'a pas été vu") {
		t.Fatal(err)
	}
	time.AfterFunc(50*time.Millisecond, func() { d.bouton.Store(true) })
	a := ajouterTest(t, "ikea", "127.0.0.1")
	if len(cfg.Appareils) != 4 || a.ID != "ik-Aa_1" || a.NomUsine != "Lampadaire" || a.Blanc || a.Lumiere != 70 {
		t.Fatalf("%d lampes, %+v", len(cfg.Appareils), vue(a))
	}
	b, c, e := cfg.Appareils[1], cfg.Appareils[2], cfg.Appareils[3]
	if !b.Blanc || !b.EnLigne || !c.EnLigne || e.EnLigne {
		t.Errorf("%+v %+v %+v", vue(b), vue(c), vue(e))
	}
	if j, _ := json.Marshal(etatComplet()); strings.Contains(string(j), "secretIkea") {
		t.Error("le jeton sort par l'API")
	}
	verifierLampe(t, a, d.couleur)
	if err := jouer([]cible{{a: a, contenu: Contenu{Type: "musique"}}}, false)[a.ID]; err == nil {
		t.Error("musique acceptée")
	}

	// Blanc réglable : une couleur devient le blanc le plus proche, dans les bornes de la lampe.
	for couleur, veut := range map[string]string{"#ff5000": `{"colorTemperature":2203}`, "#2040ff": `{"colorTemperature":4000}`, "k3000": `{"colorTemperature":3000}`} {
		lancerTest(t, b, Contenu{"couleur", couleur})
		if _, x := d.blanche.recu(); string(x) != veut {
			t.Errorf("%s : %s", couleur, x)
		}
	}
	n, _ := d.blanche.recu()
	lancerTest(t, b, Contenu{"effet", "guirlande/arcligne"})
	time.Sleep(300 * time.Millisecond)
	if k, _ := d.blanche.recu(); k != n+1 {
		t.Errorf("%d blancs envoyés au lieu d'un", k-n)
	}
	if err := b.eteindre(); err != nil || d.blanche.allume() {
		t.Error("extinction :", err)
	}

	// Sans variateur : elle s'allume et s'éteint, sans autre ordre.
	lancerTest(t, c, Contenu{"effet", "guirlande/arcligne"})
	if _, msg := changerLumiere(c.ID, 40); msg != "" || !d.simple.allume() {
		t.Error(msg)
	}
	if err := c.eteindre(); err != nil || d.simple.allume() {
		t.Error("extinction :", err)
	}

	// Une nouvelle recherche garde les réglages et retrouve les quatre lampes.
	if l := chercherIkea([]string{"127.0.0.1"}, nil); len(l) != 4 {
		t.Error(len(l), "lampes retrouvées")
	}
}

// Un appareil qui se fait passer pour la Dirigera ne reçoit jamais le jeton.
func TestIkeaImposteur(t *testing.T) {
	preparerMarques(t)
	d := fauxIkea(t)
	d.bouton.Store(true)
	cle := ajouterTest(t, "ikea", "127.0.0.1").Cle
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	m := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, m, m, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	var recu atomic.Bool
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { recu.Store(true) }))
	s.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: k}}}
	s.StartTLS()
	defer s.Close()
	portIkea = s.Listener.Addr().(*net.TCPAddr).Port
	if _, err := boitierDe(cle).lampes("127.0.0.1"); err == nil || recu.Load() {
		t.Error("l'imposteur a reçu une demande :", err)
	}
	if len(autoriteIkea.Subjects()) != 1 { //nolint:staticcheck
		t.Error("autorité IKEA illisible")
	}
}

func TestIkeaBlancs(t *testing.T) {
	for _, c := range []struct {
		q         px
		bas, haut int
	}{{px{255, 120, 20}, 2000, 2300}, {px{255, 255, 255}, 6000, 6500}, {px{0, 0, 255}, 6500, 6500}} {
		if k := kelvinsProches(c.q); k < c.bas || k > c.haut {
			t.Errorf("%v : %d K", c.q, k)
		}
	}
	var l lampeIkea
	l.Attributs.TempA, l.Attributs.TempB = 4000, 2202
	if b, h := l.blancs(); b != 2202 || h != 4000 {
		t.Error(b, h)
	}
}
