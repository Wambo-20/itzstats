package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestBackupOverHTTP(t *testing.T) {
	installation(t, "server")
	fillInstallation(t, "server")
	call := func(method, path, token, password, mode, replace string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		r.Header.Set("X-ItzStats-Token", token)
		r.Header.Set("X-Backup-Password", url.PathEscape(password))
		r.Header.Set("X-Backup-Mode", mode)
		r.Header.Set("X-Backup-Replace", replace)
		w := httptest.NewRecorder()
		if !serveBackup(w, r, "token") {
			w.Code = 0
		}
		return w
	}
	if call("POST", "/backup", "falsch", testPassword, "", "", nil).Code != 403 || call("POST", "/restore", "falsch", testPassword, "apply", "yes", nil).Code != 403 {
		t.Fatal("ohne Sitzung zugänglich")
	}
	if call("POST", "/backup", "token", "kurz", "", "", nil).Code != 409 || call("GET", "/", "token", "", "", "", nil).Code != 0 || call("GET", "/backup/", "token", "", "", "", nil).Code != 404 {
		t.Fatal("falsche Antwort")
	}
	var made struct{ ID, Name string }
	w := call("POST", "/backup", "token", testPassword, "", "", nil)
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &made) != nil || len(made.ID) != 32 {
		t.Fatal(w.Code, w.Body)
	}
	file := call("GET", "/backup/"+made.ID, "", "", "", "", nil)
	if file.Code != 200 || file.Header().Get("Content-Disposition") != `attachment; filename="`+made.Name+`"` {
		t.Fatal(file.Code, file.Header())
	}
	if w = call("POST", "/restore", "token", testPassword, "preview", "", file.Body.Bytes()); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if w = call("POST", "/restore", "token", testPassword, "apply", "no", file.Body.Bytes()); w.Code != 409 {
		t.Fatal("ohne Zustimmung ersetzt", w.Code)
	}
	if w = call("POST", "/restore", "token", testPassword, "apply", "yes", file.Body.Bytes()); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if w = call("POST", "/restore", "token", testPassword, "", "yes", file.Body.Bytes()); w.Code != 409 {
		t.Fatal("unbekannter Modus", w.Code)
	}
	preparedMu.Lock()
	prepared.until = time.Now().Add(-time.Second)
	preparedMu.Unlock()
	if call("GET", "/backup/"+made.ID, "", "", "", "", nil).Code != 404 {
		t.Fatal("abgelaufener Download verfügbar")
	}
}
