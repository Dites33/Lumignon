package main

// LIFX : protocole binaire publié par la marque (UDP 56700), sans compte ni association.
// Source : https://github.com/LIFX/public-protocol. LIFX conseille 20 messages par seconde au plus et par lampe.

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"net"
	"strings"
	"sync"
)

type lifx struct {
	d *directe

	mu     sync.Mutex
	sorte  int // après la première lecture
	lu     bool
	neo    bool // accepte les messages longs
	z      zones
	tuiles []tuileLifx
}

type tuileLifx struct{ w, h int }

var portLifx = 56700

const sourceLifx = 0x4C554D49 // « LUMI » : la lampe le recopie dans ses réponses

const (
	lxTrouver      = 2
	lxService      = 3
	lxFirmware     = 14
	lxFirmwareR    = 15
	lxVersion      = 32
	lxVersionR     = 33
	lxAccuse       = 45
	lxEtat         = 101
	lxCouleur      = 102
	lxEtatR        = 107
	lxAlimenter    = 117
	lxZones        = 501
	lxLireZones    = 502
	lxZone         = 503
	lxZonesR       = 506
	lxZonesLong    = 510
	lxLireLong     = 511
	lxLongR        = 512
	lxTuiles       = 701
	lxTuilesR      = 702
	lxTuile64      = 715
	lxCopier       = 716
	zonesParPaquet = 82
)

// trameLifx : en-tête de 36 octets puis les données. cible vide : toutes les lampes. accuse demande une confirmation.
func trameLifx(cible []byte, genre uint16, accuse bool, data []byte) []byte {
	b := make([]byte, 36, 36+len(data))
	binary.LittleEndian.PutUint16(b, uint16(36+len(data)))
	proto := uint16(1024 | 1<<12)
	if len(cible) == 0 {
		proto |= 1 << 13
	}
	binary.LittleEndian.PutUint16(b[2:], proto)
	binary.LittleEndian.PutUint32(b[4:], sourceLifx)
	copy(b[8:14], cible)
	if accuse {
		b[22] = 2
	}
	binary.LittleEndian.PutUint16(b[32:], genre)
	return append(b, data...)
}

// lireLifx vérifie une réponse et rend son type, l'adresse matérielle et les données.
func lireLifx(b []byte) (genre uint16, mac, data []byte) {
	if len(b) < 36 || int(binary.LittleEndian.Uint16(b)) != len(b) || binary.LittleEndian.Uint32(b[4:]) != sourceLifx {
		return 0, nil, nil
	}
	return binary.LittleEndian.Uint16(b[32:]), b[8:14], b[36:]
}

func demanderLifx(ip string, cible []byte, genre uint16, data []byte, taille int, attendus ...uint16) (out []byte) {
	demander(ip, portLifx, trameLifx(cible, genre, false, data), func(b []byte) bool {
		g, _, d := lireLifx(b)
		for _, a := range attendus {
			if g == a && len(d) >= taille {
				out = append([]byte(nil), d...)
				return true
			}
		}
		return false
	})
	return
}

func chercherLifx(ips, reseaux []string) []*Appareil {
	l := repondants(crier(portLifx, "", trameLifx(nil, lxTrouver, false, nil), ips, reseaux, delaiCherche), func(b []byte) bool {
		g, _, _ := lireLifx(b)
		return g == lxService
	})
	return chacun(l, func(ip string) *Appareil { a, _ := sonderLifx(ip); return a })
}

func sonderLifx(ip string) (*Appareil, error) {
	var mac []byte
	if !demander(ip, portLifx, trameLifx(nil, lxTrouver, false, nil), func(b []byte) bool {
		g, m, _ := lireLifx(b)
		if g == lxService {
			mac = append([]byte(nil), m...)
		}
		return g == lxService
	}) {
		return nil, errors.New("Aucune lampe LIFX ne répond à cette adresse.")
	}
	v := demanderLifx(ip, mac, lxVersion, nil, 12, lxVersionR)
	e := demanderLifx(ip, mac, lxEtat, nil, 52, lxEtatR)
	if v == nil || e == nil {
		return nil, errMuette
	}
	pid := binary.LittleEndian.Uint32(v[4:])
	if blancsLifx[pid] {
		return nil, errBlanc
	}
	m, ok := modelesLifx[pid]
	if !ok {
		m.nom = "LIFX"
	}
	nom := court(strings.TrimRight(string(e[12:44]), "\x00"))
	if nom == "" {
		nom = m.nom
	}
	a := &Appareil{ID: "lx-" + hex.EncodeToString(mac), Marque: "lifx", IP: ip, NomUsine: nom, Modele: m.nom, Genre: "guirlande"}
	x := &lifx{d: &directe{id: a.ID, ip: ip}}
	if x.disposer() == nil {
		if a.LEDs = x.z.n; a.LEDs < 2 {
			a.LEDs = 0
		}
		if strings.HasPrefix(m.nom, "LIFX Tile") || strings.HasPrefix(m.nom, "LIFX Ceiling") { // les autres matrices sont rondes ou enroulées
			a.Genre = x.z.genreConseille()
		}
	}
	return a, nil
}

func (x *lifx) mac() []byte {
	m, _ := hex.DecodeString(strings.TrimPrefix(x.d.id, "lx-"))
	return m
}

// disposer lit une fois combien de couleurs la lampe affiche, et où.
func (x *lifx) disposer() error {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.lu {
		return nil
	}
	ip, mac := x.d.adresse(), x.mac()
	v := demanderLifx(ip, mac, lxVersion, nil, 12, lxVersionR)
	if v == nil {
		return errMuette
	}
	x.sorte = modelesLifx[binary.LittleEndian.Uint32(v[4:])].sorte
	switch x.sorte {
	case lifxZones, lifxZonesNeo:
		x.neo = x.sorte == lifxZonesNeo
		if !x.neo {
			f := demanderLifx(ip, mac, lxFirmware, nil, 20, lxFirmwareR)
			if f == nil {
				return errMuette
			}
			mineur, majeur := binary.LittleEndian.Uint16(f[16:]), binary.LittleEndian.Uint16(f[18:])
			x.neo = majeur > 2 || majeur == 2 && mineur >= 77
		}
		n := 0
		if x.neo {
			if r := demanderLifx(ip, mac, lxLireLong, nil, 5, lxLongR); r != nil {
				n = int(binary.LittleEndian.Uint16(r))
			}
		} else if r := demanderLifx(ip, mac, lxLireZones, []byte{0, 255}, 2, lxZone, lxZonesR); r != nil {
			n = int(r[0])
		}
		if n < 1 {
			return errMuette
		}
		x.z = zones{n: min(n, 1000)}
	case lifxMatrice:
		r := demanderLifx(ip, mac, lxTuiles, nil, 882, lxTuilesR)
		if r == nil {
			return errMuette
		}
		x.placer(r)
	default:
		x.z = zones{n: 1}
	}
	x.lu = true
	return nil
}

// placer range les tuiles là où l'utilisateur les a posées dans l'appli LIFX, sinon côte à côte.
func (x *lifx) placer(r []byte) {
	x.z, x.tuiles = zones{pas: 1}, nil
	nb := min(int(r[881]), 16)
	type point struct{ x, y float64 }
	vus, libre := map[point]bool{}, true
	var ou []point
	for i := range nb {
		t := r[1+55*i:]
		lire := func(k int) float64 { return float64(math.Float32frombits(binary.LittleEndian.Uint32(t[k:]))) }
		p := point{lire(8), lire(12)}
		if !(math.Abs(p.x) < 100 && math.Abs(p.y) < 100) || vus[p] {
			libre = false
		}
		vus[p] = true
		ou = append(ou, p)
		x.tuiles = append(x.tuiles, tuileLifx{min(int(t[16]), 64), min(int(t[17]), 64)})
	}
	debut := 0.0
	for i, t := range x.tuiles {
		ox, oy := debut, 0.0
		if libre && nb > 1 {
			ox, oy = math.Round(ou[i].x*float64(t.w)), math.Round(ou[i].y*float64(t.h))
		}
		for k := range t.w * t.h {
			x.z.pos = append(x.z.pos, coord{X: ox + float64(k%t.w), Y: oy + float64(t.h-1-k/t.w)})
		}
		debut += float64(t.w)
	}
	if x.z.n = len(x.z.pos); x.z.n == 0 {
		x.z, x.sorte = zones{n: 1}, lifxUni
	}
}

func (x *lifx) etat() (etatLampe, error) {
	if err := x.disposer(); err != nil {
		return etatLampe{}, err
	}
	e := demanderLifx(x.d.adresse(), x.mac(), lxEtat, nil, 52, lxEtatR)
	if e == nil {
		return etatLampe{}, errMuette
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return etatLampe{Allume: binary.LittleEndian.Uint16(e[10:]) > 0, Zones: x.z}, nil
}

func (x *lifx) confirmer(genre uint16, data []byte) error {
	if !demander(x.d.adresse(), portLifx, trameLifx(x.mac(), genre, true, data), func(b []byte) bool {
		g, _, _ := lireLifx(b)
		return g == lxAccuse
	}) {
		return errMuette
	}
	return nil
}

func (x *lifx) allumer(on bool) error {
	data := make([]byte, 6)
	if on {
		data[0], data[1] = 255, 255
	}
	binary.LittleEndian.PutUint32(data[2:], 200)
	return x.confirmer(lxAlimenter, data)
}

// lumiere : chaque couleur LIFX porte sa luminosité. Pendant une animation, l'image suivante l'applique.
func (x *lifx) lumiere(v int) error {
	if x.d.joue() {
		return nil
	}
	// Waveform optionnelle (119) : change la luminosité sans toucher aux couleurs.
	data := make([]byte, 25)
	binary.LittleEndian.PutUint16(data[6:], uint16(v*65535/100))
	binary.LittleEndian.PutUint16(data[8:], 3500)
	binary.LittleEndian.PutUint32(data[10:], 200)                 // période
	binary.LittleEndian.PutUint32(data[14:], math.Float32bits(1)) // un seul passage
	data[20], data[23] = 2, 1                                     // demi-sinus, luminosité seulement
	return x.confirmer(119, data)
}

func (x *lifx) fixe(c [3]byte, kelvin int) error {
	q := px{float64(c[0]), float64(c[1]), float64(c[2])}
	h := hsbk(x.d.teindre(q), float64(x.d.lum.Load())/100)
	if kelvin > 0 {
		h = [8]byte{}
		binary.LittleEndian.PutUint16(h[4:], uint16(int(x.d.lum.Load())*65535/100))
		binary.LittleEndian.PutUint16(h[6:], uint16(kelvin))
	}
	data := append([]byte{0}, h[:]...)
	return x.confirmer(lxCouleur, binary.LittleEndian.AppendUint32(data, 300))
}

// hsbk : teinte, saturation, luminosité et blanc, sur 16 bits chacun.
// teinteVivacite : teinte et saturation, de 0 à 1.
func teinteVivacite(q px) (h, s float64) {
	b := hsbk(q, 1)
	return float64(uint16(b[0])|uint16(b[1])<<8) / 65535, float64(uint16(b[2])|uint16(b[3])<<8) / 65535
}

func hsbk(q px, lum float64) (b [8]byte) {
	c, v := teinteEclat(q)
	r, g, bl := float64(c[0]), float64(c[1]), float64(c[2])
	m, n := max(r, g, bl), min(r, g, bl)
	var h, s float64
	if d := m - n; d > 0 {
		s = d / m
		switch m {
		case r:
			h = fract((g-bl)/d/6 + 1)
		case g:
			h = ((bl-r)/d + 2) / 6
		default:
			h = ((r-g)/d + 4) / 6
		}
	}
	binary.LittleEndian.PutUint16(b[0:], uint16(h*65535))
	binary.LittleEndian.PutUint16(b[2:], uint16(s*65535))
	binary.LittleEndian.PutUint16(b[4:], uint16(min(1, v*lum)*65535))
	binary.LittleEndian.PutUint16(b[6:], 4500)
	return
}

func (x *lifx) ouvrir() (flux, error) {
	if err := x.disposer(); err != nil {
		return flux{}, err
	}
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(x.d.adresse()), Port: portLifx})
	if err != nil {
		return flux{}, errMuette
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	sorte, neo, n, tuiles, mac := x.sorte, x.neo, x.z.n, x.tuiles, x.mac()
	cadence := 8
	switch {
	case sorte == lifxZones && !neo:
		cadence = max(1, 20/((n+zonesParBloc(n)-1)/zonesParBloc(n)))
	case sorte == lifxZones || sorte == lifxZonesNeo:
		cadence = max(1, min(10, 20/((n+zonesParPaquet-1)/zonesParPaquet)))
	case sorte == lifxMatrice:
		messages := 0
		for _, t := range tuiles {
			if messages += (t.w*t.h + 63) / 64; t.w*t.h > 64 {
				messages++
			}
		}
		cadence = max(2, min(10, 20/messages))
	}
	fondu := uint32(1000 / cadence)
	return flux{cadence: cadence, montrer: func(p []px) {
		lum := float64(x.d.lum.Load()) / 100
		for _, m := range imageLifx(sorte, neo, tuiles, p, lum, fondu) {
			c.Write(trameLifx(mac, m.genre, false, m.data))
		}
	}, fermer: func() { c.Close() }}, nil
}

type messageLifx struct {
	genre uint16
	data  []byte
}

// zonesParBloc : un vieux ruban reçoit un message par bloc de zones ; huit blocs au plus par image.
func zonesParBloc(n int) int { return (n + 7) / 8 }

func imageLifx(sorte int, neo bool, tuiles []tuileLifx, p []px, lum float64, fondu uint32) (out []messageLifx) {
	le := binary.LittleEndian
	switch {
	case (sorte == lifxZones || sorte == lifxZonesNeo) && neo:
		for k := 0; k < len(p); k += zonesParPaquet {
			n := min(zonesParPaquet, len(p)-k)
			d := le.AppendUint32(nil, fondu)
			d = append(d, dernier(k+n == len(p)))
			d = append(le.AppendUint16(d, uint16(k)), byte(n))
			for i := range zonesParPaquet {
				var h [8]byte
				if i < n {
					h = hsbk(p[k+i], lum)
				}
				d = append(d, h[:]...)
			}
			out = append(out, messageLifx{lxZonesLong, d})
		}
	case sorte == lifxZones:
		b := zonesParBloc(len(p))
		for k := 0; k < len(p); k += b {
			n := min(b, len(p)-k)
			h := hsbk(moyenneGovee(p[k:k+n]), lum)
			d := le.AppendUint32(append([]byte{byte(k), byte(k + n - 1)}, h[:]...), fondu)
			out = append(out, messageLifx{lxZones, append(d, dernier(k+n == len(p)))})
		}
	case sorte == lifxMatrice:
		debut := 0
		for i, t := range tuiles {
			n, tampon := t.w*t.h, byte(0)
			if n > 64 { // plusieurs messages : tout préparer à part, puis montrer d'un coup
				tampon = 1
			}
			for k := 0; k < n; {
				lignes := max(1, min(64/max(1, t.w), t.h-k/t.w))
				d := []byte{byte(i), 1, tampon, 0, byte(k / t.w), byte(t.w)}
				if tampon == 1 {
					d = le.AppendUint32(d, 0)
				} else {
					d = le.AppendUint32(d, fondu)
				}
				for j := range 64 {
					var h [8]byte
					if j < lignes*t.w && k+j < n {
						h = hsbk(p[debut+k+j], lum)
					}
					d = append(d, h[:]...)
				}
				out = append(out, messageLifx{lxTuile64, d})
				k += lignes * t.w
			}
			if tampon == 1 {
				out = append(out, messageLifx{lxCopier, le.AppendUint32([]byte{byte(i), 1, 1, 0, 0, 0, 0, 0, byte(t.w), byte(t.h)}, fondu)})
				out[len(out)-1].data = append(out[len(out)-1].data, 0)
			}
			debut += n
		}
	default:
		h := hsbk(p[0], lum)
		out = append(out, messageLifx{lxCouleur, le.AppendUint32(append([]byte{0}, h[:]...), fondu)})
	}
	return
}

func dernier(oui bool) byte {
	if oui {
		return 1
	}
	return 0
}
