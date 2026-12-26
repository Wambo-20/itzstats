package main

import (
	"archive/zip"
	"bytes"
	bolt "go.etcd.io/bbolt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSamplePrint(t *testing.T) {
	for _, xml := range []bool{false, true} {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		if xml {
			f, _ := z.Create("Metadata/slice_info.config")
			io.WriteString(f, `<config><plate><metadata key="index" value="1"/><filament used_m="8" used_g="27"/></plate><plate><metadata key="index" value="4"/><filament type="PLA" used_m="0.15" used_g="0.48"/></plate></config>`)
		} else {
			f, _ := z.Create("Metadata/plate_1.gcode")
			io.WriteString(f, "; filament used [g] = 77\n")
			f, _ = z.Create("Metadata/plate_4.gcode")
			io.WriteString(f, "; filament used [mm] = 150.00\n; filament used [g] = 0.48\n")
		}
		z.Close()
		p, n := usage(b.Bytes(), Job{Name: "Sample_Print_V4_plate_4"})
		if len(p) != 1 || p[0].Meters != 0.15 || p[0].Grams != 0.48 {
			t.Fatal(p, n)
		}
	}
}
func TestUpdate(t *testing.T) {
	dir := t.TempDir()
	var e error
	db, e = bolt.Open(filepath.Join(dir, "statistik.db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	save("devices", "123", Device{Name: "X1C", Secret: "dummy", SN: "123"})
	save("jobs", "a-123", Job{ID: "a-123", SN: "123", State: "FINISH", Seconds: 636})
	if e = backup(dir); e != nil {
		t.Fatal(e)
	}
	if e = supplement(Device{Name: "a-123", IP: "0,48", Pin: "0,15"}); e != nil {
		t.Fatal(e)
	}
	if e = backup(dir); e != nil {
		t.Fatal(e)
	}
	if len(rows[Job]("jobs")) != 1 || latest("123").Parts[0].Grams != 0.48 {
		t.Fatal("incorrect job")
	}
	cp, e := bolt.Open(filepath.Join(dir, "Vor-0.3.7.db"), 0600, &bolt.Options{ReadOnly: true})
	if e != nil {
		t.Fatal(e)
	}
	defer cp.Close()
	orig := db
	db = cp
	defer func() { db = orig }()
	if len(latest("123").Parts) != 0 || latest("123").Seconds != 636 || rows[Device]("devices")[0].Secret != "dummy" {
		t.Fatal("backup")
	}
}
func TestSeries(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.Local)
	var jobs []Job
	for _, i := range []int{-3, -2, -1, -1} {
		jobs = append(jobs, Job{Last: now.AddDate(0, 0, i).Unix(), State: "FINISH"})
	}
	if c, b := series(jobs, now); c != 3 || b != 3 {
		t.Fatal(c, b)
	}
	if c, b := series(jobs, now.AddDate(0, 0, 1)); c != 0 || b != 3 {
		t.Fatal(c, b)
	}
	dir := t.TempDir()
	var e error
	db, e = bolt.Open(filepath.Join(dir, "series.db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	for i, j := range jobs {
		// Reward uses the wall clock, so store historical completions relative to it.
		j.Last = time.Now().AddDate(0, 0, []int{-3, -2, -1, -1}[i]).Unix()
		save("jobs", string(rune('a'+i)), j)
	}
	f, e := reward(dir, "3")
	if e != nil {
		t.Fatal(e)
	}
	if s, e := os.Stat(f); e != nil || s.Size() < 2000 {
		t.Fatal("3mf")
	}
	if _, e = reward(dir, "7"); e == nil {
		t.Fatal("locked")
	}
}
