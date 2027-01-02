package main

import (
	"fmt"
	"testing"
	"time"
)

func TestCollectionsAnnualLifetime(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	finish := func(y int, m time.Month, d int) int64 { return time.Date(y, m, d, 20, 0, 0, 0, loc).Unix() }
	jobs := []Job{
		{State: "FINISH", Last: finish(2026, 12, 30), Seconds: 3600, Parts: []Material{{Grams: 600, Meters: 600}}},
		{State: "FINISH", Last: finish(2026, 12, 31), Seconds: 3600, Parts: []Material{{Grams: 500, Meters: 500}}},
		{State: "FINISH", Last: finish(2027, 1, 1), Seconds: 21600, Parts: []Material{{Grams: 500, Meters: 500}}},
		{State: "FAILED", Last: finish(2027, 1, 2), Seconds: 72000, Parts: []Material{{Grams: 2000, Meters: 2000}}},
		{State: "FINISH", Last: finish(2027, 1, 3), Seconds: 43200, Partial: true, Parts: []Material{{Grams: 600, Meters: 600}}},
	}
	c := collections(jobs, time.Unix(finish(2027, 1, 4), 0).In(loc))
	if len(c) != 3 || c[0].Year != 2027 || c[2].Year != 0 || c[0].Total != 48 || c[2].Total != 165 {
		t.Fatal(c)
	}
	if c[2].Categories[0].Pins[0].Date != finish(2027, 1, 1) {
		t.Fatal("cross-year streak")
	}
	if c[0].Categories[0].Pins[0].Date != 0 {
		t.Fatal("year streak leaked")
	}
	if c[0].Categories[2].Pins[0].Date != finish(2027, 1, 3) {
		t.Fatal("weight date")
	}
	if c[0].Categories[3].Pins[0].Date != finish(2027, 1, 1) {
		t.Fatal("first print")
	}
	if c[0].Categories[5].Pins[0].Date != finish(2027, 1, 1) || c[0].Categories[5].Pins[1].Date != finish(2027, 1, 3) {
		t.Fatal("partial marathon")
	}
	for _, g := range goals {
		if v, e := pinImage(g.key); e != nil || len(v) < 100 {
			t.Fatal(g.key, e)
		}
	}
	for _, key := range []string{"lifetime", "years", "year-streak", "year-marathon", "secretnew"} {
		if v, e := pinImage(key); e != nil || len(v) < 100 {
			t.Fatal(key, e)
		}
	}
	for _, key := range []string{"", "year-", "year-secret", "secret-4", "monthly-14", "../stats"} {
		if _, e := pinImage(key); e == nil {
			t.Fatal("unknown sheet served: " + key)
		}
	}
	for _, x := range c {
		for _, a := range x.Categories {
			for _, p := range a.Pins {
				if x.Year > 0 && p.Year != x.Year || x.Year <= 0 && p.Year != 0 {
					t.Fatal("wrong year on medal", x.Year, a.Key, p.Year)
				}
			}
		}
	}
}
func TestReminderWhenLikelyFinish(t *testing.T) {
	t0 := time.Date(2027, 1, 2, 18, 0, 0, 0, time.UTC)
	prev := Job{State: "FINISH", Last: t0.Add(-24 * time.Hour).Unix()}
	cfg := ReminderPrefs{true, 18, 21, "frech"}
	if reminderSlot([]Job{prev}, t0, cfg) != 1 {
		t.Fatal("first")
	}
	a := Job{State: "RUNNING", Remaining: 30, RemainingAt: t0.Unix(), Last: t0.Unix()}
	if reminderSlot([]Job{prev, a}, t0, cfg) != 0 {
		t.Fatal("likely finish")
	}
	a.Remaining = 480
	if reminderSlot([]Job{prev, a}, t0, cfg) != 1 {
		t.Fatal("late print")
	}
	a.State = "FINISH"
	if reminderSlot([]Job{prev, a}, t0, cfg) != 0 {
		t.Fatal("done")
	}
	if reminderSlot([]Job{prev}, t0.Add(3*time.Hour), cfg) != 2 {
		t.Fatal("second")
	}
}
func TestCacheTimeMatch(t *testing.T) {
	j := Job{Name: "Sample_Model_Plate 1", Plate: "plate_1.gcode", State: "RUNNING", Start: 100, Last: 18000, Seconds: 17900}
	c := CacheEntry{Name: "Sample_Model_Plate 1.gcode - Kopie.3mf", Plates: map[string][]Material{"plate_1": {{Grams: 217.28, Meters: 71.7}}}, Prediction: map[string]int64{"plate_1": 86400}}
	if a, _, p := cacheMatch(j, []CacheEntry{c}); len(a) != 0 || p != 86400 {
		t.Fatal("active plan", a, p)
	}
	j.State = "FINISH"
	j.Seconds = 86000
	j.Last = 86100
	if a, _, _ := cacheMatch(j, []CacheEntry{c}); len(a) != 1 || a[0].Grams != 217.28 {
		t.Fatal("completion", a)
	}
	j.Seconds = 50000
	if a, _, _ := cacheMatch(j, []CacheEntry{c}); len(a) != 0 {
		t.Fatal("wrong time")
	}
	j.Seconds = 86000
	if a, _, _ := cacheMatch(j, []CacheEntry{c, c}); len(a) != 0 {
		t.Fatal("ambiguous")
	}
	j.Name = "Andere Datei"
	if a, _, _ := cacheMatch(j, []CacheEntry{c}); len(a) != 0 {
		t.Fatal("wrong name")
	}
}

func TestFirstOfficialCollection(t *testing.T) {
	now := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
	job := Job{State: "FINISH", Last: now.Unix()}
	c := collections([]Job{job}, now)
	if len(c) != 3 || c[0].Year != 2027 || c[0].Earned != 0 || c[2].Year != 0 || c[2].Earned != 1 {
		t.Fatal(c)
	}
	next := now.AddDate(0, 0, 1)
	c = collections([]Job{job, {State: "FINISH", Last: next.Unix()}}, next)
	if c[0].Year != 2027 || c[0].Earned != 1 || c[0].Categories[3].Pins[0].Date != next.Unix() {
		t.Fatal(c)
	}
}

func TestMarathonRecordedWithGap(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	job := Job{State: "FINISH", Last: now.Unix() - 60, Seconds: 94332, Partial: true}
	failed := Job{State: "FAILED", Last: now.Unix(), Seconds: 150000}
	c := collections([]Job{job, failed}, now)
	pins := c[len(c)-1].Categories[5].Pins
	for i, p := range pins {
		if i < 3 && p.Date != job.Last || i >= 3 && p.Date != 0 {
			t.Fatal(i, p)
		}
	}
	// Reevaluate an existing notification state from before marathon eligibility changed.
	state := NotificationState{}
	prefs := ReminderPrefs{false, 18, 21, "sachlich"}
	state.advance([]Job{job}, now, prefs, true)
	for _, key := range []string{"0/marathon/6", "0/marathon/12", "0/marathon/24"} {
		delete(state.Seen, key)
	}
	fresh := state.advance([]Job{job, failed}, now, prefs, false)
	if len(fresh) != 4 {
		t.Fatal(fresh)
	}
	if len(state.advance([]Job{job, failed}, now, prefs, false)) != 0 {
		t.Fatal("duplicate notifications")
	}
}

func TestLifetimeMarathonSingly(t *testing.T) {
	old := time.Unix(marathonSingly-1, 0).UTC()
	first := time.Unix(marathonSingly, 0).UTC()
	earned := func(year int, jobs ...Job) string {
		out := ""
		for _, c := range collections(jobs, first.AddDate(0, 1, 0)) {
			if c.Year != year {
				continue
			}
			for _, g := range c.Categories {
				if g.Key != "marathon" {
					continue
				}
				for _, p := range g.Pins {
					if p.Date > 0 {
						out += fmt.Sprintf("%g ", p.Goal)
					}
				}
			}
		}
		return out
	}
	job := func(at time.Time, seconds int64) Job { return Job{State: "FINISH", Last: at.Unix(), Seconds: seconds} }
	const h = 3600
	for _, x := range []struct {
		name, lifetime, yearly string
		jobs                   []Job
	}{
		{"one long print", "120 ", "6 12 24 36 48 72 96 120 ", []Job{job(first, 120*h)}},
		{"own prints", "6 24 120 ", "6 12 24 36 48 72 96 120 ", []Job{job(first, 120*h), job(first.Add(h*1e9), 7*h), job(first.Add(2*h*1e9), 36*h-1)}},
		{"exact limit", "36 ", "6 12 24 36 ", []Job{job(first, 36*h)}},
		{"too short", "", "", []Job{job(first, 6*h-1)}},
		{"top stage is open ended", "168 ", "6 12 24 36 48 72 96 120 ", []Job{job(first, 300*h)}},
		{"earlier medals stay", "6 12 24 48 ", "6 12 24 36 48 ", []Job{job(old, 30*h), job(first, 50*h)}},
		{"failed print", "", "", []Job{{State: "FAILED", Last: first.Unix(), Seconds: 50 * h}}},
	} {
		if got := earned(0, x.jobs...); got != x.lifetime {
			t.Errorf("%s, lifetime: %q", x.name, got)
		}
		if got := earned(2027, x.jobs...); got != x.yearly {
			t.Errorf("%s, year: %q", x.name, got)
		}
	}
}
