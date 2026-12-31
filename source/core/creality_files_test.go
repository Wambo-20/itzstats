package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestCrealitySlicerPlan(t *testing.T) {
	list := func(s string) []crealityFrame {
		f, _ := crealityFields([]byte(s))
		l := f.fileList()
		if len(f) != 0 {
			t.Fatal("list must not stay in the telemetry")
		}
		return l
	}
	l := list(`{"retGcodeFileInfo2":[7,{"name":"a.gcode","path":"/x/a.gcode","timeCost":100},{"name":"a.gcode","path":"/y/a.gcode","timeCost":"4300","material":"PLA;PETG;ABS","materialColors":"#0FF6A13;#ffffff;#000000","filamentWeight":"8.0, 2.0, 0.00"}]}`)
	if _, ok := crealityFind(l, "j", "a.gcode"); ok {
		t.Fatal("ambiguous name accepted")
	}
	p, ok := crealityFind(l, "j", "/y/a.gcode")
	if !ok || p.seconds != 4300 || len(p.parts) != 2 || p.parts[0].Color != "#FF6A13" || p.parts[1].Type != "PETG" {
		t.Fatalf("%+v", p)
	}
	base := Job{ID: "j", File: "/y/a.gcode", State: "RUNNING", Last: 1000, Parts: []Material{{ID: "gesamt", Type: "Unbekannt", Meters: 5}}}
	if j, ok := p.apply(base, 1000); !ok || j.CachePlan != 4300 || j.Parts[0].Grams != 0 {
		t.Fatalf("running: %+v", j)
	}
	base.State = "FINISH"
	j, ok := p.apply(base, 1000)
	if !ok || len(j.Parts) != 2 || j.Parts[0].Meters != 4 || j.Parts[1].Meters != 1 || plannedGrams(j.Parts) != 10 {
		t.Fatalf("finished: %+v", j)
	}
	if _, ok = p.apply(j, 1010); ok {
		t.Fatal("applied twice")
	}
	if _, ok = p.apply(base, 2000); ok {
		t.Fatal("old print changed")
	}
	other := base
	other.ID = "k"
	if _, ok = p.apply(other, 1000); ok {
		t.Fatal("plan of another print used")
	}
	failed := base
	failed.State, failed.Parts = "FAILED", nil
	if j, _ = p.apply(failed, 1000); len(j.Parts) != 0 {
		t.Fatal("failed print got a weight")
	}
	for _, weight := range []string{`""`, `null`, `"-1"`, `"NaN"`, `"1e9"`, `"abc"`, `0`} {
		l = list(fmt.Sprintf(`{"params":{"retGcodeFileInfo2":[{"name":"b.gcode","timeCost":600,"filamentWeight":%s}]}}`, weight))
		p, ok = crealityFind(l, "j", "/z/b.gcode")
		if !ok || p.seconds != 600 || p.parts != nil {
			t.Fatalf("%s: %+v", weight, p)
		}
	}
}

func TestCrealityAskIsLimitedAndReadOnly(t *testing.T) {
	var a crealityAsk
	j := Job{ID: "a", State: "RUNNING"}
	sent := 0
	for s := int64(0); s < 3600; s += 10 {
		if q := a.next(j, crealityPlan{}, s); q != "" {
			sent++
			if !strings.HasPrefix(q, `{"method":"get"`) {
				t.Fatal(q)
			}
		}
	}
	if sent != 3 {
		t.Fatal(sent)
	}
	if a.next(j, crealityPlan{job: "a"}, 9999) != "" || a.next(Job{ID: "b", State: "FAILED"}, crealityPlan{}, 9999) != "" {
		t.Fatal("asked without need")
	}
}
