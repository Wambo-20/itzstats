package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestOnlineMapPrivacyAndIdentity(t *testing.T) {
	j := Job{ID: "private-job", SN: "printer-secret", Name: "personal-model.3mf", File: "private-path.3mf", State: "FINISH", Start: 1700000000, Last: 1700000180, Seconds: 180, Parts: []Material{{Type: "PLA", Grams: 12, Meters: 3, Color: "#332211", Profile: "private-profile"}}}
	key := strings.Repeat("x", 43)
	v, ok := onlineMap(j, key, time.Now())
	if !ok {
		t.Fatal("valid record rejected")
	}
	if v.State != "completed" || v.Grams == nil || *v.Grams != 12 || v.Materials[0].Color != "332211" {
		t.Fatal(v)
	}
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	for _, secret := range []string{"private-job", "printer-secret", "personal-model", "private-path", "private-profile", key} {
		if strings.Contains(string(b), secret) {
			t.Fatal("private field leaked")
		}
	}
	w, _ := onlineMap(j, key, time.Now())
	if w.JobID != v.JobID || w.PrinterID != v.PrinterID {
		t.Fatal("identity unstable")
	}
	w, _ = onlineMap(j, strings.Repeat("y", 43), time.Now())
	if w.JobID == v.JobID {
		t.Fatal("identity must be scoped to key")
	}
	j.State = "RUNNING"
	if _, ok = onlineMap(j, key, time.Now()); ok {
		t.Fatal("active record accepted")
	}
	j.State = "FAILED"
	j.Parts = nil
	v, ok = onlineMap(j, key, time.Now())
	if !ok || v.State != "failed" || v.Grams != nil || v.Meters != nil {
		t.Fatal("unknown material was not preserved")
	}
}

func TestOnlineProfileConsent(t *testing.T) {
	j := Job{ID: "j", SN: "p", State: "FINISH", Start: 1700000000, Last: 1700000180, Seconds: 180, Parts: []Material{{Type: "PLA", Grams: 12, Profile: "PLA Basic", Vendor: "Bambu Lab"}}}
	key := strings.Repeat("x", 43)
	a, _ := onlineMap(j, key, time.Now())
	b, _ := onlineMap(j, key, time.Now(), true)
	if a.Materials[0].Profile != "" || a.Materials[0].Vendor != "" || b.Materials[0].Profile != "PLA Basic" || b.Materials[0].Vendor != "Bambu Lab" || a.JobID != b.JobID {
		t.Fatal("profile consent or stable identity failed")
	}
}
