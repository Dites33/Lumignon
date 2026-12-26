package main

// Pilotage depuis un téléphone, sur le réseau de la maison seulement. Coupé par défaut.
// C'est un second serveur, séparé de l'interface du PC : il ne sait que lancer, éteindre et régler
// la luminosité. Un téléphone s'associe avec un code affiché sur le PC, puis garde un jeton.

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	telephonesMax = 10
	dureeCode     = 5 * time.Minute
	essaisCode    = 5
	cookieTel     = "lumignon"
)

var portTelephone = 48632

// Telephone : un téléphone associé. Le jeton lui-même n'est jamais enregistré.
type Telephone struct {
	ID        string    `json:"id"`
	Nom       string    `json:"nom"`
	Date      time.Time `json:"date"`
	Empreinte string    `json:"empreinte"` // SHA-256 du jeton
}

var (
	telMu      sync.Mutex // à prendre avant mu, jamais après
	telServeur *http.Server
	telErreur  string
	telCode    string
	telFin     time.Time
	telEssais  int
)

type vueTelephone struct {
	Actif      bool            `json:"actif"`
	Erreur     string          `json:"erreur"`
	Adresses   []string        `json:"adresses"`
	Code       string          `json:"code"` // affiché sur ce PC seulement
	Fin        time.Time       `json:"fin"`
	Telephones []vueTelephone1 `json:"telephones"`
}

type vueTelephone1 struct {
	ID   string    `json:"id"`
	Nom  string    `json:"nom"`
	Date time.Time `json:"date"`
}

func etatTelephone() vueTelephone {
	telMu.Lock()
	defer telMu.Unlock()
	v := vueTelephone{Actif: telServeur != nil, Erreur: telErreur, Adresses: []string{}, Telephones: []vueTelephone1{}}
	if telServeur != nil {
		v.Adresses = adressesDuPC()
	}
	if telCode != "" && horloge().Before(telFin) {
		v.Code, v.Fin = telCode, telFin
	}
	mu.Lock()
	defer mu.Unlock()
	for _, t := range cfg.Telephones {
		v.Telephones = append(v.Telephones, vueTelephone1{t.ID, t.Nom, t.Date})
	}
	return v
}

// adressesDuPC : ce qu'il faut taper sur le téléphone.
func adressesDuPC() []string {
	out := []string{}
	ads, _ := net.InterfaceAddrs()
	for _, ad := range ads {
		if p, err := netip.ParsePrefix(ad.String()); err == nil && p.Addr().Is4() && p.Addr().IsPrivate() && len(out) < 4 {
			out = append(out, fmt.Sprintf("http://%s:%d", p.Addr(), portTelephone))
		}
	}
	return out
}

// activerTelephone ouvre ou ferme le serveur.
func activerTelephone(oui bool) error {
	telMu.Lock()
	defer telMu.Unlock()
	telErreur, telCode = "", ""
	if !oui {
		if telServeur != nil {
			telServeur.Close()
			telServeur = nil
		}
		return nil
	}
	if telServeur != nil {
		return nil
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf(":%d", portTelephone))
	if err != nil {
		telErreur = "Le port 48632 est déjà pris par un autre programme."
		return errors.New(telErreur)
	}
	telServeur = &http.Server{Handler: routesTelephone(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 16 << 10}
	go telServeur.Serve(ln)
	return nil
}

// nouveauCode : six chiffres, valables cinq minutes et une seule fois.
func nouveauCode() error {
	telMu.Lock()
	defer telMu.Unlock()
	if telServeur == nil {
		return errors.New("Activez d'abord l'accès depuis un téléphone.")
	}
	mu.Lock()
	n := len(cfg.Telephones)
	mu.Unlock()
	if n >= telephonesMax {
		return errors.New("Dix téléphones sont déjà associés. Retirez-en un.")
	}
	x, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	telCode, telFin, telEssais = fmt.Sprintf("%06d", x), horloge().Add(dureeCode), 0
	return nil
}

func oublierTelephone(id string) {
	mu.Lock()
	defer mu.Unlock()
	var l []Telephone
	for _, t := range cfg.Telephones {
		if t.ID != id {
			l = append(l, t)
		}
	}
	cfg.Telephones = l
	enregistrer()
}

func hache(jeton string) string {
	h := sha256.Sum256([]byte(jeton))
	return hex.EncodeToString(h[:])
}

// associer échange un code contre un jeton.
func associer(code, nom string) (string, error) {
	telMu.Lock()
	defer telMu.Unlock()
	if telCode == "" || !horloge().Before(telFin) {
		return "", errors.New("Demandez un nouveau code sur le PC.")
	}
	if subtle.ConstantTimeCompare([]byte(code), []byte(telCode)) != 1 {
		if telEssais++; telEssais >= essaisCode {
			telCode = ""
		}
		return "", errors.New("Ce code n'est pas le bon.")
	}
	telCode = ""
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	jeton := hex.EncodeToString(b)
	mu.Lock()
	defer mu.Unlock()
	cfg.Telephones = append(cfg.Telephones, Telephone{nouvelID(), nom, horloge(), hache(jeton)})
	return jeton, enregistrer()
}

func associe(r *http.Request) bool {
	c, err := r.Cookie(cookieTel)
	if err != nil || len(c.Value) != 64 {
		return false
	}
	h := []byte(hache(c.Value))
	mu.Lock()
	defer mu.Unlock()
	ok := 0
	for _, t := range cfg.Telephones {
		ok |= subtle.ConstantTimeCompare(h, []byte(t.Empreinte))
	}
	return ok == 1
}

// nomTelephone devine l'appareil, pour le reconnaître dans la liste.
func nomTelephone(agent string) string {
	for _, x := range []string{"iPhone", "iPad", "Android", "Windows", "Macintosh"} {
		if strings.Contains(agent, x) {
			return x
		}
	}
	return "Navigateur"
}

// gardienTelephone n'accepte que le réseau local, et seulement sa propre page.
func gardienTelephone(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		de, e1 := netip.ParseAddrPort(r.RemoteAddr)
		vers, e2 := netip.ParseAddrPort(r.Host) // une adresse, jamais un nom : un site ne peut pas se faire passer pour le PC
		local := func(a netip.Addr) bool {
			a = a.Unmap()
			return a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast()
		}
		if e1 != nil || e2 != nil || !local(de.Addr()) || !local(vers.Addr()) {
			refuser(w, 403, "Accès refusé.")
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			if u, err := url.Parse(o); err != nil || u.Host != r.Host {
				refuser(w, 403, "Accès refusé.")
				return
			}
		}
		if s := r.Header.Get("Sec-Fetch-Site"); s != "" && s != "same-origin" && s != "none" {
			refuser(w, 403, "Accès refusé.")
			return
		}
		if r.Method == "POST" && r.Header.Get("X-Lumignon") == "" {
			refuser(w, 403, "Accès refusé.")
			return
		}
		h.ServeHTTP(w, r)
	})
}

// appareilTel : ce que le téléphone voit. Ni adresses, ni position, ni réglages.
type appareilTel struct {
	ID      string  `json:"id"`
	Nom     string  `json:"nom"`
	Genre   string  `json:"genre"`
	Joue    Contenu `json:"joue"`
	Dernier Contenu `json:"dernier"`
	Allume  bool    `json:"allume"`
	EnLigne bool    `json:"enLigne"`
	Occupe  bool    `json:"occupe"`
	Erreur  bool    `json:"erreur"`
	Lumiere int     `json:"lumiere"`
}

func routesTelephone() http.Handler {
	m := http.NewServeMux()
	for chemin, f := range map[string][2]string{"GET /{$}": {"telephone.html", "text/html"}, "GET /telephone.js": {"telephone.js", "text/javascript"},
		"GET /telephone.css": {"telephone.css", "text/css"}, "GET /langues.json": {"langues.json", "application/json"}, "GET /logo.svg": {"logo.svg", "image/svg+xml"}} {
		m.HandleFunc(chemin, func(w http.ResponseWriter, r *http.Request) {
			b, _ := ui.ReadFile("ui/" + f[0])
			w.Header().Set("Content-Type", f[1]+"; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.Write(b)
		})
	}
	lire := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(v) != nil {
			refuser(w, 400, "Demande illisible.")
			return false
		}
		return true
	}
	m.HandleFunc("POST /api/associer", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Code string }
		if !lire(w, r, &q) {
			return
		}
		jeton, err := associer(q.Code, nomTelephone(r.UserAgent()))
		if err != nil {
			refuser(w, 403, err.Error())
			return
		}
		http.SetCookie(w, &http.Cookie{Name: cookieTel, Value: jeton, Path: "/", MaxAge: 365 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		repondre(w, map[string]bool{"ok": true})
	})
	prive := func(chemin string, f http.HandlerFunc) {
		m.HandleFunc(chemin, func(w http.ResponseWriter, r *http.Request) {
			if !associe(r) {
				refuser(w, 401, "Ce téléphone n'est pas associé.")
				return
			}
			f(w, r)
		})
	}
	lireEtat := func() any {
		mu.Lock()
		defer mu.Unlock()
		l := []appareilTel{}
		for _, a := range cfg.Appareils {
			v := vue(a)
			l = append(l, appareilTel{a.ID, v.Nom, a.Genre, a.Joue, a.Dernier, a.Allume, a.EnLigne, a.Etape != "", a.Erreur != "", a.Lumiere})
		}
		type nomme struct {
			ID     string   `json:"id"`
			Nom    string   `json:"nom"`
			Genres []string `json:"genres"`
		}
		pl := []nomme{}
		for _, p := range cfg.Playlists {
			x := nomme{p.ID, p.Nom, []string{}}
			for _, g := range genres {
				for _, e := range p.Etapes {
					if e[g.ID] != "" {
						x.Genres = append(x.Genres, g.ID)
						break
					}
				}
			}
			pl = append(pl, x)
		}
		return map[string]any{"appareils": l, "playlists": pl, "langue": langueActive(), "pause": cfg.Pause}
	}
	etat := func(w http.ResponseWriter) { repondre(w, lireEtat()) } // verrou déjà rendu : un téléphone lent ne bloque personne
	prive("GET /api/etat", func(w http.ResponseWriter, r *http.Request) { etat(w) })
	prive("GET /api/effets", func(w http.ResponseWriter, r *http.Request) {
		type e1 struct {
			ID, Nom, Genre, Categorie string
		}
		l := []e1{}
		for _, e := range append(append([]effet{}, effets...), effetsPerso()...) {
			if e.cle() != "decompte" {
				l = append(l, e1{e.ID, e.Nom, e.Genre, e.Categorie})
			}
		}
		repondre(w, l)
	})
	prive("POST /api/jouer", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Appareils []string
			Contenu   Contenu
		}
		if !lire(w, r, &q) {
			return
		}
		if msg := lancerContenu(q.Appareils, q.Contenu, false); msg != "" { // jamais d'effacement depuis un téléphone
			refuser(w, 400, msg)
			return
		}
		etat(w)
	})
	prive("POST /api/eteindre", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Appareils []string }
		if lire(w, r, &q) {
			eteindreListe(q.Appareils)
			etat(w)
		}
	})
	prive("POST /api/lumiere", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Appareil string
			Valeur   int
		}
		if !lire(w, r, &q) {
			return
		}
		if code, msg := changerLumiere(q.Appareil, q.Valeur); msg != "" {
			refuser(w, code, msg)
			return
		}
		etat(w)
	})
	return gardienTelephone(m)
}
