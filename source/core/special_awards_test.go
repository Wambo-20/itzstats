package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func specialPins(list []Collection) map[float64]Pin {
	out := map[float64]Pin{}
	for _, c := range list {
		for _, g := range c.Categories {
			if g.Key == "special" {
				for _, p := range g.Pins {
					out[p.Goal] = p
				}
			}
		}
	}
	return out
}

func TestSpecialAwardsCountAndStayHidden(t *testing.T) {
	make := func(year, earned, total int) Collection {
		g := Category{Key: "prints"}
		for i := 0; i < total; i++ {
			p := Pin{Goal: float64(i + 1)}
			if i < earned {
				p.Date = int64(1000*(total-i) + year)
			}
			g.Pins = append(g.Pins, p)
		}
		return Collection{Year: year, Categories: []Category{g}, Earned: earned, Total: total}
	}
	for _, x := range []struct{ yearly, lifetime, want int }{{20, 9, 0}, {20, 10, 1}, {40, 19, 1}, {40, 20, 2}, {80, 19, 2}, {80, 20, 3}, {0, 54, 2}, {80, 54, 4}} {
		list := withSpecials([]Collection{make(2027, x.yearly, 80), make(0, x.lifetime, 54)})
		pins := specialPins(list)
		if len(pins) != x.want {
			t.Fatalf("%+v: %+v", x, pins)
		}
		if _, ok := pins[1]; ok != (x.lifetime == 54) {
			t.Fatalf("platinum %+v", x)
		}
		if c := list[1]; c.Total != 54+x.want || c.Earned != x.lifetime+x.want {
			t.Fatalf("total hints at a surprise: %+v", x)
		}
		if x.want == 0 && len(list[1].Categories) != 1 {
			t.Fatal("empty category visible")
		}
	}
	// The date is that of the medal that completed the number, whatever the order of the lists.
	c := make(0, 40, 54)
	want := c.Categories[0].Pins[10].Date // dates descend: the 30th from below
	if got := specialPins(withSpecials([]Collection{c}))[30].Date; got != want {
		t.Fatal(got, want)
	}
	for _, a := range specialAwards {
		if _, e := pinImage("special-" + jsonNumber(a.Goal)); e != nil {
			t.Fatal(e)
		}
	}
	if len(storyQuotes()["special"]) != len(specialAwards) {
		t.Fatal("special award without text")
	}
}

func jsonNumber(n float64) string { b, _ := json.Marshal(n); return string(b) }

func TestNoHintBeforeEarned(t *testing.T) {
	now := time.Date(2027, 6, 1, 12, 0, 0, 0, time.UTC)
	jobs := []Job{{State: "FINISH", Last: now.Unix() - 60, Seconds: 60}}
	b, _ := json.Marshal(collections(jobs, now))
	for _, word := range []string{"Platin", "Medaillenj", "Jahresmeister", "special"} {
		if strings.Contains(string(b), word) {
			t.Fatal("revealed too early: " + word)
		}
	}
}

func TestSpecialAwardAnnouncedOnce(t *testing.T) {
	loc := time.UTC
	at := time.Date(2027, 3, 1, 12, 0, 0, 0, loc)
	jobs := []Job{}
	for d := 0; d < 40; d++ {
		jobs = append(jobs, Job{State: "FINISH", Last: at.AddDate(0, 0, d).Unix(), Seconds: 50 * 3600, Parts: []Material{{Grams: 1000, Meters: 330}}})
	}
	now := at.AddDate(0, 0, 41)
	pins := specialPins(collections(jobs, now))
	if pins[30].Date == 0 {
		t.Fatal("30 medals not recognised")
	}
	var s NotificationState
	s.advance(jobs[:1], at, ReminderPrefs{}, true)
	count := func(list []Notification) (n int) {
		for _, x := range list {
			if x.Title == "Besondere Auszeichnung · Medaillenjäger Bronze" {
				n++
			}
		}
		return
	}
	if n := count(s.advance(jobs, now, ReminderPrefs{}, false)); n != 1 {
		t.Fatal(n)
	}
	if n := count(s.advance(jobs, now, ReminderPrefs{}, false)); n != 0 {
		t.Fatal(n)
	}
}
