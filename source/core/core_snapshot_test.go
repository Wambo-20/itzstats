package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCoreSnapshotUsesExistingRulesAndNoRawIdentifiers(t *testing.T) {
	at := time.Date(2027, 1, 5, 15, 0, 0, 0, time.FixedZone("Test", 3600))
	jobs := []Job{{ID: "private-job", SN: "private-serial", Name: "private-model", File: "private-path", State: "FINISH", Start: at.Unix() - 3600, Last: at.Unix() - 60, Seconds: 3000, Parts: []Material{{Type: "PLA", Grams: 20, Meters: 6, Profile: "private-profile"}}}}
	snap := buildCoreSnapshot(jobs, at)
	cur, best := series(jobs, at)
	if snap.Schema != 1 || snap.CoreVersion != CoreVersion || !reflect.DeepEqual(snap.Collections, collections(jobs, at)) || snap.Streak.Current != cur || snap.Streak.Best != best || snap.Streak.State != streakStatus(cur, jobs, at) {
		t.Fatal("snapshot diverges from original rules")
	}
	b, e := json.Marshal(snap)
	if e != nil {
		t.Fatal(e)
	}
	for _, secret := range []string{"private-job", "private-serial", "private-model", "private-path", "private-profile"} {
		if strings.Contains(string(b), secret) {
			t.Fatalf("private field leaked: %s", secret)
		}
	}
}
