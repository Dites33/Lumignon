package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Appareil est une guirlande du réseau local.
type Appareil struct {
	// Conservé
	ID           string            `json:"id"` // adresse matérielle : survit à un changement d'IP
	Marque       string            `json:"marque"`
	IP           string            `json:"ip"`
	NomUsine     string            `json:"nomUsine"`
	Nom          string            `json:"nom"`
	Modele       string            `json:"modele"`
	Genre        string            `json:"genre"`
	LEDs         int               `json:"leds"`
	Inverser     bool              `json:"inverser"`
	Miroir       bool              `json:"miroir"`
	Texte        string            `json:"texte"`
	Segments     int               `json:"segments"`     // Govee : 0 = couleur unie
	Teinte       int               `json:"teinte"`       // Govee : -100 (froide) à 100 (chaude)
	FaireDePlace bool              `json:"faireDePlace"` // Twinkly : effacer sans demander
	Lumiere      int               `json:"lumiere"`
	Films        map[string]string `json:"films"` // signature de l'effet -> identifiant dans la guirlande
	Dernier      Contenu           `json:"dernier"`

	// En cours
	Joue    Contenu `json:"-"`
	Allume  bool    `json:"-"`
	EnLigne bool    `json:"-"`
	Etape   string  `json:"-"`
	Erreur  string  `json:"-"`
	Code    string  `json:"-"` // "memoire" : il faut l'accord de l'utilisateur

	op sync.Mutex // une opération à la fois
	tw *twinkly
	gv *govee
}

// Contenu : ce qu'une guirlande joue.
type Contenu struct {
	Type string `json:"type"` // effet, playlist
	ID   string `json:"id"`
}

type vueAppareil struct {
	*Appareil
	Joue    Contenu `json:"joue"`
	Allume  bool    `json:"allume"`
	EnLigne bool    `json:"enLigne"`
	Etape   string  `json:"etape"`
	Erreur  string  `json:"erreur"`
	Code    string  `json:"code"`
	Films   int     `json:"films"`
}

func vue(a *Appareil) vueAppareil {
	c := &Appareil{ID: a.ID, Marque: a.Marque, IP: a.IP, NomUsine: a.NomUsine, Nom: a.Nom, Modele: a.Modele, Genre: a.Genre,
		LEDs: a.LEDs, Inverser: a.Inverser, Miroir: a.Miroir, Texte: a.Texte, Segments: a.Segments, Teinte: a.Teinte,
		FaireDePlace: a.FaireDePlace, Lumiere: a.Lumiere, Dernier: a.Dernier}
	if c.Nom == "" {
		c.Nom = a.NomUsine
	}
	return vueAppareil{c, a.Joue, a.Allume, a.EnLigne, a.Etape, a.Erreur, a.Code, len(a.Films)}
}

func appareilParID(id string) *Appareil {
	for _, a := range cfg.Appareils {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (a *Appareil) maj(f func()) {
	mu.Lock()
	f()
	mu.Unlock()
}

func (a *Appareil) etape(s string) { a.maj(func() { a.Etape = s }) }

// errMemoire : la guirlande est pleine et contient des effets que Lumignon n'a pas créés.
type errMemoire struct{ autres, total int }

func (e errMemoire) Error() string {
	return fmt.Sprintf("Mémoire pleine : %d effet(s) sur %d ne viennent pas de Lumignon.", e.autres, e.total)
}

// piste : les effets à jouer sur un appareil, déjà choisis pour son genre.
type piste struct {
	effets   []*effet
	secondes []int
}

// preparerPiste traduit un contenu pour le genre de l'appareil ; mu doit être tenu.
func preparerPiste(a *Appareil, c Contenu) (piste, error) {
	var p piste
	switch c.Type {
	case "effet":
		id := accorde(c.ID, a.Genre)
		e := effetParID(id)
		if e == nil {
			return p, errors.New("Cet effet n'existe pas pour ce type de guirlande.")
		}
		return piste{[]*effet{e}, []int{0}}, nil
	case "reprendre":
		if a.Dernier.Type == "" || a.Dernier.Type == "reprendre" {
			return p, errors.New("Aucun effet n'a encore été joué sur cette guirlande.")
		}
		return preparerPiste(a, a.Dernier)
	case "playlist":
		pl := playlistParID(c.ID)
		if pl == nil {
			return p, errors.New("Cette playlist n'existe plus.")
		}
		for _, et := range pl.Etapes {
			// Toutes les guirlandes gardent la même durée d'étape, calée sur la boucle du premier effet.
			ref := 0.0
			for _, g := range genres {
				if e := effetParID(et[g.ID]); e != nil {
					ref = e.Duree
					break
				}
			}
			e := effetParID(et[a.Genre])
			if ref == 0 {
				continue
			}
			sec := int(math.Round(math.Ceil(float64(max(pl.Secondes, 5))/ref) * ref))
			if e == nil {
				if len(p.effets) > 0 { // rien de prévu ici : l'effet précédent continue
					p.secondes[len(p.secondes)-1] += sec
				}
				continue
			}
			if n := len(p.effets); n > 0 && p.effets[n-1] == e {
				p.secondes[n-1] += sec
				continue
			}
			p.effets = append(p.effets, e)
			p.secondes = append(p.secondes, sec)
		}
		if len(p.effets) == 0 {
			return p, errors.New("Cette playlist n'a aucun effet pour ce type de guirlande.")
		}
		return p, nil
	}
	return p, errors.New("Rien à jouer.")
}

type cible struct {
	a       *Appareil
	contenu Contenu
	lumiere int // 0 : inchangée
}

// jouer charge chaque guirlande en parallèle puis les lance toutes ensemble.
// forcer : l'utilisateur accepte d'effacer les effets qui ne viennent pas de Lumignon.
func jouer(cibles []cible, forcer bool) map[string]error {
	var wg sync.WaitGroup
	var m sync.Mutex
	res := map[string]error{}
	// Toujours réserver les appareils dans le même ordre : deux demandes ne peuvent pas se bloquer.
	cibles = append([]cible(nil), cibles...)
	sort.SliceStable(cibles, func(i, j int) bool { return cibles[i].a.ID < cibles[j].a.ID })
	cibles = slices.CompactFunc(cibles, func(x, y cible) bool { return x.a == y.a })
	for _, c := range cibles {
		c.a.op.Lock() // libéré après le lancement
	}
	lancers := map[*Appareil]func() error{}
	for _, c := range cibles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.a.maj(func() { c.a.Erreur, c.a.Code, c.a.Etape = "", "", "Préparation" })
			mu.Lock()
			p, err := preparerPiste(c.a, c.contenu)
			mu.Unlock()
			var lancer func() error
			if err == nil {
				if c.a.Marque == "govee" {
					lancer, err = c.a.gv.preparer(c.a, p)
				} else {
					lancer, err = c.a.tw.preparer(c.a, p, forcer)
				}
			}
			m.Lock()
			res[c.a.ID] = err
			if err == nil {
				lancers[c.a] = lancer
			}
			m.Unlock()
		}()
	}
	wg.Wait()
	for _, c := range cibles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer c.a.op.Unlock()
			m.Lock()
			err, lancer := res[c.a.ID], lancers[c.a]
			m.Unlock()
			if err == nil {
				err = lancer()
			}
			if err == nil && c.lumiere > 0 {
				if err = c.a.reglerLumiere(c.lumiere); err == nil {
					c.a.maj(func() { c.a.Lumiere = c.lumiere })
				}
			}
			m.Lock()
			res[c.a.ID] = err
			m.Unlock()
			c.a.maj(func() {
				c.a.Etape = ""
				if err != nil {
					c.a.Erreur = err.Error()
					var em errMemoire
					if errors.As(err, &em) {
						c.a.Code = "memoire"
					}
					return
				}
				if c.contenu.Type == "reprendre" {
					c.contenu = c.a.Dernier
				}
				c.a.Joue, c.a.Dernier, c.a.Allume, c.a.EnLigne = c.contenu, c.contenu, true, true
				enregistrer()
			})
		}()
	}
	wg.Wait()
	return res
}

func (a *Appareil) reglerLumiere(v int) error {
	if a.Marque == "govee" {
		return a.gv.envoyer("brightness", map[string]int{"value": v})
	}
	return a.tw.appel("POST", "led/out/brightness", map[string]any{"mode": "enabled", "type": "A", "value": v}, nil)
}

func (a *Appareil) eteindre() error {
	a.op.Lock()
	defer a.op.Unlock()
	var err error
	if a.Marque == "govee" {
		a.gv.arreter()
		err = a.gv.envoyerVerifie("turn", map[string]int{"value": 0})
	} else {
		err = a.tw.appel("POST", "led/mode", map[string]string{"mode": "off"}, nil)
	}
	a.maj(func() {
		a.Erreur, a.Code = "", ""
		if err != nil {
			a.Erreur = err.Error()
		} else {
			a.Allume = false
		}
	})
	return err
}

// rejoindre donne un pilote à l'appareil et lit son état.
func (a *Appareil) rejoindre() {
	a.op.Lock()
	defer a.op.Unlock()
	if a.Marque == "govee" {
		if a.gv == nil {
			a.gv = &govee{}
		}
		a.gv.ip = a.IP
		s, ok := a.gv.etat()
		a.maj(func() {
			a.EnLigne = ok
			if ok {
				a.Allume = s.Allume
				if s.Lumiere > 0 {
					a.Lumiere = s.Lumiere
				}
			}
		})
		return
	}
	if a.tw == nil {
		a.tw = &twinkly{}
	}
	a.tw.ip = a.IP
	a.tw.lire(a)
}

// decouvrir cherche les guirlandes et met la liste à jour.
func decouvrir() {
	mu.Lock()
	reseaux := append([]string(nil), cfg.Reseaux...)
	var ips []string
	for _, a := range cfg.Appareils {
		if a.Marque == "govee" {
			ips = append(ips, a.IP)
		}
	}
	mu.Unlock()
	var trouves []*Appareil
	var wg sync.WaitGroup
	var m sync.Mutex
	ajoute := func(l []*Appareil) { m.Lock(); trouves = append(trouves, l...); m.Unlock() }
	wg.Add(2)
	go func() { defer wg.Done(); ajoute(chercherTwinkly(reseaux)) }()
	go func() { defer wg.Done(); ajoute(chercherGovee(ips, reseaux, 2500*time.Millisecond)) }()
	wg.Wait()
	for _, t := range trouves {
		inscrire(t)
	}
	rafraichir()
}

// inscrire ajoute l'appareil, ou met à jour son adresse s'il est déjà connu.
func inscrire(t *Appareil) *Appareil {
	mu.Lock()
	defer mu.Unlock()
	if a := appareilParID(t.ID); a != nil {
		a.IP, a.NomUsine, a.Modele, a.LEDs = t.IP, t.NomUsine, t.Modele, t.LEDs
		enregistrer()
		return a
	}
	if t.Genre == "" {
		t.Genre = "guirlande"
	}
	if t.Films == nil {
		t.Films = map[string]string{}
	}
	if t.Lumiere == 0 {
		t.Lumiere = 100
	}
	if t.Texte == "" {
		t.Texte = traduire(langueActive(), "JOYEUX NOEL")
	}
	if len(cfg.Appareils) >= 200 { // un réseau hostile ne doit pas remplir les réglages
		return t
	}
	cfg.Appareils = append(cfg.Appareils, t)
	enregistrer()
	return t
}

func rafraichir() {
	mu.Lock()
	l := append([]*Appareil(nil), cfg.Appareils...)
	mu.Unlock()
	var wg sync.WaitGroup
	for _, a := range l {
		wg.Add(1)
		go func() { defer wg.Done(); a.rejoindre() }()
	}
	wg.Wait()
}

// ajouterManuel interroge une adresse saisie par l'utilisateur.
func ajouterManuel(marque, ip string) (*Appareil, error) {
	ip = strings.TrimSpace(ip)
	if !adresseLocale(ip) {
		return nil, errors.New("Saisissez une adresse du réseau local, par exemple 192.168.1.20.")
	}
	var t *Appareil
	if marque == "govee" {
		if l := chercherGovee([]string{ip}, nil, 2*time.Second); len(l) > 0 {
			for _, x := range l {
				if x.IP == ip {
					t = x
				}
			}
		}
		if t == nil {
			return nil, errors.New("Aucune réponse. Dans l'appli Govee Home, activez « Contrôle LAN » dans les réglages de la lampe, puis réessayez.")
		}
	} else if t = sonder(ip); t == nil {
		return nil, errors.New("Aucune guirlande Twinkly ne répond à cette adresse.")
	}
	a := inscrire(t)
	a.rejoindre()
	return a, nil
}
