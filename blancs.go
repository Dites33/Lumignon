package main

import (
	"math"
	"regexp"
	"strconv"
)

// Un contenu « couleur » est une couleur (#rrggbb), un blanc réglable (k2700, en kelvins) ou « soleil ».
var blancs = regexp.MustCompile(`^k\d{4}$`)

const blancMin, blancMax = 2000, 6500

// kelvins : 0 si ce n'est pas un blanc. « soleil » donne celui du moment.
func kelvins(s string) int {
	if s == blancSoleil {
		return max(blancMin, int(kelvinsSoleil.Load()))
	}
	if !blancs.MatchString(s) {
		return 0
	}
	k, _ := strconv.Atoi(s[1:])
	if k < blancMin || k > blancMax {
		return 0
	}
	return k
}

func couleurValide(s string) bool { return couleur.MatchString(s) || kelvins(s) > 0 }

// blanc : couleur d'écran d'un blanc de k kelvins (approximation de Tanner Helland, sous 6 600 K).
func blanc(k int) px {
	t := float64(k) / 100
	b := 0.0
	if t > 19 {
		b = 138.5177312231*math.Log(t-10) - 305.0447927307
	}
	return px{255, max(0, min(255, 99.4708025861*math.Log(t)-161.1195681661)), max(0, min(255, b))}
}

// saturer renforce (plus de 1) ou adoucit (moins de 1) les couleurs, sans changer l'éclat.
func saturer(q px, s float64) px {
	if s == 1 {
		return q
	}
	avant := max(q[0], q[1], q[2])
	gris := (q[0] + q[1] + q[2]) / 3
	for i := range 3 {
		q[i] = max(0, gris+(q[i]-gris)*s)
	}
	if m := max(q[0], q[1], q[2]); m > 0 {
		k := avant / m
		q[0], q[1], q[2] = q[0]*k, q[1]*k, q[2]*k
	}
	if s > 1 { // le blanc ajouté pâlit les couleurs
		q[3] *= max(0, 2-s)
	}
	return q
}
