package main

import (
	"fmt"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginGuardSlowsGuessing(t *testing.T) {
	h := handler("hub-test-password-123", "session")
	get := func(addr, pass string) int {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = addr + ":1000"
		if pass != "" {
			r.SetBasicAuth("itzstats", pass)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for i := 0; i < 50; i++ {
		if c := get("192.168.1.8", "altes-passwort-123"); c != 401 {
			t.Fatal("Wiederholtes altes Passwort sperrt:", c)
		}
		if c := get("192.168.1.8", ""); c != 401 {
			t.Fatal("Aufruf ohne Passwort zählt mit:", c)
		}
	}
	if c := get("192.168.1.8", "hub-test-password-123"); c != 200 {
		t.Fatal(c)
	}
	for i := 0; i < loginTries; i++ {
		if c := get("192.168.1.9", fmt.Sprint("falsch", i)); c != 401 {
			t.Fatal(i, c)
		}
	}
	if c := get("192.168.1.9", "hub-test-password-123"); c != 429 {
		t.Fatal("Bremse greift nicht:", c)
	}
	if c := get("192.168.1.8", "hub-test-password-123"); c != 200 {
		t.Fatal("Anderes Gerät ausgesperrt:", c)
	}
}

func TestLoginGuardEndsAndStaysSmall(t *testing.T) {
	g, now := &loginGuard{}, time.Now()
	for i := 0; i < loginTries; i++ {
		g.failed("a", [32]byte{byte(i)}, now)
	}
	if !g.blocked("a", now.Add(loginWindow-time.Second)) || g.blocked("a", now.Add(loginWindow)) {
		t.Fatal("Sperre dauert nicht eine Minute")
	}
	for i := 0; i < 3*loginHosts; i++ {
		g.failed(fmt.Sprint("h", i), [32]byte{1}, now)
	}
	if len(g.hosts) > loginHosts+1 {
		t.Fatal("Liste wächst unbegrenzt:", len(g.hosts))
	}
	for i := 0; i < loginTries; i++ {
		g.failed(fmt.Sprint("neu", i), [32]byte{2, byte(i)}, now)
	}
	if !g.blocked("noch eine", now) {
		t.Fatal("Viele Adressen umgehen die Bremse")
	}
}
