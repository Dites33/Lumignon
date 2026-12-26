package main

// Lampes IKEA (TRÅDFRI, KAJPLATS, JETSTRÖM…), par le boîtier Dirigera : HTTPS 8443, jeton obtenu en appuyant sur le bouton
// du boîtier. Le boîtier relaie chaque ordre par radio : une lampe ne reçoit une couleur que toutes les 2 secondes au mieux,
// avec un fondu, et une lampe blanche garde un blanc fixe. Protocole non documenté par IKEA ; sources : les projets libres
// dirigera de Leggin (Python) et de lpgera (JavaScript).

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ikea struct {
	d *directe

	mu sync.Mutex
	l  lampeIkea // dernier état lu : dit ce que la lampe sait faire
}

type lampeIkea struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Joignable bool   `json:"isReachable"`
	Attributs struct {
		Nom     string  `json:"customName"`
		Modele  string  `json:"model"`
		Allume  bool    `json:"isOn"`
		Lumiere int     `json:"lightLevel"`
		TempA   float64 `json:"colorTemperatureMin"` // la plus froide ou la plus chaude selon les modèles
		TempB   float64 `json:"colorTemperatureMax"`
	} `json:"attributes"`
	Capacites struct {
		Recoit []string `json:"canReceive"`
	} `json:"capabilities"`
}

func (l *lampeIkea) sait(quoi string) bool { return slices.Contains(l.Capacites.Recoit, quoi) }

func (l *lampeIkea) couleur() bool { return l.sait("colorHue") && l.sait("colorSaturation") }

// blancs donne les températures possibles, en kelvins. Certaines KAJPLATS annoncent leurs bornes en mireds.
func (l *lampeIkea) blancs() (bas, haut int) {
	k := func(v float64) float64 {
		if v > 0 && v < 1000 {
			return 1e6 / v
		}
		return v
	}
	a, b := k(l.Attributs.TempA), k(l.Attributs.TempB)
	if a <= 0 || b <= 0 {
		return 2200, 4000
	}
	return int(math.Ceil(min(a, b))), int(max(a, b))
}

func (l *lampeIkea) valide() bool {
	return l.Type == "light" && l.ID != "" && len(l.ID) <= 80 && l.sait("isOn")
}

func (l *lampeIkea) appareil(ip, cle string) *Appareil {
	nom := court(l.Attributs.Nom)
	if nom == "" {
		nom = "IKEA"
	}
	return &Appareil{ID: "ik-" + l.ID, Marque: "ikea", IP: ip, NomUsine: nom, Modele: court(l.Attributs.Modele), Genre: "guirlande", Cle: cle, Blanc: !l.couleur()}
}

// --- Boîtier ---

// racineIkea signe les certificats des boîtiers Dirigera.
const racineIkea = `-----BEGIN CERTIFICATE-----
MIICGDCCAZ+gAwIBAgIUdfH0KDnENv/dEcxH8iVqGGGDqrowCgYIKoZIzj0EAwMw
SzELMAkGA1UEBhMCU0UxGjAYBgNVBAoMEUlLRUEgb2YgU3dlZGVuIEFCMSAwHgYD
VQQDDBdJS0VBIEhvbWUgc21hcnQgUm9vdCBDQTAgFw0yMTA1MjYxOTAxMDlaGA8y
MDcxMDUxNDE5MDEwOFowSzELMAkGA1UEBhMCU0UxGjAYBgNVBAoMEUlLRUEgb2Yg
U3dlZGVuIEFCMSAwHgYDVQQDDBdJS0VBIEhvbWUgc21hcnQgUm9vdCBDQTB2MBAG
ByqGSM49AgEGBSuBBAAiA2IABIDRUvKGFMUu2zIhTdgfrfNcPULwMlc0TGSrDLBA
oTr0SMMV4044CRZQbl81N4qiuHGhFzCnXapZogkiVuFu7ZqSslsFuELFjc6ZxBjk
Kmud+pQM6QQdsKTE/cS06dA+P6NCMEAwDwYDVR0TAQH/BAUwAwEB/zAdBgNVHQ4E
FgQUcdlEnfX0MyZA4zAdY6CLOye9wfwwDgYDVR0PAQH/BAQDAgGGMAoGCCqGSM49
BAMDA2cAMGQCMG6mFIeB2GCFch3r0Gre4xRH+f5pn/bwLr9yGKywpeWvnUPsQ1KW
ckMLyxbeNPXdQQIwQc2YZDq/Mz0mOkoheTUWiZxK2a5bk0Uz1XuGshXmQvEg5TGy
2kVHW/Mz9/xwpy4u
-----END CERTIFICATE-----`

var (
	portIkea         = 8443
	pasIkea          = 2 * time.Second        // entre deux couleurs d'une même lampe
	ecartIkea        = 250 * time.Millisecond // entre deux couleurs envoyées au boîtier, toutes lampes confondues
	attenteIkea      = time.Minute            // le boîtier accepte l'association pendant ce temps
	autoriteIkea     = x509.NewCertPool()
	boitiersIkeaMu   sync.Mutex
	boitiersIkea     = map[string]*boitierIkea{} // par clé
	associationIkeaM sync.Mutex
)

func init() { autoriteIkea.AppendCertsFromPEM([]byte(racineIkea)) }

// boitierIkea est partagé par toutes ses lampes. La clé conservée réunit le jeton et l'empreinte du certificat vu à l'association.
type boitierIkea struct {
	jeton  string
	client *http.Client

	mu        sync.Mutex
	empreinte string
	prochain  time.Time
}

func (b *boitierIkea) cle() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.jeton + "|" + b.empreinte
}

// verifier refuse un appareil qui se ferait passer pour le boîtier : le jeton ne part que vers un certificat signé par IKEA,
// ou vers celui vu à l'association si IKEA change d'autorité.
func (b *boitierIkea) verifier(s tls.ConnectionState) error {
	if len(s.PeerCertificates) == 0 {
		return errMuette
	}
	c := s.PeerCertificates[0]
	inter := x509.NewCertPool()
	for _, x := range s.PeerCertificates[1:] {
		inter.AddCert(x)
	}
	h := sha256.Sum256(c.RawSubjectPublicKeyInfo)
	e := hex.EncodeToString(h[:])
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.empreinte == "" {
		b.empreinte = e // association : l'utilisateur vient d'appuyer sur le bouton
		return nil
	}
	if b.empreinte == e {
		return nil
	}
	_, err := c.Verify(x509.VerifyOptions{Roots: autoriteIkea, Intermediates: inter, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}})
	return err
}

func nouveauBoitierIkea(cle string) *boitierIkea {
	b := &boitierIkea{}
	b.jeton, b.empreinte, _ = strings.Cut(cle, "|")
	b.client = &http.Client{Timeout: 5 * time.Second, CheckRedirect: sansRedirection, Transport: &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
		TLSHandshakeTimeout: 4 * time.Second,
		TLSClientConfig:     configTLSIkea(b),
		MaxConnsPerHost:     4,
		IdleConnTimeout:     3 * time.Second, // le boîtier ferme les connexions inactives après 5 s environ
	}}
	return b
}

// configTLSIkea : le nom du certificat ne correspond pas à l'adresse, la vérification se fait dans verifier.
func configTLSIkea(b *boitierIkea) *tls.Config {
	return &tls.Config{InsecureSkipVerify: true, VerifyConnection: b.verifier}
}

func hoteIkea(ip string) string { return net.JoinHostPort(ip, strconv.Itoa(portIkea)) }

func boitierDe(cle string) *boitierIkea {
	boitiersIkeaMu.Lock()
	defer boitiersIkeaMu.Unlock()
	b := boitiersIkea[cle]
	if b == nil {
		b = nouveauBoitierIkea(cle)
		boitiersIkea[cle] = b
	}
	return b
}

// attendreTour répartit les couleurs dans le temps, pour ne pas saturer la radio. Faux si l'animation s'arrête.
func (b *boitierIkea) attendreTour(stop chan struct{}) bool {
	b.mu.Lock()
	t := time.Now()
	if b.prochain.After(t) {
		t = b.prochain
	}
	b.prochain = t.Add(ecartIkea)
	b.mu.Unlock()
	return patienter(time.Until(t), stop)
}

func patienter(d time.Duration, stop chan struct{}) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-stop:
		return false
	case <-t.C:
		return true
	}
}

func (b *boitierIkea) envoyer(methode, ip, chemin, genre string, corps []byte, out any) (int, error) {
	req, err := http.NewRequest(methode, "https://"+hoteIkea(ip)+"/v1/"+chemin, bytes.NewReader(corps))
	if err != nil {
		return 0, err
	}
	if len(corps) > 0 {
		req.Header.Set("Content-Type", genre)
	}
	if b.jeton != "" {
		req.Header.Set("Authorization", "Bearer "+b.jeton)
	}
	res, err := b.client.Do(req)
	if err != nil {
		return 0, errMuette
	}
	defer res.Body.Close()
	r, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return 0, errMuette
	}
	if res.StatusCode/100 != 2 || out != nil && json.Unmarshal(r, out) != nil {
		return res.StatusCode, errRefus
	}
	return res.StatusCode, nil
}

func (b *boitierIkea) lampes(ip string) ([]lampeIkea, error) {
	var l []lampeIkea
	if _, err := b.envoyer("GET", ip, "devices", "", nil, &l); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(l, func(x lampeIkea) bool { return !x.valide() }), nil
}

// --- Lampe ---

func (k *ikea) appel(methode string, corps []byte, out any) error {
	id := strings.TrimPrefix(k.d.id, "ik-")
	code, err := boitierDe(k.d.jeton()).envoyer(methode, k.d.adresse(), "devices/"+url.PathEscape(id), "application/json", corps, out)
	if code == 401 || code == 403 {
		return errors.New("La Dirigera ne reconnaît plus Lumignon. Associez-la de nouveau avec le bouton « + ».")
	}
	return err
}

// regler change des attributs ; fondu est la durée du passage, 0 pour un changement immédiat.
func (k *ikea) regler(attributs map[string]any, fondu time.Duration) error {
	o := map[string]any{"attributes": attributs}
	if fondu > 0 {
		o["transitionTime"] = fondu.Milliseconds()
	}
	b, _ := json.Marshal([]any{o})
	return k.appel("PATCH", b, nil)
}

func (k *ikea) lampe() lampeIkea { k.mu.Lock(); defer k.mu.Unlock(); return k.l }

func (k *ikea) etat() (etatLampe, error) {
	var l lampeIkea
	if err := k.appel("GET", nil, &l); err != nil {
		return etatLampe{}, err
	}
	if !l.valide() || "ik-"+l.ID != k.d.id {
		return etatLampe{}, errMuette
	}
	k.mu.Lock()
	k.l = l
	k.mu.Unlock()
	if !l.Joignable { // interrupteur mural coupé, ou lampe trop loin
		return etatLampe{}, errMuette
	}
	s := etatLampe{Allume: l.Attributs.Allume, Zones: zones{n: 1}}
	if l.sait("lightLevel") {
		s.Lumiere = l.Attributs.Lumiere
	}
	return s, nil
}

func (k *ikea) allumer(on bool) error { return k.regler(map[string]any{"isOn": on}, 0) }

func (k *ikea) lumiere(v int) error {
	if l := k.lampe(); l.ID != "" && !l.sait("lightLevel") {
		return nil // prise ou lampe sans variateur
	}
	return k.regler(map[string]any{"lightLevel": min(max(v, 1), 100)}, 0)
}

func (k *ikea) fixe(c [3]byte, kelvin int) error {
	q := px{float64(c[0]), float64(c[1]), float64(c[2])}
	l := k.lampe()
	if kelvin == 0 && l.couleur() {
		return k.regler(couleurIkea(k.d.teindre(q)), 0)
	}
	if l.sait("colorTemperature") {
		if kelvin == 0 {
			kelvin = kelvinsProches(k.d.teindre(q))
		}
		bas, haut := l.blancs()
		return k.regler(map[string]any{"colorTemperature": min(max(kelvin, bas), haut)}, 0)
	}
	if l.couleur() {
		return k.regler(couleurIkea(q), 0)
	}
	return nil // un seul blanc : la lampe est déjà allumée
}

func couleurIkea(q px) map[string]any {
	h, s := teinteVivacite(q)
	return map[string]any{"colorHue": math.Round(h*3590) / 10, "colorSaturation": math.Round(s*1000) / 1000}
}

// kelvinsProches choisit le blanc le plus proche d'une couleur : chaud pour les rouges et les ors, froid pour les bleus.
func kelvinsProches(q px) int {
	chaleur := func(q px) float64 { return (q[0] - q[2]) / max(q[0], q[1], q[2], 1) }
	but, mieux, ecart := chaleur(couleurGovee(q)), blancMin, math.Inf(1)
	for k := blancMin; k <= blancMax; k += 100 {
		if e := math.Abs(chaleur(blanc(k)) - but); e < ecart {
			mieux, ecart = k, e
		}
	}
	return mieux
}

// ouvrir suit la couleur moyenne de l'effet. La luminosité reste celle qu'on a réglée : c'est une ambiance, pas une guirlande.
func (k *ikea) ouvrir() (flux, error) {
	l, b := k.lampe(), boitierDe(k.d.jeton())
	if !l.couleur() && !l.sait("colorTemperature") {
		return flux{cadence: 1, montrer: func([]px) {}, fermer: func() {}}, nil
	}
	var m sync.Mutex
	var somme px
	stop, fini := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(fini)
		pas := pasIkea
		if !l.couleur() {
			pas *= 15 // un blanc qui change sans cesse gênerait dans une pièce
		}
		var avant map[string]any
		dernier := time.Time{}
		for attente := pasIkea / 8; patienter(attente, stop); {
			attente = pas
			if !b.attendreTour(stop) {
				return
			}
			m.Lock()
			q := somme
			somme = px{}
			m.Unlock()
			if max(q[0], q[1], q[2]) <= 0 {
				attente = pasIkea / 4 // passage noir : la couleur d'avant reste
				continue
			}
			var o map[string]any
			if l.couleur() {
				o = couleurIkea(q)
			} else {
				bas, haut := l.blancs()
				o = map[string]any{"colorTemperature": min(max(kelvinsProches(q), bas), haut)}
			}
			if pareil(avant, o) {
				continue
			}
			fondu := pasIkea // plus long quand beaucoup de lampes attendent leur tour
			if d := time.Since(dernier); !dernier.IsZero() && l.couleur() {
				fondu = min(max(d, pasIkea), 10*time.Second)
			}
			if k.regler(o, fondu) == nil {
				avant, dernier = o, time.Now()
			}
		}
	}()
	return flux{cadence: 5, montrer: func(p []px) {
		m.Lock()
		ajoute(&somme, couleurGovee(p[0]), 1)
		m.Unlock()
	}, fermer: func() { close(stop); <-fini }}, nil
}

// pareil : un écart trop petit pour se voir ne mérite pas un ordre radio.
func pareil(a, b map[string]any) bool {
	if a == nil {
		return false
	}
	if t, ok := b["colorTemperature"].(int); ok {
		u, _ := a["colorTemperature"].(int)
		return math.Abs(float64(t-u)) < 100
	}
	h1, _ := a["colorHue"].(float64)
	h2, _ := b["colorHue"].(float64)
	s1, _ := a["colorSaturation"].(float64)
	s2, _ := b["colorSaturation"].(float64)
	d := math.Abs(h1 - h2)
	return min(d, 360-d)*max(s1, s2) < 2 && math.Abs(s1-s2) < 0.02
}

// --- Recherche et association ---

// questionIkea : requête mDNS « qui offre _ihsp._tcp.local ? », avec réponse directe.
var questionIkea = append([]byte{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0}, "\x05_ihsp\x04_tcp\x05local\x00\x00\x0c\x80\x01"...)

// chercherIkea relit les boîtiers associés, même s'ils ont changé d'adresse, et signale les autres.
func chercherIkea(ips, reseaux []string) []*Appareil {
	mu.Lock()
	connus := map[string]string{} // clé -> adresse
	for _, a := range cfg.Appareils {
		if a.Marque == "ikea" && a.Cle != "" {
			connus[a.Cle] = a.IP
		}
	}
	mu.Unlock()
	slices.Sort(ips) // une fois par boîtier, pas par lampe
	ips = slices.Compact(ips)
	vus := repondants(crier(5353, "224.0.0.251", questionIkea, ips, reseaux, delaiCherche), func(b []byte) bool {
		return len(b) > 12 && b[2]&0x80 != 0 && bytes.Contains(b, []byte("\x05_ihsp\x04_tcp"))
	})
	var out []*Appareil
	for cle, ip := range connus {
		for _, x := range append([]string{ip}, vus...) {
			l, err := boitierDe(cle).lampes(x)
			if err != nil {
				continue
			}
			for i := range l {
				out = append(out, l[i].appareil(x, cle))
			}
			vus = slices.DeleteFunc(vus, func(y string) bool { return y == x })
			break
		}
	}
	slices.Sort(vus)
	poserAAssocier("ikea", vus)
	return out
}

// associerIkea demande un code au boîtier, puis attend que l'utilisateur appuie sur le bouton. Toutes ses lampes sont rendues.
func associerIkea(ip string) ([]*Appareil, error) {
	if !associationIkeaM.TryLock() {
		return nil, errors.New("Une association est déjà en cours. Appuyez sur le bouton de la Dirigera.")
	}
	defer associationIkeaM.Unlock()
	alea := make([]byte, 96)
	rand.Read(alea)
	preuve := base64.RawURLEncoding.EncodeToString(alea)
	defi := sha256.Sum256([]byte(preuve))
	b := nouveauBoitierIkea("")
	var r struct {
		Code  string `json:"code"`
		Jeton string `json:"access_token"`
	}
	q := url.Values{"audience": {"homesmart.local"}, "response_type": {"code"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(defi[:])}, "code_challenge_method": {"S256"}}
	if _, err := b.envoyer("GET", ip, "oauth/authorize?"+q.Encode(), "", nil, &r); err != nil || r.Code == "" {
		return nil, errors.New("Aucune Dirigera ne répond à cette adresse.")
	}
	f := url.Values{"code": {r.Code}, "name": {"Lumignon"}, "grant_type": {"authorization_code"}, "code_verifier": {preuve}}
	for fin := time.Now().Add(attenteIkea); r.Jeton == ""; {
		if time.Now().After(fin) {
			return nil, errors.New("Le bouton de la Dirigera n'a pas été vu. Cliquez de nouveau sur Associer, puis appuyez une fois sur le bouton du boîtier dans la minute.")
		}
		time.Sleep(attenteIkea / 60)
		b.envoyer("POST", ip, "oauth/token", "application/x-www-form-urlencoded", []byte(f.Encode()), &r)
	}
	if len(r.Jeton) > 4096 || strings.ContainsAny(r.Jeton, "|\r\n") {
		return nil, errRefus
	}
	b.jeton = r.Jeton
	cle := b.cle()
	boitiersIkeaMu.Lock()
	boitiersIkea[cle] = b
	boitiersIkeaMu.Unlock()
	l, err := b.lampes(ip)
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, errors.New("La Dirigera est associée, mais elle ne connaît aucune lampe. Ajoutez-les d'abord dans l'appli IKEA Home smart.")
	}
	var out []*Appareil
	for i := range l {
		out = append(out, l[i].appareil(ip, cle))
	}
	retirerAAssocier("ikea", ip)
	return out, nil
}
