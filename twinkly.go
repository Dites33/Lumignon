package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha1"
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

// pause est raccourcie dans les tests.
var pause = time.Second

// twinkly parle à l'API locale d'une guirlande (/xled/v1).
type twinkly struct {
	ip     string
	rgbw   bool
	source string
	coords []coord
	pret   bool // disposition des LED déjà lue
	jeton  string
	expire time.Time
}

var (
	errSession = errors.New("Une autre application a pris la main sur la guirlande. Fermez l'appli Twinkly, puis réessayez.")
	errAbsente = errors.New("La guirlande ne répond pas.")
)

func (d *twinkly) url(p string) string { return "http://" + d.ip + "/xled/v1/" + p }

func (d *twinkly) requete(method, path string, in any, bin []byte, out any) error {
	var body io.Reader
	ctype := "application/json"
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	} else if bin != nil {
		body, ctype = bytes.NewReader(bin), "application/octet-stream"
	}
	req, err := http.NewRequest(method, d.url(path), body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", ctype)
	if d.jeton != "" {
		req.Header.Set("X-Auth-Token", d.jeton)
	}
	res, err := httpc.Do(req)
	if err != nil {
		return errAbsente
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return errAbsente
	}
	var c struct {
		Code int `json:"code"`
	}
	if json.Unmarshal(raw, &c) != nil || c.Code != 1000 {
		if res.StatusCode == 401 || bytes.Contains(bytes.ToLower(raw), []byte("token")) {
			return errSession
		}
		return fmt.Errorf("La guirlande a refusé « %s » : %s", path, strings.TrimSpace(string(raw)))
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// connexion ouvre une session ; recommence depuis le début si la guirlande refuse.
func (d *twinkly) connexion() error {
	var err error
	for essai := 1; essai <= 5; essai++ {
		if essai > 1 {
			time.Sleep(time.Duration(min(essai-1, 3)) * pause)
		}
		d.jeton = ""
		ch := make([]byte, 32)
		rand.Read(ch)
		var r struct {
			Jeton   string `json:"authentication_token"`
			Expire  int    `json:"authentication_token_expires_in"`
			Reponse string `json:"challenge-response"`
		}
		if err = d.requete("POST", "login", map[string]string{"challenge": base64.StdEncoding.EncodeToString(ch)}, nil, &r); err != nil {
			if err == errAbsente && essai >= 2 {
				return err
			}
			continue
		}
		d.jeton = r.Jeton
		if r.Expire <= 0 {
			r.Expire = 14400
		}
		d.expire = time.Now().Add(time.Duration(r.Expire-120) * time.Second)
		if err = d.requete("POST", "verify", map[string]string{"challenge-response": r.Reponse}, nil, nil); err == nil {
			return nil
		}
	}
	d.jeton = ""
	return err
}

func (d *twinkly) appel(method, path string, in any, out any) error {
	return d.appelBin(method, path, in, nil, out)
}

// appelBin appelle l'API et se reconnecte si une autre application a pris la session.
func (d *twinkly) appelBin(method, path string, in any, bin []byte, out any) error {
	var err error
	for essai := 1; essai <= 4; essai++ {
		if d.jeton == "" || time.Now().After(d.expire) {
			if err = d.connexion(); err != nil {
				return err
			}
		}
		if err = d.requete(method, path, in, bin, out); err != errSession {
			return err
		}
		d.jeton = ""
	}
	return err
}

// sonder interroge une adresse et renvoie l'appareil s'il s'agit d'une Twinkly.
func sonder(ip string) *Appareil {
	d := &twinkly{ip: ip}
	var g struct {
		Nom    string `json:"device_name"`
		LEDs   int    `json:"number_of_led"`
		Modele string `json:"product_code"`
		MAC    string `json:"mac"`
		UUID   string `json:"uuid"`
	}
	c := &http.Client{Timeout: 2500 * time.Millisecond}
	res, err := c.Get(d.url("gestalt"))
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&g) != nil || g.LEDs == 0 {
		return nil
	}
	id := strings.ToLower(g.MAC)
	if id == "" {
		id = strings.ToLower(g.UUID)
	}
	if id == "" {
		id = ip
	}
	a := &Appareil{ID: "tw-" + id, Marque: "twinkly", IP: ip, NomUsine: g.Nom, LEDs: g.LEDs, Modele: g.Modele, Films: map[string]string{}}
	a.Genre = genreTwinkly(g.Modele, g.Nom, "")
	return a
}

// genreTwinkly devine le type de guirlande ; l'utilisateur peut le corriger.
func genreTwinkly(modele, nom, source string) string {
	m, n := strings.ToUpper(modele), strings.ToLower(nom)
	switch {
	case strings.HasPrefix(m, "TWW"), strings.HasPrefix(m, "TWC"), strings.Contains(n, "rideau"), strings.Contains(n, "curtain"):
		return "rideau"
	case source == "3d", strings.Contains(n, "sapin"), strings.Contains(n, "tree"), strings.HasPrefix(m, "TWP"), strings.HasPrefix(m, "TWT"):
		return "arbre"
	case source == "2d":
		return "rideau"
	}
	return "guirlande"
}

// lire récupère la disposition des LED, la luminosité et l'état en cours.
func (d *twinkly) lire(a *Appareil) {
	s := sonder(d.ip)
	if s == nil || s.ID != a.ID {
		a.maj(func() { a.EnLigne = false })
		return
	}
	if err := d.lireDisposition(a); err != nil {
		a.maj(func() { a.EnLigne, a.Erreur = err != errAbsente, err.Error() })
		return
	}
	var b struct {
		Valeur int    `json:"value"`
		Mode   string `json:"mode"`
	}
	lum := 100
	if d.appel("GET", "led/out/brightness", nil, &b) == nil && b.Mode == "enabled" {
		lum = b.Valeur
	}
	var m struct {
		Mode string `json:"mode"`
	}
	d.appel("GET", "led/mode", nil, &m)
	a.maj(func() {
		a.EnLigne, a.Lumiere = true, lum
		if a.Erreur == errAbsente.Error() || a.Erreur == errSession.Error() {
			a.Erreur = ""
		}
		a.Allume = m.Mode != "off" && m.Mode != ""
		if a.Allume && a.Joue.Type == "" && (m.Mode == "movie" || m.Mode == "playlist") {
			a.Joue = a.Dernier
		}
	})
}

func (d *twinkly) lireDisposition(a *Appareil) error {
	if d.pret {
		return nil
	}
	var g struct {
		Profil string `json:"led_profile"`
	}
	if err := d.appel("GET", "gestalt", nil, &g); err != nil {
		return err
	}
	var l struct {
		Source string  `json:"source"`
		Coords []coord `json:"coordinates"`
	}
	d.source, d.coords = "linear", make([]coord, a.LEDs)
	if err := d.appel("GET", "led/layout/full", nil, &l); err == nil && len(l.Coords) == a.LEDs {
		d.source, d.coords = strings.ToLower(l.Source), l.Coords
	} else if err == errAbsente || err == errSession {
		return err
	}
	d.rgbw, d.pret = strings.ToUpper(g.Profil) == "RGBW", true
	a.maj(func() {
		if a.Genre == "guirlande" && len(a.Films) == 0 && a.Dernier.Type == "" {
			a.Genre = genreTwinkly(a.Modele, a.NomUsine, d.source)
		}
	})
	return nil
}

type filmTw struct {
	ID       int    `json:"id"`
	Nom      string `json:"name"`
	UniqueID string `json:"unique_id"`
}

type filmsTw struct {
	Films []filmTw `json:"movies"`
	Libre int      `json:"available_frames"`
}

func (d *twinkly) films() (filmsTw, error) {
	m := filmsTw{Libre: 1 << 30}
	err := d.appel("GET", "movies", nil, &m)
	return m, err
}

func normeID(s string) string { return strings.ToLower(strings.ReplaceAll(s, "-", "")) }

func uuid4() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// signature change dès que le rendu de l'effet changerait.
func (d *twinkly) signature(a *Appareil, e *effet, fps int) string {
	texte := ""
	if e.ID == "rideau/texte" {
		texte = texteNormalise(a.Texte)
	}
	c, _ := json.Marshal(d.coords)
	h := sha1.Sum([]byte(fmt.Sprint(versionRendu, e.ID, fps, a.Genre, a.Inverser, a.Miroir, texte, d.rgbw, d.source, string(c))))
	return fmt.Sprintf("%x", h[:8])
}

// versionRendu : à augmenter quand le calcul d'un effet change.
const versionRendu = 1

func (d *twinkly) envoyerFilm(a *Appareil, e *effet, f forme, fps int) (filmTw, error) {
	bin, nb := film(e, f, a.Texte, d.rgbw, 1, fps)
	desc := "rgb_raw"
	if d.rgbw {
		desc = "rgbw_raw"
	}
	var err error
	for essai := 1; essai <= 3; essai++ {
		if essai > 1 {
			a.etape("Coupure, nouvel essai : " + e.Nom)
			time.Sleep(pause)
			d.jeton = ""
		}
		uid := uuid4() // en minuscules : le firmware 2.11 refuse les majuscules
		if err = d.appel("POST", "led/mode", map[string]string{"mode": "color"}, nil); err != nil {
			continue
		}
		if err = d.appel("POST", "movies/new", map[string]any{"name": e.film(), "unique_id": uid, "descriptor_type": desc,
			"leds_per_frame": len(f.leds), "frames_number": nb, "fps": fps}, nil); err != nil {
			continue
		}
		if err = d.appelBin("POST", "movies/full", nil, bin, nil); err != nil {
			continue
		}
		var m filmsTw
		if m, err = d.films(); err != nil {
			continue
		}
		for _, x := range m.Films {
			if normeID(x.UniqueID) == normeID(uid) {
				return x, nil
			}
		}
		err = errors.New("L'effet envoyé est introuvable dans la guirlande.")
	}
	return filmTw{}, err
}

// preparer met les effets dans la guirlande et renvoie la fonction qui les lance.
func (d *twinkly) preparer(a *Appareil, p piste, forcer bool) (func() error, error) {
	if err := d.lireDisposition(a); err != nil {
		return nil, err
	}
	f := nouvelleForme(a.Genre, d.coords, d.source, a.Inverser, a.Miroir)
	m, err := d.films()
	if err != nil {
		return nil, err
	}
	presents := map[string]filmTw{}
	for _, x := range m.Films {
		presents[normeID(x.UniqueID)] = x
	}
	connus := map[string]bool{}
	for sig, uid := range a.Films { // on oublie les films effacés ailleurs
		if _, ok := presents[normeID(uid)]; ok {
			connus[normeID(uid)] = true
		} else {
			a.maj(func() { delete(a.Films, sig) })
		}
	}
	choisis := map[*effet]filmTw{}
	var manquants []*effet
	besoin := 0
	trier := func() {
		manquants, besoin = nil, 0
		vus := map[*effet]bool{}
		for _, e := range p.effets {
			if vus[e] {
				continue
			}
			vus[e] = true
			trouve := false
			for fps := e.FPS; fps >= 6 && !trouve; fps-- {
				if uid, ok := a.Films[d.signature(a, e, fps)]; ok {
					choisis[e], trouve = presents[normeID(uid)], true
				}
			}
			if !trouve {
				manquants = append(manquants, e)
				besoin += int(math.Round(e.duree(a.Texte, f) * float64(e.FPS)))
			}
		}
	}
	trier()
	if len(manquants) > 0 && (len(m.Films)+len(manquants) > 16 || besoin > m.Libre) && len(m.Films) > 0 {
		autres := len(m.Films) - len(connus)
		if autres > 0 && !forcer && !a.FaireDePlace {
			return nil, errMemoire{autres, len(m.Films)}
		}
		a.etape("Libération de la mémoire")
		if err := d.appel("POST", "led/mode", map[string]string{"mode": "color"}, nil); err != nil {
			return nil, err
		}
		d.appel("DELETE", "playlist", nil, nil)
		if err := d.appel("DELETE", "movies", nil, nil); err != nil {
			return nil, err
		}
		a.maj(func() { a.Films = map[string]string{} })
		choisis = map[*effet]filmTw{}
		trier()
		if m, err = d.films(); err != nil {
			return nil, err
		}
	}
	// S'il manque de la mémoire, tous les effets perdent un peu de fluidité plutôt qu'un seul.
	facteur := math.Min(1, float64(m.Libre)/math.Max(1, float64(besoin)))
	var dernier error
	for i, e := range manquants {
		fps := int(math.Floor(float64(e.FPS)*facteur + 1e-9))
		if fps < 6 {
			dernier = errors.New("La mémoire de la guirlande est trop petite pour tous ces effets.")
			continue
		}
		a.etape(fmt.Sprintf("%s (%d/%d)", e.Nom, i+1, len(manquants)))
		x, err := d.envoyerFilm(a, e, f, fps)
		if err != nil {
			dernier = err
			if err == errAbsente {
				break
			}
			continue // un effet raté n'empêche pas les autres
		}
		choisis[e] = x
		sig := d.signature(a, e, fps)
		a.maj(func() { a.Films[sig] = x.UniqueID; enregistrer() })
	}
	type entree struct {
		UniqueID string `json:"unique_id"`
		Duree    int    `json:"duration"`
	}
	var entrees []entree
	var premier filmTw
	for i, e := range p.effets {
		x, ok := choisis[e]
		if !ok {
			if len(entrees) > 0 { // on garde la synchronisation avec les autres guirlandes
				entrees[len(entrees)-1].Duree += p.secondes[i]
			}
			continue
		}
		if len(entrees) == 0 {
			premier = x
		}
		entrees = append(entrees, entree{x.UniqueID, p.secondes[i]})
	}
	if len(entrees) == 0 {
		if dernier == nil {
			dernier = errors.New("Aucun effet n'a pu être chargé.")
		}
		return nil, dernier
	}
	a.etape("Prêt")
	return func() error {
		if len(entrees) == 1 {
			if err := d.appel("POST", "movies/current", map[string]int{"id": premier.ID}, nil); err != nil {
				return err
			}
			return d.appel("POST", "led/mode", map[string]string{"mode": "movie"}, nil)
		}
		d.appel("DELETE", "playlist", nil, nil)
		if err := d.appel("POST", "playlist", map[string]any{"entries": entrees}, nil); err != nil {
			return err
		}
		return d.appel("POST", "led/mode", map[string]string{"mode": "playlist"}, nil)
	}, nil
}

// --- Détection ---

func chercherTwinkly(reseaux []string) []*Appareil {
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

	// 2. Balayage des sous-réseaux (si la diffusion est filtrée)
	nets := localNets()
	for _, r := range reseaux {
		if ip := net.ParseIP(strings.TrimSpace(strings.Split(r, "/")[0])).To4(); ip != nil {
			nets = append(nets, []byte{ip[0], ip[1], ip[2]})
		}
	}
	vus := map[string]bool{}
	sem := make(chan struct{}, 64)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, n := range nets {
			if vus[string(n)] {
				continue
			}
			vus[string(n)] = true
			for h := 1; h < 255; h++ {
				ip := net.IPv4(n[0], n[1], n[2], byte(h)).String()
				wg.Add(1)
				sem <- struct{}{}
				go func() {
					defer wg.Done()
					defer func() { <-sem }()
					if conn, err := (&net.Dialer{Timeout: 400 * time.Millisecond}).Dial("tcp", ip+":80"); err == nil {
						conn.Close()
						ips <- ip
					}
				}()
			}
		}
	}()
	go func() { wg.Wait(); close(ips) }()

	var out []*Appareil
	var pw sync.WaitGroup
	var m sync.Mutex
	deja := map[string]bool{}
	for ip := range ips {
		if deja[ip] {
			continue
		}
		deja[ip] = true
		pw.Add(1)
		go func() {
			defer pw.Done()
			if a := sonder(ip); a != nil {
				m.Lock()
				out = append(out, a)
				m.Unlock()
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
