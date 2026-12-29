package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

// P1 und A1 melden nur geänderte Werte. In einer Pause ändern sich oft nur
// Temperaturen; das ist Kontakt und keine Lücke in der Zeitmessung.
func TestPauseIsNotATrackingGap(t *testing.T) {
	oldDB, oldFleet, oldClock := db, fleet, clock
	defer func() { db, fleet, clock = oldDB, oldFleet, oldClock }()
	const sn = "ABCDEFGHIJ12"
	base := time.Date(2026, 12, 29, 18, 0, 0, 0, time.UTC).Unix()
	const start = `"gcode_state":"RUNNING","subtask_name":"Benchy","gcode_file":"Benchy.3mf","subtask_id":"7","mc_percent":0,"mc_remaining_time":40`
	const temperature = `"nozzle_temper":219.8`
	type event struct {
		at   int64
		body string
	}
	for _, c := range []struct {
		name         string
		silentFrom   int64
		silentTo     int64
		reconnect    bool
		events       []event
		wantSeconds  int64
		wantPartial  bool
		wantFinished bool
	}{
		{name: "15 Minuten Pause", events: []event{{0, start}, {1200, `"gcode_state":"PAUSE"`}, {2100, `"gcode_state":"RUNNING"`}, {3300, `"gcode_state":"FINISH","mc_percent":100`}}, wantSeconds: 2400, wantFinished: true},
		{name: "Aufwärmen ohne neue Werte", events: []event{{0, start}, {2760, `"gcode_state":"FINISH","mc_percent":100`}}, wantSeconds: 2760, wantFinished: true},
		{name: "echte Funkstille", silentFrom: 600, silentTo: 1200, events: []event{{0, start}, {1200, `"gcode_state":"RUNNING"`}, {2400, `"gcode_state":"FINISH","mc_percent":100`}}, wantSeconds: 1798, wantPartial: true, wantFinished: true},
		{name: "nach Neuverbindung ohne bestätigten Status", silentFrom: 600, silentTo: 660, reconnect: true, events: []event{{0, start}}, wantSeconds: 598},
	} {
		t.Run(c.name, func(t *testing.T) {
			var err error
			db, err = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			w := &Watch{d: Device{SN: sn, Name: "Test"}, stop: make(chan struct{})}
			fleet = map[string]*Watch{sn: w}
			for at := int64(0); at <= 3300; at += 2 {
				if at >= c.silentFrom && at < c.silentTo {
					continue
				}
				if c.reconnect && at == c.silentTo {
					w.reported = ""
				}
				body := temperature
				for _, e := range c.events {
					if e.at == at {
						body = e.body
					}
				}
				clock = func() time.Time { return time.Unix(base+at, 0) }
				w.record([]byte(fmt.Sprintf(`{"print":{%s}}`, body)), "")
			}
			j := w.job
			if len(rows[Job]("jobs")) != 1 || j.Seconds != c.wantSeconds || j.Partial != c.wantPartial || (j.State == "FINISH") != c.wantFinished {
				t.Fatalf("%d Einträge, %+v", len(rows[Job]("jobs")), j)
			}
		})
	}
}

// P1 und A1 lassen einen unveränderten Fortschritt von 0 beim Start weg. War der
// Drucker eben noch frei, ist der Beginn trotzdem beobachtet.
func TestObservedStartWithoutProgress(t *testing.T) {
	oldDB, oldFleet, oldClock := db, fleet, clock
	defer func() { db, fleet, clock = oldDB, oldFleet, oldClock }()
	const sn = "ABCDEFGHIJ12"
	base := time.Date(2026, 12, 29, 18, 0, 0, 0, time.UTC).Unix()
	const idle, prepare = `"gcode_state":"FINISH","mc_percent":100`, `"gcode_state":"PREPARE","subtask_name":"Benchy","subtask_id":"7"`
	type message struct {
		at   int64
		body string
	}
	// Zahlen aus einem gemeldeten Druck: 2924 s gesamt, 21 s Vorbereitung, 40 s Pause.
	rest := func(first int) []message {
		return []message{{21, `"gcode_state":"RUNNING"`}, {60, fmt.Sprintf(`"mc_percent":%d`, first)}, {1500, `"gcode_state":"PAUSE"`}, {1540, `"gcode_state":"RUNNING"`}, {2924, `"gcode_state":"FINISH","mc_percent":100`}}
	}
	for _, c := range []struct {
		name        string
		before      []message
		first       int
		gap         bool
		wantPartial bool
	}{
		{"Beginn gesehen", []message{{-60, idle}, {-10, `"mc_percent":0`}, {0, prepare}}, 1, false, false},
		{"Beginn gesehen, sofort 1 %", []message{{-60, idle}, {0, prepare + `,"mc_percent":1`}}, 1, false, false},
		{"Beginn nicht gesehen, 1 %", []message{{0, prepare + `,"mc_percent":1`}}, 1, false, true},
		{"Beginn nicht gesehen", []message{{0, prepare}}, 1, false, true},
		{"mittendrin", []message{{-60, idle}, {0, prepare}}, 40, false, true},
		{"vorher lange kein Kontakt", []message{{-900, idle}, {0, prepare}}, 1, false, true},
		{"Funkstille vor dem ersten Fortschritt", []message{{-60, idle}, {0, prepare}}, 1, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var err error
			db, err = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			w := &Watch{d: Device{SN: sn, Name: "Test"}, stop: make(chan struct{})}
			fleet = map[string]*Watch{sn: w}
			send := func(at int64, body string) {
				clock = func() time.Time { return time.Unix(base+at, 0) }
				w.record([]byte(`{"print":{`+body+`}}`), "")
			}
			for _, m := range c.before {
				send(m.at, m.body)
			}
			at := int64(0)
			for _, m := range rest(c.first) {
				if c.gap && m.at == 60 {
					m.at = 400
					at = 400
				}
				for at++; at < m.at; at++ {
					send(at, `"nozzle_temper":219.8`)
				}
				send(m.at, m.body)
			}
			j := w.job
			if j.State != "FINISH" || j.Partial != c.wantPartial {
				t.Fatalf("%+v", j)
			}
			if !c.gap && (j.Seconds != 2863 || j.PreparationSeconds != 21 || j.Last-j.Start != 2924) {
				t.Fatalf("%+v", j)
			}
			if saved := readJob(j.ID); saved.Partial != c.wantPartial {
				t.Fatal("nicht gespeichert")
			}
		})
	}
}
