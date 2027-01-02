package main

import (
	"fmt"
	"testing"
	"time"
)

func TestNewSecretPins(t *testing.T) {
	now := time.Date(2027, 3, 1, 20, 0, 0, 0, time.UTC) // Monday
	last := now.Add(-time.Hour).Unix()
	job := func(sn, name string, end, secs int64, parts ...Material) Job {
		return Job{SN: sn, Name: name, State: "FINISH", Start: end - secs, Last: end, Seconds: secs, Parts: parts}
	}
	black := Material{Grams: 0.5, Meters: 0.2, Color: "#000000", Type: "PLA"}
	jobs := []Job{job("a", "tiny", last-100000, 120, black), job("a", "same", last-98000, 360), job("b", "same", last-97000, 360), job("c", "same", last-96000, 360)}
	roll := time.Date(2027, 1, 1, 0, 30, 0, 0, time.UTC).Unix()
	jobs = append(jobs, job("a", "year", roll, 3600))
	for i := 0; i < 3; i++ {
		j := job("fail", fmt.Sprint(i), last-int64((3-i)*12000), 10800)
		j.State = "FAILED"
		jobs = append(jobs, j)
	}
	jobs = append(jobs, job("timing", "one", last-7000, 360), job("timing", "next", last-6520, 400))
	exact := job("exact", "clock", last-500, 4400)
	exact.CachePlan = 71*60 + 59
	jobs = append(jobs, exact)
	for i := 0; i < 10; i++ {
		jobs = append(jobs, job("colors", fmt.Sprint(i), last-40000+int64(i*100), 60, Material{Grams: 1, Meters: 0.3, Color: fmt.Sprintf("#%06x", i+1), Type: []string{"PLA", "PETG", "ASA", "ABS", "TPU"}[i%5]}))
	}
	for i := 0; i < 10; i++ {
		jobs = append(jobs, job("black", fmt.Sprint(i), last+int64(i*100), 60, black))
	}
	c := secretAwards(jobs, now)
	if len(c.Pins) != 111 {
		t.Fatal(len(c.Pins))
	}
	for _, p := range c.Pins {
		if p.Goal == 4 {
			t.Fatal("retired ID reused")
		}
		if p.Goal >= 12 && p.Goal <= 22 && p.Date == 0 {
			t.Fatalf("new pin not earned: %v", p.Goal)
		}
	}
	for i, q := range secretQuotes {
		if len(q) != 4 {
			t.Fatalf("pin %d quotes: %v", i, q)
		}
	}
	j := job("a", "unknown", last, 60)
	j.Partial = true
	for _, p := range secretAwards([]Job{j}, now).Pins {
		if p.Goal >= 12 && p.Goal <= 22 && p.Date != 0 {
			t.Fatal(p)
		}
	}
}
