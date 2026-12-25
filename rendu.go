package main

// Outils de calcul communs à tous les effets.

import (
	"fmt"
	"hash/crc32"
	"math"
	"sort"
)

type px = [4]float64 // R, G, B, W

// led : h = hauteur 0 (pied) .. 1 (cime), a = position autour ou en largeur (0..1),
// c, r = colonne et rangée sur un rideau (0,0 = en haut à gauche).
type led struct {
	i    int
	h, a float64
	c, r int
}

type state struct {
	dt     float64
	b      []float64
	rideau bool
	C, R   int
	texte  string
	feu    []float64
	n      int
}

type fxFunc func(leds []led, enr bool, t, T float64, st *state) []px

var (
	dore       = px{255, 140, 15, 40}
	blancNeige = px{40, 70, 120, 230}
	nuit       = px{10, 15, 40, 0}
	blancChaud = px{255, 200, 120, 255}
)

// ================================================================ outils

func hasard(a, b int, sel ...int) float64 {
	s := 0
	if len(sel) > 0 {
		s = sel[0]
	}
	return float64(crc32.ChecksumIEEE([]byte(fmt.Sprintf("%d:%d:%d", a, b, s)))%100000) / 100000
}

func ajoute(p *px, col px, k float64) {
	if k <= 0.002 {
		return
	}
	for c := 0; c < 4; c++ {
		p[c] += col[c] * k
	}
}

func melange(a, b px, k float64) px {
	k = math.Max(0, math.Min(1, k))
	var r px
	for c := 0; c < 4; c++ {
		r[c] = a[c] + (b[c]-a[c])*k
	}
	return r
}

func mul(a px, k float64) px { return px{a[0] * k, a[1] * k, a[2] * k, a[3] * k} }

func doux(x float64) float64 {
	x = math.Max(0, math.Min(1, x))
	return x * x * (3 - 2*x)
}

func fract(x float64) float64 { return x - math.Floor(x) }

func da(a, b float64, enroule bool) float64 {
	d := math.Abs(a - b)
	if enroule {
		d = math.Mod(d, 1)
		return math.Min(d, 1-d)
	}
	return d
}

func halo(p []px, leds []led, enr bool, hp, ap, rh, ra float64, col px, k float64) {
	if k <= 0.002 {
		return
	}
	for i, l := range leds {
		dh := (l.h - hp) / rh
		if dh > 3 || dh < -3 {
			continue
		}
		dA := da(l.a, ap, enr) / ra
		ajoute(&p[i], col, k*math.Exp(-(dh*dh+dA*dA)))
	}
}

func vide(n int, fond px) []px {
	p := make([]px, n)
	for i := range p {
		p[i] = fond
	}
	return p
}

func hsvp(h, s, v float64) px {
	h = fract(h) * 6
	i := int(math.Floor(h))
	f := h - float64(i)
	p, q, u := v*(1-s), v*(1-s*f), v*(1-s*(1-f))
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, u, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, u
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = u, p, v
	default:
		r, g, b = v, p, q
	}
	return px{r * 255, g * 255, b * 255, 0}
}

type coord struct{ X, Y, Z float64 }

// positions : h = hauteur 0 (pied) .. 1 (cime), a = position autour (0..1).
func positions(coords []coord, source string, inverser bool) ([]led, bool) {
	n := len(coords)
	minX, maxX, minY, maxY, minZ, maxZ := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, c := range coords {
		minX, maxX = math.Min(minX, c.X), math.Max(maxX, c.X)
		minY, maxY = math.Min(minY, c.Y), math.Max(maxY, c.Y)
		minZ, maxZ = math.Min(minZ, c.Z), math.Max(maxZ, c.Z)
	}
	cx, cz := (minX+maxX)/2, (minZ+maxZ)/2
	out := make([]led, n)
	for i, p := range coords {
		var h, a float64
		if source == "linear" {
			h = float64(i) / math.Max(1, float64(n-1))
			a = fract(float64(i) * 0.083)
		} else {
			if maxY > minY {
				h = (p.Y - minY) / (maxY - minY)
			} else {
				h = float64(i) / float64(n)
			}
			switch {
			case source == "3d":
				a = math.Atan2(p.Z-cz, p.X-cx)/(2*math.Pi) + 0.5
			case maxX > minX:
				a = (p.X - minX) / (maxX - minX)
			default:
				a = 0.5
			}
		}
		if inverser {
			h = 1 - h
		}
		out[i] = led{i: i, h: h, a: a}
	}
	return out, source != "2d"
}

// sapinSimule : spirale conique de 12 tours (aperçus).
func sapinSimule(n int) []coord {
	c := make([]coord, n)
	for i := range c {
		h := float64(i) / float64(n-1)
		t := 2 * math.Pi * 12 * h
		r := (1 - h) * 0.45
		c[i] = coord{r * math.Cos(t), h, r * math.Sin(t)}
	}
	return c
}

// forme décrit une guirlande prête pour le calcul.
type forme struct {
	genre  string
	leds   []led
	enr    bool
	C, R   int
	coords []coord // positions brutes, pour l'aperçu
}

func nouvelleForme(genre string, coords []coord, source string, inverser, miroir bool) forme {
	f := forme{genre: genre, coords: coords, C: 20, R: 20}
	switch genre {
	case "rideau":
		if source == "linear" || len(coords) == 0 {
			f.coords = rideauSimule(20, int(math.Max(2, math.Ceil(float64(len(coords))/20))))[:len(coords)]
		}
		f.leds, _ = positions(f.coords, "2d", inverser)
		f.C, f.R = grille(f.leds, miroir)
	case "guirlande":
		f.leds, f.enr = positions(coords, "linear", inverser)
	default:
		f.leds, f.enr = positions(coords, source, inverser)
	}
	return f
}

// rideauSimule : C fils de R LED, câblés en serpentin.
func rideauSimule(C, R int) []coord {
	out := make([]coord, 0, C*R)
	for i := 0; i < C*R; i++ {
		col, k := i/R, i%R
		row := k
		if col%2 == 1 {
			row = R - 1 - k
		}
		out = append(out, coord{X: float64(col) / float64(C-1), Y: 1 - float64(row)/float64(R-1)})
	}
	return out
}

func grappes(v []float64) []float64 {
	v = append([]float64(nil), v...)
	sort.Float64s(v)
	var centres []float64
	sum, n := v[0], 1.0
	for k := 1; k < len(v); k++ {
		if v[k]-v[k-1] > 0.02 {
			centres = append(centres, sum/n)
			sum, n = 0, 0
		}
		sum += v[k]
		n++
	}
	return append(centres, sum/n)
}

func proche(centres []float64, v float64) int {
	best := 0
	for k, c := range centres {
		if math.Abs(c-v) < math.Abs(centres[best]-v) {
			best = k
		}
	}
	return best
}

// grille attribue à chaque LED sa colonne et sa rangée.
func grille(leds []led, miroir bool) (int, int) {
	as, hs := make([]float64, len(leds)), make([]float64, len(leds))
	for i, l := range leds {
		as[i], hs[i] = l.a, l.h
	}
	cols, rows := grappes(as), grappes(hs)
	if len(cols) > 60 || len(rows) > 60 || len(cols) < 2 || len(rows) < 2 {
		C := int(math.Max(2, math.Round(math.Sqrt(float64(len(leds))))))
		R := int(math.Max(2, math.Ceil(float64(len(leds))/float64(C))))
		cols, rows = make([]float64, C), make([]float64, R)
		for k := range cols {
			cols[k] = float64(k) / float64(C-1)
		}
		for k := range rows {
			rows[k] = float64(k) / float64(R-1)
		}
	}
	C, R := len(cols), len(rows)
	for i := range leds {
		leds[i].c = proche(cols, leds[i].a)
		leds[i].r = R - 1 - proche(rows, leds[i].h)
		if miroir {
			leds[i].c = C - 1 - leds[i].c
			leds[i].a = 1 - leds[i].a
		}
	}
	return C, R
}

// Fond permanent : pas de noir complet dans un salon.
var fonds = map[string]px{
	"scanner": {34, 16, 0, 8}, "or": {34, 18, 0, 8}, "prisme": {5, 5, 14, 8},
	"comete": {3, 4, 16, 6}, "feu": {4, 3, 12, 0},
}

// Plafond de luminosité des effets plein champ.
var plafonds = map[string]float64{"spirale": 0.6, "sucre": 0.6, "plasma": 0.6, "annees80": 0.75, "arcenciel": 0.8}

// animation calcule un effet image par image.
type animation struct {
	e    *effet
	f    forme
	st   *state
	fps  int
	nb   int
	i    int
	dur  float64
	fond px
	lum  float64
	vit  float64 // 2 : deux fois plus vite
}

func nouvelleAnimation(e *effet, f forme, texte string, fps int) *animation {
	return animationReglee(e, f, texte, fps, 1)
}

func animationReglee(e *effet, f forme, texte string, fps int, vit float64) *animation {
	if fps <= 0 {
		fps = e.FPS
	}
	a := &animation{e: e, f: f, fps: fps, dur: e.duree(texte, f), lum: 1, vit: vit, fond: fonds[e.cle()]}
	if v, ok := plafonds[e.cle()]; ok {
		a.lum = v
	}
	a.nb = int(math.Max(1, math.Round(a.dur*float64(fps)/vit)))
	a.st = &state{dt: vit / float64(fps), rideau: e.Genre == "rideau", C: f.C, R: f.R, texte: texte}
	if e.prechauffe {
		for k := 0; k < a.nb; k++ {
			e.fn(f.leds, f.enr, float64(k)*vit/float64(fps), a.dur, a.st)
		}
	}
	return a
}

// suivante renvoie l'image suivante (boucle sans fin).
func (a *animation) suivante() []px {
	t := float64(a.i%a.nb) * a.vit / float64(a.fps)
	a.i++
	p := a.e.fn(a.f.leds, a.f.enr, t, a.dur, a.st)
	for i := range p {
		for c := range p[i] {
			p[i][c] = math.Min(255, math.Max(p[i][c], a.fond[c])*a.lum)
		}
	}
	return p
}

func octet(v float64) byte { return byte(math.Min(255, math.Max(0, math.Round(v)))) }

// film calcule toutes les images d'un effet, au format du contrôleur Twinkly.
func film(e *effet, f forme, texte string, rgbw bool, lum float64, fps int) ([]byte, int) {
	return filmRegle(e, f, texte, rgbw, lum, fps, 1, 1)
}

func filmRegle(e *effet, f forme, texte string, rgbw bool, lum float64, fps int, vit, sat float64) ([]byte, int) {
	a := animationReglee(e, f, texte, fps, vit)
	a.lum *= lum
	per := 3
	if rgbw {
		per = 4
	}
	out := make([]byte, 0, a.nb*len(f.leds)*per)
	for k := 0; k < a.nb; k++ {
		for _, q := range a.suivante() {
			if e.recette != "" { // couleurs choisies à l'écran ; les effets fournis sont réglés sur de vraies guirlandes
				q = versLED(q)
			}
			q = saturer(q, sat)
			if rgbw {
				out = append(out, octet(q[3]), octet(q[0]), octet(q[1]), octet(q[2]))
			} else {
				c := rgb(q)
				out = append(out, c[0], c[1], c[2])
			}
		}
	}
	return out, a.nb
}

// rgb mélange le canal blanc chaud dans le rouge, le vert et le bleu.
func rgb(q px) [3]byte {
	return [3]byte{octet(q[0] + q[3]), octet(q[1] + q[3]*0.85), octet(q[2] + q[3]*0.6)}
}
