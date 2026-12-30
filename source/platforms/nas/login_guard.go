package main

import (
	"fmt"
	"html"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	loginTries  = 3
	loginForget = time.Hour
	loginHosts  = 1024
)

// Nach drei falschen Passwörtern wächst die Sperre mit jedem weiteren.
var loginLocks = []time.Duration{time.Minute, 5 * time.Minute, time.Hour}

// loginGuard bremst das Durchprobieren von Passwörtern je Adresse. Es zählen nur verschiedene
// falsche Passwörter: Ein offener Tab mit einem alten Passwort sperrt niemanden aus.
type loginGuard struct {
	mu    sync.Mutex
	hosts map[string]*loginFailures
}

type loginFailures struct {
	until time.Time // Ende der Sperre oder Zeit des letzten gezählten Fehlers
	tried map[[32]byte]bool
}

func (g *loginGuard) current(host string, now time.Time) *loginFailures {
	f := g.hosts[host]
	if f != nil && now.Sub(f.until) >= loginForget {
		delete(g.hosts, host)
		return nil
	}
	return f
}

// check meldet, ob die Anmeldung gilt, und sonst die Restzeit einer Sperre.
// Während der Sperre gilt auch das richtige Passwort nicht, sonst ließe sich weiter raten.
func (g *loginGuard) check(host string, given, correct bool, secret [32]byte, now time.Time) (bool, time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	f := g.current(host, now)
	if f == nil && len(g.hosts) >= loginHosts {
		for h := range g.hosts {
			g.current(h, now)
		}
		// Sind immer noch zu viele Adressen gemerkt, teilen sich alle neuen eine gemeinsame Bremse.
		if len(g.hosts) >= loginHosts {
			host = ""
			f = g.current(host, now)
		}
	}
	if f != nil && f.until.After(now) {
		return false, f.until.Sub(now)
	}
	if !given || correct {
		return given, 0
	}
	if f == nil {
		if g.hosts == nil {
			g.hosts = map[string]*loginFailures{}
		}
		f = &loginFailures{tried: map[[32]byte]bool{}}
		g.hosts[host] = f
	}
	if f.tried[secret] {
		return false, 0
	}
	f.tried[secret] = true
	f.until = now
	if len(f.tried) < loginTries {
		return false, 0
	}
	step := min(len(f.tried)-loginTries, len(loginLocks)-1)
	// Diese Adressen können viele Geräte sein (lokaler Proxy, gemeinsame Bremse): nur kurz sperren.
	if ip := net.ParseIP(host); ip == nil || ip.IsLoopback() {
		step = 0
	}
	f.until = now.Add(loginLocks[step])
	return false, loginLocks[step]
}

func loginLocked(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	seconds := int((wait + time.Second - 1) / time.Second)
	text := fmt.Sprintf("Zu viele falsche Passwörter. Noch %s gesperrt.", loginWait(seconds))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	if r.URL.Path != "/" || r.Method != "GET" {
		http.Error(w, text, http.StatusTooManyRequests)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusTooManyRequests)
	fmt.Fprintf(w, loginLockedPage, html.EscapeString(loginWait(seconds)), seconds)
}

func loginWait(seconds int) string {
	if seconds >= 3600 {
		return "1 Stunde"
	}
	return fmt.Sprintf("%d:%02d Minuten", seconds/60, seconds%60)
}

const loginLockedPage = `<!doctype html><html lang="de"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>itzStats gesperrt</title>
<style>:root{color-scheme:light dark}body{margin:0;min-height:100vh;display:grid;place-items:center;font:17px/1.5 system-ui,sans-serif;background:light-dark(#f3f5f8,#0d141e);color:light-dark(#17202c,#eef3f9)}main{max-width:25rem;padding:2rem;text-align:center}h1{font-size:1.5rem;margin:0 0 1rem}#t{display:block;font-size:2rem;font-weight:600;font-variant-numeric:tabular-nums;margin:.25rem 0 1rem}p{margin:0 0 1rem}</style></head>
<body><main><h1>Anmeldung gesperrt</h1><p>Von diesem Gerät kamen zu viele falsche Passwörter. Noch gesperrt:<strong id="t">%s</strong></p><p>Danach kannst du dich hier wieder anmelden. Jedes weitere falsche Passwort verlängert die Sperre, auf höchstens eine Stunde. Deine Drucke werden weiter erfasst.</p></main>
<script>const end=Date.now()+%d*1000,t=document.getElementById('t');function tick(){const s=Math.ceil((end-Date.now())/1000);if(s<=0){location.reload();return}t.textContent=s>=3600?'1 Stunde':Math.floor(s/60)+':'+String(s%%60).padStart(2,'0')+' Minuten';setTimeout(tick,500)}tick()</script></body></html>`
