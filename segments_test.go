package main

import (
	"encoding/base64"
	"math"
	"testing"
)

// Exemples publiés par govee-toolkit et govee-lights-app.
func TestTramesGovee(t *testing.T) {
	if s := trameSegments(0xB1, []byte{1}); s != base64.StdEncoding.EncodeToString([]byte{0xbb, 0, 1, 0xb1, 1, 0x0a}) {
		t.Error("ouverture du flux :", s)
	}
	rouge, bleu := [3]byte{255}, [3]byte{0, 0, 255}
	l := tramesMasque(nil, [][3]byte{rouge, rouge, rouge, rouge, rouge})
	if len(l) != 1 || l[0] != "MwUVAf8AAAAAAAAAHwAAAAAAAMI=" {
		t.Error("cinq segments rouges :", l)
	}
	if l = tramesMasque([][3]byte{rouge, bleu, rouge}, [][3]byte{rouge, rouge, rouge}); len(l) != 1 {
		t.Fatal(l)
	}
	if b, _ := base64.StdEncoding.DecodeString(l[0]); b[12] != 2 {
		t.Errorf("seul le deuxième segment change : % x", b)
	}
	if l = tramesMasque([][3]byte{rouge}, [][3]byte{rouge}); l != nil {
		t.Error("rien ne change :", l)
	}
}

func TestSegmentsAuto(t *testing.T) {
	a := &Appareil{Marque: "govee", Modele: "H618A"}
	if a.segmentsAuto(); a.Segments != 15 {
		t.Error(a.Segments)
	}
	a.Segments, a.SegmentsChoisis = 0, true // choix de l'utilisateur
	if a.segmentsAuto(); a.Segments != 0 {
		t.Error("choix perdu")
	}
}

// Sur un ruban de peu de segments, un sucre d'orge doit avancer : d'une image à la suivante, le motif
// ressemble au précédent, et il se décale toujours dans le même sens.
func TestSucreAvance(t *testing.T) {
	perso := Creation{Nom: "Candy cane", Duree: 8, Couches: []Couche{{Motif: "bandes", Couleurs: []string{"#ff0000", "#ffffff"}, Vitesse: 2, Taille: 1, Sens: "haut", Force: 100, Melange: "normal"}}}
	if err := perso.verifier(); err != nil {
		t.Fatal(err)
	}
	mien := perso.effet("guirlande")
	for _, e := range []*effet{effetParID("guirlande/sucreligne"), &mien} {
		for _, n := range []int{10, 15, 20} {
			f, k := formeSegments(e, n, false)
			an := nouvelleAnimation(e, f, "", 10)
			phase := func(p []px) float64 { // du motif, sur son harmonique la plus forte
				var fort, ph float64
				for h := 1; h <= n/2; h++ {
					var re, im float64
					for i, q := range p {
						v := couleurGovee(q)[2]
						re += v * math.Cos(2*math.Pi*float64(h*i)/float64(n))
						im += v * math.Sin(2*math.Pi*float64(h*i)/float64(n))
					}
					if m := math.Hypot(re, im); m > fort {
						fort, ph = m, math.Atan2(im, re)
					}
				}
				return ph
			}
			avant, total, recul := phase(regrouper(an.suivante(), k)), 0.0, 0
			for range an.nb - 1 {
				x := phase(regrouper(an.suivante(), k))
				d := math.Remainder(x-avant, 2*math.Pi)
				if total += d; d < -0.9 {
					recul++
				}
				avant = x
			}
			if total < 2*math.Pi || recul > an.nb/20 {
				t.Errorf("%s sur %d segments : avance de %.1f tours, %d reculs", e.Nom, n, total/2/math.Pi, recul)
			}
		}
	}
}

// Sans segments, la couleur unique ne doit pas sauter d'une image à l'autre.
func TestUniSansScintillement(t *testing.T) {
	ecart := func(n int) (d float64) {
		e := effetParID("guirlande/sucreligne")
		an := nouvelleAnimation(e, nouvelleForme("guirlande", make([]coord, n), "linear", false, false), "", 4)
		avant := moyenneGovee(an.suivante())
		for range an.nb {
			q := moyenneGovee(an.suivante())
			d, avant = max(d, math.Abs(q[2]-avant[2])), q
		}
		return
	}
	if d := ecart(pointsUni); d > 8 {
		t.Errorf("la couleur saute de %.0f", d)
	}
}

// Un météore reste visible quand il passe entre deux segments.
func TestMeteoresContinus(t *testing.T) {
	e := effetParID("guirlande/meteores")
	f, k := formeSegments(e, 10, false)
	if len(f.leds) != 10*finesse {
		t.Fatal(len(f.leds))
	}
	if p := regrouper(nouvelleAnimation(e, f, "", 10).suivante(), k); len(p) != 10 {
		t.Fatal(len(p))
	}
}
