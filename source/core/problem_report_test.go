package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProblemSend(t *testing.T) {
	maintenanceTestDB(t)
	code, calls := 201, 0
	var got problemReport
	var auth, version string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		auth, version, got = r.Header.Get("Authorization"), r.Header.Get("X-ItzStats-Version"), problemReport{}
		json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(code)
	}))
	defer srv.Close()
	old := problemEndpoint
	problemEndpoint = srv.URL
	defer func() { problemEndpoint = old }()
	body := func(problem string) Device {
		return Device{Secret: string(encode(map[string]any{"id": "123e4567-e89b-12d3-a456-426614174000", "problem": problem, "report": "itzStats Problembericht", "contact": " @test "}))}
	}
	if _, e := problemSend(body("Geht nicht"), "9.9"); e != nil || got.Version != 1 || got.Problem != "Geht nicht" || got.Contact != "@test" || auth != "" || version != "9.9" {
		t.Fatalf("without account: %v %+v %q %q", e, got, auth, version)
	}
	key := strings.Repeat("k", 40)
	cipher, e := protect(key, true)
	if e != nil {
		t.Skip("no credential storage here")
	}
	if e := save(onlineBucket, "settings", onlineSettings{Cipher: cipher}); e != nil {
		t.Fatal(e)
	}
	if _, e := problemSend(body("Geht nicht"), "9.9"); e != nil || auth != "Bearer "+key {
		t.Fatalf("connected hub: %v %q", e, auth)
	}
	for _, c := range []int{404, 422, 429, 500, 302} {
		code = c
		if _, e := problemSend(body("x"), ""); e == nil || !strings.Contains(e.Error(), "kopieren") {
			t.Fatalf("HTTP %d: %v", c, e)
		}
	}
	before := calls
	for _, d := range []Device{{}, body(" "), body(strings.Repeat("ä", 1501))} {
		if _, e := problemSend(d, ""); e == nil {
			t.Fatal("invalid report accepted")
		}
	}
	if calls != before {
		t.Fatal("invalid report reached the server")
	}
}
