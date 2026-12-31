package main

import (
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func loginAsBrowser(t *testing.T, h http.Handler, addr, method, path, form string, cookies []*http.Cookie, origin string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(form))
	r.RemoteAddr = addr + ":1000"
	r.Header.Set("Accept", "text/html,*/*")
	if form != "" {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func loginBody(name, pass string) string {
	return url.Values{"name": {name}, "passwort": {pass}, "bleiben": {"1"}}.Encode()
}

func TestLoginPage(t *testing.T) {
	old := loginName
	loginName = "werkstatt"
	defer func() { loginName = old }()
	storageKey = make([]byte, 32)
	defer func() { storageKey = nil }()
	const pass, addr = "test-password-abcd", "192.168.1.5"
	h := handler(pass, "token")
	w := loginAsBrowser(t, h, addr, "GET", "/", "", nil, "")
	if w.Code != 401 || w.Header().Get("WWW-Authenticate") != "" || !strings.Contains(w.Body.String(), `action="/login"`) || strings.Contains(w.Body.String(), "token") {
		t.Fatal("Anmeldeseite fehlt:", w.Code, w.Header())
	}
	if w = loginAsBrowser(t, h, addr, "POST", "/login", loginBody("itzstats", pass), nil, ""); w.Header().Get("Location") != "/?anmeldung=falsch" || len(w.Result().Cookies()) != 0 {
		t.Fatal("Alter Name gilt trotz eigener Einstellung")
	}
	if w = loginAsBrowser(t, h, addr, "POST", "/login", loginBody("werkstatt", pass), nil, "http://boese.example"); w.Code != 400 || len(w.Result().Cookies()) != 0 {
		t.Fatal("Fremde Seite kann anmelden:", w.Code)
	}
	w = loginAsBrowser(t, h, addr, "POST", "/login", loginBody("werkstatt", pass), nil, "http://example.com")
	cookies := w.Result().Cookies()
	if w.Code != 303 || w.Header().Get("Location") != "/" || len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].MaxAge < 86400 || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatal("Anmeldung schlägt fehl:", w.Code, cookies)
	}
	if w = loginAsBrowser(t, h, addr, "GET", "/", "", cookies, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `data-login="1"`) {
		t.Fatal(w.Code)
	}
	if w = loginAsBrowser(t, handler(pass, "neu"), addr, "GET", "/", "", cookies, ""); w.Code != 200 {
		t.Fatal("Neustart meldet ab:", w.Code)
	}
	if w = loginAsBrowser(t, handler("anderes-passwort-1", "neu"), addr, "GET", "/", "", cookies, ""); w.Code != 401 {
		t.Fatal("Altes Passwort gilt weiter:", w.Code)
	}
	forged := *cookies[0]
	forged.Value = "k99999999999" + forged.Value[strings.Index(forged.Value, "."):]
	if w = loginAsBrowser(t, h, addr, "GET", "/", "", []*http.Cookie{&forged}, ""); w.Code != 401 {
		t.Fatal("Gefälschter Ausweis gilt:", w.Code)
	}
	if w = loginAsBrowser(t, h, addr, "POST", "/logout", "x=1", cookies, ""); w.Code != 403 {
		t.Fatal("Abmelden ohne Sitzungsschlüssel:", w.Code)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = addr + ":1"
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 || !strings.HasPrefix(w.Header().Get("WWW-Authenticate"), "Basic") {
		t.Fatal("Programme bekommen keine Basic-Auth-Antwort")
	}
	r.SetBasicAuth("werkstatt", pass)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || strings.Contains(w.Body.String(), `data-login="1"`) {
		t.Fatal(w.Code)
	}
}

func TestLoginPageUsesLock(t *testing.T) {
	const pass = "test-password-abcd"
	h := handler(pass, "token")
	good := loginAsBrowser(t, h, "192.168.1.6", "POST", "/login", loginBody("itzstats", pass), nil, "").Result().Cookies()
	for _, p := range []string{"a", "b", "c"} {
		loginAsBrowser(t, h, "192.168.1.6", "POST", "/login", loginBody("itzstats", p), nil, "")
	}
	w := loginAsBrowser(t, h, "192.168.1.6", "POST", "/login", loginBody("itzstats", pass), nil, "")
	if w.Header().Get("Location") != "/" || len(w.Result().Cookies()) != 0 {
		t.Fatal("Sperre gilt nicht für die Anmeldeseite")
	}
	if w = loginAsBrowser(t, h, "192.168.1.6", "GET", "/", "", nil, ""); w.Code != 429 || !strings.Contains(w.Body.String(), "Anmeldung gesperrt") {
		t.Fatal(w.Code)
	}
	if w = loginAsBrowser(t, h, "192.168.1.6", "GET", "/", "", good, ""); w.Code != 200 {
		t.Fatal("Schon angemeldetes Gerät ausgesperrt:", w.Code)
	}
}

func TestLoginSessionEnds(t *testing.T) {
	s, now := newLoginSessions([]byte("k"), "a", sha256.Sum256([]byte("p"))), time.Now()
	for _, keep := range []bool{true, false} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		s.issue(w, r, keep, now)
		r.AddCookie(w.Result().Cookies()[0])
		life := loginShort
		if keep {
			life = loginKeep
		}
		if ok, k, renew := s.valid(r, now.Add(time.Hour)); !ok || k != keep || renew {
			t.Fatal(keep, ok, k, renew)
		}
		if ok, _, renew := s.valid(r, now.Add(life-time.Minute)); !ok || !renew {
			t.Fatal("Verlängerung fehlt")
		}
		if ok, _, _ := s.valid(r, now.Add(life)); ok {
			t.Fatal("Ausweis läuft nicht ab")
		}
	}
}

func TestLoginName(t *testing.T) {
	for in, want := range map[string]string{"": "itzstats", "  ": "itzstats", " chris ": "chris", "Jörg M.": "Jörg M."} {
		if got, e := readLoginName(in); e != nil || got != want {
			t.Fatal(in, got, e)
		}
	}
	for _, in := range []string{"a:b", "a\nb", strings.Repeat("x", 65)} {
		if _, e := readLoginName(in); e == nil {
			t.Fatal(in)
		}
	}
}
