package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

type prusaSim struct {
	t        *testing.T
	j        Job
	closed   []Job
	lastSeen int64
	lost     bool
}

const outageBase = int64(1798410000)

// poll feeds one status at the given second; an empty body is a failed request.
func (s *prusaSim) poll(at int64, body string) {
	s.t.Helper()
	if body == "" {
		s.lost = true
		return
	}
	var st prusaStatus
	if e := json.Unmarshal([]byte(body), &st); e != nil {
		s.t.Fatal(e)
	}
	p, valid := prusaPacket(st)
	closed, _, _ := prusaTrack(&s.j, p, valid, st, "PRUSAtest", outageBase+at, s.lastSeen, s.lost)
	if closed != nil {
		s.closed = append(s.closed, *closed)
	}
	s.lastSeen, s.lost = outageBase+at, false
}
func prusaBody(state string, id, progress int, printed int64) string {
	return fmt.Sprintf(`{"printer":{"state":%q},"job":{"id":%d,"progress":%d,"time_printing":%d}}`, state, id, progress, printed)
}

// run prints from 0 to 300 seconds without interruption.
func startedPrusa(t *testing.T) *prusaSim {
	s := &prusaSim{t: t}
	s.poll(-3, `{"printer":{"state":"IDLE"}}`)
	for at := int64(0); at <= 300; at += 3 {
		s.poll(at, prusaBody("PRINTING", 7, int(at/30), at))
	}
	if s.j.Partial || s.j.Seconds != 300 || s.j.State != "RUNNING" {
		t.Fatalf("uninterrupted: %+v", s.j)
	}
	return s
}

func TestPrusaOutages(t *testing.T) {
	check := func(name string, j Job, state string, seconds int64, partial bool) {
		t.Helper()
		if j.State != state || j.Seconds != seconds || j.Partial != partial {
			t.Fatalf("%s: %s %d s partial=%v, want %s %d s partial=%v", name, j.State, j.Seconds, j.Partial, state, seconds, partial)
		}
	}
	s := startedPrusa(t)
	s.poll(303, "")
	s.poll(309, prusaBody("PRINTING", 7, 10, 309))
	check("one failed request", s.j, "RUNNING", 309, false)
	s.poll(340, prusaBody("PRINTING", 7, 11, 340))
	check("slow answers", s.j, "RUNNING", 340, false)
	s.poll(343, prusaBody("BUSY", 7, 11, 343))
	s.poll(346, `{"printer":{"state":"BUSY"}}`)
	s.poll(349, prusaBody("PRINTING", 7, 11, 349))
	check("busy", s.j, "RUNNING", 349, false)
	s.poll(352, prusaBody("FINISHED", 7, 100, 352))
	check("finish", s.j, "FINISH", 352, false)

	s = startedPrusa(t)
	s.lastSeen = 0 // itzStats was restarted
	s.poll(1200, prusaBody("PRINTING", 7, 40, 1190))
	check("restart with the printer's runtime", s.j, "RUNNING", 1190, false)
	s.poll(1203, prusaBody("FINISHED", 7, 100, 1193))
	check("finish after restart", s.j, "FINISH", 1193, false)

	s = startedPrusa(t)
	s.lastSeen = 0
	s.poll(1200, `{"printer":{"state":"PRINTING"},"job":{"id":7,"progress":40}}`)
	check("restart without runtime", s.j, "RUNNING", 300, true)

	for name, body := range map[string]string{
		"implausible long runtime": prusaBody("PRINTING", 7, 40, 99999),
		"runtime went back":        prusaBody("PRINTING", 7, 40, 20),
	} {
		s = startedPrusa(t)
		s.poll(1200, body)
		check(name, s.j, "RUNNING", 300, true)
	}

	// The end was missed: never a complete print.
	for name, body := range map[string]string{
		"idle":              `{"printer":{"state":"IDLE"}}`,
		"finished, no job":  `{"printer":{"state":"FINISHED"}}`,
		"finished long ago": prusaBody("FINISHED", 7, 100, 900),
		"progress back":     prusaBody("PRINTING", 7, 0, 5),
	} {
		s = startedPrusa(t)
		s.poll(303, "")
		at := int64(312)
		if name == "finished long ago" {
			at = 1200
		}
		s.poll(at, body)
		if len(s.closed) != 1 {
			t.Fatalf("%s: old job not closed: %+v", name, s.j)
		}
		check(name, s.closed[0], "UNKNOWN", 300, true)
	}

	// Another print after the outage.
	s = startedPrusa(t)
	s.poll(303, "")
	s.poll(900, prusaBody("PRINTING", 8, 20, 500))
	if len(s.closed) != 1 || s.j.Task != "8" || s.j.ID == s.closed[0].ID {
		t.Fatalf("other job merged: %+v %+v", s.closed, s.j)
	}
	check("old print", s.closed[0], "UNKNOWN", 300, true)
	check("new print with unseen start", s.j, "RUNNING", 0, true)

	// A print that starts during a short outage.
	s = &prusaSim{t: t}
	s.poll(0, `{"printer":{"state":"IDLE"}}`)
	s.poll(3, "")
	s.poll(60, prusaBody("PRINTING", 9, 1, 40))
	check("start during an outage", s.j, "RUNNING", 40, false)
	s = &prusaSim{t: t}
	s.poll(60, prusaBody("PRINTING", 9, 1, 40))
	check("start before itzStats", s.j, "RUNNING", 0, true)
}

func TestCrealityOutages(t *testing.T) {
	frame := func(state int, file string, start, progress, printed int64) crealityFrame {
		f, _ := crealityFields([]byte(fmt.Sprintf(`{"state":%d,"printFileName":%q,"printStartTime":%d,"printProgress":%d,"printJobTime":%d}`, state, file, outageBase+start, progress, printed)))
		return f
	}
	begin := frame(1, "a.gcode", 0, 0, 0)
	first, _, _ := crealityJob(Job{}, begin, begin, "CREALtest", outageBase)
	half := frame(1, "a.gcode", 0, 20, 100)
	first, _, _ = crealityJob(first, half, half, "CREALtest", outageBase+100)
	if first.Partial || first.Seconds != 100 {
		t.Fatalf("%+v", first)
	}
	for _, c := range []struct {
		name    string
		f       crealityFrame
		at      int64
		state   string
		seconds int64
		partial bool
	}{
		{"short outage", frame(1, "a.gcode", 0, 25, 220), 220, "RUNNING", 220, false},
		{"restart", frame(1, "a.gcode", 0, 60, 1200), 1200, "RUNNING", 1200, false},
		{"restart while paused", frame(5, "a.gcode", 0, 60, 900), 1200, "PAUSE", 900, false},
		{"missed end", frame(2, "a.gcode", 0, 100, 1000), 1200, "FINISH", 1000, true},
		{"progress back", frame(1, "a.gcode", 0, 5, 1200), 1200, "RUNNING", 1200, true},
		{"implausible runtime", frame(1, "a.gcode", 0, 60, 9000), 1200, "RUNNING", 100, true},
	} {
		j, old, ok := crealityJob(first, c.f, c.f, "CREALtest", outageBase+c.at)
		if !ok || old != nil || j.ID != first.ID || j.State != c.state || j.Seconds != c.seconds || j.Partial != c.partial {
			t.Fatalf("%s: %+v", c.name, j)
		}
	}
	other := frame(1, "b.gcode", 900, 30, 300)
	j, old, ok := crealityJob(first, other, other, "CREALtest", outageBase+1200)
	if !ok || old == nil || old.State != "UNKNOWN" || !old.Partial || j.ID == first.ID || !j.Partial {
		t.Fatalf("other print merged: %+v %+v", old, j)
	}
}

func TestBambuOutages(t *testing.T) {
	zero := 0
	for gap, partial := range map[int64]bool{30: false, 150: false, 151: true, 3600: true} {
		var j Job
		j.step(Packet{State: "RUNNING", Progress: &zero}, "SN", outageBase)
		j.step(Packet{State: "RUNNING"}, "SN", outageBase+100)
		j.step(Packet{State: "FINISH"}, "SN", outageBase+100+gap)
		want := 100 + gap
		if partial {
			want = 100
		}
		if j.Partial != partial || j.Seconds != want {
			t.Fatalf("%d s: %+v", gap, j)
		}
	}
}
