package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	bolt "go.etcd.io/bbolt"
)

func TestLanViewIsReadOnly(t *testing.T) {
	var e error
	db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	save("jobs", "x", Job{ID: "x", SN: "01P00A123456789", Name: "Haken", State: "FINISH", Start: now() - 100, Last: now()})
	const pass = "test-password-abcd"
	key := strings.Repeat("k", 43)
	h := lanView(handler(pass, "token"), pass, key)
	call := func(method, path, body, addr string, cookies []*http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.RemoteAddr = addr + ":1"
		r.Header.Set("X-ItzStats-Token", "token")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const phone = "192.168.1.20"
	if w := call("GET", "/", "", phone, nil); w.Code != 401 || !strings.Contains(w.Body.String(), "QR-Code scannen") || strings.Contains(w.Body.String(), "token") {
		t.Fatal(w.Code)
	}
	if w := call("GET", "/zugang/"+key, "", "8.8.8.8", nil); w.Code != 403 {
		t.Fatal("Zugriff aus dem Internet:", w.Code)
	}
	w := call("GET", "/zugang/"+key, "", phone, nil)
	cookies := w.Result().Cookies()
	if w.Code != 200 || len(cookies) != 1 || !strings.Contains(w.Body.String(), `data-viewer="lan"`) || strings.Contains(w.Body.String(), pass) {
		t.Fatal(w.Code, cookies)
	}
	if w = call("POST", "/api", `{"Op":"status"}`, phone, cookies); w.Code != 200 || !strings.Contains(w.Body.String(), "Haken") || strings.Contains(w.Body.String(), "01P00A123456789") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = call("POST", "/api", `{"Op":"status"}`, phone, nil); w.Code != 401 {
		t.Fatal(w.Code)
	}
	for _, op := range []string{"pair", "remove", "syncCode", "syncAdminCode", "storyNameSave", "uiSettingsSave", "personalMark", "problemSend", "onlineSettings", "neu"} {
		if w = call("POST", "/api", `{"Op":"`+op+`"}`, phone, cookies); w.Code != 403 {
			t.Fatal(op, w.Code)
		}
	}
	for _, path := range []string{"/export.csv", "/backup", "/android/pair-key", "/import", "/logout", "/login"} {
		for _, m := range []string{"GET", "POST"} {
			if w = call(m, path, "", phone, cookies); w.Code != 403 {
				t.Fatal(m, path, w.Code)
			}
		}
	}
	old := h
	h = lanView(handler(pass, "token"), pass, strings.Repeat("n", 43))
	if w = call("GET", "/", "", phone, cookies); w.Code != 401 {
		t.Fatal("Alter Zugang gilt nach dem Neueinschalten:", w.Code)
	}
	h = old
	for _, k := range []string{"a", "b", "c"} {
		call("GET", "/zugang/"+k, "", "192.168.1.21", nil)
	}
	if w = call("GET", "/zugang/"+key, "", "192.168.1.21", nil); w.Code != 429 {
		t.Fatal("Schlüssel lassen sich durchprobieren:", w.Code)
	}
}
