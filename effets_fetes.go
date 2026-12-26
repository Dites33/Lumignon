package main

// Fêtes, saisons et grands spectacles : douze effets par type de guirlande.
// Tous bouclent sans raccord visible : chaque mouvement fait un nombre entier de tours en T secondes.

import "math"

const tau = 2 * math.Pi

func onde(x float64) float64 { return 0.5 + 0.5*math.Sin(tau*x) } // de 0 à 1

// plateau monte de a à b, puis redescend de c à d.
func plateau(x, a, b, c, d float64) float64 { return doux((x-a)/(b-a)) * (1 - doux((x-c)/(d-c))) }

// palette parcourt les couleurs l en boucle, en fondu.
func palette(l []px, x float64) px {
	x = fract(x) * float64(len(l))
	k := int(x)
	return melange(l[k%len(l)], l[(k+1)%len(l)], doux(x-float64(k)))
}

// bandes parcourt les couleurs l en boucle, en aplats séparés par un fondu court.
func bandes(l []px, x float64) px {
	x = fract(x) * float64(len(l))
	k := int(x)
	return melange(l[k%len(l)], l[(k+1)%len(l)], doux((x-float64(k)-0.8)/0.2))
}

// battement : deux coups rapprochés, puis un silence, comme un cœur. x en battements.
func battement(x float64) float64 {
	x = fract(x)
	return math.Min(1, gauss((x-0.14)/0.07)+0.65*gauss((x-0.38)/0.09))
}

// coeurPlein vaut 1 dans le cœur, 0 dehors, avec un bord doux ; x et y en rayons du cœur.
func coeurPlein(x, y float64) float64 {
	y += 0.12
	v := math.Pow(x*x+y*y-1, 3) - x*x*y*y*y
	return 1 - doux(0.5+1.6*v)
}

// nuance : un bruit lisse et sans raccord, de 0 à 1.
func nuance(x, y, u float64) float64 {
	return 0.5 + 0.25*math.Sin(tau*(x+u)+2*math.Sin(tau*(y-u))) + 0.25*math.Sin(tau*(1.7*y+0.6*x-2*u)+1.3)
}

// eclairs : le ciel s'illumine quatre fois par boucle, jamais plus de deux éclats par seconde.
var eclairs = [4]float64{0.12, 0.42, 0.47, 0.8}

func lueurEclair(u, T float64, k int) float64 {
	age := (u - eclairs[k]) * T
	if age < 0 || age > 1.2 {
		return 0
	}
	return doux(age/0.05) * math.Exp(-age/0.22)
}

var (
	tricolore = []px{{0, 25, 255, 0}, {70, 70, 80, 190}, {255, 0, 8, 0}}
	pastels   = []px{{255, 70, 130, 30}, {255, 150, 30, 40}, {150, 70, 255, 20}, {255, 110, 90, 90}, {90, 160, 255, 30}}
	feuillage = []px{{255, 110, 0, 0}, {210, 25, 0, 0}, {255, 160, 10, 15}, {120, 8, 12, 0}}
	ballons   = []px{{255, 20, 20, 0}, {255, 150, 0, 20}, {20, 200, 40, 0}, {20, 80, 255, 0}, {200, 20, 220, 0}, {255, 40, 120, 0}}
	nebuleuse = []px{{70, 0, 255, 0}, {255, 0, 140, 0}, {0, 110, 255, 0}}
	perle     = px{120, 100, 60, 230}
)

// ================================================================ guirlandes et rubans

// combien de points mobiles : un pour huit LED, au plus max, pour que le fond reste visible.
func combien(n, plafond int) int { return max(2, min(plafond, n/8)) }

// mince : largeur d'un point, jamais plus fine qu'une LED : une guirlande peut n'en avoir que vingt.
func mince(r float64, n int) float64 { return math.Max(r, 0.65/math.Max(1, float64(n-1))) }

func fxBattement(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		d := math.Abs(l.h - 0.5)
		b := battement(t - 0.5*d) // une pulsation par seconde, qui part du milieu
		if len(leds) == 1 {
			b = battement(t / 2) // une lampe reçoit quatre images par seconde : plus vite, elle raterait les coups
		}
		p[i] = mul(melange(px{190, 0, 25, 0}, px{255, 25, 90, 25}, b), 0.16+0.84*b*(1-0.5*d))
	}
	return p
}

func fxHalloweenLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		v := nuance(1.5*l.h, 0.8*l.h, u)
		p[i] = mul(melange(px{100, 0, 190, 0}, px{255, 62, 0, 0}, doux((v-0.3)/0.4)), 0.3+0.6*onde(2*l.h-3*u))
	}
	if len(leds) < 12 { // trop peu de points pour des yeux
		return p
	}
	r := mince(0.011, len(leds))
	yeux := combien(len(leds), 5)
	for e := 0; e < yeux; e++ { // des yeux verts s'ouvrent, clignent et disparaissent
		x := fract(u*2 + hasard(e, 300))
		ouvert := plateau(x, 0.05, 0.1, 0.42, 0.47) * (1 - plateau(x, 0.24, 0.255, 0.27, 0.285))
		if ouvert < 0.01 {
			continue
		}
		c := (float64(e) + 0.2 + 0.6*hasard(e, 301)) / float64(yeux)
		for i, l := range leds {
			d := math.Abs(l.h - c)
			k := ouvert * gauss(d/(5*r))
			p[i] = mul(p[i], 1-0.95*k)
			ajoute(&p[i], px{70, 255, 0, 0}, ouvert*gauss((d-2*r)/r))
		}
	}
	return p
}

func fxTricoloreLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	tours := 1.0
	if len(leds) >= 60 {
		tours = 2
	}
	for i, l := range leds {
		p[i] = mul(bandes(tricolore, tours*l.h-2*t/T), 0.72+0.28*onde(3*l.h+3*t/T))
		if len(leds) > 20 && hasard(l.i, int(t*5), 302) < 0.02 {
			ajoute(&p[i], px{120, 120, 120, 255}, 0.8)
		}
	}
	return p
}

func fxPrintempsLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	if len(leds) == 1 {
		return []px{mul(palette(pastels, u), 0.75+0.25*onde(4*u))}
	}
	for i, l := range leds {
		p[i] = mul(px{14, 120, 8, 0}, 0.22+0.2*onde(2*l.h-u))
	}
	fleurs := max(3, min(11, len(leds)/5))
	for f := 0; f < fleurs; f++ {
		ph := 2*u + hasard(f, 310)
		n, x := int(math.Floor(ph))%2, fract(ph)
		eclos := plateau(x, 0.05, 0.35, 0.65, 0.95)
		c := (float64(f) + 0.5 + 0.7*(hasard(f, 311+n)-0.5)) / float64(fleurs)
		r := mince(0.034*(0.4+0.6*eclos), len(leds))
		for i, l := range leds {
			k := eclos * gauss((l.h-c)/r)
			p[i] = melange(p[i], pastels[(f+2*n)%5], k)
			ajoute(&p[i], px{255, 150, 0, 60}, 0.6*eclos*gauss((l.h-c)/(0.3*r))) // le cœur de la fleur
		}
	}
	return p
}

func fxAutomneLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		vent := math.Pow(onde(l.h-2*u), 4) // une rafale passe et ravive les feuilles
		p[i] = mul(palette(feuillage, 1.5*l.h-u+0.15*math.Sin(tau*(2*l.h+2*u))), 0.28+0.72*vent)
	}
	return p
}

func fxChampagneLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		p[i] = mul(melange(px{170, 60, 0, 0}, px{255, 150, 25, 25}, l.h), 0.3+0.25*onde(2*l.h-2*u))
		if len(leds) == 1 {
			ajoute(&p[i], perle, 0.7*math.Pow(onde(5*u), 6))
		}
	}
	if len(leds) == 1 {
		return p
	}
	r := mince(0.012, len(leds))
	for b := 0; b < combien(len(leds), 6); b++ {
		x := fract(float64(1+b%3)*u + float64(b)/6 + 0.1*hasard(b, 320))
		c := math.Pow(x, 1.6) // la bulle accélère en montant
		k := doux(x/0.1) * (0.5 + 0.5*x)
		for i, l := range leds {
			ajoute(&p[i], perle, k*gauss((l.h-c)/r))
		}
	}
	return p
}

func fxAnniversaire(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	temps := t / T * 12
	n, x := int(temps), fract(temps)
	blocs := float64(min(12, max(1, len(leds)/3)))
	for i, l := range leds {
		k := int(math.Min(blocs-1, l.h*blocs))
		col := melange(ballons[(k+n)%6], ballons[(k+n+1)%6], doux((x-0.75)/0.25))
		p[i] = mul(col, 0.35+0.65*math.Exp(-2.2*x)+0.3*doux((x-0.8)/0.2))
		if len(leds) > 20 && hasard(l.i, int(t*6), 330) < 0.03 {
			ajoute(&p[i], px{160, 150, 120, 220}, 0.9)
		}
	}
	return p
}

func fxBordDeMer(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	if len(leds) == 1 { // du large à l'écume, trois vagues par boucle
		v := onde(3 * u)
		return []px{melange(mul(melange(px{0, 35, 200, 0}, px{0, 170, 150, 15}, v), 0.5+0.4*v), px{70, 150, 160, 160}, math.Pow(v, 8))}
	}
	bord := 0.55 + 0.24*math.Sin(tau*3*u) + 0.06*math.Sin(tau*u) // la vague monte puis se retire
	large := mince(0.03, len(leds))
	for i, l := range leds {
		d := bord - l.h
		mer := melange(px{0, 170, 150, 15}, px{0, 35, 200, 0}, d/0.5)
		mer = mul(mer, 0.45+0.45*onde(3*l.h-4*u))
		sable := mul(px{255, 120, 25, 25}, 0.3)
		p[i] = melange(sable, mer, doux(0.5+d/0.06))
		ajoute(&p[i], px{70, 110, 120, 230}, 0.95*gauss(d/large)+0.35*onde(9*l.h+5*u)*plateau(d, 0, 0.03, 0.05, 0.22))
	}
	return p
}

func fxOrageLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	r := mince(0.012, len(leds))
	for i, l := range leds {
		p[i] = mul(melange(px{8, 14, 60, 0}, px{45, 10, 90, 0}, nuance(l.h, 1.5*l.h, u)), 0.8)
		if len(leds) == 1 {
			continue
		}
		for g := 0; g < combien(len(leds), 5); g++ { // la pluie
			ajoute(&p[i], px{20, 90, 170, 40}, 0.6*gauss((l.h-1.1*fract(float64(3+g%3)*u+hasard(g, 340))+0.05)/r))
		}
	}
	for k := range eclairs {
		f := lueurEclair(u, T, k)
		if f < 0.01 {
			continue
		}
		c := 0.15 + 0.7*hasard(k, 341)
		if len(leds) == 1 {
			c = 0.5
		}
		for i, l := range leds {
			ajoute(&p[i], px{110, 130, 255, 230}, f*(0.2+gauss((l.h-c)/0.16)*(0.6+0.4*hasard(l.i, k, 342))))
		}
	}
	return p
}

// Du bleu nuit au plein jour, puis retour : la lumière naît au milieu et gagne les bords.
var aube = []px{{3, 6, 45, 0}, {45, 5, 60, 0}, {190, 22, 10, 0}, {255, 85, 0, 10}, {255, 150, 30, 90}, {255, 180, 80, 200}}

func fxLever(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	jour := 0.5 - 0.5*math.Cos(tau*u)
	for i, l := range leds {
		x := math.Max(0, math.Min(4.999, 5*(1.12*jour-0.5*math.Abs(l.h-0.5))))
		k := int(x)
		p[i] = melange(aube[k], aube[k+1], x-float64(k))
		if x < 1 && hasard(l.i, 350) < 0.12 && len(leds) > 1 {
			ajoute(&p[i], px{30, 30, 50, 160}, (1-x)*onde(float64(5+l.i%5)*u+hasard(l.i, 351)))
		}
	}
	return p
}

// Supernova : la matière s'effondre vers le milieu, un temps noir, l'éclat, puis une onde irisée.
func fxSupernova(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	r := mince(0.012, len(leds))
	const choc = 0.38
	if len(leds) == 1 { // la lampe s'assombrit, éclate, puis fait le tour des couleurs
		if u < choc {
			s := u / choc
			return []px{mul(palette(nebuleuse, s), 0.6*doux(s/0.2)*(1-doux((s-0.4)/0.5)))}
		}
		a := (u - choc) * T
		return []px{melange(mul(hsvp(0.62+0.09*a, 1, 1), 0.75*(1-doux((u-0.85)/0.15))), px{255, 235, 210, 255}, doux(a/0.1)*math.Exp(-a/0.4))}
	}
	age := (u - choc) * T
	fin := 1 - doux((u-0.88)/0.12)
	for i, l := range leds {
		d := 2 * math.Abs(l.h-0.5)
		if u < choc {
			s := u / choc
			p[i] = mul(palette(nebuleuse, l.h+0.5*s), 0.16*(1-doux((s-0.7)/0.25)))
			for e := 0; e < 9; e++ {
				x := (1.1 - 0.5*hasard(e, 360)) * (1 - math.Pow(math.Min(1, s/(0.75+0.2*hasard(e, 361))), 2.2))
				cote := float64(1 - 2*(e%2))
				q := l.h - 0.5 - cote*x/2
				ajoute(&p[i], melange(nebuleuse[e%3], perle, s), doux(s/0.15)*(gauss(q/r)+0.45*gauss((q-cote*0.03*s)/(2.5*r))))
			}
			ajoute(&p[i], perle, 1.3*math.Pow(s, 5)*gauss(d/(0.05+2*r))*(1-doux((s-0.92)/0.06)))
			continue
		}
		front := 1.35 * (1 - math.Exp(-age*0.75))
		ajoute(&p[i], px{255, 235, 210, 255}, 1.6*math.Exp(-age/0.28)*gauss(d/(0.25+0.8*age)))
		if d < front {
			reste := math.Exp(-(front - d) * 0.35)
			col := hsvp(0.62+0.38*d+0.09*age, 1, 1)
			eclat := 0.55 + 0.45*onde(float64(4+l.i%7)*u+hasard(l.i, 362))
			ajoute(&p[i], col, fin*reste*math.Exp(-age/20)*eclat)
			ajoute(&p[i], perle, 0.9*fin*math.Exp(-age/1.6)*gauss((d-front)/(0.05+r)))
		}
	}
	return p
}

// Hyperespace : les étoiles s'étirent depuis le milieu, le tunnel s'ouvre, puis tout ralentit.
func fxHyperLigne(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	saut := plateau(u, 0.25, 0.5, 0.72, 0.9)
	avance := 2*u - 3*math.Sin(tau*u)/tau // vitesse non nulle partout sauf au début, nombre entier de tours
	avance += 4 * u
	if len(leds) == 1 {
		return []px{mul(palette([]px{{0, 40, 255, 0}, {130, 20, 255, 0}, {0, 150, 230, 20}}, 3*u), 0.25+0.7*saut*(0.6+0.4*onde(avance)))}
	}
	r := mince(0.008, len(leds))
	etoiles := combien(len(leds), 6)
	for i, l := range leds {
		d := 2 * math.Abs(l.h-0.5)
		tunnel := math.Pow(onde(3*math.Sqrt(d)-avance), 2)
		p[i] = mul(melange(px{0, 40, 255, 0}, px{130, 20, 255, 0}, onde(d+3*u)), 0.07+0.75*saut*tunnel)
		for e := 0; e < etoiles; e++ {
			if (l.h > 0.5) != (e%2 == 0) {
				continue
			}
			x := fract(avance + hasard(e, 370))
			q := d - x*x*1.1
			queue := 0.02 + 0.3*saut*x
			k := 0.0
			if q > 0 {
				k = gauss(q / (2 * r))
			} else {
				k = math.Max(gauss(q/(2*r)), 0.8*saut*math.Max(0, 1+q/queue))
			}
			ajoute(&p[i], melange(perle, px{70, 130, 255, 120}, saut), k*doux(x/0.25))
		}
	}
	return p
}

// ================================================================ sapins

// ecart : distance signée autour du sapin, de -0,5 à 0,5.
func ecart(a, b float64) float64 { return fract(a-b+0.5) - 0.5 }

func fxCoeurs(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	b := battement(t)
	for i, l := range leds {
		onde1 := battement(t - 0.9*math.Abs(l.h-0.45))
		p[i] = mul(px{120, 0, 45, 0}, 0.05+0.2*onde1)
		for c := 0; c < 2; c++ { // un cœur de chaque côté, qui tourne lentement
			x := ecart(l.a, u+0.5*float64(c))
			taille := 0.27 * (0.92 + 0.12*b)
			large := 0.115 / math.Max(0.3, 1-0.55*l.h) // le cône se resserre : le cœur garde sa forme
			k := coeurCreuse(x/large, (l.h-0.43)/taille)
			p[i] = melange(p[i], mul(px{255, 8, 40, 15}, 0.7+0.3*b), k)
		}
		if hasard(l.i, int(t*5), 380) < 0.02 {
			ajoute(&p[i], px{255, 90, 140, 90}, 0.8)
		}
	}
	return p
}

func fxHalloween(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		cime := doux((l.h - 0.68 + 0.08*math.Sin(tau*(l.a+u))) / 0.12) // orange en haut, nuit violette où s'ouvrent les yeux
		p[i] = melange(mul(px{95, 0, 180, 0}, 0.16+0.3*nuance(l.a, 1.4*l.h, u)), mul(px{255, 60, 0, 0}, 0.45+0.4*onde(l.a+1.5*l.h-3*u)), cime)
		chaudron := gauss(l.h / (0.16 + 0.05*onde(2*l.a+4*u))) // le chaudron bout au pied
		p[i] = melange(p[i], px{40, 220, 0, 0}, 0.9*chaudron)
	}
	for b := 0; b < 8; b++ { // bulles vertes
		x := fract(float64(2+b%2)*u + hasard(b, 381))
		halo(p, leds, enr, 0.12+0.55*x, hasard(b, 382)+0.03*math.Sin(tau*2*x), 0.035, 0.035, px{60, 255, 10, 0}, 1-x)
	}
	for e := 0; e < 5; e++ { // paires d'yeux
		x := fract(2*u + hasard(e, 383))
		ouvert := plateau(x, 0.05, 0.1, 0.42, 0.47) * (1 - plateau(x, 0.24, 0.255, 0.27, 0.285))
		if ouvert < 0.01 {
			continue
		}
		h, a := 0.3+0.075*float64(e), 0.4*float64(e)+0.1*hasard(e, 384)
		for i, l := range leds {
			x := ecart(l.a, a)
			p[i] = mul(p[i], 1-0.98*ouvert*gauss(x/0.16)*gauss((l.h-h)/0.09))
			ajoute(&p[i], px{255, 200, 0, 60}, 2.2*ouvert*gauss((math.Abs(x)-0.075)/0.032)*gauss((l.h-h)/0.045))
		}
	}
	return p
}

func fxTricolore(leds []led, enr bool, t, T float64, st *state) []px {
	p := make([]px, len(leds))
	for i, l := range leds {
		p[i] = mul(bandes(tricolore, l.a+1.5*l.h-2*t/T), 0.7+0.3*onde(2*l.h-3*t/T))
		if hasard(l.i, int(t*5), 385) < 0.025 {
			ajoute(&p[i], px{120, 120, 120, 255}, 0.9)
		}
		if l.h > 0.9 {
			p[i] = mul(px{120, 110, 90, 230}, 0.75+0.25*onde(4*t/T))
		}
	}
	return p
}

func fxPrintemps(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		p[i] = mul(px{12, 120, 8, 0}, 0.12+0.1*onde(l.a+l.h-u))
	}
	const fleurs = 16
	for f := 0; f < fleurs; f++ {
		h := 0.04 + 0.92*(1-math.Sqrt(1-(float64(f)+0.5)/fleurs)) // plus de fleurs en bas, où le sapin est large
		a := fract(float64(f) * 0.618)
		x := fract(2*u - 0.8*h + 0.12*hasard(f, 386)) // la floraison monte
		eclos := plateau(x, 0.02, 0.3, 0.7, 0.97)
		rh := 0.05 * (0.4 + 0.6*eclos)
		ra := rh * 0.85 / math.Max(0.25, 1-l1(h))
		for i, l := range leds {
			dh, da := (l.h-h)/rh, ecart(l.a, a)/ra
			d := dh*dh + da*da
			if d > 9 {
				continue
			}
			p[i] = melange(p[i], pastels[f%5], eclos*(1-doux((d-0.8)/1.2)))
			ajoute(&p[i], px{255, 150, 0, 70}, 0.6*eclos*math.Exp(-6*d))
		}
	}
	return p
}

func l1(h float64) float64 { return 0.75 * h }

func fxAutomne(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		p[i] = mul(palette(feuillage, 0.5*l.h+0.12*math.Sin(tau*(l.a+u))+0.1), 0.05+0.05*onde(l.a-l.h+2*u))
	}
	for f := 0; f < 14; f++ { // les feuilles tombent en se balançant
		x := fract(float64(1+f%2)*u + hasard(f, 387))
		h := 1.05 - 1.12*x
		a := hasard(f, 388) + 0.09*math.Sin(tau*(2.5*x+hasard(f, 389))) + 0.15*x
		tourne := 0.65 + 0.35*math.Sin(tau*(4*x)+float64(f)) // la feuille se tourne
		halo(p, leds, enr, h, a, 0.06, 0.06, feuillage[f%3], 1.7*tourne)
	}
	return p
}

func fxChampagne(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		surface := 0.86 + 0.02*math.Sin(tau*(2*l.a+3*u))
		if l.h < surface {
			p[i] = mul(melange(px{150, 45, 0, 0}, px{255, 145, 20, 20}, l.h/surface), 0.42+0.18*onde(l.a+2*l.h-2*u))
		} else { // la mousse
			p[i] = mul(perle, 0.55+0.35*hasard(l.i, int(t*1.5), 390))
		}
	}
	const bulles = 18
	rh, ra := st.grain(0.028, 0.026)
	for b := 0; b < bulles; b++ {
		x := fract(float64(2+b%3)*u + 0.618*float64(b))
		h := 0.88 * math.Pow(x, 1.5)
		a := hasard(b%9, 392) + 0.02*math.Sin(tau*(3*x)+float64(b)) // elles montent en chapelets
		halo(p, leds, enr, h, a, rh, ra, perle, (0.5+0.5*x)*doux(x/0.08))
	}
	return p
}

func fxBallons(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		p[i] = px{6, 8, 45, 0}
		if hasard(l.i, int(t*4), 393) < 0.03 {
			ajoute(&p[i], perle, 0.4)
		}
	}
	for b := 0; b < 9; b++ {
		x := fract(float64(1+b%2)*u + float64(b)/9 + 0.1*hasard(b, 394))
		h := -0.2 + 1.4*x
		a := fract(float64(b)*0.38) + 0.04*math.Sin(tau*(2*x)+float64(b))
		for i, l := range leds {
			dA := ecart(l.a, a) * math.Max(0.3, 1-l1(l.h))
			dh := l.h - h
			k := 1 - doux((math.Hypot(dA/0.085, dh/0.105)-0.75)/0.4)
			p[i] = melange(p[i], ballons[b%6], k)
			ajoute(&p[i], px{200, 200, 200, 160}, 0.6*gauss((dA+0.025)/0.025)*gauss((dh-0.035)/0.03)) // reflet
			if dh < -0.1 && dh > -0.24 {
				ajoute(&p[i], perle, 0.25*gauss((dA-0.012*math.Sin(40*dh))/0.018)) // ficelle
			}
		}
	}
	return p
}

func fxLagon(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		c := math.Sin(tau*(2*l.a+u)+2.2*math.Sin(tau*(1.5*l.h-u))) + math.Sin(tau*(3*l.h+l.a-2*u))
		reflet := math.Pow(1-math.Min(1, math.Abs(c)/1.3), 3) // lumière du soleil au fond de l'eau
		p[i] = mul(melange(px{0, 20, 150, 0}, px{0, 190, 150, 0}, l.h), 0.35+0.25*onde(l.h-2*u))
		ajoute(&p[i], px{30, 210, 180, 90}, 0.65*reflet)
	}
	for f := 0; f < 5; f++ { // un banc de poissons dorés fait le tour
		a := 2*u + 0.1*float64(f) + 0.03*hasard(f, 395)
		h := 0.36 + 0.1*math.Sin(tau*(2*u+0.05*float64(f))) + 0.34*(hasard(f, 396)-0.5)
		halo(p, leds, enr, h, a, 0.03, 0.03, px{255, 95, 0, 25}, 1.5)
		halo(p, leds, enr, h, a-0.035, 0.022, 0.022, px{255, 60, 0, 0}, 0.9)
	}
	return p
}

func fxOrage(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	for i, l := range leds {
		nuage := doux((l.h - 0.62 + 0.12*nuance(l.a, l.h, u)) / 0.2)
		p[i] = melange(px{2, 6, 34, 0}, mul(px{75, 60, 130, 25}, 0.35+0.45*nuance(2*l.a, 1.5*l.h, u)), nuage)
	}
	gouttes := 26
	if st.rideau && st.C < 15 {
		gouttes = 16
	}
	rh, ra := st.visible(0.035, 0.018)
	for g := 0; g < gouttes; g++ {
		x := fract(float64(8+g%5)*u + hasard(g, 397))
		halo(p, leds, enr, 0.78-0.86*x, (float64(g)+0.6*hasard(g, 398))/float64(gouttes), rh, ra, px{15, 80, 170, 45}, 0.8)
	}
	for k := range eclairs {
		f := lueurEclair(u, T, k)
		if f < 0.01 {
			continue
		}
		a0 := 0.2 + 0.6*hasard(k, 399)
		for i, l := range leds {
			ajoute(&p[i], px{70, 80, 200, 90}, f*(0.12+0.55*doux((l.h-0.55)/0.25))) // le nuage s'allume
			large := math.Max(0.022, 0.6/float64(max(1, st.C-1)))
			if !st.rideau {
				large = 0.03
			}
			trait := func(ar, haut, bas float64) {
				if l.h > haut || l.h < bas {
					return
				}
				zig := ar + 0.08*math.Sin(9*l.h+float64(k)) + 0.09*(2*math.Abs(2*fract(4*l.h)-1)-1)
				ajoute(&p[i], px{190, 200, 255, 255}, 1.5*f*gauss(da(l.a, zig, enr)/large))
			}
			trait(a0, 0.8, 0)
			trait(a0+0.5*(0.5-l.h), 0.5, 0.2) // une branche
		}
	}
	return p
}

func fxLanternes(leds []led, enr bool, t, T float64, st *state) []px {
	p := vide(len(leds), px{})
	cielEtoile(p, leds, t, T, 0.1)
	u, nb, gros := t/T, 8, 1.5
	kx, ky := 1.0, 1.0
	if st.rideau {
		nb, gros = 5, 1.7 // une lanterne doit couvrir trois fils pour se lire
		kx, ky = st.kx, st.ky
	}
	for n := 0; n < nb; n++ {
		loin := gros * (0.6 + 0.4*hasard(n, 400)) // les plus lointaines sont petites et pâles
		tours := float64(1 + n%2)
		if st.rideau {
			tours = 1
		}
		x := fract(tours*u + float64(n)/float64(nb))
		h := -0.15 + 1.3*x
		a := fract(float64(n)*0.618) + 0.03*math.Sin(tau*(x+hasard(n, 401)))
		if st.rideau {
			a = 0.1 + 0.2*float64(2*n%5) + 0.03*math.Sin(tau*(x+hasard(n, 401))) // chacune dans sa colonne
		}
		flamme := 0.85 + 0.15*math.Sin(tau*float64(9+n%5)*u+float64(n))
		for i, l := range leds {
			dh := (l.h - h) * ky
			dA := (l.a - a) * kx
			if enr {
				dA = ecart(l.a, a) * math.Max(0.3, 1-l1(l.h))
			}
			corps := (1 - doux((math.Abs(dh)/(0.075*loin)-0.8)/0.4)) * (1 - doux((math.Abs(dA)/(0.062*loin)-0.8)/0.4))
			ajoute(&p[i], px{255, 60, 0, 0}, 0.12*loin/gros*math.Exp(-(dh*dh+dA*dA)/(0.012*loin))) // halo
			p[i] = melange(p[i], mul(melange(px{255, 160, 25, 100}, px{230, 38, 0, 0}, 0.5+dh/(0.15*loin)), flamme*math.Sqrt(loin/gros)), corps)
		}
	}
	return p
}

// Galaxie : deux bras s'enroulent vers la cime, où brille le cœur.
func fxGalaxie(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	pouls := 0.85 + 0.15*math.Sin(tau*4*u)
	for i, l := range leds {
		r := 1 - l.h // 0 au cœur, 1 au bord
		bras := math.Pow(onde(2*l.a+2.2*math.Pow(r, 0.7)-4*u), 2.5)
		col := palette(nebuleuse, 0.9*r+u)
		p[i] = mul(col, 0.06+0.95*bras*(0.45+0.55*nuance(2*l.a, 2*r, u)))
		ajoute(&p[i], px{255, 120, 200, 60}, 0.35*math.Pow(bras, 4)) // arête claire du bras
		f := float64(3 + l.i%6)
		if hasard(l.i, 402) < 0.22 {
			ajoute(&p[i], px{110, 120, 170, 230}, 0.85*math.Pow(onde(f*u+hasard(l.i, 403)), 5))
		}
		ajoute(&p[i], px{255, 140, 20, 60}, 1.4*pouls*gauss(r/0.13))
	}
	filante := plateau(u, 0.55, 0.56, 0.68, 0.72)
	for j := 0; j < 12 && filante > 0; j++ {
		x := (u-0.55)/0.17 - 0.03*float64(j)
		halo(p, leds, enr, 0.95-0.95*x, 0.15+1.1*x, 0.035, 0.035, perle, 1.5*filante*math.Exp(-float64(j)/4))
	}
	return p
}

// Phénix : les braises s'éveillent, deux ailes de feu s'enroulent jusqu'à la cime, l'oiseau s'embrase
// et ses plumes retombent en braises.
func fxPhenix(leds []led, enr bool, t, T float64, st *state) []px {
	p, u := make([]px, len(leds)), t/T
	vol := doux((u - 0.1) / 0.36) // hauteur atteinte
	ailes := plateau(u, 0.08, 0.16, 0.5, 0.62)
	age := (u - 0.46) * T
	for i, l := range leds {
		braise := gauss(l.h/0.17) * (0.55 + 0.45*nuance(3*l.a, 4*l.h, 3*u))
		p[i] = mul(px{255, 38, 0, 0}, 0.75*braise)
		ajoute(&p[i], px{150, 10, 30, 0}, 0.22*(0.4+0.6*nuance(2*l.a, 2*l.h, 2*u)))
		if ailes > 0.01 && l.h < 1.1*vol+0.02 {
			derriere := 1.1*vol - l.h
			for c := 0; c < 4; c++ {
				sens := float64(1 - 2*(c%2))
				x := ecart(l.a, 0.25+0.5*float64(c/2)+sens*(0.03+0.4*l.h)+0.03*math.Sin(tau*(2*l.h-6*u)))
				large := 0.04 + 0.06*math.Min(1, derriere*2.2)*(0.7+0.3*math.Sin(tau*(5*l.h-8*u)))
				k := gauss(x / large)
				col := melange(px{255, 190, 50, 170}, px{255, 70, 0, 0}, derriere*3+0.8*math.Abs(x)/large)
				col = melange(col, px{200, 0, 60, 0}, (derriere-0.3)*1.6)
				ajoute(&p[i], col, 1.15*ailes*k*math.Exp(-derriere*1.1))
			}
		}
		if age > 0 { // l'embrasement descend depuis la cime
			front := 1 - 0.85*age
			ajoute(&p[i], px{255, 215, 130, 255}, 1.5*math.Exp(-age/0.35)*gauss((1-l.h)/(0.25+0.5*age)))
			ajoute(&p[i], px{255, 110, 0, 40}, 1.1*math.Exp(-age/1.5)*gauss((l.h-front)/0.1))
		}
	}
	for f := 0; f < 34; f++ { // les plumes
		a := age - 0.1 - 1.1*hasard(f, 404)
		if a <= 0 || a > 7.5 {
			continue
		}
		h := 0.96 - (0.09+0.05*hasard(f, 405))*a
		x := hasard(f, 406) + 0.05*math.Sin(1.6*a+float64(f))
		col := melange(px{255, 170, 30, 90}, px{230, 10, 40, 0}, a/3.5)
		halo(p, leds, enr, h, x, 0.05, 0.045, col, 1.9*math.Exp(-a/9)*(1-doux((a-6.5)/1))*(1-doux((u-0.93)/0.06)))
	}
	return p
}
