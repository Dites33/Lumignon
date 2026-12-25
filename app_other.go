//go:build !windows

package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

// languesDuSysteme lit LANG, comme les autres programmes.
func languesDuSysteme() []string { return strings.Split(os.Getenv("LANG"), ":") }

// Hors Windows : simple serveur pour le développement.
func main() {
	servir()
	port := os.Getenv("LUMIGNON_PORT")
	if port == "" {
		port = "48630"
	}
	fmt.Println("http://127.0.0.1:" + port + "/")
	fmt.Println(http.ListenAndServe("127.0.0.1:"+port, routes()))
}

func demarrageAuto(bool) error { return nil }
