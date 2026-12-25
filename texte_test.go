package main

import "testing"

func TestTexteNormalise(t *testing.T) {
	for s, veut := range map[string]string{
		"Joyeux Noël !":        "JOYEUX NOEL !",
		"¡Próspero año, José!": "PROSPERO ANO, JOSE!",
		"Fröhliche Grüße":      "FROHLICHE GRUSSE",
		"L’été… 50 % «ici»":    "L'ETE... 50 % \"ICI\"",
		"Szczęśliwego":         "SZCZESLIWEGO",
		"Léa ❤️ Tom":           "LEA \x03 TOM",
		"100 €":                "100  ",
		"   ":                  "JOYEUX NOEL",
	} {
		if n := texteNormalise(s); n != veut {
			t.Errorf("%q donne %q au lieu de %q", s, n, veut)
		}
	}
}

func TestTexteSuitLangue(t *testing.T) {
	preparerTest(t)
	mu.Lock()
	defer mu.Unlock()
	cfg.Appareils = []*Appareil{{ID: "a", Texte: "JOYEUX NOEL"}, {ID: "b", Texte: "Vive nous"}}
	for _, l := range [][2]string{{"en", "MERRY CHRISTMAS"}, {"es", "FELIZ NAVIDAD"}, {"fr", "JOYEUX NOEL"}} {
		suivreLangue(l[0])
		if cfg.Appareils[0].Texte != l[1] || cfg.Appareils[1].Texte != "Vive nous" {
			t.Errorf("%s : %q, %q", l[0], cfg.Appareils[0].Texte, cfg.Appareils[1].Texte)
		}
	}
}
