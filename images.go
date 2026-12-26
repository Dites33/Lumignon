package main

// Images et GIF convertis par l'interface, gardés à part de config.json pour ne pas l'alourdir.

import (
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

const (
	coteImage  = 32 // assez pour un rideau
	dessinMax  = coteImage * coteImage
	longMax    = 250 // un dessin en ligne, pour une guirlande
	maxDessins = 60
)

// Image : n dessins de l × h points, en RVBA.
type Image struct {
	L      int    `json:"l"`
	H      int    `json:"h"`
	N      int    `json:"n"`
	Points []byte `json:"points"`
}

var (
	idImage    = regexp.MustCompile(`^[0-9a-f]{40}$`)
	imagesMu   sync.Mutex
	imagesLues = map[string]*Image{}
)

func dossierImages() string { return filepath.Join(dossier, "images") }

func (m *Image) valide() bool {
	return m.L >= 1 && m.L <= longMax && m.H >= 1 && m.H <= longMax && m.L*m.H <= dessinMax && m.N >= 1 && m.N <= maxDessins && len(m.Points) == m.L*m.H*m.N*4
}

// garderImage enregistre une image et renvoie son identifiant, tiré de son contenu.
func garderImage(m Image) (string, error) {
	if !m.valide() {
		return "", errors.New("Cette image est illisible.")
	}
	id := fmt.Sprintf("%x", sha1.Sum(append([]byte(fmt.Sprint(m.L, m.H, m.N, " ")), m.Points...)))
	b, _ := json.Marshal(m)
	imagesMu.Lock()
	defer imagesMu.Unlock()
	if err := os.MkdirAll(dossierImages(), 0o755); err != nil {
		return "", errors.New("L'image n'a pas pu être enregistrée.")
	}
	if err := os.WriteFile(filepath.Join(dossierImages(), id+".json"), b, 0o600); err != nil {
		return "", errors.New("L'image n'a pas pu être enregistrée.")
	}
	imagesLues[id] = &m
	return id, nil
}

func lireImage(id string) *Image {
	if !idImage.MatchString(id) {
		return nil
	}
	imagesMu.Lock()
	defer imagesMu.Unlock()
	if m := imagesLues[id]; m != nil {
		return m
	}
	b, err := os.ReadFile(filepath.Join(dossierImages(), id+".json"))
	var m Image
	if err != nil || json.Unmarshal(b, &m) != nil || !m.valide() {
		return nil
	}
	imagesLues[id] = &m
	return &m
}

// rangerImages efface, au démarrage, les images qu'aucun effet n'utilise plus.
func rangerImages(l []Creation) {
	garde := map[string]bool{}
	for _, c := range l {
		for _, k := range c.Couches {
			garde[k.Image] = true
		}
	}
	fichiers, _ := os.ReadDir(dossierImages())
	for _, f := range fichiers {
		if id, ok := strings.CutSuffix(f.Name(), ".json"); ok && idImage.MatchString(id) && !garde[id] {
			os.Remove(filepath.Join(dossierImages(), f.Name()))
		}
	}
}

// pleine dit si le bord de l'image est opaque : une photo, ou une image recadrée par « Remplir ».
func (m *Image) pleine() bool {
	for _, p := range [4]int{0, m.L - 1, (m.H - 1) * m.L, m.H*m.L - 1} {
		if m.Points[p*4+3] < 255 {
			return false
		}
	}
	return true
}

// point lit la couleur en (x, y), de 0 à 1 depuis le coin en haut à gauche, adoucie entre les points voisins.
func (m *Image) point(n int, x, y float64) (q px, alpha float64) {
	x, y = max(0, min(float64(m.L-1), x*float64(m.L)-0.5)), max(0, min(float64(m.H-1), y*float64(m.H)-0.5))
	for _, v := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		c, r := min(int(x)+v[0], m.L-1), min(int(y)+v[1], m.H-1)
		fx, fy := x-float64(int(x)), y-float64(int(y))
		if v[0] == 0 {
			fx = 1 - fx
		}
		if v[1] == 0 {
			fy = 1 - fy
		}
		p := m.Points[(n*m.L*m.H+r*m.L+c)*4:]
		a := fx * fy * float64(p[3]) / 255
		alpha += a
		for i := range 3 {
			q[i] += float64(p[i]) * a
		}
	}
	if alpha > 0 {
		q = mul(q, 1/alpha)
	}
	return q, min(1, alpha)
}

// Partage : un effet et ses images dans un seul fichier.
type partage struct {
	Lumignon string           `json:"lumignon"` // « effet »
	Version  int              `json:"version"`
	Creation Creation         `json:"creation"`
	Images   map[string]Image `json:"images"`
}

func exporterCreation(id string) *partage {
	mu.Lock()
	defer mu.Unlock()
	for _, c := range cfg.Creations {
		if c.ID != id {
			continue
		}
		p := &partage{"effet", 1, c, map[string]Image{}}
		p.Creation.ID = ""
		for _, k := range c.Couches {
			if m := lireImage(k.Image); m != nil {
				p.Images[k.Image] = *m
			}
		}
		return p
	}
	return nil
}

// importerCreation reprend l'effet d'un autre. Le fichier ne contient que des réglages, tous revérifiés.
func importerCreation(p partage) (Creation, error) {
	if p.Lumignon != "effet" || p.Version != 1 || len(p.Images) > maxCouches || len(p.Creation.Couches) > maxCouches {
		return Creation{}, errors.New("Ce fichier n'est pas un effet Lumignon.")
	}
	for i := range p.Creation.Couches {
		k := &p.Creation.Couches[i]
		if k.Motif != "image" {
			k.Image = ""
			continue
		}
		id, err := garderImage(p.Images[k.Image])
		if err != nil {
			return Creation{}, err
		}
		k.Image = id
	}
	p.Creation.ID = ""
	return garderCreation(p.Creation)
}
