package main

// Fêtes, saisons et grands spectacles, dessinés sur la grille d'un rideau.
// l.x et l.y sont les écarts réels au centre ; le plus petit côté du rideau vaut 1.

import "math"

// bord adoucit un contour de la largeur d'une LED : v < 0 dedans, > 0 dehors.
func bord(st *state, v float64) float64 {
	return 1 - doux(0.5+v*0.6*math.Min(float64(st.C-1)/st.kx, float64(st.R-1)/st.ky))
}

func ellipse(x, y, rx, ry float64) float64 { return (math.Hypot(x/rx, y/ry) - 1) * math.Min(rx, ry) }

func boite(x, y, rx, ry float64) float64 { return math.Max(math.Abs(x)-rx, math.Abs(y)-ry) }

// coeurCreuse : un cœur au creux bien marqué, car sur vingt fils celui du sapin ressemblerait à un écu.
func coeurCreuse(x, y float64) float64 {
	y = 1.1*(y+0.2) - 0.8*math.Sqrt(math.Abs(x)) + 0.65*math.Max(0, 1-math.Abs(x)/0.4)*doux((y+0.1)/0.4)
	return 1 - doux(0.5+2.4*(math.Hypot(x, y)-1))
}

func fxCoeur(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	b := battement(t)
	taille := 0.37 * (0.92 + 0.13*b)
	for i, l := range leds {
		p[i] = px{22, 0, 14, 0}
		for n := 0; n < 2; n++ { // à chaque battement, un contour s'échappe
			age := fract(t-0.14) + float64(n)
			r := taille + 0.42*age
			c := coeurCreuse(l.x/r, l.y/r) - coeurCreuse(l.x/(r-0.09), l.y/(r-0.09))
			ajoute(&p[i], px{255, 20, 110, 0}, 0.55*math.Max(0, c)*math.Pow(1-age/2, 1.5))
		}
		k := coeurCreuse(l.x/taille, l.y/taille)
		eclat := 0.72 + 0.28*b
		p[i] = melange(p[i], mul(px{255, 0, 22, 0}, eclat), k)
		ajoute(&p[i], px{255, 110, 120, 110}, 0.55*eclat*gauss((l.x+0.17)/0.07)*gauss((l.y-0.14)/0.07)) // reflet
	}
	return p
}

func fxCitrouille(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := vide(len(leds), px{}), t/T
	flamme := 0.8 + 0.12*math.Sin(tau*31*u) + 0.08*math.Sin(tau*53*u+1)
	cligne := 1 - 0.85*plateau(u, 0.6, 0.615, 0.64, 0.655) // un clin d'œil par boucle
	ouvre := 0.85 + 0.15*math.Sin(tau*4*u)
	for i, l := range leds {
		p[i] = mul(px{75, 0, 150, 0}, 0.1+0.3*nuance(0.8*l.x, 1.2*l.y, u))
		x, y := l.x, l.y+0.05
		corps := bord(st, ellipse(x, y, 0.46, 0.38))
		cotes := 0.62 + 0.38*math.Abs(math.Cos(6.2*x/math.Max(0.35, math.Sqrt(math.Max(0, 1-y*y/0.16)))))
		p[i] = melange(p[i], mul(px{255, 58, 0, 0}, 0.3*cotes), corps)
		p[i] = melange(p[i], px{10, 130, 0, 0}, bord(st, boite(x-0.02-0.12*(y-0.4), y-0.43, 0.045, 0.07)))
		// Visage : deux yeux en triangle, un nez, un sourire à dents.
		visage := 0.0
		for c := -1.0; c <= 1; c += 2 {
			f := 1.0
			if c > 0 {
				f = cligne
			}
			ex, ey := x-0.19*c, y-0.1
			visage = math.Max(visage, bord(st, math.Max(-ey-0.07*f, math.Max(math.Abs(ex)-0.11, 1.1*math.Abs(ex)+0.75*ey/f-0.075))))
		}
		visage = math.Max(visage, 0.9*bord(st, math.Max(-(y+0.045)-0.035, 1.2*math.Abs(x)+(y+0.045)-0.035)))
		haut, bas := -0.18+0.45*x*x, -0.18-0.13*ouvre+0.95*x*x
		dents := 0.0
		if d := math.Abs(math.Abs(x) - 0.13); d < 0.036 && y > (haut+bas)/2 {
			dents = 1
		}
		visage = math.Max(visage, bord(st, math.Max(y-haut, math.Max(bas-y, math.Abs(x)-0.33)))*(1-dents))
		p[i] = melange(p[i], mul(px{255, 170, 10, 95}, flamme), visage)
	}
	for c := 0; c < 2; c++ { // deux chauves-souris traversent le haut
		x := (1.4*fract(2*u+0.5*float64(c)) - 0.7) * st.kx
		y := 0.41*st.ky + 0.03*math.Sin(tau*(6*u)+float64(c))
		aile := math.Sin(tau * (24*u + 0.3*float64(c)))
		for i, l := range leds {
			dx, dy := l.x-x, l.y-y
			v := math.Max(math.Abs(dx)-0.15, math.Abs(dy-0.75*aile*math.Abs(dx))-0.03)
			p[i] = melange(p[i], px{150, 40, 255, 20}, bord(st, v))
		}
	}
	return p
}

func fxDrapeau(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		pli := math.Sin(tau*(1.3*l.a+0.25*l.h-3*u)) * (0.35 + 0.65*l.a) // le vent forcit loin de la hampe
		k := min(2, int(3*l.a+0.0001))
		p[i] = mul(tricolore[k], 0.62+0.38*pli)
		ajoute(&p[i], px{60, 60, 60, 120}, 0.35*math.Pow(math.Max(0, pli), 8))
	}
	return p
}

func fxFleurs(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	fin := 1 - doux((u-0.88)/0.12)
	nb := max(2, int(math.Round(math.Min(2.6*st.kx, float64(st.C)/5))))
	for i, l := range leds {
		p[i] = mul(melange(px{70, 10, 60, 0}, px{0, 30, 90, 0}, l.h), 0.3)
		if l.h < 0.09 {
			p[i] = px{8, 90, 0, 0}
		}
		for f := 0; f < nb; f++ {
			pousse := doux((u - 0.01 - 0.06*float64((f*2)%nb)) / 0.25)
			eclos := doux((u - 0.25 - 0.06*float64((f*2)%nb)) / 0.16)
			haut := (0.5 + 0.2*hasard(f, 410)) * st.ky
			vent := 0.16 * math.Sin(tau*(3*u+0.2*float64(f)))
			fil := math.Round((float64(f) + 0.5) / float64(nb) * float64(st.C-1)) // la tige suit un fil
			fx := (fil/float64(max(1, st.C-1)) - 0.5) * st.kx
			y := l.y + 0.5*st.ky // depuis le sol
			x := l.x - fx - vent*y*y
			tige := pousse * haut
			if y < tige {
				p[i] = melange(p[i], px{10, 150, 0, 0}, fin*bord(st, math.Abs(x)-0.02))
				if g := math.Abs(y - 0.45*tige - 0.6*math.Abs(x)); math.Abs(x) < 0.12*pousse {
					p[i] = melange(p[i], px{20, 190, 5, 0}, fin*bord(st, g-0.025))
				}
			}
			r := math.Min(math.Max(0.165, 1.9*st.kx/float64(max(1, st.C-1))), 0.42*st.kx/float64(nb)) * eclos
			if r < 0.02 {
				continue
			}
			dx, dy := x, y-tige
			d, th := math.Hypot(dx, dy), math.Atan2(dy, dx)
			petales := r * (0.72 + 0.28*math.Cos(5*th+tau*u))
			p[i] = melange(p[i], pastels[f%5], fin*bord(st, d-petales))
			p[i] = melange(p[i], px{255, 160, 0, 60}, fin*bord(st, d-0.32*r))
		}
	}
	return p
}

func fxFeuilles(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	tas := 0.16 * doux(u/0.75) * (1 - doux((u-0.86)/0.14)) // le tas grossit, puis le vent l'emporte
	for i, l := range leds {
		p[i] = mul(melange(px{120, 25, 0, 0}, px{60, 0, 40, 0}, l.h), 0.16+0.1*onde(0.7*l.x-l.y+2*u))
		if l.h < tas+0.03*math.Sin(9*l.a) {
			p[i] = mul(feuillage[int(hasard(l.i, 420)*4)], 0.6+0.3*hasard(l.i, 421))
		}
	}
	for f := 0; f < 9; f++ {
		x := fract(float64(1+f%2)*u + hasard(f, 422))
		y := (0.6 - 1.2*x) * st.ky
		cx := (hasard(f, 423)-0.5)*st.kx + 0.13*math.Sin(tau*(2*x+hasard(f, 424)))
		angle := 1.1*math.Cos(tau*(2*x+hasard(f, 424))) + 0.6
		c, s := math.Cos(angle), math.Sin(angle)
		for i, l := range leds {
			dx, dy := l.x-cx, l.y-y
			v := ellipse(dx*c+dy*s, dy*c-dx*s, 0.095, 0.05)
			p[i] = melange(p[i], feuillage[f%3], bord(st, v))
		}
	}
	return p
}

func fxGateau(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i := range leds {
		p[i] = px{10, 4, 40, 0}
	}
	pas := st.kx / float64(max(1, st.C-1)) // écart entre deux fils : les bougies tombent pile sur un fil
	milieu, entre := 0.0, math.Max(2, math.Round(0.23/pas))*pas
	if st.C%2 == 0 {
		milieu = pas / 2
	}
	rh, ra := st.visible(0.02, 0.02)
	for c := 0; c < 22; c++ { // confettis derrière le gâteau
		x := fract(float64(2+c%2)*u + hasard(c, 430))
		halo(p, leds, false, 1.05-1.1*x, hasard(c, 431)+0.02*math.Sin(tau*3*x), rh, ra, ballons[c%6], 0.75)
	}
	for i, l := range leds {
		x, y := l.x-milieu, l.y+0.44 // le bas du gâteau est à zéro
		etage := func(cx, cy, rx, ry float64, col, glace px) {
			p[i] = melange(p[i], col, bord(st, boite(x-cx, y-cy, rx, ry)))
			p[i] = melange(p[i], glace, bord(st, math.Max(math.Abs(x-cx)-rx, math.Max(y-cy-ry, cy+ry-0.045+0.035*math.Sin(26*x)-y)))) // le glaçage coule
		}
		etage(0, 0.13, 0.46, 0.13, px{255, 28, 85, 0}, px{100, 90, 80, 200})
		etage(0, 0.35, 0.33, 0.09, px{150, 45, 0, 0}, px{255, 90, 150, 60})
		if math.Abs(y-0.1) < 0.035 { // perles de sucre
			p[i] = mul(ballons[(int(math.Floor(12*(l.a+1)))+int(8*u*3))%6], 0.9)
			if math.Abs(x) > 0.46 {
				p[i] = px{10, 4, 40, 0}
			}
		}
		for b := -1; b <= 1; b++ {
			bx := entre * float64(b)
			if math.Abs(x-bx) > 0.8*pas {
				continue
			}
			fil := gauss((x - bx) / (0.45 * pas))
			p[i] = melange(p[i], px{20, 110, 255, 20}, fil*bord(st, math.Abs(y-0.51)-0.075))
			vie := 0.85 + 0.15*math.Sin(tau*(19+float64(b))*u)
			dy := y - 0.65
			ajoute(&p[i], px{255, 75, 0, 0}, 0.5*vie*math.Exp(-((x-bx)*(x-bx)+dy*dy)/0.012))
			p[i] = melange(p[i], mul(px{255, 170, 20, 130}, vie), fil*bord(st, math.Abs(dy-0.01)-0.065*vie))
		}
	}
	return p
}

func fxCoucher(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	const mer = 0.36                                                        // hauteur de l'horizon
	jour := 1 - doux((u-0.3)/0.35)*(1-doux((u-0.9)/0.1))                    // 1 : plein couchant, 0 : nuit
	soleil := (0.92-0.8*doux(u/0.62))*st.ky - 0.5*st.ky                     // il descend jusque sous l'horizon
	leve := (0.05 + 0.75*doux((u-0.55)/0.3) + 0.6*doux((u-0.88)/0.12)) - .5 // la lune monte, puis sort
	horizon := (mer - 0.5) * st.ky
	for i, l := range leds {
		if l.h >= mer {
			y := (l.h - mer) / (1 - mer)
			ciel := melange(px{255, 75, 0, 5}, px{120, 0, 90, 0}, y*1.4)
			ciel = melange(ciel, px{15, 10, 110, 0}, y*1.6-0.7)
			p[i] = melange(melange(px{12, 6, 60, 0}, px{2, 3, 28, 0}, y), mul(ciel, 0.75), jour)
			if hasard(l.i, 440) < 0.08 && math.Abs(l.x-0.22) > 0.16 {
				ajoute(&p[i], px{50, 50, 80, 200}, (1-jour)*(0.35+0.5*onde(float64(4+l.i%5)*u+hasard(l.i, 441))))
			}
			d := math.Hypot(l.x, l.y-soleil)
			vue := doux((u - 0.0) / 0.06)
			ajoute(&p[i], px{255, 80, 0, 0}, 0.5*vue*jour*gauss(d/0.3))
			p[i] = melange(p[i], melange(px{255, 150, 20, 110}, px{255, 60, 0, 10}, u/0.5), vue*bord(st, d-0.17))
			dl := math.Hypot(l.x-0.22, l.y-leve*st.ky)
			p[i] = melange(p[i], px{90, 100, 120, 220}, (1-jour)*bord(st, dl-0.09))
		} else {
			y := (mer - l.h) / mer
			houle := onde(2.5*l.y*(1.5-0.5*y)*4 + 0.6*l.x - 4*u)
			p[i] = melange(mul(px{0, 16, 70, 0}, 0.5+0.5*houle), mul(melange(px{170, 30, 30, 0}, px{25, 10, 110, 0}, y*1.3), 0.35+0.4*houle), jour)
			large := 0.09 + 0.2*y
			reflet := gauss(l.x/large) * math.Pow(onde(7*l.y+3*u+0.4*math.Sin(9*l.x)), 1.5)
			ajoute(&p[i], px{255, 100, 5, 40}, jour*0.95*reflet*(1-doux((horizon-0.25-soleil)/0.2)))
			ajoute(&p[i], px{60, 80, 120, 170}, (1-jour)*doux((leve+0.5-mer+0.05)/0.12)*0.55*gauss((l.x-0.22)/large)*onde(7*l.y+3*u))
		}
	}
	return p
}

// Galaxie : une spirale à deux bras tourne autour d'un cœur doré, traversée d'une étoile filante.
func fxGalaxieRideau(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	pouls := 0.88 + 0.12*math.Sin(tau*4*u)
	const penche = 0.45
	co, si := math.Cos(penche), math.Sin(penche)
	for i, l := range leds {
		x, y := l.x*co+l.y*si, (l.y*co-l.x*si)*1.45 // vue de trois quarts
		r, th := math.Hypot(x, y), math.Atan2(y, x)/tau
		bras := math.Pow(onde(2*th+1.15*math.Log(r+0.06)+2*u), 2.6)
		voile := math.Exp(-r * 1.35)
		col := palette(nebuleuse, 1.1*r-u)
		p[i] = px{2, 2, 16, 0}
		ajoute(&p[i], col, 1.5*voile*bras*(0.7+0.3*nuance(2*x, 2*y, u)))
		ajoute(&p[i], px{255, 130, 190, 90}, 0.55*voile*math.Pow(bras, 4))
		if hasard(l.i, 450) < 0.14 {
			ajoute(&p[i], px{100, 110, 160, 220}, (0.25+0.75*bras)*math.Pow(onde(float64(3+l.i%6)*u+hasard(l.i, 451)), 4))
		}
		ajoute(&p[i], px{255, 150, 50, 90}, 0.8*pouls*math.Exp(-r*r/0.028))
		ajoute(&p[i], px{255, 190, 90, 120}, 1.2*pouls*math.Exp(-r*r/0.006))
	}
	if q := (u - 0.6) / 0.12; q > 0 && q < 1 {
		tx, ty := (0.55-1.15*q)*st.kx, (0.48-0.5*q)*st.ky
		dx, dy := -1.15*st.kx, -0.5*st.ky
		n := math.Hypot(dx, dy)
		dx, dy = dx/n, dy/n
		for i, l := range leds {
			long, perp := -((l.x-tx)*dx + (l.y-ty)*dy), math.Abs((l.x-tx)*dy-(l.y-ty)*dx)
			if long > -0.05 && long < 0.5 {
				ajoute(&p[i], perle, 1.5*math.Pow(1-math.Max(0, long)/0.5, 1.5)*gauss(perp/0.045)*plateau(q, 0, 0.1, 0.85, 1))
			}
		}
	}
	return p
}

// Hyperespace : les étoiles s'étirent, le tunnel s'ouvre, puis le vaisseau ralentit.
func fxHyperespace(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	saut := plateau(u, 0.25, 0.45, 0.75, 0.9)
	avance := 8*u - 5*math.Sin(tau*u)/tau
	rmax := math.Hypot(st.kx, st.ky) / 2
	const rayons = 12
	for i, l := range leds {
		r, th := math.Hypot(l.x, l.y), fract(math.Atan2(l.y, l.x)/tau+1)
		z := math.Log(r + 0.05)
		p[i] = px{1, 1, 12, 0}
		tunnel := onde(3*th+0.9*z-1*avance) * onde(1.6*z-2*avance+0.15*math.Sin(tau*(2*th+u)))
		ajoute(&p[i], palette([]px{{0, 40, 255, 0}, {120, 0, 255, 0}, {0, 150, 230, 0}}, th+0.5*z-2*u), 0.8*saut*tunnel*doux(r/0.3))
		for e := 0; e < rayons; e++ {
			a := (float64(e) + 0.3*hasard(e, 460)) / rayons
			perp := math.Abs(ecart(th, a)) * tau * r
			if perp > 0.15 {
				continue
			}
			x := fract(avance + 0.618*float64(e))
			tete := rmax * 1.15 * math.Pow(x, 1.8)
			q := r - tete
			k := gauss(q / 0.045)
			if q < 0 {
				k = math.Max(k, 0.9*saut*math.Max(0, 1+q/(0.05+0.55*saut*x))*doux(r/0.3))
			}
			ajoute(&p[i], melange(px{100, 100, 130, 230}, px{90, 150, 255, 170}, saut), 1.15*k*gauss(perp/0.04)*doux(x/0.2)*doux((r-0.06)/0.16))
		}
		ajoute(&p[i], px{150, 180, 255, 255}, saut*(0.7+0.2*math.Sin(tau*8*u))*gauss(r/0.07))
	}
	return p
}
