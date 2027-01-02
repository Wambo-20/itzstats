package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

func TestCompleteTimesLoseTheirMark(t *testing.T) {
	good := Job{ID: "a", SN: "PRUSAtest", State: "FINISH", Name: "a", Start: 1000000, Last: 1000000 + 41410, Seconds: 41400, CachePlan: 41340, Partial: true, Parts: []Material{{Grams: 50, Meters: 17}}}
	if !timeComplete(good) {
		t.Fatal("complete print kept its mark")
	}
	for name, change := range map[string]func(*Job){
		"time missing in between": func(j *Job) { j.Last += 200 },
		"start missed":            func(j *Job) { j.Seconds -= 3000; j.Start += 3000 },
		"no plan":                 func(j *Job) { j.CachePlan = 0 },
		"other plan":              func(j *Job) { j.CachePlan = 90000 },
		"end not seen":            func(j *Job) { j.State = "UNKNOWN" },
		"cancelled":               func(j *Job) { j.State = "FAILED" },
		"imported":                func(j *Job) { j.Imported = true },
		"assigned by hand":        func(j *Job) { j.Note = "Manuell zugeordnet" },
		"file refused":            func(j *Job) { j.Note = "Datei abgelehnt: Druckzeit" },
	} {
		j := good
		change(&j)
		if timeComplete(j) {
			t.Fatal(name)
		}
	}
	old := db
	defer func() { db = old }()
	var e error
	if db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil); e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = save("jobs", good.ID, good); e != nil {
		t.Fatal(e)
	}
	before, _ := onlineMap(good, "key", time.Unix(good.Last+60, 0))
	settleTimes(rows[Job]("jobs"))
	j := readJob("a")
	after, _ := onlineMap(j, "key", time.Unix(good.Last+60, 0))
	if j.Partial || j.Start != good.Start || j.Last != good.Last || j.Seconds != good.Seconds || j.State != good.State {
		t.Fatalf("%+v", j)
	}
	if string(encode(before)) == string(encode(after)) || before.JobID != after.JobID || after.Facts.Partial {
		t.Fatal("itzStats Online would not hear about it")
	}
	if _, _, rank := assessPrint(j, time.Unix(good.Last+60, 0)); !rank {
		t.Fatal("does not count")
	}
}

func TestCutProjectNames(t *testing.T) {
	title := strings.Repeat("Halter mit Deckel ", 6)[:97] + "..."
	j := Job{ID: "a", SN: "SN1", Name: title, State: "FINISH", Last: time.Now().Unix() - 86400}
	for _, file := range []string{"/cache/" + title + ".3mf", "/" + title + ".gcode.3mf"} {
		if got, n := choose([]string{file, "/cache/anderes.3mf"}, j); n != 1 || got != file {
			t.Fatal(file, got, n)
		}
	}
	if len(candidates(j)) == 0 || !cutNameMissing(j, time.Now()) {
		t.Fatal("name still refused")
	}
	j.Last -= 40 * 86400
	if cutNameMissing(j, time.Now()) {
		t.Fatal("too old")
	}
	for name, ok := range map[string]bool{"Name....3mf": true, "/a/Name....3mf": true, "../x.3mf": false, "a/../b.3mf": false, "/../x.3mf": false, "..": false, "a\\..\\b.3mf": false} {
		if safeFile(name) != ok {
			t.Fatal(name)
		}
		if !ok && len(candidates(Job{File: name})) != 0 {
			t.Fatal("candidate", name)
		}
	}
	if len(candidates(Job{File: "%2e%2e/x.3mf"})) != 0 {
		t.Fatal("encoded path accepted")
	}
}
