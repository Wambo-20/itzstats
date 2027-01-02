package main

import (
	"fmt"
	"strings"
	"time"
)

// Hidden medals 83 to 112. Only prints from this day on count, so that nobody earns them with old prints.
var storyStart = [3]int{2027, 1, 3}

const itzDesigner = "682904995"

// The name a print goes by, from every source that may carry it.
func printNamed(j Job, word string) bool {
	all := j.Name + " " + j.File
	if m := jobMakerWorld(j); m != nil {
		all += " " + m.Title
	}
	return strings.Contains(strings.ToLower(all), word)
}

// Used filament whose type or slicer profile carries one of the words, each as a word of its own.
func filamentNamed(j Job, words ...string) bool {
	for _, p := range j.Parts {
		if p.Grams <= 0 && p.Meters <= 0 {
			continue
		}
		for _, f := range strings.FieldsFunc(strings.ToLower(p.Type+" "+p.Profile), func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') }) {
			for _, w := range words {
				if f == w {
					return true
				}
			}
		}
	}
	return false
}

// Support filament is a type of its own in the slicers, for example PLA-S.
func supportFilament(j Job) bool {
	for _, p := range j.Parts {
		if t := usableType(p); t == "pla-s" || t == "pa-s" {
			return true
		}
	}
	return filamentNamed(j, "support", "pva", "bvoh", "hips")
}

func printedWith(j Job, nozzle string) bool {
	n := j.NozzlePlan
	if n == "" {
		n = j.Nozzle
	}
	return nozzleSizes(n) == nozzle
}

func onlyWhite(j Job) bool {
	for _, p := range j.Parts {
		c := usableColor(p)
		if c == "" {
			return false
		}
		var r, g, b int
		fmt.Sscanf(c, "%02x%02x%02x", &r, &g, &b)
		if min(r, g, b) < 235 || max(r, g, b)-min(r, g, b) > 12 {
			return false
		}
	}
	return len(j.Parts) > 0
}

func printerBrand(sn string) string {
	for _, b := range []string{"PRUSA", "MOON", "CREAL"} {
		if strings.HasPrefix(sn, b) {
			return b
		}
	}
	return "BAMBU"
}

func storyAwards(jobs []Job, t time.Time, unlock func(int, int64)) {
	loc := t.Location()
	start := time.Date(storyStart[0], time.Month(storyStart[1]), storyStart[2], 0, 0, 0, 0, loc).Unix()
	const halfYear = 182 * 86400
	seen, count := map[string]bool{}, map[int]int{}
	lastModel, printerSince, printerDone := map[string]int64{}, map[string]int64{}, map[string]bool{}
	minutes, designers, brands := map[int64]map[string]bool{}, map[int64]map[string]bool{}, map[int64]map[string]bool{}
	saturdays, own := map[int64]bool{}, map[string]bool{}
	var firstPrint int64
	white := 0
	ten := func(id int, at int64) {
		if count[id]++; count[id] >= 10 {
			unlock(id, at)
		}
	}
	add := func(m map[int64]map[string]bool, key int64, v string) int {
		if m[key] == nil {
			m[key] = map[string]bool{}
		}
		m[key][v] = true
		return len(m[key])
	}
	for _, j := range jobs {
		if j.Last <= 0 || j.Last > t.Unix() || j.Plausibility == "excluded" || j.State != "FINISH" && j.State != "FAILED" {
			continue
		}
		if j.ID != "" {
			if seen[j.ID] {
				continue
			}
			seen[j.ID] = true
		}
		begin := j.Start
		if begin <= 0 || begin > j.Last {
			begin = j.Last
		}
		if j.SN != "" && (printerSince[j.SN] == 0 || begin < printerSince[j.SN]) {
			printerSince[j.SN] = begin
		}
		now := j.Last >= start
		if now && j.Start > 0 && j.Start <= j.Last {
			// A Saturday evening lasts until two in the morning.
			s := time.Unix(j.Start, 0).In(loc)
			if s.Weekday() == time.Saturday && s.Hour() >= 22 {
				saturdays[day(s)] = true
			} else if s.Weekday() == time.Sunday && s.Hour() < 2 {
				saturdays[day(s)-1] = true
			}
			if len(saturdays) >= 5 {
				unlock(104, j.Last)
			}
		}
		if j.State == "FAILED" {
			if now {
				white = 0
				if max(j.Progress, j.LossProgress) == 50 {
					unlock(102, j.Last)
				}
			}
			continue
		}
		model := challengeModel(j)
		before := lastModel[model]
		if model != "" {
			lastModel[model] = j.Last
		}
		if firstPrint == 0 {
			firstPrint = j.Last
		}
		maiden := j.SN != "" && !printerDone[j.SN]
		if j.SN != "" {
			printerDone[j.SN] = true
		}
		if !now {
			continue
		}
		when := time.Unix(j.Last, 0).In(loc)
		// Earlier prints only serve as the past here: the print that earns the medal is a new one.
		if model != "" && before > 0 && begin-before >= halfYear {
			unlock(108, j.Last)
		}
		if maiden && printerSince[j.SN]-firstPrint >= halfYear {
			unlock(106, j.Last)
		}
		if printNamed(j, "benchy") {
			ten(83, j.Last)
		}
		if printNamed(j, "gridfinity") {
			ten(84, j.Last)
		}
		if printedWith(j, "0.2") {
			ten(85, j.Last)
		}
		if printedWith(j, "0.8") {
			ten(86, j.Last)
		}
		if j.PersonalLabel == "test" {
			ten(100, j.Last)
		}
		if j.SN != "" {
			if add(minutes, j.Last/60, j.SN) >= 2 {
				unlock(89, j.Last)
			}
			if add(brands, day(when), printerBrand(j.SN)) >= 2 {
				unlock(101, j.Last)
			}
		}
		if when.Hour() == 12 && when.Minute() == 34 {
			unlock(93, j.Last)
		}
		if when.Month() == time.November && when.Day() == 11 {
			unlock(111, j.Last)
		}
		if j.Start > 0 && j.Last > j.Start && j.Last-j.Start < 30*86400 {
			_, a := time.Unix(j.Start, 0).In(loc).Zone()
			_, b := when.Zone()
			if a != b {
				unlock(103, j.Last)
			}
		}
		if m := jobMakerWorld(j); m != nil && m.DesignerUserId != "" {
			if add(designers, day(when), m.DesignerUserId) >= 5 {
				unlock(92, j.Last)
			}
			if m.DesignerUserId == itzDesigner {
				if observedTime(j) && j.Seconds >= 8*3600 {
					unlock(109, j.Last)
				}
				if m.DesignModelId != "" {
					if own[m.DesignModelId] = true; len(own) >= 10 {
						unlock(110, j.Last)
					}
				}
			}
		}
		if observedTime(j) {
			// From the first layer to the end, warming up does not count.
			whole := j.Last - j.Start - j.PreparationSeconds
			if j.CachePlan >= 3600 && whole*2 >= j.CachePlan*3 {
				unlock(90, j.Last)
			}
			if whole-j.Seconds >= 8*3600 {
				unlock(91, j.Last)
			}
		}
		if !reliableMaterial(j) {
			white = 0
			continue
		}
		if onlyWhite(j) {
			if white++; white >= 10 {
				unlock(88, j.Last)
			}
		} else {
			white = 0
		}
		if filamentNamed(j, "tpu", "tpe") {
			ten(87, j.Last)
		}
		if filamentNamed(j, "cf", "carbon") {
			unlock(94, j.Last)
		}
		if filamentNamed(j, "wood", "holz") {
			unlock(95, j.Last)
		}
		if filamentNamed(j, "silk") {
			ten(96, j.Last)
		}
		if supportFilament(j) {
			unlock(97, j.Last)
		}
		grams, meters := knownGrams(j), 0.0
		for _, p := range j.Parts {
			if p.Meters <= 0 {
				meters = 0
				break
			}
			meters += p.Meters
		}
		if grams > 0 && grams < 20 && observedTime(j) && j.Seconds >= 5*3600 {
			unlock(98, j.Last)
		}
		if grams >= 100 && j.CachePlan > 0 && j.CachePlan < 90*60 {
			unlock(99, j.Last)
		}
		if grams >= 66.55 && grams < 66.65 {
			unlock(105, j.Last)
		}
		if grams >= 40.35 && grams < 40.45 {
			unlock(112, j.Last)
		}
		if meters >= 10.95 && meters < 11.05 {
			unlock(107, j.Last)
		}
	}
}

// The second prank: the message claims that a medal is missing, its link leads straight to it.
const lostTitle = "Fehler 404"
const lostText = "Diese Medaille wurde nicht gefunden. Entweder wurde sie gelöscht oder es hat sie nie gegeben. Bitte versuch es noch einmal."

// lostMedal reports whether the pin was earned just now, found later it is an ordinary one.
func lostMedal(pin Pin, t time.Time) bool {
	return pin.Goal == 112 && pin.Date > t.Add(-24*time.Hour).Unix()
}
