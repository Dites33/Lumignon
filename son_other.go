//go:build !windows

package main

import "errors"

var capterPC = func(stop chan struct{}, pret chan<- error) {
	pret <- errors.New("Le son du PC ne peut être suivi que sous Windows.")
}
