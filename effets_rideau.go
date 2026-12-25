package main

// Effets du rideau : la grille permet de dessiner.

import (
	"math"
	"strings"
)

// Police du texte : lettres étroites de 7 rangées. Les fils sont plus écartés que les LED d'un même fil
// (15 cm contre 10) : trois fils suffisent, et cinq lettres tiennent sur un rideau de 20 fils.
var police = map[byte][7]string{
	'A':   {".#.", "#.#", "#.#", "###", "#.#", "#.#", "#.#"},
	'B':   {"##.", "#.#", "#.#", "##.", "#.#", "#.#", "##."},
	'C':   {".##", "#..", "#..", "#..", "#..", "#..", ".##"},
	'D':   {"##.", "#.#", "#.#", "#.#", "#.#", "#.#", "##."},
	'E':   {"###", "#..", "#..", "##.", "#..", "#..", "###"},
	'F':   {"###", "#..", "#..", "##.", "#..", "#..", "#.."},
	'G':   {".##", "#..", "#..", "#.#", "#.#", "#.#", ".##"},
	'H':   {"#.#", "#.#", "#.#", "###", "#.#", "#.#", "#.#"},
	'I':   {"#", "#", "#", "#", "#", "#", "#"},
	'J':   {"..#", "..#", "..#", "..#", "..#", "#.#", ".#."},
	'K':   {"#.#", "#.#", "##.", "##.", "##.", "#.#", "#.#"},
	'L':   {"#..", "#..", "#..", "#..", "#..", "#..", "###"},
	'M':   {"#...#", "##.##", "#.#.#", "#.#.#", "#...#", "#...#", "#...#"},
	'N':   {"#..#", "##.#", "##.#", "#.##", "#.##", "#..#", "#..#"},
	'O':   {".#.", "#.#", "#.#", "#.#", "#.#", "#.#", ".#."},
	'P':   {"##.", "#.#", "#.#", "##.", "#..", "#..", "#.."},
	'Q':   {".#.", "#.#", "#.#", "#.#", "#.#", ".#.", "..#"},
	'R':   {"##.", "#.#", "#.#", "##.", "#.#", "#.#", "#.#"},
	'S':   {".##", "#..", "#..", ".#.", "..#", "..#", "##."},
	'T':   {"###", ".#.", ".#.", ".#.", ".#.", ".#.", ".#."},
	'U':   {"#.#", "#.#", "#.#", "#.#", "#.#", "#.#", "###"},
	'V':   {"#.#", "#.#", "#.#", "#.#", "#.#", "#.#", ".#."},
	'W':   {"#...#", "#...#", "#...#", "#.#.#", "#.#.#", "##.##", "#...#"},
	'X':   {"#.#", "#.#", ".#.", ".#.", ".#.", "#.#", "#.#"},
	'Y':   {"#.#", "#.#", "#.#", ".#.", ".#.", ".#.", ".#."},
	'Z':   {"###", "..#", "..#", ".#.", "#..", "#..", "###"},
	'0':   {"###", "#.#", "#.#", "#.#", "#.#", "#.#", "###"},
	'1':   {".#.", "##.", ".#.", ".#.", ".#.", ".#.", "###"},
	'2':   {"##.", "..#", "..#", ".#.", "#..", "#..", "###"},
	'3':   {"##.", "..#", "..#", ".#.", "..#", "..#", "##."},
	'4':   {"#.#", "#.#", "#.#", "###", "..#", "..#", "..#"},
	'5':   {"###", "#..", "#..", "##.", "..#", "..#", "##."},
	'6':   {".##", "#..", "#..", "##.", "#.#", "#.#", ".#."},
	'7':   {"###", "..#", "..#", ".#.", ".#.", ".#.", ".#."},
	'8':   {".#.", "#.#", "#.#", ".#.", "#.#", "#.#", ".#."},
	'9':   {".#.", "#.#", "#.#", ".##", "..#", "..#", "##."},
	'!':   {"#", "#", "#", "#", "#", ".", "#"},
	'-':   {"...", "...", "...", "###", "...", "...", "..."},
	'*':   {"...", "...", "#.#", ".#.", "#.#", "...", "..."},
	'.':   {".", ".", ".", ".", ".", ".", "#"},
	',':   {"..", "..", "..", "..", "..", ".#", "#."},
	':':   {".", ".", "#", ".", "#", ".", "."},
	';':   {"..", "..", ".#", "..", "..", ".#", "#."},
	'?':   {"##.", "..#", "..#", ".#.", ".#.", "...", ".#."},
	'\'':  {"#", "#", ".", ".", ".", ".", "."},
	'"':   {"#.#", "#.#", "...", "...", "...", "...", "..."},
	'+':   {"...", "...", ".#.", "###", ".#.", "...", "..."},
	'=':   {"...", "...", "###", "...", "###", "...", "..."},
	'/':   {"..#", "..#", "..#", ".#.", "#..", "#..", "#.."},
	'%':   {"#.#", "..#", "..#", ".#.", "#..", "#..", "#.#"},
	'&':   {".#..", "#.#.", "#.#.", ".#..", "#.##", "#.#.", ".#.#"},
	'(':   {".#", "#.", "#.", "#.", "#.", "#.", ".#"},
	')':   {"#.", ".#", ".#", ".#", ".#", ".#", "#."},
	coeur: {".....", ".#.#.", "#####", "#####", ".###.", "..#..", "....."},
	' ':   {"..", "..", "..", "..", "..", "..", ".."},
}

const coeur = 3 // ♥ : sa place dans les anciens jeux de caractères du PC

// sansAccents ramène les lettres d'Europe et les signes courants à ce que la police sait dessiner.
var sansAccents = func() *strings.Replacer {
	var l []string
	for _, x := range [][2]string{
		{"A", "àáâãäåāăąÀÁÂÃÄÅĀĂĄ"},
		{"AE", "æÆ"},
		{"C", "çćčÇĆČ"},
		{"D", "ďđðĎĐÐ"},
		{"E", "èéêëēėęěÈÉÊËĒĖĘĚ"},
		{"G", "ğĞ"},
		{"I", "ìíîïīįıÌÍÎÏĪĮİ"},
		{"L", "łľĺŁĽĹ"},
		{"N", "ñńňÑŃŇ"},
		{"O", "òóôõöøőōÒÓÔÕÖØŐŌ"},
		{"OE", "œŒ"},
		{"R", "řŕŘŔ"},
		{"S", "śšşșŚŠŞȘ"},
		{"SS", "ßẞ"},
		{"T", "ťţțŤŢȚ"},
		{"TH", "þÞ"},
		{"U", "ùúûüūůűųÙÚÛÜŪŮŰŲ"},
		{"Y", "ýÿÝŸ"},
		{"Z", "źżžŹŻŽ"},
		{"'", "’‘ʼ`´"},
		{"\"", "«»“”„"},
		{"-", "–—‑"},
		{"...", "…"},
		{string(rune(coeur)), "♥❤"},
		{"", "¡¿\ufe0f"},
	} {
		for _, r := range x[1] {
			l = append(l, string(r), x[0])
		}
	}
	return strings.NewReplacer(l...)
}()

func texteNormalise(s string) string {
	if strings.TrimSpace(s) == "" {
		s = "JOYEUX NOEL"
	}
	s = strings.ToUpper(sansAccents.Replace(s))
	var b strings.Builder
	for _, r := range s {
		if r < 128 {
			if _, ok := police[byte(r)]; ok {
				b.WriteByte(byte(r))
				continue
			}
		}
		b.WriteByte(' ')
	}
	return b.String()
}

// tailleTexte double les lettres seulement si plusieurs tiennent encore dans la largeur.
func tailleTexte(C, R int) int {
	if R >= 20 && C >= 48 {
		return 2
	}
	return 1
}

// largeurTexte compte les fils nécessaires, avec un fil éteint après chaque lettre.
func largeurTexte(txt string) int {
	n := 0
	for i := range len(txt) {
		n += len(police[txt[i]][0]) + 1
	}
	return n
}

// lettre dit si le texte allume le point (x, y), et donne le rang de la lettre.
func lettre(txt string, x, y int) (int, bool) {
	for i := range len(txt) {
		l := police[txt[i]][y]
		if x < len(l) {
			return i, x >= 0 && l[x] == '#'
		}
		x -= len(l) + 1
	}
	return 0, false
}

const vitesseTexte = 4.5 // fils par seconde : le temps de lire

func neigeLegere(p []px, leds []led, t, T float64, st *state, nb int, k float64) {
	rh, ra := st.visible(0.035, 0.03)
	for f := 0; f < nb; f++ {
		chutes := 1 + int(math.Floor(hasard(f, 101)*3))
		ph := t/T*float64(chutes) + hasard(f, 102)
		u := fract(ph)
		ap := hasard(f, 103+int(math.Floor(ph))%chutes) + 0.02*math.Sin(2*math.Pi*u*2+float64(f))
		halo(p, leds, false, 1.08-u*1.16, ap, rh, ra, blancNeige, k)
	}
}

func cielEtoile(p []px, leds []led, t, T, densite float64) {
	for i, l := range leds {
		ajoute(&p[i], nuit, 0.8)
		if hasard(l.i, 110) < densite {
			f := float64(3 + int(hasard(l.i, 111)*7))
			ajoute(&p[i], px{20, 20, 40, 120}, 0.25+0.25*math.Sin(2*math.Pi*f*t/T+7*hasard(l.i, 112)))
		}
	}
}

func fxTexte(leds []led, enr bool, t, T float64, st *state) []px {
	txt := texteNormalise(st.texte)
	s := tailleTexte(st.C, st.R)
	trajet := float64(largeurTexte(txt)*s + st.C)
	passages := math.Max(1, math.Floor(T*vitesseTexte*float64(s)/trajet+0.01))
	y0 := (st.R - 7*s) / 2
	decal := fract(t/T*passages)*trajet - float64(st.C)
	p := vide(len(leds), px{})
	cielEtoile(p, leds, t, T, 0.05)
	neigeLegere(p, leds, t, T, st, 14, 0.6)
	for i, l := range leds {
		Y := l.r - y0
		if Y < -1 || Y > 7*s {
			continue
		}
		p[i] = mul(nuit, 0.4) // pas de neige derrière les lettres
		X := int(math.Floor(float64(l.c) + decal))
		if X < 0 || Y < 0 || Y >= 7*s {
			continue
		}
		if k, ok := lettre(txt, X/s, Y/s); ok {
			p[i] = [2]px{{255, 25, 0, 0}, {255, 150, 20, 50}}[k%2] // une couleur sur deux : les lettres se détachent
		}
	}
	return p
}

func fxFlocon(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	cielEtoile(p, leds, t, T, 0.12)
	taille := 0.47 * doux(t/(0.25*T)) * (1 - doux((t-0.85*T)/(0.15*T)))
	rot := 2 * math.Pi * (t / T) / 6 // un sixième de tour : la boucle se raccorde
	for i, l := range leds {
		X, Y := (l.a-0.5)*st.kx, (l.h-0.5)*st.ky
		r := math.Sqrt(X*X + Y*Y)
		sec := math.Mod(math.Atan2(Y, X)-rot, math.Pi/3)
		if sec < 0 {
			sec += math.Pi / 3
		}
		dev := math.Min(sec, math.Pi/3-sec)
		xb, pp := r*math.Cos(dev), r*math.Sin(dev)
		b := 0.0
		if taille > 0.02 && xb < taille {
			b = math.Max(b, gauss(pp/0.045))
			for k, pos := range []float64{0.4, 0.68} {
				dx := xb - pos*taille
				u, v := dx*0.5+pp*0.866, -dx*0.866+pp*0.5
				if u > 0 && u < (0.3-0.1*float64(k))*taille {
					b = math.Max(b, gauss(v/0.04))
				}
			}
		}
		b = math.Max(b, gauss(r/math.Max(0.01, 0.1*taille/0.47)))
		ajoute(&p[i], px{40, 100, 220, 200}, b)
		if b > 0.3 && hasard(l.i, int(math.Floor(t*8))) < 0.08 {
			ajoute(&p[i], dore, 1)
		}
	}
	return p
}

func gauss(x float64) float64 { return math.Exp(-x * x) }

// Un renne suffit sur un rideau ordinaire : l'attelage entier demande 40 fils.
var petitTraineau = []string{
	"..a.a..........",
	"...a.......w...",
	"nbb.......www..",
	".bbbbb---sssss.",
	".bbbb....ssssss",
	".b..b...ggggggg",
}
var grandTraineau = []string{
	".a..a.......a..a.................",
	"..aa.........aa..............w...",
	"nbb.........nbb.............www..",
	".bbbbbbb-----bbbbbbb----.ssssssss",
	".bbbbbbb.....bbbbbbb....sssssssss",
	".b.b..b.b....b.b..b.b...ssssssss.",
	"........................gggggggggg",
}
var coulTraineau = map[byte]px{'a': {110, 55, 15, 0}, 'b': {140, 70, 20, 0}, 'n': {255, 0, 0, 0}, '-': {255, 140, 15, 40},
	's': {255, 0, 15, 0}, 'w': {60, 60, 60, 255}, 'g': {255, 150, 20, 60}}

func fxTraineau(leds []led, enr bool, t, T float64, st *state) []px {
	sprite := petitTraineau
	if st.C >= 40 {
		sprite = grandTraineau
	}
	C, R, W := float64(st.C), float64(st.R), float64(len(sprite[len(sprite)-1]))
	p := vide(len(leds), px{})
	cielEtoile(p, leds, t, T, 0.12)
	const passages = 2.0
	u := fract(t / T * passages)
	x0 := C - u*(C+W+2)
	y0 := int(math.Round(R*0.3 + (R*0.15)*math.Sin(2*math.Pi*u) + 1.2*math.Sin(2*math.Pi*u*6)))
	rh, ra := st.visible(0.03, 0.03)
	for d := 0; d < 90; d++ {
		ue := float64(d) / 90
		age := (u - ue) * T / passages
		if age < 0 || age > 2.5 {
			continue
		}
		xe := C - ue*(C+W+2) + W - 1
		ye := math.Round(R*0.3+(R*0.15)*math.Sin(2*math.Pi*ue)) + 4
		ap := 0.5
		if C > 1 {
			ap = (xe + 2*hasard(d, 120) - 1) / (C - 1)
		}
		hp := 1 - ye/math.Max(1, R-1) - 0.12*age
		col := dore
		if hasard(d, 121) < 0.3 {
			col = blancChaud
		}
		halo(p, leds, false, hp, ap, rh, ra, col, 1.4*math.Exp(-age)*(0.6+0.4*math.Sin(age*13+float64(d))))
	}
	for i, l := range leds {
		sx, sy := int(math.Floor(float64(l.c)-x0)), l.r-y0
		if sy < 0 || sy >= len(sprite) || sx < 0 || sx >= len(sprite[sy]) {
			continue
		}
		ch := sprite[sy][sx]
		if ch == '.' {
			continue
		}
		p[i] = coulTraineau[ch]
		if ch == 'n' {
			p[i] = mul(p[i], 0.6+0.4*math.Sin(t*9))
		}
	}
	return p
}

var boules = [5]px{{255, 0, 0, 0}, {255, 140, 0, 40}, {30, 60, 255, 0}, {60, 60, 60, 255}, {200, 0, 150, 0}}

func fxDessin(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	cielEtoile(p, leds, t, T, 0.06)
	neigeLegere(p, leds, t, T, st, 10, 0.45)
	pousse := doux(t / (0.15 * T))
	guirl := doux((t - 0.15*T) / (0.15 * T))
	fin := 1 - doux((t-0.9*T)/(0.1*T))
	large := st.kx / st.ky // largeur du rideau, en hauteurs
	pied := math.Min(0.42, 0.46*large)
	for i, l := range leds {
		X, Y := (l.a-0.5)*large, l.h
		if Y < 0.05 {
			ajoute(&p[i], blancNeige, 0.6*fin)
		}
		if math.Abs(X) < 0.06 && Y >= 0.05 && Y < 0.13 {
			ajoute(&p[i], px{120, 35, 0, 0}, fin*doux(pousse*5))
		}
		hRel := (Y - 0.13) / 0.75
		if hRel < 0 || hRel > 1 || hRel > pousse {
			continue
		}
		etage := fract(hRel * 3)
		demi := pied*(1-hRel)*(0.75+0.25*(1-etage)) + 0.02
		if math.Abs(X) > demi {
			continue
		}
		vert := px{0, 110, 12, 0}
		ajoute(&p[i], vert, fin*(0.7+0.3*math.Sin(2*math.Pi*(2*t/T)+Y*9)))
		g := fract(hRel*3 + 0.35 + 0.5*X/math.Max(0.05, demi)*0.3)
		if math.Abs(g-0.5) < 0.09 && hRel < guirl {
			p[i] = vert
			ajoute(&p[i], dore, fin*(0.75+0.25*math.Sin(2*math.Pi*(6*t/T)-X*20)))
		}
		if hasard(l.i, 95) < 0.16 && t > 0.3*T {
			f := float64(2 + int(hasard(l.i, 96)*5))
			on := 0.55 + 0.45*math.Sin(2*math.Pi*f*t/T+6*hasard(l.i, 97))
			p[i] = mul(boules[int(hasard(l.i, 98)*5)], on*fin)
		}
	}
	if te := t - 0.33*T; te > 0 {
		k := (1.6*math.Exp(-te/0.3) + 0.8 + 0.2*math.Sin(t*4)) * fin
		halo(p, leds, false, 0.92, 0.5, 0.035, 0.04/large, blancChaud, k*1.4)
		halo(p, leds, false, 0.92, 0.5, 0.06, 0.07/large, px{255, 170, 0, 60}, k*0.9)
	}
	return p
}

func fxEtoiles(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	cielEtoile(p, leds, t, T, 0.18)
	const dx, dy = -0.78, -0.62
	for e := 0; e < 5; e++ {
		ph := t/T*float64(1+int(hasard(e, 130)*2)) + hasard(e, 131)
		u := fract(ph)
		if u > 0.22 {
			continue
		}
		q := u / 0.22
		tx := 0.55 + 0.6*hasard(e, 132+int(math.Floor(ph))%3) + dx*1.4*q/st.kx
		ty := 1.05 + dy*1.4*q/st.ky
		for i, l := range leds {
			vx, vy := (l.a-tx)*st.kx, (l.h-ty)*st.ky
			long := -(vx*dx + vy*dy)
			perp := math.Abs(vx*dy - vy*dx)
			if long < -0.06 || long > 0.4 {
				continue
			}
			b := math.Pow(math.Max(0, 1-long/0.4), 1.3)
			if long < 0 {
				b = gauss(long / 0.04)
			}
			col := px{120, 90, 40, 220}
			if long < 0.05 {
				col = px{120, 120, 120, 255}
			}
			ajoute(&p[i], col, 1.6*b*gauss(perp/0.035)*(1-doux((q-0.8)/0.2)))
		}
	}
	return p
}

func fxCascade(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	for i, l := range leds {
		c, nb := l.c, 1
		if hasard(c, 79) < 0.35 {
			nb = 2
		}
		for d := 0; d < nb; d++ {
			u := fract(t/T*float64(1+int(hasard(c, 80+d)*2)) + hasard(c, 82+d))
			dh := l.h - (1.15 - u*1.4)
			b := gauss(dh / 0.03)
			if dh >= 0 {
				b = math.Exp(-dh / 0.18)
			}
			ajoute(&p[i], melange(blancChaud, dore, math.Max(0, dh)/0.06), b)
		}
		ajoute(&p[i], px{30, 15, 0, 0}, math.Exp(-l.h/0.08)*(0.7+0.3*math.Sin(2*math.Pi*(3*l.a+2*t/T))))
	}
	return p
}

func fxGlacons(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{0, 3, 18, 0})
	for i, l := range leds {
		c := l.c
		if l.h > 0.93 {
			ajoute(&p[i], px{30, 50, 120, 200}, 0.9)
		}
		u := fract(t/T*float64(2+int(hasard(c, 140)*3)) + hasard(c, 141))
		if u < 0.5 {
			dh := l.h - (0.95 - (u/0.5)*(0.25+0.5*hasard(c, 142)))
			if dh >= 0 && l.h < 0.95 {
				ajoute(&p[i], px{10, 60, 255, 60}, math.Exp(-dh/0.1))
			}
			ajoute(&p[i], px{40, 70, 160, 255}, gauss(dh/0.03))
		}
		if hasard(l.i, int(math.Floor(t*5))) < 0.015 {
			ajoute(&p[i], px{80, 80, 80, 255}, 1)
		}
	}
	return p
}

func fxSucre(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	for i, l := range leds {
		phase := 2.5*(l.a*st.kx+l.h*st.ky) - 2*t/T
		k := math.Max(-1, math.Min(1, math.Cos(2*math.Pi*phase)*2.5))
		ajoute(&p[i], px{255, 0, 0, 0}, (1+k)/2*0.9)
		eclat := 0.75
		if hasard(l.i, int(math.Floor(t*6))) < 0.04 {
			eclat = 1
		}
		ajoute(&p[i], px{0, 0, 0, 240}, (1-k)/2*eclat)
		if math.Abs(fract(phase)-0.25) < 0.035 {
			p[i] = px{0, 160, 20, 0}
		}
	}
	return p
}

func fxSpirale(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		X, Y := (l.a-0.5)*st.kx, (l.h-0.5)*st.ky
		r, th := math.Sqrt(X*X+Y*Y), math.Atan2(Y, X)/(2*math.Pi)
		p[i] = hsvp(2*th+2.5*r-2*t/T, 1, 0.5+0.5*math.Cos(2*math.Pi*(2*th+4*r-3*t/T)))
	}
	return p
}

func fxOndes(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{0, 2, 12, 0})
	for s := 0; s < 5; s++ {
		ph := t/T*float64(2+int(hasard(s, 150)*2)) + hasard(s, 151)
		n, age := int(math.Floor(ph)), fract(ph)
		cx, cy := 0.15+0.7*hasard(s, 152+n%3), 0.15+0.7*hasard(s, 155+n%3)
		col := hsvp(hasard(s, 158+n%3)+0.15*age, 1, 1)
		for i, l := range leds {
			X, Y := (l.a-cx)*st.kx, (l.h-cy)*st.ky
			d := math.Sqrt(X*X + Y*Y)
			ajoute(&p[i], col, gauss((d-age*1.1)/0.05)*math.Pow(1-age, 1.2)+gauss(d/0.05)*math.Exp(-age*12))
		}
	}
	return p
}

var palFeu = [6]px{{0, 0, 0, 0}, {70, 0, 0, 0}, {200, 15, 0, 0}, {255, 70, 0, 0}, {255, 150, 5, 20}, {255, 190, 60, 150}}

// fxCheminee : des langues de feu d'un à deux fils de large, plus hautes au milieu, des braises et des étincelles.
func fxCheminee(leds []led, enr bool, t, T float64, st *state) []px {
	C, R, w := float64(st.C), float64(st.R), 2*math.Pi
	type langue struct{ x, haut, large, k, ph float64 }
	langues := make([]langue, max(3, int(math.Round(C*0.5))))
	for f := range langues {
		x := (float64(f)+0.5)/float64(len(langues))*C - 0.5 + hasard(f, 170) - 0.5
		haut := R * (0.2 + 0.42*hasard(f, 171)) * (0.5 + 0.5*math.Sin(math.Pi*math.Max(0, math.Min(1, (x+0.5)/C))))
		haut *= 1 + 0.22*math.Sin(w*(float64(9+int(hasard(f, 172)*7))*t/T+hasard(f, 173))) +
			0.16*math.Sin(w*(float64(20+int(hasard(f, 174)*14))*t/T+hasard(f, 175)))
		langues[f] = langue{x, math.Max(1.5, haut), 0.7 + 0.5*hasard(f, 176), float64(7 + int(hasard(f, 177)*6)), hasard(f, 178)}
	}
	p := make([]px, len(leds))
	for i, l := range leds {
		c, y, v := float64(l.c), float64(st.R-1-l.r), 0.0
		for _, f := range langues {
			z := y / f.haut
			if z >= 1 {
				continue
			}
			x := c - f.x - 0.9*z*math.Sin(w*(f.k*t/T-0.6*z+f.ph)) // la pointe ondule
			v = math.Max(v, math.Pow(1-z, 0.7)*gauss(x/(f.large*(1-0.5*z))))
		}
		v *= 0.85 + 0.15*hasard(l.i, int(math.Floor(t*10)), 179)
		if y < 1 {
			v = math.Max(v, 0.4+0.25*hasard(l.c, int(math.Floor(t*4)), 180))
		}
		v *= 5
		k := int(math.Min(4.999, v))
		p[i] = melange(palFeu[k], palFeu[k+1], v-float64(k))
	}
	for e := range max(3, st.C/3) { // étincelles
		ph := t/T*float64(3+int(hasard(e, 181)*4)) + hasard(e, 182)
		u := fract(ph) / 0.45
		if u >= 1 {
			continue
		}
		x := C * (0.2 + 0.6*hasard(e, int(math.Floor(ph))%3, 183))
		x += math.Sin(u*5 + float64(e))
		y := R * (0.3 + 0.6*u)
		for i, l := range leds {
			if math.Abs(float64(l.c)-x) < 0.5 && math.Abs(float64(st.R-1-l.r)-y) < 0.5 {
				ajoute(&p[i], px{255, 90, 0, 10}, 1-u)
			}
		}
	}
	return p
}

func fxMatrix(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	for i, l := range leds {
		c := l.c
		col := px{0, 255, 40, 0}
		if hasard(c, 160) < 0.2 {
			col = dore
		}
		for d := 0; d < 2; d++ {
			u := fract(t/T*float64(2+int(hasard(c, 161+d)*3)) + hasard(c, 163+d))
			dh := l.h - (1.1 - u*1.5)
			if dh < -0.03 {
				continue
			}
			glyphe := 0.55 + 0.45*hasard(l.i, int(math.Floor(t*8))+d*1000)
			ajoute(&p[i], col, math.Exp(-math.Max(0, dh)/0.14)*glyphe)
			ajoute(&p[i], px{40, 80, 40, 230}, gauss(dh/0.025))
		}
	}
	return p
}
