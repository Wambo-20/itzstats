package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Recheck is the progress and afterwards the result of reading the files of
// all prints without usage again. It lives in memory only.
type Recheck struct {
	Running, Stopped bool
	Total, Done      int
	Found            int // usage added
	Gone             int // file no longer on the printer
	Unclear          int // a file is there, but does not safely belong to the print
	Unread           int // printer or its storage could not be read
	Skipped          int // Klipper and Creality: nothing can be read later
	Waiting          []string
	Ended            int64
}

var (
	recheckMu    sync.Mutex
	recheckNow   Recheck
	recheckHalt  chan struct{}   // closed to stop the current run
	recheckClose <-chan struct{} // closed when itzStats ends
	// Changed by tests only.
	recheckPause = 1500 * time.Millisecond
	recheckWait  = 15 * time.Second
	recheckAway  = 10 * time.Minute
	recheckLimit = 72 * time.Hour
)

// recheckRequest starts or stops a run; any other action only reports its state.
func recheckRequest(action string) (Recheck, error) {
	recheckMu.Lock()
	defer recheckMu.Unlock()
	switch {
	case action == "start" && !recheckNow.Running:
		ids, skipped := recheckJobs()
		if len(ids) == 0 {
			return recheckNow, fmt.Errorf("Zurzeit gibt es keinen Druck, bei dem sich der Verbrauch nachlesen lässt.")
		}
		recheckNow = Recheck{Running: true, Total: len(ids), Skipped: skipped}
		recheckHalt = make(chan struct{})
		go recheckRun(ids, recheckHalt, recheckClose)
	case action == "stop" && recheckNow.Running && !recheckNow.Stopped:
		recheckNow.Stopped = true
		close(recheckHalt)
	}
	out := recheckNow
	out.Waiting = slices.Clone(out.Waiting)
	return out, nil
}

// recheckJobs lists the prints without usage, newest first. Prints with usage,
// also with usage entered by hand, are never touched.
func recheckJobs() (ids []string, skipped int) {
	jobs := rows[Job]("jobs")
	sort.Slice(jobs, func(a, b int) bool { return jobs[a].Last > jobs[b].Last })
	for _, j := range jobs {
		if !usageMissing(j) {
			continue
		}
		if strings.HasPrefix(j.SN, "MOON") || strings.HasPrefix(j.SN, "CREAL") {
			skipped++
			continue
		}
		ids = append(ids, j.ID)
	}
	return
}

func recheckSet(change func(*Recheck)) {
	recheckMu.Lock()
	change(&recheckNow)
	recheckMu.Unlock()
}

func recheckRun(ids []string, halt, end <-chan struct{}) {
	began := time.Now()
	away := map[string]time.Time{} // printer offline since
	failed := map[string]int{}     // lost connections in a row
	pause := func(d time.Duration) bool {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-halt:
			return false
		case <-end:
			return false
		case <-t.C:
		}
		select {
		case <-halt:
			return false
		case <-end:
			return false
		default:
			return true
		}
	}
	defer recheckSet(func(r *Recheck) { r.Running, r.Waiting, r.Ended = false, nil, now() })
	for len(ids) > 0 {
		left, waiting := []string{}, []string{}
		skip := map[string]bool{} // no answer, try this printer again in the next pass
		for _, id := range ids {
			if !pause(0) {
				return
			}
			j := readJob(id)
			var network bool
			result := ""
			if !usageMissing(j) {
				// Added in the meantime, by hand or by the background check.
				result = "found"
			} else if failed[j.SN] >= 3 {
				result = "unread"
			} else if skip[j.SN] {
				// Nothing to do in this pass.
			} else if d, e := profileDevice(j); e != nil && !recheckCached(j) {
				mu.Lock()
				w := fleet[j.SN]
				offline, name := w != nil && !w.s.Online, ""
				if w != nil {
					name = w.d.Name
				}
				mu.Unlock()
				if offline && away[j.SN].IsZero() {
					away[j.SN] = time.Now()
				} else if !offline {
					delete(away, j.SN)
				}
				if w == nil || offline && time.Since(away[j.SN]) >= recheckAway || time.Since(began) >= recheckLimit {
					result = "unread"
					recordFileCheck(j.ID, e)
				} else if !slices.Contains(waiting, name) {
					waiting = append(waiting, name)
				}
			} else if e != nil {
				result = "found" // the slicer file on this computer was enough
				recordFileCheck(j.ID, nil)
			} else {
				delete(away, j.SN)
				network = true
				profileBackfillMu.Lock()
				e = recheckRead(d, j)
				profileBackfillMu.Unlock()
				recordFileCheck(j.ID, e)
				result = recheckResult(e)
				if result != "unread" {
					failed[j.SN] = 0
				} else if failed[j.SN]++; failed[j.SN] < 3 {
					result, skip[j.SN] = "", true // may have been a short dropout
				}
			}
			if result == "" {
				left = append(left, id)
			} else {
				recheckSet(func(r *Recheck) {
					r.Done++
					switch result {
					case "found":
						r.Found++
					case "gone":
						r.Gone++
					case "unclear":
						r.Unclear++
					default:
						r.Unread++
					}
				})
			}
			if network && !pause(recheckPause) {
				return
			}
		}
		recheckSet(func(r *Recheck) { r.Waiting = waiting })
		stuck := len(left) == len(ids)
		ids = left
		if len(ids) > 0 && stuck && !pause(recheckWait) {
			return
		}
	}
}

// recheckCached uses a matching slicer file on this computer, for which the printer is not needed.
func recheckCached(j Job) bool {
	if !bambuJob(j) {
		return false
	}
	parts, note := cached(j)
	return len(parts) > 0 && amendUsage(j.ID, parts, note) == nil
}

// recheckRead does the same as „Datei erneut prüfen“ for one print.
var recheckRead = func(d Device, j Job) error {
	if strings.HasPrefix(j.SN, "PRUSA") {
		return retryPrusaJob(j)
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

// recheckResult sorts the reason into the few cases that need different action.
func recheckResult(e error) string {
	if e == nil {
		return "found"
	}
	has := func(parts ...string) bool {
		return slices.ContainsFunc(parts, func(p string) bool { return strings.Contains(e.Error(), p) })
	}
	switch {
	case has("bereits erfasst"):
		return "found"
	case has("Datei abgelehnt"):
		return "unclear"
	case has("FTPS · ", "Datei sichtbar · ", "Speicherprüfung", "Dateizugriff nicht eingerichtet", "nicht erreichbar", "nicht bestätigt", "nicht eingerichtet", "HTTP 401", "HTTP 403", "Antwort ungültig"):
		return "unread"
	case has("kein passender Dateiname", "Keine lesbare Druckdatei", "nicht eindeutig auf dem USB gefunden"):
		return "gone"
	}
	return "unclear"
}
