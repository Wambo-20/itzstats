package main

import (
	"bytes"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	bolt "go.etcd.io/bbolt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleTransfer() Transfer {
	sn := "01P00A123456"
	j := Job{ID: "0000000001000-" + sn, SN: sn, Name: "Test", Start: 1000, Last: 1100, Seconds: 100, State: "FINISH", Parts: []Material{{Grams: 1.25, Meters: .42}}}
	return Transfer{Version: 1, Created: 1200, Buckets: map[string]map[string]json.RawMessage{
		"devices":           {sn: encode(Device{Name: "Test", IP: "192.168.178.100", SN: sn, Secret: "ABCDEFGH", Pin: strings.Repeat("a", 64)})},
		"jobs":              {j.ID: encode(j)},
		"reminderPrefs":     {"prefs": encode(ReminderPrefs{true, 18, 21, "frech"})},
		"notificationState": {"state": encode(NotificationState{Seen: map[string]bool{"foo": true}, Events: []Notification{{Title: "test", At: 1100}}})},
	}}
}
func TestTransferCrypto(t *testing.T) {
	v := sampleTransfer()
	b, k, e := encryptTransfer(v)
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(b, []byte("ABCDEFGH")) {
		t.Fatal("clear secret")
	}
	w, e := decryptTransfer(b, k)
	if e != nil || len(w.Buckets["jobs"]) != 1 {
		t.Fatal(e)
	}
	if _, e = decryptTransfer(b, strings.Repeat("0", 64)); e == nil {
		t.Fatal("wrong key accepted")
	}
	b[len(b)-1] ^= 1
	if _, e = decryptTransfer(b, k); e == nil {
		t.Fatal("tampered data accepted")
	}
}
func TestMigrationAtomicAndIdempotent(t *testing.T) {
	oldRoot := root
	root = t.TempDir()
	defer func() { root = oldRoot }()
	var e error
	db, e = bolt.Open(filepath.Join(root, "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	oldKey := storageKey
	storageKey = bytes.Repeat([]byte{7}, 32)
	defer func() { storageKey = oldKey }()
	oldStart := migrationStart
	defer func() { migrationStart = oldStart }()
	started := 0
	migrationStart = func(d Device, code string) {
		started++
		if code != "ABCDEFGH" || !strings.HasPrefix(d.Secret, "nas1:") {
			t.Error("wrong credentials")
		}
	}
	v := sampleTransfer()
	if s, e := migrate(v, true); e != nil || s.Printers != 1 || s.Jobs != 1 || len(rows[Job]("jobs")) != 0 || started != 0 {
		t.Fatal(s, e)
	}
	if _, e = migrate(v, false); e != nil {
		t.Fatal(e)
	}
	ds := rows[Device]("devices")
	js := rows[Job]("jobs")
	if len(ds) != 1 || len(js) != 1 || js[0].Parts[0].Meters != .42 || started != 1 {
		t.Fatal(ds, js, started)
	}
	if code, e := protect(ds[0].Secret, false); e != nil || code != "ABCDEFGH" {
		t.Fatal(e)
	}
	if _, e = migrate(v, false); e == nil || started != 1 {
		t.Fatal("reimport")
	}
	backups, _ := filepath.Glob(filepath.Join(root, "Vor-Windows-Import-*.db"))
	if len(backups) != 1 {
		t.Fatal(backups)
	}
	if _, e = os.Stat(backups[0]); e != nil {
		t.Fatal(e)
	}
	if len(rows[NotificationState]("notificationState")) != 1 {
		t.Fatal("notification missing")
	}
}
func TestMigrationRefusesExistingJobs(t *testing.T) {
	oldRoot := root
	root = t.TempDir()
	defer func() { root = oldRoot }()
	var e error
	db, e = bolt.Open(filepath.Join(root, "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = save("jobs", "existing", Job{ID: "existing"}); e != nil {
		t.Fatal(e)
	}
	if _, e = migrate(sampleTransfer(), false); e == nil {
		t.Fatal("overwritten")
	}
	if len(rows[Job]("jobs")) != 1 {
		t.Fatal("lost job")
	}
}
func TestMigrationIngress(t *testing.T) {
	oldRoot := root
	root = t.TempDir()
	defer func() { root = oldRoot }()
	var e error
	db, e = bolt.Open(filepath.Join(root, "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	b, k, e := encryptTransfer(sampleTransfer())
	if e != nil {
		t.Fatal(e)
	}
	h := handler("token")
	call := func(token, addr, mode string) int {
		r := httptest.NewRequest("POST", "/migrate", bytes.NewReader(b))
		r.RemoteAddr = addr
		r.Header.Set("X-ItzStats-Token", token)
		r.Header.Set("X-Transfer-Key", k)
		r.Header.Set("X-Transfer-Mode", mode)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if call("bad", "172.30.32.2:1", "preview") != 403 || call("token", "192.168.178.1:1", "preview") != 403 || call("token", "172.30.32.2:1", "preview") != 200 {
		t.Fatal("ingress access")
	}
}
func TestSubnetAndCert(t *testing.T) {
	hosts, e := privateHosts("192.168.178.42/24")
	if e != nil || len(hosts) != 254 || hosts[0] != "192.168.178.1" || hosts[253] != "192.168.178.254" {
		t.Fatal(hosts, e)
	}
	for _, x := range []string{"1.1.1.0/24", "192.168.0.0/16", "::1/128", "192.168.0.0/31"} {
		if _, e = privateHosts(x); e == nil {
			t.Fatal(x)
		}
	}
	c := &x509.Certificate{Subject: pkix.Name{CommonName: "01P00A123456"}, Issuer: pkix.Name{Organization: []string{"Bambu Lab"}}}
	if d, ok := certDevice(c, "192.168.178.100"); !ok || d.SN != "01P00A123456" {
		t.Fatal(d, ok)
	}
	c.Issuer = pkix.Name{Organization: []string{"Other"}}
	if _, ok := certDevice(c, "192.168.178.100"); ok {
		t.Fatal("other broker")
	}
}
func TestMigrationReplacesOnlyWithConsent(t *testing.T) {
	oldRoot := root
	root = t.TempDir()
	defer func() { root = oldRoot }()
	var e error
	db, e = bolt.Open(filepath.Join(root, "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	oldKey := storageKey
	storageKey = bytes.Repeat([]byte{7}, 32)
	defer func() { storageKey = oldKey }()
	oldStart := migrationStart
	migrationStart = func(d Device, code string) {}
	defer func() { migrationStart = oldStart }()
	if e = save("jobs", "green-test", Job{ID: "green-test"}); e != nil {
		t.Fatal(e)
	}
	s, e := migrate(sampleTransfer(), true)
	if e != nil || s.GreenJobs != 1 {
		t.Fatal(s, e)
	}
	if _, e = migrate(sampleTransfer(), false, true); e != nil {
		t.Fatal(e)
	}
	if js := rows[Job]("jobs"); len(js) != 1 || js[0].ID == "green-test" {
		t.Fatal(js)
	}
	paths, _ := filepath.Glob(filepath.Join(root, "Vor-Windows-Import-*.db"))
	if len(paths) != 1 {
		t.Fatal(paths)
	}
	b, e := bolt.Open(paths[0], 0600, &bolt.Options{ReadOnly: true})
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	if e = b.View(func(tx *bolt.Tx) error {
		if tx.Bucket([]byte("jobs")).Get([]byte("green-test")) == nil {
			t.Fatal("backup missing")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
