package main

import (
	"bytes"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	bolt "go.etcd.io/bbolt"
)

func TestHomeAssistantMove(t *testing.T) {
	oldRoot, oldKey, oldStart := root, storageKey, migrationStart
	defer func() { root, storageKey, migrationStart = oldRoot, oldKey, oldStart }()
	root = t.TempDir()
	var e error
	db, e = bolt.Open(filepath.Join(root, "old.db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	storageKey = bytes.Repeat([]byte{7}, 32)
	migrationStart = func(Device, string) {}
	if _, e = migrate(sampleTransfer(), false); e != nil {
		t.Fatal(e)
	}
	h := handler("token")
	call := func(token, addr string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/transfer-export", nil)
		r.RemoteAddr = addr
		r.Header.Set("X-ItzStats-Token", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if call("bad", "172.30.32.2:1").Code != 403 || call("token", "192.168.178.1:1").Code != 403 {
		t.Fatal("export access")
	}
	w := call("token", "172.30.32.2:1")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	k := w.Header().Get("X-Transfer-Key")
	if len(k) != 64 || bytes.Contains(w.Body.Bytes(), []byte("ABCDEFGH")) {
		t.Fatal("export not encrypted")
	}
	tr, e := decryptTransfer(w.Body.Bytes(), k)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = decryptTransfer(w.Body.Bytes(), strings.Repeat("0", 64)); e == nil {
		t.Fatal("wrong key accepted")
	}
	// Different app instance, installation key, data directory and migration flag.
	root = t.TempDir()
	storageKey = bytes.Repeat([]byte{8}, 32)
	db, e = bolt.Open(filepath.Join(root, "new.db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = migrate(tr, false); e != nil {
		t.Fatal(e)
	}
	ds, js := rows[Device]("devices"), rows[Job]("jobs")
	if len(ds) != 1 || len(js) != 1 || js[0].Parts[0].Meters != .42 {
		t.Fatal("data lost")
	}
	if code, e := protect(ds[0].Secret, false); e != nil || code != "ABCDEFGH" {
		t.Fatal("incorrect migrated credential")
	}
	if len(rows[NotificationState]("notificationState")) != 1 {
		t.Fatal("notifications lost")
	}
}
