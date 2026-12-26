package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestAllJokes(t *testing.T) {
	c := collections(nil, time.Now())
	life := c[len(c)-1]
	n := 0
	for _, g := range life.Categories {
		if g.Key != "secret" && len(jokes[g.Key]) != len(g.Pins) {
			t.Fatal(g.Key)
		}
		for i := range g.Pins {
			n++
			v := awardText(g, i, "frech")
			if strings.Contains(v, "verfickte") || strings.Contains(v, "freigeschaltet") {
				t.Fatal(v)
			}
		}
	}
	if n != 65 {
		t.Fatal(n)
	}
}
func TestNotificationsPersistent(t *testing.T) {
	now := time.Date(2026, 12, 25, 18, 0, 0, 0, time.UTC)
	p := ReminderPrefs{true, 18, 21, "frech"}
	s := NotificationState{}
	j := Job{State: "FINISH", Last: now.Add(-24 * time.Hour).Unix()}
	if a := s.advance([]Job{j}, now, p, true); len(a) != 0 {
		t.Fatal(a)
	}
	a := s.advance([]Job{j}, now, p, false)
	if len(a) != 1 || a[0].Title != "Deine Druckserie" {
		t.Fatal(a)
	}
	b, _ := json.Marshal(s)
	var restored NotificationState
	json.Unmarshal(b, &restored)
	if a = restored.advance([]Job{j}, now, p, false); len(a) != 0 {
		t.Fatal(a)
	}
	j2 := Job{State: "FINISH", Last: now.Add(time.Minute).Unix(), Parts: []Material{{Grams: 1100, Meters: 1100}}}
	a = restored.advance([]Job{j, j2}, now.Add(2*time.Minute), p, false)
	if len(a) != 3 {
		t.Fatal(a)
	} // distance + weight in lifetime; saved streak
	if a[len(a)-1].Title != "Serie gerettet!" {
		t.Fatal(a)
	}
	if a = restored.advance([]Job{j, j2}, now.Add(3*time.Minute), p, false); len(a) != 0 {
		t.Fatal(a)
	}
}
func TestBrokenReminder(t *testing.T) {
	now := time.Date(2026, 12, 25, 18, 0, 0, 0, time.UTC)
	p := ReminderPrefs{true, 18, 21, "sachlich"}
	s := NotificationState{}
	j := Job{State: "FINISH", Last: now.Add(-24 * time.Hour).Unix()}
	s.advance([]Job{j}, now, p, true)
	s.advance([]Job{j}, now, p, false)
	a := s.advance([]Job{j}, now.AddDate(0, 0, 1), p, false)
	if len(a) != 1 || a[0].Title != "Druckserie unterbrochen" {
		t.Fatal(a)
	}
	if a = s.advance([]Job{j}, now.AddDate(0, 0, 1), p, false); len(a) != 0 {
		t.Fatal(a)
	}
}
func TestLifetimeOnly(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	s := NotificationState{}
	p := ReminderPrefs{false, 18, 21, "sachlich"}
	pre := Job{State: "FINISH", Last: now.AddDate(-1, 0, 0).Unix(), Parts: []Material{{Meters: 999000}}}
	s.advance([]Job{pre}, now, p, true)
	newjob := Job{State: "FINISH", Last: now.Unix(), Parts: []Material{{Meters: 1000}}}
	a := s.advance([]Job{pre, newjob}, now, p, false)
	found := false
	for _, n := range a {
		if strings.Contains(n.Title, "1000 km (Lebenswerk)") {
			found = true
		}
	}
	if !found {
		t.Fatal(a)
	}
}
func TestBrokenWithoutReminder(t *testing.T) {
	now := time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC)
	p := ReminderPrefs{true, 18, 21, "sachlich"}
	s := NotificationState{}
	j := Job{State: "FINISH", Last: now.Add(-24 * time.Hour).Unix()}
	s.advance([]Job{j}, now, p, true)
	// App had seen the streak yesterday but did not yet send a reminder.
	a := s.advance([]Job{j}, now.AddDate(0, 0, 1), p, false)
	if len(a) != 1 || a[0].Title != "Druckserie unterbrochen" {
		t.Fatal(a)
	}
}

func TestStreakStates(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	yesterday := Job{State: "FINISH", Last: now.AddDate(0, 0, -1).Unix()}
	today := Job{State: "FINISH", Last: now.Unix()}
	fail := Job{State: "FAILED", Last: now.Unix()}
	future := Job{State: "FINISH", Last: now.Add(time.Hour).Unix()}
	for _, tc := range []struct {
		jobs  []Job
		want  string
		count int
	}{
		{nil, "lost", 0}, {[]Job{yesterday}, "pending", 1}, {[]Job{yesterday, fail}, "pending", 1},
		{[]Job{yesterday, today}, "done", 2}, {[]Job{today}, "done", 1}, {[]Job{future}, "lost", 0},
		{[]Job{{State: "FINISH", Last: now.AddDate(0, 0, -2).Unix()}}, "lost", 0},
	} {
		cur, _ := series(tc.jobs, now)
		if cur != tc.count || streakStatus(cur, tc.jobs, now) != tc.want {
			t.Fatalf("%v: %d / %s", tc, cur, streakStatus(cur, tc.jobs, now))
		}
	}
}
func TestBuddyPreview(t *testing.T) {
	for _, tone := range []string{"sachlich", "frech", "derb"} {
		if buddyTestText(tone) == "" {
			t.Fatal(tone)
		}
	}
	if buddyTestText("frech") == buddyTestText("sachlich") {
		t.Fatal("tone ignored")
	}
}
