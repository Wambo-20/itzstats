package main

import (
	"fmt"
	"time"
)

type ReminderPrefs struct {
	Enabled       bool
	First, Second int
	Tone          string
}
type ReminderMark struct {
	Day  string
	Slot int
}

func prefs() ReminderPrefs {
	for _, p := range rows[ReminderPrefs]("reminderPrefs") {
		p.Tone = validTone(p.Tone)
		return p
	}
	return ReminderPrefs{true, 18, 21, "frech"}
}
func reminderSlot(jobs []Job, t time.Time, p ReminderPrefs) int {
	if !p.Enabled {
		return 0
	}
	cur, _ := series(jobs, t)
	if cur == 0 {
		return 0
	}
	today := day(t)
	for _, j := range jobs {
		if j.State == "FINISH" && day(time.Unix(j.Last, 0).In(t.Location())) == today {
			return 0
		}
	}
	midnight := time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
	for _, j := range jobs {
		if j.State == "RUNNING" && j.Remaining > 0 && j.RemainingAt > t.Unix()-180 && j.Last > t.Unix()-150 && t.Add(time.Duration(j.Remaining+2)*time.Minute).Before(midnight) {
			return 0
		}
	}
	if t.Hour() >= p.Second {
		return 2
	}
	if t.Hour() >= p.First {
		return 1
	}
	return 0
}
func reminderText(jobs []Job, t time.Time) string {
	cur, _ := series(jobs, t)
	midnight := time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
	minutes := int(midnight.Sub(t).Minutes())
	return fmt.Sprintf("Deine Druckserie läuft seit %d Tagen. Noch %d Std. %02d Min. für einen erfolgreichen Druck.", cur, minutes/60, minutes%60)
}
