package main

import (
	"time"
)

func buddy(title,msg string) {
 ui.Dispatch(func(){enqueueDesktopBuddy(title,msg)})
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
		s.stages = earnedStages()
		fresh := s.advance(withPersonalMarks(jobs), t, p, initial)
		fresh = append(fresh, maintenanceReminders(&s, jobs, t)...)
		if err := save("notificationState", "state", s); err != nil {
			return
		}
		for _,n:=range fresh {buddy(n.Title,n.Text)}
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
