package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSecretAwards(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	stamp := func(y int, m time.Month, d, h int) int64 { return time.Date(y, m, d, h, 0, 0, 0, loc).Unix() }
	now := time.Unix(stamp(2028, 1, 2, 12), 0).In(loc)
	early := stamp(2026, 12, 24, 3)
	first := Job{ID: "first", SN: "a", Name: "first", State: "FINISH", Start: early - 3600, Last: early}
	jobs := []Job{first}
	fail := stamp(2027, 2, 1, 8)
	for i := 0; i < 3; i++ {
		jobs = append(jobs, Job{SN: "a", Name: "retry", State: "FAILED", Last: fail + int64(i*60)})
	}
	done := fail + 3600
	jobs = append(jobs, Job{SN: "a", Name: "retry", State: "FINISH", Last: done})
	for i := 0; i < 5; i++ {
		jobs = append(jobs, Job{SN: "a", Name: "repeat", State: "FINISH", Last: done + int64(i+1)*3600})
	}
	overlap := stamp(2027, 5, 1, 12)
	for i, sn := range []string{"a", "b", "c"} {
		jobs = append(jobs, Job{SN: sn, Name: "batch", State: "FINISH", Start: overlap + int64(i*60), Last: overlap + int64(3600+i*60)})
	}
	long := stamp(2027, 8, 2, 15)
	jobs = append(jobs, Job{SN: "a", Name: "long", State: "FINISH", Last: long, Seconds: 48 * 3600, Parts: []Material{{Color: "#ff0000", Grams: 1}, {Color: "#00ff00", Grams: 1}, {Color: "#0000ff", Grams: 1}, {Color: "#aaff00", Grams: 1}}})
	newyear := stamp(2028, 1, 1, 9)
	jobs = append(jobs, Job{SN: "a", Name: "newyear", State: "FINISH", Last: newyear})
	c := secretAwards(jobs, now)
	want := []int64{early, overlap + 3720, long, fail, done, early, newyear, done + 5*3600, newyear, fail + 120}
	if len(c.Pins) != 111 || len(secretQuotes) != 111 {
		t.Fatal("111 pins required")
	}
	for i, p := range c.Pins[:len(want)] {
		if p.Date != want[i] || p.Name != secretDefinitions[i].Name || p.Rule == "" {
			t.Fatalf("pin %d: %+v, want date %d", i, p, want[i])
		}
	}
	// Never reveal locked names, rules or progress; future/unfinished jobs do not count.
	none := secretAwards([]Job{{State: "RUNNING", Last: early}, {State: "FINISH", Last: now.Unix() + 1}}, now)
	for _, p := range none.Pins {
		if p.Date != 0 || p.Name != "" || p.Rule != "" || p.Value != 0 {
			t.Fatal(p)
		}
	}
	b, _ := json.Marshal(none)
	if strings.Contains(string(b), "Nachteule") || strings.Contains(string(b), "Rule") {
		t.Fatal(string(b))
	}
	if art, err := pinImage("secret"); err != nil || !strings.HasPrefix(art, "data:image/webp;base64,") {
		t.Fatal(err)
	}
	// An already tracked secret award does not replay; recent awards create a named link.
	st := NotificationState{}
	prefs := ReminderPrefs{false, 18, 21, "sachlich"}
	st.advance(nil, now, prefs, true)
	fresh := st.advance([]Job{{State: "FINISH", Last: now.Unix() - 10*3600}}, now, prefs, false)
	found := false
	for _, n := range fresh {
		if strings.Contains(n.Title, "Geheime Medaille · Nachteule") {
			found = true
		}
	}
	if !found {
		t.Fatal(fresh)
	}
	if a := st.advance([]Job{{State: "FINISH", Last: now.Unix() - 10*3600}}, now, prefs, false); len(a) != 0 {
		t.Fatal(a)
	}
}

// The API rule is public-facing; the evaluator still owns all technical checks.
func TestPublicSecretRules(t *testing.T) {
 expected := map[int]string{
  23: "Einen erfolgreichen Druck eines beliebigen Modells von itzdruckt abschließen.",
  30: "Insgesamt mindestens 1 kg geschätzten Filamentverlust durch Fehldrucke erfassen.",
  31: "Einen Druck erfolgreich abschließen, dessen vom Slicer geschätzte Druckzeit 42 Minuten beträgt (42:00 bis 42:59).",
 }
 for i, id := range secretIDs {
  if rule, ok := expected[id]; ok {
   if got := secretDefinitions[i].Rule; got != rule {
    t.Errorf("pin %d public rule = %q, want %q", id, got, rule)
   }
   delete(expected, id)
  }
 }
 if len(expected) != 0 { t.Fatal("missing existing pin IDs", expected) }
}
