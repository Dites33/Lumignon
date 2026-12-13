package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

var httpc = &http.Client{Timeout: 60 * time.Second}

// Device est une guirlande Twinkly du réseau local.
type Device struct {
	IP         string `json:"ip"`
	Name       string `json:"name"`
	LEDs       int    `json:"leds"`
	Effect     string `json:"effect"`
	Brightness int    `json:"brightness"`
	Busy       bool   `json:"busy"`
	Error      string `json:"error"`

	rgbw bool
	leds []led
	enr  bool

	mu      sync.Mutex // une opération à la fois par appareil
	token   string
	expires time.Time
}

func (d *Device) url(p string) string { return "http://" + d.IP + "/xled/v1/" + p }

var errUnauthorized = errors.New("session expirée")

func (d *Device) do(method, path string, in any, bin []byte, out any, auth bool) error {
	var body io.Reader
	ctype := "application/json"
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	} else if bin != nil {
		body = bytes.NewReader(bin)
		ctype = "application/octet-stream"
	}
	req, err := http.NewRequest(method, d.url(path), body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", ctype)
	if auth {
		req.Header.Set("X-Auth-Token", d.token)
	}
	res, err := httpc.Do(req)
	if err != nil {
		return fmt.Errorf("pas de réponse")
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode == 401 {
		return errUnauthorized
	}
	var c struct {
		Code int `json:"code"`
	}
	if json.Unmarshal(raw, &c) != nil || c.Code != 1000 {
		if res.StatusCode == 401 || bytes.Contains(bytes.ToLower(raw), []byte("token")) {
			return errUnauthorized
		}
		return fmt.Errorf("%s : %s", path, strings.TrimSpace(string(raw)))
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func (d *Device) login() error {
	ch := make([]byte, 32)
	rand.Read(ch)
	var r struct {
		Token   string `json:"authentication_token"`
		Expires int    `json:"authentication_token_expires_in"`
		Resp    string `json:"challenge-response"`
	}
	if err := d.do("POST", "login", map[string]string{"challenge": base64.StdEncoding.EncodeToString(ch)}, nil, &r, false); err != nil {
		return err
	}
	d.token = r.Token
	if r.Expires <= 0 {
		r.Expires = 14400
	}
	d.expires = time.Now().Add(time.Duration(r.Expires-120) * time.Second)
	return d.do("POST", "verify", map[string]string{"challenge-response": r.Resp}, nil, nil, true)
}

// call appelle l'API authentifiée, en se reconnectant si l'appli Twinkly ou HA a repris la main.
func (d *Device) call(method, path string, in any, out any) error {
	return d.callBin(method, path, in, nil, out)
}

func (d *Device) callBin(method, path string, in any, bin []byte, out any) error {
	if d.token == "" || time.Now().After(d.expires) {
		if err := d.login(); err != nil {
			return err
		}
	}
	err := d.do(method, path, in, bin, out, true)
	if err == errUnauthorized {
		if err = d.login(); err == nil {
			err = d.do(method, path, in, bin, out, true)
		}
	}
	return err
}

// probe interroge une adresse et renvoie l'appareil s'il s'agit d'une Twinkly.
func probe(ip string) *Device {
	d := &Device{IP: ip}
	var g struct {
		Name    string `json:"device_name"`
		LEDs    int    `json:"number_of_led"`
		Profile string `json:"led_profile"`
	}
	c := &http.Client{Timeout: 1500 * time.Millisecond}
	res, err := c.Get(d.url("gestalt"))
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&g) != nil || g.LEDs == 0 {
		return nil
	}
	d.Name, d.LEDs, d.rgbw = g.Name, g.LEDs, strings.ToUpper(g.Profile) == "RGBW"
	return d
}

// setup lit la disposition des LED, la luminosité et l'effet en cours.
func (d *Device) setup() {
	var lay struct {
		Source string  `json:"source"`
		Coords []coord `json:"coordinates"`
	}
	source := "linear"
	coords := make([]coord, d.LEDs)
	if d.call("GET", "led/layout/full", nil, &lay) == nil && len(lay.Coords) == d.LEDs {
		source, coords = strings.ToLower(lay.Source), lay.Coords
	}
	d.leds, d.enr = positions(coords, source, false)

	d.Brightness = 100
	var b struct {
		Value int    `json:"value"`
		Mode  string `json:"mode"`
	}
	if d.call("GET", "led/out/brightness", nil, &b) == nil && b.Mode == "enabled" {
		d.Brightness = b.Value
	}
	var m struct {
		Mode string `json:"mode"`
	}
	if d.call("GET", "led/mode", nil, &m) == nil {
		switch m.Mode {
		case "off":
			d.Effect = "off"
		case "movie":
			var cur struct {
				Name string `json:"name"`
			}
			if d.call("GET", "movies/current", nil, &cur) == nil {
				for _, e := range effects {
					if e.Movie == cur.Name {
						d.Effect = e.ID
					}
				}
			}
		}
	}
}

func (d *Device) setBrightness(v int) error {
	return d.call("POST", "led/out/brightness", map[string]any{"mode": "enabled", "type": "A", "value": v}, nil)
}

func (d *Device) setMode(m string) error {
	return d.call("POST", "led/mode", map[string]string{"mode": m}, nil)
}

type movie struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	UniqueID string `json:"unique_id"`
}

type movies struct {
	Movies    []movie `json:"movies"`
	Available int     `json:"available_frames"`
}

func (d *Device) movies() (movies, error) {
	var m movies
	m.Available = 1 << 30
	err := d.call("GET", "movies", nil, &m)
	return m, err
}

func uuid4() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// upload calcule l'effet et l'envoie comme film sur le contrôleur (méthode firmware 2.x).
func (d *Device) upload(e *effectDef, fps int) (movie, error) {
	bin, nb := film(e, d.leds, d.enr, d.rgbw, 0.9, fps)
	if fps <= 0 {
		fps = e.FPS
	}
	if err := d.setMode("color"); err != nil {
		return movie{}, err
	}
	uid := uuid4()
	desc := "rgb_raw"
	if d.rgbw {
		desc = "rgbw_raw"
	}
	if err := d.call("POST", "movies/new", map[string]any{
		"name": e.Movie, "unique_id": uid, "descriptor_type": desc,
		"leds_per_frame": d.LEDs, "frames_number": nb, "fps": fps,
	}, nil); err != nil {
		return movie{}, err
	}
	if err := d.callBin("POST", "movies/full", nil, bin, nil); err != nil {
		return movie{}, err
	}
	m, err := d.movies()
	if err != nil {
		return movie{}, err
	}
	norm := func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "-", "")) }
	var best *movie
	for i := range m.Movies {
		if norm(m.Movies[i].UniqueID) == norm(uid) {
			return m.Movies[i], nil
		}
		if best == nil || m.Movies[i].ID > best.ID {
			best = &m.Movies[i]
		}
	}
	if best == nil {
		return movie{}, errors.New("film envoyé mais introuvable")
	}
	return *best, nil
}

func (d *Device) playMovie(id int) error {
	if err := d.call("POST", "movies/current", map[string]int{"id": id}, nil); err != nil {
		if err2 := d.call("POST", "led/movies/current", map[string]int{"id": id}, nil); err2 != nil {
			return err
		}
	}
	return d.setMode("movie")
}

// load charge une liste d'effets (réutilise ceux déjà présents) et la lance.
// Un effet = joué en boucle ; plusieurs = playlist de parEffet secondes chacun.
func (d *Device) load(ids []string, parEffet float64) error {
	m, err := d.movies()
	if err != nil {
		return err
	}
	have := map[string]movie{}
	for _, mv := range m.Movies {
		have[mv.Name] = mv
	}
	var missing []*effectDef
	need := 0
	for _, id := range ids {
		e := effectByID(id)
		if _, ok := have[e.Movie]; !ok {
			missing = append(missing, e)
			need += int(math.Round(e.Duration * float64(e.FPS)))
		}
	}
	// Plus de place : on repart d'un contrôleur vide (16 films max).
	if len(m.Movies)+len(missing) > 16 || need > m.Available {
		d.setMode("color")
		d.call("DELETE", "playlist", nil, nil)
		if err := d.call("DELETE", "movies", nil, nil); err != nil {
			return err
		}
		have = map[string]movie{}
		missing = missing[:0]
		for _, id := range ids {
			missing = append(missing, effectByID(id))
		}
		if m, err = d.movies(); err != nil {
			return err
		}
	}
	for _, e := range missing {
		fps := e.FPS
		if avail := m.Available; float64(fps)*e.Duration > float64(avail) {
			fps = int(float64(avail) / e.Duration)
			if fps < 6 {
				continue
			}
		}
		mv, err := d.upload(e, fps)
		if err != nil {
			return err
		}
		have[e.Movie] = mv
		m.Available -= int(math.Round(e.Duration * float64(fps)))
	}
	type entry struct {
		UniqueID string `json:"unique_id"`
		Duration int    `json:"duration"`
	}
	var entries []entry
	var first movie
	for _, id := range ids {
		e := effectByID(id)
		mv, ok := have[e.Movie]
		if !ok {
			continue
		}
		if len(entries) == 0 {
			first = mv
		}
		entries = append(entries, entry{mv.UniqueID, int(math.Max(e.Duration, math.Ceil(parEffet/e.Duration)*e.Duration))})
	}
	if len(entries) == 0 {
		return errors.New("mémoire pleine")
	}
	if len(entries) == 1 {
		return d.playMovie(first.ID)
	}
	d.call("DELETE", "playlist", nil, nil)
	if err := d.call("POST", "playlist", map[string]any{"entries": entries}, nil); err != nil {
		return err
	}
	return d.setMode("playlist")
}

// --- Découverte ---

func discover() []*Device {
	found := map[string]bool{}
	var mu sync.Mutex
	add := func(ip string) bool {
		mu.Lock()
		defer mu.Unlock()
		if found[ip] {
			return false
		}
		found[ip] = true
		return true
	}
	ips := make(chan string, 512)
	var wg sync.WaitGroup

	// 1. Diffusion UDP (port 5555)
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{})
		if err != nil {
			return
		}
		defer conn.Close()
		msg := append([]byte{1}, "discover"...)
		for _, b := range broadcasts() {
			conn.WriteToUDP(msg, &net.UDPAddr{IP: b, Port: 5555})
		}
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 256)
		for {
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if n >= 6 && string(buf[4:6]) == "OK" {
				ips <- net.IPv4(buf[3], buf[2], buf[1], buf[0]).String()
			}
		}
	}()

	// 2. Balayage HTTP des sous-réseaux /24 locaux (au cas où l'UDP est filtré)
	sem := make(chan struct{}, 64)
	for _, n := range localNets() {
		for h := 1; h < 255; h++ {
			ip := net.IPv4(n[0], n[1], n[2], byte(h)).String()
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				c := net.Dialer{Timeout: 400 * time.Millisecond}
				if conn, err := c.Dial("tcp", ip+":80"); err == nil {
					conn.Close()
					ips <- ip
				}
			}()
		}
	}
	go func() { wg.Wait(); close(ips) }()

	var out []*Device
	var pw sync.WaitGroup
	for ip := range ips {
		if !add(ip) {
			continue
		}
		pw.Add(1)
		go func() {
			defer pw.Done()
			if d := probe(ip); d != nil {
				d.setup()
				mu.Lock()
				out = append(out, d)
				mu.Unlock()
			}
		}()
	}
	pw.Wait()
	return out
}

func localNets() [][]byte {
	var r [][]byte
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				if ip := n.IP.To4(); ip != nil && ip.IsPrivate() {
					r = append(r, []byte{ip[0], ip[1], ip[2]})
				}
			}
		}
	}
	return r
}

func broadcasts() []net.IP {
	r := []net.IP{net.IPv4bcast}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				if ip := n.IP.To4(); ip != nil {
					b := make(net.IP, 4)
					for k := range b {
						b[k] = ip[k] | ^n.Mask[len(n.Mask)-4+k]
					}
					r = append(r, b)
				}
			}
		}
	}
	return r
}
