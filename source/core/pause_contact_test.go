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
					w.confirmed = false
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
