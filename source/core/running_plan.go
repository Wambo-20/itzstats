package main

// planned hands the material of a file to whoever is waiting for the plan of a running print.
// The checksum identifies the file. Without one the name and plate have matched already, and the
// whole duration must fit as well, otherwise nothing is claimed.
func (j Job) planned(parts []Material, pred int64, hash bool) {
	if j.planSink == nil || !active(j.State) || !usableParts(parts) || (!hash && !runningTimeFits(j, pred)) {
		return
	}
	*j.planSink = append([]Material(nil), parts...)
}

// runningTimeFits compares the plan with the time so far plus the time the printer still reports,
// and, because the beginning may be missing, with the remaining time alone scaled by the progress.
func runningTimeFits(j Job, pred int64) bool {
	if pred <= 0 || j.RemainingAt <= 0 || j.Remaining <= 0 {
		return false
	}
	left := int64(j.Remaining) * 60
	if timeMatches(j.Seconds+left, pred) {
		return true
	}
	return j.Progress > 0 && j.Progress <= 90 && timeMatches(left*100/int64(100-j.Progress), pred)
}
