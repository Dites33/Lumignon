package main

// Boutons et capteurs IKEA. La Dirigera annonce chaque appui et chaque détection sur une connexion ouverte en permanence
// (WebSocket) : Lumignon y répond en lançant un effet sur les lampes choisies, de toutes marques.
// Messages décrits par les projets libres dirigera de Leggin (Python) et de lpgera (JavaScript).

import (
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// commande : un bouton ou un capteur connu de la Dirigera.
type commande struct {
	ID        string   `json:"id"`
	Nom       string   `json:"nom"`
	Piece     string   `json:"piece"`
	Modele    string   `json:"modele"`
	Type      string   `json:"type"` // bouton, mouvement, ouverture, eau
	Gestes    []string `json:"gestes"`
	Pile      int      `json:"pile"` // en pour cent ; -1 : inconnue
	Joignable bool     `json:"joignable"`

	cle    string // du boîtier
	detect bool   // le capteur annonce isDetected : isOn veut alors dire autre chose
}

// Declencheur : « quand ce bouton reçoit ce geste, faire ceci ».
type Declencheur struct {
	ID      string       `json:"id"`
	Nom     string       `json:"nom"`
	Active  bool         `json:"active"`
	Source  string       `json:"source"` // identifiant du bouton ou du capteur
	Geste   string       `json:"geste"`
	Action  string       `json:"action"` // jouer, basculer, eteindre
	Cibles  []CibleRegle `json:"cibles"`
	Lumiere int          `json:"lumiere"` // 0 : inchangée
	Duree   int          `json:"duree"`   // minutes avant de remettre comme avant ; 0 : reste
	Nuit    bool         `json:"nuit"`    // seulement entre le coucher et le lever du soleil
}

const declencheursMax = 40

var (
	gestes = map[string][]string{
		"bouton":    {"simple", "double", "long", "allume", "eteint"},
		"mouvement": {"mouvement", "calme"},
		"ouverture": {"ouvert", "ferme"},
		"eau":       {"fuite", "sec"},
	}
	appuis  = map[string]string{"singlePress": "simple", "doublePress": "double", "longPress": "long"}
	actions = []string{"jouer", "basculer", "eteindre"}
)

func verifierDeclencheurs(l []Declencheur) error {
	if len(l) > declencheursMax {
		return errors.New("Vous avez trop de boutons programmés : supprimez-en un d'abord.")
	}
	vus := map[string]bool{}
	for i := range l {
		d := &l[i]
		if !idRegle.MatchString(d.ID) || vus[d.ID] {
			d.ID = nouvelID()
		}
		vus[d.ID] = true
		d.Nom = couper(strings.TrimSpace(d.Nom), 40)
		d.Lumiere, d.Duree = min(max(d.Lumiere, 0), 100), min(max(d.Duree, 0), 240)
		connu := false
		for _, g := range gestes {
			connu = connu || slices.Contains(g, d.Geste)
		}
		if d.Source == "" || len(d.Source) > 80 || !connu {
			return errors.New("Choisissez un bouton ou un capteur, et ce qui le déclenche.")
		}
		if !slices.Contains(actions, d.Action) || len(d.Cibles) > 200 {
			return errors.New("Demande illisible.")
		}
		if d.Action != "jouer" {
			d.Duree = 0
		}
		for _, c := range d.Cibles {
			if c.Contenu.Type == "couleur" && !couleurValide(c.Contenu.ID) {
				return errors.New("Couleur invalide.")
			}
		}
	}
	return nil
}

// --- Écoute de la Dirigera ---

type gesteVu struct {
	ID    string    `json:"id"`
	Geste string    `json:"geste"`
	Quand time.Time `json:"quand"`
}

var ecouteIkea struct {
	sync.Mutex
	veilles   map[string]*veilleIkea // par clé de boîtier
	commandes map[string]commande
	dernier   gesteVu
	faits     map[string]time.Time // « déclencheur » -> dernière fois, contre les répétitions
	enCours   map[string]bool
}

type veilleIkea struct {
	ip       string
	stop     chan struct{}
	connecte bool
}

// Délais raccourcis dans les tests.
var (
	pauseSocket = 5 * time.Second
	pingSocket  = 30 * time.Second
	repetition  = 500 * time.Millisecond
)

// veillerIkea ouvre une écoute par boîtier associé, et ferme celles qui ne servent plus.
func veillerIkea() {
	mu.Lock()
	veut := map[string]string{}
	for _, a := range cfg.Appareils {
		if a.Marque == "ikea" && a.Cle != "" {
			veut[a.Cle] = a.IP
		}
	}
	mu.Unlock()
	e := &ecouteIkea
	e.Lock()
	defer e.Unlock()
	if e.veilles == nil {
		e.veilles, e.commandes, e.faits, e.enCours = map[string]*veilleIkea{}, map[string]commande{}, map[string]time.Time{}, map[string]bool{}
	}
	for cle, v := range e.veilles {
		if veut[cle] != v.ip {
			close(v.stop)
			delete(e.veilles, cle)
			for id, c := range e.commandes {
				if c.cle == cle {
					delete(e.commandes, id)
				}
			}
		}
	}
	for cle, ip := range veut {
		if e.veilles[cle] == nil {
			v := &veilleIkea{ip: ip, stop: make(chan struct{})}
			e.veilles[cle] = v
			go v.ecouter(boitierDe(cle), cle)
		}
	}
}

// ecouter garde la connexion ouverte : le boîtier la ferme de lui-même quand il ne se passe rien.
func (v *veilleIkea) ecouter(b *boitierIkea, cle string) {
	attente := pauseSocket
	for {
		debut := time.Now()
		v.une(b, cle)
		ecouteIkea.Lock()
		v.connecte = false
		ecouteIkea.Unlock()
		if time.Since(debut) > time.Minute {
			attente = pauseSocket
		}
		if !patienter(attente, v.stop) {
			return
		}
		attente = min(2*attente, time.Minute)
	}
}

func (v *veilleIkea) une(b *boitierIkea, cle string) {
	defer rattraper(nil)
	s, err := b.socket(v.ip)
	if err != nil {
		return
	}
	defer s.c.Close()
	fini := make(chan struct{})
	defer close(fini)
	go func() {
		t := time.NewTicker(pingSocket)
		defer t.Stop()
		for {
			select {
			case <-v.stop:
				s.c.Close()
				return
			case <-fini:
				return
			case <-t.C:
				s.ecrire(9, nil)
			}
		}
	}()
	lu := time.Now()
	if v.inventorier(b, cle) != nil {
		return
	}
	ecouteIkea.Lock()
	v.connecte = true
	ecouteIkea.Unlock()
	for {
		m, err := s.lire(3 * pingSocket)
		if err != nil {
			return
		}
		var x evenementIkea
		if json.Unmarshal(m, &x) != nil {
			continue
		}
		ecouteIkea.Lock()
		c, connue := ecouteIkea.commandes[x.Data.ID]
		ecouteIkea.Unlock()
		if x.Type == "deviceAdded" || x.Type == "deviceRemoved" || x.Type == "remotePressEvent" && !connue {
			if time.Since(lu) > 10*time.Second { // un nouveau bouton vient d'être ajouté dans l'appli IKEA
				lu = time.Now()
				v.inventorier(b, cle)
				ecouteIkea.Lock()
				c, connue = ecouteIkea.commandes[x.Data.ID]
				ecouteIkea.Unlock()
			}
		}
		if g := x.geste(c); connue && c.cle == cle && g != "" {
			gesteRecu(c.ID, g, time.Now())
		}
	}
}

func (b *boitierIkea) socket(ip string) (*socket, error) {
	t := configTLSIkea(b)
	return ouvrirSocket(hoteIkea(ip), "/v1", b.jeton, t)
}

type evenementIkea struct {
	Type string `json:"type"`
	Data struct {
		ID        string `json:"id"`
		Appui     string `json:"clickPattern"`
		Attributs struct {
			Allume  *bool `json:"isOn"`
			Detecte *bool `json:"isDetected"`
			Ouvert  *bool `json:"isOpen"`
			Fuite   *bool `json:"waterLeakDetected"`
		} `json:"attributes"`
	} `json:"data"`
}

// geste traduit un message ; vide : rien d'utile. Les anciens détecteurs n'annoncent que isOn.
func (x *evenementIkea) geste(c commande) string {
	choix := func(v *bool, oui, non string) string {
		switch {
		case v == nil:
			return ""
		case *v:
			return oui
		}
		return non
	}
	a := x.Data.Attributs
	switch {
	case x.Type == "remotePressEvent" && c.Type == "bouton":
		return appuis[x.Data.Appui]
	case x.Type != "deviceStateChanged":
		return ""
	case c.Type == "bouton":
		return choix(a.Allume, "allume", "eteint")
	case c.Type == "mouvement" && c.detect:
		return choix(a.Detecte, "mouvement", "calme")
	case c.Type == "mouvement":
		return choix(a.Allume, "mouvement", "calme")
	case c.Type == "ouverture":
		return choix(a.Ouvert, "ouvert", "ferme")
	case c.Type == "eau":
		return choix(a.Fuite, "fuite", "sec")
	}
	return ""
}

// inventorier relit la liste des boutons et des capteurs du boîtier.
func (v *veilleIkea) inventorier(b *boitierIkea, cle string) error {
	var l []struct {
		ID        string `json:"id"`
		Type      string `json:"type"`
		Genre     string `json:"deviceType"`
		Joignable bool   `json:"isReachable"`
		Attributs struct {
			Nom     string `json:"customName"`
			Modele  string `json:"model"`
			Bouton  string `json:"switchLabel"`
			Pile    *int   `json:"batteryPercentage"`
			Detecte *bool  `json:"isDetected"`
		} `json:"attributes"`
		Piece struct {
			Nom string `json:"name"`
		} `json:"room"`
	}
	if _, err := b.envoyer("GET", v.ip, "devices", "", nil, &l); err != nil {
		return err
	}
	types := map[string]string{"motionSensor": "mouvement", "occupancySensor": "mouvement", "openCloseSensor": "ouverture", "waterSensor": "eau"}
	neuves := map[string]commande{}
	for _, x := range l {
		t := types[x.Genre]
		if x.Type == "controller" {
			t = "bouton"
		} else if x.Type != "sensor" {
			t = ""
		}
		if t == "" || x.ID == "" || len(x.ID) > 80 || len(neuves) >= 300 {
			continue
		}
		c := commande{ID: x.ID, Nom: court(x.Attributs.Nom), Piece: court(x.Piece.Nom), Modele: court(x.Attributs.Modele), Type: t, Gestes: gestes[t],
			Pile: -1, Joignable: x.Joignable, cle: cle, detect: x.Attributs.Detecte != nil}
		if c.Nom == "" {
			c.Nom = c.Modele
		}
		if e := court(x.Attributs.Bouton); e != "" { // BILRESA : un appareil par touche
			c.Nom += " (" + e + ")"
		}
		if p := x.Attributs.Pile; p != nil && *p >= 0 && *p <= 100 {
			c.Pile = *p
		}
		neuves[x.ID] = c
	}
	e := &ecouteIkea
	e.Lock()
	defer e.Unlock()
	if e.veilles[cle] != v { // arrêtée entre-temps
		return nil
	}
	for id, c := range e.commandes {
		if c.cle == cle {
			delete(e.commandes, id)
		}
	}
	for id, c := range neuves {
		e.commandes[id] = c
	}
	return nil
}

// etatCommandes : ce que l'interface affiche.
func etatCommandes() (l []commande, dernier gesteVu, connecte bool) {
	e := &ecouteIkea
	e.Lock()
	defer e.Unlock()
	l = []commande{}
	for _, c := range e.commandes {
		l = append(l, c)
	}
	sort.Slice(l, func(i, j int) bool { return l[i].Nom+l[i].ID < l[j].Nom+l[j].ID })
	for _, v := range e.veilles {
		connecte = connecte || v.connecte
	}
	return l, e.dernier, connecte
}

// --- Réaction ---

// gesteRecu lance les déclencheurs concernés. Chacun vit de son côté : charger un film peut prendre une minute.
func gesteRecu(id, geste string, now time.Time) {
	mu.Lock()
	lever, coucher := heuresSoleil(now)
	nuit := now.Before(lever) || !now.Before(coucher)
	var l []Declencheur
	for _, d := range cfg.Declencheurs {
		if d.Active && d.Source == id && d.Geste == geste && (nuit || !d.Nuit) {
			l = append(l, d)
		}
	}
	mu.Unlock()
	e := &ecouteIkea
	e.Lock()
	defer e.Unlock()
	e.dernier = gesteVu{id, geste, now}
	for _, d := range l {
		if now.Sub(e.faits[d.ID]) < repetition || e.enCours[d.ID] {
			continue
		}
		e.faits[d.ID], e.enCours[d.ID] = now, true
		go func() {
			defer func() { e.Lock(); delete(e.enCours, d.ID); e.Unlock() }()
			defer rattraper(nil)
			d.executer()
		}()
	}
}

// passages : les lampes qu'un déclencheur a changées pour un moment, et ce qu'elles faisaient avant.
var passages struct {
	sync.Mutex
	l map[string]*passage
}

type passage struct {
	avant *avantEssai
	fin   *time.Timer
	duree time.Duration
}

var minuteDeclencheur = time.Minute // raccourcie dans les tests

func (d *Declencheur) executer() {
	var l []cible
	var ids []string
	mu.Lock()
	tout := true // les lampes montrent déjà ce contenu
	for _, c := range d.Cibles {
		if a := appareilParID(c.Appareil); a != nil {
			ids = append(ids, a.ID)
			tout = tout && a.Allume && (a.Joue == c.Contenu || c.Contenu.Type == "reprendre")
			l = append(l, cible{a: a, contenu: c.Contenu, lumiere: d.Lumiere})
		}
	}
	mu.Unlock()
	if len(l) == 0 {
		return
	}
	if d.Action == "eteindre" || d.Action == "basculer" && tout {
		oublierPassages(ids)
		eteindreListe(ids)
		return
	}
	if d.Duree == 0 {
		oublierPassages(ids)
		jouer(l, false)
		return
	}
	d.passer(l)
}

func oublierPassages(ids []string) {
	passages.Lock()
	defer passages.Unlock()
	for _, id := range ids {
		if p := passages.l[id]; p != nil {
			p.fin.Stop()
			delete(passages.l, id)
		}
	}
}

// passer lance l'effet pour d.Duree minutes. Une nouvelle détection prolonge, sans relancer.
func (d *Declencheur) passer(l []cible) {
	duree := time.Duration(d.Duree) * minuteDeclencheur
	passages.Lock()
	if passages.l == nil {
		passages.l = map[string]*passage{}
	}
	mu.Lock()
	jeu := l[:0]
	pris := map[string]*passage{}
	for _, c := range l {
		p := passages.l[c.a.ID]
		if p != nil && (!c.a.Allume || c.a.Joue != p.avant.essaye) { // changée à la main depuis
			p.fin.Stop()
			p = nil
		}
		meme := c.a.Allume && (c.a.Joue == c.contenu || p != nil && c.contenu.Type == "reprendre")
		if p != nil {
			p.fin.Stop()
		} else if meme { // elle le montrait déjà : rien à lancer, rien à remettre
			delete(passages.l, c.a.ID)
			continue
		} else {
			p = &passage{avant: &avantEssai{a: c.a, joue: c.a.Joue, dernier: c.a.Dernier, texte: c.a.texteJoue, allume: c.a.Allume, lumiere: c.a.Lumiere}}
		}
		p.duree, pris[c.a.ID] = duree, p
		passages.l[c.a.ID] = p
		p.fin = time.AfterFunc(time.Hour, func() {}) // le vrai compte part après le chargement
		if !meme {
			c.date, c.programme = true, true // « Reprendre » garde l'effet d'avant
			jeu = append(jeu, c)
		}
	}
	mu.Unlock()
	passages.Unlock()
	if len(jeu) > 0 {
		jouer(jeu, false)
	}
	passages.Lock()
	defer passages.Unlock()
	mu.Lock()
	defer mu.Unlock()
	for id, p := range pris {
		if passages.l[id] != p {
			continue
		}
		p.avant.essaye = p.avant.a.Joue
		p.fin.Stop()
		p.fin = time.AfterFunc(p.duree, func() {
			passages.Lock()
			if passages.l[id] != p {
				passages.Unlock()
				return
			}
			delete(passages.l, id)
			passages.Unlock()
			rendreEssai([]*avantEssai{p.avant})
		})
	}
}
