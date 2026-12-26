package main

import (
	"fmt"
	"golang.org/x/sys/windows"
	"time"
)

func buddy(title, msg string) {
	ui.Dispatch(func() {
		if ni.Icon != 0 {
			old := ni
			ni.Flags = 16
			ni.Info = [256]uint16{}
			ni.Title = [64]uint16{}
			a, _ := windows.UTF16FromString(msg)
			b, _ := windows.UTF16FromString(title)
			copy(ni.Info[:255], a)
			copy(ni.Title[:63], b)
			ni.InfoFlags = 1 | 0x80
			tray(1)
			ni = old
		}
		ui.Eval(fmt.Sprintf("showBuddy(%s,%s)", encode(title), encode(msg)))
	})
}
func monitorBuddy(stop <-chan struct{}) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	run := func() {
		t := time.Now()
		jobs := rows[Job]("jobs")
		p := prefs()
		var s NotificationState
		initial := true
		for _, v := range rows[NotificationState]("notificationState") {
			s = v
			initial = false
			break
		}
		if initial {
			for _, r := range rows[ReminderMark]("reminderSent") {
				s.Reminder = r
				s.Resolved = r.Day
			}
		}
		fresh := s.advance(jobs, t, p, initial)
		fresh = append(fresh, maintenanceReminders(&s, jobs, t)...)
		if err := save("notificationState", "state", s); err != nil {
			return
		}
		if len(fresh) > 0 {
			n := fresh[len(fresh)-1]
			if len(fresh) > 1 {
				n.Title = fmt.Sprintf("%s (+%d Meldungen)", n.Title, len(fresh)-1)
			}
			buddy(n.Title, n.Text)
		}
	}
	run()
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
			run()
		}
	}
}
