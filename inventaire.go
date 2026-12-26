package main

// Mur d'inventaire : chaque article attendu a sa LED. Le lecteur de codes-barres l'allume en vert, les articles
// manquants clignotent doucement. Les listes sont gardées à part de config.json, réécrit bien plus souvent.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	inventairesMax = 20
	articlesMax    = 2000
	inconnusMax    = 500
)

type Article struct {
	Code string    `json:"code"`
	Nom  string    `json:"nom"`
	Lieu string    `json:"lieu"`
	Vu   time.Time `json:"vu"` // zéro : manquant
}

type Lecture struct {
	Code string    `json:"code"`
	Vu   time.Time `json:"vu"`
}

type Inventaire struct {
	ID       string    `json:"id"`
	Nom      string    `json:"nom"`
	Articles []Article `json:"articles"`
	Inconnus []Lecture `json:"inconnus"` // codes lus qui ne sont pas dans la liste
	Montrer  bool      `json:"montrer"`  // les manquants clignotent

	dernier int       // article lu en dernier
	quand   time.Time // et quand
	alerte  time.Time // dernier code inconnu
}

var (
	invMu       sync.Mutex
	inventaires []*Inventaire
	invLus      string // dossier déjà lu

	errListe = errors.New("Cette liste n'existe plus.")
)

func fichierInventaires() string { return filepath.Join(dossier, "inventaires.json") }

// lireInventaires charge le fichier une fois. invMu doit être tenu.
func lireInventaires() error {
	if invLus == dossier {
		return nil
	}
	b, err := os.ReadFile(fichierInventaires())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errors.New("Le fichier des inventaires est illisible.")
	}
	var l []*Inventaire
	if err == nil && json.Unmarshal(b, &l) != nil {
		os.Rename(fichierInventaires(), fichierInventaires()+"."+time.Now().Format("20060102-150405")+".abime")
		l = nil
	}
	inventaires = slices.DeleteFunc(l, func(x *Inventaire) bool { return x == nil || x.verifier() != nil })
	invLus = dossier
	return nil
}

func garderInventaires() error {
	b, _ := json.Marshal(inventaires)
	tmp := fichierInventaires() + ".tmp"
	if os.WriteFile(tmp, b, 0o600) != nil || os.Rename(tmp, fichierInventaires()) != nil {
		return errors.New("L'inventaire n'a pas pu être enregistré.")
	}
	return nil
}

func inventaireParID(id string) *Inventaire {
	for _, x := range inventaires {
		if x.ID == id {
			return x
		}
	}
	return nil
}

func (v *Inventaire) verifier() error {
	if v.Nom = strings.TrimSpace(v.Nom); v.Nom == "" || utf8.RuneCountInString(v.Nom) > 60 {
		return errors.New("Donnez un nom à la liste, de 60 caractères au plus.")
	}
	garde := []Article{}
	for _, a := range v.Articles {
		a.Code, a.Nom, a.Lieu = couper(a.Code, 64), couper(a.Nom, 80), couper(a.Lieu, 40)
		if a.Code != "" {
			garde = append(garde, a)
		}
	}
	if len(garde) == 0 {
		return errors.New("La liste est vide : il faut au moins un code.")
	}
	if len(garde) > articlesMax {
		return errors.New("Une liste a 2000 articles au plus.")
	}
	v.Articles = garde
	if len(v.Inconnus) > inconnusMax {
		v.Inconnus = v.Inconnus[len(v.Inconnus)-inconnusMax:]
	}
	if v.Inconnus == nil {
		v.Inconnus = []Lecture{}
	}
	return nil
}

// garder crée ou remplace une liste. Les articles déjà vus le restent, code par code.
func garderInventaire(n Inventaire) (*Inventaire, error) {
	n.Inconnus = nil
	for i := range n.Articles {
		n.Articles[i].Vu = time.Time{}
	}
	if err := n.verifier(); err != nil {
		return nil, err
	}
	avant := inventaireParID(n.ID)
	if avant == nil {
		if n.ID != "" {
			return nil, errListe
		}
		if len(inventaires) >= inventairesMax {
			return nil, errors.New("Vous avez déjà 20 listes : supprimez-en une d'abord.")
		}
		n.ID = nouvelID()
		inventaires = append(inventaires, &n)
		return &n, nil
	}
	vus := map[string][]time.Time{}
	for _, a := range avant.Articles {
		if !a.Vu.IsZero() {
			vus[a.Code] = append(vus[a.Code], a.Vu)
		}
	}
	for i := range n.Articles {
		if l := vus[n.Articles[i].Code]; len(l) > 0 {
			n.Articles[i].Vu, vus[n.Articles[i].Code] = l[0], l[1:]
		}
	}
	avant.Nom, avant.Articles, avant.quand = n.Nom, n.Articles, time.Time{}
	return avant, nil
}

// Un lecteur réglé en clavier américain sur un PC en français tape les chiffres sans la touche Majuscule.
var azerty = strings.NewReplacer("&", "1", "é", "2", "\"", "3", "'", "4", "(", "5", "-", "6", "è", "7", "_", "8", "ç", "9", "à", "0")

// lireCode coche l'article lu : « ok », « deja » ou « inconnu ». Deux lignes au même code se cochent l'une après l'autre.
func (v *Inventaire) lireCode(code string, now time.Time) (string, int) {
	code = couper(code, 64)
	chercher := func(c string) (int, bool) {
		deja := -1
		for i, a := range v.Articles {
			if strings.EqualFold(a.Code, c) {
				if a.Vu.IsZero() {
					return i, true
				}
				deja = i
			}
		}
		return deja, false
	}
	i, neuf := chercher(code)
	if i < 0 {
		if c := azerty.Replace(code); c != code {
			i, neuf = chercher(c)
		}
	}
	switch {
	case neuf:
		v.Articles[i].Vu, v.dernier, v.quand = now, i, now
		return "ok", i
	case i >= 0:
		v.dernier, v.quand = i, now
		return "deja", i
	}
	v.alerte = now
	if v.Inconnus = append(v.Inconnus, Lecture{code, now}); len(v.Inconnus) > inconnusMax {
		v.Inconnus = v.Inconnus[1:]
	}
	return "inconnu", -1
}

// --- Le mur ---

// effetInventaire dessine la liste id ; nil si elle n'existe plus.
func effetInventaire(id, genre string) *effet {
	invMu.Lock()
	defer invMu.Unlock()
	if lireInventaires() != nil || inventaireParID(id) == nil {
		return nil
	}
	return &effet{Genre: genre, ID: genre + "/inventaire", Nom: "Inventaire", Categorie: compteurs, Duree: 4, FPS: 10, fn: func(leds []led, enr bool, t, T float64, st *state) []px {
		p := make([]px, len(leds))
		invMu.Lock()
		defer invMu.Unlock()
		if v := inventaireParID(id); v != nil {
			v.dessiner(p, leds, genre == "rideau", st, horloge())
		}
		return p
	}}
}

// cases partage un rideau de C × R en au moins n cases, les plus carrées possible. pas : écart des fils, en hauteurs de LED.
func cases(n, C, R int, pas float64) (l, h int) {
	l, h = 1, 1
	mieux := 0.0
	for x := 1; x <= C; x++ {
		for y := 1; y <= R; y++ {
			if (C/x)*(R/y) < n {
				break
			}
			a, b := float64(x)*pas, float64(y)
			if note := min(a, b) + 0.001*a*b; note > mieux {
				l, h, mieux = x, y, note
			}
		}
	}
	return
}

var (
	vertVu     = px{0, 150, 30, 0}
	manquant   = px{255, 90, 0, 0}
	blancLu    = px{255, 255, 255, 60}
	rougeRefus = px{255, 0, 0, 0}
)

func (v *Inventaire) dessiner(p []px, leds []led, grille bool, st *state, now time.Time) {
	n := len(v.Articles)
	total := len(leds) // places
	l, h := 1, 1
	if grille && st.C > 0 && st.R > 0 {
		total = st.C * st.R
		l, h = cases(n, st.C, st.R, (st.kx/float64(max(1, st.C-1)))/(st.ky/float64(max(1, st.R-1))))
		total = (st.C / l) * (st.R / h)
	}
	parPlace := (n + total - 1) / total // plus d'articles que de LED : elles en portent plusieurs
	battement := 0.08
	if v.Montrer {
		battement = 0.15 + 0.85*math.Pow(0.5-0.5*math.Cos(math.Pi*float64(now.UnixMilli()%2000)/1000), 2) // une fois toutes les deux secondes
	}
	lu := now.Sub(v.quand).Seconds()
	refus := now.Sub(v.alerte).Seconds()
	tout := !slices.ContainsFunc(v.Articles, func(a Article) bool { return a.Vu.IsZero() })
	for i, d := range leds {
		k := i * total / len(leds)
		if grille {
			x, y := d.c/l, d.r/h
			if x >= st.C/l || y >= st.R/h {
				continue // bord qui ne fait pas une case entière
			}
			if l > 2 && d.c%l == l-1 || h > 2 && d.r%h == h-1 {
				continue // une séparation, quand il y a la place
			}
			k = y*(st.C/l) + x
		} else if n < total { // une guirlande longue : les articles se la partagent
			k = i * n / len(leds)
		}
		de, a := k*parPlace, min(n, (k+1)*parPlace)
		if de >= n {
			continue
		}
		vus := 0
		for _, x := range v.Articles[de:a] {
			if !x.Vu.IsZero() {
				vus++
			}
		}
		switch {
		case vus < a-de:
			p[i] = mul(manquant, battement)
		case v.Montrer && !tout:
			p[i] = mul(vertVu, 0.2)
		default:
			p[i] = vertVu
		}
		if tout {
			p[i] = mul(vertVu, 0.7+0.3*math.Sin(2*math.Pi*(d.h-float64(now.UnixMilli()%4000)/4000)))
		}
		if lu >= 0 && lu < 3 && v.dernier >= de && v.dernier < a {
			p[i] = melange(blancLu, p[i], lu/3)
		}
	}
	if refus >= 0 && refus < 1.5 { // code inconnu : le bord rougit une fois
		for i, d := range leds {
			if !grille || d.c == 0 || d.r == 0 || d.c == st.C-1 || d.r == st.R-1 {
				p[i] = melange(rougeRefus, p[i], refus/1.5)
			}
		}
	}
}

// --- API ---

func routesInventaire(m *http.ServeMux) {
	m.HandleFunc("GET /api/inventaires", func(w http.ResponseWriter, r *http.Request) {
		invMu.Lock()
		err := lireInventaires()
		b, _ := json.Marshal(append([]*Inventaire{}, inventaires...)) // copie : rien ne s'écrit vers l'écran avec le verrou tenu
		invMu.Unlock()
		if err != nil {
			refuser(w, 500, err.Error())
			return
		}
		repondre(w, json.RawMessage(b))
	})
	m.HandleFunc("POST /api/inventaire", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Action string // garder, lire, cocher, zero, montrer, oublier
			Liste  Inventaire
			Code   string
			Rang   int
			Oui    bool
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 3<<20)).Decode(&q) != nil {
			refuser(w, 400, "Demande illisible.")
			return
		}
		b, err := func() ([]byte, error) {
			invMu.Lock()
			defer invMu.Unlock()
			if err := lireInventaires(); err != nil {
				return nil, err
			}
			plus := map[string]any{} // la liste changée, et ce qu'a donné la lecture
			if q.Action == "garder" {
				v, err := garderInventaire(q.Liste)
				if err != nil {
					return nil, err
				}
				plus["liste"] = v
				b, _ := json.Marshal(plus)
				return b, garderInventaires()
			}
			v := inventaireParID(q.Liste.ID)
			if v == nil {
				return nil, errListe
			}
			plus["liste"] = v
			switch q.Action {
			case "lire":
				if strings.TrimSpace(q.Code) == "" {
					return nil, errors.New("Demande illisible.")
				}
				plus["resultat"], plus["rang"] = v.lireCode(q.Code, time.Now())
			case "cocher":
				if q.Rang < 0 || q.Rang >= len(v.Articles) {
					return nil, errors.New("Demande illisible.")
				}
				if v.Articles[q.Rang].Vu = (time.Time{}); q.Oui {
					v.Articles[q.Rang].Vu, v.dernier, v.quand = time.Now(), q.Rang, time.Now()
				}
			case "zero":
				for i := range v.Articles {
					v.Articles[i].Vu = time.Time{}
				}
				v.Inconnus, v.Montrer, v.quand, v.alerte = []Lecture{}, false, time.Time{}, time.Time{}
			case "montrer":
				v.Montrer = q.Oui
			case "oublier":
				inventaires = slices.DeleteFunc(inventaires, func(x *Inventaire) bool { return x == v })
			default:
				return nil, errors.New("Demande illisible.")
			}
			b, _ := json.Marshal(plus)
			return b, garderInventaires()
		}()
		if err != nil {
			refuser(w, 400, err.Error())
			return
		}
		repondre(w, json.RawMessage(b))
	})
}
