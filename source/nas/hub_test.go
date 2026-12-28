package main

import (
	"crypto/x509"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	bolt "go.etcd.io/bbolt"
)

func TestHubUIAndIdentity(t *testing.T) {
	t.Setenv("ITZSTATS_HUB", "true")
	if serverPlatform() != "Hub" || strings.Contains(serverPage(), "Im Docker-Projekt ITZSTATS_SYNC") || !strings.Contains(serverPage(), "Hub-Beta") {
		t.Fatal("Hub interface contains wrong instructions")
	}
	id, err := makeSyncIdentity()
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(id.Cert)
	if err != nil || cert.Subject.CommonName != "itzStats Hub" || cert.VerifyHostname("itzstats.local") != nil {
		t.Fatal("Hub identity", err)
	}
	oldDB := db
	db, err = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close(); db = oldDB }()
	h := handler("hub-test-password-123", "session")
	r := httptest.NewRequest("POST", "/api", strings.NewReader(`{"Op":"status"}`))
	r.RemoteAddr = "192.168.1.12:1000"
	r.SetBasicAuth("itzstats", "hub-test-password-123")
	r.Header.Set("X-ItzStats-Token", "session")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var reply struct {
		Value struct{ Platform string }
		Error string
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &reply) != nil || reply.Value.Platform != "Hub" || reply.Error != "" {
		t.Fatal(w.Code, w.Body.String())
	}
}
