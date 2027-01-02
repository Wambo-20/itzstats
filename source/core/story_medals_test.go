package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

func TestStoryMedals(t *testing.T) {
	now := time.Date(2029, 1, 1, 0, 0, 0, 0, berlin)
	day0 := time.Date(2027, 3, 1, 15, 0, 0, 0, berlin) // a Monday
	job := func(at time.Time, change func(*Job)) Job {
		j := doneAt(at, "Teil "+at.Format("0102-1504"))
		j.Parts = []Material{{Type: "PLA", Color: "#123456", Grams: 30, Meters: 10}}
		if change != nil {
			change(&j)
		}
		return j
	}
	many := func(n int, change func(int, *Job)) []Job {
		out := []Job{}
		for i := 0; i < n; i++ {
			out = append(out, job(day0.AddDate(0, 0, i), func(j *Job) { change(i, j) }))
		}
		return out
	}
	each := func(n int, change func(*Job)) []Job { return many(n, func(_ int, j *Job) { change(j) }) }
	part := func(change func(*Material)) func(*Job) { return func(j *Job) { change(&j.Parts[0]) } }
	span := func(j *Job, whole, printed, plan int64) {
		j.Start, j.Seconds, j.CachePlan = j.Last-whole, printed, plan
	}
	white := func(j *Job) { j.Parts[0].Color = "#FFFFFFFF" }
	mw := func(designer, model string) *MakerWorldMetadata {
		return &MakerWorldMetadata{DesignerUserId: designer, DesignModelId: model}
	}
	clock := func(h, m int) time.Time { return time.Date(2027, 3, 2, h, m, 20, 0, berlin) }
	saturday := func(i int, h int) func(*Job) {
		return func(j *Job) {
			s := time.Date(2027, 3, 6+7*i, h, 0, 0, 0, berlin)
			j.Start, j.Last = s.Unix(), s.Unix()+3600
		}
	}
	for _, x := range []struct {
		id      int
		yes, no []Job
	}{
		{83, each(10, func(j *Job) { j.Name = "3DBenchy rot" }), each(9, func(j *Job) { j.Name = "3DBenchy rot" })},
		{84, each(10, func(j *Job) { j.File = "Gridfinity_2x3.3mf" }), each(10, nil2)},
		{85, each(10, func(j *Job) { j.Nozzle = "0.2" }), each(10, func(j *Job) { j.Nozzle = "0.2"; j.NozzlePlan = "0.4" })},
		{86, each(10, func(j *Job) { j.NozzlePlan = "0.8" }), each(10, func(j *Job) { j.Nozzle = "0.4" })},
		{87, each(10, part(func(p *Material) { p.Type = "TPU-95A" })), each(9, part(func(p *Material) { p.Type = "TPU" }))},
		{88, each(10, white), many(11, func(i int, j *Job) {
			if white(j); i == 5 {
				j.State = "FAILED"
			}
		})},
		{89, []Job{job(clock(9, 5), nil), job(clock(9, 5).Add(30*time.Second), func(j *Job) { j.SN = "b" })}, []Job{job(clock(9, 5), nil), job(clock(9, 6), func(j *Job) { j.SN = "b" })}},
		{90, each(1, func(j *Job) { span(j, 5400, 3600, 3600) }), each(1, func(j *Job) { span(j, 5400, 3600, 3600); j.PreparationSeconds = 300 })},
		{91, each(1, func(j *Job) { span(j, 9*3600, 3600, 0) }), each(1, func(j *Job) { span(j, 9*3600, 3600, 0); j.Partial = true })},
		{92, many(5, func(i int, j *Job) {
			j.Last = day0.Unix() + int64(i*600)
			j.Start = j.Last - 60
			j.MakerWorld = mw(fmt.Sprint(i+1), "1")
		}), many(5, func(i int, j *Job) { j.MakerWorld = mw(fmt.Sprint(i+1), "1") })},
		{93, []Job{job(clock(12, 34), nil)}, []Job{job(clock(12, 35), nil)}},
		{94, each(1, part(func(p *Material) { p.Type = "PLA-CF" })), each(1, nil2)},
		{95, each(1, part(func(p *Material) { p.Profile = "Generic PLA Wood @0.4" })), each(1, nil2)},
		{96, each(10, part(func(p *Material) { p.Profile = "Bambu PLA Silk @BBL X1C" })), each(9, part(func(p *Material) { p.Profile = "Bambu PLA Silk" }))},
		{97, each(1, part(func(p *Material) { p.Type = "PLA-S" })), each(1, nil2)},
		{98, each(1, func(j *Job) { span(j, 5*3600, 5*3600, 0); j.Parts[0].Grams = 19.9 }), each(1, func(j *Job) { span(j, 5*3600, 5*3600, 0); j.Parts[0].Grams = 20 })},
		{99, each(1, func(j *Job) { j.CachePlan = 5399; j.Parts[0].Grams = 100 }), each(1, func(j *Job) { j.CachePlan = 5400; j.Parts[0].Grams = 100 })},
		{100, each(10, func(j *Job) { j.PersonalLabel = "test" }), each(10, nil2)},
		{101, []Job{job(clock(9, 5), nil), job(clock(14, 5), func(j *Job) { j.SN = "PRUSA1" })}, []Job{job(clock(9, 5), nil), job(clock(14, 5), func(j *Job) { j.SN = "b" })}},
		{102, each(1, func(j *Job) { j.State = "FAILED"; j.Progress = 50 }), each(1, func(j *Job) { j.State = "FAILED"; j.Progress = 51 })},
		{103, []Job{job(time.Date(2027, 3, 28, 3, 30, 0, 0, berlin), nil)}, []Job{job(time.Date(2027, 3, 28, 5, 0, 0, 0, berlin), nil)}},
		{104, many(5, func(i int, j *Job) { saturday(i, 22+i%4)(j) }), many(5, func(i int, j *Job) { saturday(i, 21)(j) })},
		{105, each(1, part(func(p *Material) { p.Grams = 66.6 })), each(1, part(func(p *Material) { p.Grams = 66.7 }))},
		{106, []Job{job(day0.AddDate(0, -7, 0), nil), job(day0, func(j *Job) { j.SN = "b" })}, []Job{job(day0.AddDate(0, -7, 0), nil), job(day0.AddDate(0, -6, 0), func(j *Job) { j.SN = "b" }), job(day0, func(j *Job) { j.SN = "b" })}},
		{107, each(1, part(func(p *Material) { p.Meters = 11.04 })), each(1, part(func(p *Material) { p.Meters = 11.06 }))},
		{108, []Job{job(day0.AddDate(0, -7, 0), func(j *Job) { j.Name = "Vase" }), job(day0, func(j *Job) { j.Name = "Vase" })}, []Job{job(day0.AddDate(0, -5, 0), func(j *Job) { j.Name = "Vase" }), job(day0, func(j *Job) { j.Name = "Vase" })}},
		{109, each(1, func(j *Job) { span(j, 8*3600, 8*3600, 0); j.MakerWorld = mw(itzDesigner, "1") }), each(1, func(j *Job) { span(j, 8*3600, 8*3600, 0); j.MakerWorld = mw("7", "1") })},
		{110, many(10, func(i int, j *Job) { j.MakerWorld = mw(itzDesigner, fmt.Sprint(i+1)) }), many(10, func(i int, j *Job) { j.MakerWorld = mw(itzDesigner, fmt.Sprint(i/2+1)) })},
		{111, []Job{job(time.Date(2027, 11, 11, 11, 11, 0, 0, berlin), nil)}, []Job{job(time.Date(2027, 11, 12, 0, 1, 0, 0, berlin), nil)}},
		{112, each(1, part(func(p *Material) { p.Grams = 40.4 })), each(1, part(func(p *Material) { p.Grams = 40.5 }))},
	} {
		if got := earnedSecrets(x.yes, now); got[x.id] == 0 {
			t.Errorf("%d not earned", x.id)
		}
		if got := earnedSecrets(x.no, now); got[x.id] != 0 {
			t.Errorf("%d earned too easily", x.id)
		}
		// Nothing counts that was finished before the start.
		old := append([]Job(nil), x.yes...)
		for i := range old {
			old[i].Start -= 3 * 365 * 86400
			old[i].Last -= 3 * 365 * 86400
		}
		for id := range earnedSecrets(old, now) {
			if id >= 83 {
				t.Errorf("%d earned with old prints", id)
			}
		}
	}
}

func nil2(*Job) {}

func TestLostMedalPrank(t *testing.T) {
	old := db
	defer func() { db = old }()
	var e error
	if db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil); e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	at := time.Date(2027, 6, 1, 15, 0, 0, 0, berlin)
	j := doneAt(at, "x")
	j.Parts = []Material{{Type: "PLA", Color: "#123456", Grams: 40.4, Meters: 13}}
	titles := func(wait time.Duration) string {
		s := NotificationState{}
		s.advance(nil, at.Add(-time.Hour), ReminderPrefs{true, 18, 21, "frech"}, true)
		out := ""
		for _, n := range s.advance([]Job{j}, at.Add(wait), ReminderPrefs{true, 18, 21, "frech"}, false) {
			out += n.Title + "|"
		}
		return out
	}
	if got := titles(time.Minute); !strings.Contains(got, lostTitle+"|") || strings.Contains(got, "Geheime Medaille · Fehler") {
		t.Fatal(got)
	}
	if got := titles(72 * time.Hour); !strings.Contains(got, "Geheime Medaille · Fehler 404 (Lebenswerk)") {
		t.Fatal(got)
	}
	if !(uiSettings{BuddyMute: []string{"medal"}}).buddyMuted(lostTitle) {
		t.Fatal("mute")
	}
}
