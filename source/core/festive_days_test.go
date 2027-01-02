package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

var berlin = func() *time.Location {
	l, e := time.LoadLocation("Europe/Berlin")
	if e != nil {
		return time.FixedZone("CET", 3600)
	}
	return l
}()

func earnedSecrets(jobs []Job, now time.Time) map[int]int64 {
	out := map[int]int64{}
	for _, p := range secretAwards(jobs, now).Pins {
		if p.Date > 0 {
			out[int(p.Goal)] = p.Date
		}
	}
	return out
}
func doneAt(at time.Time, name string) Job {
	return Job{SN: "a", Name: name, State: "FINISH", Start: at.Unix() - 3600, Last: at.Unix(), Seconds: 3600}
}

func TestFestiveDates(t *testing.T) {
	for id, want := range map[int]string{33: "02-08", 35: "03-26", 36: "03-28", 38: "05-16", 43: "02-06", 44: "02-08", 53: "03-21", 54: "05-02", 55: "11-25", 58: "05-09", 59: "05-06", 67: "11-26"} {
		d := festiveDates(id, 2027)
		if len(d) != 1 || d[0].Format("01-02") != want {
			t.Errorf("%d: %v, want %s", id, d, want)
		}
	}
	for y, want := range map[int][2]string{2025: {"04-20", "04-20"}, 2026: {"04-05", "04-12"}, 2028: {"04-16", "04-16"}, 2029: {"04-01", "04-08"}} {
		if a, b := easterSunday(y).Format("01-02"), orthodoxEaster(y).Format("01-02"); a != want[0] || b != want[1] {
			t.Error(y, a, b)
		}
	}
	for y := 2025; y <= 2035; y++ {
		for id := 32; id <= 68; id++ {
			if len(festiveDates(id, y)) == 0 {
				t.Errorf("no day for %d in %d", id, y)
			}
		}
	}
	for id, info := range festiveInfo {
		if len(info.Texts) != 4 || !festiveTitle(info.Title) || id < 32 || id > 68 {
			t.Error(id, info.Title)
		}
	}
	if len(festiveInfo) != 37 || festiveDates(43, 2036) != nil {
		t.Fatal("occasions")
	}
}

func TestFestivePins(t *testing.T) {
	now := time.Date(2029, 1, 5, 12, 0, 0, 0, berlin)
	jobs := []Job{}
	for id := 32; id <= 68; id++ {
		d := festiveDates(id, 2027)[0]
		at := time.Date(2027, d.Month(), d.Day(), 15, 30, 0, 0, berlin)
		got := earnedSecrets([]Job{doneAt(at, "x")}, now)
		if got[id] != at.Unix() {
			t.Errorf("%d not earned on %s", id, d.Format("01-02"))
		}
		if off := earnedSecrets([]Job{doneAt(at.AddDate(0, 0, 3), "x")}, now); off[id] != 0 {
			t.Errorf("%d earned three days later", id)
		}
		jobs = append(jobs, doneAt(at, fmt.Sprint("m", id)))
	}
	if got := earnedSecrets(jobs, now); got[82] != 0 {
		t.Fatal("bonus without the 29th of February")
	}
	leap := time.Date(2028, 2, 29, 9, 0, 0, 0, berlin)
	got := earnedSecrets(append(jobs, doneAt(leap, "leap")), now)
	if got[81] != leap.Unix() || got[82] != leap.Unix() {
		t.Fatal("29 February", got[81], got[82])
	}
	// The evening before counts for Jewish feasts, a day around for Islamic ones.
	if earnedSecrets([]Job{doneAt(time.Date(2027, 12, 24, 20, 0, 0, 0, berlin), "x")}, now)[49] == 0 || earnedSecrets([]Job{doneAt(time.Date(2027, 2, 7, 20, 0, 0, 0, berlin), "x")}, now)[44] == 0 {
		t.Fatal("span")
	}
}

func TestHardPins(t *testing.T) {
	now := time.Date(2028, 6, 1, 12, 0, 0, 0, berlin)
	base := time.Date(2027, 6, 1, 10, 20, 0, 0, berlin)
	check := func(id int, want bool, jobs ...Job) {
		t.Helper()
		if got := earnedSecrets(jobs, now)[id] > 0; got != want {
			t.Errorf("pin %d: %v, want %v", id, got, want)
		}
	}
	fail := doneAt(base, "big")
	fail.State, fail.Seconds, fail.Start, fail.Progress = "FAILED", 36000, fail.Last-36000, 95
	check(69, true, fail)
	fail.Progress = 94
	check(69, false, fail)
	series := func(n int, step time.Duration, edit func(int, *Job)) []Job {
		out := []Job{}
		for i := 0; i < n; i++ {
			j := doneAt(base.Add(time.Duration(i)*step), fmt.Sprint("model ", string(rune('a'+i%26)), string(rune('a'+i/26))))
			if edit != nil {
				edit(i, &j)
			}
			out = append(out, j)
		}
		return out
	}
	stubborn := func(n int) []Job {
		return series(n+1, time.Hour, func(i int, j *Job) {
			if j.Name = "vase"; i < n {
				j.State = "FAILED"
			}
		})
	}
	check(70, true, stubborn(5)...)
	check(70, false, stubborn(4)...)
	night := func(i int, j *Job) { j.Last = base.AddDate(0, 0, i).Add(-7 * time.Hour).Unix() }
	check(71, true, series(30, 0, night)...)
	check(71, false, series(29, 0, night)...)
	check(72, true, series(24, 25*time.Hour, nil)...)
	check(72, false, series(23, 25*time.Hour, nil)...)
	grams := func(g float64) Job {
		j := doneAt(base, "w")
		j.Parts = []Material{{Grams: g / 2, Color: "#112233"}, {Grams: g / 2, Color: "#223344"}}
		return j
	}
	check(73, true, grams(100.04))
	check(73, false, grams(100.06))
	check(73, false, grams(99.9))
	check(77, true, grams(1000))
	check(77, false, grams(999))
	check(74, true, doneAt(time.Date(2027, 6, 2, 0, 0, 59, 0, berlin), "x"))
	check(74, false, doneAt(time.Date(2027, 6, 2, 0, 1, 0, 0, berlin), "x"))
	check(75, true, series(100, time.Hour, nil)...)
	check(75, false, series(100, time.Hour, func(i int, j *Job) {
		if i == 50 {
			j.State = "FAILED"
		}
	})...)
	check(76, true, series(20, 10*time.Minute, nil)...)
	check(76, false, series(20, 10*time.Minute, func(i int, j *Job) { j.SN = []string{"a", "b"}[i%2] })...)
	color := func(i int, j *Job) { j.Parts = []Material{{Grams: 1, Color: fmt.Sprintf("#%06xFF", i+1)}} }
	check(78, true, series(50, time.Hour, color)...)
	check(78, false, series(49, time.Hour, color)...)
	same := func(i int, j *Job) { j.Name = "hook.gcode.3mf" }
	check(79, true, series(50, time.Hour, same)...)
	check(79, false, series(50, time.Hour, func(i int, j *Job) { j.Name = "Druckauftrag" })...)
	old := time.Date(2027, 1, 1, 23, 30, 0, 0, berlin)
	check(77, false, func() Job { j := grams(1000); j.Last = old.Unix(); return j }())
	check(79, false, append(series(49, time.Hour, func(i int, j *Job) { j.Name, j.Last = "hook", old.Unix()-int64(i) }), doneAt(base, "hook"))...)
	check(80, true, doneAt(base, "x"), doneAt(base.AddDate(0, 0, 91), "x"))
	check(80, false, doneAt(base, "x"), doneAt(base.AddDate(0, 0, 89), "x"))
}

func titles(ns []Notification) string {
	out := []string{}
	for _, n := range ns {
		out = append(out, n.Title)
	}
	return strings.Join(out, "|")
}

func TestFestiveMessages(t *testing.T) {
	prefs := ReminderPrefs{true, 18, 21, "frech"}
	at := func(m time.Month, d, h, min int) time.Time { return time.Date(2027, m, d, h, min, 0, 0, berlin) }
	// Once a year from nine on, without any print.
	s := NotificationState{}
	s.advance(nil, at(2, 13, 12, 0), prefs, true)
	for _, x := range []struct {
		h    int
		want string
	}{{8, ""}, {9, "Heute: Valentinstag"}, {10, ""}} {
		if got := titles(s.advance(nil, at(2, 14, x.h, 0), prefs, false)); got != x.want {
			t.Errorf("%d: %q", x.h, got)
		}
	}
	// 1 April with a print: the prank first, the explanation half an hour later.
	s = NotificationState{}
	s.advance(nil, at(4, 1, 8, 0), prefs, true)
	jobs := []Job{doneAt(at(4, 1, 19, 0), "x")}
	got := s.advance(jobs, at(4, 1, 19, 1), prefs, false)
	if !strings.Contains(titles(got), aprilTitle) || strings.Contains(titles(got), "Reingelegt") || strings.Contains(titles(got), "Heute") {
		t.Fatal(titles(got))
	}
	if got := s.advance(jobs, at(4, 1, 19, 20), prefs, false); len(got) != 0 {
		t.Fatal(got)
	}
	if got := titles(s.advance(jobs, at(4, 1, 19, 32), prefs, false)); got != "Heute: 1. April" {
		t.Fatal(got)
	}
	// Without a print only the explanation, in the evening.
	s = NotificationState{}
	s.advance(nil, at(4, 1, 8, 0), prefs, true)
	if got := s.advance(nil, at(4, 1, 17, 0), prefs, false); len(got) != 0 {
		t.Fatal(got)
	}
	if got := titles(s.advance(nil, at(4, 1, 18, 0), prefs, false)); got != "Heute: 1. April" {
		t.Fatal(got)
	}
	// Found again later it is a pin like any other.
	s = NotificationState{}
	s.advance(nil, at(5, 20, 12, 0), prefs, true)
	if got := titles(s.advance(jobs, at(5, 20, 13, 0), prefs, false)); !strings.Contains(got, "Geheime Medaille · Reingelegt (Lebenswerk)") {
		t.Fatal(got)
	}
	// Many old ones arrive as one message.
	s = NotificationState{}
	s.advance(nil, at(12, 20, 12, 0), prefs, true)
	jobs = nil
	for _, md := range [][2]int{{2, 14}, {3, 14}, {4, 22}, {5, 1}, {8, 8}} {
		jobs = append(jobs, doneAt(at(time.Month(md[0]), md[1], 15, 0), "x"))
	}
	got = s.advance(jobs, at(12, 20, 13, 0), prefs, false)
	if all := titles(got); !strings.Contains(all, "Neue geheime Medaillen") || strings.Contains(all, "Filamour") {
		t.Fatal(all)
	}
	if !(uiSettings{BuddyMute: []string{"days"}}).buddyMuted("Heute: Pi-Tag") || !(uiSettings{BuddyMute: []string{"medal"}}).buddyMuted(aprilTitle) {
		t.Fatal("mute")
	}
}

func TestFestiveTalkFollowsTheMessage(t *testing.T) {
	old := db
	defer func() { db = old }()
	var e error
	if db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil); e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	now := time.Date(2027, 2, 14, 18, 0, 0, 0, berlin)
	told := func(at time.Time) {
		if e := save("notificationState", "state", NotificationState{Events: []Notification{{"Heute: Valentinstag", "x", at.Unix()}}}); e != nil {
			t.Fatal(e)
		}
	}
	if len(festiveTalk(now)) != 0 {
		t.Fatal("talks before the message")
	}
	told(now.AddDate(-1, 0, 0))
	if len(festiveTalk(now)) != 0 {
		t.Fatal("last year's message counts")
	}
	told(now.Add(-9 * time.Hour))
	if got := festiveTalk(now); len(got) != 1 || len(got[0].Texts) != 4 {
		t.Fatal(got)
	}
	if len(festiveTalk(now.AddDate(0, 0, 1))) != 0 {
		t.Fatal("talks on the day after")
	}
}
