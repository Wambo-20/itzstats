package main

// Auswertung der Anycubic-Auftragsliste. Diese Datei stellt bewusst keine
// Verbindung her und enthält keine Zugangsdaten oder Kennungen des Herstellers.

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// anyText nimmt Zahl oder Text an; beides kommt für dasselbe Feld vor.
type anyText string

func (v *anyText) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*v = anyText(strings.TrimSpace(s))
		return nil
	}
	var n json.Number
	if json.Unmarshal(b, &n) == nil {
		*v = anyText(n.String())
	}
	return nil
}
func anycubicFinite(n, max float64) bool {
	return n >= 0 && n <= max && !math.IsNaN(n) && !math.IsInf(n, 0)
}
func (v anyText) number(max float64) (float64, bool) {
	n, e := strconv.ParseFloat(string(v), 64)
	return n, e == nil && anycubicFinite(n, max)
}
func (v anyText) seconds() int64 {
	n, ok := v.number(1e11)
	if !ok {
		return 0
	}
	return int64(n)
}

// anyNested liest ein Objekt, das direkt oder als JSON-Text geliefert wird.
func anyNested(raw json.RawMessage, v any) bool {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		raw = json.RawMessage(s)
	}
	raw = bytes.TrimSpace(raw)
	return len(raw) > 0 && raw[0] == '{' && json.Unmarshal(raw, v) == nil
}

type anycubicOrder struct {
	ID          anyText `json:"id"`
	Printer     anyText `json:"printer_id"`
	Name        string  `json:"gcode_name"`
	PrintStatus anyText `json:"print_status"`
	Reason      anyText `json:"reason"`
	Pause       anyText `json:"pause"`
	Created     anyText `json:"create_time"`
	Start       anyText `json:"start_time"`
	End         anyText `json:"end_time"`
	// print_time auf dieser Ebene ist nachweislich oft falsch und fehlt hier absichtlich.
	Settings    json.RawMessage `json:"settings"`
	SliceParam  json.RawMessage `json:"slice_param"`
	SliceResult json.RawMessage `json:"slice_result"`
}
type anycubicSettings struct {
	Minutes  anyText `json:"print_time"`
	Remain   anyText `json:"remain_time"`
	Supplies anyText `json:"supplies_usage"` // Millimeter, vom Drucker gemeldet
	Progress anyText `json:"progress"`
}
type anycubicPaint struct {
	Material string    `json:"material_type"`
	Grams    anyText   `json:"filament_used"`
	Color    []float64 `json:"paint_color"`
}
type anycubicPlan struct {
	Type   string          `json:"filament_type"`
	Nozzle json.RawMessage `json:"nozzle_diameter"`
	Paints []anycubicPaint `json:"paint_infos"`
}

// anycubicOrders liest die Liste einzeln, damit ein defekter Eintrag die übrigen nicht verhindert.
func anycubicOrders(raw []byte) ([]anycubicOrder, error) {
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil || list == nil {
		return nil, fmt.Errorf("Anycubic-Auftragsliste ungültig")
	}
	out := []anycubicOrder{}
	for _, item := range list {
		var o anycubicOrder
		if json.Unmarshal(item, &o) == nil && o.ID != "" && o.Printer != "" {
			out = append(out, o)
		}
	}
	return out, nil
}

func anycubicIdentity(printer string) string {
	h := sha256.Sum256([]byte("anycubic:" + printer))
	return fmt.Sprintf("ANYC%x", h[:10])
}

func anycubicName(s string) string {
	s = path.Base(strings.ReplaceAll(strings.TrimSpace(s), "\\", "/"))
	for _, suffix := range []string{".gcode", ".3mf"} {
		if strings.HasSuffix(strings.ToLower(s), suffix) {
			s = s[:len(s)-len(suffix)]
		}
	}
	if s == "" || s == "." || s == "/" {
		return "Druckauftrag"
	}
	return s
}

var anycubicPlanRE = regexp.MustCompile(`^(?:(\d{1,3})d)?\s*(?:(\d{1,4})h)?\s*(?:(\d{1,4})m)?\s*(?:(\d{1,5})s)?$`)

func anycubicPlanSeconds(s string) int64 {
	m := anycubicPlanRE.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0
	}
	n := int64(0)
	for i, unit := range []int64{86400, 3600, 60, 1} {
		v, _ := strconv.ParseInt(m[i+1], 10, 64)
		n += v * unit
	}
	return n
}

// Gramm je Millimeter für 1,75-mm-Filament; 0 bei unbekanntem Material.
func anycubicWeight(material string) float64 {
	m := strings.ToUpper(strings.TrimSpace(material))
	for _, d := range []struct {
		name    string
		density float64
	}{{"PLA", 1.24}, {"PETG", 1.27}, {"ABS", 1.04}, {"ASA", 1.07}, {"TPU", 1.21}, {"PA", 1.14}, {"PC", 1.20}} {
		// Verbundwerkstoffe wie PLA-CF haben eine andere Dichte und bleiben offen.
		if m == d.name || (strings.HasPrefix(m, d.name) && strings.Trim(m[len(d.name):], "+ ") == "") {
			return math.Pi * 1.75 * 1.75 / 4 / 1000 * d.density
		}
	}
	return 0
}
func anycubicColor(c []float64) string {
	if len(c) < 3 {
		return ""
	}
	for _, v := range c[:3] {
		if !anycubicFinite(v, 255) {
			return ""
		}
	}
	return fmt.Sprintf("#%02X%02X%02X", int(c[0]), int(c[1]), int(c[2]))
}

// anycubicParts teilt die gemessene Länge nach dem Slicerplan auf. Die Summe ist
// gemessen, die Aufteilung auf mehrere Farben nur geschätzt.
func anycubicParts(plan anycubicPlan, mm float64) ([]Material, string) {
	parts, weights := []Material{}, []float64{}
	planned, known := 0.0, true
	for _, p := range plan.Paints {
		g, ok := p.Grams.number(1e6)
		if !ok || g <= 0 {
			continue
		}
		t := strings.TrimSpace(p.Material)
		if t == "" || len(t) > 60 {
			t = "Unbekannt"
		}
		w := anycubicWeight(t)
		if w == 0 {
			known = false
		} else {
			planned += g / w
		}
		parts = append(parts, Material{ID: strconv.Itoa(len(parts) + 1), Type: t, Color: anycubicColor(p.Color), Grams: g})
		weights = append(weights, w)
	}
	if len(parts) > 0 {
		if !known {
			if len(parts) == 1 {
				parts[0].Meters = mm / 1000
			}
			return parts, "Gewicht laut Slicer"
		}
		for i := range parts {
			length := parts[i].Grams / weights[i]
			if mm > 0 {
				length *= mm / planned
			}
			parts[i].Meters = length / 1000
			parts[i].Grams = length * weights[i]
		}
		if mm <= 0 {
			return parts, "Verbrauch laut Slicer"
		}
		if len(parts) > 1 {
			return parts, "Verbrauch gemessen, Aufteilung auf Farben geschätzt"
		}
		return parts, "Verbrauch gemessen"
	}
	if mm <= 0 {
		return nil, "Verbrauch unbekannt"
	}
	// Ohne Plan, etwa bei direkt am Drucker gestarteten Aufträgen, ist nur die Gesamtlänge sicher.
	kinds := map[string]bool{}
	t := ""
	for _, v := range strings.FieldsFunc(plan.Type, func(r rune) bool { return r == ';' || r == ',' }) {
		if v = strings.TrimSpace(v); v != "" {
			kinds[v] = true
			t = v
		}
	}
	if len(kinds) != 1 || len(t) > 60 {
		return []Material{{ID: "gesamt", Type: "Unbekannt / gemischt", Meters: mm / 1000}}, "Länge gemessen, Gewicht unbekannt"
	}
	w := anycubicWeight(t)
	if w == 0 {
		return []Material{{ID: "gesamt", Type: t, Meters: mm / 1000}}, "Länge gemessen, Gewicht unbekannt"
	}
	return []Material{{ID: "gesamt", Type: t, Grams: mm * w, Meters: mm / 1000}}, "Verbrauch gemessen"
}

func anycubicFailure(reason string) string {
	switch reason {
	case "10601":
		return "Vom Nutzer abgebrochen"
	case "10115":
		return "Druckdatei nicht lesbar"
	case "10105":
		return "Download der Druckdatei gescheitert"
	case "10607":
		return "Zwangsweise beendet"
	}
	return "Abgebrochen oder fehlgeschlagen"
}

// anycubicJob übersetzt einen Auftrag ab dem Zeitpunkt since. false heißt: überspringen, bisherigen Stand behalten.
func anycubicJob(sn string, since int64, o anycubicOrder, current int64) (Job, bool) {
	id, printer := string(o.ID), string(o.Printer)
	if id == "" || id == "-1" || id == "0" || len(id) > 128 || len(o.Name) > 1024 || anycubicIdentity(printer) != sn {
		return Job{}, false
	}
	// start_time kann nachträglich erscheinen. Die Kennung hängt deshalb an create_time.
	begin := o.Start.seconds()
	stamp := o.Created.seconds()
	if stamp == 0 {
		stamp = begin
	}
	if begin == 0 {
		begin = stamp
	}
	if begin <= 0 || begin > current+300 || stamp > current+300 || begin < since {
		return Job{}, false
	}
	hash := sha256.Sum256([]byte("anycubic:" + printer + ":" + id))
	j := Job{ID: fmt.Sprintf("%013d-%x-%s", stamp, hash[:6], sn), SN: sn, Task: id, Name: anycubicName(o.Name), File: o.Name, Start: begin, Last: max(current, begin)}
	switch o.PrintStatus {
	case "1":
		j.State = "RUNNING"
		if o.Pause != "" && o.Pause != "0" {
			j.State = "PAUSE"
		}
	case "2":
		j.State = "FINISH"
	case "3":
		j.State = "FAILED"
	case "4", "5", "6", "7", "9":
		j.State = "PREPARE"
	default:
		return Job{}, false
	}
	var s anycubicSettings
	var plan anycubicPlan
	var result struct {
		Time string `json:"print_time"`
	}
	hasSettings := anyNested(o.Settings, &s)
	anyNested(o.SliceParam, &plan)
	if anyNested(o.SliceResult, &result) {
		j.CachePlan = anycubicPlanSeconds(result.Time)
	}
	j.NozzlePlan = nozzleJSON(plan.Nozzle)
	mm, _ := s.Supplies.number(1e9)
	minutes, timed := s.Minutes.number(365 * 1440)
	progress, _ := s.Progress.number(100)
	seconds := int64(0)
	if timed {
		seconds = int64(minutes * 60)
	}
	end := o.End.seconds()
	hasEnd := end >= begin && end <= current+300
	if !active(j.State) {
		if hasEnd {
			j.Last = end
		} else {
			j.Last = min(begin+seconds, max(current, begin))
			j.Partial = true
		}
	}
	// Vor Druckbeginn abgebrochene Aufträge melden Zeit und Fortschritt des vorigen Drucks.
	if j.State == "PREPARE" || (j.State == "FAILED" && (!hasSettings || mm <= 0)) {
		seconds, progress = 0, 0
	}
	j.Seconds = min(seconds, j.Last-begin)
	j.Progress = int(progress)
	if active(j.State) {
		if n, ok := s.Remain.number(20160); ok && j.State != "PREPARE" {
			j.Remaining, j.RemainingAt = int(n), current
		}
		j.Note = "Anycubic · Auftrag läuft"
		return j, true
	}
	j.PreparationSeconds = j.Last - begin - j.Seconds
	if j.State == "FAILED" {
		j.Note = "Anycubic · " + anycubicFailure(string(o.Reason))
		if j.Progress > 0 {
			planned, _ := anycubicParts(plan, 0)
			j.LossPlanGrams, j.LossProgress = plannedGrams(planned), j.Progress
		}
		return j, true
	}
	j.Progress = 100
	if !timed || minutes <= 0 {
		j.Partial = true
		j.PreparationSeconds = 0
	}
	var note string
	j.Parts, note = anycubicParts(plan, mm)
	j.Note = "Anycubic · " + note
	return j, true
}
