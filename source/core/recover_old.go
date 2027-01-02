package main

import (
	"fmt"
	"strings"
	"time"
)

// timeComplete reports whether a print marked as incomplete was in fact
// measured completely: its end was seen, hardly any time is missing between
// start and end, and the time agrees with the slicer's plan for its file.
func timeComplete(j Job) bool {
	if !j.Partial || j.State != "FINISH" || j.Imported || j.Start <= 0 || j.Seconds <= 0 || strings.Contains(strings.ToLower(j.Note), "manuell") {
		return false
	}
	if strings.Contains(j.Note, "Datei abgelehnt") || strings.Contains(j.CacheNote, "Datei abgelehnt") {
		return false
	}
	missing := j.Last - j.Start - j.Seconds
	return missing <= outageLimit && plausibleTime(j, j.CachePlan) && j.CachePlan-j.Seconds <= max(outageLimit, j.CachePlan/20)
}

// settleTimes removes the mark from such prints. Start, end, state and seconds
// stay untouched: nothing is made up, and itzStats Online only accepts a
// correction if they are the same as before.
func settleTimes(jobs []Job) {
	for _, old := range jobs {
		if !timeComplete(old) {
			continue
		}
		mu.Lock()
		if j := readJob(old.ID); timeComplete(j) {
			j.Partial = false
			if save("jobs", j.ID, j) == nil {
				if w := fleet[j.SN]; w != nil && w.job.ID == j.ID {
					w.job = j
				}
			}
		}
		mu.Unlock()
	}
}

// cutNameMissing finds recent Bambu Lab prints whose file could not be looked
// up up to 0.9.5 because its shortened name ends in "...".
func cutNameMissing(j Job, t time.Time) bool {
	for _, brand := range []string{"PRUSA", "MOON", "CREAL"} {
		if strings.HasPrefix(j.SN, brand) {
			return false
		}
	}
	return j.State == "FINISH" && len(j.Parts) == 0 && usageMissing(j) && t.Unix()-j.Last < 31*86400 && (strings.Contains(j.Name, "...") || strings.Contains(j.File, "..."))
}

func recoverCutName(j Job) error {
	d, e := profileDevice(j)
	if e != nil {
		return e
	}
	code, e := protect(d.Secret, false)
	if e != nil {
		return e
	}
	parts, note, _ := extractWithCache(d, code, j)
	if len(parts) == 0 {
		return fmt.Errorf("%s", note)
	}
	return amendUsage(j.ID, parts, note)
}
