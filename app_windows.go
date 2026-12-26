package main

// Deux processus : le premier reste en arrière-plan (icône près de l'horloge, programmation),
// le second n'est que la fenêtre. La fermer n'arrête donc pas la programmation.

import (
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/systray"
	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed winres/icone.ico
var icone []byte

func main() {
	charger()
	if len(os.Args) > 2 && os.Args[1] == "--fenetre" {
		fenetre(os.Args[2])
		return
	}
	fond := len(os.Args) > 1 && os.Args[1] == "--fond"
	fPort := filepath.Join(dossier, "adresse")
	if b, err := os.ReadFile(fPort); err == nil {
		if v, e := versionActive(string(b)); v == version && e == empreinte() {
			if !fond {
				ouvrirFenetre(string(b))
			}
			return
		} else if v != "" && !remplacer(string(b)) {
			if !fond {
				avertir(traduire(langueActive(), "Une autre version de Lumignon ({0}) est ouverte. Quittez-la par son icône près de l'horloge, puis relancez ce fichier.", v))
			}
			return
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:48630")
	if err != nil {
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return
		}
	}
	adresse := "http://" + ln.Addr().String() + "/"
	os.WriteFile(fPort, []byte(adresse), 0o600)
	quitter = systray.Quit
	servir()
	srv := &http.Server{Handler: routes(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 64 << 10}
	go srv.Serve(ln)
	systray.Run(func() {
		systray.SetIcon(icone)
		systray.SetTitle("Lumignon")
		systray.SetTooltip("Lumignon")
		mu.Lock()
		l := langueActive()
		mu.Unlock()
		ouvrir := systray.AddMenuItem(traduire(l, "Ouvrir Lumignon"), "")
		eteint := systray.AddMenuItem(traduire(l, "Tout éteindre"), "")
		systray.AddSeparator()
		sortir := systray.AddMenuItem(traduire(l, "Quitter Lumignon"), "")
		mu.Lock()
		surLangue = func(l string) {
			ouvrir.SetTitle(traduire(l, "Ouvrir Lumignon"))
			eteint.SetTitle(traduire(l, "Tout éteindre"))
			sortir.SetTitle(traduire(l, "Quitter Lumignon"))
		}
		mu.Unlock()
		systray.SetOnTapped(func() { ouvrirFenetre(adresse) })

		go func() {
			for {
				select {
				case <-ouvrir.ClickedCh:
					ouvrirFenetre(adresse)
				case <-eteint.ClickedCh:
					go eteindreListe([]string{"*"})
				case <-sortir.ClickedCh:
					systray.Quit()
				}
			}
		}()
		if !fond {
			ouvrirFenetre(adresse)
		}
	}, func() {
		if vueOuverte != nil {
			vueOuverte.Process.Kill()
		}
		os.Remove(fPort)
	})
}

// versionActive renvoie la version et l'empreinte du Lumignon déjà lancé, ou rien.
func versionActive(adresse string) (string, string) {
	if !strings.HasPrefix(adresse, "http://127.0.0.1:") {
		return "", ""
	}
	c := http.Client{Timeout: time.Second}
	res, err := c.Get(adresse + "api/ping")
	if err != nil {
		return "", ""
	}
	defer res.Body.Close()
	var r struct{ App, Version, Empreinte string }
	if json.NewDecoder(res.Body).Decode(&r) != nil || r.App != "lumignon" {
		return "", ""
	}
	return r.Version, r.Empreinte
}

// remplacer demande à l'autre version de se fermer et attend qu'elle ait fini.
func remplacer(adresse string) bool {
	req, err := http.NewRequest("POST", adresse+"api/quitter", nil)
	if err != nil {
		return false
	}
	req.Header.Set("X-Lumignon", "1")
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	if res.StatusCode != 200 { // les versions d'avant ne savent pas se fermer sur demande
		return false
	}
	for range 50 {
		time.Sleep(100 * time.Millisecond)
		if v, _ := versionActive(adresse); v == "" {
			time.Sleep(300 * time.Millisecond) // elle efface son fichier d'adresse en partant
			return true
		}
	}
	return false
}

func avertir(s string) {
	t, _ := windows.UTF16PtrFromString(s)
	n, _ := windows.UTF16PtrFromString("Lumignon")
	windows.MessageBox(0, t, n, windows.MB_OK|windows.MB_ICONWARNING|windows.MB_SETFOREGROUND)
}

func languesDuSysteme() []string {
	l, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return l
}

var vueOuverte *exec.Cmd

func ouvrirFenetre(adresse string) {
	if h := trouverFenetre(); h != 0 {
		montrer.Call(h, 9) // SW_RESTORE
		devant.Call(h)
		return
	}
	moi, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(moi, "--fenetre", adresse)
	if cmd.Start() != nil {
		return
	}
	vueOuverte = cmd
	go func() {
		cmd.Wait()
		mu.Lock()
		rester := cfg.ArrierePlan
		mu.Unlock()
		if !rester && vueOuverte == cmd {
			systray.Quit()
		}
	}()
}

var (
	user32    = windows.NewLazySystemDLL("user32.dll")
	trouver   = user32.NewProc("FindWindowW")
	montrer   = user32.NewProc("ShowWindow")
	devant    = user32.NewProc("SetForegroundWindow")
	dwm       = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	titreVue  = "Lumignon"
	classeVue = "webview"
)

func trouverFenetre() uintptr {
	c, _ := syscall.UTF16PtrFromString(classeVue)
	t, _ := syscall.UTF16PtrFromString(titreVue)
	h, _, _ := trouver.Call(uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)))
	return h
}

func fenetre(url string) {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(dossier, "vue"),
		WindowOptions: webview2.WindowOptions{
			Title: titreVue, Width: 1320, Height: 860, IconId: 1, Center: true,
		},
	})
	if w == nil { // WebView2 absent : navigateur par défaut
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Run()
		return
	}
	defer w.Destroy()
	w.SetSize(980, 640, webview2.HintMin)
	w.Bind("titreSombre", func(on bool) { // la barre de titre suit le mode clair ou sombre
		w.Dispatch(func() {
			var v int32
			if on {
				v = 1
			}
			dwm.Call(uintptr(w.Window()), 20, uintptr(unsafe.Pointer(&v)), 4)
		})
	})
	w.Bind("ouvrirLien", func(u string) {
		if strings.HasPrefix(u, "https://") {
			exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
		}
	})
	w.Navigate(url)
	w.Run()
}

func demarrageAuto(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue("Lumignon"); err != nil && err != registry.ErrNotExist {
			return err
		}
		return nil
	}
	moi, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue("Lumignon", `"`+moi+`" --fond`)
}
