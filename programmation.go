package main

import (
	"errors"
	"fmt"
	"sort"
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
}

type applique struct {
	Cle     string `json:"cle"`
	Laisser bool   `json:"laisser"`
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
}

// evaluer dit ce que chaque appareil doit jouer à l'instant now. La première règle de la liste l'emporte.
func evaluer(regles []Regle, now time.Time, s donneSoleil) map[string]voulu {
	out := map[string]voulu{}
	midi := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	for _, r := range regles {
		if !r.Active {
			continue
		}
		for k := -1; k <= 0; k++ {
			d := midi.AddDate(0, 0, k)
			if !r.Jours[jourSemaine(d)] {
				continue
			}
			for _, p := range r.Plages {
				a, b, ok := p.intervalle(d, s)
				if !ok || now.Before(a) || !now.Before(b) {
					continue
				}
				for _, c := range r.Cibles {
					if _, pris := out[c.Appareil]; !pris {
						out[c.Appareil] = voulu{fmt.Sprintf("%s|%v|%d|%s|%s", r.ID, c.Contenu, r.Lumiere, d.Format("0102"), p.Debut),
							c.Contenu, r.Lumiere, r.Laisser}
					}
				}
			}
		}
	}
	return out
}

func (m Moment) String() string { return fmt.Sprintf("%s%s%+d", m.Type, m.Heure, m.Decalage) }

type Evenement struct {
	Debut time.Time `json:"debut"`
	Fin   time.Time `json:"fin"`
	Regle string    `json:"regle"`
	Nom   string    `json:"nom"`
}

// agenda liste les plages entre deux instants, pour l'affichage.
func agenda(regles []Regle, de, a time.Time, s donneSoleil) []Evenement {
	out := []Evenement{}
	for _, r := range regles {
		if !r.Active {
			continue
		}
		for d := time.Date(de.Year(), de.Month(), de.Day()-1, 12, 0, 0, 0, de.Location()); d.Before(a.AddDate(0, 0, 1)); d = d.AddDate(0, 0, 1) {
			if !r.Jours[jourSemaine(d)] {
				continue
			}
			for _, p := range r.Plages {
				if x, y, ok := p.intervalle(d, s); ok && y.After(de) && x.Before(a) {
					out = append(out, Evenement{x, y, r.ID, r.Nom})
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

var prochainEssai = map[string]time.Time{} // après un échec, une tentative par minute

// tour applique la programmation. Seuls les changements agissent : un réglage fait à la main
// pendant une plage est respecté jusqu'au prochain début ou à la prochaine fin.
func tour(now time.Time) {
	mu.Lock()
	if cfg.Pause {
		mu.Unlock()
		return
	}
	veut := evaluer(cfg.Regles, now, soleilConfig())
	var jeu []cible
	var stop []*Appareil
	cles := map[string]applique{}
	for _, a := range cfg.Appareils {
		v, actif := veut[a.ID]
		avant := cfg.Applique[a.ID]
		if v.cle == avant.Cle || now.Before(prochainEssai[a.ID]) {
			continue
		}
		cles[a.ID] = applique{v.cle, v.laisser}
		if actif {
			jeu = append(jeu, cible{a, v.contenu, v.lumiere})
		} else if !avant.Laisser {
			stop = append(stop, a)
		} else {
			delete(cfg.Applique, a.ID)
			enregistrer()
		}
	}
	mu.Unlock()
	noter := func(id string, err error) {
		mu.Lock()
		defer mu.Unlock()
		var em errMemoire
		if err != nil && !errors.As(err, &em) {
			prochainEssai[id] = now.Add(time.Minute)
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
	for _, a := range stop {
		noter(a.ID, a.eteindre())
	}
	if len(jeu) > 0 {
		for id, err := range jouer(jeu, false) {
			noter(id, err)
		}
	}
}

func boucleProgrammation() {
	for {
		mu.Lock()
		p, src, cle := cfg.Position, cfg.SourceSoleil, cfg.CleSoleil
		mu.Unlock()
		actualiserSoleil(p, src, cle, time.Now(), false)
		tour(time.Now())
		time.Sleep(10 * time.Second)
	}
}
