package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"
)

func listeTest(n int) Inventaire {
	v := Inventaire{Nom: "Atelier"}
	for i := range n {
		v.Articles = append(v.Articles, Article{Code: fmt.Sprintf("SN%04d", i+1), Nom: "Poste"})
	}
	return v
}

func TestInventaire(t *testing.T) {
	preparerTest(t)
	h := routes()
	poster := func(corps any) (int, map[string]any) {
		b, _ := json.Marshal(corps)
		r := httptest.NewRequest("POST", "http://127.0.0.1/api/inventaire", bytes.NewReader(b))
		r.Header.Set("X-Lumignon", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var m map[string]any
		json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}
	l := listeTest(3)
	l.Articles = append(l.Articles, Article{Code: "SN0001"}, Article{Code: "4712"}, Article{Code: "  "})
	code, m := poster(map[string]any{"action": "garder", "liste": l})
	if code != 200 || len(m["liste"].(map[string]any)["articles"].([]any)) != 5 {
		t.Fatal(code, m)
	}
	id := m["liste"].(map[string]any)["id"].(string)
	lire := func(c string) (string, float64) {
		code, m := poster(map[string]any{"action": "lire", "liste": map[string]any{"id": id}, "code": c})
		if code != 200 {
			t.Fatal(m)
		}
		return m["resultat"].(string), m["rang"].(float64)
	}
	for _, x := range []struct {
		code, veut string
		rang       float64
	}{{"sn0001 ", "ok", 0}, {"SN0001", "ok", 3}, {"SN0001", "deja", 3}, {"X", "inconnu", -1}, {"'è&é", "ok", 4}} { // le dernier : 4712 lu par un lecteur en clavier américain
		if r, i := lire(x.code); r != x.veut || i != x.rang {
			t.Errorf("%s : %s %v", x.code, r, i)
		}
	}
	// Relu après un redémarrage, puis modifié sans perdre ce qui est coché.
	invLus = ""
	_, m = poster(map[string]any{"action": "garder", "liste": map[string]any{"id": id, "nom": "Atelier 2", "articles": []Article{{Code: "SN0001"}, {Code: "NEUF"}}}})
	invMu.Lock()
	v := inventaireParID(id)
	if v == nil || v.Nom != "Atelier 2" || v.Articles[0].Vu.IsZero() || !v.Articles[1].Vu.IsZero() || len(v.Inconnus) != 1 {
		t.Errorf("%+v", v)
	}
	invMu.Unlock()
	for _, mauvais := range []any{map[string]any{"action": "garder", "liste": Inventaire{Nom: "Vide"}}, map[string]any{"action": "garder", "liste": listeTest(articlesMax + 1)},
		map[string]any{"action": "cocher", "liste": map[string]any{"id": id}, "rang": 9}, map[string]any{"action": "lire", "liste": map[string]any{"id": "x"}, "code": "1"}, map[string]any{"action": "x", "liste": map[string]any{"id": id}}} {
		if code, _ := poster(mauvais); code != 400 {
			t.Errorf("accepté : %v", mauvais)
		}
	}
	poster(map[string]any{"action": "oublier", "liste": map[string]any{"id": id}})
	if effetInventaire(id, "rideau") != nil {
		t.Error("liste supprimée encore affichée")
	}
}

// Chaque article a sa place sur le rideau, visible, et seul le bon change quand on le lit.
func TestMurInventaire(t *testing.T) {
	now := time.Now()
	for _, g := range [][2]int{{20, 20}, {10, 21}, {24, 20}} {
		f := nouvelleForme("rideau", rideauSimule(g[0], g[1]), "2d", false, false)
		st := &state{rideau: true, C: f.C, R: f.R, kx: f.kx, ky: f.ky}
		for _, n := range []int{1, 7, 60, 200, 400, 900, 2000} {
			v := listeTest(n)
			image := func() []px { p := make([]px, len(f.leds)); v.dessiner(p, f.leds, true, st, now); return p }
			avant := image()
			allumees := 0
			for _, q := range avant {
				if q[0] > 0 {
					allumees++
				}
			}
			if allumees < min(n, len(f.leds)/2) {
				t.Errorf("%d articles sur %v : %d LED", n, g, allumees)
			}
			if n > len(f.leds) {
				continue
			}
			for _, i := range []int{0, n / 2, n - 1} {
				v.Articles[i].Vu = now.Add(-time.Hour)
				apres, change := image(), 0
				for k := range apres {
					if apres[k] != avant[k] {
						change++
					}
				}
				if change == 0 || n > 1 && change > len(f.leds)/n+1 {
					t.Errorf("article %d de %d sur %v : %d LED changent", i, n, g, change)
				}
				v.Articles[i].Vu = time.Time{}
			}
		}
	}
	f := nouvelleForme("guirlande", make([]coord, 100), "linear", false, false)
	v := listeTest(30)
	p := make([]px, 100)
	v.dessiner(p, f.leds, false, &state{}, now)
	for i, q := range p {
		if q[0] == 0 {
			t.Fatal("LED sans article :", i)
		}
	}
}
