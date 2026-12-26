package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// preparerDocteur remplace le réseau du PC et la recherche.
func preparerDocteur(t *testing.T, chercher func()) {
	preparerMarques(t)
	r, e := reseauxLocaux, explorer
	reseauxLocaux = func() []netip.Prefix { return []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")} }
	explorer = chercher
	t.Cleanup(func() { reseauxLocaux, explorer = r, e })
}

func attendreCause(t *testing.T, d *diagnostic, etat, cause string) {
	t.Helper()
	b, _ := json.Marshal(d)
	if d.Etat != etat || !strings.Contains(d.Cause, cause) || d.Geste == "" || len(d.Etapes) == 0 {
		t.Errorf("attendu %s, « %s » : %s", etat, cause, b)
	}
	if strings.Contains(string(b), "127.0.0") || strings.Contains(string(b), "Étagère") || strings.Contains(string(b), "secret") {
		t.Errorf("donnée privée dans le rapport : %s", b)
	}
}

func TestDocteurTwinkly(t *testing.T) {
	recherches := 0
	preparerDocteur(t, func() { recherches++ })
	f := &fausse{leds: 60, source: "3d", libre: 4000, mode: "movie"}
	s := httptest.NewServer(f)
	a, err := ajouterManuel("twinkly", strings.TrimPrefix(s.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	attendreCause(t, examiner(a), "ok", "Tout fonctionne")
	f.mu.Lock()
	journal := len(f.journal)
	f.luminance = 4
	f.mu.Unlock()
	attendreCause(t, examiner(a), "attention", "presque invisible")
	f.mu.Lock()
	f.mode = "off"
	f.mu.Unlock()
	attendreCause(t, examiner(a), "attention", "éteinte")
	a.op.Lock()
	attendreCause(t, examiner(a), "ok", "un effet se charge")
	a.op.Unlock()
	f.mu.Lock()
	if len(f.journal) != journal {
		t.Errorf("le docteur a changé la guirlande : %v", f.journal[journal:])
	}
	f.mu.Unlock()
	if recherches != 0 {
		t.Error("recherche inutile")
	}

	// L'adresse a changé : la recherche la retrouve.
	s.Close()
	s2 := httptest.NewServer(f)
	defer s2.Close()
	explorer = func() { inscrire(sonder(strings.TrimPrefix(s2.URL, "http://"))); a.rejoindre() }
	attendreCause(t, examiner(a), "ok", "nouvelle adresse")

	// Un autre réseau, puis plus de réseau du tout.
	explorer = func() {}
	a.maj(func() { a.IP = "127.0.0.1:1" })
	attendreCause(t, examiner(a), "probleme", "bloquée")
	reseauxLocaux = func() []netip.Prefix { return []netip.Prefix{netip.MustParsePrefix("192.168.7.0/24")} }
	attendreCause(t, examiner(a), "probleme", "deux réseaux différents")
	reseauxLocaux = func() []netip.Prefix { return nil }
	attendreCause(t, examiner(a), "probleme", "réseau de la maison")
}

func TestDocteurSession(t *testing.T) {
	preparerDocteur(t, func() {})
	f := &fausse{leds: 60, source: "3d", libre: 4000, mode: "movie"}
	vole := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/led/mode") { // une autre application reprend la session à chaque fois
			w.WriteHeader(401)
			w.Write([]byte("Invalid Token"))
			return
		}
		f.ServeHTTP(w, r)
	}))
	defer vole.Close()
	a, err := ajouterManuel("twinkly", strings.TrimPrefix(vole.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	attendreCause(t, examiner(a), "probleme", "Une autre application")
}

func TestDocteurWled(t *testing.T) {
	preparerDocteur(t, func() {})
	f, ip := fauxWled(t, 60, 0, 0, false)
	a := ajouterTest(t, "wled", ip)
	attendreCause(t, examiner(a), "attention", "éteinte")
	f.mu.Lock()
	f.allumee = true
	f.mu.Unlock()
	attendreCause(t, examiner(a), "ok", "Tout fonctionne")
}

func TestDocteurIkea(t *testing.T) {
	preparerDocteur(t, func() {})
	fauxIkea(t).bouton.Store(true)
	ajouterTest(t, "ikea", "127.0.0.1")
	attendreCause(t, examiner(cfg.Appareils[3]), "probleme", "trop loin de la Dirigera")
	a := cfg.Appareils[0]
	a.di.mu.Lock()
	a.di.cle = "faux|" + strings.SplitN(a.Cle, "|", 2)[1]
	a.di.mu.Unlock()
	attendreCause(t, examiner(a), "probleme", "association a été effacée")
}

func TestDocteurMarque(t *testing.T) {
	preparerDocteur(t, func() {})
	poserAAssocier("nanoleaf", nil)
	attendreCause(t, examinerMarque("lifx"), "probleme", "autre réseau")
	poserAAssocier("nanoleaf", []string{"127.0.0.1"})
	attendreCause(t, examinerMarque("nanoleaf"), "attention", "association")
	poserAAssocier("nanoleaf", nil)
	explorer = func() { inscrire(&Appareil{ID: "lx-1", Marque: "lifx", IP: "127.0.0.1"}) }
	attendreCause(t, examinerMarque("lifx"), "ok", "maintenant dans la liste")
}

func TestVivante(t *testing.T) {
	if !vivante("127.0.0.1") { // une connexion refusée suffit
		t.Error("ce PC ne répond pas")
	}
	debut := time.Now()
	vivante("192.0.2.1")
	if time.Since(debut) > 3*time.Second {
		t.Error("trop long")
	}
}
