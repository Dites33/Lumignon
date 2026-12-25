package main

// Compte à rebours : dix secondes, puis un bouquet. Minuit tombe à l'intérieur du film,
// aucune commande n'est donc nécessaire à l'instant exact.

import "math"

const (
	secondesDecompte = 10
	dureeDecompte    = 22 // le bouquet dure plus longtemps que nécessaire, pour couvrir un léger retard
)

// bouquet : un éclair, six gerbes, puis de l'or qui scintille. age = secondes depuis l'heure.
func bouquet(p []px, leds []led, enr, ligne bool, st *state, age float64) {
	fond := math.Min(1, age/3)
	for i, l := range leds {
		ajoute(&p[i], blancChaud, 1.2*math.Exp(-age/0.35))
		ajoute(&p[i], dore, fond*(0.12+0.55*math.Pow(hasard(l.i, int(age*5), 301), 4)))
	}
	rh, ra := st.grain(0.05, 0.04)
	for r := 0; r < 14; r++ {
		u := age - 0.2 - float64(r)*0.75
		if u < 0 || u > 2.4 {
			continue
		}
		c := fete[r%len(fete)]
		x, y, rayon := hasard(r, 302), 0.45+0.4*hasard(r, 303), 0.3*(1-math.Exp(-2*u))
		if ligne {
			for i, l := range leds {
				if d := math.Abs(l.h - x); d < rayon {
					ajoute(&p[i], c, 1.4*math.Exp(-u/0.8)*(0.4+0.6*hasard(l.i, int(age*10), 304)))
				}
			}
			continue
		}
		for q := 0; q < 24; q++ {
			th := 2 * math.Pi * float64(q) / 24
			v := rayon * (0.6 + 0.4*hasard(r, q, 305))
			halo(p, leds, enr, y+v*math.Sin(th)/st.ky-0.05*u*u, x+v*math.Cos(th)/st.kx, rh, ra, c, 1.5*math.Exp(-u/0.8))
		}
	}
}

// montee allume un dixième de plus chaque seconde ; le dernier arrivé bat.
func montee(p []px, leds []led, t float64) {
	n := math.Floor(t) + 1
	for i, l := range leds {
		switch {
		case l.h < (n-1)/secondesDecompte:
			ajoute(&p[i], dore, 0.45)
		case l.h < n/secondesDecompte || n == secondesDecompte:
			ajoute(&p[i], blancChaud, 1-0.7*fract(t))
		}
	}
}

func fxDecompteArbre(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{4, 3, 12, 0})
	if t < secondesDecompte {
		montee(p, leds, t)
	} else {
		bouquet(p, leds, enr, false, st, t-secondesDecompte)
	}
	return p
}

func fxDecompteLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{4, 3, 12, 0})
	if t < secondesDecompte {
		montee(p, leds, t)
	} else {
		bouquet(p, leds, enr, true, st, t-secondesDecompte)
	}
	return p
}

func fxDecompteRideau(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{4, 3, 12, 0})
	if t >= secondesDecompte {
		bouquet(p, leds, enr, false, st, t-secondesDecompte)
		return p
	}
	txt, col := string(rune('0'+secondesDecompte-int(t))), dore
	if t < 1 {
		txt = "10"
	}
	if t >= secondesDecompte-3 {
		col = px{255, 30, 10, 20}
	}
	large := largeurTexte(txt) - 1
	s := max(1, min(st.R/8, st.C/large))
	x0, y0 := (st.C-large*s)/2, (st.R-7*s)/2
	for i, l := range leds {
		x, y := l.c-x0, l.r-y0
		if x < 0 || y < 0 || x >= large*s || y >= 7*s {
			continue
		}
		if _, ok := lettre(txt, x/s, y/s); ok {
			ajoute(&p[i], col, 1.1-0.6*fract(t))
		}
	}
	return p
}
