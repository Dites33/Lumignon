package main

// Son du PC : WASAPI en mode « loopback » donne ce que joue la sortie par défaut de Windows, sans
// matériel ni pilote en plus. Rien n'est écrit : seuls les derniers échantillons restent en mémoire.

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	coCreateInstance = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")

	clsidEnumerateur = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidEnumerateur   = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidClient        = windows.GUID{Data1: 0x1CB9AD4C, Data2: 0xDBFA, Data3: 0x4C32, Data4: [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidCapture       = windows.GUID{Data1: 0xC8ADBD64, Data2: 0xE71E, Data3: 0x48A0, Data4: [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}
)

// erreurSon : code rendu par Windows ; l'interface ne montre qu'un message général.
type erreurSon uint32

func (e erreurSon) Error() string { return fmt.Sprintf("0x%08x", uint32(e)) }

// objet COM : un pointeur vers sa table de fonctions.
type objet struct{ table *[16]uintptr }

// appel lance la fonction de rang n. Les pointeurs passés en uintptr restent valables le temps de l'appel.
//
//go:uintptrescapes
func (o *objet) appel(n int, args ...uintptr) error {
	r, _, _ := syscall.SyscallN(o.table[n], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	if int32(r) < 0 {
		return erreurSon(r)
	}
	return nil
}

func (o *objet) liberer() {
	if o != nil {
		o.appel(2)
	}
}

// formatSon suit WAVEFORMATEXTENSIBLE, dont le début est WAVEFORMATEX.
type formatSon struct {
	Etiquette, Canaux uint16
	Taux, Debit       uint32
	Bloc, Bits, Suite uint16
	Valides           uint16
	Masque            [4]byte
	Sous              [2]byte // deux premiers octets du sous-format : 1 entiers, 3 flottants
}

// sortie : l'écoute de la sortie par défaut.
type sortie struct {
	client, lecteur *objet
	id              string
	taux            float64
	canaux, bits    int
	flottant        bool
}

func sortieParDefaut(enum *objet) (dev *objet, id string, err error) {
	if err = enum.appel(4, 0, 1, uintptr(unsafe.Pointer(&dev))); err != nil { // eRender, eMultimedia
		return
	}
	var p *uint16
	if err = dev.appel(5, uintptr(unsafe.Pointer(&p))); err != nil {
		dev.liberer()
		return nil, "", err
	}
	id = windows.UTF16PtrToString(p)
	windows.CoTaskMemFree(unsafe.Pointer(p))
	return
}

func ouvrirSortie(enum *objet) (s *sortie, err error) {
	dev, id, err := sortieParDefaut(enum)
	if err != nil {
		return nil, err
	}
	defer dev.liberer()
	s = &sortie{id: id}
	defer func() {
		if err != nil {
			s.fermer()
			s = nil
		}
	}()
	if err = dev.appel(3, uintptr(unsafe.Pointer(&iidClient)), 23, 0, uintptr(unsafe.Pointer(&s.client))); err != nil {
		return
	}
	var f *formatSon
	if err = s.client.appel(8, uintptr(unsafe.Pointer(&f))); err != nil {
		return
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(f))
	genre := f.Etiquette
	if genre == 0xFFFE {
		genre = uint16(f.Sous[0]) | uint16(f.Sous[1])<<8
	}
	s.taux, s.canaux, s.bits, s.flottant = float64(f.Taux), int(f.Canaux), int(f.Bits), genre == 3
	if s.canaux < 1 || s.taux < 8000 || !(s.flottant && s.bits == 32 || genre == 1 && (s.bits == 16 || s.bits == 24 || s.bits == 32)) {
		return s, erreurSon(0x88890008) // format refusé
	}
	const partage, boucle, tampon = 0, 0x00020000, 5_000_000 // tampon de 500 ms
	if err = s.client.appel(3, partage, boucle, tampon, 0, uintptr(unsafe.Pointer(f)), 0); err != nil {
		return
	}
	if err = s.client.appel(14, uintptr(unsafe.Pointer(&iidCapture)), uintptr(unsafe.Pointer(&s.lecteur))); err != nil {
		return
	}
	err = s.client.appel(10)
	return
}

func (s *sortie) fermer() {
	if s == nil {
		return
	}
	if s.client != nil {
		s.client.appel(11)
	}
	s.lecteur.liberer()
	s.client.liberer()
}

// lire vide ce qui est arrivé, mélangé sur un canal.
func (s *sortie) lire() (ech []float64, err error) {
	for {
		var n uint32
		if err = s.lecteur.appel(5, uintptr(unsafe.Pointer(&n))); err != nil || n == 0 {
			return
		}
		var p *byte
		var etat uint32
		if err = s.lecteur.appel(3, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&etat)), 0, 0); err != nil {
			return
		}
		if etat&2 != 0 || p == nil { // silence
			ech = append(ech, make([]float64, n)...)
		} else {
			ech = append(ech, melanger(unsafe.Slice(p, int(n)*s.canaux*s.bits/8), s.canaux, s.bits, s.flottant)...)
		}
		if err = s.lecteur.appel(4, uintptr(n)); err != nil {
			return
		}
	}
}

var capterPC = func(stop chan struct{}, pret chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	refus := errors.New("Le son du PC ne peut pas être écouté. Vérifiez qu'une sortie audio est active dans Windows.")
	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err != nil && err != syscall.Errno(1) { // 1 : déjà fait
		pret <- refus
		return
	}
	defer windows.CoUninitialize()
	var enum *objet
	r, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&clsidEnumerateur)), 0, 23, uintptr(unsafe.Pointer(&iidEnumerateur)), uintptr(unsafe.Pointer(&enum)))
	if int32(r) < 0 || enum == nil {
		pret <- refus
		return
	}
	defer enum.liberer()
	s, err := ouvrirSortie(enum)
	if err != nil {
		pret <- refus
		return
	}
	defer func() { s.fermer() }()
	pret <- nil
	a := &analyseur{taux: s.taux}
	tic := time.NewTicker(time.Second / cadenceMusique)
	defer tic.Stop()
	for tour := 1; ; tour++ {
		select {
		case <-stop:
			return
		case <-tic.C:
		}
		if s != nil && tour%(2*cadenceMusique) == 0 { // la sortie a changé dans Windows : la suivre
			if dev, id, err := sortieParDefaut(enum); err == nil {
				dev.liberer()
				if id != s.id {
					s.fermer()
					s = nil
				}
			}
		}
		if s == nil && tour%10 == 0 {
			if s, err = ouvrirSortie(enum); err == nil {
				a = &analyseur{taux: s.taux}
			}
		}
		var ech []float64
		if s != nil {
			if ech, err = s.lire(); err != nil { // casque débranché, par exemple
				s.fermer()
				s = nil
			}
		}
		if len(ech) == 0 { // rien ne joue : Windows n'envoie pas de silence
			ech = make([]float64, int(a.taux)/cadenceMusique)
		}
		a.ajouter(ech)
		sonPC.noter(a.mesurer())
	}
}
