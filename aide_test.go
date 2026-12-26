package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// L'aide dit la même chose dans les quatre langues : mêmes pages, mêmes blocs, mêmes boutons cités, et ses captures existent.
func TestAide(t *testing.T) {
	js, _ := ui.ReadFile("ui/app.js")
	forme := func(l string) (blocs, boutons []string) {
		b, err := ui.ReadFile("ui/aide/" + l + ".md")
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range strings.Split(string(b), "\n") {
			bloc := regexp.MustCompile(`^(#+|!\w+|>|-|\d+\.)? ?`).FindStringSubmatch(x)[1]
			if bloc == "##" {
				p := strings.Split(x, " | ")
				if len(p) != 3 {
					t.Fatalf("%s : titre incomplet : %s", l, x)
				}
				bloc = p[0] + "|" + p[2]
			}
			blocs = append(blocs, bloc)
			if strings.HasPrefix(bloc, "!") {
				if _, err := ui.ReadFile("ui/aide/" + l + "/" + bloc[1:] + ".webp"); err != nil {
					t.Errorf("%s : capture absente : %s", l, bloc)
				}
			}
			for _, m := range regexp.MustCompile(`\[\[(.+?)\]\]`).FindAllStringSubmatch(x, -1) {
				boutons = append(boutons, m[1])
				if _, ok := mots()[m[1]]; !ok {
					t.Errorf("%s : bouton inconnu : %s", l, m[1])
				}
			}
		}
		return
	}
	blocs, boutons := forme("fr")
	for _, b := range blocs {
		if i := strings.Index(b, "|"); i > 0 {
			ecran, _, _ := strings.Cut(b[i+1:], ":")
			if !strings.Contains(string(js), ecran+": vue") {
				t.Errorf("écran inconnu : %s", b)
			}
		}
	}
	for _, l := range []string{"en", "de", "es"} {
		b, k := forme(l)
		if !slices.Equal(b, blocs) {
			for i := range min(len(b), len(blocs)) {
				if b[i] != blocs[i] {
					t.Errorf("%s, ligne %d : %q au lieu de %q", l, i+1, b[i], blocs[i])
					break
				}
			}
		}
		if !slices.Equal(k, boutons) {
			t.Errorf("%s ne cite pas les mêmes boutons que le français : %v / %v", l, k, boutons)
		}
	}
}
