package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Jour : lever et coucher du soleil à une date donnée.
type Jour struct {
	Lever   time.Time `json:"lever"`
	Coucher time.Time `json:"coucher"`
	Source  string    `json:"source"` // libre, cle, calcul
}

var (
	soleilMu     sync.Mutex
	soleilCache  = map[string]Jour{}
	soleilErreur string
	soleilRepos  time.Time // après un échec, on attend avant de redemander
	webc         = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if via[0].URL.Query().Has("apiKey") || len(via) > 5 { // la clé ne doit partir nulle part ailleurs
			return http.ErrUseLastResponse
		}
		return nil
	}}
	urlLibre = "https://api.sunrise-sunset.org/v2"
	urlCle   = "https://api.ipgeolocation.io/v3/astronomy"
)

func cleJour(p Position, src, cle string, d time.Time) string {
	return fmt.Sprintf("%s|%s|%.4f|%.4f|%s", src, cle, p.Lat, p.Lon, d.Format("2006-01-02"))
}

// soleil donne le lever et le coucher ; si le service ne répond pas, il est calculé sur place.
func soleil(p Position, src, cle string, d time.Time) (Jour, bool) {
	if !p.Connue {
		return Jour{}, false
	}
	if src != "calcul" {
		k := cleJour(p, src, cle, d)
		soleilMu.Lock()
		j, ok := soleilCache[k]
		soleilMu.Unlock()
		if ok {
			return j, !j.Lever.IsZero() && !j.Coucher.IsZero()
		}
	}
	l, c, ok := calculSoleil(p.Lat, p.Lon, d)
	return Jour{l, c, "calcul"}, ok
}

// actualiserSoleil remplit le cache pour les jours à venir ; appelé en arrière-plan.
func actualiserSoleil(p Position, src, cle string, now time.Time, force bool) error {
	if !p.Connue || src == "calcul" {
		soleilMu.Lock()
		soleilErreur = ""
		soleilMu.Unlock()
		return nil
	}
	soleilMu.Lock()
	_, a := soleilCache[cleJour(p, src, cle, now.AddDate(0, 0, 1))]
	_, b := soleilCache[cleJour(p, src, cle, now)]
	repos := now.Before(soleilRepos)
	soleilMu.Unlock()
	if !force && (a && b || repos) {
		return nil
	}
	var err error
	var jours map[string]Jour
	if src == "cle" {
		jours, err = soleilAvecCle(p, cle, now)
	} else {
		jours, err = soleilLibre(p, now)
	}
	soleilMu.Lock()
	defer soleilMu.Unlock()
	if err != nil {
		soleilErreur, soleilRepos = err.Error(), now.Add(30*time.Minute)
		return err
	}
	soleilErreur, soleilRepos = "", time.Time{}
	if len(soleilCache) > 400 {
		soleilCache = map[string]Jour{}
	}
	for d, j := range jours {
		t, _ := time.ParseInLocation("2006-01-02", d, now.Location())
		soleilCache[cleJour(p, src, cle, t)] = j
	}
	return nil
}

func lireJSON(u string, out any) error {
	res, err := webc.Get(u)
	if err != nil {
		return errors.New("Le service ne répond pas.")
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	switch {
	case res.StatusCode == 401 || res.StatusCode == 403:
		return errors.New("Clé API refusée.")
	case res.StatusCode == 429:
		return errors.New("Trop de demandes : réessai plus tard.")
	case res.StatusCode != 200:
		return fmt.Errorf("Le service a répondu %d.", res.StatusCode)
	}
	if json.Unmarshal(b, out) != nil {
		return errors.New("Réponse illisible du service.")
	}
	return nil
}

// sunrise-sunset.org : gratuit, sans clé ; un mois en une seule demande.
func soleilLibre(p Position, now time.Time) (map[string]Jour, error) {
	var r struct {
		Days []struct {
			Date    string  `json:"date"`
			Sunrise *string `json:"sunrise"`
			Sunset  *string `json:"sunset"`
		} `json:"days"`
	}
	u := fmt.Sprintf("%s?lat=%.5f&lng=%.5f&date_start=%s&date_end=%s", urlLibre, p.Lat, p.Lon,
		now.AddDate(0, 0, -1).Format("2006-01-02"), now.AddDate(0, 0, 30).Format("2006-01-02"))
	if err := lireJSON(u, &r); err != nil {
		return nil, err
	}
	out := map[string]Jour{}
	for i, d := range r.Days {
		j := Jour{Source: "libre"}
		if d.Sunrise != nil {
			j.Lever, _ = time.Parse(time.RFC3339, *d.Sunrise)
		}
		if d.Sunset != nil {
			j.Coucher, _ = time.Parse(time.RFC3339, *d.Sunset)
		}
		if d.Date == "" { // la plage commence hier
			d.Date = now.AddDate(0, 0, i-1).Format("2006-01-02")
		}
		j.Lever, j.Coucher = local(j.Lever, now), local(j.Coucher, now)
		out[d.Date] = j
	}
	if len(out) == 0 {
		return nil, errors.New("Réponse vide du service.")
	}
	return out, nil
}

func local(t, now time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.In(now.Location())
}

// ipgeolocation.io : clé API de l'utilisateur ; une demande par jour.
func soleilAvecCle(p Position, cle string, now time.Time) (map[string]Jour, error) {
	if strings.TrimSpace(cle) == "" {
		return nil, errors.New("Aucune clé API enregistrée.")
	}
	out := map[string]Jour{}
	for k := -1; k <= 2; k++ {
		d := now.AddDate(0, 0, k).Format("2006-01-02")
		var r struct {
			A struct {
				Sunrise string `json:"sunrise"`
				Sunset  string `json:"sunset"`
			} `json:"astronomy"`
		}
		q := url.Values{"apiKey": {cle}, "lat": {fmt.Sprintf("%.5f", p.Lat)}, "long": {fmt.Sprintf("%.5f", p.Lon)}, "date": {d}}
		if err := lireJSON(urlCle+"?"+q.Encode(), &r); err != nil {
			return nil, err
		}
		// Heures locales du lieu : on suppose que le PC est dans le même fuseau.
		l, e1 := time.ParseInLocation("2006-01-02 15:04", d+" "+r.A.Sunrise, now.Location())
		c, e2 := time.ParseInLocation("2006-01-02 15:04", d+" "+r.A.Sunset, now.Location())
		if (e1 != nil || e2 != nil) && !strings.Contains(r.A.Sunrise+r.A.Sunset, "-") {
			return nil, errors.New("Réponse inattendue du service.")
		}
		out[d] = Jour{l, c, "cle"}
	}
	return out, nil
}

// calculSoleil : équations de la NOAA, à une ou deux minutes près.
func calculSoleil(lat, lon float64, d time.Time) (time.Time, time.Time, bool) {
	rad := math.Pi / 180
	midi := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.UTC)
	jj := float64(midi.Unix())/86400 + 2440587.5 - lon/360
	evt := func(lever bool) (time.Time, bool) {
		t := jj
		for i := 0; i < 3; i++ {
			c := (t - 2451545) / 36525
			l0 := math.Mod(280.46646+c*(36000.76983+c*0.0003032), 360)
			m := (357.52911 + c*(35999.05029-0.0001537*c)) * rad
			ecc := 0.016708634 - c*(0.000042037+0.0000001267*c)
			ctr := math.Sin(m)*(1.914602-c*(0.004817+0.000014*c)) + math.Sin(2*m)*(0.019993-0.000101*c) + math.Sin(3*m)*0.000289
			om := (125.04 - 1934.136*c) * rad
			lam := (l0 + ctr - 0.00569 - 0.00478*math.Sin(om)) * rad
			eps := (23.439291 - 0.0130042*c + 0.00256*math.Cos(om)) * rad
			dec := math.Asin(math.Sin(eps) * math.Sin(lam))
			y := math.Pow(math.Tan(eps/2), 2)
			L := l0 * rad
			eq := 4 / rad * (y*math.Sin(2*L) - 2*ecc*math.Sin(m) + 4*ecc*y*math.Sin(m)*math.Cos(2*L) - 0.5*y*y*math.Sin(4*L) - 1.25*ecc*ecc*math.Sin(2*m))
			cosH := math.Cos(90.833*rad)/(math.Cos(lat*rad)*math.Cos(dec)) - math.Tan(lat*rad)*math.Tan(dec)
			if cosH < -1 || cosH > 1 {
				return time.Time{}, false // nuit ou jour polaire
			}
			h := math.Acos(cosH) / rad
			if !lever {
				h = -h
			}
			t = math.Floor(float64(midi.Unix())/86400) + 2440587.5 + (720-4*(lon+h)-eq)/1440
		}
		return time.Unix(int64(math.Round((t-2440587.5)*86400)), 0).In(d.Location()), true
	}
	l, ok1 := evt(true)
	c, ok2 := evt(false)
	return l, c, ok1 && ok2
}

type Lieu struct {
	Nom string  `json:"nom"`
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// chercherLieu : Open-Meteo, gratuit et sans clé.
func chercherLieu(q string) ([]Lieu, error) {
	var r struct {
		Results []struct {
			Name    string  `json:"name"`
			Admin   string  `json:"admin1"`
			Country string  `json:"country"`
			Lat     float64 `json:"latitude"`
			Lon     float64 `json:"longitude"`
		} `json:"results"`
	}
	if err := lireJSON("https://geocoding-api.open-meteo.com/v1/search?count=6&language=fr&format=json&name="+url.QueryEscape(q), &r); err != nil {
		return nil, err
	}
	out := []Lieu{}
	for _, x := range r.Results {
		n := x.Name
		for _, s := range []string{x.Admin, x.Country} {
			if s != "" {
				n += ", " + s
			}
		}
		out = append(out, Lieu{n, x.Lat, x.Lon})
	}
	return out, nil
}
