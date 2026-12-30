package main

import (
	"path/filepath"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

func maintenanceTestDB(t *testing.T) {
	t.Helper()
	old := db
	var err error
	if db, err = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(); db = old })
}

func TestBambuModelSelectsOwnIntervals(t *testing.T) {
	maintenanceTestDB(t)
	const p1s, h3c = "01P00TEST000001", "ZZZ00TEST000002"
	for _, sn := range []string{p1s, h3c} {
		if err := save("devices", sn, Device{Name: "Werkstatt", SN: sn}); err != nil {
			t.Fatal(err)
		}
	}
	if got := maintenanceEntryFor(p1s).Profile; got != "bambu-p1" {
		t.Fatalf("serial number: %s", got)
	}
	if got := maintenanceEntryFor(h3c).Profile; got != "generic-fdm" {
		t.Fatalf("unknown model must stay general: %s", got)
	}
	// Existing general marks survive the move for checks with the same name.
	mark := maintenanceMark{At: 100, Seconds: 3600}
	if err := save("maintenance", h3c, maintenanceEntry{SN: h3c, Profile: "generic-fdm", Marks: map[string]maintenanceMark{"fans": mark}}); err != nil {
		t.Fatal(err)
	}
	noteBambuModel(h3c, []byte(`{"info":{"command":"get_version","module":[{"name":"ams/0","product_name":"AMS 3H"},{"name":"ota","product_name":"Bambu Lab H3C"}]}}`))
	if e := maintenanceEntryFor(h3c); e.Profile != "bambu-h3c" || e.Marks["fans"] != mark {
		t.Fatalf("reported model: %+v", e)
	}
	noteBambuModel(h3c, []byte(`{"info":{"module":[{"product_name":"Bambu Lab Unbekannt"}]}}`))
	if maintenanceEntryFor(h3c).Profile != "bambu-h3c" {
		t.Fatal("unknown answer replaced the model")
	}
}

func TestMaintenanceCatalog(t *testing.T) {
	known := map[string]bool{"print_hours": true, "calendar_months": true, "calendar_days": true, "filament_kg": true}
	for _, p := range maintenanceProfiles() {
		seen := map[string]bool{}
		for _, task := range p.Tasks {
			if task.ID == "" || seen[task.ID] || task.Label.DE == "" {
				t.Errorf("%s: task %q", p.ID, task.ID)
			}
			seen[task.ID] = true
			list := task.Trigger.Intervals
			if task.Trigger.Kind != "any_of" {
				list = []maintenanceTrigger{task.Trigger}
			}
			for _, x := range list {
				free := x.Kind == "printer_prompt" || x.Kind == "as_needed"
				if !free && (!known[x.Kind] || x.Min <= 0 || x.Max < x.Min) {
					t.Errorf("%s/%s: %+v", p.ID, task.ID, x)
				}
			}
		}
	}
	general := map[string]bool{}
	for _, task := range maintenanceProfiles()[0].Tasks {
		general[string(encode(task.Trigger))] = true
	}
	if len(general) != 5 {
		t.Errorf("general checks share an interval: %v", general)
	}
}

func TestMaintenanceByFilament(t *testing.T) {
	maintenanceTestDB(t)
	const sn = "01P00TEST000001"
	at := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	if err := save("devices", sn, Device{Name: "P1S", SN: sn}); err != nil {
		t.Fatal(err)
	}
	m := maintenanceMark{At: at.Unix()}
	if err := save("maintenance", sn, maintenanceEntry{SN: sn, Profile: "bambu-p1", Marks: map[string]maintenanceMark{"cutter": m, "fans": m}}); err != nil {
		t.Fatal(err)
	}
	job := func(id string, last time.Time, grams float64, state string) Job {
		return Job{ID: id, SN: sn, Name: id, State: state, Start: last.Unix() - 3600, Last: last.Unix(), Seconds: 3600, Progress: 100, Parts: []Material{{Type: "PLA", Color: "#FFFFFF", Grams: grams, Meters: grams / 3}}}
	}
	jobs := []Job{job("vorher", at.Add(-time.Hour), 9000, "FINISH"), job("a", at.Add(time.Hour), 2000, "FINISH"), job("abbruch", at.Add(2*time.Hour), 5000, "FAILED")}
	later := at.AddDate(0, 0, 10) // weekly fan cleaning is over, but never announced
	s := NotificationState{}
	if got := maintenanceReminders(&s, jobs, later); len(got) != 0 {
		t.Fatalf("too early: %v", got)
	}
	jobs = append(jobs, job("b", at.Add(5*time.Hour), 1000, "FINISH"))
	if got := maintenanceReminders(&s, jobs, later); len(got) != 1 {
		t.Fatalf("cutter after 3 kg: %v", got)
	}
}

func TestMaintenanceStateNamesModels(t *testing.T) {
	maintenanceTestDB(t)
	for _, d := range []Device{{Name: "Werkstatt", SN: "01P00TEST000001"}, {Name: "K2", SN: "CREAL-1", Brand: "creality"}} {
		if err := save("devices", d.SN, d); err != nil {
			t.Fatal(err)
		}
	}
	v, err := maintenanceRequest("maintenanceState", Device{})
	if err != nil {
		t.Fatal(err)
	}
	if m := v.(map[string]any)["Models"].(map[string]string); len(m) != 1 || m["01P00TEST000001"] != "P1S" {
		t.Fatalf("unexpected models: %v", m)
	}
}
