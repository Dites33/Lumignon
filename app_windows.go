package main

import (
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	webview2 "github.com/jchv/go-webview2"
)

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return
	}
	go http.Serve(ln, routes())
	url := "http://" + ln.Addr().String() + "/"

	cache, _ := os.UserCacheDir()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(cache, "Lumignon"),
		WindowOptions: webview2.WindowOptions{
			Title: "Lumignon", Width: 1100, Height: 720, IconId: 1, Center: true,
		},
	})
	if w == nil {
		// WebView2 absent : on ouvre le navigateur par défaut.
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		select {}
	}
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
}
