module lumignon

go 1.27.5

require (
	fyne.io/systray v1.12.2
	github.com/jchv/go-webview2 v0.0.0-20260205173254-56598839c808
	golang.org/x/sys v0.30.0
)

require (
	github.com/godbus/dbus/v5 v5.1.0 // indirect
	github.com/jchv/go-winloader v0.0.0-20250406163304-c1995be93bd1 // indirect
)

// Mêmes modules, pris directement sur GitHub.
replace (
	fyne.io/systray => github.com/fyne-io/systray v1.12.2
	golang.org/x/sys => github.com/golang/sys v0.30.0
)
