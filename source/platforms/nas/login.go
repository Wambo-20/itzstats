package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	loginCookie = "itzstats_login"
	loginKeep   = 60 * 24 * time.Hour
	loginShort  = 12 * time.Hour
)

// Der Name für die Anmeldung. Ohne eigene Einstellung bleibt es bei „itzstats“.
var loginName = "itzstats"

func readLoginName(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "itzstats", nil
	}
	if len(v) > 64 || strings.ContainsRune(v, ':') || strings.IndexFunc(v, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("ITZSTATS_USER darf höchstens 64 Zeichen lang sein und keinen Doppelpunkt enthalten")
	}
	return v, nil
}

// Der Windows-Client verwaltet den Hub immer mit dem Namen „itzstats“, die Android-App ihre eigene Oberfläche auch.
func basicNameOK(user string) bool {
	return user == loginName || (user == "itzstats" && (hubMode() || os.Getenv("ITZSTATS_ANDROID") == "true"))
}

// loginSessions merkt sich nichts: Der Ausweis steht unterschrieben im Cookie. Er gilt über einen
// Neustart hinweg und verfällt, sobald Name oder Passwort geändert werden.
type loginSessions struct{ key []byte }

func newLoginSessions(secret []byte, name string, password [32]byte) loginSessions {
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, e := rand.Read(secret); e != nil {
			panic(e)
		}
	}
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("itzstats-login-v1\x00" + name + "\x00"))
	m.Write(password[:])
	return loginSessions{key: m.Sum(nil)}
}

func (s loginSessions) sign(end string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(end))
	return hex.EncodeToString(m.Sum(nil))
}

// "k" steht für angemeldet bleiben, "s" für diese Sitzung.
func (s loginSessions) issue(w http.ResponseWriter, r *http.Request, keep bool, now time.Time) {
	kind, life := "s", loginShort
	if keep {
		kind, life = "k", loginKeep
	}
	end := kind + strconv.FormatInt(now.Add(life).Unix(), 10)
	c := &http.Cookie{Name: loginCookie, Value: end + "." + s.sign(end), Path: "/", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode}
	if keep {
		c.MaxAge = int(life / time.Second)
	}
	http.SetCookie(w, c)
}

func (s loginSessions) valid(r *http.Request, now time.Time) (ok, keep, renew bool) {
	c, e := r.Cookie(loginCookie)
	if e != nil {
		return
	}
	end, mac, found := strings.Cut(c.Value, ".")
	if !found || len(end) < 2 || !hmac.Equal([]byte(mac), []byte(s.sign(end))) {
		return
	}
	until, e := strconv.ParseInt(end[1:], 10, 64)
	if e != nil || now.Unix() >= until {
		return
	}
	keep = end[0] == 'k'
	life := loginShort
	if keep {
		life = loginKeep
	}
	return true, keep, time.Unix(until, 0).Sub(now) < life/2
}

func clearLogin(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: loginCookie, Path: "/", MaxAge: -1, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode})
}

// loginForm liest die Anmeldeseite. Fremde Seiten dürfen das Formular nicht abschicken.
func loginForm(w http.ResponseWriter, r *http.Request) (user, pass string, keep, ok bool) {
	if origin := r.Header.Get("Origin"); origin != "" && origin != "null" {
		if u, e := url.Parse(origin); e != nil || u.Host != r.Host {
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if r.ParseForm() != nil {
		return
	}
	return strings.TrimSpace(r.PostForm.Get("name")), r.PostForm.Get("passwort"), r.PostForm.Get("bleiben") != "", true
}

// Browser bekommen die Anmeldeseite, alles andere die gewohnte Basic-Auth-Antwort.
func loginRequired(w http.ResponseWriter, r *http.Request) {
	browser := strings.Contains(r.Header.Get("Accept"), "text/html") && os.Getenv("ITZSTATS_ANDROID") != "true"
	if !browser {
		if r.Header.Get("X-ItzStats-Token") == "" || os.Getenv("ITZSTATS_ANDROID") == "true" {
			w.Header().Set("WWW-Authenticate", `Basic realm="itzStats NAS", charset="UTF-8"`)
		}
		http.Error(w, "Anmeldung erforderlich", http.StatusUnauthorized)
		return
	}
	note := ""
	if r.URL.Query().Get("anmeldung") == "falsch" {
		note = `<p class="error" role="alert">Benutzername oder Passwort stimmt nicht.</p>`
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	fmt.Fprint(w, strings.Replace(loginPage, "<!--HINWEIS-->", note, 1))
}

const loginPage = `<!doctype html><html lang="de"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>itzStats · Anmelden</title>
<style>:root{color-scheme:light dark;--ink:light-dark(#131c2e,#f1f5fb);--soft:light-dark(#4b5a71,#a9b8cd);--line:light-dark(#ffffffd9,#ffffff24);--card:light-dark(#ffffffa6,#1b2536a6);--field:light-dark(#ffffffcc,#0d1420b3);--edge:light-dark(#b9c6d8,#3a4860)}
*{box-sizing:border-box}body{margin:0;min-height:100vh;display:grid;place-items:center;padding:24px;font:17px/1.45 -apple-system,BlinkMacSystemFont,"Segoe UI",system-ui,sans-serif;color:var(--ink);background:radial-gradient(60rem 40rem at 12% -8%,light-dark(#cfe2ff,#1d3a6b),transparent 65%),radial-gradient(50rem 38rem at 100% 110%,light-dark(#e2d9ff,#33265e),transparent 65%),light-dark(#eef3f9,#0c131e)}
main{width:min(100%,25rem);padding:2.25rem 2rem 2rem;border-radius:28px;background:var(--card);border:1px solid var(--line);box-shadow:0 24px 60px light-dark(#1c335524,#0006);-webkit-backdrop-filter:blur(24px) saturate(1.4);backdrop-filter:blur(24px) saturate(1.4)}
.mark{display:block;width:60px;height:60px;margin:0 auto 1rem;border-radius:16px;background:linear-gradient(160deg,#2f8bff,#0a5bd8);padding:12px;box-shadow:0 8px 20px #0a5bd84d}h1{margin:0 0 .25rem;font-size:1.65rem;letter-spacing:-.02em;text-align:center}.sub{margin:0 0 1.5rem;text-align:center;color:var(--soft);font-size:.95rem}
label{display:block;font-size:.9rem;font-weight:600;margin-bottom:1rem}input[type=text],input[type=password]{display:block;width:100%;margin-top:.35rem;padding:.8rem .9rem;font:inherit;font-weight:400;color:inherit;background:var(--field);border:1px solid var(--edge);border-radius:14px}
input:focus-visible,button:focus-visible{outline:3px solid #2f8bff;outline-offset:2px}.keep{display:flex;align-items:center;gap:.6rem;font-weight:500;min-height:44px;margin:0 0 .75rem}.keep input{width:20px;height:20px;margin:0;accent-color:#0a66e8}
button{width:100%;min-height:50px;border:0;border-radius:999px;font:inherit;font-weight:650;color:#fff;background:#0a66e8;cursor:pointer}button:hover{background:#0958c9}.error{margin:0 0 1.1rem;padding:.75rem .9rem;border-radius:14px;font-size:.95rem;font-weight:600;color:light-dark(#8f1420,#ffb8bf);background:light-dark(#ffe3e6,#4a1a22)}</style></head>
<body><main><svg class="mark" viewBox="0 0 24 24" fill="none" stroke="#fff" stroke-width="1.7" stroke-linecap="round" aria-hidden="true"><path d="M5 4h14M5 20h14M7 4v16M17 4v16M7 9h10M7 12h10M7 15h10"/></svg><h1>itzStats</h1><p class="sub">Melde dich an, um deine Drucke zu sehen.</p><!--HINWEIS-->
<form method="post" action="/login"><label>Benutzername<input type="text" name="name" autocomplete="username" autocapitalize="none" spellcheck="false" required maxlength="64" autofocus></label><label>Passwort<input type="password" name="passwort" autocomplete="current-password" required maxlength="1024"></label><label class="keep"><input type="checkbox" name="bleiben" value="1" checked>Angemeldet bleiben</label><button>Anmelden</button></form></main></body></html>`
