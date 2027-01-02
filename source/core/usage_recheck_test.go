package main

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func recheckTest(t *testing.T, read func(Device, Job) error) {
	usageDB(t)
	oldRead, oldPause, oldWait, oldAway := recheckRead, recheckPause, recheckWait, recheckAway
	recheckRead, recheckPause, recheckWait, recheckAway = read, 0, 2*time.Millisecond, 20*time.Millisecond
	recheckNow = Recheck{}
	t.Cleanup(func() {
		recheckRequest("stop")
		recheckDone(t)
		recheckRead, recheckPause, recheckWait, recheckAway = oldRead, oldPause, oldWait, oldAway
		recheckNow = Recheck{}
	})
}
func recheckDone(t *testing.T) Recheck {
	t.Helper()
	for i := 0; i < 2000; i++ {
		if r, _ := recheckRequest(""); !r.Running {
			return r
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("still running")
	return Recheck{}
}
func recheckPrinter(sn string, online, busy bool) *Watch {
	w := &Watch{d: Device{SN: sn, Name: "Drucker " + sn}, stop: make(chan struct{})}
	w.s.Online, w.s.Printing = online, busy
	mu.Lock()
	fleet[sn] = w
	mu.Unlock()
	return w
}

func TestRecheckAll(t *testing.T) {
	plan := []Material{{ID: "1", Type: "PLA", Grams: 40, Meters: 13}}
	tried := map[string]int{}
	recheckTest(t, func(d Device, j Job) error {
		tried[j.ID]++
		switch j.ID {
		case "found", "loss", "busy":
			return amendUsage(j.ID, plan, "FTPS · Plandaten · Slicerzeit 3600 s")
		case "gone":
			return fmt.Errorf("7 Druckdateien sichtbar, kein passender Dateiname")
		case "other":
			return fmt.Errorf("Datei abgelehnt: Plan 10 min, erfasst 60 min")
		}
		return fmt.Errorf("FTPS · Zeitüberschreitung")
	})
	recheckPrinter("A", true, false)
	busy := recheckPrinter("B", true, true)
	recheckPrinter("OFF", false, false)
	recheckPrinter("BAD", true, false)
	at := now() - 90000
	add := func(id, sn, state string, parts []Material, note string) Job {
		j := Job{ID: id, SN: sn, Name: id, State: state, Progress: 50, Start: at, Last: at + 3600, Seconds: 3600, Parts: parts, Note: note}
		if e := save("jobs", id, j); e != nil {
			t.Fatal(e)
		}
		return j
	}
	kept := []Job{
		add("has", "A", "FINISH", []Material{{Type: "PETG", Grams: 1, Meters: 1}}, "FTPS"),
		add("hand", "A", "FINISH", []Material{{Type: "PETG", Grams: 2, Meters: 2}}, "Manuell eingetragen"),
		add("klipper", "MOON1", "FINISH", nil, ""),
	}
	for _, x := range [][2]string{{"found", "A"}, {"gone", "A"}, {"other", "A"}, {"busy", "B"}, {"off", "OFF"}, {"b1", "BAD"}, {"b2", "BAD"}, {"b3", "BAD"}, {"b4", "BAD"}, {"old", "REMOVED"}} {
		add(x[0], x[1], "FINISH", nil, "")
	}
	add("loss", "A", "FAILED", nil, "")
	if _, e := recheckRequest("start"); e != nil {
		t.Fatal(e)
	}
	// Everything else is finished while one printer is still printing.
	for i := 0; ; i++ {
		r, _ := recheckRequest("start") // a second tap does not start a second run
		if r.Done == 10 && reflect.DeepEqual(r.Waiting, []string{"Drucker B"}) {
			break
		}
		if i > 2000 {
			t.Fatalf("%+v", r)
		}
		time.Sleep(time.Millisecond)
	}
	mu.Lock()
	busy.s.Printing = false
	mu.Unlock()
	r := recheckDone(t)
	r.Ended = 0
	if want := (Recheck{Total: 11, Done: 11, Found: 3, Gone: 1, Unclear: 1, Unread: 6, Skipped: 1}); !reflect.DeepEqual(r, want) {
		t.Fatalf("%+v", r)
	}
	if tried["busy"] != 1 || tried["off"] != 0 || tried["b1"]+tried["b2"]+tried["b3"]+tried["b4"] != 3 {
		t.Fatal(tried)
	}
	for _, j := range kept {
		if !reflect.DeepEqual(readJob(j.ID), j) {
			t.Fatal("changed", j.ID)
		}
	}
	if j := readJob("found"); j.Parts[0].Grams != 40 || j.CachePlan != 3600 {
		t.Fatalf("%+v", j)
	}
	if g, _ := lossAmounts(readJob("loss")); g != 20 {
		t.Fatal(g)
	}
}

func TestRecheckStop(t *testing.T) {
	recheckTest(t, nil)
	if _, e := recheckRequest("start"); e == nil {
		t.Fatal("started without prints")
	}
	recheckPrinter("B", true, true)
	save("jobs", "a", Job{ID: "a", SN: "B", State: "FINISH", Start: 1, Last: 2})
	recheckRequest("start")
	recheckRequest("stop")
	if r := recheckDone(t); !r.Stopped || r.Done != 0 || r.Total != 1 || r.Ended == 0 {
		t.Fatalf("%+v", r)
	}
}

// itzStats Online only takes a correction if printer, times and state are the same as before.
func TestRecheckedPrintForOnline(t *testing.T) {
	recheckTest(t, nil)
	at := now() - 20*86400
	j := Job{ID: "a", SN: "B", Name: "Box", State: "FINISH", Progress: 100, Start: at, Last: at + 3600, Seconds: 3500}
	save("jobs", j.ID, j)
	before, ok := onlineMap(j, "key", time.Unix(now(), 0))
	if !ok || before.Grams != nil {
		t.Fatal(before)
	}
	if e := amendUsage(j.ID, []Material{{ID: "1", Type: "PLA", Grams: 40, Meters: 13}}, "FTPS · Plandaten · Slicerzeit 3600 s"); e != nil {
		t.Fatal(e)
	}
	recordFileCheck(j.ID, nil)
	after, ok := onlineMap(readJob(j.ID), "key", time.Unix(now(), 0))
	if !ok || after.Grams == nil || *after.Grams != 40 || after.Meters == nil || after.Facts == nil || after.Facts.CachePlan != 3600 || after.Facts.ManualMaterial {
		t.Fatalf("%+v", after)
	}
	after.Grams, after.Meters, after.Materials, after.Facts = before.Grams, before.Meters, before.Materials, before.Facts
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("%+v\n%+v", before, after)
	}
}
