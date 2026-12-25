package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func instant(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func fixe(de, a string) []Plage {
	return []Plage{{Moment{Type: "heure", Heure: de}, Moment{Type: "heure", Heure: a}}}
}

func sansSoleil(time.Time) (Jour, bool) { return Jour{}, false }

func TestDates(t *testing.T) {
	c := func(id string) []CibleRegle { return []CibleRegle{{"a", Contenu{"effet", id}}} }
	regles := []Regle{
		{ID: "hebdo", Active: true, Jours: [7]bool{true, true, true, true, true, true, true}, Plages: fixe("18:00", "02:00"), Cibles: c("semaine")},
		{ID: "an", Active: true, Date: "2027-01-01", Annuel: true, Decompte: true, Plages: fixe("00:00", "00:30"), Cibles: c("an")},
		{ID: "bis", Active: true, Date: "2004-02-29", Annuel: true, Plages: fixe("19:00", "20:00"), Cibles: c("bis")},
		{ID: "une", Active: true, Date: "2026-12-25", Plages: fixe("23:00", "01:00"), Cibles: c("une")},
	}
	for _, x := range []struct{ q, veut string }{
		{"2026-12-31 23:59:46", "semaine"}, {"2026-12-31 23:59:47", "arbre/decompte"}, {"2027-01-01 00:00:07", "arbre/decompte"},
		{"2027-01-01 00:00:08", "an"}, {"2027-01-01 00:29:59", "an"}, {"2027-01-01 00:30:00", "semaine"}, // les jours de la semaine reprennent
		{"2026-01-01 00:10:00", "semaine"}, // avant la première année
		{"2028-01-01 00:10:00", "an"},      // l'année suivante
		{"2027-02-28 19:30:00", "bis"}, {"2028-02-28 19:30:00", "semaine"}, {"2028-02-29 19:30:00", "bis"},
		{"2026-12-25 23:30:00", "une"}, {"2026-12-26 00:59:00", "une"}, {"2026-12-26 01:00:00", "semaine"}, {"2027-12-25 23:30:00", "semaine"},
	} {
		if g := evaluer(regles, instant(x.q), sansSoleil)["a"].contenu.ID; g != x.veut {
			t.Errorf("%s : %q au lieu de %q", x.q, g, x.veut)
		}
	}
	reveillon := append([]Regle{{ID: "rev", Active: true, Date: "2026-12-31", Plages: fixe("18:00", "02:00"), Cibles: c("rev")}}, regles...)
	for q, veut := range map[string]string{"2026-12-31 23:59:40": "rev", "2026-12-31 23:59:50": "arbre/decompte", "2027-01-01 00:10:00": "an", "2027-01-01 00:30:00": "rev"} {
		if g := evaluer(reveillon, instant(q), sansSoleil)["a"].contenu.ID; g != veut {
			t.Errorf("réveillon, %s : %q au lieu de %q", q, g, veut)
		}
	}
	if a, b := evaluer(regles, instant("2027-01-01 00:10:00"), sansSoleil)["a"].cle, evaluer(regles, instant("2028-01-01 00:10:00"), sansSoleil)["a"].cle; a == b {
		t.Error("même clé deux années de suite")
	}
	if e, ok := regles[1].prochaine(instant("2027-01-01 00:31:00"), sansSoleil); !ok || !e.Debut.Equal(instant("2028-01-01 00:00:00")) {
		t.Errorf("prochaine : %v %v", e, ok)
	}
	if e, ok := regles[2].prochaine(instant("2026-12-25 12:00:00"), sansSoleil); !ok || !e.Debut.Equal(instant("2027-02-28 19:00:00")) {
		t.Errorf("29 février : %v %v", e, ok)
	}
	if _, ok := regles[3].prochaine(instant("2026-12-26 01:00:00"), sansSoleil); ok {
		t.Error("date passée encore annoncée")
	}
	if d := avantProchain(regles, instant("2026-12-31 23:59:44"), sansSoleil); d < 3*time.Second || d > 3100*time.Millisecond {
		t.Errorf("attente : %v", d)
	}
}

func TestVerifierRegles(t *testing.T) {
	for _, r := range []Regle{{Date: "2026-02-30"}, {Date: "31/12/2026"}, {Plages: fixe("18:00abc", "19:00")}, {Plages: fixe("18:00", "")},
		{Plages: []Plage{{Moment{Type: "sunset"}, Moment{Type: "lever"}}}}, {Date: "2026-12-31", Texte: strings.Repeat("a", 81)},
		{Cibles: []CibleRegle{{"a", Contenu{"couleur", "red"}}}}} {
		if verifierRegles([]Regle{r}) == nil {
			t.Errorf("acceptée : %+v", r)
		}
	}
	l := []Regle{{ID: `x" onload`, Plages: fixe("18:00", "19:00")}, {ID: "ok", Date: "2020-01-01", Plages: fixe("18:00", "19:00")}}
	if err := verifierRegles(l); err != nil || !idRegle.MatchString(l[0].ID) || l[1].ID != "ok" {
		t.Errorf("%v %+v", err, l)
	}
}

// Du préchargement à l'effet choisi, avec une horloge simulée.
func TestNouvelAn(t *testing.T) {
	preparerTest(t)
	defer func() { horloge = time.Now }()
	f := &fausse{leds: 400, source: "2d", libre: 4000}
	a := brancher(t, f)
	// Le lancement attend vraiment : l'horloge simulée avance à la vitesse réelle.
	regler := func(s string) time.Time {
		base, reel := instant(s), time.Now()
		horloge = func() time.Time { return base.Add(time.Since(reel)) }
		return base
	}
	jouer([]cible{{a: a, contenu: Contenu{"effet", "rideau/neige"}}}, false)
	soiree := f.courant
	cfg.Regles = []Regle{{ID: "an", Active: true, Date: "2027-01-01", Annuel: true, Decompte: true, Texte: "BONNE ANNEE", Plages: fixe("00:00", "00:30"),
		Cibles: []CibleRegle{{a.ID, Contenu{"effet", "rideau/texte"}}}}}
	f.journal = nil
	tour(regler("2026-12-31 23:49:00"))
	if len(f.journal) > 0 {
		t.Fatalf("trop tôt : %v", f.journal)
	}
	tour(regler("2026-12-31 23:52:00"))
	if f.envois != 3 || f.mode != "movie" || f.courant != soiree || a.Joue.ID != "rideau/neige" {
		t.Fatalf("préchargement : %d envois, %s, film %v", f.envois, f.mode, f.courant)
	}
	f.journal = nil
	tour(regler("2026-12-31 23:53:00"))
	if len(f.journal) > 0 {
		t.Fatalf("préchargé deux fois : %v", f.journal)
	}
	debut := time.Now()
	tour(regler("2026-12-31 23:59:47"))
	if d := time.Since(debut); d < 2900*time.Millisecond || d > 3500*time.Millisecond {
		t.Errorf("départ du compte à rebours décalé : %v", d)
	}
	if strings.Join(f.journal, ",") != "movies/current,mode movie" || a.Joue.ID != "arbre/decompte" {
		t.Fatalf("compte à rebours : %v", f.journal)
	}
	f.journal = nil
	tour(regler("2027-01-01 00:00:10"))
	if strings.Join(f.journal, ",") != "movies/current,mode movie" || a.Joue.ID != "rideau/texte" || a.Dernier.ID != "rideau/neige" || a.Texte == "BONNE ANNEE" {
		t.Fatalf("après minuit : %v, %v", f.journal, a.Joue)
	}
	tour(regler("2027-01-01 00:30:00"))
	if f.mode != "off" {
		t.Fatal("pas éteinte à la fin")
	}

	// Retard : pas de compte à rebours faux, l'effet choisi part à l'heure.
	cfg.Applique = map[string]applique{}
	f.journal = nil
	tour(regler("2027-12-31 23:59:55"))
	if len(f.journal) > 0 {
		t.Fatalf("compte à rebours en retard : %v", f.journal)
	}
	tour(regler("2028-01-01 00:00:00"))
	if a.Joue.ID != "rideau/texte" || f.mode != "movie" {
		t.Fatalf("minuit : %v", a.Joue)
	}
}

func TestReboursImpossible(t *testing.T) {
	preparerTest(t)
	defer func() { horloge = time.Now }()
	f := &fausse{leds: 50, source: "3d", libre: 4000}
	a := brancher(t, f)
	p, _ := preparerPiste(a, contenuDecompte)
	if err := a.tw.precharger(a, []piste{p}); err != nil {
		t.Fatal(err)
	}
	f.mode, f.journal = "off", nil
	base := instant("2026-12-31 23:59:47")
	horloge = func() time.Time { return base.Add(4 * time.Second) } // la guirlande a été occupée trop longtemps
	if jouer([]cible{{a: a, contenu: contenuDecompte, date: true, pret: true, depart: base.Add(time.Second)}}, false)[a.ID] != errPasPret || len(f.journal) > 0 {
		t.Errorf("compte à rebours en retard : %v", f.journal)
	}
	// La suite n'existe plus : le compte à rebours tournerait en boucle.
	horloge = func() time.Time { return base }
	cfg.Regles = []Regle{{ID: "an", Active: true, Date: "2027-01-01", Decompte: true, Plages: fixe("00:00", "00:30"), Cibles: []CibleRegle{{a.ID, Contenu{"playlist", "supprimee"}}}}}
	tour(base)
	if len(f.journal) > 0 {
		t.Errorf("compte à rebours sans suite : %v", f.journal)
	}
}

func TestPrechargement(t *testing.T) {
	preparerTest(t)
	reserve := []cible{{contenu: contenuDecompte}, {contenu: Contenu{"effet", "arbre/feu"}}}
	// Éteinte, elle le reste.
	f := &fausse{leds: 50, source: "3d", libre: 4000, mode: "off"}
	a := brancher(t, f)
	if err := a.tw.precharger(a, pistes(a, reserve)); err != nil || f.mode != "off" || f.envois != 2 {
		t.Fatalf("%v, %s, %d", err, f.mode, f.envois)
	}
	// Un envoi raté se sait, et l'effet en cours revient.
	f = &fausse{leds: 50, source: "3d", libre: 4000}
	preparerTest(t)
	a = brancher(t, f)
	jouer([]cible{{a: a, contenu: Contenu{"effet", "arbre/or"}}}, false)
	f.panne = true
	if err := a.tw.precharger(a, pistes(a, reserve)); err == nil || f.mode != "movie" || f.courant != 0 {
		t.Fatalf("échec ignoré : %v, %s", err, f.mode)
	}
	// Mémoire pleine d'effets de quelqu'un d'autre : rien n'est touché.
	f = &fausse{leds: 50, source: "3d", libre: 4000, mode: "movie", suivant: 16}
	for i := range 16 {
		f.films = append(f.films, map[string]any{"id": i, "name": "x", "unique_id": nouvelID(), "frames_number": 1.0})
	}
	a = brancher(t, f)
	a.tw = nil
	a.rejoindre()
	a.Films = map[string]string{}
	f.journal = nil
	if err := a.tw.precharger(a, pistes(a, reserve)); !errors.As(err, new(errMemoire)) || len(f.films) != 16 || len(f.journal) > 0 {
		t.Fatalf("%v, %d films, %v", err, len(f.films), f.journal)
	}
	// Mémoire pleine d'effets de Lumignon : l'effet en cours est renvoyé avec la réserve, puis relancé.
	f = &fausse{leds: 50, source: "3d", libre: 1700}
	preparerTest(t)
	a = brancher(t, f)
	jouer([]cible{{a: a, contenu: Contenu{"playlist", "doux"}}}, false)
	n := len(f.entrees)
	f.journal = nil
	if err := a.tw.precharger(a, pistes(a, reserve)); err != nil || f.mode != "playlist" || len(f.entrees) != n || !slices.Contains(f.journal, "movies") || len(a.Films) != n+2 {
		t.Fatalf("%v, %s, %d entrées, %v", err, f.mode, len(f.entrees), f.journal)
	}
}

func TestCouleurEtReperage(t *testing.T) {
	preparerTest(t)
	f := &fausse{leds: 50, source: "3d", libre: 4000, mode: "off"}
	a := brancher(t, f)
	if err := a.reperer(); err != nil || f.mode != "off" || f.luminance != 100 {
		t.Errorf("repérage : %v, %s, %v", err, f.mode, f.luminance)
	}
	if err := jouer([]cible{{a: a, contenu: Contenu{"couleur", "#ff8000"}}}, false)[a.ID]; err != nil || f.mode != "color" || f.envois != 0 {
		t.Errorf("couleur : %v, %s", err, f.mode)
	}
	if f.teinte["red"] != 255.0 || f.teinte["green"] != 128.0 || f.teinte["blue"] != 0.0 {
		t.Errorf("%v", f.teinte)
	}
	if jouer([]cible{{a: a, contenu: Contenu{"couleur", "rouge"}}}, false)[a.ID] == nil {
		t.Error("couleur invalide acceptée")
	}
}

func TestDecompte(t *testing.T) {
	for g, f := range map[string]forme{"arbre": nouvelleForme("arbre", sapinSimule(250), "3d", false, false),
		"rideau": nouvelleForme("rideau", rideauSimule(20, 20), "2d", false, false), "guirlande": nouvelleForme("guirlande", make([]coord, 60), "linear", false, false)} {
		an := nouvelleAnimation(effetParID(g+"/decompte"), f, "", 12)
		if an.nb != 22*12 {
			t.Errorf("%s : %d images", g, an.nb)
		}
		eclat := make([]float64, an.nb)
		for k := range eclat {
			for _, q := range an.suivante() {
				eclat[k] += (q[0] + q[1] + q[2] + q[3]) / float64(len(f.leds))
			}
		}
		if eclat[120] < 1.5*eclat[119] { // l'éclair tombe à la dixième seconde
			t.Errorf("%s : %.0f puis %.0f", g, eclat[119], eclat[120])
		}
	}
}

// Dès l'ouverture, avant la première recherche, un clic ne doit pas fermer l'application.
func TestAvantRecherche(t *testing.T) {
	preparerTest(t)
	cfg.Appareils = []*Appareil{{ID: "tw-x", Marque: "twinkly", IP: "127.0.0.1:1", Genre: "arbre"}, {ID: "gv-x", Marque: "govee", IP: "127.0.0.9", Genre: "guirlande"}}
	cfg.Regles = []Regle{{ID: "r", Plages: []Plage{{Moment{Type: "Sonnenuntergang"}, Moment{Type: "sunrise"}}}}}
	enregistrer()
	charger()
	if p := cfg.Regles[0].Plages[0]; p.Debut.Type != "coucher" || p.Fin.Type != "lever" {
		t.Errorf("types traduits non réparés : %+v", p)
	}
	for _, a := range cfg.Appareils {
		if a.eteindre() == nil {
			t.Errorf("%s absente", a.ID)
		}
	}
}

func TestReglagesIllisibles(t *testing.T) {
	preparerTest(t)
	defer func() { reglagesIllisibles = false }()
	os.Remove(fichierConfig())
	os.Mkdir(fichierConfig(), 0o755)
	os.WriteFile(filepath.Join(fichierConfig(), "x"), nil, 0o600)
	charger()
	if !reglagesIllisibles || enregistrer() == nil {
		t.Error("réglages illisibles écrasés")
	}
}

func TestCleSansRedirection(t *testing.T) {
	ailleurs := false
	b := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { ailleurs = true }))
	defer b.Close()
	s := httptest.NewServer(http.RedirectHandler(b.URL, 302))
	defer s.Close()
	if lireJSON(s.URL+"?apiKey=secret", &struct{}{}) == nil || ailleurs {
		t.Error("la clé a suivi une redirection")
	}
}

func TestCommandesGoveeEspacees(t *testing.T) {
	g := &govee{ip: "127.0.0.9"}
	debut := time.Now()
	for range 3 {
		g.envoyer("turn", nil)
	}
	if d := time.Since(debut); d < 2*ecartGovee {
		t.Errorf("trop rapprochées : %v", d)
	}
	if slices.Contains([]int{segmentsGovee["H619A"]}, 12) || segmentsGovee["H6056"] != 12 {
		t.Error("segments conseillés")
	}
}

// Un nouveau fichier de même version doit pouvoir remplacer celui qui tourne.
func TestEmpreinte(t *testing.T) {
	preparerTest(t)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://127.0.0.1/api/ping", nil)
	routes().ServeHTTP(w, r)
	if len(empreinte()) != 16 || !strings.Contains(w.Body.String(), `"empreinte":"`+empreinte()+`"`) {
		t.Error(w.Body.String())
	}
}
