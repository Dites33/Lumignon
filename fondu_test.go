package main

import (
	"testing"
	"time"
)

func TestFondu(t *testing.T) {
	preparerTest(t)
	f := &fausse{leds: 50, source: "3d", libre: 9000}
	a := brancher(t, f)
	cfg.Regles = []Regle{{ID: "r", Active: true, Jours: [7]bool{true, true, true, true, true, true, true}, Lumiere: 80, Monte: 10, Baisse: 20,
		Cibles: []CibleRegle{{a.ID, Contenu{"effet", "arbre/or"}}}, Plages: fixe("18:00", "23:00")}}
	voir := func(q string, veut float64) {
		t.Helper()
		if tour(instant("2026-12-25 " + q)); f.luminance != veut {
			t.Errorf("%s : %v au lieu de %v", q, f.luminance, veut)
		}
	}
	voir("18:00:00", 1)
	if a.LumiereARendre != 80 || f.mode != "movie" {
		t.Fatalf("début : %d, %s", a.LumiereARendre, f.mode)
	}
	voir("18:05:00", 21)
	voir("18:10:00", 80)
	if a.LumiereARendre != 0 {
		t.Error("fondu fini mais luminosité encore à rendre")
	}
	voir("20:00:00", 80)
	voir("22:50:00", 21)
	charger() // redémarrage pendant le fondu
	a = cfg.Appareils[0]
	a.rejoindre()
	voir("22:55:00", 6)
	voir("23:00:00", 80) // éteinte, et prête à se rallumer normalement
	if f.mode != "off" || a.LumiereARendre != 0 {
		t.Errorf("fin : %s, %d", f.mode, a.LumiereARendre)
	}

	// Un réglage fait ailleurs arrête le fondu.
	demain := func(q string) time.Time { return instant("2026-12-26 " + q) }
	tour(demain("18:00:00"))
	tour(demain("18:05:00"))
	f.luminance = 60
	tour(demain("18:06:00"))
	tour(demain("18:07:00"))
	if f.luminance != 60 {
		t.Errorf("réglage écrasé : %v", f.luminance)
	}
	tour(demain("23:00:00"))
	// Éteinte à la main pendant le fondu : elle reste éteinte, et retrouve sa luminosité.
	tour(instant("2026-12-27 18:00:00"))
	tour(instant("2026-12-27 18:03:00"))
	a.eteindre()
	tour(instant("2026-12-27 18:06:00"))
	if f.mode != "off" || f.luminance != 80 {
		t.Errorf("éteinte à la main : %s, %v", f.mode, f.luminance)
	}
	// Relancée à la main pendant un fondu : luminosité normale, tout de suite.
	tour(instant("2026-12-28 18:00:00"))
	jouer([]cible{{a: a, contenu: Contenu{"effet", "arbre/feu"}}}, false)
	tour(instant("2026-12-28 18:01:00"))
	if f.luminance != 80 {
		t.Errorf("relancée à la main : %v", f.luminance)
	}
}
