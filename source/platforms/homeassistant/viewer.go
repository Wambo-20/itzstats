package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Zugriff in Home Assistant: Administratoren dürfen alles, alle anderen nur
// ansehen. Entschieden wird bei jeder Anfrage hier und nie in der Oberfläche.
// Was beim Ansehen erlaubt ist, steht in view_only.go.

const viewerDenied = "Nur ansehen: Dafür brauchst du ein Administrator-Konto in Home Assistant."
const adminGroup = "system-admin"
const groupsHeader = "X-Remote-User-Groups"

// Erst ab diesem Supervisor vertrauen wir der Gruppenangabe. Ältere kennen sie
// nicht und könnten einen vom Browser erfundenen Wert durchreichen.
var minSupervisor = [3]int{2026, 12, 0}

type supervisorCheck struct {
	mu   sync.Mutex
	ok   bool
	next time.Time
	read func() (string, error)
}

func (s *supervisorCheck) trusted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ok || time.Now().Before(s.next) {
		return s.ok
	}
	v, e := s.read()
	s.ok = e == nil && supervisorAtLeast(v, minSupervisor)
	s.next = time.Now().Add(5 * time.Second)
	return s.ok
}
func supervisorAtLeast(v string, min [3]int) bool {
	parts := strings.Split(v, ".")
	if len(parts) < 3 {
		return false
	}
	for i := range min {
		n, e := strconv.Atoi(parts[i])
		if e != nil || n < min[i] {
			return false
		}
		if n > min[i] {
			return true
		}
	}
	return true
}

// /info steht laut Home Assistant jeder App ohne weitere Rechte offen.
func supervisorVersion(base, token string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", base+"/info", nil)
	if e != nil {
		return "", e
	}
	req.Header.Set("Authorization", "Bearer "+token)
	r, e := haClient.Do(req)
	if e != nil {
		return "", e
	}
	defer r.Body.Close()
	var v struct {
		Data struct {
			Supervisor string `json:"supervisor"`
		} `json:"data"`
	}
	e = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&v)
	return v.Data.Supervisor, e
}

func isAdmin(r *http.Request) bool {
	values := r.Header.Values(groupsHeader)
	if len(values) != 1 {
		return false
	}
	for _, g := range strings.Split(values[0], ",") {
		if strings.TrimSpace(g) == adminGroup {
			return true
		}
	}
	return false
}

// ingressHandler ist der einzige Weg zur Oberfläche und läuft vor handler.
func ingressHandler(token string) http.Handler {
	check := &supervisorCheck{read: func() (string, error) { return supervisorVersion("http://supervisor", os.Getenv("SUPERVISOR_TOKEN")) }}
	return viewerGate(handler(token), check.trusted)
}
func viewerGate(next http.Handler, trusted func() bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok := trusted()
		if ok && isAdmin(r) {
			next.ServeHTTP(w, r)
			return
		}
		reason := "user"
		if !ok {
			reason = "supervisor"
		}
		viewOnly(next, w, r, reason, viewerDenied)
	})
}
