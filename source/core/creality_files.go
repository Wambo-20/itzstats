package main

// The printer knows what the slicer estimated for its files, but never streams it.
// It only answers with a list of all files, so it is asked once per print, not polled.
// Creality documents none of this. Field names follow the public projects
// ha_creality_ws (issue 122) and filament-tracker; this implementation is independent.
// Anything missing or implausible leaves the print as it was.
import (
	"encoding/json"
	"math"
	"path"
	"strconv"
	"strings"
)

const (
	// About 150 KiB for 200 files. Without room for it a full printer would lose its connection.
	crealityMaxMessage = 16 << 20
	// A plan that arrives after the last status still belongs to the print that just ended.
	crealityPlanLate = 600
)

// Replaced in tests. The next status after this many seconds triggers another attempt.
var crealityAskAfter int64 = 30

// Some models answer the short request, others only the combined one of the stock app.
var crealityFileRequests = []string{
	`{"method":"get","params":{"reqGcodeFile":1}}`,
	`{"method":"get","params":{"reqGcodeFile":1,"reqGcodeList":1,"reqHistory":1,"reqElapseVideoList":1,"reqPrintObjects":1,"reqMaterialBoxsInfo":1}}`,
	`{"method":"get","params":{"reqGcodeFile":1}}`,
}

type crealityPlan struct {
	job     string // A file can be sliced again under the same name, so a plan serves one print.
	seconds int64
	parts   []Material
}

func (f crealityFrame) fileList() []crealityFrame {
	for _, k := range []string{"retGcodeFileInfo2", "retGcodeFileInfo"} {
		raw := f[k]
		delete(f, k)
		var items []json.RawMessage
		if len(raw) == 0 || json.Unmarshal(raw, &items) != nil {
			continue
		}
		list := []crealityFrame{}
		for _, item := range items {
			var entry crealityFrame
			if json.Unmarshal(item, &entry) == nil && entry != nil {
				list = append(list, entry)
			}
		}
		if len(list) > 0 {
			delete(f, "retGcodeFileInfo")
			return list
		}
	}
	return nil
}

func (f crealityFrame) text(k string) string {
	var s string
	if json.Unmarshal(f[k], &s) != nil {
		return strings.TrimSpace(string(f[k]))
	}
	return strings.TrimSpace(s)
}

// The full path wins. A bare name only counts when exactly one file carries it.
func crealityFind(list []crealityFrame, job, file string) (crealityPlan, bool) {
	if file == "" {
		return crealityPlan{}, false
	}
	var byName []crealityFrame
	for _, entry := range list {
		if entry.text("path") == file {
			return crealityReadPlan(entry, job), true
		}
		if entry.text("name") == path.Base(file) {
			byName = append(byName, entry)
		}
	}
	if len(byName) != 1 {
		return crealityPlan{}, false
	}
	return crealityReadPlan(byName[0], job), true
}

func crealityReadPlan(entry crealityFrame, job string) crealityPlan {
	p := crealityPlan{job: job}
	if n, ok := entry.num("timeCost", 31*86400); ok && n >= 1 {
		p.seconds = int64(n)
	}
	split := func(k, sep string) []string {
		var out []string
		if v := entry.text(k); v != "" && v != "null" {
			for _, x := range strings.Split(v, sep) {
				out = append(out, strings.TrimSpace(x))
			}
		}
		return out
	}
	weights := strings.ReplaceAll(entry.text("filamentWeight"), ";", ",")
	types, colors := split("material", ";"), split("materialColors", ";")
	var total float64
	var parts []Material
	values := strings.Split(weights, ",")
	for i, v := range values {
		g, e := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if e != nil || math.IsNaN(g) || g < 0 || g > 50000 {
			return p
		}
		if g == 0 {
			continue
		}
		m := Material{ID: strconv.Itoa(i + 1), Type: "Unbekannt", Grams: g}
		// Names and colours are only assigned when they clearly match the weights.
		if len(types) == len(values) {
			m.Type = crealityType(types[i])
		} else if len(types) == 1 {
			m.Type = crealityType(types[0])
		}
		if len(colors) == len(values) {
			m.Color = crealityColor(colors[i])
		}
		total += g
		parts = append(parts, m)
	}
	if total > 0 && total <= 50000 {
		p.parts = parts
	}
	return p
}

func crealityType(v string) string {
	if v = safeFilamentText(v); v == "" {
		return "Unbekannt"
	}
	return v
}

// The filament box writes colours with a leading zero, as in #0FF6A13.
func crealityColor(v string) string {
	if len(v) == 8 && strings.HasPrefix(v, "#0") {
		v = "#" + v[2:]
	}
	return filamentColor(v)
}

// Weights are the slicer estimate, as with other brands, and are booked only when the
// print succeeded. The length stays the one the printer measured.
func (p crealityPlan) apply(j Job, t int64) (Job, bool) {
	if p.job == "" || p.job != j.ID {
		return j, false
	}
	changed := false
	if !active(j.State) && t-j.Last > crealityPlanLate {
		return j, false
	}
	if p.seconds > 0 && j.CachePlan != p.seconds {
		j.CachePlan = p.seconds
		changed = true
	}
	if active(j.State) && len(j.RunParts) == 0 && len(p.parts) > 0 {
		j.RunParts = append([]Material(nil), p.parts...)
		changed = true
	}
	if j.State != "FINISH" || len(p.parts) == 0 || plannedGrams(j.Parts) > 0 {
		return j, changed
	}
	var meters, grams float64
	for _, m := range j.Parts {
		meters += m.Meters
	}
	for _, m := range p.parts {
		grams += m.Grams
	}
	parts := append([]Material(nil), p.parts...)
	for i := range parts {
		parts[i].Meters = meters * parts[i].Grams / grams
	}
	j.Parts = parts
	j.Note = "Creality · Gewicht laut Slicer"
	if meters > 0 {
		j.Note += " · Länge vom Drucker gemeldet"
	}
	return j, true
}

type crealityAsk struct {
	job   string
	tries int
	last  int64
}

// Asks at the start of a print and gives up after three attempts.
func (a *crealityAsk) next(j Job, p crealityPlan, t int64) string {
	ended := j.State == "FINISH" && j.CachePlan == 0 && t-j.Last <= crealityPlanLate
	if j.ID == "" || (!active(j.State) && !ended) {
		return ""
	}
	if a.job != j.ID {
		*a = crealityAsk{job: j.ID}
	}
	if p.job == j.ID || a.tries >= len(crealityFileRequests) || (a.tries > 0 && t-a.last < crealityAskAfter) {
		return ""
	}
	a.tries++
	a.last = t
	return crealityFileRequests[a.tries-1]
}
