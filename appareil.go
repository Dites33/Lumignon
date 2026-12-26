package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Appareil est une guirlande du réseau local.
type Appareil struct {
	// Conservé
	ID              string            `json:"id"` // adresse matérielle : survit à un changement d'IP
	Marque          string            `json:"marque"`
	IP              string            `json:"ip"`
	NomUsine        string            `json:"nomUsine"`
	Nom             string            `json:"nom"`
	Modele          string            `json:"modele"`
	Genre           string            `json:"genre"`
	LEDs            int               `json:"leds"`
	Inverser        bool              `json:"inverser"`
	Miroir          bool              `json:"miroir"`
	Texte           string            `json:"texte"`
	Segments        int               `json:"segments"`                  // Govee : 0 = couleur unie
	SegmentsChoisis bool              `json:"segmentsChoisis,omitempty"` // nombre réglé à la main
	Teinte          int               `json:"teinte"`                    // Govee : -100 (froide) à 100 (chaude)
	Vitesse         int               `json:"vitesse"`                   // des effets, en pour cent ; 0 : 100
	Saturation      int               `json:"saturation"`                // des couleurs, en pour cent ; 0 : 100
	FaireDePlace    bool              `json:"faireDePlace"`              // Twinkly : effacer sans demander
	Lumiere         int               `json:"lumiere"`
	Films           map[string]string `json:"films"` // signature de l'effet -> identifiant dans la guirlande
	Dernier         Contenu           `json:"dernier"`

	Cle string `json:"cle,omitempty"` // Nanoleaf, IKEA : jeton reçu à l'association, jamais renvoyé par l'API

	Blanc bool `json:"blanc,omitempty"` // IKEA : lampe sans couleurs

	LumiereARendre int `json:"lumiereARendre,omitempty"` // un fondu a baissé la lumière : valeur normale à remettre

	// En cours
	Joue    Contenu `json:"-"`
	Allume  bool    `json:"-"`
	EnLigne bool    `json:"-"`
	Etape   string  `json:"-"`
	Erreur  string  `json:"-"`
	Code    string  `json:"-"` // "memoire" : il faut l'accord de l'utilisateur

	blancPose int    // dernier blanc envoyé, quand il suit le soleil
	texteJoue string // texte de l'effet en cours, s'il vient d'une date

	op sync.Mutex // une opération à la fois
	tw *twinkly
	gv *govee
	di *directe // WLED, LIFX, Nanoleaf, Yeelight, WiZ, IKEA
}

// Contenu : ce qu'une guirlande joue.
type Contenu struct {
	Type string `json:"type"` // effet, playlist, couleur, musique, inventaire, reprendre
	ID   string `json:"id"`   // pour une couleur : #rrggbb ; un compteur porte son réglage (minuteur.go)
}

// vitesse et saturation de l'effet e sur cette guirlande. Un compte à rebours suit l'horloge.
func (a *Appareil) rendu(e *effet) (vitesse, saturation float64) {
	vitesse, saturation = 1, 1
	if a.Vitesse > 0 && e.cle() != "decompte" {
		vitesse = float64(a.Vitesse) / 100
	}
	if a.Saturation > 0 {
		saturation = float64(a.Saturation) / 100
	}
	return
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
	Grille  [2]int  `json:"grille"` // d'un rideau, pour dessiner à sa taille
}

func vue(a *Appareil) vueAppareil {
	c := &Appareil{ID: a.ID, Marque: a.Marque, IP: a.IP, NomUsine: a.NomUsine, Nom: a.Nom, Modele: a.Modele, Genre: a.Genre,
		LEDs: a.LEDs, Inverser: a.Inverser, Miroir: a.Miroir, Texte: a.Texte, Segments: a.Segments, Teinte: a.Teinte,
		Vitesse: a.Vitesse, Saturation: a.Saturation, FaireDePlace: a.FaireDePlace, Lumiere: a.Lumiere, Dernier: a.Dernier, Blanc: a.Blanc}
	if c.Nom == "" {
		c.Nom = a.NomUsine
	}
	v := vueAppareil{c, a.Joue, a.Allume, a.EnLigne, a.Etape, a.Erreur, a.Code, len(a.Films), [2]int{}}
	if a.Genre == "rideau" && a.LEDs > 0 {
		v.Grille[0], v.Grille[1] = grilleSupposee(a.LEDs)
	}
	return v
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
	texte    string
	reglage  string    // d'un compteur : voir separerReglage
	musique  bool      // suivre le son, en direct
	source   string    // du son : voir sourceMusique
	couleur  string    // couleur unie, à la place des effets
	depart   time.Time // heure exacte du lancement ; vide : tout de suite
}

var errCalcul = errors.New("Cet effet n'a pas pu être calculé pour cette lampe.")

// rattraper se place derrière defer : une lampe aux données absurdes ne doit pas arrêter les autres.
func rattraper(suite func()) {
	if r := recover(); r != nil {
		log.Printf("calcul interrompu : %v\n%s", r, debug.Stack())
		if suite != nil {
			suite()
		}
	}
}

var errPasPret = errors.New("L'effet n'est pas encore dans la guirlande.")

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
		p = piste{effets: []*effet{e}, secondes: []int{0}}
		if e.direct() {
			_, r := separerReglage(id)
			p.reglage = reglageDepart(e, r)
		}
		return p, nil
	case "musique":
		if !sourceMusique(c.ID) {
			return p, errors.New("Rien à jouer.")
		}
		return piste{musique: true, source: c.ID}, nil
	case "couleur":
		if !couleurValide(c.ID) {
			return p, errors.New("Couleur invalide.")
		}
		return piste{couleur: c.ID}, nil
	case "inventaire":
		e := effetInventaire(c.ID, a.Genre)
		if e == nil {
			return p, errListe
		}
		return piste{effets: []*effet{e}, secondes: []int{0}, reglage: c.ID}, nil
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
			if e != nil && e.direct() { // une Twinkly joue la playlist seule, sans l'heure
				e = nil
			}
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

	// Lancements programmés
	programme bool      // lancé par un horaire, pas à la main
	normale   int       // luminosité normale, autour d'un fondu
	texte     string    // remplace le texte de la guirlande
	date      bool      // effet d'une date : « Reprendre » garde l'effet d'avant
	depart    time.Time // lancer à cette heure précise
	pret      bool      // refuser plutôt que charger un film au dernier moment
	reserve   []piste   // films à garder prêts pour une date proche
}

// horloge est remplacée dans les tests.
var horloge = time.Now

// attendre dort jusqu'à l'heure t, 15 secondes au plus : l'heure du PC peut changer entre-temps.
func attendre(t time.Time) {
	if d := t.Sub(horloge()); !t.IsZero() && d > 0 {
		time.Sleep(min(d, 15*time.Second))
	}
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
			defer rattraper(func() { m.Lock(); res[c.a.ID] = errCalcul; m.Unlock() })
			c.a.maj(func() { c.a.Erreur, c.a.Code, c.a.Etape = "", "", "Préparation" })
			mu.Lock()
			p, err := preparerPiste(c.a, c.contenu)
			p.texte, p.depart = c.a.Texte, c.depart
			if c.texte != "" {
				p.texte = c.texte
			}
			if p.reglage != "" {
				p.texte = p.reglage
			}
			mu.Unlock()
			var lancer func() error
			if err == nil {
				if c.a.di != nil {
					lancer, err = c.a.di.preparer(c.a, p)
				} else if c.a.Marque == "govee" {
					lancer, err = c.a.gv.preparer(c.a, p)
				} else {
					c.a.tw.direct.arreter()
					lancer, err = c.a.tw.preparer(c.a, p, c.reserve, prep{forcer: forcer, pret: c.pret})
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
			var lum int
			c.a.maj(func() {
				if lum = c.lumiere; lum == 0 {
					lum = c.a.LumiereARendre
				}
			})
			if err == nil && lum > 0 && c.depart.IsZero() { // avant le lancement : pas d'éclat au début d'un fondu
				err = c.a.reglerLumiere(lum)
			}
			if err == nil {
				attendre(c.depart)
				if c.contenu == contenuDecompte && c.a.Marque == "twinkly" && horloge().After(c.depart.Add(retardRebours)) {
					err = errPasPret // la guirlande était occupée : le compte serait faux
				} else {
					err = lancer()
				}
			}
			if err == nil && lum > 0 && !c.depart.IsZero() {
				err = c.a.reglerLumiere(lum)
			}
			m.Lock()
			res[c.a.ID] = err
			m.Unlock()
			c.a.maj(func() {
				c.a.Etape = ""
				if err == errPasPret {
					return // l'appelant décide de la suite
				}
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
				if lum > 0 {
					c.a.Lumiere = lum
				}
				if !c.programme && c.a.LumiereARendre > 0 {
					annulerFondu(c.a)
				}
				if delete(etapesFondu, c.a.ID); c.normale > 0 {
					etapesFondu[c.a.ID] = [2]int{lum, lum}
				}
				if c.a.LumiereARendre = 0; lum < c.normale {
					c.a.LumiereARendre = c.normale
				}
				if c.contenu == contenuSoleil {
					c.a.blancPose = kelvins(blancSoleil)
				}
				c.a.Joue, c.a.texteJoue, c.a.Allume, c.a.EnLigne = c.contenu, c.texte, true, true
				if !c.date && c.contenu.Type != "musique" {
					c.a.Dernier = c.contenu
					delete(precharges, c.a.ID) // la mémoire a pu changer : revérifier avant la prochaine date
				}
				enregistrer()
			})
		}()
	}
	wg.Wait()
	return res
}

func (a *Appareil) reglerLumiere(v int) error {
	if a.di != nil {
		return a.di.regler(v)
	}
	if a.Marque == "govee" {
		return a.gv.envoyer("brightness", map[string]int{"value": v})
	}
	return a.tw.appel("POST", "led/out/brightness", map[string]any{"mode": "enabled", "type": "A", "value": v}, nil)
}

func (a *Appareil) eteindre() error {
	a.op.Lock()
	defer a.op.Unlock()
	var err error
	if a.di != nil {
		a.di.direct.arreter()
		err = a.di.lampe.allumer(false)
	} else if a.Marque == "govee" {
		a.gv.arreter()
		err = a.gv.envoyerVerifie("turn", map[string]int{"value": 0})
	} else {
		a.tw.direct.arreter()
		err = a.tw.appel("POST", "led/mode", map[string]string{"mode": "off"}, nil)
	}
	rendue := false
	var rendre int
	a.maj(func() { rendre = a.LumiereARendre })
	if err == nil && rendre > 0 && a.Marque == "twinkly" { // une Govee se rallumerait : elle attend le prochain lancement
		rendue = a.reglerLumiere(rendre) == nil
	}
	a.maj(func() {
		annulerFondu(a)
		if rendue {
			a.Lumiere, a.LumiereARendre = rendre, 0
		}
		a.Erreur, a.Code = "", ""
		if err != nil {
			a.Erreur = err.Error()
		} else {
			a.Allume = false
		}
	})
	return err
}

// pilote donne à l'appareil de quoi lui parler, avant même la première recherche.
func (a *Appareil) pilote() {
	if fabriques[a.Marque] != nil {
		if a.di == nil {
			a.di = nouvelleDirecte(a)
		}
	} else if a.Marque == "govee" && a.gv == nil {
		a.gv = nouvelleGovee(a.IP)
	} else if a.Marque != "govee" && a.tw == nil {
		a.tw = &twinkly{ip: a.IP}
	}
}

// reperer fait respirer la lumière trois fois, puis remet tout comme avant.
func (a *Appareil) reperer() error {
	a.op.Lock()
	defer a.op.Unlock()
	var regler func(int) error
	var finir func()
	if a.di != nil {
		s, err := a.di.lampe.etat()
		if err != nil {
			return err
		}
		if !s.Allume {
			a.di.lampe.allumer(true)
		}
		lum := int(a.di.lum.Load())
		regler = a.reglerLumiere
		finir = func() {
			a.reglerLumiere(lum)
			if !s.Allume {
				a.di.lampe.allumer(false)
			}
		}
	} else if a.Marque == "govee" {
		s, ok := a.gv.etat()
		if !ok {
			return errors.New("La lampe Govee ne répond pas.")
		}
		if !s.Allume {
			a.gv.envoyer("turn", map[string]int{"value": 1})
		}
		regler = a.reglerLumiere
		finir = func() {
			if s.Lumiere > 0 {
				a.reglerLumiere(s.Lumiere)
			}
			if !s.Allume {
				a.gv.envoyer("turn", map[string]int{"value": 0})
			}
		}
	} else {
		var b struct {
			Valeur int    `json:"value"`
			Mode   string `json:"mode"`
		}
		var m struct {
			Mode string `json:"mode"`
		}
		if err := a.tw.appel("GET", "led/out/brightness", nil, &b); err != nil {
			return err
		}
		if err := a.tw.appel("GET", "led/mode", nil, &m); err != nil {
			return err
		}
		if m.Mode == "off" {
			a.tw.appel("POST", "led/mode", map[string]string{"mode": "color"}, nil)
		}
		regler = a.reglerLumiere
		finir = func() {
			if m.Mode == "off" {
				a.tw.appel("POST", "led/mode", map[string]string{"mode": "off"}, nil)
			}
			a.tw.appel("POST", "led/out/brightness", map[string]any{"mode": b.Mode, "type": "A", "value": b.Valeur}, nil)
		}
	}
	defer finir()
	for range 3 {
		for _, v := range []int{5, 100} {
			if err := regler(v); err != nil {
				return err
			}
			time.Sleep(pause / 2)
		}
	}
	return nil
}

// rejoindre lit l'état de l'appareil.
func (a *Appareil) rejoindre() {
	a.op.Lock()
	defer a.op.Unlock()
	a.pilote()
	if a.di != nil {
		a.di.rejoindre(a)
		return
	}
	if a.Marque == "govee" {
		var ip string
		a.maj(func() { ip = a.IP })
		a.gv.ip.Store(&ip)
		s, ok := a.gv.etat()
		if !ok && a.gv.arme.Load() { // certaines lampes se taisent pendant une animation
			return
		}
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
	a.maj(func() { a.tw.ip = a.IP })
	a.tw.lire(a)
}

// decouvrir cherche les guirlandes et met la liste à jour.
func decouvrir() {
	mu.Lock()
	reseaux := append([]string(nil), cfg.Reseaux...)
	connues := map[string][]string{}
	for _, a := range cfg.Appareils {
		connues[a.Marque] = append(connues[a.Marque], a.IP)
	}
	mu.Unlock()
	var trouves []*Appareil
	var wg sync.WaitGroup
	var m sync.Mutex
	ajoute := func(l []*Appareil) { m.Lock(); trouves = append(trouves, l...); m.Unlock() }
	wg.Add(7)
	go func() { defer wg.Done(); ajoute(chercherTwinkly(reseaux)) }()
	go func() { defer wg.Done(); ajoute(chercherGovee(connues["govee"], reseaux, 2500*time.Millisecond)) }()
	go func() { defer wg.Done(); ajoute(chercherLifx(connues["lifx"], reseaux)) }()
	go func() { defer wg.Done(); ajoute(chercherWiz(connues["wiz"], reseaux)) }()
	go func() { defer wg.Done(); ajoute(chercherYeelight(connues["yeelight"], reseaux)) }()
	go func() { defer wg.Done(); ajoute(chercherNanoleaf(reseaux)) }()
	go func() { defer wg.Done(); ajoute(chercherIkea(connues["ikea"], reseaux)) }()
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
		a.IP, a.NomUsine, a.Modele, a.LEDs, a.Blanc = t.IP, t.NomUsine, t.Modele, t.LEDs, t.Blanc
		if t.Cle != "" {
			a.Cle = t.Cle
		}
		a.segmentsAuto()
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
		t.Texte = traduire(langueActive(), texteDepart)
	}
	t.segmentsAuto()
	t.pilote()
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
	if marque == "ikea" { // un boîtier, plusieurs lampes
		l, err := associerIkea(ip)
		if err != nil {
			return nil, err
		}
		var wg sync.WaitGroup
		for i, t := range l {
			l[i] = inscrire(t)
			wg.Add(1)
			go func() { defer wg.Done(); l[i].rejoindre() }()
		}
		wg.Wait()
		return l[0], nil
	}
	var t *Appareil
	if fabriques[marque] != nil {
		var err error
		if t, err = sonderMarque(marque, ip); err != nil {
			return nil, err
		}
	} else if marque == "govee" {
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
