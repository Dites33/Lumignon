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
	if b, err := os.ReadFile(fPort); err == nil && vivant(string(b)) {
		if !fond {
			ouvrirFenetre(string(b))
		}
		return
	}
	ln, err := net.Listen("tcp", "127.0.0.1:48630")
	if err != nil {
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return
		}
	}
	adresse := "http://" + ln.Addr().String() + "/"
	os.WriteFile(fPort, []byte(adresse), 0o600)
	servir()
	srv := &http.Server{Handler: routes(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 64 << 10}
	go srv.Serve(ln)
	systray.Run(func() {
		systray.SetIcon(icone)
		systray.SetTitle("Lumignon")
		systray.SetTooltip("Lumignon")
		ouvrir := systray.AddMenuItem("Ouvrir Lumignon", "")
		eteint := systray.AddMenuItem("Tout éteindre", "")
		systray.AddSeparator()
		quitter := systray.AddMenuItem("Quitter", "La programmation s'arrête")
		systray.SetOnTapped(func() { ouvrirFenetre(adresse) })

		go func() {
			for {
				select {
				case <-ouvrir.ClickedCh:
					ouvrirFenetre(adresse)
				case <-eteint.ClickedCh:
					go eteindreListe([]string{"*"})
				case <-quitter.ClickedCh:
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

func vivant(adresse string) bool {
	if !strings.HasPrefix(adresse, "http://127.0.0.1:") {
		return false
	}
	c := http.Client{Timeout: time.Second}
	res, err := c.Get(adresse + "api/ping")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var r struct{ App string }
	return json.NewDecoder(res.Body).Decode(&r) == nil && r.App == "lumignon"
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
	user32    = syscall.NewLazyDLL("user32.dll")
	trouver   = user32.NewProc("FindWindowW")
	montrer   = user32.NewProc("ShowWindow")
	devant    = user32.NewProc("SetForegroundWindow")
	dwm       = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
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
