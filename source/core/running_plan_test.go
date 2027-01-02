package main

import (
	"path/filepath"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

func TestRunningPlanFromCache(t *testing.T) {
	c := CacheEntry{Name: "Vase_Plate 1.gcode.3mf", MD5: "0123456789abcdef0123456789abcdef", Plates: map[string][]Material{"plate_1": {{Grams: 115, Meters: 37.7}}}, Prediction: map[string]int64{"plate_1": 36000}}
	see := func(j Job) []Material {
		var run []Material
		j.planSink = &run
		if parts, _, _ := cacheMatch(j, []CacheEntry{c}); active(j.State) && len(parts) != 0 {
			t.Fatal("running print counted", parts)
		}
		return run
	}
	j := Job{Name: "Vase_Plate 1", Plate: "plate_1.gcode", State: "RUNNING", Start: 100, Last: 3700, Seconds: 3600, Remaining: 545, RemainingAt: 3700, Progress: 9}
	if run := see(j); len(run) != 1 || run[0].Grams != 115 {
		t.Fatal("plan not recognised", run)
	}
	wrong := j
	wrong.Remaining = 30
	if run := see(wrong); run != nil {
		t.Fatal("other duration accepted", run)
	}
	wrong.Remaining, wrong.RemainingAt = 0, 0
	if run := see(wrong); run != nil {
		t.Fatal("accepted without remaining time", run)
	}
	// Joined late: only the remaining time and the progress are known.
	late := j
	late.Seconds, late.Progress, late.Remaining = 60, 50, 300
	if run := see(late); len(run) != 1 {
		t.Fatal("late start refused")
	}
	exact := wrong
	exact.MD5 = c.MD5
	if run := see(exact); len(run) != 1 {
		t.Fatal("checksum refused")
	}
	done := exact
	done.State = "FINISH"
	if run := see(done); run != nil {
		t.Fatal("finished print planned")
	}
}

func TestRunningPlanIsOnlyForDisplay(t *testing.T) {
	old := db
	defer func() { db = old }()
	var e error
	if db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil); e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	j := Job{ID: "1-a", SN: "a", Name: "Vase", State: "RUNNING", Start: 1798800000, Last: 1798803600, Seconds: 3600, RunParts: []Material{{Type: "PLA", Color: "#FFFFFF", Grams: 1500, Meters: 500}}}
	if e = save("jobs", j.ID, &j); e != nil {
		t.Fatal(e)
	}
	if got := readJob(j.ID); len(got.RunParts) != 1 || len(got.Parts) != 0 || got.LossPlanGrams != 0 {
		t.Fatal(got)
	}
	without := j
	without.RunParts = nil
	at := time.Unix(j.Last, 0)
	if string(encode(collections([]Job{j}, at))) != string(encode(collections([]Job{without}, at))) {
		t.Fatal("plan counts for medals")
	}
	if _, ok := onlineMap(j, "key", at); ok {
		t.Fatal("running print sent")
	}
	// It is gone as soon as the print has ended, and the end is noticed for itzStats Online.
	select {
	case <-onlineWake:
	default:
	}
	onlineFull.Store(false)
	j.State = "FINISH"
	if e = save("jobs", j.ID, &j); e != nil {
		t.Fatal(e)
	}
	if got := readJob(j.ID); got.RunParts != nil {
		t.Fatal("plan kept", got.RunParts)
	}
	if !onlineFull.Swap(false) {
		t.Fatal("end not noticed")
	}
}

func TestCrealityRunningPlan(t *testing.T) {
	p := crealityPlan{job: "1", seconds: 4300, parts: []Material{{Type: "PLA", Grams: 20}}}
	j, ok := p.apply(Job{ID: "1", State: "RUNNING"}, 1000)
	if !ok || len(j.RunParts) != 1 || len(j.Parts) != 0 {
		t.Fatal(j)
	}
	if _, ok = p.apply(j, 1001); ok {
		t.Fatal("changes again")
	}
}
