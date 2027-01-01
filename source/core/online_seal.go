package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
)

// Set only by the release build, with a new key for every package. Empty in packages built by others.
// itzStats itself never checks it. Everything except itzStats Online works the same without it.
var onlineSealSeed string

// onlineSeal signs a request with the key of the official package. The public half is published in
// updates/online-keys.json. The server may ask for it. It raises the bar for changed packages, but whoever
// takes the key out of an official package can still copy it. So it is no proof against cheating.
func onlineSeal(r *http.Request, key string, body []byte) {
	seed, e := base64.RawURLEncoding.DecodeString(onlineSealSeed)
	if e != nil || len(seed) != ed25519.SeedSize {
		return
	}
	private := ed25519.NewKeyFromSeed(seed)
	public := base64.RawURLEncoding.EncodeToString(private.Public().(ed25519.PublicKey))
	sum := func(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
	text := strings.Join([]string{"itzstats-seal-1", r.Method, r.URL.Path, r.Header.Get("X-ItzStats-Version"), sum([]byte(key)), sum(body)}, "\n")
	r.Header.Set("X-ItzStats-Seal", "1."+public+"."+base64.RawURLEncoding.EncodeToString(ed25519.Sign(private, []byte(text))))
}
