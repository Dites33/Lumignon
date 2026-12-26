package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"sync"
	"time"
)

// Moment : une heure fixe, ou le lever ou le coucher du soleil décalé de quelques minutes.
type Moment struct {
	Type     string `json:"type"` // heure, lever, coucher
	Heure    string `json:"heure"`
	Decalage int    `json:"decalage"`
}

type Plage struct {
	Debut Moment `json:"debut"`
	Fin   Moment `json:"fin"`
}

type CibleRegle struct {
	Appareil string  `json:"appareil"`
	Contenu  Contenu `json:"contenu"`
}

// Regle : plusieurs plages dans la journée permettent de s'arrêter puis de reprendre.
type Regle struct {
	ID      string       `json:"id"`
	Nom     string       `json:"nom"`
	Active  bool         `json:"active"`
	Jours   [7]bool      `json:"jours"` // lundi en premier
	Plages  []Plage      `json:"plages"`
	Cibles  []CibleRegle `json:"cibles"`
	Lumiere int          `json:"lumiere"`
	Laisser bool         `json:"laisser"` // laisser allumé à la fin

	Date     string `json:"date"`     // AAAA-MM-JJ ; vide : les jours de la semaine comptent
	Annuel   bool   `json:"annuel"`   // chaque année à partir de cette date
	Texte    string `json:"texte"`    // remplace le texte des rideaux, pour cette date seulement
	Decompte bool   `json:"decompte"` // dix secondes de compte à rebours avant la première plage

	Monte  int `json:"monte"`  // minutes de fondu au début de chaque plage
	Baisse int `json:"baisse"` // minutes de fondu à la fin
}

const formatDate = "2006-01-02"

// tombe dit si la règle commence le jour d. Un 29 février se fête le 28 les autres années.
func (r *Regle) tombe(d time.Time) bool {
	if r.Date == "" {
		return r.Jours[jourSemaine(d)]
	}
	x, err := time.Parse(formatDate, r.Date)
	if err != nil {
		return false
	}
	jour := d.Format(formatDate)
	if !r.Annuel {
		return jour == r.Date
	}
	if x.Month() == time.February && x.Day() == 29 && time.Date(d.Year(), 2, 29, 12, 0, 0, 0, time.UTC).Month() != time.February {
		x = x.AddDate(0, 0, -1)
	}
	return jour >= r.Date && d.Month() == x.Month() && d.Day() == x.Day()
}

// rebours dit si la plage i est précédée d'un compte à rebours.
func (r *Regle) rebours(i int) bool {
	return r.Decompte && r.Date != "" && i == 0 && r.Plages[0].Debut.Type == "heure"
}

var idRegle = regexp.MustCompile(`^[a-z0-9]{1,32}$`)

// verifierRegles contrôle ce que l'interface envoie. Une date passée est acceptée : la liste entière est renvoyée.
func verifierRegles(l []Regle) error {
	vus := map[string]bool{}
	for i := range l {
		r := &l[i]
		if !idRegle.MatchString(r.ID) || vus[r.ID] {
			r.ID = nouvelID()
		}
		vus[r.ID] = true
		r.Lumiere = min(max(r.Lumiere, 0), 100)
		r.Monte, r.Baisse = min(max(r.Monte, 0), fonduMax), min(max(r.Baisse, 0), fonduMax)
		if len([]rune(r.Nom)) > 40 {
			r.Nom = string([]rune(r.Nom)[:40])
		}
		if len([]rune(r.Texte)) > 80 {
			return errors.New("Le texte est limité à 80 caractères.")
		}
		if r.Date == "" {
			r.Annuel, r.Decompte, r.Texte = false, false, ""
		} else if _, err := time.Parse(formatDate, r.Date); err != nil {
			return errors.New("Date invalide.")
		}
		for _, p := range r.Plages {
			for _, m := range []Moment{p.Debut, p.Fin} {
				switch m.Type {
				case "lever", "coucher":
					if m.Decalage < -240 || m.Decalage > 240 {
						return errors.New("Heure invalide.")
					}
				case "heure":
					if _, err := time.Parse("15:04", m.Heure); err != nil || len(m.Heure) != 5 {
						return errors.New("Heure invalide.")
					}
				default:
					return errors.New("Heure invalide.")
				}
			}
		}
		for _, c := range r.Cibles {
			if c.Contenu.Type == "couleur" && !couleurValide(c.Contenu.ID) {
				return errors.New("Couleur invalide.")
			}
		}
	}
	return nil
}

// reparerRegle : la toute première 1.0.0 enregistrait « lever » et « coucher » traduits.
func reparerRegle(r *Regle) {
	for i := range r.Plages {
		for _, m := range []*Moment{&r.Plages[i].Debut, &r.Plages[i].Fin} {
			for _, k := range []string{"lever", "coucher"} {
				if t := mots()[k]; m.Type != "" && slices.Contains(t[:], m.Type) {
					m.Type = k
				}
			}
		}
	}
}

type applique struct {
	Cle     string `json:"cle"`
	Laisser bool   `json:"laisser"`
	Cible   int    `json:"cible,omitempty"`  // luminosité normale, autour d'un fondu
	Annule  bool   `json:"annule,omitempty"` // fondu arrêté par un réglage à la main
}

type donneSoleil func(d time.Time) (Jour, bool)

func (m Moment) instant(d time.Time, s donneSoleil) (time.Time, bool) {
	var t time.Time
	switch m.Type {
	case "lever", "coucher":
		j, ok := s(d)
		if !ok {
			return t, false
		}
		t = j.Lever
		if m.Type == "coucher" {
			t = j.Coucher
		}
		return t.Add(time.Duration(m.Decalage) * time.Minute), true
	}
	var h, mn int
	if n, _ := fmt.Sscanf(m.Heure, "%d:%d", &h, &mn); n != 2 || h < 0 || h > 23 || mn < 0 || mn > 59 {
		return t, false
	}
	return time.Date(d.Year(), d.Month(), d.Day(), h, mn, 0, 0, d.Location()), true
}

// intervalle de la plage qui commence le jour d ; elle peut finir le lendemain.
func (p Plage) intervalle(d time.Time, s donneSoleil) (time.Time, time.Time, bool) {
	a, ok1 := p.Debut.instant(d, s)
	b, ok2 := p.Fin.instant(d, s)
	if !ok1 || !ok2 {
		return a, b, false
	}
	if !b.After(a) {
		if b, ok2 = p.Fin.instant(d.AddDate(0, 0, 1), s); !ok2 || !b.After(a) {
			return a, b, false
		}
	}
	return a, b, true
}

func jourSemaine(d time.Time) int { return (int(d.Weekday()) + 6) % 7 }

type voulu struct {
	cle     string
	contenu Contenu
	lumiere int
	laisser bool
	texte   string
	date    bool
	depart  time.Time // lancement à la seconde
	heure   time.Time // début de la plage
	fin     time.Time
	monte   time.Duration
	baisse  time.Duration
	suite   *voulu // après le compte à rebours, ou à sa place s'il est manqué
}

// Autour d'un compte à rebours : Lumignon se prépare un peu avant, puis passe à l'effet choisi pendant le bouquet.
const (
	debutRebours   = -secondesDecompte * time.Second
	prepareRebours = debutRebours - 3*time.Second
	quitteRebours  = 8 * time.Second
	finRebours     = 11 * time.Second
	retardRebours  = 2 * time.Second // au-delà, le compte serait faux : on s'en passe
	avanceFilms    = 10 * time.Minute
)

// parPriorite place les dates avant les jours de la semaine, sans changer l'ordre sinon.
func parPriorite(regles []Regle) []Regle {
	l := slices.Clone(regles)
	slices.SortStableFunc(l, func(a, b Regle) int {
		switch {
		case (a.Date == "") == (b.Date == ""):
			return 0
		case a.Date != "":
			return -1
		}
		return 1
	})
	return l
}

// evaluer dit ce que chaque appareil doit jouer à l'instant now. Une date l'emporte sur les jours
// de la semaine, et entre deux dates celle qui a commencé en dernier ; sinon, la première de la liste.
func evaluer(regles []Regle, now time.Time, s donneSoleil) map[string]voulu {
	out := map[string]voulu{}
	midi := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	for _, r := range parPriorite(regles) {
		if !r.Active {
			continue
		}
		for k := -1; k <= 1; k++ { // demain compte aussi : le compte à rebours de minuit commence la veille
			d := midi.AddDate(0, 0, k)
			if !r.tombe(d) {
				continue
			}
			for i, p := range r.Plages {
				a, b, ok := p.intervalle(d, s)
				if !ok {
					continue
				}
				debut, jour := a, d.Format("0102")
				if r.rebours(i) {
					debut = a.Add(prepareRebours)
				}
				if r.Date != "" {
					jour = d.Format("20060102") + r.Texte
				}
				if now.Before(debut) || !now.Before(b) {
					continue
				}
				for _, c := range r.Cibles {
					// Entre deux dates, celle qui commence le plus tard : le Nouvel An coupe le réveillon.
					if x, pris := out[c.Appareil]; pris && !(x.date && r.Date != "" && a.After(x.heure)) {
						continue
					}
					v := voulu{cle: fmt.Sprintf("%s|%v|%d|%s|%s", r.ID, c.Contenu, r.Lumiere, jour, p.Debut),
						contenu: c.Contenu, lumiere: r.Lumiere, laisser: r.Laisser, texte: r.Texte, date: r.Date != "", heure: a, fin: b}
					if !r.Laisser {
						v.baisse = time.Duration(r.Baisse) * time.Minute
					}
					if !r.rebours(i) {
						v.monte = time.Duration(r.Monte) * time.Minute
					}
					if r.rebours(i) {
						if now.Before(a.Add(quitteRebours)) {
							suite := v
							v.suite, v.cle, v.contenu, v.depart = &suite, v.cle+"|decompte", contenuDecompte, a.Add(debutRebours)
						} else {
							v.depart = a.Add(finRebours)
						}
					}
					out[c.Appareil] = v
				}
			}
		}
	}
	return out
}

var contenuDecompte = Contenu{"effet", "arbre/decompte"}

// dateProche renvoie les effets à garder prêts dans la guirlande id pour les dates qui commencent
// avant now+delai, la plus proche d'abord, avec l'heure de la première.
func dateProche(regles []Regle, id string, now time.Time, delai time.Duration, s donneSoleil) ([]cible, time.Time) {
	type prevu struct {
		t time.Time
		c []cible
	}
	var l []prevu
	midi := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	for _, r := range regles {
		if !r.Active || r.Date == "" {
			continue
		}
		for k := 0; k <= 1; k++ {
			d := midi.AddDate(0, 0, k)
			if !r.tombe(d) {
				continue
			}
			for i, p := range r.Plages {
				a, _, ok := p.intervalle(d, s)
				if !ok || !a.After(now) || a.After(now.Add(delai)) {
					continue
				}
				for _, c := range r.Cibles {
					if c.Appareil != id {
						continue
					}
					x := prevu{t: a}
					if r.rebours(i) {
						x.c = append(x.c, cible{contenu: contenuDecompte})
					}
					x.c = append(x.c, cible{contenu: c.Contenu, texte: r.Texte})
					l = append(l, x)
				}
			}
		}
	}
	if len(l) == 0 {
		return nil, time.Time{}
	}
	sort.SliceStable(l, func(i, j int) bool { return l[i].t.Before(l[j].t) })
	var out []cible
	for _, x := range l {
		out = append(out, x.c...)
	}
	return out, l[0].t
}

// pistes traduit des contenus pour un appareil ; mu doit être tenu.
func pistes(a *Appareil, l []cible) (out []piste) {
	for _, c := range l {
		if p, err := preparerPiste(a, c.contenu); err == nil && len(p.effets) > 0 && !p.effets[0].direct() {
			if p.texte = c.texte; p.texte == "" {
				p.texte = a.Texte
			}
			out = append(out, p)
		}
	}
	return
}

// prochaine donne la plage en cours ou la prochaine d'une date ; faux si tout est passé.
func (r *Regle) prochaine(now time.Time, s donneSoleil) (Evenement, bool) {
	x, err := time.ParseInLocation(formatDate, r.Date, now.Location())
	if err != nil {
		return Evenement{}, false
	}
	jours := []time.Time{x.Add(12 * time.Hour)}
	if r.Annuel {
		jours = nil
		for an := max(x.Year(), now.Year()-1); len(jours) < 3; an++ {
			d := time.Date(an, x.Month(), x.Day(), 12, 0, 0, 0, now.Location())
			if d.Month() != x.Month() {
				d = d.AddDate(0, 0, -1)
			}
			jours = append(jours, d)
		}
	}
	for _, d := range jours {
		var l []Evenement
		for _, p := range r.Plages {
			if a, b, ok := p.intervalle(d, s); ok && b.After(now) {
				l = append(l, Evenement{a, b, r.ID, r.Nom, true})
			}
		}
		if len(l) > 0 {
			return slices.MinFunc(l, func(a, b Evenement) int { return a.Debut.Compare(b.Debut) }), true
		}
	}
	return Evenement{}, false
}

func (m Moment) String() string { return fmt.Sprintf("%s%s%+d", m.Type, m.Heure, m.Decalage) }

type Evenement struct {
	Debut time.Time `json:"debut"`
	Fin   time.Time `json:"fin"`
	Regle string    `json:"regle"`
	Nom   string    `json:"nom"`
	Date  bool      `json:"date"`
}

// agenda liste les plages entre deux instants, pour l'affichage.
func agenda(regles []Regle, de, a time.Time, s donneSoleil) []Evenement {
	out := []Evenement{}
	for _, r := range regles {
		if !r.Active {
			continue
		}
		for d := time.Date(de.Year(), de.Month(), de.Day()-1, 12, 0, 0, 0, de.Location()); d.Before(a.AddDate(0, 0, 1)); d = d.AddDate(0, 0, 1) {
			if !r.tombe(d) {
				continue
			}
			for _, p := range r.Plages {
				if x, y, ok := p.intervalle(d, s); ok && y.After(de) && x.Before(a) {
					out = append(out, Evenement{x, y, r.ID, r.Nom, r.Date != ""})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Debut.Before(out[j].Debut) })
	return out
}

func soleilConfig() donneSoleil {
	p, src, cle := cfg.Position, cfg.SourceSoleil, cfg.CleSoleil
	return func(d time.Time) (Jour, bool) { return soleil(p, src, cle, d) }
}

var ( // protégés par mu
	prochainEssai = map[string]time.Time{} // après un échec, une tentative par minute
	occupes       = map[string]bool{}      // un lancement ou un préchargement est en cours
	reboursRate   = map[string]string{}    // compte à rebours impossible : on attend l'heure
	precharges    = map[string]time.Time{} // date déjà préparée, ou prochain essai
	essais        = map[string]int{}       // préchargements ratés de suite
	reveil        = make(chan struct{}, 1)
)

// tour applique la programmation et attend la fin des lancements.
func tour(now time.Time) { tourner(now).Wait() }

// tourner applique la programmation. Seuls les changements agissent : un réglage fait à la main
// pendant une plage est respecté jusqu'au prochain début ou à la prochaine fin.
// Chaque lancement vit de son côté : une guirlande lente ou absente ne retarde pas les autres.
func tourner(now time.Time) *sync.WaitGroup {
	wg := &sync.WaitGroup{}
	mu.Lock()
	defer mu.Unlock()
	if cfg.Pause {
		return wg
	}
	s := soleilConfig()
	veut := evaluer(cfg.Regles, now, s)
	cles := map[string]applique{}
	noter := func(id string, err error) {
		mu.Lock()
		defer mu.Unlock()
		delete(occupes, id)
		select {
		case reveil <- struct{}{}:
		default:
		}
		var em errMemoire
		if err != nil && !errors.As(err, &em) {
			prochainEssai[id] = now.Add(time.Minute)
			if a := appareilParID(id); a != nil && a.Joue == contenuDecompte {
				prochainEssai[id] = now.Add(5 * time.Second) // le film du compte à rebours tourne en boucle
			}
			return
		}
		delete(prochainEssai, id)
		if cles[id].Cle == "" {
			delete(cfg.Applique, id)
		} else {
			cfg.Applique[id] = cles[id]
		}
		enregistrer()
	}
	lancer := func(f func()) {
		wg.Add(1)
		go func() { defer wg.Done(); f() }()
	}
	var jeu []cible
	for _, a := range cfg.Appareils {
		if occupes[a.ID] {
			continue
		}
		v, actif := veut[a.ID]
		avant := cfg.Applique[a.ID]
		manque := false
		if v.suite != nil && v.cle != avant.Cle { // pas de compte à rebours si rien ne peut le suivre
			_, err := preparerPiste(a, v.suite.contenu)
			manque = err != nil || reboursRate[a.ID] == v.cle || now.After(v.depart.Add(retardRebours))
		}
		if manque {
			if now.Before(v.heure) {
				continue
			}
			v = *v.suite
		}
		if v.cle == avant.Cle {
			if actif && suivreFondu(a, v, now, lancer) {
				continue
			}
			if a.Marque != "twinkly" || now.Before(precharges[a.ID]) {
				continue
			}
			l, t := dateProche(cfg.Regles, a.ID, now, avanceFilms, s)
			if len(l) == 0 || t.Sub(now) < 30*time.Second {
				continue
			}
			res := pistes(a, l)
			occupes[a.ID] = true
			lancer(func() {
				err := a.tw.precharger(a, res)
				mu.Lock()
				defer mu.Unlock()
				delete(occupes, a.ID)
				precharges[a.ID] = t
				essais[a.ID]++
				if err == nil || err == errTropPetite || essais[a.ID] >= 3 { // chaque essai coupe l'effet en cours
					delete(essais, a.ID)
				} else {
					precharges[a.ID] = now.Add(time.Minute)
				}
			})
			continue
		}
		if v.suite == nil && now.Before(prochainEssai[a.ID]) {
			continue
		}
		occupes[a.ID] = true
		cles[a.ID] = applique{Cle: v.cle, Laisser: v.laisser}
		if actif && v.fond() {
			normale := v.lumiere
			if normale == 0 {
				normale = a.LumiereARendre
			}
			if normale == 0 {
				normale = max(a.Lumiere, 1)
			}
			cles[a.ID] = applique{Cle: v.cle, Laisser: v.laisser, Cible: normale}
			v.lumiere = v.niveau(now, normale)
		}
		c := cible{a: a, programme: true, normale: cles[a.ID].Cible, contenu: v.contenu, lumiere: v.lumiere, texte: v.texte, date: v.date, depart: v.depart}
		switch {
		case v.suite != nil: // compte à rebours : chacun part à l'heure dite, sans attendre les autres
			c.pret = true
			lancer(func() {
				if err := jouer([]cible{c}, false)[a.ID]; err != nil {
					mu.Lock()
					reboursRate[a.ID] = v.cle
					delete(occupes, a.ID)
					mu.Unlock()
					return
				}
				noter(a.ID, nil)
			})
		case actif && !v.depart.IsZero():
			c.pret = true
			lancer(func() {
				err := jouer([]cible{c}, false)[a.ID]
				if err == errPasPret { // il faudra charger : on laisse d'abord finir le bouquet
					attendre(c.depart)
					c.pret = false
					err = jouer([]cible{c}, false)[a.ID]
				}
				noter(a.ID, err)
			})
		case actif:
			l, _ := dateProche(cfg.Regles, a.ID, now, 24*time.Hour, s)
			c.reserve = pistes(a, l)
			jeu = append(jeu, c)
		case !avant.Laisser:
			lancer(func() { noter(a.ID, a.eteindre()) })
		default:
			delete(occupes, a.ID)
			delete(cfg.Applique, a.ID)
			enregistrer()
		}
	}
	if len(jeu) > 0 {
		lancer(func() {
			for id, err := range jouer(jeu, false) {
				noter(id, err)
			}
		})
	}
	return wg
}

// avantProchain dit combien de temps dormir : jusqu'au prochain changement, 10 secondes au plus.
func avantProchain(regles []Regle, now time.Time, s donneSoleil) time.Duration {
	attente := 10 * time.Second
	midi := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	for _, r := range regles {
		for k := -1; k <= 1; k++ {
			d := midi.AddDate(0, 0, k)
			if !r.Active || !r.tombe(d) {
				continue
			}
			for i, p := range r.Plages {
				a, b, ok := p.intervalle(d, s)
				if !ok {
					continue
				}
				if monte, baisse := time.Duration(r.Monte)*time.Minute, time.Duration(r.Baisse)*time.Minute; !now.Before(a) && now.Before(b) &&
					(now.Before(a.Add(monte)) || !now.Before(b.Add(-baisse))) {
					attente = min(attente, 3*time.Second) // un fondu avance par petits pas
				}
				l := []time.Time{a, b}
				if r.rebours(i) {
					l = append(l, a.Add(prepareRebours), a.Add(quitteRebours))
				}
				for _, t := range l {
					if x := t.Sub(now); x > 0 && x < attente {
						attente = x
					}
				}
			}
		}
	}
	return attente + 5*time.Millisecond
}

func boucleProgrammation() {
	go func() { // à part : un service lent ne doit pas retarder un lancement
		for {
			mu.Lock()
			p, src, cle := cfg.Position, cfg.SourceSoleil, cfg.CleSoleil
			mu.Unlock()
			actualiserSoleil(p, src, cle, time.Now(), false)
			time.Sleep(10 * time.Second)
		}
	}()
	for {
		tourner(time.Now())
		mu.Lock()
		d := avantProchain(cfg.Regles, time.Now(), soleilConfig())
		mu.Unlock()
		select {
		case <-reveil:
		case <-time.After(d):
		}
	}
}
