package main

import "strings"

// outageLimit is how long any printer may stay silent during a print without
// the time measurement counting as incomplete. Bambu Lab uses it in Job.step.
const outageLimit = int64(150)

// resumedRuntime reports whether the printer itself vouches for the time of a
// longer outage: its own runtime continues the one recorded so far and is not
// longer than the print can have lasted.
func resumedRuntime(j Job, printer, t int64) bool {
	return printer >= j.Seconds && printer > 0 && printer <= t-j.Start+120
}

// prusaTrack applies one PrusaLink status to the current job. lastSeen is the
// last contact, 0 after a restart, and lost tells that a request has failed
// since then. closed is a job whose end was not observed, fresh tells that a
// new one has begun.
func prusaTrack(j *Job, p Packet, valid bool, st prusaStatus, sn string, t, lastSeen int64, lost bool) (closed *Job, changed, fresh bool) {
	gap := lost || lastSeen == 0 || t-lastSeen > 15
	same := p.Task != "" && p.Task == j.Task
	printed := int64(-1)
	if st.Job != nil && st.Job.TimePrinting != nil && *st.Job.TimePrinting >= 0 && *st.Job.TimePrinting < 365*86400 {
		printed = int64(*st.Job.TimePrinting)
	}
	if active(j.State) {
		// BUSY says nothing about the print. Only its job number can.
		if strings.EqualFold(st.Printer.State, "BUSY") {
			if same {
				p.State = j.State
			} else if p.Task == "" && t-j.Last <= outageLimit {
				return nil, false, false
			}
		}
		// Never label an unobserved, terminal job as completed. After gaps or a changed job ID, keep the old job unknown.
		missedEnd := !active(p.State) && gap && !(same && t-j.Last <= outageLimit)
		if (p.Task != "" && !same) || p.State == "UNKNOWN" || missedEnd || (gap && p.Progress != nil && *p.Progress+5 < j.Progress) {
			j.State = "UNKNOWN"
			j.Partial = true
			j.Note = "PrusaLink · Ende nicht eindeutig beobachtet"
			old := *j
			closed = &old
		} else if t-j.Last > outageLimit {
			if same && resumedRuntime(*j, printed, t) {
				j.Seconds = min(printed, t-j.Start)
			} else {
				j.Partial = true
			}
			j.Last = t
		}
	}
	if !valid || (!active(p.State) && !active(j.State)) {
		return closed, false, false
	}
	oldID := j.ID
	if !j.step(p, sn, t) {
		return closed, false, false
	}
	if fresh = oldID != j.ID; fresh {
		j.Note = "PrusaLink · Materialdaten noch offen"
		switch {
		case printed > 15 && lastSeen > 0 && t-lastSeen <= outageLimit && printed <= t-lastSeen+5:
			// The printer was seen idle just before, so nothing is missing.
			j.Start, j.Seconds, j.Partial = t-printed, printed, false
		case printed > 15, printed < 0 && gap:
			j.Partial = true
		}
	}
	if p.State == "FINISH" {
		j.Progress = 100
	}
	return closed, true, fresh
}
