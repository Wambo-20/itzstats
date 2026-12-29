//go:build go1.24

package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
)

// Eigene Datei, weil crypto/pbkdf2 neuer ist als der Sprachstand in go.mod.
func backupKey(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, backupKeyRounds, 32)
}
