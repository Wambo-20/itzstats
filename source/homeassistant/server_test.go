package main

import (
	"bytes"
	"encoding/json"
	bolt "go.etcd.io/bbolt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIngressAccess(t *testing.T) {
	dir := t.TempDir()
	var e error
	db, e = bolt.Open(filepath.Join(dir, "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h := handler("token")
	call := func(method, path, data, token, addr string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(data))
		r.RemoteAddr = addr
		r.Header.Set("X-ItzStats-Token", token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := call("GET", "/", "", "", "192.168.1.3:1234"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := call("GET", "/", "", "", "172.30.32.3:1234"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := call("GET", "/", "", "", "172.30.32.2:1234"); w.Code != 200 || !strings.Contains(w.Body.String(), "Home Assistant Beta") || w.Header().Get("X-Frame-Options") != "" {
		t.Fatal(w.Code)
	}
	if w := call("POST", "/api", `{"Op":"status"}`, "", "172.30.32.2:1234"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	w := call("POST", "/api", `{"Op":"status"}`, "token", "172.30.32.2:1234")
	var v rpcReply
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Error != "" {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call("POST", "/api", `{"Op":"edit"}`, "token", "172.30.32.2:1234")
	if json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Error == "" {
		t.Fatal(w.Body.String())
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

func TestWebhook(t *testing.T) {
	id := "A_secret_webhook_1234567890"
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/"+id || r.Method != "POST" {
			t.Error(r.URL.Path)
		}
		var d map[string]string
		if e := json.NewDecoder(r.Body).Decode(&d); e != nil || d["title"] != "Test" || d["message"] != "Buddy" {
			t.Error(d, e)
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	if e := postWebhook(srv.Client(), srv.URL+"/", id, Notification{Title: "Test", Text: "Buddy"}); e != nil {
		t.Fatal(e)
	}
	if e := postWebhook(srv.Client(), srv.URL+"/", "bad/id", Notification{}); e == nil {
		t.Fatal("invalid id")
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
