//go:build !windows

package main

import (
	"fmt"
	"net/http"
)

// Hors Windows : simple serveur pour le développement.
func main() {
	fmt.Println("http://127.0.0.1:8777/")
	http.ListenAndServe("127.0.0.1:8777", routes())
}
