package main

import (
	"encoding/json"
	"fmt"
	"strings"

	bolt "go.etcd.io/bbolt"
)

// Ergänzte Zeit: Job.Seconds bleibt immer die beobachtete Druckzeit. Fehlt durch
// eine Erfassungslücke Zeit, berechnet checkedJobs daneben SupplementSeconds.
// Der Wert wird bei jedem Lesen neu berechnet und nie als Messung gespeichert;
// ältere Drucke brauchen deshalb keine Migration.

// Zählt ergänzte Zeit auch für Marathon, Monats-Pins und geheime Zeit-Pins?
// Hier zentral umstellbar. Ranglisten bleiben davon unberührt (RankCandidate).
var supplementCountsForRecords = false

// Bis zu dieser Funkstille gilt der Druck als durchgehend beobachtet.
const gapLimit = 150

// Kürzere Ergänzungen lohnen keinen Hinweis.
const minSupplement = 60

// Ein plötzlicher Rücksprung des Fortschritts muss so lange anhalten.
const dropHold = 30

// noteGap merkt sich eine Lücke. Die Restzeitmeldungen des Druckers davor und
// danach belegen, wie viel davon wirklich gedruckt und nicht pausiert wurde.
func (j *Job) noteGap(p Packet, t int64) {
	gap := t - j.Last
	j.GapFrom = j.Last
	j.GapSeconds += gap
	after := int64(-1)
	if p.State == "FINISH" {
		after = 0
	} else if active(p.State) && p.Remaining != nil && *p.Remaining >= 0 {
		after = int64(*p.Remaining) * 60
	} else if !active(p.State) {
		return // Ende nicht gesehen: nichts annehmen.
	}
	if j.RemainingAt > 0 && j.Remaining > 0 && after >= 0 {
		j.GapProven += min(gap, max(0, int64(j.Remaining)*60-after))
	} else if j.State == "RUNNING" {
		j.GapOpen += gap
	}
}

// gapCandidate ist die in Lücken vermutlich gedruckte Zeit, noch ohne Obergrenze.
func gapCandidate(j Job) int64 {
	if !j.Partial || j.Start <= 0 || j.Last <= j.Start {
		return 0
	}
	unseen := max(0, j.Last-j.Start-j.Seconds-j.PreparationSeconds)
	if !j.Tracked { // Aufzeichnung vor 0.7.0: Pausen und Lücken nicht getrennt.
		return unseen
	}
	return min(unseen, max(0, j.GapProven)+max(0, j.GapOpen))
}
func jobPlan(j Job) int64 {
	if j.CachePlan > 0 {
		return j.CachePlan
	}
	return planFromNote(j.Note)
}

// partialTimeMatches prüft Drucke mit Lücke gegen die Slicerzeit.
func partialTimeMatches(j Job, pred int64) bool {
	extra := gapCandidate(j)
	proven := j.Tracked && j.GapProven > 0 && j.GapOpen == 0
	if !proven { // Ohne Beleg nur bis zum Plan auffüllen, dafür muss die Gesamtdauer passen.
		extra = min(extra, max(0, pred-j.Seconds))
	}
	return timeMatches(j.Seconds+extra, pred) && (proven || timeMatches(j.Last-j.Start, pred))
}

// supplementSeconds liefert die ergänzte Zeit, höchstens bis zur Slicerzeit.
func supplementSeconds(j Job) int64 {
	pred := jobPlan(j)
	if j.State != "FINISH" || !j.Partial || pred <= 0 || j.Seconds < 0 || strings.HasPrefix(j.SN, "MOON") ||
		strings.Contains(j.Note, "Datei abgelehnt") || strings.Contains(j.CacheNote, "Datei abgelehnt") {
		return 0
	}
	n := min(gapCandidate(j), pred-j.Seconds)
	if n < minSupplement {
		return 0
	}
	return n
}
func countedSeconds(j Job) int64 { return j.Seconds + j.SupplementSeconds }

// recordSeconds gilt für Marathon, Monats-Pins und geheime Zeit-Pins.
func recordSeconds(j Job) int64 {
	if supplementCountsForRecords {
		return countedSeconds(j)
	}
	return j.Seconds
}
func recordTimed(j Job) bool {
	return !j.Partial || supplementCountsForRecords && j.SupplementSeconds > 0
}

// gapFileRejected: Datei nur abgelehnt, weil die Lücke noch nicht bekannt war.
func gapFileRejected(j Job) bool {
	return j.ID != "" && j.State == "FINISH" && j.Partial && len(j.Parts) == 0 &&
		!strings.HasPrefix(j.SN, "PRUSA") && !strings.HasPrefix(j.SN, "MOON") &&
		strings.Contains(j.Note, "Datei abgelehnt: Plan ") && plausibleTime(j, jobPlan(j))
}

// otherPrint: Der Status nennt ausdrücklich einen anderen Auftrag.
func otherPrint(j Job, p Packet) bool {
	differs := func(a, b string) bool { return a != "" && b != "" && !strings.EqualFold(a, b) }
	return p.Task != "0" && j.Task != "0" && differs(p.Task, j.Task) || differs(p.Plate, j.Plate) || differs(p.File, j.File) ||
		j.Name != "Druckauftrag" && differs(p.Name, j.Name) || validMD5(p.MD5) && validMD5(j.MD5) && differs(p.MD5, j.MD5)
}

// resumesPrint: Der Drucker meldete nur kurz "bereit" und druckt am selben Stand weiter.
func resumesPrint(j Job, p Packet, t int64) bool {
	if j.ID == "" || active(j.State) || j.State == "FINISH" || j.State == "FAILED" || j.State == "UNKNOWN" || t-j.Last > gapLimit {
		return false
	}
	return (p.State == "RUNNING" || p.State == "PAUSE") && j.LossProgress > 5 && (p.Progress == nil || *p.Progress >= j.LossProgress) && !otherPrint(j, p)
}

// holdDrop hält einen Rücksprung des Fortschritts kurz zurück. Ein einzelner
// Ausreißer darf den Druck nicht teilen; bleibt er bestehen, ist es ein neuer.
// Rückgabe: Status verwerfen, sonst Beginn des bestätigten Rücksprungs (oder 0).
func (w *Watch) holdDrop(p *Packet, t int64) (bool, int64) {
	j := &w.job
	if w.dropAt == 0 {
		if j.State != "RUNNING" && j.State != "PAUSE" || p.State != "RUNNING" && p.State != "PAUSE" || p.Progress == nil || *p.Progress+5 >= j.Progress || t-j.Last > gapLimit || otherPrint(*j, *p) {
			return false, 0
		}
		w.dropAt, w.drop = t, *p
		return true, 0
	}
	if !active(j.State) || otherPrint(*j, *p) || p.State != "" && p.State != "RUNNING" && p.State != "PAUSE" || p.Progress != nil && *p.Progress+5 >= j.Progress {
		w.dropAt = 0
		return false, 0
	}
	if t-w.dropAt < dropHold {
		return true, 0
	}
	at, d := w.dropAt, w.drop
	w.dropAt = 0
	for _, v := range []struct{ to, from *string }{{&p.State, &d.State}, {&p.Name, &d.Name}, {&p.File, &d.File}, {&p.Plate, &d.Plate}, {&p.Task, &d.Task}, {&p.Nozzle, &d.Nozzle}, {&p.MD5, &d.MD5}} {
		if *v.to == "" {
			*v.to = *v.from
		}
	}
	if p.Progress == nil {
		p.Progress = d.Progress
	}
	if p.Remaining == nil {
		p.Remaining = d.Remaining
	}
	return false, at
}

// Bestätigung bei unklarem Ende. Der Originaleintrag bleibt für die Rücknahme erhalten.
const unconfirmedBucket = "unconfirmedJobs"

func unclearEnd(j Job) bool {
	return j.ID != "" && !active(j.State) && j.State != "FINISH" && j.State != "FAILED" && j.State != "" && j.Start > 0 && j.Last >= j.Start && !strings.HasPrefix(j.SN, "MOON")
}

// assumedEnd schätzt das nicht gesehene Druckende aus der letzten Restzeit.
func assumedEnd(j Job, jobs []Job, t int64) Job {
	from, limit := j.Last, t
	if j.Tracked && j.GapFrom > 0 && j.State != "UNKNOWN" {
		from, limit = j.GapFrom, j.Last // Drucker meldete sich danach bereits ohne Druck.
	}
	for _, o := range jobs {
		if o.SN == j.SN && o.ID != j.ID && o.Start >= from {
			limit = min(limit, o.Start)
		}
	}
	if j.Tracked && j.RemainingAt > 0 {
		end := max(from, min(limit, from+int64(j.Remaining)*60))
		j.GapProven += end - from
		if j.State == "UNKNOWN" {
			j.GapSeconds += end - from
		}
		j.Last = end
	}
	return j
}
func confirmPrintEnd(id string, finished bool) error {
	mu.Lock()
	defer mu.Unlock()
	jobs := rows[Job]("jobs")
	return db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte("jobs"))
		originals, e := tx.CreateBucketIfNotExists([]byte(unconfirmedBucket))
		if e != nil {
			return e
		}
		var j Job
		if b == nil || json.Unmarshal(b.Get([]byte(id)), &j) != nil || j.ID != id {
			return fmt.Errorf("Auftrag nicht verfügbar")
		}
		if !finished {
			raw := originals.Get([]byte(id))
			var old Job
			if !j.EndConfirmed || json.Unmarshal(raw, &old) != nil || old.ID != id {
				return fmt.Errorf("Keine Bestätigung vorhanden")
			}
			if marks := tx.Bucket([]byte(personalMarkBucket)); marks != nil {
				if e = marks.Delete([]byte(id)); e != nil {
					return e
				}
			}
			if e = originals.Delete([]byte(id)); e != nil {
				return e
			}
			j = old
		} else {
			if !unclearEnd(j) {
				return fmt.Errorf("Das Druckende ist bereits eindeutig")
			}
			for _, o := range jobs {
				if o.ID != j.ID && o.Start >= j.Last && o.Start-j.Last <= 300 && o.Partial && sameBambuFile(j, o) {
					return fmt.Errorf("Dieser Druck läuft im nächsten Eintrag weiter und würde sonst doppelt zählen")
				}
			}
			if e = originals.Put([]byte(id), encode(j)); e != nil {
				return e
			}
			j = assumedEnd(j, jobs, now())
			j.State, j.Partial, j.EndConfirmed = "FINISH", true, true
		}
		if e = b.Put([]byte(id), encode(j)); e != nil {
			return e
		}
		if w := fleet[j.SN]; w != nil && w.job.ID == id {
			w.job = j
		}
		return nil
	})
}

// silenceAction: Bei Funkstille während eines Drucks zuerst neu anfragen, dann neu verbinden.
func silenceAction(printing bool, silent, sinceRequest int64) string {
	if !printing || silent < 60 {
		return ""
	}
	if silent >= 100 {
		return "reconnect"
	}
	if sinceRequest >= 300 {
		return "request"
	}
	return ""
}
