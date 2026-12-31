package main

import (
	"testing"
	"time"
)

func TestSchnapszahlUsesSlicerTime(t *testing.T) {
	now := time.Date(2027, 6, 1, 12, 0, 0, 0, time.UTC)
	before, after := slicerTimeOnly-3600, slicerTimeOnly+3600
	for name, c := range map[string]struct {
		end, recorded, plan int64
		state, check        string
		want                bool
	}{
		"plan first second":          {after, 4400, 4260, "FINISH", "", true},
		"plan last second":           {after, 4400, 4319, "FINISH", "", true},
		"plan too short":             {after, 4300, 4259, "FINISH", "", false},
		"plan too long":              {after, 4300, 4320, "FINISH", "", false},
		"recorded only, later":       {after, 4300, 0, "FINISH", "", false},
		"recorded only, kept":        {before, 4300, 0, "FINISH", "", true},
		"old print with slicer time": {before, 4400, 4300, "FINISH", "", true},
		"failed print":               {after, 4300, 4300, "FAILED", "", false},
		"excluded print":             {after, 4300, 4300, "FINISH", "excluded", false},
	} {
		j := Job{SN: "a", Name: "x", State: c.state, Start: c.end - c.recorded, Last: c.end, Seconds: c.recorded, CachePlan: c.plan, Plausibility: c.check}
		got := false
		for _, p := range secretAwards([]Job{j}, now).Pins {
			got = got || p.Goal == 19 && p.Date > 0
		}
		if got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}
