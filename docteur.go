package main

// Docteur des lampes : quelques vérifications dans l'ordre où un technicien les ferait, puis la cause probable et le geste
// à essayer. Il ne change rien à la lampe et n'envoie rien hors du réseau local. Ses textes ne contiennent ni adresse, ni
// nom, ni jeton : l'utilisateur peut copier le rapport.

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"syscall"
	"time"
)

type constat struct {
	Etat  string `json:"etat"` // ok, attention, probleme
	Texte string `json:"texte"`
}

type diagnostic struct {
	Etat   string    `json:"etat"`
	Cause  string    `json:"cause"`
	Geste  string    `json:"geste"`
	Aide   bool      `json:"aide"` // montrer aussi le rappel de la marque
	Etapes []constat `json:"etapes"`
}

// dit écrit un texte du docteur ; TestLangues vérifie que chacun est traduit.
func dit(f string, v ...any) string { return fmt.Sprintf(f, v...) }

func (d *diagnostic) note(etat, texte string) { d.Etapes = append(d.Etapes, constat{etat, texte}) }

func (d *diagnostic) conclure(etat, cause, geste string) *diagnostic {
	d.Etat, d.Cause, d.Geste = etat, cause, geste
	return d
}

// Remplacés dans les tests.
var reseauxLocaux, explorer = reseauxDuPC, decouvrir

// reponseLampe : ce que la lampe a répondu.
type reponseLampe struct {
	ok      bool
	allume  bool
	lumiere int
	repris  bool
	err     error
	delai   time.Duration
}

// interroger lit l'état d'une lampe sans rien changer.
func interroger(a *Appareil) (r reponseLampe) {
	var ip, id string
	a.maj(func() { ip, id = a.IP, a.ID })
	debut := time.Now()
	defer func() { r.delai = time.Since(debut) }()
	switch {
	case a.di != nil:
		s, err := a.di.lampe.etat()
		return reponseLampe{ok: err == nil, allume: s.Allume, lumiere: s.Lumiere, repris: s.Repris, err: err}
	case a.Marque == "govee":
		s, ok := a.gv.etat()
		return reponseLampe{ok: ok, allume: s.Allume, lumiere: s.Lumiere}
	}
	t := sonder(ip)
	return reponseLampe{ok: t != nil && t.ID == id}
}

// vivante dit si une machine répond à cette adresse : une connexion refusée en est aussi la preuve.
func vivante(ip string) bool {
	ch := make(chan bool, 4)
	ports := []int{80, 443, portYeelight, 9}
	for _, p := range ports {
		go func() {
			c, err := net.DialTimeout("tcp4", net.JoinHostPort(hoteSeul(ip), strconv.Itoa(p)), 1500*time.Millisecond)
			if err == nil {
				c.Close()
			}
			ch <- err == nil || errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.Errno(10061)) // Windows
		}()
	}
	for range ports {
		if <-ch {
			return true
		}
	}
	return false
}

func dansReseaux(ip string, l []netip.Prefix, ajoutes []string) bool {
	ad, err := netip.ParseAddr(hoteSeul(ip))
	if err != nil {
		return true
	}
	for _, s := range ajoutes {
		if p, err := lireReseau(s); err == nil {
			l = append(l[:len(l):len(l)], p)
		}
	}
	return slices.ContainsFunc(l, func(p netip.Prefix) bool { return p.Contains(ad) })
}

// chercherEncore lance une recherche, ou attend la fin de celle qui est en cours.
func chercherEncore() {
	for debut := time.Now(); time.Since(debut) < 30*time.Second; time.Sleep(200 * time.Millisecond) {
		mu.Lock()
		libre := !rechercheEnCours
		rechercheEnCours = true
		mu.Unlock()
		if libre {
			explorer()
			mu.Lock()
			rechercheEnCours = false
			mu.Unlock()
			return
		}
	}
}

// commencer vérifie ce qui ne dépend pas de la lampe. Vrai : la cause est déjà trouvée.
func (d *diagnostic) commencer(marque string) bool {
	l := reseauxLocaux()
	if len(l) == 0 {
		d.note("probleme", dit("Ce PC n'est relié à aucun réseau local."))
		d.conclure("probleme", dit("Le PC n'est pas sur le réseau de la maison."), dit("Reliez le PC à votre box, par câble ou en Wi-Fi, puis recommencez."))
		return true
	}
	if len(l) > 1 {
		d.note("attention", dit("Ce PC est relié à plusieurs réseaux : un VPN ou une machine virtuelle peut gêner la recherche."))
	} else {
		d.note("ok", dit("Le PC est relié au réseau local."))
	}
	if marque == "govee" {
		if ouvrirEcoute() != nil {
			d.note("probleme", dit("Le port 4002, par lequel les lampes Govee répondent, est pris par un autre programme."))
			d.conclure("probleme", dit("Un autre programme parle déjà aux lampes Govee."), dit("Fermez Govee Desktop ou l'autre programme qui pilote vos lampes Govee, puis recommencez."))
			return true
		}
		d.note("ok", dit("Lumignon peut recevoir les réponses des lampes Govee."))
	}
	return false
}

// examiner cherche pourquoi une lampe connue ne répond pas, ou répond mal.
func examiner(a *Appareil) *diagnostic {
	d := &diagnostic{Etapes: []constat{}}
	var ip string
	a.maj(func() { a.pilote(); ip = a.IP })
	r := interroger(a)
	if r.ok { // la lampe répond : le réseau du PC n'est pas en cause
		d.note("ok", dit("Le PC est relié au réseau local."))
		return d.presente(a, r)
	}
	if d.commencer(a.Marque) {
		return d
	}
	if a.Marque == "govee" && a.gv.arme.Load() {
		d.note("attention", dit("La lampe ne donne pas son état pendant une animation. Certains modèles se taisent, même quand tout va bien."))
		return d.conclure("attention", dit("Rien ne prouve une panne : ce modèle se tait pendant une animation."), dit("Si la lampe ne bouge plus, éteignez-la d'ici, attendez dix secondes, puis relancez l'effet."))
	}
	return d.absente(a, r, ip)
}

func (d *diagnostic) absente(a *Appareil, r reponseLampe, ip string) *diagnostic {
	refus := r.err != nil && r.err != errMuette && r.err != errRefus // jeton refusé, contrôle local coupé : le message dit quoi faire
	if a.Marque == "ikea" && !refus {
		var l lampeIkea
		if err := a.di.lampe.(*ikea).appel("GET", nil, &l); err == nil {
			d.note("ok", dit("La Dirigera répond."))
			d.note("probleme", dit("La Dirigera n'arrive pas à joindre cette lampe."))
			return d.conclure("probleme", dit("La lampe n'a plus de courant, ou elle est trop loin de la Dirigera."), dit("Vérifiez l'interrupteur mural : il doit rester allumé. Sinon, rapprochez la lampe, ou placez une autre lampe ou prise IKEA entre les deux."))
		} else if err == errRefus {
			d.note("ok", dit("La Dirigera répond."))
			return d.conclure("probleme", dit("La Dirigera ne connaît plus cette lampe."), dit("Vérifiez qu'elle est toujours dans l'appli IKEA Home smart. Si elle y a été ajoutée de nouveau, relancez une recherche."))
		}
	}
	if refus && a.Marque != "yeelight" {
		d.note("probleme", dit("L'appareil répond, mais refuse Lumignon."))
		return d.conclure("probleme", dit("L'association a été effacée."), r.err.Error())
	}
	d.note("probleme", dit("La lampe ne répond pas à sa dernière adresse connue."))
	chercherEncore()
	var nouvelle string
	a.maj(func() { nouvelle = a.IP })
	if r = interroger(a); r.ok {
		if nouvelle != ip {
			d.note("ok", dit("Une recherche l'a retrouvée à une autre adresse."))
			return d.conclure("ok", dit("La box avait donné une nouvelle adresse à la lampe. Lumignon l'a retrouvée."), dit("Relancez l'effet. Pour que cela n'arrive plus, réservez une adresse fixe à la lampe dans les réglages de votre box."))
		}
		d.note("ok", dit("Elle répond de nouveau après une recherche."))
		return d.conclure("attention", dit("La liaison est instable : la lampe a répondu au second essai."), dit("Rapprochez la lampe de la box, ou éloignez-la des meubles métalliques et des transformateurs."))
	}
	d.note("probleme", dit("Une recherche sur tout le réseau ne l'a pas retrouvée."))
	mu.Lock()
	ajoutes := slices.Clone(cfg.Reseaux)
	autres, enLigne := 0, 0
	for _, x := range cfg.Appareils {
		if x != a {
			autres++
			if x.EnLigne {
				enLigne++
			}
		}
	}
	mu.Unlock()
	if !dansReseaux(nouvelle, reseauxLocaux(), ajoutes) {
		d.note("probleme", dit("Sa dernière adresse n'est pas sur le réseau de ce PC."))
		return d.conclure("probleme", dit("Le PC et la lampe sont sur deux réseaux différents : Wi-Fi invité, répéteur ou seconde box."), dit("Mettez-les sur le même réseau. Si c'est voulu, ajoutez l'autre réseau dans les réglages, page « Réseau »."))
	}
	if vivante(nouvelle) {
		d.note("attention", dit("Un appareil répond à son adresse, mais pas aux commandes de Lumignon."))
		d.Aide = slices.Contains([]string{"govee", "yeelight", "wiz"}, a.Marque)
		if d.Aide {
			return d.conclure("probleme", dit("Le pilotage local est probablement coupé dans l'appli de la marque."), dit("Activez-le, attendez une minute, puis recommencez."))
		}
		return d.conclure("probleme", dit("La lampe est bloquée, ou un autre appareil a pris son adresse."), dit("Débranchez la lampe dix secondes, rebranchez-la, attendez une minute, puis recommencez."))
	}
	d.note("probleme", dit("Rien ne répond à son adresse."))
	if enLigne == 0 && autres > 0 {
		d.note("attention", dit("Aucune autre lampe ne répond non plus."))
		return d.conclure("probleme", dit("Le problème vient sans doute du réseau ou du PC, pas de cette lampe."), dit("Coupez le VPN, vérifiez que Windows autorise Lumignon sur les réseaux privés, puis redémarrez la box."))
	}
	if enLigne > 0 {
		d.note("ok", dit("Les autres lampes répondent : %d sur %d.", enLigne, autres))
	}
	if a.Marque == "ikea" {
		return d.conclure("probleme", dit("La Dirigera est débranchée ou n'est plus reliée à la box."), dit("Vérifiez son câble et son voyant, attendez une minute, puis recommencez."))
	}
	return d.conclure("probleme", dit("La lampe n'a pas de courant, ou elle a perdu le Wi-Fi."), dit("Vérifiez la prise et l'interrupteur. Débranchez-la dix secondes, rebranchez-la et attendez une minute. Si l'appli de la marque ne la voit pas non plus, il faut la relier de nouveau au Wi-Fi."))
}

func (d *diagnostic) presente(a *Appareil, r reponseLampe) *diagnostic {
	d.note("ok", dit("La lampe répond."))
	// Plusieurs questions de suite : une réponse perdue ou lente trahit un mauvais Wi-Fi.
	perdues, lentes := 0, 0
	for range 4 {
		x := interroger(a)
		if !x.ok {
			perdues++
		} else if x.delai > time.Second {
			lentes++
		}
	}
	signal, connu := force(a)
	faible := connu && signal < -75
	switch {
	case perdues > 0:
		d.note("attention", dit("Réponses perdues : %d sur 4.", perdues))
	case lentes > 1:
		d.note("attention", dit("La lampe met plus d'une seconde à répondre."))
	default:
		d.note("ok", dit("Elle répond vite et sans perte."))
	}
	if faible {
		d.note("attention", dit("Son signal Wi-Fi est faible : %d dBm.", signal))
	} else if connu {
		d.note("ok", dit("Son signal Wi-Fi est correct : %d dBm.", signal))
	}

	if a.Marque == "twinkly" {
		if !a.reserver(3 * time.Second) {
			d.note("ok", dit("Lumignon est en train de charger un effet."))
			return d.conclure("ok", dit("La guirlande est occupée : un effet se charge."), dit("Attendez la fin du chargement. Un grand rideau peut demander une minute."))
		}
		func() {
			defer a.op.Unlock()
			if a.tw.direct.libre() { // pendant la musique, une question couperait les images
				a.maj(func() { a.tw.ip = a.IP })
				var m struct {
					Mode string `json:"mode"`
				}
				r.err = a.tw.appel("GET", "led/mode", nil, &m)
				r.allume = m.Mode != "off"
				var b struct {
					Valeur int    `json:"value"`
					Mode   string `json:"mode"`
				}
				if r.err == nil && a.tw.appel("GET", "led/out/brightness", nil, &b) == nil && b.Mode == "enabled" {
					r.lumiere = b.Valeur
				}
			} else {
				r.allume = true
			}
		}()
		if r.err == errAbsente {
			d.note("attention", dit("La guirlande n'a pas répondu à une commande."))
			return d.conclure("attention", dit("Le Wi-Fi arrive mal jusqu'à la lampe."), dit("Rapprochez-la de la box ou d'un répéteur. Évitez de la poser derrière un radiateur, un miroir ou un appareil électrique."))
		}
		if r.err != nil {
			d.note("probleme", dit("La guirlande refuse les commandes de Lumignon."))
			return d.conclure("probleme", dit("Une autre application la pilote : elle n'accepte qu'une application à la fois."), dit("Fermez l'appli Twinkly sur tous les téléphones, attendez dix secondes, puis relancez l'effet."))
		}
		d.note("ok", dit("La guirlande accepte les commandes de Lumignon."))
	}
	a.maj(func() { a.EnLigne, a.Allume = true, r.allume })
	var c Contenu
	var erreur, code string
	var segments int
	a.maj(func() { c, erreur, code, segments = a.Joue, a.Erreur, a.Code, a.Segments })
	if code == "memoire" {
		d.note("probleme", dit("La mémoire de la guirlande est pleine d'effets venus d'une autre application."))
		return d.conclure("probleme", dit("Le nouvel effet n'a pas de place dans la guirlande."), dit("Sur la page de la guirlande, cliquez sur « Effacer et charger », ou supprimez des effets dans l'appli Twinkly."))
	}
	if !r.allume {
		d.note("attention", dit("Elle est éteinte."))
		return d.conclure("attention", dit("La lampe va bien, elle est seulement éteinte."), dit("Lancez un effet, ou vérifiez vos horaires."))
	}
	if r.lumiere > 0 && r.lumiere < 10 {
		d.note("attention", dit("Sa luminosité est réglée à %d %%.", r.lumiere))
		return d.conclure("attention", dit("La lampe est allumée, mais presque invisible."), dit("Montez la luminosité avec le curseur, ou vérifiez les fondus de vos horaires."))
	}
	if r.repris && (c.Type == "effet" || c.Type == "playlist") {
		d.note("attention", dit("Elle affiche autre chose que l'effet demandé."))
		return d.conclure("attention", dit("Une autre application a repris la lampe."), dit("Fermez l'autre application, puis relancez l'effet."))
	}
	if perdues > 0 || lentes > 1 || faible {
		return d.conclure("attention", dit("Le Wi-Fi arrive mal jusqu'à la lampe."), dit("Rapprochez-la de la box ou d'un répéteur. Évitez de la poser derrière un radiateur, un miroir ou un appareil électrique."))
	}
	if erreur != "" {
		d.note("attention", dit("Le dernier effet demandé n'a pas pu être lancé."))
		return d.conclure("attention", dit("La lampe répond maintenant : le problème était passager."), dit("Relancez l'effet."))
	}
	if a.Marque == "govee" && segments > 0 && (c.Type == "effet" || c.Type == "playlist") {
		d.note("ok", dit("Lumignon l'anime en %d segments.", segments))
		return d.conclure("ok", dit("Tout fonctionne."), dit("Si le ruban reste noir ou si seul un bout s'anime, changez le nombre de segments dans les réglages de la lampe. Essayez d'abord un nombre plus petit."))
	}
	return d.conclure("ok", dit("Tout fonctionne."), dit("Si la lampe n'affiche pas l'effet, relancez-le. Si elle reste figée, débranchez-la dix secondes."))
}

// examinerMarque sert quand la lampe n'est pas dans la liste.
func examinerMarque(marque string) *diagnostic {
	d := &diagnostic{Etapes: []constat{}}
	if d.commencer(marque) {
		return d
	}
	compter := func() (n int) {
		mu.Lock()
		defer mu.Unlock()
		for _, a := range cfg.Appareils {
			if a.Marque == marque {
				n++
			}
		}
		return
	}
	avant := compter()
	chercherEncore()
	if n := compter() - avant; n > 0 {
		d.note("ok", dit("La recherche a trouvé une nouvelle lampe."))
		return d.conclure("ok", dit("La lampe est maintenant dans la liste."), dit("Fermez cette fenêtre, puis choisissez-lui un effet."))
	}
	if slices.ContainsFunc(resteAAssocier(), func(x aAssocier) bool { return x.Marque == marque }) {
		d.note("ok", dit("Un appareil de cette marque attend d'être associé."))
		d.Aide = true
		return d.conclure("attention", dit("Il manque seulement l'association."), dit("Cliquez sur l'appareil sous « À associer », dans la liste des guirlandes."))
	}
	d.note("probleme", dit("La recherche n'a trouvé aucune nouvelle lampe de cette marque."))
	d.Aide = true
	if avant > 0 {
		d.note("ok", dit("D'autres lampes de cette marque sont déjà dans la liste."))
		return d.conclure("probleme", dit("Le réseau laisse passer cette marque : le problème vient plutôt de la lampe."), dit("Vérifiez qu'elle est branchée, et qu'elle marche dans l'appli de sa marque, sur le même Wi-Fi que les autres."))
	}
	return d.conclure("probleme", dit("La lampe est sur un autre réseau, ou son pilotage local est coupé."), dit("Vérifiez que l'appli de la marque la voit, que le PC et la lampe sont sur la même box et hors du Wi-Fi invité, et que Windows autorise Lumignon sur les réseaux privés."))
}

// force lit le signal Wi-Fi, en dBm, pour les marques qui le donnent.
func force(a *Appareil) (int, bool) {
	var ip string
	a.maj(func() { ip = a.IP })
	switch a.Marque {
	case "wled":
		var i struct {
			Wifi struct {
				RSSI int `json:"rssi"`
			} `json:"wifi"`
		}
		_, err := appelJSON("GET", "http://"+ip+"/json/info", nil, &i)
		return i.Wifi.RSSI, err == nil && i.Wifi.RSSI < 0
	case "wiz":
		r, err := demanderWiz(ip, "getPilot", nil)
		return r.Result.RSSI, err == nil && r.Result.RSSI < 0
	}
	return 0, false
}

// reserver attend que la guirlande soit libre ; l'appelant libère a.op.
func (a *Appareil) reserver(attente time.Duration) bool {
	for fin := time.Now().Add(attente); ; time.Sleep(50 * time.Millisecond) {
		if a.op.TryLock() {
			return true
		}
		if time.Now().After(fin) {
			return false
		}
	}
}

func (x *direct) libre() bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.stop == nil {
		return true
	}
	select {
	case <-x.fini:
		return true
	default:
		return false
	}
}
