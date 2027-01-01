package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

// LossParts holds the slicer plan of an interrupted print. It stays apart from
// Parts and LossPlanGrams, so medals, rankings and battles never see it. The
// statistics count it in proportion to the progress reached.
func lossDone(j Job) int {
	if j.LossProgress > 0 && j.LossProgress <= 100 {
		return j.LossProgress
	}
	return max(0, min(100, j.Progress))
}
func plausibleLoss(j Job, pred int64) bool {
	return plausibleTime(j, pred*int64(lossDone(j))/100)
}
func lossAmounts(j Job) (grams, meters float64) {
	plan := j.LossParts
	if len(plan) == 0 && strings.HasPrefix(j.SN, "PRUSA") && !strings.Contains(j.Note, "Datei abgelehnt") {
		plan = j.Parts
	}
	if j.State != "FAILED" {
		return 0, 0
	}
	done := float64(lossDone(j)) / 100
	for _, p := range plan {
		grams += p.Grams * done
		meters += p.Meters * done
	}
	return grams, meters
}
func bambuJob(j Job) bool {
	for _, p := range []string{"PRUSA", "MOON", "CREAL"} {
		if strings.HasPrefix(j.SN, p) {
			return false
		}
	}
	return j.SN != ""
}

// usageMissing: a finished print without material, or an interrupted Bambu print without a plan.
func usageMissing(j Job) bool {
	if j.ID == "" {
		return false
	}
	return j.State == "FINISH" && len(j.Parts) == 0 || j.State == "FAILED" && bambuJob(j) && len(j.LossParts) == 0 && lossDone(j) > 0
}
func usableParts(parts []Material) bool {
	var sum float64
	for _, p := range parts {
		if p.Grams < 0 || p.Meters < 0 || math.IsNaN(p.Grams) || math.IsNaN(p.Meters) || p.Grams >= 1e6 || p.Meters >= 1e6 {
			return false
		}
		sum += p.Grams + p.Meters
	}
	return sum > 0
}

// amendUsage stores material found later, for finished and for interrupted prints.
func amendUsage(id string, parts []Material, note string) error {
	if j := readJob(id); j.State != "FAILED" {
		return amend(id, parts, note, false)
	}
	mu.Lock()
	defer mu.Unlock()
	j := readJob(id)
	if !usageMissing(j) {
		return fmt.Errorf("Verbrauch wurde bereits erfasst")
	}
	j.LossParts, j.Note = parts, note
	if pred := planFromNote(note); pred > 0 {
		j.CachePlan = pred
	}
	if e := save("jobs", j.ID, j); e != nil {
		return e
	}
	if w := fleet[j.SN]; w != nil && w.job.ID == id {
		w.job = j
	}
	return nil
}

type pastPrint struct {
	ID, Name       string
	Start, Seconds int64
	Grams, Meters  float64
}
type printerFile struct {
	Path string
	Time int64
}
type usageChoices struct {
	Past  []pastPrint
	Files []printerFile
	Note  string
}
type usagePreview struct {
	Path     string
	Parts    []Material
	Plan     int64
	TimeFits bool
}

// expectedSeconds is the duration of the whole print, also for an interrupted one.
func expectedSeconds(j Job) int64 {
	if d := int64(lossDone(j)); j.State == "FAILED" && d > 0 {
		return j.Seconds * 100 / d
	}
	return j.Seconds
}

// pastPrints suggests earlier prints of the same printer, closest duration first.
// It is only a suggestion: different models can take equally long.
func pastPrints(j Job, jobs []Job) []pastPrint {
	want := expectedSeconds(j)
	sort.SliceStable(jobs, func(a, b int) bool {
		x, y := difference(jobs[a].Seconds, want), difference(jobs[b].Seconds, want)
		if x != y {
			return x < y
		}
		return jobs[a].Start > jobs[b].Start
	})
	out, seen := []pastPrint{}, map[string]bool{}
	for _, v := range jobs {
		if v.ID == j.ID || v.SN != j.SN || v.State != "FINISH" || v.Seconds <= 0 || v.Plausibility == "excluded" || v.Plausibility == "review" || !usableParts(v.Parts) {
			continue
		}
		p := pastPrint{ID: v.ID, Name: v.Name, Start: v.Start, Seconds: v.Seconds}
		for _, m := range v.Parts {
			p.Grams += m.Grams
			p.Meters += m.Meters
		}
		key := fmt.Sprintf("%s|%.1f|%.1f", v.Name, p.Grams, p.Meters)
		if seen[key] {
			continue
		}
		seen[key] = true
		if out = append(out, p); len(out) == 8 {
			break
		}
	}
	return out
}

// The last preview is kept for a moment, so confirming it does not read the file twice.
var previewMu sync.Mutex
var lastPreview struct {
	job   string
	at    time.Time
	value usagePreview
}

func choiceDevice(j Job) (Device, string, error) {
	mu.Lock()
	w := fleet[j.SN]
	var d Device
	if w != nil {
		d = w.d
	}
	mu.Unlock()
	if w == nil {
		return d, "", fmt.Errorf("Drucker nicht eingerichtet")
	}
	if d.FilePin == "" {
		return d, "", fmt.Errorf("Dateizugriff nicht eingerichtet")
	}
	code, e := protect(d.Secret, false)
	return d, code, e
}
func previewFile(j Job, file string) (usagePreview, error) {
	if !strings.HasPrefix(file, "/") || !safeFile(file) {
		return usagePreview{}, fmt.Errorf("Dateiname ungültig")
	}
	previewMu.Lock()
	defer previewMu.Unlock()
	if lastPreview.job == j.ID && lastPreview.value.Path == file && time.Since(lastPreview.at) < 10*time.Minute {
		return lastPreview.value, nil
	}
	d, code, e := choiceDevice(j)
	if e != nil {
		return usagePreview{}, e
	}
	c, _, e := files(d, code)
	if e != nil {
		return usagePreview{}, fmt.Errorf("FTPS · %s", reason(e))
	}
	defer c.Quit()
	m, note, e := loadMedia(c, file, j)
	if e != nil {
		return usagePreview{}, fmt.Errorf("FTPS · %s", reason(e))
	}
	if note != "" {
		return usagePreview{}, fmt.Errorf("%s", note)
	}
	if !usableParts(m.parts) {
		return usagePreview{}, fmt.Errorf("In dieser Datei stehen keine Verbrauchswerte für die gedruckte Platte.")
	}
	v := usagePreview{Path: file, Parts: m.parts, Plan: m.pred, TimeFits: timeMatches(expectedSeconds(j), m.pred)}
	lastPreview.job, lastPreview.at, lastPreview.value = j.ID, time.Now(), v
	return v, nil
}
func usageChoice(op string, d Device) (any, error) {
	j := readJob(d.Name)
	if !usageMissing(j) || !bambuJob(j) {
		return nil, fmt.Errorf("Für diesen Druck ist keine Auswahl nötig oder möglich.")
	}
	switch op {
	case "usagePreview":
		return previewFile(j, d.Secret)
	case "usageAssign":
		// "manuell" keeps the print out of rankings, here and in ItzStats Online.
		if id, ok := strings.CutPrefix(d.Secret, "job:"); ok {
			for _, p := range checkedJobs(rows[Job]("jobs"), time.Now()) {
				if p.ID == id && p.ID != j.ID && p.SN == j.SN && p.State == "FINISH" && p.Plausibility != "excluded" && p.Plausibility != "review" && usableParts(p.Parts) {
					return true, amendUsage(j.ID, append([]Material(nil), p.Parts...), withPlan("Manuell zugeordnet · wie „"+p.Name+"“", p.CachePlan))
				}
			}
			return nil, fmt.Errorf("Früherer Druck nicht gefunden")
		}
		file, ok := strings.CutPrefix(d.Secret, "file:")
		if !ok {
			return nil, fmt.Errorf("Auswahl ungültig")
		}
		v, e := previewFile(j, file)
		if e != nil {
			return nil, e
		}
		return true, amendUsage(j.ID, v.Parts, withPlan("Manuell zugeordnet · "+file[strings.LastIndex(file, "/")+1:], v.Plan))
	}
	out := usageChoices{Past: pastPrints(j, checkedJobs(rows[Job]("jobs"), time.Now())), Files: []printerFile{}}
	device, code, e := choiceDevice(j)
	if e != nil {
		out.Note = e.Error()
		return out, nil
	}
	c, _, e := files(device, code)
	if e != nil {
		out.Note = "FTPS · " + reason(e)
		return out, nil
	}
	defer c.Quit()
	r := inventory(c, j)
	for _, f := range r.Names {
		out.Files = append(out.Files, printerFile{f, r.Times[f]})
	}
	if len(out.Files) == 0 {
		out.Note = "Auf dem Drucker sind keine lesbaren Druckdateien."
	}
	return out, nil
}
