package main

// Adresses et réseaux : Lumignon ne parle qu'à des appareils du réseau local.

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

const (
	reseauxMax = 8
	prefixeMin = 22 // 1 022 adresses au plus par réseau
)

// adresseLocale est remplacée dans les tests, dont les fausses guirlandes sont sur 127.0.0.1.
var adresseLocale = estLocale

// estLocale écarte Internet et ce PC : ni une saisie ni un appareil ne peut y envoyer Lumignon.
func estLocale(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is4() && (a.IsPrivate() || a.IsLinkLocalUnicast())
}

// lireReseau accepte 192.168.2.0, 192.168.2.0/24 ou 192.168.2.0/255.255.255.0.
func lireReseau(s string) (netip.Prefix, error) {
	var vide netip.Prefix
	ad, masque, avecMasque := strings.Cut(strings.ReplaceAll(s, " ", ""), "/")
	if !avecMasque {
		masque = "24"
	}
	if m := net.ParseIP(masque).To4(); m != nil {
		n, total := net.IPMask(m).Size()
		if total == 0 {
			return vide, errors.New("Masque de sous-réseau invalide : " + masque + ".")
		}
		masque = prefixeTexte(n)
	}
	p, err := netip.ParsePrefix(ad + "/" + masque)
	if err != nil || !p.Addr().Is4() {
		return vide, errors.New("Adresse de réseau invalide. Exemple : 192.168.2.0.")
	}
	p = p.Masked()
	if !estLocale(p.Addr().String()) {
		return vide, errors.New("Seuls les réseaux privés sont acceptés : 192.168.x.x, 10.x.x.x ou 172.16.x.x à 172.31.x.x.")
	}
	if p.Bits() < prefixeMin || p.Bits() > 30 {
		return vide, errors.New("Le masque doit être compris entre /22 et /30.")
	}
	return p, nil
}

func prefixeTexte(n int) string {
	return strings.TrimPrefix(netip.PrefixFrom(netip.IPv4Unspecified(), n).String(), "0.0.0.0/")
}

// lireReseaux valide une liste, sans doublon.
func lireReseaux(l []string) ([]string, error) {
	out := []string{}
	for _, s := range l {
		p, err := lireReseau(s)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, p.String()) {
			out = append(out, p.String())
		}
	}
	if len(out) > reseauxMax {
		return nil, errors.New("Huit réseaux supplémentaires au plus.")
	}
	return out, nil
}

// reseauxValides garde ce qui est lisible dans un fichier de réglages plus ancien.
func reseauxValides(l []string) []string {
	out := []string{}
	for _, s := range l {
		if p, err := lireReseau(s); err == nil && len(out) < reseauxMax && !slices.Contains(out, p.String()) {
			out = append(out, p.String())
		}
	}
	return out
}

// adresses énumère les machines possibles d'un réseau.
func adresses(p netip.Prefix) []string {
	var out []string
	for a := p.Masked().Addr().Next(); p.Contains(a) && p.Contains(a.Next()); a = a.Next() {
		out = append(out, a.String())
	}
	return out
}

// reseauxDuPC : les réseaux privés des cartes actives, ramenés à 254 adresses autour du PC s'ils sont vastes.
func reseauxDuPC() []netip.Prefix {
	var out []netip.Prefix
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		ads, _ := i.Addrs()
		for _, ad := range ads {
			p, err := netip.ParsePrefix(ad.String())
			if err != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() {
				continue
			}
			if p.Bits() < prefixeMin {
				p = netip.PrefixFrom(p.Addr(), 24)
			}
			if p = p.Masked(); p.Bits() <= 30 && !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	return out
}

// sansRedirection : une guirlande n'a aucune raison d'envoyer Lumignon ailleurs.
func sansRedirection(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
