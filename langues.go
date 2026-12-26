package main

// Langues : le français sert de clé. L'interface traduit elle-même, y compris les messages du moteur ;
// ici, on ne traduit que ce que Windows affiche (icône près de l'horloge, avertissement au lancement).

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

const texteDepart = "JOYEUX NOEL"

var langues = []string{"fr", "en", "de", "es"}

var mots = sync.OnceValue(func() map[string][3]string {
	m := map[string][3]string{}
	b, _ := ui.ReadFile("ui/langues.json")
	json.Unmarshal(b, &m)
	return m
})

// choisirLangue retient la première langue connue du système, sinon l'anglais.
func choisirLangue(systeme []string) string {
	for _, s := range systeme {
		if len(s) >= 2 && slices.Contains(langues, strings.ToLower(s[:2])) {
			return strings.ToLower(s[:2])
		}
	}
	return "en"
}

var langueSysteme = sync.OnceValue(func() string { return choisirLangue(languesDuSysteme()) })

// langueAffichee : la dernière langue rendue par langueActive, lisible sans verrou.
var langueAffichee atomic.Pointer[string]

// langueActive : le choix de l'utilisateur, ou la langue du système ; mu doit être tenu.
func langueActive() string {
	l := cfg.Langue
	if !slices.Contains(langues, l) {
		l = langueSysteme()
	}
	langueAffichee.Store(&l)
	return l
}

// suivreLangue traduit le texte de départ des rideaux, sauf si l'utilisateur a écrit le sien ; mu doit être tenu.
func suivreLangue(langue string) {
	for _, a := range cfg.Appareils {
		if slices.ContainsFunc(langues, func(l string) bool { return a.Texte == traduire(l, texteDepart) }) {
			a.Texte = traduire(langue, texteDepart)
		}
	}
}

func traduire(langue, s string, v ...string) string {
	if i := slices.Index(langues, langue); i > 0 {
		if t, ok := mots()[s]; ok {
			s = t[i-1]
		}
	}
	for i, x := range v {
		s = strings.ReplaceAll(s, "{"+strconv.Itoa(i)+"}", x)
	}
	return s
}

// surLangue est appelé quand la langue change.
var surLangue = func(langue string) {}

// quitter ferme l'application ; une version plus récente s'en sert pour prendre la place.
var quitter = func() {}
