package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTelephone(t *testing.T) {
	preparerTest(t)
	portTelephone = 48639
	defer activerTelephone(false)
	f := &fausse{leds: 50, source: "3d", libre: 9000}
	a := brancher(t, f)
	jeton := ""
	essai := func(methode, chemin, corps string, h map[string]string) (int, string) {
		t.Helper()
		r, _ := http.NewRequest(methode, "http://127.0.0.1:48639"+chemin, strings.NewReader(corps))
		if methode == "POST" {
			r.Header.Set("X-Lumignon", "1")
		}
		if jeton != "" {
			r.AddCookie(&http.Cookie{Name: cookieTel, Value: jeton})
		}
		for k, v := range h {
			if r.Header.Set(k, v); k == "Host" {
				r.Host = v
			}
			if v == "" {
				r.Header.Del(k)
			}
		}
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			return 0, err.Error()
		}
		defer res.Body.Close()
		for _, c := range res.Cookies() {
			if c.HttpOnly && c.SameSite == http.SameSiteStrictMode {
				jeton = c.Value
			}
		}
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if c, _ := essai("GET", "/", "", nil); c != 0 {
		t.Fatal("ouvert par défaut")
	}
	if nouveauCode() == nil {
		t.Error("code sans accès actif")
	}
	if err := activerTelephone(true); err != nil {
		t.Fatal(err)
	}
	if c, b := essai("GET", "/", "", nil); c != 200 || !strings.Contains(b, "telephone.js") {
		t.Error(c)
	}
	for _, x := range []string{"/api/etat", "/api/effets"} {
		if c, _ := essai("GET", x, "", nil); c != 401 {
			t.Errorf("%s : %d", x, c)
		}
	}
	// Rien de l'interface du PC n'est accessible, même avec un jeton : vérifié plus bas aussi.
	if c, _ := essai("POST", "/api/associer", `{"code":""}`, nil); c != 403 || jeton != "" {
		t.Error("associé sans code")
	}
	// Cinq erreurs annulent le code.
	nouveauCode()
	bon := telCode
	faux := "000000"
	if bon == faux {
		faux = "000001"
	}
	for range essaisCode {
		essai("POST", "/api/associer", `{"code":"`+faux+`"}`, nil)
	}
	if c, _ := essai("POST", "/api/associer", `{"code":"`+bon+`"}`, nil); c != 403 {
		t.Error("essais illimités")
	}
	// Code expiré.
	nouveauCode()
	horloge = func() time.Time { return time.Now().Add(6 * time.Minute) }
	if c, _ := essai("POST", "/api/associer", `{"code":"`+telCode+`"}`, nil); c != 403 {
		t.Error("code expiré accepté")
	}
	horloge = time.Now
	nouveauCode()
	bon = telCode
	if c, b := essai("POST", "/api/associer", `{"code":"`+bon+`"}`, map[string]string{"User-Agent": "x iPhone"}); c != 200 || len(jeton) != 64 {
		t.Fatal(c, b)
	}
	garde := jeton
	if c, _ := essai("POST", "/api/associer", `{"code":"`+bon+`"}`, nil); c != 403 {
		t.Error("code utilisé deux fois")
	}
	if cfg.Telephones[0].Nom != "iPhone" || strings.Contains(cfg.Telephones[0].Empreinte, jeton) {
		t.Errorf("%+v", cfg.Telephones)
	}
	c, b := essai("GET", "/api/etat", "", nil)
	if c != 200 || strings.Contains(b, a.IP) || strings.Contains(b, "position") || strings.Contains(b, "empreinte") {
		t.Errorf("%d %s", c, b)
	}
	for _, h := range []map[string]string{{"Host": "exemple.fr:48639"}, {"Host": "8.8.8.8:48639"}, {"Origin": "http://exemple.fr"}, {"Sec-Fetch-Site": "cross-site"}} {
		if c, _ := essai("GET", "/api/etat", "", h); c != 403 {
			t.Errorf("%v : %d", h, c)
		}
	}
	if c, _ := essai("POST", "/api/eteindre", `{"appareils":["*"]}`, map[string]string{"X-Lumignon": ""}); c != 403 {
		t.Error("demande simple acceptée")
	}
	for _, x := range []string{"reglages", "regles", "quitter", "telephone", "retirer", "playlists"} {
		if c, _ := essai("POST", "/api/"+x, "{}", nil); c != 404 && c != 405 {
			t.Errorf("%s accessible : %d", x, c)
		}
	}
	if c, _ := essai("GET", "/app.js", "", nil); c != 404 {
		t.Error("interface du PC servie")
	}
	if c, _ := essai("POST", "/api/lumiere", `{"appareil":"`+a.ID+`","valeur":30}`, nil); c != 200 || f.luminance != 30 {
		t.Errorf("luminosité : %d, %v", c, f.luminance)
	}
	if c, _ := essai("POST", "/api/jouer", `{"appareils":["`+a.ID+`"],"contenu":{"type":"effet","id":"arbre/or"},"forcer":true}`, nil); c != 200 {
		t.Error("lancement", c)
	}
	a.op.Lock()
	a.op.Unlock()
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr, r.Host = "8.8.8.8:1", "192.168.1.2:48632"
	w := httptest.NewRecorder()
	if routesTelephone().ServeHTTP(w, r); w.Code != 403 {
		t.Error("Internet accepté")
	}
	oublierTelephone(cfg.Telephones[0].ID)
	if jeton = garde; true {
		if c, _ := essai("GET", "/api/etat", "", nil); c != 401 {
			t.Error("téléphone retiré encore accepté")
		}
	}
	activerTelephone(false)
	if c, _ := essai("GET", "/", "", nil); c != 0 {
		t.Error("toujours ouvert")
	}
}
