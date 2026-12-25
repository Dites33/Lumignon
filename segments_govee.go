package main

// Couleurs par segment des rubans Govee. Deux chemins, selon le modèle :
//   - « razer » : un flux de couleurs, celui de Razer Chroma et de Govee Desktop ;
//   - « ptReal » : les commandes Bluetooth de l'appli Govee, par le réseau. Plus lent, il sert aux
//     modèles que Govee déclare sans « razer ».
// Sources : govee-toolkit (damient), govee-lights-app (Saarthur R), govee-local-api (Galorhallen).

import (
	"encoding/base64"
	"slices"
	"time"
)

// segmentsGovee : nombre de segments appliqué d'office, tant que l'utilisateur n'en choisit pas un autre.
// Les huit premiers ont été vus sur de vraies lampes par govee-lights-app. H619A : nombre de Govee Desktop ;
// il en a peut-être plus. H618A : nombre de govee-local-api et de govee-toolkit.
var segmentsGovee = map[string]int{"H16C0": 7, "H6056": 12, "H608B": 15, "H610A": 24, "H612B": 10, "H616D": 15, "H61D3": 7, "H7038": 30,
	"H619A": 10, "H618A": 15}

// sansRazer : modèles que Govee déclare sans « razer ». Ils ignorent ce flux sans le dire.
var sansRazer = map[string]bool{"H618A": true}

// armementGovee : la lampe ignore les couleurs qui suivent de trop près l'ouverture du flux.
var armementGovee = 400 * time.Millisecond

// segmentsAuto active les segments d'un modèle connu ; mu doit être tenu.
func (a *Appareil) segmentsAuto() {
	if a.Marque == "govee" && !a.SegmentsChoisis && a.Segments == 0 {
		a.Segments = segmentsGovee[a.Modele]
	}
}

// ouvrirSegments prépare la lampe. montrer affiche une image, fermer termine.
func (g *govee) ouvrirSegments(a *Appareil) (cadence int, montrer func([][3]byte), fermer func()) {
	var masque bool
	a.maj(func() { masque = sansRazer[a.Modele] })
	if masque {
		var avant [][3]byte
		n := 0
		return 5, func(c [][3]byte) {
			if n++; n%25 == 0 { // l'UDP peut se perdre : tout renvoyer de temps en temps
				avant = nil
			}
			if t := tramesMasque(avant, c); len(t) > 0 {
				g.image("ptReal", map[string]any{"command": t})
			}
			avant = c
		}, func() {}
	}
	activer := func(on byte) { g.envoyer("razer", map[string]string{"pt": trameSegments(0xB1, []byte{on})}) }
	activer(1) // une seule fois : le répéter pendant l'animation peut éteindre le ruban
	g.arme.Store(true)
	pret := time.Now().Add(armementGovee)
	return 10, func(c [][3]byte) {
			if time.Now().Before(pret) {
				return
			}
			data := []byte{1, byte(len(c))} // 1 : fondu entre segments voisins, comme Govee Desktop
			for _, v := range c {
				data = append(data, v[:]...)
			}
			g.image("razer", map[string]string{"pt": trameSegments(0xB0, data)})
		}, func() {
			activer(0)
			g.arme.Store(false)
		}
}

// trameSegments : BB, longueur sans la commande, commande, données, puis le XOR de tout.
func trameSegments(cmd byte, data []byte) string {
	return signer(append([]byte{0xBB, byte(len(data) >> 8), byte(len(data)), cmd}, data...))
}

func signer(b []byte) string {
	var x byte
	for _, v := range b {
		x ^= v
	}
	return base64.StdEncoding.EncodeToString(append(b, x))
}

// tramesMasque : une commande de 20 octets par couleur, avec un bit par segment à peindre.
// Seuls les segments qui changent sont envoyés, et les couleurs presque égales sont réunies.
func tramesMasque(avant, c [][3]byte) (out []string) {
	type lot struct {
		c [3]byte
		m [7]byte
	}
	var lots []lot
	for i, v := range c {
		if i >= 56 || i < len(avant) && avant[i] == v {
			continue
		}
		k := slices.IndexFunc(lots, func(l lot) bool { return proches(l.c, v) })
		if k < 0 {
			lots, k = append(lots, lot{c: v}), len(lots)
		}
		lots[k].m[i/8] |= 1 << (i % 8)
	}
	for _, l := range lots {
		b := make([]byte, 19)
		copy(b, []byte{0x33, 0x05, 0x15, 0x01, l.c[0], l.c[1], l.c[2]})
		copy(b[12:], l.m[:])
		out = append(out, signer(b))
	}
	return
}

func proches(a, b [3]byte) bool {
	for i := range a {
		if max(a[i], b[i])-min(a[i], b[i]) > 6 {
			return false
		}
	}
	return true
}

// finesse : LED calculées pour un segment, quand un effet a des points plus fins que lui.
const finesse = 8

// fins : effets dont les points passeraient entre les segments, et clignoteraient au lieu d'avancer.
var fins = map[string]bool{"meteores": true, "rencontre": true, "flocons": true, "confettisligne": true}

// formeSegments donne la forme à calculer et combien de ses LED font un segment.
func formeSegments(e *effet, seg int, inverser bool) (forme, int) {
	k := 1
	if fins[e.cle()] {
		k = finesse
	}
	return nouvelleForme("guirlande", make([]coord, seg*k), "linear", inverser, false), k
}

// regrouper réduit les LED calculées à une couleur par segment : entre leur moyenne, douce, et la plus vive.
func regrouper(p []px, k int) []px {
	if k <= 1 {
		return p
	}
	out := make([]px, len(p)/k)
	for i := range out {
		for _, q := range p[i*k : (i+1)*k] {
			for c := range q {
				out[i][c] += q[c] / float64(2*k)
			}
		}
		for c := range out[i] {
			vif := 0.0
			for _, q := range p[i*k : (i+1)*k] {
				vif = max(vif, q[c])
			}
			out[i][c] += vif / 2
		}
	}
	return out
}
