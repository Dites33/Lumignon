package main

// Portage fidèle des effets de twinkly-magie.php.

import (
	"fmt"
	"hash/crc32"
	"math"
)

type px = [4]float64 // R, G, B, W

type led struct {
	i    int
	h, a float64
}

type state struct {
	dt float64
	b  []float64
}

type fxFunc func(leds []led, enr bool, t, T float64, st *state) []px

type effectDef struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Movie    string  `json:"-"` // nom du film sur le contrôleur (compatible avec le script PHP)
	Duration float64 `json:"-"`
	FPS      int     `json:"-"`
	Warmup   bool    `json:"-"`
	fn       fxFunc
}

type group struct {
	Name    string   `json:"name"`
	Effects []string `json:"effects"`
}

var (
	dore       = px{255, 140, 15, 40}
	blancNeige = px{40, 70, 120, 230}
	nuit       = px{0, 4, 28, 0}
	blancChaud = px{255, 200, 120, 255}
)

var effects = []effectDef{
	{"annees70", "Années 70", "Annees70", 20, 15, false, fxAnnees70},
	{"annees80", "Années 80", "Annees80", 49.2, 12, true, fxRetro},
	{"annees90", "Années 90", "Annees90", 12, 20, false, fxAnnees90},
	{"annees2000", "Années 2000", "Annees2000", 16, 20, false, fxAnnees2000},
	{"scanner", "Scanner", "Scanner", 10, 20, false, fxScanner},
	{"neige", "Neige", "Neige", 32, 15, false, fxNeige},
	{"or", "Or", "Or", 12, 20, false, fxOr},
	{"ruban", "Ruban", "Ruban", 8, 20, false, fxRuban},
	{"feu", "Feu d'artifice", "Feu", 16, 20, false, fxFeu},
	{"comete", "Comète", "Comete", 10, 20, false, fxComete},
	{"americain", "Américain", "Americain", 20, 15, false, fxAmericain},
	{"bougie", "Bougie", "Bougie", 12, 15, false, fxBougie},
	{"aurore", "Aurore", "Aurore", 30, 12, false, fxAurore},
	{"arcenciel", "Arc-en-ciel", "Arcenciel", 10, 20, false, fxArcenciel},
	{"prisme", "Prisme", "Prisme", 12, 20, false, fxPrisme},
	{"confettis", "Confettis", "Confettis", 12, 20, false, fxConfettis},
	{"plasma", "Plasma", "Plasma", 20, 12, false, fxPlasma},
	{"disco", "Disco", "Disco", 8, 20, false, fxDisco},
}

var categories = []group{
	{"Voyage dans le temps", []string{"annees70", "annees80", "annees90", "annees2000"}},
	{"Magie de Noël", []string{"scanner", "neige", "or", "ruban", "feu", "comete"}},
	{"Doux", []string{"americain", "bougie", "aurore"}},
	{"Waouh", []string{"arcenciel", "prisme", "confettis", "plasma", "disco"}},
}

var playlists = map[string]group{
	"voyage": {"Voyage", []string{"annees70", "annees80", "annees90", "annees2000"}},
	"noel":   {"Noël", []string{"scanner", "neige", "or", "ruban", "feu", "comete", "americain"}},
	"doux":   {"Doux", []string{"americain", "bougie", "aurore", "neige", "or"}},
	"waouh":  {"Waouh", []string{"arcenciel", "prisme", "confettis", "plasma", "disco", "feu", "comete"}},
}

var playlistOrder = []string{"noel", "voyage", "doux", "waouh"}

func effectByID(id string) *effectDef {
	for i := range effects {
		if effects[i].ID == id {
			return &effects[i]
		}
	}
	return nil
}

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
		out[i] = led{i, h, a}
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

// ================================================================ effets

var retroPal = [5][3]float64{{255, 18, 0}, {10, 170, 20}, {20, 50, 255}, {255, 120, 0}, {255, 25, 110}}

func fxRetro(leds []led, enr bool, t, T float64, st *state) []px {
	const C = 4
	type seg struct {
		nom string
		d   float64
	}
	seq := []seg{{"vagues", 7.2}, {"sequentiel", 6.75}, {"sloglo", 8}, {"poursuite", 5.28}, {"fondu", 12}, {"scintille", 6}, {"fixe", 4}}
	m, tl := "fixe", t
	for _, s := range seq {
		if tl < s.d {
			m = s.nom
			break
		}
		tl -= s.d
	}
	if st.b == nil {
		st.b = make([]float64, C)
	}
	alpha := 1 - math.Exp(-st.dt/0.12)
	b01 := func(c bool) float64 {
		if c {
			return 1
		}
		return 0
	}
	for k := 0; k < C; k++ {
		var cible float64
		switch m {
		case "vagues":
			cible = 0.5 + 0.5*math.Sin(2*math.Pi*(tl/2.4-float64(k)/C))
		case "sequentiel":
			cible = b01(k < int(math.Floor(tl/0.45))%(C+1))
		case "sloglo":
			cible = 0.5 + 0.5*math.Sin(2*math.Pi*tl/4.0+float64(k%2)*math.Pi)
		case "poursuite":
			cible = b01(int(math.Floor(tl/0.22))%C == k)
		case "fondu":
			cible = 0.5 - 0.5*math.Cos(2*math.Pi*tl/6.0)
		case "scintille":
			if k%2 == 0 {
				cible = 0.85
			} else {
				cible = b01(hasard(k, int(math.Floor(tl/0.12))) < 0.5)
			}
		default:
			cible = 1
		}
		st.b[k] += (cible - st.b[k]) * alpha
	}
	p := make([]px, len(leds))
	for i, l := range leds {
		n := math.Pow(math.Max(0, math.Min(1, st.b[l.i%C])), 2)
		c := retroPal[l.i%5]
		p[i] = px{c[0] * n, c[1] * n, c[2] * n, 0}
	}
	return p
}

func fxScanner(leds []led, enr bool, t, T float64, st *state) []px {
	montee := 4.5
	s := t/montee*1.15 - 0.05
	p := vide(len(leds), px{})
	for i, l := range leds {
		if t < montee {
			d := (l.h - s) / 0.045
			ajoute(&p[i], dore, math.Exp(-d*d))
			if l.h < s {
				ajoute(&p[i], dore, 0.22*math.Exp(-(s-l.h)/0.18))
			}
		}
		te := t - montee
		if te > 0 && l.h > 0.86 {
			k := (l.h - 0.86) / 0.14
			ajoute(&p[i], blancChaud, k*math.Exp(-te/0.35))
			ajoute(&p[i], dore, 0.5*k*math.Exp(-te/1.5))
		}
	}
	for e := 0; e < 70; e++ {
		age := t - (montee + 0.05 + hasard(e, 1)*0.5)
		if age <= 0 || age > 4.0 {
			continue
		}
		vit := 0.15 + hasard(e, 2)*0.25
		eclat := math.Exp(-age/1.6) * (0.55 + 0.45*math.Sin(age*(9+7*hasard(e, 4))))
		col := dore
		if hasard(e, 5) < 0.3 {
			col = blancChaud
		}
		halo(p, leds, enr, 0.95-vit*age-0.03*age*age, hasard(e, 3), 0.035, 0.035, col, eclat)
	}
	return p
}

func fxNeige(leds []led, enr bool, t, T float64, st *state) []px {
	accu := 0.8 * T
	var niveau float64
	if t < accu {
		niveau = 0.45 * math.Pow(t/accu, 1.2)
	} else {
		niveau = 0.45 * math.Pow(1-(t-accu)/(T-accu), 2)
	}
	p := vide(len(leds), nuit)
	for i, l := range leds {
		couche := 1 / (1 + math.Exp(-(niveau-l.h)/0.03))
		reflet := 0.75 + 0.25*math.Sin(t*(2+3*hasard(i, 7))+6*hasard(i, 8))
		ajoute(&p[i], blancNeige, couche*reflet)
	}
	for f := 0; f < 28; f++ {
		chutes := 2 + int(math.Floor(hasard(f, 1)*3))
		phase := t/T*float64(chutes) + hasard(f, 2)
		n := int(math.Floor(phase))
		u := phase - float64(n)
		hp := 1.08 - u*1.15
		if hp < niveau {
			continue
		}
		ap := hasard(f, 3+(n%chutes)) + 0.015*math.Sin(2*math.Pi*u*3+float64(f))
		halo(p, leds, enr, hp, ap, 0.04, 0.03, blancNeige, 0.8)
	}
	return p
}

func fxOr(leds []led, enr bool, t, T float64, st *state) []px {
	var niveau float64
	switch {
	case t < 7.0:
		niveau = 1.1 * doux(t/7.0)
	case t < 8.5:
		niveau = 1.1
	case t < 11.5:
		niveau = 1.1 * (1 - doux((t-8.5)/3.0))
	}
	ambre := px{190, 55, 0, 0}
	p := vide(len(leds), px{})
	for i, l := range leds {
		surface := niveau + 0.03*math.Sin(2*math.Pi*(2*l.a+t*0.9)) + 0.015*math.Sin(2*math.Pi*(3*l.a-t*1.3))
		d := surface - l.h
		if d > 0 {
			chatoie := 0.7 + 0.3*math.Sin(2*math.Pi*(l.h*5-t*0.6)+2*math.Pi*l.a)
			ajoute(&p[i], melange(dore, ambre, d/0.5), chatoie)
		}
		ajoute(&p[i], px{255, 210, 90, 200}, math.Exp(-math.Pow(d/0.025, 2)))
	}
	for b := 0; b < 14; b++ {
		hb := fract(t*(0.18+0.12*hasard(b, 1))+hasard(b, 2)) * niveau
		halo(p, leds, enr, hb, hasard(b, 3)+0.02*math.Sin(t*4+float64(b)), 0.03, 0.03, blancChaud, 0.7*doux(niveau*4))
	}
	return p
}

func fxRuban(leds []led, enr bool, t, T float64, st *state) []px {
	rouge := px{255, 0, 0, 0}
	blanc := px{30, 30, 40, 220}
	p := make([]px, len(leds))
	for i, l := range leds {
		phase := 2*l.a + 3*l.h - 4*t/T
		k := math.Max(-1, math.Min(1, math.Cos(2*math.Pi*phase)*2.5))
		var q px
		ajoute(&q, rouge, (1+k)/2*0.9)
		paillette := 0.75
		if hasard(i, int(math.Floor(t*6))) < 0.04 {
			paillette = 1
		}
		ajoute(&q, blanc, (1-k)/2*paillette)
		p[i] = q
	}
	return p
}

type fusee struct {
	t0  float64
	col px
}

var fusees = []fusee{
	{0.3, px{255, 20, 0, 0}}, {3.6, px{0, 255, 60, 0}}, {6.9, px{255, 150, 0, 40}},
	{10.6, px{40, 60, 255, 60}}, {10.9, px{255, 0, 140, 0}},
}

func fxFeu(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{0, 0, 4, 0})
	for r, f := range fusees {
		u := (t - f.t0) / 1.1
		hb := 0.55 + 0.3*hasard(r, 1)
		a0 := hasard(r, 2)
		if u > 0 && u < 1 {
			for j := 0; j < 6; j++ {
				uj := u - float64(j)*0.045
				if uj < 0 {
					break
				}
				hj := hb * (1 - math.Pow(1-uj, 2))
				col := px{255, 110, 10, 30}
				if j == 0 {
					col = blancChaud
				}
				halo(p, leds, enr, hj, a0+0.02*math.Sin(uj*9), 0.05, 0.035, col, math.Exp(-float64(j)/2))
			}
		}
		age := t - f.t0 - 1.1
		if age > 0 && age < 2.6 {
			halo(p, leds, enr, hb, a0, 0.15, 0.15, blancChaud, 1.5*math.Exp(-age/0.15))
			coeur := melange(blancChaud, f.col, age/0.35)
			for q := 0; q < 40; q++ {
				th := 2 * math.Pi * (float64(q) + hasard(r, q, 1)) / 40
				v := 0.22 + 0.14*hasard(r, q, 2)
				hp := hb + v*math.Sin(th)*age - 0.1*age*age
				ap := a0 + v*math.Cos(th)*age*0.8
				eclat := 1.6 * math.Exp(-age/1.0)
				if age > 0.9 {
					if hasard(r*100+q, int(math.Floor(t*14))) < 0.5 {
						eclat *= 1.6
					} else {
						eclat *= 0.1
					}
				}
				halo(p, leds, enr, hp, ap, 0.05, 0.04, coeur, eclat)
			}
		}
	}
	return p
}

func fxAurore(leds []led, enr bool, t, T float64, st *state) []px {
	vert, turq, violet := px{0, 255, 70, 0}, px{0, 190, 170, 0}, px{150, 0, 255, 0}
	p := make([]px, len(leds))
	for i, l := range leds {
		a := l.a
		c := 0.55 + 0.15*math.Sin(2*math.Pi*(a+t/T)) + 0.07*math.Sin(2*math.Pi*(3*a-2*t/T))
		rel := (l.h - c) / 0.18
		voile := math.Exp(-rel*rel) * (0.5 + 0.5*math.Sin(2*math.Pi*(4*a+3*t/T)+3*l.h))
		var col px
		if rel < 0 {
			col = melange(vert, turq, rel+1)
		} else {
			col = melange(turq, violet, rel)
		}
		q := px{0, 1, 10, 0}
		ajoute(&q, col, voile*1.2)
		if hasard(i, 9) < 0.08 {
			ajoute(&q, px{20, 20, 30, 90}, 0.5+0.5*math.Sin(2*math.Pi*float64(5+int(hasard(i, 10)*6))*t/T+7*float64(i)))
		}
		p[i] = q
	}
	return p
}

func fxBougie(leds []led, enr bool, t, T float64, st *state) []px {
	flamme := px{80, 26, 0, 210}
	souffle := 0.92 + 0.08*math.Sin(2*math.Pi*2*t/T)
	p := make([]px, len(leds))
	for i := range leds {
		b := 0.72
		for k := 0; k < 3; k++ {
			f := 6 + int(hasard(i, k, 1)*40)
			b += (0.13 - 0.03*float64(k)) * math.Sin(2*math.Pi*float64(f)*t/T+6.3*hasard(i, k, 2))
		}
		p[i] = mul(flamme, math.Max(0.15, b*souffle))
	}
	return p
}

func fxComete(leds []led, enr bool, t, T float64, st *state) []px {
	vol := 4.5
	p := vide(len(leds), px{0, 0, 5, 0})
	for j := 0; j < 26; j++ {
		tj := t - float64(j)*0.04
		if tj < 0 || tj > vol {
			continue
		}
		u := tj / vol
		col := melange(px{60, 60, 80, 255}, px{20, 70, 255, 0}, float64(j)/8)
		halo(p, leds, enr, math.Pow(u, 0.9), 0.2+3*u, 0.05, 0.04, col, 1.6*math.Exp(-float64(j)/8))
	}
	te := t - vol
	if te > 0 {
		etoile := doux(te/0.2) * (1 - doux((te-3.5)/1.5))
		for i, l := range leds {
			if l.h > 0.87 {
				k := (l.h - 0.87) / 0.13
				ajoute(&p[i], blancChaud, k*1.5*math.Exp(-te/0.3))
				ajoute(&p[i], dore, k*etoile)
			}
			if hasard(i, 11) < 0.35 {
				apparait := doux((te-0.3-l.h*0.8)/0.6) * (1 - doux((te-4.0)/1.4))
				ajoute(&p[i], px{120, 110, 90, 160}, apparait*(0.5+0.5*math.Sin(t*(3+5*hasard(i, 12))+float64(i))))
			}
		}
	}
	return p
}

var pal70 = [5]px{{255, 30, 0, 0}, {20, 160, 10, 0}, {30, 60, 255, 0}, {255, 110, 0, 0}, {90, 60, 20, 170}}

func fxAnnees70(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		n := l.i
		usure := 0.6 + 0.4*hasard(n, 20)
		b := 0.85 * usure
		if hasard(n, 21) < 0.15 {
			k := 6 + int(hasard(n, 22)*9)
			b = usure * (0.5 + 0.5*math.Tanh(3*math.Sin(2*math.Pi*float64(k)*t/T+6.3*hasard(n, 23))))
		}
		p[i] = mul(pal70[n%5], b)
	}
	return p
}

var roue = [6]px{{255, 0, 0, 0}, {255, 170, 0, 0}, {0, 255, 0, 0}, {0, 200, 255, 0}, {0, 0, 255, 0}, {255, 0, 200, 0}}

func fxAnnees90(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		x := fract(l.a+0.5*l.h-2*t/T) * 6
		k := int(math.Floor(x))
		col := melange(roue[k%6], roue[(k+1)%6], doux((x-float64(k)-0.75)/0.25))
		pointe := 0.6 + 0.4*math.Sin(2*math.Pi*float64(4+int(hasard(i, 30)*8))*t/T+6.3*hasard(i, 31))
		p[i] = mul(col, pointe)
	}
	return p
}

func fxAnnees2000(leds []led, enr bool, t, T float64, st *state) []px {
	bleu := px{0, 40, 255, 0}
	froid := px{40, 70, 140, 170}
	p := make([]px, len(leds))
	for i, l := range leds {
		n := l.i
		var b float64
		switch {
		case t < 6:
			b = 0.15
			if (int(math.Floor(t/0.5))+n)%2 == 0 {
				b = 1
			}
		case t < 11:
			b = 1
		default:
			b = 0.55 + 0.45*math.Cos(2*math.Pi*(t-11)/5)
		}
		col := froid
		if n%2 == 1 {
			col = bleu
		}
		q := mul(col, b*0.8)
		if hasard(n, 40) < 0.1 && fract(t*2.5+hasard(n, 41)) < 0.06 {
			ajoute(&q, px{255, 255, 255, 255}, 1)
		}
		p[i] = q
	}
	for d := 0; d < 9; d++ {
		k := 2 + int(hasard(d, 1)*2)
		u := fract(t/T*float64(k) + hasard(d, 2))
		if u > 0.25 {
			continue
		}
		h0 := 0.5 + 0.45*hasard(d, 3)
		for j := 0; j < 5; j++ {
			pr := u/0.25 - float64(j)*0.06
			if pr < 0 {
				break
			}
			halo(p, leds, enr, h0-pr*0.35, hasard(d, 4), 0.045, 0.03, px{60, 90, 200, 255}, math.Exp(-float64(j)/1.5))
		}
	}
	return p
}

func fxAmericain(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		n := l.i
		teinte := melange(px{70, 28, 0, 200}, px{110, 38, 0, 140}, hasard(n, 50))
		b := 0.75 * (0.94 + 0.06*math.Sin(2*math.Pi*t/T+2*l.h)) * (0.88 + 0.12*hasard(n, 51))
		q := mul(teinte, b)
		if hasard(n, 52) < 0.18 {
			k := 3 + int(hasard(n, 53)*6)
			eclat := math.Pow(math.Max(0, math.Sin(2*math.Pi*float64(k)*t/T+6.3*hasard(n, 54))), 16)
			ajoute(&q, px{90, 40, 5, 255}, 0.7*eclat)
		}
		p[i] = q
	}
	return p
}

func fxArcenciel(leds []led, enr bool, t, T float64, st *state) []px {
	torsion := 1.2 + 0.8*math.Sin(2*math.Pi*t/T)
	p := make([]px, len(leds))
	for i, l := range leds {
		q := hsvp(l.a+torsion*l.h-2*t/T, 1, 0.9)
		if hasard(i, int(math.Floor(t*10))) < 0.02 {
			ajoute(&q, px{0, 0, 0, 255}, 1)
		}
		p[i] = q
	}
	return p
}

func fxPrisme(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{0, 0, 4, 0})
	hp := 0.62
	for i, l := range leds {
		h := l.h
		if t < 3 {
			s := t / 3 * hp
			d := (h - s) / 0.05
			ajoute(&p[i], px{60, 60, 60, 255}, math.Exp(-d*d))
			if h < s {
				ajoute(&p[i], px{20, 20, 30, 120}, 0.4*math.Exp(-(s-h)/0.15))
			}
			continue
		}
		te := t - 3
		fin := 1 - doux((t-9)/1.2)
		if h >= hp {
			ajoute(&p[i], px{60, 60, 60, 255}, fin*math.Exp(-(h-hp)/0.2)*doux(te/0.5))
		} else {
			ouverture := 0.62 * doux(te/2.5)
			x := 2.0
			if ouverture > 0 {
				x = (hp - h) / ouverture
			}
			if x <= 1 {
				bord := doux(x/0.06) * doux((1-x)/0.06)
				col := hsvp(x*0.8+0.04*math.Sin(2*math.Pi*(l.a+te/3)), 1, 1)
				ajoute(&p[i], col, fin*bord*(0.8+0.2*math.Sin(2*math.Pi*(3*l.a-te/2))))
			}
		}
		if t > 9.5 && hasard(i, 70) < 0.25 {
			ajoute(&p[i], hsvp(hasard(i, 71), 1, 1), math.Exp(-(t-9.5)/0.8)*(0.5+0.5*math.Sin(t*11+float64(i))))
		}
	}
	return p
}

var tirs = []float64{0.2, 2.2, 4.0, 6.1, 8.0, 9.6}

func fxConfettis(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	for r, t0 := range tirs {
		for _, age := range []float64{t - t0, t + T - t0} {
			if age <= 0 || age > 3.5 {
				continue
			}
			hb := 0.3 + 0.6*hasard(r, 1)
			ab := hasard(r, 2)
			halo(p, leds, enr, hb, ab, 0.1, 0.1, px{80, 80, 80, 255}, math.Exp(-age/0.1))
			elan := (1 - math.Exp(-age*3)) / 3
			for q := 0; q < 40; q++ {
				th := 2 * math.Pi * hasard(r, q, 1)
				v := 0.6 + 0.6*hasard(r, q, 2)
				volte := 0.55 + 0.45*math.Sin(age*(6+10*hasard(r, q, 4))+float64(q))
				fondu := 1 - doux((age-2.5)/1.0)
				halo(p, leds, enr, hb+v*math.Sin(th)*elan-0.07*age, ab+v*math.Cos(th)*elan*0.8,
					0.06, 0.05, hsvp(hasard(r, q, 3), 1, 1), 2.0*volte*fondu)
			}
		}
	}
	return p
}

func fxPlasma(leds []led, enr bool, t, T float64, st *state) []px {
	w := 2 * math.Pi
	p := make([]px, len(leds))
	for i, l := range leds {
		a, h := l.a, l.h
		v := math.Sin(w*(2*a+t/T)) + math.Sin(w*(3*h-2*t/T)) +
			math.Sin(w*(a+2*h+3*t/T)) + math.Sin(w*(3*a-2*h-t/T))
		p[i] = hsvp(v/8+t/T, 1, 0.55+0.45*math.Sin(math.Pi*v/2))
	}
	return p
}

func fxDisco(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{6, 0, 14, 0})
	for s := 0; s < 12; s++ {
		sens := -1.0
		if s%2 == 1 {
			sens = 1
		}
		hs := 0.05 + 0.8*hasard(s, 60) + 0.05*math.Sin(2*math.Pi*2*t/T+float64(s))
		halo(p, leds, enr, hs, fract(hasard(s, 61)+sens*t/T), 0.1, 0.08, hsvp(float64(s)/12, 1, 1), 1.4)
	}
	for i := range leds {
		if hasard(i, int(math.Floor(t*12))) < 0.03 {
			ajoute(&p[i], px{0, 0, 0, 255}, 1)
		}
	}
	return p
}

// film calcule toutes les images d'un effet, au format du contrôleur.
func film(e *effectDef, leds []led, enr, rgbw bool, lum float64, fps int) ([]byte, int) {
	if fps <= 0 {
		fps = e.FPS
	}
	nb := int(math.Round(e.Duration * float64(fps)))
	st := &state{dt: 1 / float64(fps)}
	per := 3
	if rgbw {
		per = 4
	}
	out := make([]byte, 0, nb*len(leds)*per)
	start := 1
	if e.Warmup {
		start = 0
	}
	c8 := func(v float64) byte { return byte(math.Min(255, math.Max(0, math.Round(v*lum)))) }
	for pass := start; pass < 2; pass++ {
		for f := 0; f < nb; f++ {
			p := e.fn(leds, enr, float64(f)/float64(fps), e.Duration, st)
			if pass == 0 {
				continue
			}
			for _, q := range p {
				r, g, b, w := q[0], q[1], q[2], q[3]
				if rgbw {
					out = append(out, c8(w), c8(r), c8(g), c8(b))
				} else {
					out = append(out, c8(r+w), c8(g+w*0.85), c8(b+w*0.6))
				}
			}
		}
	}
	return out, nb
}
