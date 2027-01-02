package main

import (
	"embed"
	"encoding/base64"
	"fmt"
	"sort"
	"time"
)

//go:embed pins/*.webp
var pinArt embed.FS

type Pin struct {
	Goal, Value float64
	Date        int64
 Target float64 `json:",omitempty"`
 End int64 `json:",omitempty"`
 Unit string `json:",omitempty"`
	Name string `json:",omitempty"`
	Rule string `json:",omitempty"`
	Year int `json:",omitempty"` // calendar year of a yearly medal, engraved in its enamel
}
type Category struct {
	Key, Title, Unit string
	Pins             []Pin
}
type Collection struct {
	Year          int
	Categories    []Category
	Earned, Total int
}
type goalSet struct {
	key, title, unit string
	goals            []float64
}

var goals = []goalSet{
	{"streak", "Druckserie", "Tage", []float64{3, 7, 14, 30, 60, 100, 180, 365}},
	{"distance", "Filamentstrecke", "km", []float64{1, 2, 5, 10, 20, 50, 100, 250}},
	{"weight", "Filamentgewicht", "kg", []float64{1, 2, 5, 10, 20, 50, 100, 250}},
	{"prints", "Erfolgreiche Drucke", "Drucke", []float64{1, 10, 50, 100, 250, 500, 1000, 5000}},
	{"time", "Druckzeit", "h", []float64{24, 100, 250, 500, 1000, 2500, 5000, 10000}},
	{"marathon", "Marathondruck", "h", []float64{6, 12, 24, 36, 48, 72, 96, 120}},
}

// Stages of the shared journey in itzStats Online, in kilometres.
var stageNames = map[int]string{100: "Grenze zum Weltraum", 400: "Höhe der Raumstation ISS", 1230: "Einmal den Rhein entlang", 2850: "Die ganze Donau", 20000: "Halb um die Erde"}

// withStages adds the earned stages to the lifetime collection. Without any, nothing hints at them.
func withStages(list []Collection, pins []Pin) []Collection {
	if len(pins) == 0 {
		return list
	}
	for i := range list {
		if list[i].Year == 0 {
			list[i].Categories = append(list[i].Categories, Category{Key: "stage", Title: "Gemeinsame Reise", Unit: "km", Pins: pins})
			list[i].Total += len(pins)
			list[i].Earned += len(pins)
		}
	}
	return list
}

func pinImage(key string) (string, error) {
	known := key == "secret" || key == "secretnew" || key == "lifetime" || key == "years"
	for _, g := range goals {
		known = known || key == g.key || key == "year-"+g.key
	}
	for km := range stageNames {
		known = known || key == fmt.Sprintf("stage-%d", km)
	}
	for _, a := range specialAwards {
		known = known || key == fmt.Sprintf("special-%g", a.Goal)
	}
	for i := 1; i <= 112; i++ {
		known = known || (i <= 13 && key == fmt.Sprintf("monthly-%d", i)) || (i >= 23 && key == fmt.Sprintf("secret-%d", i))
	}
	if !known {
		return "", fmt.Errorf("Kategorie unbekannt")
	}
	b, e := pinArt.ReadFile("pins/" + key + ".webp")
	if e != nil {
		return "", e
	}
	return "data:image/webp;base64," + base64.StdEncoding.EncodeToString(b), nil
}
// From this day on a single print earns only one marathon medal of the lifetime collection: the
// highest stage it reaches. Earlier prints keep every stage below as well, so nobody loses a medal.
// The yearly collection always grants all stages.
var marathonSingly = time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC).Unix()

func collections(jobs []Job, t time.Time) []Collection {
 jobs=awardJobs(jobs,t)
	const firstYear = 2027
	years := map[int]bool{max(t.Year(), firstYear): true}
	for _, j := range jobs {
		if j.State == "FINISH" && j.Last > 0 && j.Last <= t.Unix() {
			y := time.Unix(j.Last, 0).In(t.Location()).Year()
			if y >= firstYear {
				years[y] = true
			}
		}
	}
	yy := []int{}
	for y := range years {
		yy = append(yy, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(yy)))
	yy = append(yy, 0)
	sorted := append([]Job(nil), jobs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Last < sorted[j].Last })
	out := []Collection{}
	for _, year := range yy {
 if year==0 {out=append(out, monthlyCollection(sorted,t))}
		c := Collection{Year: year}
		vals := make([]float64, len(goals))
		for _, g := range goals {
			a := Category{Key: g.key, Title: g.title, Unit: g.unit}
			for _, n := range g.goals {
				a.Pins = append(a.Pins, Pin{Goal: n, Year: year})
			}
			if year == 0 {
				a.Pins = append(a.Pins, Pin{Goal: map[string]float64{"streak": 730, "distance": 1000, "weight": 1000, "prints": 10000, "time": 50000, "marathon": 168}[g.key]})
			}
			c.Categories = append(c.Categories, a)
		}
		var prevDay int64 = -1
		streak := 0
		for _, j := range sorted {
			if j.State != "FINISH" || j.Last <= 0 || j.Last > t.Unix() {
				continue
			}
			when := time.Unix(j.Last, 0).In(t.Location())
			if year != 0 && when.Year() != year {
				continue
			}
			d := day(when)
			if d != prevDay {
				if d == prevDay+1 {
					streak++
				} else {
					streak = 1
				}
				prevDay = d
			}
			vals[0] = max(vals[0], float64(streak))
			for _, p := range j.Parts {
				if p.Meters > 0 {
					vals[1] += p.Meters / 1000
				}
				if p.Grams > 0 {
					vals[2] += p.Grams / 1000
				}
			}
			vals[3]++
			single := 0.0
			if j.Seconds > 0 {
				vals[4] += float64(j.Seconds) / 3600
				// Count only recorded running seconds; unobserved gaps are not added.
				if j.Plausibility != "review" {
					single = float64(j.Seconds) / 3600
					vals[5] = max(vals[5], single)
				}
			}
			for i := range c.Categories {
				pins := c.Categories[i].Pins
				singly := year == 0 && c.Categories[i].Key == "marathon" && j.Last >= marathonSingly
				for k := range pins {
					p := &pins[k]
					reached := vals[i]+1e-9 >= p.Goal
					if singly {
						reached = single+1e-9 >= p.Goal && (k+1 == len(pins) || single+1e-9 < pins[k+1].Goal)
					}
					if p.Date == 0 && reached {
						p.Date = j.Last
					}
				}
			}
		}
		for i := range c.Categories {
			for k := range c.Categories[i].Pins {
				p := &c.Categories[i].Pins[k]
				p.Value = vals[i]
				c.Total++
				if p.Date > 0 {
					c.Earned++
				}
			}
		}
		if year == 0 {
			secret := secretAwards(sorted, t)
			c.Categories = append(c.Categories, secret)
			c.Total += len(secret.Pins)
			for _, pin := range secret.Pins { if pin.Date > 0 { c.Earned++ } }
		}
		out = append(out, c)
	}
	return withSpecials(out)
}
