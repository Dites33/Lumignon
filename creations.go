package main

// Effets créés par l'utilisateur : une recette (des motifs en couches) devient un effet ordinaire pour
// chaque genre de guirlande. Une recette n'est que des réglages : aucun code n'est exécuté.
// Chaque motif fait un nombre entier de tours par boucle, pour qu'elle recommence sans saut.

import (
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

const (
	mesEffets    = "Mes effets"
	cleCreation  = "perso-"
	maxCreations = 60
	maxCouches   = 5
	maxCouleurs  = 6
)

type Creation struct {
	ID      string   `json:"id"`
	Nom     string   `json:"nom"`
	Duree   int      `json:"duree"` // secondes
	Couches []Couche `json:"couches"`
}

type Couche struct {
	Motif    string   `json:"motif"`
	Couleurs []string `json:"couleurs"`
	Vitesse  int      `json:"vitesse"` // tours par boucle ; 0 : immobile
	Taille   int      `json:"taille"`  // 1 (fin) à 10 (large)
	Sens     string   `json:"sens"`
	Force    int      `json:"force"`   // en pour cent
	Melange  string   `json:"melange"` // avec les couches du dessous
	Image    string   `json:"image,omitempty"`
	Grille   bool     `json:"grille,omitempty"` // dessin : un point par LED, sans garder les proportions
	Texte    string   `json:"texte,omitempty"`
	Compteur string   `json:"compteur,omitempty"` // heure, rebours, chrono
	But      string   `json:"but,omitempty"`      // fin du compte à rebours : voir butValide
}

var (
	motifs   = []string{"uni", "degrade", "bandes", "vague", "comete", "spirale", "anneaux", "scintille", "flamme", "plasma", "pluie", "image", "texte", "compteur"}
	sens     = []string{"haut", "bas", "droite", "gauche"}
	melanges = []string{"normal", "ajout", "clair", "filtre"}
	couleurs = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	idPerso  = regexp.MustCompile(`^perso-[0-9a-f]{10}$`)
)

// verifier met la recette en ordre, ou la refuse.
func (c *Creation) verifier() error {
	c.Nom = strings.TrimSpace(c.Nom)
	if c.Nom == "" || utf8.RuneCountInString(c.Nom) > 40 {
		return errors.New("Donnez un nom à l'effet, de 40 caractères au plus.")
	}
	if len(c.Couches) < 1 || len(c.Couches) > maxCouches {
		return errors.New("Un effet a de une à cinq couches.")
	}
	c.Duree = min(max(c.Duree, 4), 20)
	for i := range c.Couches {
		k := &c.Couches[i]
		for j := range k.Couleurs {
			k.Couleurs[j] = strings.ToLower(k.Couleurs[j])
		}
		if !slices.Contains(motifs, k.Motif) || !slices.Contains(sens, k.Sens) || !slices.Contains(melanges, k.Melange) ||
			len(k.Couleurs) < 1 || len(k.Couleurs) > maxCouleurs || slices.ContainsFunc(k.Couleurs, func(s string) bool { return !couleurs.MatchString(s) }) {
			return errors.New("Cet effet est illisible.")
		}
		if k.Motif != "image" {
			k.Image, k.Grille = "", false
		} else if lireImage(k.Image) == nil {
			return errors.New("L'image de cet effet est introuvable.")
		}
		if k.Texte = strings.TrimSpace(k.Texte); k.Motif != "texte" {
			k.Texte = ""
		} else if k.Texte == "" {
			return errors.New("Écrivez le texte de cet effet.")
		} else if utf8.RuneCountInString(k.Texte) > 80 {
			return errors.New("Le texte est limité à 80 caractères.")
		}
		if k.Motif != "compteur" {
			k.Compteur, k.But = "", ""
		} else {
			if k.Compteur == "" {
				k.Compteur = "heure"
			}
			if !slices.Contains(genresCompteur, k.Compteur) {
				return errors.New("Cet effet est illisible.")
			}
			if k.Compteur != "rebours" {
				k.But = ""
			} else if !butValide(k.But) {
				return errors.New("Choisissez la fin du compte à rebours.")
			}
		}
		k.Vitesse, k.Taille, k.Force = min(max(k.Vitesse, 0), 10), min(max(k.Taille, 1), 10), min(max(k.Force, 5), 100)
	}
	return nil
}

// Effets tirés des créations. Remplacé d'un bloc : se lit sans verrou.
var perso atomic.Pointer[[]effet]

func effetsPerso() []effet {
	if p := perso.Load(); p != nil {
		return *p
	}
	return nil
}

func publierCreations(l []Creation) {
	out := []effet{}
	for _, c := range l {
		for _, g := range genres {
			out = append(out, c.effet(g.ID))
		}
	}
	perso.Store(&out)
}

func (c Creation) effet(genre string) effet {
	b, _ := json.Marshal([]any{c.Duree, c.Couches})
	recette := fmt.Sprintf("%x", sha1.Sum(b))
	if genre == "rideau" && slices.ContainsFunc(c.Couches, func(k Couche) bool { return k.Motif == "compteur" }) {
		recette = recetteDirect + recette
	}
	return effet{Genre: genre, ID: genre + "/" + c.ID, Nom: c.Nom, Categorie: mesEffets, Duree: c.boucle(genre), FPS: 15,
		recette: recette, fn: c.dessin(genre)}
}

// boucle : la durée choisie, répétée assez de fois pour lire le plus long des textes.
func (c Creation) boucle(genre string) float64 {
	d := float64(c.Duree)
	n := 1.0
	for _, k := range c.Couches {
		if genre == "rideau" && k.Motif == "texte" && k.Vitesse > 0 {
			trajet := float64(largeurTexte(texteNormalise(k.Texte)) + 20) // un rideau ordinaire a 20 fils
			n = math.Max(n, math.Ceil(trajet/(k.defilement(trajet)*d)))
		}
	}
	return n * d
}

// defilement : vitesse du texte, en fils par seconde. 3 est le rythme de l'effet « Texte » ; jamais plus de 75 s.
func (k Couche) defilement(trajet float64) float64 {
	return math.Max(vitesseTexte/3*float64(k.Vitesse), trajet/75)
}

// couche prête pour le calcul.
type calque struct {
	Couche
	n     int
	teint []px
	r     float64 // répétitions du motif
	img   *Image
	txt   string
}

func (c Creation) dessin(genre string) fxFunc {
	l := make([]calque, len(c.Couches))
	for n, k := range c.Couches {
		l[n] = calque{Couche: k, n: n, r: float64(11 - k.Taille), img: lireImage(k.Image), txt: texteNormalise(k.Texte)}
		for _, s := range k.Couleurs {
			u := lireCouleur(s)
			l[n].teint = append(l[n].teint, px{float64(u[0]), float64(u[1]), float64(u[2])})
		}
	}
	return func(leds []led, enr bool, t, T float64, st *state) []px {
		p := make([]px, len(leds))
		l := l
		if genre == "guirlande" && len(leds) < 40 { // peu de segments : un motif trop serré clignoterait au lieu d'avancer
			l = slices.Clone(l)
			for n := range l {
				l[n].r = min(l[n].r, max(1, float64(len(leds)/len(l[n].teint))))
			}
		}
		C, R := 0, 0
		for _, d := range leds {
			C, R = max(C, d.c+1), max(R, d.r+1)
		}
		cadrans := make([]*cadran, len(l)) // une couche « compteur » : son texte, le même pour toutes les LED
		points := make([]bool, len(l))
		for n := range l {
			if genre == "rideau" && l[n].Motif == "compteur" {
				var txt string
				txt, points[n] = l[n].compte(st, t)
				kx, ky := proportions(C, R)
				if st != nil {
					kx, ky = st.kx, st.ky
				}
				k := nouveauCadran(txt, C, R, kx, ky)
				cadrans[n] = &k
			}
		}
		for i, d := range leds {
			for n := range l {
				teinte, alpha := px{}, 0.0
				if genre == "rideau" && l[n].Motif == "texte" {
					teinte, alpha = l[n].ecrit(d, C, R, t, T)
				} else if cadrans[n] != nil {
					teinte, alpha = l[n].affiche(cadrans[n], d, points[n])
				} else {
					d := d
					if l[n].Grille {
						d = surGrille(d, genre, C, R, len(leds))
					}
					teinte, alpha = l[n].point(d, genre, enr, t/float64(c.Duree))
				}
				p[i] = fondre2(p[i], teinte, alpha*float64(l[n].Force)/100, l[n].Melange)
			}
		}
		return p
	}
}

func fondre2(bas, haut px, a float64, mode string) px {
	for c := range 3 {
		switch mode {
		case "ajout":
			bas[c] = min(255, bas[c]+haut[c]*a)
		case "clair":
			bas[c] = max(bas[c], haut[c]*a)
		case "filtre": // garde ce que laisse passer la couleur du dessus
			bas[c] *= 1 - a + a*haut[c]/255
		default:
			bas[c] += (haut[c] - bas[c]) * a
		}
	}
	return bas
}

// palette : couleur à la position x, en boucle.
func (k *calque) palette(x float64) px {
	n := len(k.teint)
	x = fract(x) * float64(n)
	i := int(x) % n
	return melange(k.teint[i], k.teint[(i+1)%n], doux(x-math.Floor(x)))
}

// franche : la même, sans dégradé.
func (k *calque) franche(x float64) px {
	return k.teint[min(int(fract(x)*float64(len(k.teint))), len(k.teint)-1)]
}

// point donne la couleur et la présence (0 à 1) du motif sur une LED, à l'instant x de la boucle (0 à 1).
func (k *calque) point(d led, genre string, enr bool, x float64) (px, float64) {
	v := float64(k.Vitesse)
	large := genre == "rideau" || genre == "arbre"
	u := d.h
	if large && (k.Sens == "droite" || k.Sens == "gauche") {
		u = d.a
	}
	if k.Sens == "bas" || k.Sens == "gauche" {
		u = 1 - u
	}
	tour := x * v
	switch k.Motif {
	case "uni":
		return k.palette(tour), 1
	case "degrade":
		return k.palette(u*k.r/2 - tour), 1
	case "bandes":
		return k.franche(u*math.Ceil(k.r/2) - tour), 1
	case "vague":
		return k.palette(u), 0.5 + 0.5*math.Sin(2*math.Pi*(u*k.r/2-tour))
	case "comete":
		n := math.Ceil(k.r / 3)
		f := fract(u*n - tour) // 1 : la tête ; la traîne suit derrière
		return k.palette(u), math.Pow(f, 1+k.r)
	case "spirale":
		a := d.a
		if !large {
			a = 0
		}
		sg := 1.0
		if k.Sens == "bas" || k.Sens == "gauche" {
			sg = -1
		}
		return k.palette(a*sg + d.h*k.r/2 - tour), 1
	case "anneaux":
		e := math.Abs(d.h-0.5) * 2
		if genre == "rideau" {
			e = math.Hypot(d.x, d.y) * 2
		}
		if k.Sens == "bas" || k.Sens == "gauche" { // vers le centre
			e = -e
		}
		return k.palette(e*k.r/3 - tour), 1
	case "scintille":
		q := v + math.Floor(hasard(d.i, k.n, 501)*3) // tours propres à chaque LED
		s := 0.5 + 0.5*math.Sin(2*math.Pi*(x*q+hasard(d.i, k.n, 502)))
		return k.teint[int(hasard(d.i, k.n, 503)*float64(len(k.teint)))], math.Pow(s, 1+k.r)
	case "flamme":
		b := 0.62
		for j := range 3 {
			q := v*4 + math.Floor(hasard(d.i, j, 511)*12)
			b += (0.2 - 0.05*float64(j)) * math.Sin(2*math.Pi*(x*q+hasard(d.i, j, 512)))
		}
		return k.palette(hasard(d.i, k.n, 513) / 2), max(0.1, min(1, b))
	case "plasma":
		a := d.a
		if !large {
			a = d.h * 2
		}
		w := 2 * math.Pi
		s := math.Sin(w*(d.h*k.r/3+tour)) + math.Sin(w*(a*math.Ceil(k.r/4)-tour)) + math.Sin(w*(d.h*k.r/5+a+tour))
		return k.palette(s/6 + 0.5), 1
	case "image":
		return k.dessin(d, genre, tour)
	case "texte", "compteur": // illisible ailleurs que sur un rideau : il n'en reste que les couleurs
		return k.palette(u), 0.5 + 0.5*math.Sin(2*math.Pi*(u*2-tour))
	default: // pluie : une goutte par colonne, chacune à son moment
		col := int(d.a * 24)
		if genre == "rideau" {
			col = d.c
		} else if !large {
			col = 0
		}
		z := d.h
		if k.Sens == "haut" || k.Sens == "droite" {
			z = 1 - z
		}
		f := fract(z*math.Ceil(k.r/4) + tour + hasard(col, k.n, 521))
		return k.teint[int(hasard(col, k.n, 522)*float64(len(k.teint)))], math.Pow(1-f, 2+k.r)
	}
}

// ecrit fait défiler le texte sur un rideau, une couleur par lettre, et assombrit le fond juste derrière.
func (k *calque) ecrit(d led, C, R int, t, T float64) (px, float64) {
	s := tailleTexte(C, R)
	largeur := (largeurTexte(k.txt) - 1) * s
	debut := -max(0, (C-largeur)/2) // immobile : au milieu, ou calé à gauche s'il déborde
	if k.Vitesse > 0 {
		trajet := float64(largeur + C + 1)
		passages := math.Max(1, math.Round(T*k.defilement(trajet)/trajet))
		debut = int(math.Floor(fract(t/T*passages)*trajet)) - C
	}
	x, y := d.c+debut, d.r-(R-7*s)/2
	if x < -1 || x > largeur || y < -1 || y > 7*s {
		return px{}, 0
	}
	if x >= 0 && y >= 0 && y < 7*s {
		if i, ok := lettre(k.txt, x/s, y/s); ok {
			return k.teint[i%len(k.teint)], 1
		}
	}
	return px{}, 0.85
}

// surGrille vise le milieu des points d'un dessin : à la taille du rideau ou de la guirlande, chaque point a sa LED.
func surGrille(d led, genre string, C, R, n int) led {
	switch genre {
	case "rideau":
		d.a, d.h = (float64(d.c)+0.5)/float64(C), 1-(float64(d.r)+0.5)/float64(R)
	case "guirlande":
		d.h = (d.h*float64(n-1) + 0.5) / float64(n)
	}
	return d
}

// dessin place l'image : à plat sur un rideau, enroulée sur un sapin, en ligne ailleurs.
func (k *calque) dessin(d led, genre string, tour float64) (px, float64) {
	if k.img == nil {
		return px{}, 0
	}
	x, y, n := d.a, 1-d.h, 0
	if genre == "guirlande" {
		x, y = d.h, 0.5
	} else if k.Grille && genre == "rideau" { // voir surGrille
		x, y = d.a, 1-d.h
	} else if genre == "rideau" { // l'image garde ses proportions
		ech := 1.0 // une image à fond transparent se voit en entier ; une image pleine couvre tout le rideau
		if k.img.pleine() {
			ech = d.cote
		}
		x, y = 0.5+d.x/ech, 0.5-d.y/ech
	}
	if k.img.N > 1 {
		n = min(int(fract(tour)*float64(k.img.N)), k.img.N-1)
	} else if k.Vitesse > 0 { // image fixe : elle défile
		switch k.Sens {
		case "haut":
			y = fract(y + tour)
		case "bas":
			y = fract(y - tour)
		case "droite":
			x = fract(x - tour)
		default:
			x = fract(x + tour)
		}
	}
	z := 10 / float64(k.Taille)
	if x, y = (x-0.5)*z+0.5, (y-0.5)*z+0.5; x < 0 || x > 1 || y < 0 || y > 1 {
		return px{}, 0
	}
	return k.img.point(n, x, y)
}

// garderCreation ajoute ou remplace un effet, et le renvoie avec son identifiant.
func garderCreation(c Creation) (Creation, error) {
	if err := c.verifier(); err != nil {
		return c, err
	}
	mu.Lock()
	defer mu.Unlock()
	i := slices.IndexFunc(cfg.Creations, func(x Creation) bool { return x.ID == c.ID })
	if c.ID != "" && i < 0 {
		return c, errors.New("Cet effet n'existe plus.")
	}
	if i < 0 {
		if len(cfg.Creations) >= maxCreations {
			return c, errors.New("Vous avez déjà 60 effets : supprimez-en un d'abord.")
		}
		c.ID = cleCreation + nouvelID()
		cfg.Creations = append(cfg.Creations, c)
	} else {
		cfg.Creations[i] = c
	}
	publierCreations(cfg.Creations)
	return c, enregistrer()
}

// oublierCreation supprime un effet, et le retire des playlists, des horaires et des derniers effets joués.
func oublierCreation(id string) error {
	mu.Lock()
	defer mu.Unlock()
	n := len(cfg.Creations)
	cfg.Creations = slices.DeleteFunc(slices.Clone(cfg.Creations), func(c Creation) bool { return c.ID == id })
	if len(cfg.Creations) == n {
		return nil
	}
	est := func(s string) bool { return strings.HasSuffix(s, "/"+id) }
	for i := range cfg.Playlists {
		p := &cfg.Playlists[i]
		garde := []map[string]string{}
		for _, e := range p.Etapes {
			m := map[string]string{}
			for g, s := range e {
				if !est(s) {
					m[g] = s
				}
			}
			if len(m) > 0 {
				garde = append(garde, m)
			}
		}
		p.Etapes = garde
	}
	for i := range cfg.Regles {
		cibles := slices.Clone(cfg.Regles[i].Cibles)
		for j := range cibles {
			if est(cibles[j].Contenu.ID) {
				cibles[j].Contenu = Contenu{Type: "reprendre"}
			}
		}
		cfg.Regles[i].Cibles = cibles
	}
	for i := range cfg.Declencheurs {
		cibles := slices.Clone(cfg.Declencheurs[i].Cibles)
		for j := range cibles {
			if est(cibles[j].Contenu.ID) {
				cibles[j].Contenu = Contenu{Type: "reprendre"}
			}
		}
		cfg.Declencheurs[i].Cibles = cibles
	}
	for _, a := range cfg.Appareils {
		if est(a.Dernier.ID) {
			a.Dernier = Contenu{}
		}
	}
	publierCreations(cfg.Creations)
	return enregistrer()
}
