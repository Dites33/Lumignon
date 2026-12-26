package main

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui
var ui embed.FS

func repondre(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func refuser(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"erreur": msg})
}

type etatApp struct {
	Appareils   []vueAppareil  `json:"appareils"`
	Playlists   []Playlist     `json:"playlists"`
	Regles      []Regle        `json:"regles"`
	Creations   []Creation     `json:"creations"`
	Essai       bool           `json:"essai"` // un horaire est à l'essai
	Pause       bool           `json:"pause"`
	Reglages    reglages       `json:"reglages"`
	Soleil      map[string]any `json:"soleil"`
	Agenda      []Evenement    `json:"agenda"`
	Dates       []Evenement    `json:"dates"` // prochaine fois de chaque date ; absente : terminée
	Telephone   vueTelephone   `json:"telephone"`
	Illisible   bool           `json:"illisible"` // réglages impossibles à lire : rien n'est enregistré
	Recherche   bool           `json:"recherche"`
	ErreurGovee string         `json:"erreurGovee"`
	Associer    []aAssocier    `json:"associer"` // Nanoleaf et Dirigera trouvés, pas encore associés
	RetardSon   int            `json:"retardSon"`
	Langue      string         `json:"langue"` // langue affichée

	Declencheurs []Declencheur `json:"declencheurs"`
	Commandes    []commande    `json:"commandes"` // boutons et capteurs de la Dirigera
	Ecoute       bool          `json:"ecoute"`    // la Dirigera annonce les appuis
}

type reglages struct {
	Apparence     Apparence `json:"apparence"`
	Langue        string    `json:"langue"` // vide : comme le système
	Position      Position  `json:"position"`
	SourceSoleil  string    `json:"sourceSoleil"`
	CleSoleil     string    `json:"cleSoleil"` // jamais renvoyée en clair
	Reseaux       []string  `json:"reseaux"`
	ArrierePlan   bool      `json:"arrierePlan"`
	DemarrageAuto bool      `json:"demarrageAuto"`
	ModeDoux      bool      `json:"modeDoux"`
	SoleilChaud   int       `json:"soleilChaud"`
	SoleilFroid   int       `json:"soleilFroid"`
}

const cleMasquee = "••••••••"

var rechercheEnCours bool

func etatComplet() etatApp {
	now := time.Now()
	ecouteMu.Lock()
	eg := erreurGovee
	ecouteMu.Unlock()
	soleilMu.Lock()
	es := soleilErreur
	soleilMu.Unlock()
	tel, ess, assoc := etatTelephone(), essaiEnCours(), resteAAssocier()
	com, _, ecoute := etatCommandes()
	mu.Lock()
	defer mu.Unlock()
	e := etatApp{Telephone: tel, Essai: ess, Appareils: []vueAppareil{}, Playlists: append([]Playlist{}, cfg.Playlists...), Regles: append([]Regle{}, cfg.Regles...), Creations: append([]Creation{}, cfg.Creations...),
		Pause: cfg.Pause, Recherche: rechercheEnCours, ErreurGovee: eg, Associer: assoc, RetardSon: cfg.RetardSon, Langue: langueActive(),
		Declencheurs: append([]Declencheur{}, cfg.Declencheurs...), Commandes: com, Ecoute: ecoute}
	chaud, froid := bornesSoleil()
	for _, a := range cfg.Appareils {
		e.Appareils = append(e.Appareils, vue(a))
	}
	e.Reglages = reglages{cfg.Apparence, cfg.Langue, cfg.Position, cfg.SourceSoleil, "", append([]string{}, cfg.Reseaux...), cfg.ArrierePlan, cfg.DemarrageAuto, cfg.ModeDoux, chaud, froid}
	if cfg.CleSoleil != "" {
		e.Reglages.CleSoleil = cleMasquee
	}
	s := soleilConfig()
	j, ok := s(now)
	e.Soleil = map[string]any{"connu": ok, "erreur": es, "blanc": calculerBlanc(now)}
	if ok {
		e.Soleil["lever"], e.Soleil["coucher"], e.Soleil["source"] = j.Lever, j.Coucher, j.Source
	}
	minuit := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	e.Agenda = agenda(cfg.Regles, minuit, minuit.AddDate(0, 0, 7), s)
	e.Dates, e.Illisible = []Evenement{}, reglagesIllisibles
	for _, r := range cfg.Regles {
		if x, ok := r.prochaine(now, s); r.Date != "" && ok {
			e.Dates = append(e.Dates, x)
		}
	}
	return e
}

// --- Aperçus : chaque effet rendu sur une forme simulée de son genre ---

var (
	apercuMu    sync.Mutex
	apercuCache = map[string][]byte{}
)

// apercu dessine un effet ; leds est la taille du rideau affiché, 0 pour un rideau ordinaire.
func apercu(id, texte string, leds int) []byte {
	e := effetParID(id)
	if e == nil {
		return nil
	}
	if id != "rideau/texte" {
		texte = ""
	}
	if e.Genre != "rideau" || leds < 40 || leds > 1500 {
		leds = 400
	}
	k := fmt.Sprint(id, "|", texte, "|", e.recette, "|", leds, modeDoux.Load())
	apercuMu.Lock()
	b, ok := apercuCache[k]
	apercuMu.Unlock()
	if ok {
		return b
	}
	b = dessinerApercu(e, texte, leds)
	apercuMu.Lock()
	if len(apercuCache) > 120 {
		apercuCache = map[string][]byte{}
	}
	apercuCache[k] = b
	apercuMu.Unlock()
	return b
}

// formeApercu simule une guirlande ; leds est la taille d'un rideau.
func formeApercu(genre string, leds int) forme {
	switch genre {
	case "rideau":
		return nouvelleForme("rideau", rideauSuppose(leds), "2d", false, false)
	case "guirlande":
		return nouvelleForme("guirlande", make([]coord, 60), "linear", false, false)
	}
	return nouvelleForme("arbre", sapinSimule(170), "3d", false, false)
}

func dessinerApercu(e *effet, texte string, leds int) []byte {
	f := formeApercu(e.Genre, leds)
	an := animationDouce(e, f, texte, 12, 1, modeDoux.Load())
	img := make([]byte, 0, an.nb*len(f.leds)*3)
	for i := 0; i < an.nb; i++ {
		for _, q := range an.suivante() {
			c := rgb(q)
			img = append(img, c[0], c[1], c[2])
		}
	}
	pts := make([][3]float64, len(f.leds))
	for i, c := range f.coords {
		pts[i] = [3]float64{c.X, c.Y, c.Z}
	}
	ratio := 1.0 // largeur du rideau, en hauteurs
	if e.Genre == "rideau" {
		l, h := proportions(f.C, f.R)
		ratio = l / h
	}
	b, _ := json.Marshal(map[string]any{"genre": e.Genre, "fps": 12, "leds": len(f.leds), "points": pts, "ratio": ratio, "images": base64.StdEncoding.EncodeToString(img)})
	return b
}

// gardien refuse les demandes venues d'un site web : seul l'écran de Lumignon pilote les guirlandes.
func gardien(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; media-src blob:; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		hote := r.Host
		if i := strings.LastIndexByte(hote, ':'); i >= 0 {
			hote = hote[:i]
		}
		if hote != "127.0.0.1" && hote != "localhost" {
			refuser(w, 403, "Accès refusé.")
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			if u, err := url.Parse(o); err != nil || u.Host != r.Host {
				refuser(w, 403, "Accès refusé.")
				return
			}
		}
		// Une simple image sur un site peut appeler cette adresse : le navigateur dit d'où vient la demande.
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

var couleur = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func routes() http.Handler {
	m := http.NewServeMux()
	racine, _ := fs.Sub(ui, "ui")
	fichiers := http.FileServer(http.FS(racine))
	m.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		fichiers.ServeHTTP(w, r)
	})
	m.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) {
		repondre(w, map[string]string{"app": "lumignon", "version": version, "empreinte": empreinte()})
	})
	m.HandleFunc("GET /api/etat", func(w http.ResponseWriter, r *http.Request) { repondre(w, etatComplet()) })
	m.HandleFunc("GET /api/catalogue", func(w http.ResponseWriter, r *http.Request) {
		ac, nv, vifs := map[string]map[string]string{}, []string{}, []string{}
		for i := range effets {
			ac[effets[i].ID] = ligneAccordee(effets[i].ID)
			if effets[i].nouveau() {
				nv = append(nv, effets[i].ID)
			}
			if effets[i].direct() {
				vifs = append(vifs, effets[i].ID)
			}
		}
		repondre(w, map[string]any{"effets": effets, "genres": genres, "categories": categories, "accords": ac, "segments": segmentsConnus(), "produits": produits, "nouveaux": nv, "directs": vifs, "version": version, "go": runtime.Version(), "claudeCode": claudeCode})
	})
	m.HandleFunc("GET /api/apercu", func(w http.ResponseWriter, r *http.Request) {
		if len([]rune(r.URL.Query().Get("texte"))) > 80 {
			refuser(w, 400, "Le texte est limité à 80 caractères.")
			return
		}
		leds, _ := strconv.Atoi(r.URL.Query().Get("leds"))
		b := apercu(r.URL.Query().Get("id"), r.URL.Query().Get("texte"), leds)
		if b == nil {
			refuser(w, 404, "Effet inconnu.")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	m.HandleFunc("POST /api/apercu", func(w http.ResponseWriter, r *http.Request) { // recette pas encore enregistrée
		var q struct {
			Creation Creation
			Genre    string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&q) != nil || rangGenre(q.Genre) < 0 {
			refuser(w, 400, "Demande illisible.")
			return
		}
		q.Creation.Nom = "Aperçu"
		if err := q.Creation.verifier(); err != nil {
			refuser(w, 400, err.Error())
			return
		}
		e := q.Creation.effet(q.Genre)
		w.Header().Set("Content-Type", "application/json")
		w.Write(dessinerApercu(&e, "", 400))
	})
	m.HandleFunc("POST /api/eclats", func(w http.ResponseWriter, r *http.Request) { // le brouillon clignote-t-il trop ?
		var q struct {
			Creation Creation
			Adoucir  bool
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&q) != nil {
			refuser(w, 400, "Demande illisible.")
			return
		}
		c, nom := q.Creation, q.Creation.Nom
		c.Nom = "Aperçu"
		if err := c.verifier(); err != nil {
			refuser(w, 400, err.Error())
			return
		}
		io.Copy(io.Discard, r.Body) // tout lire : le serveur voit alors l'écran abandonner la demande
		c, n, err := c.jauger(r.Context(), q.Adoucir)
		if err != nil {
			refuser(w, 503, err.Error())
			return
		}
		c.Nom = nom
		repondre(w, map[string]any{"eclats": n, "max": eclatsMax, "creation": c})
	})
	m.HandleFunc("POST /api/docteur", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ ID, Marque string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&q) != nil {
			refuser(w, 400, "Demande illisible.")
			return
		}
		if q.ID == "" {
			repondre(w, examinerMarque(q.Marque))
			return
		}
		mu.Lock()
		a := appareilParID(q.ID)
		mu.Unlock()
		if a == nil {
			refuser(w, 404, "Guirlande inconnue.")
			return
		}
		repondre(w, examiner(a))
	})
	m.HandleFunc("GET /api/exporter", func(w http.ResponseWriter, r *http.Request) {
		p := exporterCreation(r.URL.Query().Get("id"))
		if p == nil {
			refuser(w, 404, "Effet inconnu.")
			return
		}
		repondre(w, p)
	})
	m.HandleFunc("GET /api/image", func(w http.ResponseWriter, r *http.Request) { // pour reprendre un dessin
		if i := lireImage(r.URL.Query().Get("id")); i != nil {
			repondre(w, i)
		} else {
			refuser(w, 404, "L'image de cet effet est introuvable.")
		}
	})
	m.HandleFunc("POST /api/image", func(w http.ResponseWriter, r *http.Request) {
		var q Image
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q) != nil {
			refuser(w, 400, "Cette image est illisible.")
			return
		}
		id, err := garderImage(q)
		if err != nil {
			refuser(w, 400, err.Error())
			return
		}
		repondre(w, map[string]string{"id": id})
	})
	m.HandleFunc("POST /api/son", func(w http.ResponseWriter, r *http.Request) {
		var n niveaux
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&n) != nil {
			refuser(w, 400, "Demande illisible.")
			return
		}
		sonPage.noter(n)
		w.WriteHeader(204)
	})
	m.HandleFunc("GET /api/geste", func(w http.ResponseWriter, r *http.Request) { // dernier appui vu, pour choisir un bouton en l'essayant
		_, g, _ := etatCommandes()
		repondre(w, g)
	})
	m.HandleFunc("GET /api/reseaux", func(w http.ResponseWriter, r *http.Request) {
		l := []string{}
		for _, p := range reseauxDuPC() {
			l = append(l, p.String())
		}
		repondre(w, l)
	})
	m.HandleFunc("GET /api/lieux", func(w http.ResponseWriter, r *http.Request) {
		l, err := chercherLieu(r.URL.Query().Get("q"))
		if err != nil {
			refuser(w, 502, err.Error())
			return
		}
		repondre(w, l)
	})

	routesInventaire(m)

	post := func(route string, f func(r *http.Request, lire func(any) bool) (int, string)) {
		m.HandleFunc("POST /api/"+route, func(w http.ResponseWriter, r *http.Request) {
			code, msg := f(r, func(v any) bool { return json.NewDecoder(http.MaxBytesReader(w, r.Body, 3<<20)).Decode(v) == nil })
			if msg != "" {
				refuser(w, code, msg)
				return
			}
			repondre(w, etatComplet())
		})
	}
	const illisible = "Demande illisible."

	post("recherche", func(r *http.Request, lire func(any) bool) (int, string) {
		mu.Lock()
		deja := rechercheEnCours
		rechercheEnCours = true
		mu.Unlock()
		if !deja {
			decouvrir()
			mu.Lock()
			rechercheEnCours = false
			mu.Unlock()
		}
		return 0, ""
	})
	post("ajouter", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct{ Marque, IP string }
		if !lire(&q) {
			return 400, illisible
		}
		if _, err := ajouterManuel(q.Marque, q.IP); err != nil {
			return 404, err.Error()
		}
		return 0, ""
	})
	post("texte", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct{ ID, Texte string }
		if !lire(&q) {
			return 400, illisible
		}
		if len([]rune(q.Texte)) > 80 {
			return 400, "Le texte est limité à 80 caractères."
		}
		mu.Lock()
		defer mu.Unlock()
		a := appareilParID(q.ID)
		if a == nil {
			return 404, "Guirlande inconnue."
		}
		a.Texte = q.Texte
		delete(precharges, a.ID)
		enregistrer()
		return 0, ""
	})
	post("appareil", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct {
			ID, Nom, Genre, Texte string
			Inverser, Miroir      bool
			FaireDePlace          bool
			Segments, Teinte      int
			Vitesse, Saturation   int
		}
		if !lire(&q) || rangGenre(q.Genre) < 0 {
			return 400, illisible
		}
		mu.Lock()
		defer mu.Unlock()
		a := appareilParID(q.ID)
		if a == nil {
			return 404, "Guirlande inconnue."
		}
		if len([]rune(q.Texte)) > 80 {
			return 400, "Le texte est limité à 80 caractères."
		}
		a.Nom, a.Genre, a.Texte = strings.TrimSpace(q.Nom), q.Genre, q.Texte
		a.SegmentsChoisis = a.SegmentsChoisis || a.Segments != min(max(q.Segments, 0), 60)
		a.Inverser, a.Miroir, a.FaireDePlace, a.Segments = q.Inverser, q.Miroir, q.FaireDePlace, min(max(q.Segments, 0), 60)
		a.Teinte = min(max(q.Teinte, -100), 100)
		if q.Vitesse > 0 {
			a.Vitesse = min(max(q.Vitesse, 50), 200)
		}
		if q.Saturation > 0 {
			a.Saturation = min(max(q.Saturation, 50), 150)
		}
		delete(precharges, a.ID)
		if a.gv != nil {
			a.gv.teinte.Store(int32(a.Teinte))
		}
		if a.di != nil {
			a.di.teinte.Store(int32(a.Teinte))
		}
		enregistrer()
		return 0, ""
	})
	post("retirer", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct{ ID string }
		if !lire(&q) {
			return 400, illisible
		}
		mu.Lock()
		defer mu.Unlock()
		for i, a := range cfg.Appareils {
			if a.ID == q.ID {
				if a.gv != nil {
					go a.gv.arreter()
				}
				if a.tw != nil {
					go a.tw.direct.arreter()
				}
				if a.di != nil {
					go a.di.direct.arreter()
				}
				cfg.Appareils = append(cfg.Appareils[:i:i], cfg.Appareils[i+1:]...)
				delete(cfg.Applique, q.ID)
				break
			}
		}
		enregistrer()
		return 0, ""
	})
	post("jouer", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct {
			Appareils []string
			Contenu   Contenu
			Forcer    bool
		}
		if !lire(&q) {
			return 400, illisible
		}
		return 400, lancerContenu(q.Appareils, q.Contenu, q.Forcer)
	})
	post("reperer", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct{ ID string }
		if !lire(&q) {
			return 400, illisible
		}
		mu.Lock()
		a := appareilParID(q.ID)
		mu.Unlock()
		if a == nil {
			return 404, "Guirlande inconnue."
		}
		if err := a.reperer(); err != nil {
			return 502, err.Error()
		}
		return 0, ""
	})
	post("quitter", func(r *http.Request, lire func(any) bool) (int, string) {
		time.AfterFunc(200*time.Millisecond, quitter) // le temps de répondre
		return 0, ""
	})
	post("eteindre", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct{ Appareils []string }
		if !lire(&q) {
			return 400, illisible
		}
		eteindreListe(q.Appareils)
		return 0, ""
	})
	post("lumiere", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct {
			Appareil string
			Valeur   int
		}
		if !lire(&q) {
			return 400, illisible
		}
		return changerLumiere(q.Appareil, q.Valeur)
	})
	post("telephone", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct {
			Actif    *bool
			Associer bool
			Oublier  string
		}
		if !lire(&q) {
			return 400, illisible
		}
		if q.Actif != nil {
			if err := activerTelephone(*q.Actif); err != nil {
				return 409, err.Error()
			}
			mu.Lock()
			cfg.Telephone = *q.Actif
			enregistrer()
			mu.Unlock()
		}
		if q.Oublier != "" {
			oublierTelephone(q.Oublier)
		}
		if q.Associer {
			if err := nouveauCode(); err != nil {
				return 409, err.Error()
			}
		}
		return 0, ""
	})
	post("creation", func(r *http.Request, lire func(any) bool) (int, string) {
		var q Creation
		if !lire(&q) {
			return 400, illisible
		}
		if _, err := garderCreation(q); err != nil {
			return 400, err.Error()
		}
		return 0, ""
	})
	post("importer", func(r *http.Request, lire func(any) bool) (int, string) {
		var q partage
		if !lire(&q) {
			return 400, "Ce fichier n'est pas un effet Lumignon."
		}
		if _, err := importerCreation(q); err != nil {
			return 400, err.Error()
		}
		return 0, ""
	})
	post("essayer", func(r *http.Request, lire func(any) bool) (int, string) {
		var q Regle
		if !lire(&q) {
			return 400, illisible
		}
		if len(q.Cibles) == 0 { // rien à essayer : arrêter l'essai
			arreterEssai()
			return 0, ""
		}
		if err := verifierRegles([]Regle{q}); err != nil {
			return 400, err.Error()
		}
		return 400, essayerRegle(q)
	})
	post("oublier", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct{ ID string }
		if !lire(&q) {
			return 400, illisible
		}
		if err := oublierCreation(q.ID); err != nil {
			return 500, err.Error()
		}
		return 0, ""
	})
	post("declencheurs", func(r *http.Request, lire func(any) bool) (int, string) {
		var q []Declencheur
		if !lire(&q) {
			return 400, illisible
		}
		if err := verifierDeclencheurs(q); err != nil {
			return 400, err.Error()
		}
		mu.Lock()
		defer mu.Unlock()
		cfg.Declencheurs = q
		enregistrer()
		return 0, ""
	})
	post("declencher", func(r *http.Request, lire func(any) bool) (int, string) { // essayer sans appuyer sur le bouton
		var q Declencheur
		if !lire(&q) {
			return 400, illisible
		}
		if err := verifierDeclencheurs([]Declencheur{q}); err != nil {
			return 400, err.Error()
		}
		go func() { defer rattraper(nil); q.executer() }()
		return 0, ""
	})
	post("retard", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct{ Valeur int }
		if !lire(&q) {
			return 400, illisible
		}
		mu.Lock()
		defer mu.Unlock()
		cfg.RetardSon = min(max(q.Valeur, 0), retardMax)
		retardSon.Store(int32(cfg.RetardSon))
		enregistrer()
		return 0, ""
	})
	post("playlists", func(r *http.Request, lire func(any) bool) (int, string) {
		var q []Playlist
		if !lire(&q) {
			return 400, illisible
		}
		for i := range q {
			if q[i].ID == "" {
				q[i].ID = nouvelID()
			}
			q[i].Secondes = min(max(q[i].Secondes, 5), 3600)
			if len(q[i].Etapes) > 16 {
				return 400, "Une playlist est limitée à 16 étapes : c'est ce qu'une guirlande peut mémoriser."
			}
			for _, et := range q[i].Etapes {
				for g, id := range et {
					e := effetParID(id)
					if e != nil && e.direct() {
						return 400, "Une playlist ne peut pas contenir l'heure ni un compteur."
					}
					if id != "" && (e == nil || e.Genre != g) {
						return 400, "Un effet ne correspond pas à son type de guirlande."
					}
				}
			}
		}
		mu.Lock()
		defer mu.Unlock()
		cfg.Playlists = q
		enregistrer()
		return 0, ""
	})
	post("regles", func(r *http.Request, lire func(any) bool) (int, string) {
		var q struct {
			Regles []Regle
			Pause  bool
		}
		if !lire(&q) {
			return 400, illisible
		}
		if err := verifierRegles(q.Regles); err != nil {
			return 400, err.Error()
		}
		mu.Lock()
		clear(precharges)
		cfg.Regles, cfg.Pause = q.Regles, q.Pause
		enregistrer()
		mu.Unlock()
		select {
		case reveil <- struct{}{}:
		default:
		}
		return 0, ""
	})
	post("reglages", func(r *http.Request, lire func(any) bool) (int, string) {
		mu.Lock()
		chaud, froid := bornesSoleil()
		q := reglages{cfg.Apparence, cfg.Langue, cfg.Position, cfg.SourceSoleil, cleMasquee, append([]string{}, cfg.Reseaux...), cfg.ArrierePlan, cfg.DemarrageAuto, cfg.ModeDoux, chaud, froid}
		mu.Unlock()
		q.Apparence.Themes = nil
		if !lire(&q) {
			return 400, illisible
		}
		for _, t := range q.Apparence.Themes {
			for _, c := range []map[string]string{t.Sombre, t.Clair} {
				for _, v := range c {
					if !couleur.MatchString(v) {
						return 400, "Couleur invalide."
					}
				}
			}
		}
		if q.Position.Lat < -90 || q.Position.Lat > 90 || q.Position.Lon < -180 || q.Position.Lon > 180 {
			return 400, "Position invalide."
		}
		if q.Langue != "" && !slices.Contains(langues, q.Langue) {
			return 400, "Langue inconnue."
		}
		res, err := lireReseaux(q.Reseaux)
		if err != nil {
			return 400, err.Error()
		}
		mu.Lock()
		avant := langueActive()
		cfg.Langue = q.Langue
		active := langueActive()
		if active != avant {
			suivreLangue(active)
		}
		auto := cfg.DemarrageAuto != q.DemarrageAuto
		cfg.Apparence, cfg.Position, cfg.SourceSoleil = q.Apparence, q.Position, q.SourceSoleil
		cfg.Reseaux, cfg.ArrierePlan, cfg.DemarrageAuto = res, q.ArrierePlan, q.DemarrageAuto
		cfg.SoleilChaud, cfg.SoleilFroid = min(max(q.SoleilChaud, blancMin), blancMax), min(max(q.SoleilFroid, blancMin), blancMax)
		change := cfg.ModeDoux != q.ModeDoux
		cfg.ModeDoux = q.ModeDoux
		modeDoux.Store(q.ModeDoux)
		if q.CleSoleil != cleMasquee {
			cfg.CleSoleil = strings.TrimSpace(q.CleSoleil)
		}
		p, src, cle := cfg.Position, cfg.SourceSoleil, cfg.CleSoleil
		enregistrer()
		mu.Unlock()
		surLangue(active)
		if change {
			rejouer()
		}
		if auto {
			if err := demarrageAuto(q.DemarrageAuto); err != nil {
				mu.Lock()
				cfg.DemarrageAuto = !q.DemarrageAuto
				enregistrer()
				mu.Unlock()
				return 500, "Windows a refusé : " + err.Error()
			}
		}
		actualiserSoleil(p, src, cle, time.Now(), r.URL.Query().Get("soleil") != "")
		suivreSoleil(time.Now())
		return 0, ""
	})
	return gardien(m)
}

// lancerContenu lance un effet demandé à la main ; renvoie un message en cas de refus.
func lancerContenu(ids []string, c Contenu, forcer bool) string {
	if c.Type == "couleur" && !couleurValide(c.ID) {
		return "Couleur invalide."
	}
	var l []cible
	mu.Lock()
	for _, id := range ids {
		if a := appareilParID(id); a != nil {
			a.Etape, a.Erreur, a.Code = "En attente", "", ""
			l = append(l, cible{a: a, contenu: c})
		}
	}
	mu.Unlock()
	if len(l) == 0 {
		return "Choisissez au moins une guirlande."
	}
	go jouer(l, forcer)
	return ""
}

// changerLumiere règle la luminosité à la main.
func changerLumiere(id string, valeur int) (int, string) {
	if valeur < 1 || valeur > 100 {
		return 400, "Demande illisible."
	}
	mu.Lock()
	a := appareilParID(id)
	mu.Unlock()
	if a == nil {
		return 404, "Guirlande inconnue."
	}
	err := func() error {
		a.op.Lock()
		defer a.op.Unlock()
		return a.reglerLumiere(valeur)
	}()
	if err != nil {
		return 502, err.Error()
	}
	a.maj(func() {
		if a.LumiereARendre > 0 { // pendant un fondu : l'utilisateur reprend la main
			annulerFondu(a)
		} else if x, ok := cfg.Applique[a.ID]; ok && x.Cible > 0 {
			x.Cible = valeur
			cfg.Applique[a.ID] = x
			delete(etapesFondu, a.ID)
		}
		a.Lumiere, a.LumiereARendre = valeur, 0
		enregistrer()
	})
	return 0, ""
}

func eteindreListe(ids []string) {
	mu.Lock()
	var l []*Appareil
	for _, a := range cfg.Appareils {
		for _, id := range ids {
			if a.ID == id || id == "*" {
				l = append(l, a)
				break
			}
		}
	}
	mu.Unlock()
	var wg sync.WaitGroup
	for _, a := range l {
		wg.Add(1)
		go func() { defer wg.Done(); a.eteindre() }()
	}
	wg.Wait()
}

// servir démarre tout ce qui vit en arrière-plan.
func servir() {
	charger()
	if cfg.Telephone {
		activerTelephone(true)
	}
	go func() {
		mu.Lock()
		rechercheEnCours = true
		mu.Unlock()
		decouvrir()
		mu.Lock()
		rechercheEnCours = false
		mu.Unlock()
		go boucleSoleil()
		go func() {
			for {
				veillerIkea()
				time.Sleep(5 * time.Second)
			}
		}()
		boucleProgrammation()
	}()
}
