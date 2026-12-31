package main

import (
	"crypto/sha256"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// Android-App: Auf Wunsch zeigt sie die Statistik auch anderen Geräten im selben WLAN, nur zum Ansehen.
// Den Zugang öffnet der QR-Code. Sein Schlüssel ist zufällig und wird bei jedem Einschalten neu erzeugt.
const lanDenied = "Nur ansehen: Ändern geht nur in der App auf dem Gerät mit dem itzStats Hub."

const lanPage = `<!doctype html><html lang="de"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>itzStats</title><style>:root{color-scheme:light dark}body{margin:0;min-height:100vh;display:grid;place-items:center;font:17px/1.5 system-ui,sans-serif;background:light-dark(#eef3f9,#0c131e);color:light-dark(#131c2e,#f1f5fb)}main{max-width:24rem;padding:2rem;text-align:center}h1{font-size:1.5rem}</style></head><body><main><h1>QR-Code scannen</h1><p>Öffne auf dem Gerät mit dem itzStats Hub „QR-Code zeigen“ und scanne ihn mit der Kamera dieses Geräts. Wurde der Zugang neu eingeschaltet, gilt der alte Code nicht mehr.</p></main></body></html>`

func lanView(next http.Handler, password, key string) http.Handler {
	want, guard := sha256.Sum256([]byte(key)), &loginGuard{}
	sessions := newLoginSessions([]byte(key), "lan", want)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, e := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if e != nil || ip == nil || (!ip.IsPrivate() && !ip.IsLoopback()) {
			http.Error(w, "Nur im privaten Netzwerk verfügbar", 403)
			return
		}
		given, opened := strings.CutPrefix(r.URL.Path, "/zugang/")
		opened = opened && r.Method == "GET"
		ok, _, _ := sessions.valid(r, time.Now())
		if !ok || opened {
			got := sha256.Sum256([]byte(given))
			allowed, wait := guard.check(host, opened, opened && got == want, got, time.Now())
			if wait > 0 {
				loginLocked(w, r, wait)
				return
			}
			if !allowed {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Referrer-Policy", "no-referrer")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(lanPage))
				return
			}
			// Der Schlüssel bleibt in der Adresse: So funktioniert auch das Symbol auf dem Startbildschirm.
			sessions.issue(w, r, true, time.Now())
		}
		in := r.Clone(r.Context())
		in.RemoteAddr = "127.0.0.1:1"
		in.Header = http.Header{"Content-Type": {"application/json"}, "X-Itzstats-Token": r.Header.Values("X-ItzStats-Token")}
		in.SetBasicAuth("itzstats", password)
		if opened {
			u := *r.URL
			u.Path, u.RawPath, u.RawQuery = "/", "", ""
			in.URL = &u
		}
		viewOnly(next, w, in, "lan", lanDenied)
	})
}

func serveLanView(next http.Handler, password string) {
	key := os.Getenv("ITZSTATS_VIEW_KEY")
	if os.Getenv("ITZSTATS_ANDROID") != "true" || len(key) < 32 {
		return
	}
	addr := os.Getenv("ITZSTATS_VIEW_LISTEN")
	if addr == "" {
		addr = "0.0.0.0:8767"
	}
	server := &http.Server{Addr: addr, Handler: lanView(next, password, key), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	if e := server.ListenAndServe(); e != nil {
		log.Print("Anzeige im WLAN konnte nicht gestartet werden")
	}
}
