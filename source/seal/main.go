// Erzeugt für jedes gebaute Paket einen neuen Schlüssel für den Echtheitsnachweis gegenüber itzStats Online.
// Aufruf: go run main.go ZIEL. Der öffentliche Teil steht danach in ZIEL, der geheime geht nur an die Ausgabe
// und wird direkt in das Paket gebaut. Er wird nirgends gespeichert.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err == nil && len(os.Args) != 2 {
		err = fmt.Errorf("Aufruf: main.go ZIEL")
	}
	if err == nil {
		err = os.WriteFile(os.Args[1], []byte(base64.RawURLEncoding.EncodeToString(public)+"\n"), 0644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(base64.RawURLEncoding.EncodeToString(private.Seed()))
}
