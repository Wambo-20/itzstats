package main

import (
	"bytes"
	"encoding/json"
	bolt "go.etcd.io/bbolt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNASAccess(t *testing.T) {
	dir := t.TempDir()
	var e error
	db, e = bolt.Open(filepath.Join(dir, "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h := handler("test-password-abcd", "token")
	call := func(method, path, data string, auth bool, token, addr string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(data))
		r.RemoteAddr = addr
		if auth {
			r.SetBasicAuth("itzstats", "test-password-abcd")
		}
		r.Header.Set("X-ItzStats-Token", token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := call("GET", "/", "", false, "", "192.168.1.3:1234"); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := call("GET", "/", "", true, "", "8.8.8.8:1234"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := call("GET", "/", "", true, "", "192.168.1.3:1234"); w.Code != 200 || !strings.Contains(w.Body.String(), "NAS-Beta") {
		t.Fatal(w.Code)
	}
	if w := call("POST", "/api", `{"Op":"status"}`, true, "", "192.168.1.3:1234"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	w := call("POST", "/api", `{"Op":"status"}`, true, "token", "192.168.1.3:1234")
	var v rpcReply
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Error != "" {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call("POST", "/api", `{"Op":"edit"}`, true, "token", "192.168.1.3:1234")
	if json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Error == "" {
		t.Fatal(w.Body.String())
	}
	if w = call("GET", "/export.csv", "", true, "", "192.168.1.3:1234"); w.Code != 200 || !strings.Contains(w.Body.String(), "Auftrag") {
		t.Fatal(w.Code)
	}
}
func TestNASKey(t *testing.T) {
	dir := t.TempDir()
	var e error
	storageKey, e = loadKey(dir)
	if e != nil {
		t.Fatal(e)
	}
	original := append([]byte(nil), storageKey...)
	enc, e := protect("ABCD1234", true)
	if e != nil || strings.Contains(enc, "ABCD1234") {
		t.Fatal(enc, e)
	}
	storageKey, e = loadKey(dir)
	if e != nil || !bytes.Equal(original, storageKey) {
		t.Fatal(e)
	}
	dec, e := protect(enc, false)
	if e != nil || dec != "ABCD1234" {
		t.Fatal(e)
	}
	if _, e = protect("wrong", false); e == nil {
		t.Fatal("invalid")
	}
	if s, e := os.Stat(filepath.Join(dir, "access.key")); e != nil || s.Mode().Perm() != 0600 {
		t.Fatal(s, e)
	}
}
