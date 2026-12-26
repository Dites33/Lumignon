package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const version = "1.5.1"

// empreinte distingue deux fichiers qui portent le même numéro de version.
var empreinte = sync.OnceValue(func() string {
	chemin, err := os.Executable()
	if err != nil {
		return ""
	}
	b, err := os.ReadFile(chemin)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
})

// claudeCode : version de Claude Code qui a servi à écrire cette version.
const claudeCode = "2.1.358"

// Config est tout ce qui est conservé d'un lancement à l'autre.
type Config struct {
	Appareils     []*Appareil         `json:"appareils"`
	Playlists     []Playlist          `json:"playlists"`
	Regles        []Regle             `json:"regles"`
	Creations     []Creation          `json:"creations"` // effets de l'utilisateur
	Pause         bool                `json:"pause"`     // programmation suspendue
	Apparence     Apparence           `json:"apparence"`
	Langue        string              `json:"langue"` // vide : celle du système
	Position      Position            `json:"position"`
	SourceSoleil  string              `json:"sourceSoleil"` // libre, cle, calcul
	CleSoleil     string              `json:"cleSoleil"`
	Reseaux       []string            `json:"reseaux"` // sous-réseaux ajoutés à la main
	ArrierePlan   bool                `json:"arrierePlan"`
	DemarrageAuto bool                `json:"demarrageAuto"`
	Applique      map[string]applique `json:"applique"`
	Declencheurs  []Declencheur       `json:"declencheurs"`          // boutons et capteurs IKEA
	SoleilChaud   int                 `json:"soleilChaud,omitempty"` // bornes du blanc qui suit le soleil, en kelvins
	SoleilFroid   int                 `json:"soleilFroid,omitempty"`
	RetardSon     int                 `json:"retardSon"` // ms, lumières retardées pour tomber avec le son
	ModeDoux      bool                `json:"modeDoux"`  // réduire les éclats
	Telephone     bool                `json:"telephone"` // accès depuis un téléphone du réseau local
	Telephones    []Telephone         `json:"telephones"`
}

type Apparence struct {
	Mode   string  `json:"mode"` // systeme, clair, sombre
	Theme  string  `json:"theme"`
	Decor  bool    `json:"decor"`
	Themes []Theme `json:"themes"` // thèmes créés par l'utilisateur
}

type Theme struct {
	ID     string            `json:"id"`
	Nom    string            `json:"nom"`
	Sombre map[string]string `json:"sombre"`
	Clair  map[string]string `json:"clair"`
}

type Position struct {
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
	Nom    string  `json:"nom"`
	Connue bool    `json:"connue"`
}

// Playlist : chaque étape associe un effet par genre de guirlande.
type Playlist struct {
	ID       string              `json:"id"`
	Nom      string              `json:"nom"`
	Secondes int                 `json:"secondes"`
	Etapes   []map[string]string `json:"etapes"`
}

var (
	mu      sync.Mutex // protège cfg et l'état des appareils
	cfg     Config
	dossier string

	reglagesIllisibles bool // le fichier existe mais n'a pas pu être lu : rien n'est enregistré
)

func nouvelID() string {
	b := make([]byte, 5)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func configParDefaut() Config {
	pl := func(id, nom string, arbres ...string) Playlist {
		p := Playlist{ID: id, Nom: nom, Secondes: 45}
		for _, a := range arbres {
			p.Etapes = append(p.Etapes, ligneAccordee("arbre/"+a))
		}
		return p
	}
	n := pl("noel", "Magie de Noël", "scanner", "neige", "or", "ruban", "feu", "comete", "americain")
	n.Etapes = append(n.Etapes, ligne("arbre/comete", "rideau/traineau", "guirlande/meteores"))
	return Config{
		Playlists: []Playlist{n,
			pl("doux", "Soirée douce", "americain", "bougie", "aurore", "neige", "or"),
			pl("waouh", "Waouh", "arcenciel", "prisme", "confettis", "plasma", "disco", "feu"),
			pl("voyage", "Voyage dans le temps", "annees70", "annees80", "annees90", "annees2000"),
		},
		Apparence:    Apparence{Mode: "systeme", Theme: "fete", Decor: true},
		SourceSoleil: "libre", ArrierePlan: true, Applique: map[string]applique{},
	}
}

func fichierConfig() string { return filepath.Join(dossier, "config.json") }

func charger() {
	if dossier == "" {
		if d := os.Getenv("LUMIGNON_DOSSIER"); d != "" {
			dossier = d
		} else {
			d, _ := os.UserConfigDir()
			dossier = filepath.Join(d, "Lumignon")
		}
	}
	os.MkdirAll(dossier, 0o755)
	cfg = configParDefaut()
	publierCreations(nil)
	modeDoux.Store(false)
	reglagesIllisibles = false
	b, err := os.ReadFile(fichierConfig())
	if err != nil {
		// Un antivirus peut bloquer la lecture : dans ce cas, ne surtout pas écraser les réglages.
		reglagesIllisibles = !errors.Is(err, fs.ErrNotExist)
		return
	}
	var c Config
	if json.Unmarshal(b, &c) != nil {
		// fichier abîmé : on le met de côté au lieu de l'écraser
		os.Rename(fichierConfig(), fichierConfig()+"."+time.Now().Format("20060102-150405")+".abime")
		return
	}
	if c.Applique == nil {
		c.Applique = map[string]applique{}
	}
	c.Creations = slices.DeleteFunc(c.Creations, func(x Creation) bool { return !idPerso.MatchString(x.ID) || x.verifier() != nil })
	publierCreations(c.Creations)
	rangerImages(c.Creations)
	c.Reseaux = reseauxValides(c.Reseaux)
	c.RetardSon = min(max(c.RetardSon, 0), retardMax)
	retardSon.Store(int32(c.RetardSon))
	for i := range c.Regles {
		reparerRegle(&c.Regles[i])
	}
	for _, a := range c.Appareils {
		a.segmentsAuto()
		a.pilote()
		for _, c := range []*Contenu{&a.Joue, &a.Dernier} { // le mur d'inventaire de la 1.5.0 n'est plus dans cette version
			if c.Type == "inventaire" {
				*c = Contenu{}
			}
		}
		if a.Joue.Type == "musique" { // la musique ne survit pas à l'arrêt : la guirlande a repris son effet
			a.Joue = a.Dernier
		}
	}
	modeDoux.Store(c.ModeDoux)
	cfg = c
	calculerBlanc(time.Now())
}

// enregistrer écrit la configuration ; mu doit être tenu.
func enregistrer() error {
	if reglagesIllisibles {
		return errors.New("Le fichier des réglages est illisible.")
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := fichierConfig() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, fichierConfig())
}

func playlistParID(id string) *Playlist {
	for i := range cfg.Playlists {
		if cfg.Playlists[i].ID == id {
			return &cfg.Playlists[i]
		}
	}
	return nil
}
