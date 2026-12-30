package main

import (
	"sync"
	"time"
)

const (
	loginTries  = 10
	loginWindow = time.Minute
	loginHosts  = 1024
)

// loginGuard bremst das Durchprobieren von Passwörtern. Es zählen nur verschiedene
// falsche Passwörter je Gerät: Ein offener Tab mit einem alten Passwort sperrt niemanden aus.
type loginGuard struct {
	mu    sync.Mutex
	hosts map[string]*loginFailures
}

type loginFailures struct {
	start time.Time
	tried map[[32]byte]bool
}

func (g *loginGuard) current(host string, now time.Time) *loginFailures {
	f := g.hosts[host]
	if f != nil && now.Sub(f.start) >= loginWindow {
		delete(g.hosts, host)
		return nil
	}
	return f
}

func (g *loginGuard) blocked(host string, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	f := g.current(host, now)
	if f == nil && len(g.hosts) >= loginHosts {
		f = g.current("", now)
	}
	return f != nil && len(f.tried) >= loginTries
}

func (g *loginGuard) failed(host string, secret [32]byte, now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	f := g.current(host, now)
	if f == nil {
		if g.hosts == nil {
			g.hosts = map[string]*loginFailures{}
		}
		if len(g.hosts) >= loginHosts {
			for h := range g.hosts {
				g.current(h, now)
			}
			// Sind immer noch zu viele Adressen gemerkt, teilen sich alle neuen eine gemeinsame Bremse.
			if len(g.hosts) >= loginHosts {
				host = ""
				f = g.current(host, now)
			}
		}
		if f == nil {
			f = &loginFailures{start: now, tried: map[[32]byte]bool{}}
			g.hosts[host] = f
		}
	}
	if len(f.tried) < loginTries {
		f.tried[secret] = true
		if len(f.tried) == loginTries {
			f.start = now
		}
	}
}
