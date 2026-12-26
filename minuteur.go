package main

// Heure, compte à rebours et chronomètre. Un film Twinkly boucle, il ne peut pas donner l'heure : ces effets sont
// calculés et envoyés en direct, comme la musique. Leur réglage suit l'identifiant de l'effet :
// « rideau/chrono@1767222000000 » marche depuis cette heure (en millisecondes), « rideau/chrono=83 » est en pause à 83 s.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	compteurs     = "Heure et compteurs"
	recetteDirect = "direct|" // début de la recette d'une création qui suit l'horloge
	reboursDefaut = 10 * time.Minute
)

// direct : l'effet dépend de l'instant présent. Il ne peut être ni un film, ni une étape de playlist.
func (e *effet) direct() bool {
	return e.Categorie == compteurs || strings.HasPrefix(e.recette, recetteDirect)
}

// effetDirect dit si un contenu suit l'horloge.
func effetDirect(c Contenu) bool {
	if c.Type == "inventaire" {
		return true
	}
	e := effetParID(c.ID)
	return c.Type == "effet" && e != nil && e.direct()
}

// separerReglage coupe « rideau/chrono=83 » en « rideau/chrono » et « =83 ».
func separerReglage(id string) (string, string) {
	if i := strings.IndexAny(id, "@="); i >= 0 {
		return id[:i], id[i:]
	}
	return id, ""
}

// reglageDepart complète un réglage absent ou illisible : le compteur part maintenant.
func reglageDepart(e *effet, r string) string {
	if len(r) > 1 {
		if v, err := strconv.ParseInt(r[1:], 10, 64); err == nil && v >= 0 && v < 1e14 && (r[0] == '@' || v <= 1e8) {
			return r
		}
	}
	t := horloge()
	if e.cle() == "rebours" {
		t = t.Add(reboursDefaut)
	}
	return fmt.Sprintf("@%d", t.UnixMilli())
}

// ecoule lit un réglage : le temps passé depuis son heure (négatif avant), ou la durée d'une pause.
func ecoule(r string) (d time.Duration, pause bool) {
	if len(r) < 2 {
		return 0, true
	}
	v, _ := strconv.ParseInt(r[1:], 10, 64)
	if r[0] == '=' {
		return time.Duration(v) * time.Second, true
	}
	return horloge().Sub(time.UnixMilli(v)), false
}

// --- Chiffres ---

// barres : les sept segments d'un afficheur, comme sur un réveil. a en haut, puis dans le sens des aiguilles, g au milieu.
var barres = map[byte]string{'0': "abcdef", '1': "bc", '2': "abged", '3': "abgcd", '4': "fgbc", '5': "afgcd", '6': "afgedc", '7': "abc", '8': "abcdefg", '9': "abcdfg",
	'J': "bcde", 'D': "bcdeg", 'T': "defg"} // premières lettres de « jour » ; un D plein se lirait 0, un T n'existe pas : d et t

func barreAllumee(s byte, x, y, w, h int) bool {
	e := 1 + (w-3)/4
	m := (h - e) / 2
	for _, b := range barres[s] {
		var ok bool
		switch b {
		case 'a':
			ok = y < e
		case 'b':
			ok = x >= w-e && y < m+e
		case 'c':
			ok = x >= w-e && y >= m
		case 'd':
			ok = y >= h-e
		case 'e':
			ok = x < e && y >= m
		case 'f':
			ok = x < e && y < m+e
		case 'g':
			ok = y >= m && y < m+e
		}
		if ok {
			return true
		}
	}
	return false
}

// cadran : un texte de chiffres prêt à dessiner sur une grille. Trop étroite pour « 12:34 », elle met deux lignes.
type cadran struct {
	lignes []string
	w, h   int  // d'un chiffre
	ecart  int  // rangées entre deux lignes
	points bool // les deux points sont entre les lignes
	C, R   int
}

func nouveauCadran(txt string, C, R int, kx, ky float64) cadran {
	k := cadran{lignes: []string{txt}, C: C, R: R}
	place := func(s string) int { // largeur possible d'un chiffre
		points := strings.Count(s, ":")
		return (C - points - (len(s) - 1)) / (len(s) - points)
	}
	k.w = place(txt)
	if i := strings.IndexByte(txt, ':'); i >= 0 && k.w < 3 {
		k.lignes = []string{txt[:i], txt[i+1:]}
		k.w = min(place(k.lignes[0]), place(k.lignes[1]))
	}
	if n := len(txt); k.w < 3 && len(k.lignes) == 1 && n > 1 { // « 12J » sur un rideau étroit : le J dessous ; « 128J » : un chiffre par ligne
		k.lignes = []string{txt[:n-1], txt[n-1:]}
		if place(txt[:n-1]) < 3 {
			k.lignes = strings.Split(txt[:n-1], "")
		}
		k.w = place(k.lignes[0])
	}
	k.w = min(k.w, max(3, C*2/5))
	pas := (kx / float64(max(1, C-1))) / (ky / float64(max(1, R-1))) // largeur d'un fil, en hauteurs de LED
	n := len(k.lignes)
	k.ecart = 1
	if n == 2 {
		k.ecart = 3 // une rangée pour les deux points, et un peu d'air
	}
	k.h = min((R-(n-1)*k.ecart)/n, int(math.Round(2*float64(k.w)*pas)))
	if k.h%2 == 0 {
		k.h--
	}
	k.w = min(k.w, max(3, int(math.Round(0.7*float64(k.h)/pas))))
	k.points = n == 2 && strings.Contains(txt, ":")
	return k
}

// allume dit si la LED (c, r) fait partie d'un chiffre, et donne le rang de ce chiffre. points : les deux points sont visibles.
func (k *cadran) allume(c, r int, points bool) (int, bool) {
	n := len(k.lignes)
	y := r - (k.R-n*k.h-(n-1)*k.ecart)/2
	if k.points && y == k.h+1 { // entre les heures et les minutes
		x := c - (k.C-3)/2
		return len(k.lignes[0]), points && (x == 0 || x == 2)
	}
	rang := 0
	for _, s := range k.lignes {
		nb := strings.Count(s, ":")
		x := c - (k.C-(len(s)-1+nb+(len(s)-nb)*k.w))/2
		for i := 0; i < len(s) && y >= 0 && y < k.h; i++ {
			if s[i] == ':' {
				if x == 0 {
					q := k.h / 4
					return rang + i, points && (y == q+1 || y == k.h-2-q)
				}
				x -= 2
				continue
			}
			if x >= 0 && x < k.w && barreAllumee(s[i], x, y, k.w, k.h) {
				return rang + i, true
			}
			x -= k.w + 1
		}
		y -= k.h + k.ecart
		if rang += len(s); k.points {
			rang++
		}
	}
	return 0, false
}

// pres dit si une LED touche un chiffre : son fond s'assombrit, pour que l'heure se lise.
func (k *cadran) pres(c, r int) bool {
	for x := -1; x <= 1; x++ {
		for y := -1; y <= 1; y++ {
			if _, ok := k.allume(c+x, r+y, true); ok {
				return true
			}
		}
	}
	return false
}

// chiffres écrit une durée : jours, puis heures et minutes, puis minutes et secondes. Les dix dernières secondes d'un
// compte à rebours tiennent en un seul grand nombre.
func chiffres(d time.Duration, rebours bool) string {
	d = max(d, 0)
	s := int(d / time.Second)
	if rebours {
		s = int(math.Ceil(d.Seconds()))
	}
	switch {
	case rebours && s <= 10 && s > 0:
		return strconv.Itoa(s)
	case s < 3600:
		return fmt.Sprintf("%02d:%02d", s/60, s%60)
	case s < 86400 || !rebours && s < 100*3600:
		return fmt.Sprintf("%02d:%02d", s/3600, s/60%60)
	case rebours: // le jour en cours compte : « J 6 » le 26 décembre pour le 1er janvier
		return strconv.Itoa(min(999, (s+86399)/86400)) + jourAffiche()
	}
	return strconv.Itoa(min(999, s/86400)) + jourAffiche()
}

func jourAffiche() string {
	switch l := langueAffichee.Load(); {
	case l != nil && *l == "en":
		return "D"
	case l != nil && *l == "de":
		return "T"
	case l != nil && *l == "es":
		return "D"
	}
	return "J"
}

// --- Effets ---

// tracer écrit txt au milieu du rideau, sur un fond assombri, et laisse le reste.
func tracer(p []px, leds []led, st *state, txt string, points bool, couleur func(rang int) px, force float64) {
	k := nouveauCadran(txt, st.C, st.R, st.kx, st.ky)
	if k.w < 3 || k.h < 5 { // pas la place d'un chiffre : la couleur seule, qui bat avec les secondes
		f := 0.35
		if points {
			f = 0.5
		}
		for i := range leds {
			p[i] = mul(couleur(0), f*force)
		}
		return
	}
	for i, l := range leds {
		if !k.pres(l.c, l.r) {
			continue
		}
		p[i] = px{}
		if n, ok := k.allume(l.c, l.r, points); ok {
			p[i] = mul(couleur(n), force)
		}
	}
}

func seule(c px) func(int) px { return func(int) px { return c } }

func bat(d time.Duration) bool { return d%(2*time.Second) < time.Second } // les deux points, une seconde sur deux

func fxHeure(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{3, 3, 10, 0})
	cielEtoile(p, leds, t, T, 0.06)
	h := time.Date(2026, 1, 1, 10, 8, 0, 0, time.Local).Add(time.Duration(t * float64(time.Second))) // aperçu
	if st.texte != "" {
		h = horloge()
	}
	tracer(p, leds, st, h.Format("15:04"), h.Second()%2 == 0, seule(dore), 1)
	return p
}

func fxRebours(leds []led, enr bool, t, T float64, st *state) []px {
	reste, pause := time.Duration((6-t)*float64(time.Second)), false // aperçu : les six dernières secondes
	if st.texte != "" {
		if reste, pause = ecoule(st.texte); !pause {
			reste = -reste
		}
	}
	if reste <= 0 { // le bouquet, puis de l'or qui scintille jusqu'à ce qu'on change d'effet
		p := vide(len(leds), px{4, 3, 12, 0})
		bouquet(p, leds, enr, false, st, -reste.Seconds())
		return p
	}
	p := vide(len(leds), px{4, 3, 12, 0})
	cielEtoile(p, leds, t, T, 0.05)
	c, force := blancChaud, 1.0
	if reste <= 10*time.Second && !pause {
		c, force = px{255, 30, 10, 20}, 0.5+0.5*fract(reste.Seconds())
	}
	tracer(p, leds, st, chiffres(reste, true), pause || !bat(reste), seule(c), force)
	return p
}

func fxChrono(leds []led, enr bool, t, T float64, st *state) []px {
	d, pause := time.Duration((83+t)*float64(time.Second)), false // aperçu
	if st.texte != "" {
		d, pause = ecoule(st.texte)
	}
	p := vide(len(leds), px{2, 6, 10, 0})
	if !pause && d >= 0 { // une bande de lumière monte à chaque minute
		s := math.Mod(d.Seconds(), 60) / 60
		for i, l := range leds {
			if l.h <= s {
				ajoute(&p[i], px{0, 40, 70, 0}, 0.25)
			}
		}
	}
	tracer(p, leds, st, chiffres(d, false), pause || bat(d), seule(px{80, 220, 255, 40}), 1)
	return p
}

// --- Couche du créateur ---

const formatBut = "2006-01-02T15:04"

var genresCompteur = []string{"heure", "rebours", "chrono"}

// butValide : une date et une heure, ou « +600 », un nombre de secondes à partir du lancement.
func butValide(s string) bool {
	if v, ok := strings.CutPrefix(s, "+"); ok {
		n, err := strconv.Atoi(v)
		return err == nil && n >= 1 && n <= 359999
	}
	_, err := time.Parse(formatBut, s)
	return err == nil
}

// compte dit ce qu'une couche « compteur » affiche. Sans lancement (un aperçu), le temps part de zéro.
func (k *calque) compte(st *state, t float64) (txt string, points bool) {
	passe, lancee := time.Duration(t*float64(time.Second)), st != nil && st.texte != ""
	maintenant := horloge()
	if lancee {
		passe, _ = ecoule(st.texte)
	}
	switch k.Compteur {
	case "chrono":
		return chiffres(passe, false), bat(passe)
	case "rebours":
		reste := -passe
		if v, ok := strings.CutPrefix(k.But, "+"); ok {
			n, _ := strconv.Atoi(v)
			reste += time.Duration(n) * time.Second
		} else if b, err := time.ParseInLocation(formatBut, k.But, time.Local); err == nil {
			reste = b.Sub(maintenant)
		}
		return chiffres(reste, true), reste <= 0 || !bat(reste)
	}
	h := time.Date(2026, 1, 1, 10, 8, 0, 0, time.Local).Add(passe)
	if lancee {
		h = maintenant
	}
	return h.Format("15:04"), h.Second()%2 == 0
}

// affiche dessine la couche : une couleur par chiffre, et le fond assombri tout autour.
func (k *calque) affiche(c *cadran, d led, points bool) (px, float64) {
	if n, ok := c.allume(d.c, d.r, points); ok {
		return k.teint[n%len(k.teint)], 1
	}
	if c.pres(d.c, d.r) {
		return px{}, 0.85
	}
	return px{}, 0
}
