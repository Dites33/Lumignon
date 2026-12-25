package main

// Effets des guirlandes droites et des rubans : une seule dimension, l.h de 0 à 1.

import "math"

// Teintes de fête, lisibles même sur un ruban sans canal blanc.
var fete = [5]px{{255, 20, 0, 0}, {0, 190, 25, 0}, {255, 140, 10, 30}, {25, 60, 255, 0}, {230, 0, 90, 0}}

// trainee ajoute une tête lumineuse en x suivie d'une traînée (sens = +1 vers la fin).
func trainee(p []px, leds []led, x, sens, longueur float64, tete, queue px, k float64) {
	for i, l := range leds {
		d := (x - l.h) * sens // distance derrière la tête
		if d < -0.03 || d > longueur {
			continue
		}
		if d < 0 {
			ajoute(&p[i], tete, k*gauss(d/0.012))
			continue
		}
		ajoute(&p[i], melange(tete, queue, d/longueur*3), k*math.Pow(1-d/longueur, 2))
	}
}

// Chenillard : groupes de couleurs qui avancent.
func fxChenillard(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		x := fract(float64(l.i)/20 - 4*t/T)
		k := int(x * 4)
		f := fract(x * 4)
		p[i] = mul(fete[k], 0.08+0.92*doux(f/0.2)*(1-doux((f-0.55)/0.25)))
	}
	return p
}

// Météores : têtes blanches, traînées dorées et bleutées.
func fxMeteores(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{3, 4, 16, 4})
	for m := 0; m < 5; m++ {
		u := fract(t/T*float64(2+int(hasard(m, 200)*3)) + hasard(m, 201))
		queue := dore
		if m%2 == 1 {
			queue = px{30, 80, 255, 20}
		}
		trainee(p, leds, u*1.4-0.05, 1, 0.3, px{200, 200, 200, 255}, queue, 1)
	}
	return p
}

// Vague d'or : une houle dorée sur un lit d'ambre.
func fxVagueOr(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		v := 0.5 + 0.3*math.Sin(2*math.Pi*(2*l.h-2*t/T)) + 0.2*math.Sin(2*math.Pi*(5*l.h+t/T))
		p[i] = mul(melange(px{120, 40, 0, 0}, px{255, 170, 50, 80}, v), 0.2+0.8*v*v)
		if hasard(l.i, int(t*6)) < 0.03 {
			ajoute(&p[i], blancChaud, 0.7)
		}
	}
	return p
}

// Sucre d'orge : segments rouges et blancs qui défilent.
func fxSucreLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	// Quatre LED au moins par motif : sur un ruban de dix segments, huit motifs clignoteraient au lieu d'avancer.
	motifs := float64(min(8, max(1, len(leds)/4)))
	for i, l := range leds {
		k := math.Max(-1, math.Min(1, math.Cos(2*math.Pi*(motifs*l.h-4*t/T))*3))
		ajoute(&p[i], px{255, 0, 0, 0}, (1+k)/2)
		ajoute(&p[i], px{0, 0, 0, 240}, (1-k)/2)
	}
	return p
}

// Rencontre : deux comètes se percutent et éclatent en étincelles.
func fxRencontre(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{6, 2, 12, 0})
	const chocs = 3
	c := int(t / T * chocs)
	u := fract(t / T * chocs)
	centre := 0.35 + 0.3*hasard(c, 210)
	colA, colB := fete[(2*c)%5], fete[(2*c+3)%5]
	if u < 0.4 {
		k := math.Pow(u/0.4, 1.6)
		trainee(p, leds, k*centre, 1, 0.25, px{255, 255, 255, 255}, colA, 1)
		trainee(p, leds, 1-k*(1-centre), -1, 0.25, px{255, 255, 255, 255}, colB, 1)
		return p
	}
	age := (u - 0.4) * T / chocs
	for i, l := range leds {
		d := math.Abs(l.h - centre)
		ajoute(&p[i], px{255, 255, 255, 255}, 1.5*math.Exp(-age/0.12)*gauss(d/0.08))
		if d < 0.6*(1-math.Exp(-age*1.5)) {
			col := melange(colA, colB, hasard(l.i, 211))
			eclat := 0.35 + 0.65*hasard(l.i, int(t*12), 212)
			ajoute(&p[i], col, 1.3*math.Exp(-age/1.0)*eclat)
		}
	}
	return p
}

// Scintillement : des lucioles de toutes les couleurs s'allument et s'éteignent.
func fxScintille(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		u := fract(t/T*float64(2+int(hasard(l.i, 220)*4)) + hasard(l.i, 221))
		b := 0.06 + 0.94*math.Pow(math.Sin(math.Pi*u), 6)
		p[i] = mul(fete[int(hasard(l.i, 222)*5)], b)
	}
	return p
}

// Flocons : fond bleu nuit, éclats blancs qui dérivent.
func fxFloconsLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{4, 16, 60, 0})
	for f := 0; f < 14; f++ {
		x := fract(hasard(f, 230)+t/T*float64(1+f%2))*1.1 - 0.05
		b := 0.5 + 0.5*math.Sin(2*math.Pi*float64(3+f%4)*t/T+float64(f))
		for i, l := range leds {
			ajoute(&p[i], blancNeige, b*gauss((l.h-x)/0.018))
		}
	}
	return p
}

// Aurore : voiles verts, turquoise et violets.
func fxAuroreLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		c := 0.5 + 0.5*math.Sin(2*math.Pi*(1.5*l.h+t/T))
		col := melange(px{0, 230, 80, 0}, px{0, 170, 190, 0}, c*2)
		if c > 0.5 {
			col = melange(px{0, 170, 190, 0}, px{150, 0, 255, 0}, c*2-1)
		}
		p[i] = mul(col, 0.15+0.85*math.Pow(0.5+0.5*math.Sin(2*math.Pi*(3*l.h-2*t/T)+2*math.Sin(2*math.Pi*t/T)), 1.5))
	}
	return p
}

// Respiration : rouge, or puis vert, tout en douceur.
func fxRespiration(leds []led, enr bool, t, T float64, st *state) []px {
	pal := [3]px{{255, 15, 0, 0}, {255, 150, 30, 60}, {0, 180, 30, 0}}
	k := int(t / T * 3)
	b := 0.1 + 0.9*math.Pow(math.Sin(math.Pi*fract(t/T*3)), 2)
	return vide(len(leds), mul(pal[k%3], b))
}

// Arc-en-ciel qui défile.
func fxArcLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		p[i] = hsvp(1.5*l.h-2*t/T, 1, 0.95)
	}
	return p
}

// Glace : bleu et blanc froid des premières LED, avec éclats.
func fxGlace(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		col := px{0, 40, 255, 0}
		if l.i%2 == 0 {
			col = px{50, 90, 160, 170}
		}
		p[i] = mul(col, 0.35+0.45*(0.5+0.5*math.Sin(2*math.Pi*(2*t/T)+math.Pi*float64(l.i%2))))
		if hasard(l.i, int(t*8), 240) < 0.012 {
			ajoute(&p[i], px{255, 255, 255, 255}, 1)
		}
	}
	return p
}

// Confettis : bouffées de couleurs au hasard.
func fxConfettisLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{4, 0, 8, 0})
	for c := 0; c < 24; c++ {
		ph := t/T*float64(3+c%4) + hasard(c, 250)
		u, n := fract(ph), int(math.Floor(ph))%(3+c%4)
		x := hasard(c, 251+n)
		for i, l := range leds {
			ajoute(&p[i], hsvp(hasard(c, 270+n), 1, 1), 1.4*math.Exp(-u*4)*gauss((l.h-x)/0.02))
		}
	}
	return p
}
