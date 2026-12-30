package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

const viewerTestSN = "01P00A123456789"

func viewerSetup(t *testing.T) {
	t.Helper()
	root = t.TempDir()
	storageKey = make([]byte, 32)
	var e error
	if db, e = bolt.Open(filepath.Join(root, "db"), 0600, nil); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	d := Device{Name: "Testdrucker", IP: "192.168.7.31", SN: viewerTestSN, Secret: "nas1:geheim"}
	if e = save("devices", d.SN, d); e != nil {
		t.Fatal(e)
	}
	j := Job{ID: viewerTestSN + "-1", SN: viewerTestSN, Name: "Benchy", State: "FINISH", Start: 1, Last: 60, Seconds: 59, Note: "Fehler bei 192.168.7.31"}
	if e = save("jobs", j.ID, j); e != nil {
		t.Fatal(e)
	}
	mu.Lock()
	fleet[d.SN] = &Watch{d: d, s: Status{Name: d.Name, IP: d.IP, SN: d.SN, Issue: "dial 192.168.7.31:8883"}, stop: make(chan struct{})}
	mu.Unlock()
	t.Cleanup(func() { mu.Lock(); delete(fleet, d.SN); mu.Unlock() })
}
func viewerCall(h http.Handler, method, path, body string, groups ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "172.30.32.2:1"
	r.Header.Set("X-ItzStats-Token", "token")
	r.Header.Set("Content-Type", "application/json")
	for _, g := range groups {
		r.Header.Add(groupsHeader, g)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestViewerRoles(t *testing.T) {
	viewerSetup(t)
	yes, no := func() bool { return true }, func() bool { return false }
	for _, c := range []struct {
		name    string
		trusted func() bool
		groups  []string
		admin   bool
	}{
		{"Admin", yes, []string{"system-admin"}, true},
		{"mehrere Gruppen", yes, []string{"system-users,system-admin"}, true},
		{"Benutzer", yes, []string{"system-users"}, false},
		{"ähnlicher Name", yes, []string{"not-system-admin"}, false},
		{"ohne Angabe", yes, nil, false},
		{"doppelte Angabe", yes, []string{"system-users", "system-admin"}, false},
		{"alter Supervisor", no, []string{"system-admin"}, false},
	} {
		h := viewerGate(handler("token"), c.trusted)
		page := viewerCall(h, "GET", "/", "", c.groups...)
		if page.Code != 200 || strings.Contains(page.Body.String(), `<html lang="de" data-viewer=`) == c.admin {
			t.Error(c.name, "Seite", page.Code)
		}
		if w := viewerCall(h, "POST", "/api", `{"Op":"syncAdminState"}`, c.groups...); (w.Code == 200) != c.admin {
			t.Error(c.name, "API", w.Code)
		}
		if w := viewerCall(h, "GET", "/export.csv", "", c.groups...); (w.Code == 200) != c.admin {
			t.Error(c.name, "Export", w.Code)
		}
	}
}

// Liest alle Aktionen aus dem Programm, damit eine neue nie versehentlich offen ist.
func TestViewerDeniesEverythingElse(t *testing.T) {
	viewerSetup(t)
	src, e := os.ReadFile("server.go")
	if e != nil {
		t.Fatal(e)
	}
	ops := map[string]bool{}
	for _, line := range regexp.MustCompile(`(?m)^\s*case (".*"):`).FindAllStringSubmatch(string(src), -1) {
		for _, op := range regexp.MustCompile(`"([a-zA-Z]+)"`).FindAllStringSubmatch(line[1], -1) {
			ops[op[1]] = true
		}
	}
	if len(ops) < 30 || !ops["pair"] || !ops["remove"] || !ops["syncAdminCreate"] {
		t.Fatal("Aktionen nicht gefunden", len(ops))
	}
	h := viewerGate(handler("token"), func() bool { return true })
	for op := range ops {
		w := viewerCall(h, "POST", "/api", `{"Op":"`+op+`"}`, "system-users")
		if want := map[bool]int{true: 200, false: 403}[viewerOps[op]]; w.Code != want {
			t.Error(op, w.Code)
		}
	}
	for _, c := range [][2]string{{"POST", "/backup"}, {"GET", "/backup/abc"}, {"POST", "/restore"}, {"POST", "/import"}, {"GET", "/export.csv"}, {"POST", "/"}, {"GET", "/api"}, {"GET", "//api"}} {
		if w := viewerCall(h, c[0], c[1], "", "system-users"); w.Code != 403 {
			t.Error(c, w.Code)
		}
	}
	if len(rows[Device]("devices")) != 1 {
		t.Fatal("Drucker verändert")
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "192.168.1.3:1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("außerhalb von Ingress", w.Code)
	}
}
func TestViewerHidesPrivateData(t *testing.T) {
	viewerSetup(t)
	h := viewerGate(handler("token"), func() bool { return true })
	admin := viewerCall(h, "POST", "/api", `{"Op":"status"}`, "system-admin").Body.String()
	if !strings.Contains(admin, viewerTestSN) || !strings.Contains(admin, "192.168.7.31") {
		t.Fatal(admin)
	}
	for op := range viewerOps {
		b := viewerCall(h, "POST", "/api", `{"Op":"`+op+`"}`, "system-users").Body.String()
		if strings.Contains(b, viewerTestSN) || strings.Contains(b, "192.168.") || strings.Contains(b, "nas1:") {
			t.Error(op, b)
		}
	}
	var v struct {
		Value struct {
			Devices []Status `json:"devices"`
			Jobs    []Job    `json:"jobs"`
		} `json:"value"`
	}
	if e := json.Unmarshal(viewerCall(h, "POST", "/api", `{"Op":"status"}`, "system-users").Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	found := false
	for _, d := range v.Value.Devices { // andere Tests können weitere Drucker hinterlassen
		found = found || d.Name == "Testdrucker" && len(v.Value.Jobs) == 1 && d.SN == v.Value.Jobs[0].SN && d.IP == ""
	}
	if !found || v.Value.Jobs[0].Name != "Benchy" {
		t.Fatal(v)
	}
}
func TestSupervisorVersion(t *testing.T) {
	for v, want := range map[string]bool{"2026.12.0": true, "2026.12.5": true, "2027.01.0": true, "2026.11.9": false, "2025.12.0": false, "": false, "2026.12": false, "x.y.z": false, "2026.12.0.dev1": true} {
		if supervisorAtLeast(v, minSupervisor) != want {
			t.Error(v)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/info" || r.Header.Get("Authorization") != "Bearer x" {
			w.WriteHeader(401)
			return
		}
		w.Write([]byte(`{"result":"ok","data":{"supervisor":"2026.12.5"}}`))
	}))
	defer srv.Close()
	if v, e := supervisorVersion(srv.URL, "x"); e != nil || v != "2026.12.5" {
		t.Fatal(v, e)
	}
	if v, _ := supervisorVersion(srv.URL, "falsch"); v != "" {
		t.Fatal(v)
	}
	version := "2026.10.0"
	c := &supervisorCheck{read: func() (string, error) { return version, nil }}
	if c.trusted() {
		t.Fatal("zu alt")
	}
	version = "2026.12.5"
	c.next = time.Time{}
	if !c.trusted() {
		t.Fatal("Update nicht erkannt")
	}
}
