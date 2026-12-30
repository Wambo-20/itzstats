package main

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLoginGuardSlowsGuessing(t *testing.T) {
	h := handler("hub-test-password-123", "session")
	get := func(addr, pass string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = addr + ":1000"
		if pass != "" {
			r.SetBasicAuth("itzstats", pass)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for i := 0; i < 50; i++ {
		if c := get("192.168.1.8", "altes-passwort-123").Code; c != 401 {
			t.Fatal("Wiederholtes altes Passwort sperrt:", c)
		}
		if c := get("192.168.1.8", "").Code; c != 401 {
			t.Fatal("Aufruf ohne Passwort zählt mit:", c)
		}
	}
	if c := get("192.168.1.8", "hub-test-password-123").Code; c != 200 {
		t.Fatal(c)
	}
	for i := 1; i < loginTries; i++ {
		if c := get("192.168.1.9", fmt.Sprint("falsch", i)).Code; c != 401 {
			t.Fatal(i, c)
		}
	}
	w := get("192.168.1.9", "falsch")
	if w.Code != 429 || w.Header().Get("Retry-After") != "60" || w.Header().Get("WWW-Authenticate") != "" || !strings.Contains(w.Body.String(), "1:00 Minuten") {
		t.Fatal("Sperre oder Hinweis fehlt:", w.Code, w.Header())
	}
	for _, pass := range []string{"", "hub-test-password-123"} {
		if c := get("192.168.1.9", pass).Code; c != 429 {
			t.Fatal("Sperre greift nicht:", c)
		}
	}
	if c := get("192.168.1.8", "hub-test-password-123").Code; c != 200 {
		t.Fatal("Anderes Gerät ausgesperrt:", c)
	}
}

func TestLoginGuardLocksGrow(t *testing.T) {
	g, now, n := &loginGuard{}, time.Now(), byte(0)
	wrong := func(host string) time.Duration {
		n++
		_, wait := g.check(host, true, false, [32]byte{n}, now)
		return wait
	}
	for i, want := range []time.Duration{0, 0, time.Minute, 5 * time.Minute, time.Hour, time.Hour} {
		if got := wrong("192.168.1.9"); got != want {
			t.Fatal(i, got, want)
		}
		now = now.Add(want - time.Second)
		if ok, wait := g.check("192.168.1.9", true, true, [32]byte{}, now); want > 0 && (ok || wait != time.Second) {
			t.Fatal("Sperre endet zu früh:", i, ok, wait)
		}
		now = now.Add(time.Second)
		// Das schon gezählte Passwort verlängert nichts, das richtige gilt wieder.
		if _, wait := g.check("192.168.1.9", true, false, [32]byte{n}, now); wait != 0 {
			t.Fatal("Altes Passwort zählt erneut:", i, wait)
		}
		if ok, _ := g.check("192.168.1.9", true, true, [32]byte{}, now); !ok {
			t.Fatal("Richtiges Passwort bleibt gesperrt:", i)
		}
	}
	now = now.Add(loginForget)
	if wait := wrong("192.168.1.9"); wait != 0 {
		t.Fatal("Alte Fehler werden nicht vergessen:", wait)
	}
	for i := 0; i < 6; i++ {
		if wait := wrong("127.0.0.1"); wait > time.Minute {
			t.Fatal("Lokale Adresse zu lange gesperrt:", wait)
		}
		now = now.Add(time.Minute)
	}
}

func TestLoginGuardStaysSmall(t *testing.T) {
	g, now := &loginGuard{}, time.Now()
	last := time.Duration(0)
	for i := 0; i < 3*loginHosts; i++ {
		_, last = g.check(fmt.Sprint("fd00::", i), true, false, [32]byte{byte(i), byte(i >> 8)}, now)
	}
	if len(g.hosts) > loginHosts+1 {
		t.Fatal("Liste wächst unbegrenzt:", len(g.hosts))
	}
	if last != time.Minute {
		t.Fatal("Viele Adressen umgehen die Bremse:", last)
	}
}
