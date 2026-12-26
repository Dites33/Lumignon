package main

// Mode doux : mesurer les éclats d'un effet, et le calmer. Il réduit les changements rapides de lumière ; il ne garantit
// rien à une personne photosensible. Repère : la règle des trois éclats par seconde du WCAG 2.2 (critère 2.3.1), prévue
// pour les écrans, avec le même seuil de surface (un quart des LED).

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

const (
	eclatsMax  = 3.0
	saut       = 0.1 // part de la lumière maximale : en dessous, un changement ne compte pas comme un éclat
	imagesDoux = 20  // par seconde, pour la mesure
	ralentiMin = 0.5 // plus lent, un effet perd son caractère : le lissage prend le relais
)

var modeDoux atomic.Bool

// compteur suit une valeur de 0 à 1 et note l'instant de chaque éclat : une montée puis une descente, ou l'inverse.
type compteur struct {
	bas, haut float64
	sens      int8
	demi      bool
	pret      bool
}

func (c *compteur) suivre(v float64) (eclat bool) {
	if !c.pret {
		c.bas, c.haut, c.pret = v, v, true
		return false
	}
	c.bas, c.haut = min(c.bas, v), max(c.haut, v)
	change := false
	switch {
	case c.sens <= 0 && v-c.bas >= saut:
		change, c.sens, c.haut = true, 1, v
	case c.sens >= 0 && c.haut-v >= saut:
		change, c.sens, c.bas = true, -1, v
	}
	if !change {
		return false
	}
	c.demi = !c.demi
	return !c.demi
}

// eclats donne le plus grand nombre d'éclats vus en une seconde par un quart des LED à la fois. Chaque couleur est suivie
// à part : une lampe qui passe du rouge au bleu clignote aussi. Une lampe d'une seule couleur montre la moyenne.
func (a *animation) eclats(gain float64) float64 {
	n, _ := a.mesurer(context.Background(), gain)
	return n
}

// mesurer s'arrête dès que ctx est fini.
func (a *animation) mesurer(ctx context.Context, gain float64) (float64, error) {
	n := len(a.f.leds)
	if a.f.uni {
		n = 1
	}
	suivis := make([][3]compteur, n)
	vus := make([][][3]uint8, a.fps) // la dernière seconde, image par image
	for i := range vus {
		vus[i] = make([][3]uint8, n)
	}
	sommes := make([][3]int, n)
	pire := 0
	tours := 2 // le second passe par la jointure de la boucle
	if a.nb < a.fps {
		tours = 1 + int(math.Ceil(2*float64(a.fps)/float64(a.nb)))
	}
	for k := range a.nb * tours {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		p := a.suivante()
		if a.f.uni {
			p = []px{mul(moyenneGovee(p), gain)}
		}
		image := vus[k%a.fps]
		var hist [32]int
		for i, q := range p {
			c := rgb(q)
			m := 0
			for j := range 3 {
				sommes[i][j] -= int(image[i][j])
				image[i][j] = 0
				if suivis[i][j].suivre(float64(c[j]) / 255) {
					image[i][j] = 1
					sommes[i][j]++
				}
				m = max(m, sommes[i][j])
			}
			hist[min(m, 31)]++
		}
		vues := 0
		for v := 31; v > pire; v-- {
			if vues += hist[v]; vues*4 >= n {
				pire = v
			}
		}
	}
	return float64(pire), nil
}

// reglageDoux : comment calmer un effet sur une forme.
type reglageDoux struct {
	eclats float64 // sans rien changer
	vit    float64 // facteur de vitesse
	lisser bool
}

var (
	douxMu    sync.Mutex
	douxCache = map[string]reglageDoux{}
)

// calmer mesure l'effet, essaie de le ralentir, et le lisse si cela ne suffit pas.
func calmer(e *effet, f forme, texte string, vit float64) reglageDoux {
	if e.ID != "rideau/texte" {
		texte = ""
	}
	cle := fmt.Sprint(e.ID, "|", e.recette, "|", texte, "|", vit, "|", len(f.leds), "|", f.C, "|", f.R, "|", f.uni)
	douxMu.Lock()
	r, ok := douxCache[cle]
	douxMu.Unlock()
	if ok {
		return r
	}
	gain := 1.0
	if f.uni {
		gain = gainUni(e, f, texte, imagesDoux)
	}
	mesurer := func(k float64) float64 { return animationReglee(e, f, texte, imagesDoux, vit*k).eclats(gain) }
	r = reglageDoux{eclats: mesurer(1), vit: 1}
	if r.eclats > eclatsMax {
		r.lisser = true
		if k := eclatsMax / r.eclats; e.cle() != "decompte" && k >= ralentiMin && mesurer(k) <= eclatsMax { // le compte à rebours suit l'horloge
			r.vit, r.lisser = k, false
		}
	}
	douxMu.Lock()
	if len(douxCache) > 500 {
		clear(douxCache)
	}
	douxCache[cle] = r
	douxMu.Unlock()
	return r
}

// animationDouce est l'animation à jouer : celle de l'effet, calmée si doux est demandé et si elle clignote trop.
func animationDouce(e *effet, f forme, texte string, fps int, vit float64, doux bool) *animation {
	if fps <= 0 {
		fps = e.FPS
	}
	r := reglageDoux{vit: 1}
	if e.direct() { // il suit l'horloge : ni ralenti, ni mesuré d'avance
		r.lisser, doux = doux, false
	}
	if doux {
		r = calmer(e, f, texte, vit)
	}
	a := animationReglee(e, f, texte, fps, vit*r.vit)
	if r.lisser {
		a.doux = nouveauLissage(fps, f.uni)
		for range a.nb { // une boucle pour rien : la reprise du film est alors aussi douce que le reste
			a.suivante()
		}
	}
	return a
}

// lissage espace les éclats : une couleur qui monte ne redescend pas avant dureeEclat, et ne change jamais d'un coup.
// Les mouvements restent, avec une traînée.
type lissage struct {
	uni          bool
	tenue        int // images entre deux montées
	monte, chute float64
	image        int
	leds         []ledLissee
}

type ledLissee struct {
	avant   px
	montait [4]bool
	depuis  [4]int // image où la montée a commencé
}

const (
	dureeEclat  = 0.36 // seconde : un peu moins de trois par seconde
	monteeDouce = 6.0  // par seconde, en parts de la lumière maximale
	chuteDouce  = 2.0
)

func nouveauLissage(cadence int, uni bool) *lissage {
	k := 255 / float64(cadence)
	return &lissage{uni: uni, tenue: int(math.Ceil(dureeEclat * float64(cadence))), monte: monteeDouce * k, chute: chuteDouce * k}
}

func (l *lissage) appliquer(p []px) []px {
	if l.uni { // la lampe ne montre que la moyenne : c'est elle qui se lisse
		p = []px{moyenneGovee(p)}
	}
	l.image++
	if len(l.leds) != len(p) {
		l.leds = make([]ledLissee, len(p))
		for i := range p {
			l.leds[i].avant = p[i]
		}
		return p
	}
	for i := range p {
		d := &l.leds[i]
		for c, v := range p[i] {
			switch avant := d.avant[c]; {
			case v > avant:
				if !d.montait[c] {
					d.montait[c], d.depuis[c] = true, l.image
				}
				v = min(v, avant+l.monte)
			case v < avant && d.montait[c] && l.image-d.depuis[c] < l.tenue:
				v = avant
			case v < avant:
				d.montait[c] = false
				v = max(v, avant-l.chute)
			}
			p[i][c], d.avant[c] = v, v
		}
	}
	return p
}

// rejouer applique le réglage aux Twinkly, qui jouent un film déjà chargé. Les autres lampes le suivent en direct.
func rejouer() {
	var l []cible
	mu.Lock()
	clear(precharges)
	for _, a := range cfg.Appareils {
		if a.Marque == "twinkly" && a.EnLigne && a.Allume && a.Etape == "" && a.LumiereARendre == 0 && a.Joue != contenuDecompte && !effetDirect(a.Joue) &&
			(a.Joue.Type == "effet" || a.Joue.Type == "playlist") {
			l = append(l, cible{a: a, contenu: a.Joue, texte: a.texteJoue, date: true, programme: true}) // « Reprendre » ne change pas
		}
	}
	mu.Unlock()
	if len(l) > 0 {
		go jouer(l, false)
	}
}

// Mesurer un brouillon lourd prend plusieurs secondes : un seul à la fois, et pas plus de dureeMesure.
const dureeMesure = 15 * time.Second

var (
	mesureLibre = make(chan struct{}, 1)
	errMesure   = errors.New("Cet effet est trop lourd à mesurer. Retirez une couche ou raccourcissez un texte.")
)

// jauger mesure une création et, si adoucir est vrai, la ralentit. Il s'arrête quand l'écran n'attend plus la réponse.
func (c Creation) jauger(ctx context.Context, adoucir bool) (Creation, float64, error) {
	select {
	case mesureLibre <- struct{}{}:
		defer func() { <-mesureLibre }()
	case <-ctx.Done():
		return c, 0, errMesure
	}
	ctx, fin := context.WithTimeout(ctx, dureeMesure)
	defer fin()
	n, err := c.eclats(ctx)
	if adoucir && err == nil {
		c, n, err = c.adoucir(ctx, n)
	}
	if err != nil {
		return c, 0, errMesure
	}
	return c, n, nil
}

// eclats mesure une création sur chaque type de guirlande et sur une lampe d'une seule couleur, et garde le pire.
func (c Creation) eclats(ctx context.Context) (float64, error) {
	var wg sync.WaitGroup
	res := make([]float64, len(genres)+1)
	for i := range res {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g := "guirlande"
			if i < len(genres) {
				g = genres[i].ID
			}
			e := c.effet(g)
			f, gain := formePoints(false), 1.0
			if i < len(genres) {
				f = formeApercu(g, 400)
			} else {
				gain = 1.8 // le plus que gainUni donne : au pire, la mesure est un peu sévère
			}
			res[i], _ = animationReglee(&e, f, "", imagesDoux, 1).mesurer(ctx, gain)
		}()
	}
	wg.Wait()
	return slices.Max(res), ctx.Err()
}

// adoucir ralentit une création qui montre n éclats par seconde : une boucle plus longue d'abord, puis un plafond de
// vitesse commun à toutes les couches, le plus haut qui convienne. Il rend aussi les éclats qui restent.
func (c Creation) adoucir(ctx context.Context, n float64) (Creation, float64, error) {
	var err error
	for n > eclatsMax && c.Duree < 20 && err == nil {
		c.Duree = min(20, max(c.Duree+1, int(math.Ceil(float64(c.Duree)*n/eclatsMax))))
		n, err = c.eclats(ctx)
	}
	if n <= eclatsMax || err != nil {
		return c, n, err
	}
	plafonner := func(v int) Creation {
		x := c
		x.Couches = slices.Clone(c.Couches)
		for i := range x.Couches {
			x.Couches[i].Vitesse = min(x.Couches[i].Vitesse, v)
		}
		return x
	}
	haut := 0
	for _, k := range c.Couches {
		haut = max(haut, k.Vitesse)
	}
	mieux := plafonner(1)
	if n, err = mieux.eclats(ctx); err != nil || n > eclatsMax {
		return mieux, n, err
	}
	for bas := 1; haut-bas > 1; { // bas convient, haut non
		v := (bas + haut) / 2
		x := plafonner(v)
		m, err := x.eclats(ctx)
		if err != nil {
			return c, 0, err
		}
		if m <= eclatsMax {
			bas, mieux, n = v, x, m
		} else {
			haut = v
		}
	}
	return mieux, n, nil
}
