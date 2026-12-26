package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Une guirlande débranchée est abandonnée après 3 secondes ; un envoi peut durer une minute.
var (
	transport = &http.Transport{DialContext: (&net.Dialer{Timeout: 3 * time.Second}).DialContext, IdleConnTimeout: 30 * time.Second}
	httpCourt = &http.Client{Timeout: 10 * time.Second, CheckRedirect: sansRedirection, Transport: transport}
	httpc     = &http.Client{Timeout: 60 * time.Second, CheckRedirect: sansRedirection, Transport: transport}
)

// pause est raccourcie dans les tests.
var pause = time.Second

// twinkly parle à l'API locale d'une guirlande (/xled/v1).
type twinkly struct {
	ip     string
	rgbw   bool
	source string
	coords []coord
	pret   bool // disposition des LED déjà lue
	jeton  string
	expire time.Time

	direct direct // images envoyées en temps réel
	doux   bool   // mode doux, relevé au début du chargement

	touche, efface bool // le dernier préchargement a coupé l'effet, ou vidé la mémoire
}

var (
	errSession = errors.New("Une autre application a pris la main sur la guirlande. Fermez l'appli Twinkly, puis réessayez.")
	errAbsente = errors.New("La guirlande ne répond pas.")

	errTropPetite = errors.New("La mémoire de la guirlande est trop petite pour tous ces effets.")
)

func (d *twinkly) url(p string) string { return "http://" + d.ip + "/xled/v1/" + p }

func (d *twinkly) requete(method, path string, in any, bin []byte, out any) error {
	var body io.Reader
	ctype := "application/json"
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	} else if bin != nil {
		body, ctype = bytes.NewReader(bin), "application/octet-stream"
	}
	req, err := http.NewRequest(method, d.url(path), body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", ctype)
	if d.jeton != "" {
		req.Header.Set("X-Auth-Token", d.jeton)
	}
	c := httpCourt
	if method != "GET" && (strings.HasPrefix(path, "movies") || path == "playlist") { // écrire dans la mémoire de la guirlande prend du temps
		c = httpc
	}
	res, err := c.Do(req)
	if err != nil {
		return errAbsente
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return errAbsente
	}
	var r struct {
		Code int `json:"code"`
	}
	if json.Unmarshal(raw, &r) != nil || r.Code != 1000 {
		if res.StatusCode == 401 || bytes.Contains(bytes.ToLower(raw), []byte("token")) {
			return errSession
		}
		return fmt.Errorf("La guirlande a refusé « %s » : %s", path, couper(string(raw), 200))
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// connexion ouvre une session ; recommence depuis le début si la guirlande refuse.
func (d *twinkly) connexion() error {
	var err error
	for essai := 1; essai <= 5; essai++ {
		if essai > 1 {
			time.Sleep(time.Duration(min(essai-1, 3)) * pause)
		}
		d.jeton = ""
		ch := make([]byte, 32)
		rand.Read(ch)
		var r struct {
			Jeton   string `json:"authentication_token"`
			Expire  int    `json:"authentication_token_expires_in"`
			Reponse string `json:"challenge-response"`
		}
		if err = d.requete("POST", "login", map[string]string{"challenge": base64.StdEncoding.EncodeToString(ch)}, nil, &r); err != nil {
			if err == errAbsente && essai >= 2 {
				return err
			}
			continue
		}
		d.jeton = r.Jeton
		if r.Expire <= 0 {
			r.Expire = 14400
		}
		d.expire = time.Now().Add(time.Duration(r.Expire-120) * time.Second)
		if err = d.requete("POST", "verify", map[string]string{"challenge-response": r.Reponse}, nil, nil); err == nil {
			return nil
		}
	}
	d.jeton = ""
	return err
}

func (d *twinkly) appel(method, path string, in any, out any) error {
	return d.appelBin(method, path, in, nil, out)
}

// appelBin appelle l'API et se reconnecte si une autre application a pris la session.
func (d *twinkly) appelBin(method, path string, in any, bin []byte, out any) error {
	var err error
	for essai := 1; essai <= 4; essai++ {
		if d.jeton == "" || time.Now().After(d.expire) {
			if err = d.connexion(); err != nil {
				return err
			}
		}
		if err = d.requete(method, path, in, bin, out); err != errSession {
			return err
		}
		d.jeton = ""
	}
	return err
}

// sonder interroge une adresse et renvoie l'appareil s'il s'agit d'une Twinkly.
func sonder(ip string) *Appareil {
	if !adresseLocale(ip) {
		return nil
	}
	d := &twinkly{ip: ip}
	var g struct {
		Nom    string `json:"device_name"`
		LEDs   int    `json:"number_of_led"`
		Modele string `json:"product_code"`
		MAC    string `json:"mac"`
		UUID   string `json:"uuid"`
	}
	c := &http.Client{Timeout: 2500 * time.Millisecond, CheckRedirect: sansRedirection, Transport: transport}
	res, err := c.Get(d.url("gestalt"))
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&g) != nil || g.LEDs < 1 || g.LEDs > 10000 {
		return nil
	}
	id := strings.ToLower(g.MAC)
	if id == "" {
		id = strings.ToLower(g.UUID)
	}
	if id == "" {
		id = ip
	}
	if len(id) > 64 {
		return nil
	}
	a := &Appareil{ID: "tw-" + id, Marque: "twinkly", IP: ip, NomUsine: court(g.Nom), LEDs: g.LEDs, Modele: court(g.Modele), Films: map[string]string{}}
	a.Genre = genreTwinkly(g.Modele, g.Nom, "")
	return a
}

// genreTwinkly devine le type de guirlande ; l'utilisateur peut le corriger.
func genreTwinkly(modele, nom, source string) string {
	m, n := strings.ToUpper(modele), strings.ToLower(nom)
	mots := func(l ...string) bool {
		return slices.ContainsFunc(l, func(x string) bool { return strings.Contains(n, x) })
	}
	for _, g := range prefixesTwinkly { // la référence dit le produit, la disposition dit seulement comment il est posé
		if strings.HasPrefix(m, g[0]) {
			return g[1]
		}
	}
	switch {
	case mots("rideau", "curtain"):
		return "rideau"
	case source == "3d", mots("sapin", "tree"):
		return "arbre"
	case source == "2d":
		return "rideau"
	}
	return "guirlande"
}

// prefixesTwinkly : début de référence et type d'effets, du plus précis au plus général. Une guirlande ordinaire
// (TWS, TWC) n'y est pas : elle peut habiller un sapin comme une façade.
var prefixesTwinkly = [][2]string{{"TWWT", "arbre"}, {"TWW", "rideau"}, {"TWN", "rideau"}, {"TWDJ", "rideau"}, {"TWQ", "rideau"},
	{"TWPL0", "guirlande"}, {"TWI", "guirlande"}, {"TWTT", "guirlande"}, {"TW3R", "guirlande"}, {"TWP", "arbre"}, {"TWT", "arbre"},
	{"TWB", "arbre"}, {"TG", "arbre"}, {"GT", "guirlande"}, {"GD", "guirlande"}, {"TWF", "guirlande"}, {"TWK", "guirlande"}, {"TWD", "guirlande"}, {"TWL", "guirlande"}}

// lire récupère la disposition des LED, la luminosité et l'état en cours.
func (d *twinkly) lire(a *Appareil) {
	s := sonder(d.ip)
	if s == nil || s.ID != a.ID {
		a.maj(func() { a.EnLigne = false })
		return
	}
	if err := d.lireDisposition(a); err != nil {
		a.maj(func() { a.EnLigne, a.Erreur = err != errAbsente, err.Error() })
		return
	}
	var b struct {
		Valeur int    `json:"value"`
		Mode   string `json:"mode"`
	}
	lum := 100
	if d.appel("GET", "led/out/brightness", nil, &b) == nil && b.Mode == "enabled" {
		lum = b.Valeur
	}
	var m struct {
		Mode string `json:"mode"`
	}
	d.appel("GET", "led/mode", nil, &m)
	a.maj(func() {
		a.EnLigne, a.Lumiere = true, lum
		if a.Erreur == errAbsente.Error() || a.Erreur == errSession.Error() {
			a.Erreur = ""
		}
		a.Allume = m.Mode != "off" && m.Mode != ""
		if a.Allume && a.Joue.Type == "" && (m.Mode == "movie" || m.Mode == "playlist") {
			a.Joue = a.Dernier
		}
	})
}

func (d *twinkly) lireDisposition(a *Appareil) error {
	if d.pret {
		return nil
	}
	var g struct {
		Profil string `json:"led_profile"`
	}
	if err := d.appel("GET", "gestalt", nil, &g); err != nil {
		return err
	}
	var l struct {
		Source string  `json:"source"`
		Coords []coord `json:"coordinates"`
	}
	d.source, d.coords = "linear", make([]coord, a.LEDs)
	if err := d.appel("GET", "led/layout/full", nil, &l); err == nil && len(l.Coords) == a.LEDs && coordsSaines(l.Coords) {
		d.source, d.coords = strings.ToLower(l.Source), l.Coords
	} else if err == errAbsente || err == errSession {
		return err
	}
	d.rgbw, d.pret = strings.ToUpper(g.Profil) == "RGBW", true
	a.maj(func() {
		if a.Genre == "guirlande" && len(a.Films) == 0 && a.Dernier.Type == "" {
			a.Genre = genreTwinkly(a.Modele, a.NomUsine, d.source)
		}
	})
	return nil
}

// coordsSaines refuse une disposition absurde : des valeurs énormes donneraient des calculs infinis.
func coordsSaines(l []coord) bool {
	return !slices.ContainsFunc(l, func(c coord) bool {
		return !(max(math.Abs(c.X), math.Abs(c.Y), math.Abs(c.Z)) <= 1e5) // écrit ainsi, NaN est refusé aussi
	})
}

type filmTw struct {
	ID       int    `json:"id"`
	Nom      string `json:"name"`
	UniqueID string `json:"unique_id"`
}

type filmsTw struct {
	Films []filmTw `json:"movies"`
	Libre int      `json:"available_frames"`
}

func (d *twinkly) films() (filmsTw, error) {
	m := filmsTw{Libre: 1 << 30}
	err := d.appel("GET", "movies", nil, &m)
	return m, err
}

func normeID(s string) string { return strings.ToLower(strings.ReplaceAll(s, "-", "")) }

func uuid4() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// signature change dès que le rendu de l'effet changerait.
func (d *twinkly) signature(a *Appareil, e *effet, texte string, fps int) string {
	if e.ID == "rideau/texte" {
		texte = texteNormalise(texte)
	} else {
		texte = ""
	}
	regle := "" // vide pour les réglages d'origine : les films déjà chargés restent bons
	if vit, sat := a.rendu(e); vit != 1 || sat != 1 {
		regle = fmt.Sprint("|", vit, sat)
	}
	serre := "" // les panneaux Matrix ont changé de proportions : eux seuls rechargent leurs films
	if a.Genre == "rideau" && matrice(len(d.coords)) {
		serre = "|serre"
	}
	if d.doux { // seuls les effets calmés changent de film
		vit, _ := a.rendu(e)
		if r := calmer(e, nouvelleForme(a.Genre, d.coords, d.source, a.Inverser, a.Miroir), texte, vit); r.vit != 1 || r.lisser {
			regle += "|doux"
		}
	}
	c, _ := json.Marshal(d.coords)
	h := sha1.Sum([]byte(fmt.Sprint(versionRendu, e.ID, fps, a.Genre, a.Inverser, a.Miroir, texte, d.rgbw, d.source, string(c)) + e.recette + regle + serre))
	return fmt.Sprintf("%x", h[:8])
}

// versionRendu : à augmenter quand le calcul d'un effet change.
const versionRendu = 3

func (d *twinkly) envoyerFilm(a *Appareil, v filmVoulu, f forme, fps int) (filmTw, error) {
	e := v.e
	d.touche = true
	vit, sat := a.rendu(e)
	reel := vit
	if d.doux {
		reel *= calmer(e, f, v.texte, vit).vit
	}
	images := min(30, max(5, int(math.Round(float64(fps)*reel)))) // par seconde : la vitesse ne prend pas plus de mémoire
	bin, nb := filmRegle(e, f, v.texte, d.rgbw, 1, images, vit, sat, d.doux)
	desc := "rgb_raw"
	if d.rgbw {
		desc = "rgbw_raw"
	}
	var err error
	for essai := 1; essai <= 3; essai++ {
		if essai > 1 {
			a.etape("Coupure, nouvel essai : " + e.Nom)
			time.Sleep(pause)
			d.jeton = ""
		}
		uid := uuid4() // en minuscules : le firmware 2.11 refuse les majuscules
		if err = d.appel("POST", "led/mode", map[string]string{"mode": "color"}, nil); err != nil {
			continue
		}
		if err = d.appel("POST", "movies/new", map[string]any{"name": e.film(), "unique_id": uid, "descriptor_type": desc,
			"leds_per_frame": len(f.leds), "frames_number": nb, "fps": images}, nil); err != nil {
			continue
		}
		if err = d.appelBin("POST", "movies/full", nil, bin, nil); err != nil {
			continue
		}
		var m filmsTw
		if m, err = d.films(); err != nil {
			continue
		}
		for _, x := range m.Films {
			if normeID(x.UniqueID) == normeID(uid) {
				return x, nil
			}
		}
		err = errors.New("L'effet envoyé est introuvable dans la guirlande.")
	}
	return filmTw{}, err
}

// prep : comment remplir la mémoire de la guirlande.
type prep struct {
	forcer bool // l'utilisateur accepte d'effacer les effets des autres
	pret   bool // ne rien envoyer : refuser s'il manque un film
	avance bool // la réserve compte autant que l'effet en cours
}

// filmVoulu : un effet, avec son texte s'il en affiche un.
type filmVoulu struct {
	e     *effet
	texte string
}

func filmsVoulus(l ...piste) []filmVoulu {
	var out []filmVoulu
	for _, p := range l {
		for _, e := range p.effets {
			if v := voulirFilm(e, p.texte); !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
	}
	return out
}

func voulirFilm(e *effet, texte string) filmVoulu {
	if e.ID != "rideau/texte" {
		texte = ""
	}
	return filmVoulu{e, texte}
}

func (d *twinkly) couleur(c [3]byte) error {
	return d.appel("POST", "led/color", map[string]int{"red": int(c[0]), "green": int(c[1]), "blue": int(c[2])}, nil)
}

// preparer met les effets dans la guirlande et renvoie la fonction qui les lance.
// La réserve est chargée sans être lancée, pour qu'une date puisse démarrer à la seconde.
func (d *twinkly) preparer(a *Appareil, p piste, reserve []piste, o prep) (func() error, error) {
	if p.couleur != "" {
		c := lireCouleur(p.couleur)
		if k := kelvins(p.couleur); k > 0 {
			c = octets(versLED(blanc(k)))
		}
		return func() error {
			if err := d.couleur(c); err != nil {
				return err
			}
			return d.appel("POST", "led/mode", map[string]string{"mode": "color"}, nil)
		}, nil
	}
	if err := d.lireDisposition(a); err != nil {
		return nil, err
	}
	d.doux = modeDoux.Load()
	f := nouvelleForme(a.Genre, d.coords, d.source, a.Inverser, a.Miroir)
	if p.musique {
		return func() error { return d.lancerMusique(a, f, p.source) }, nil
	}
	if len(p.effets) > 0 && p.effets[0].direct() {
		return func() error { return d.lancerDirect(a, p, f) }, nil
	}
	m, err := d.films()
	if err != nil {
		return nil, err
	}
	presents := map[string]filmTw{}
	for _, x := range m.Films {
		presents[normeID(x.UniqueID)] = x
	}
	connus := map[string]bool{}
	for sig, uid := range a.Films { // on oublie les films effacés ailleurs
		if _, ok := presents[normeID(uid)]; ok {
			connus[normeID(uid)] = true
		} else {
			a.maj(func() { delete(a.Films, sig) })
		}
	}
	choisis := map[filmVoulu]filmTw{}
	// trier retrouve les films déjà présents ; il renvoie les autres et le nombre d'images à envoyer.
	trier := func(l []filmVoulu) (manquants []filmVoulu, besoin int) {
		for _, v := range l {
			trouve := false
			for fps := v.e.FPS; fps >= 6 && !trouve; fps-- {
				if uid, ok := a.Films[d.signature(a, v.e, v.texte, fps)]; ok {
					choisis[v], trouve = presents[normeID(uid)], true
				}
			}
			if !trouve {
				manquants = append(manquants, v)
				besoin += int(math.Round(v.e.duree(v.texte, f) * float64(v.e.FPS)))
			}
		}
		return
	}
	voulus, apres := filmsVoulus(p), filmsVoulus(reserve...)
	if o.avance {
		voulus, apres = filmsVoulus(append([]piste{p}, reserve...)...), nil
	}
	manquants, besoin := trier(voulus)
	if o.pret && len(manquants) > 0 {
		return nil, errPasPret
	}
	if len(manquants) > 0 && (len(m.Films)+len(manquants) > 16 || besoin > m.Libre) && len(m.Films) > 0 {
		autres := len(m.Films) - len(connus)
		if autres > 0 && !o.forcer && !a.FaireDePlace {
			return nil, errMemoire{autres, len(m.Films)}
		}
		a.etape("Libération de la mémoire")
		if err := d.appel("POST", "led/mode", map[string]string{"mode": "color"}, nil); err != nil {
			return nil, err
		}
		d.touche, d.efface = true, true
		d.appel("DELETE", "playlist", nil, nil)
		if err := d.appel("DELETE", "movies", nil, nil); err != nil {
			return nil, err
		}
		a.maj(func() { a.Films = map[string]string{} })
		choisis, presents = map[filmVoulu]filmTw{}, map[string]filmTw{}
		if m, err = d.films(); err != nil {
			return nil, err
		}
		manquants, besoin = trier(voulus)
		// Trop peu de place pour tout : l'effet en cours et le début de la réserve passent d'abord.
		for o.avance && len(voulus) > len(p.effets)+1 && (len(voulus) > 16 || 2*m.Libre < besoin) {
			voulus = voulus[:len(voulus)-1]
			manquants, besoin = trier(voulus)
		}
	}
	envoyer := func(l []filmVoulu, facteur float64) (dernier error) {
		for i, v := range l {
			fps := int(math.Floor(float64(v.e.FPS)*facteur + 1e-9))
			if fps < 6 {
				dernier = errTropPetite
				continue
			}
			a.etape(fmt.Sprintf("%s (%d/%d)", v.e.Nom, i+1, len(l)))
			x, err := d.envoyerFilm(a, v, f, fps)
			if err != nil {
				dernier = err
				if err == errAbsente {
					break
				}
				continue // un effet raté n'empêche pas les autres
			}
			choisis[v] = x
			sig := d.signature(a, v.e, v.texte, fps)
			a.maj(func() { a.Films[sig] = x.UniqueID; enregistrer() })
		}
		return
	}
	// S'il manque de la mémoire, tous les effets perdent un peu de fluidité plutôt qu'un seul.
	dernier := envoyer(manquants, math.Min(1, float64(m.Libre)/math.Max(1, float64(besoin))))
	if len(apres) > 0 && dernier == nil { // la réserve n'est chargée ici que si elle tient sans rien effacer
		if reste, images := trier(apres); len(reste) > 0 {
			if m, err := d.films(); err == nil && len(m.Films)+len(reste) <= 16 && images <= m.Libre {
				envoyer(reste, 1)
			}
		}
	}
	if len(p.effets) == 0 { // préchargement sans effet en cours
		return nil, dernier
	}
	type entree struct {
		UniqueID string `json:"unique_id"`
		Duree    int    `json:"duration"`
	}
	var entrees []entree
	var premier filmTw
	for i, e := range p.effets {
		x, ok := choisis[voulirFilm(e, p.texte)]
		if !ok {
			if len(entrees) > 0 { // on garde la synchronisation avec les autres guirlandes
				entrees[len(entrees)-1].Duree += p.secondes[i]
			}
			continue
		}
		if len(entrees) == 0 {
			premier = x
		}
		entrees = append(entrees, entree{x.UniqueID, p.secondes[i]})
	}
	if len(entrees) == 0 {
		if dernier == nil {
			dernier = errors.New("Aucun effet n'a pu être chargé.")
		}
		return nil, dernier
	}
	a.etape("Prêt")
	if !o.avance {
		dernier = nil // une playlist joue ce qui a pu être chargé
	}
	return func() error {
		if len(entrees) == 1 {
			if err := d.appel("POST", "movies/current", map[string]int{"id": premier.ID}, nil); err != nil {
				return err
			}
			return d.appel("POST", "led/mode", map[string]string{"mode": "movie"}, nil)
		}
		d.appel("DELETE", "playlist", nil, nil)
		if err := d.appel("POST", "playlist", map[string]any{"entries": entrees}, nil); err != nil {
			return err
		}
		return d.appel("POST", "led/mode", map[string]string{"mode": "playlist"}, nil)
	}, dernier
}

// precharger met les films d'une date dans la guirlande, puis remet ce qu'elle faisait.
// Le chargement coupe l'effet en cours : il a donc lieu bien avant l'heure.
func (d *twinkly) precharger(a *Appareil, reserve []piste) error {
	a.op.Lock()
	defer a.op.Unlock()
	defer a.etape("")
	var avant, film struct {
		Mode string `json:"mode"`
		ID   int    `json:"id"`
	}
	if err := d.appel("GET", "led/mode", nil, &avant); err != nil {
		return err
	}
	connu := avant.Mode == "movie" && d.appel("GET", "movies/current", nil, &film) == nil
	var p piste
	mu.Lock()
	if (avant.Mode == "movie" || avant.Mode == "playlist") && a.Joue.Type != "" {
		p, _ = preparerPiste(a, a.Joue)
		if p.texte = a.texteJoue; p.texte == "" {
			p.texte = a.Texte
		}
	}
	mu.Unlock()
	d.touche, d.efface = false, false
	lancer, err := d.preparer(a, p, reserve, prep{avance: true})
	if !d.touche {
		var em errMemoire
		if errors.As(err, &em) {
			a.maj(func() { a.Erreur, a.Code = err.Error(), "memoire" })
		}
		return err
	}
	if d.efface && lancer == nil && (avant.Mode == "movie" || avant.Mode == "playlist") && len(reserve) > 0 {
		// L'effet en cours est introuvable, sa playlist a pu être supprimée : jouer déjà celui de la date.
		lancer, _ = d.preparer(a, reserve[len(reserve)-1], nil, prep{pret: true})
		if lancer == nil {
			avant.Mode = "off"
		}
	}
	switch {
	case d.efface && lancer != nil:
		lancer()
	case connu && !d.efface:
		d.appel("POST", "movies/current", map[string]int{"id": film.ID}, nil)
		fallthrough
	default:
		if avant.Mode != "" {
			d.appel("POST", "led/mode", map[string]string{"mode": avant.Mode}, nil)
		}
	}
	return err
}

// --- Détection ---

func chercherTwinkly(reseaux []string) []*Appareil {
	ips := make(chan string, 512)
	var wg sync.WaitGroup

	// 1. Diffusion UDP (port 5555)
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{})
		if err != nil {
			return
		}
		defer conn.Close()
		msg := append([]byte{1}, "discover"...)
		for _, b := range broadcasts() {
			conn.WriteToUDP(msg, &net.UDPAddr{IP: b, Port: 5555})
		}
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 256)
		for {
			n, de, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if n >= 6 && string(buf[4:6]) == "OK" {
				ips <- de.IP.String() // pas l'adresse écrite dans le message : elle pourrait désigner n'importe qui
			}
		}
	}()

	// 2. Balayage des sous-réseaux (si la diffusion est filtrée)
	nets := reseauxDuPC()
	for _, r := range reseaux {
		if p, err := lireReseau(r); err == nil {
			nets = append(nets, p)
		}
	}
	vus := map[string]bool{}
	sem := make(chan struct{}, 64)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, n := range nets {
			for _, ip := range adresses(n) {
				if vus[ip] {
					continue
				}
				vus[ip] = true
				wg.Add(1)
				sem <- struct{}{}
				go func() {
					defer wg.Done()
					defer func() { <-sem }()
					if conn, err := (&net.Dialer{Timeout: 400 * time.Millisecond}).Dial("tcp", ip+":80"); err == nil {
						conn.Close()
						ips <- ip
					}
				}()
			}
		}
	}()
	go func() { wg.Wait(); close(ips) }()

	var l []string
	deja := map[string]bool{}
	for ip := range ips {
		if !deja[ip] && len(l) < trouveesMax {
			deja[ip] = true
			l = append(l, ip)
		}
	}
	return chacun(l, func(ip string) *Appareil {
		if a := sonder(ip); a != nil {
			return a
		}
		return sonderWled(ip) // même port, même balayage
	})
}

// trouveesMax : un réseau hostile ne doit pas faire ouvrir des milliers de connexions.
const trouveesMax = 4000

func broadcasts() []net.IP {
	r := []net.IP{net.IPv4bcast}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				if ip := n.IP.To4(); ip != nil {
					b := make(net.IP, 4)
					for k := range b {
						b[k] = ip[k] | ^n.Mask[len(n.Mask)-4+k]
					}
					r = append(r, b)
				}
			}
		}
	}
	return r
}
