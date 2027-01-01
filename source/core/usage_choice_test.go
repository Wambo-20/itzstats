package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

func usageDB(t *testing.T) {
	oldDB, oldFleet, oldClock := db, fleet, clock
	var e error
	if db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil); e != nil {
		t.Fatal(e)
	}
	mine := db
	t.Cleanup(func() { mine.Close(); db, fleet, clock = oldDB, oldFleet, oldClock })
	fleet = map[string]*Watch{}
}

// A G-code line for the light must not replace the plate of a print.
func TestForeignParamKeepsPlate(t *testing.T) {
	usageDB(t)
	w := &Watch{d: Device{SN: "ABCDEFGHIJ12"}, stop: make(chan struct{})}
	fleet[w.d.SN] = w
	w.record([]byte(`{"print":{"command":"project_file","gcode_state":"RUNNING","subtask_name":"Box","gcode_file":"Box.3mf","param":"Metadata/plate_2.gcode","mc_percent":0}}`), "")
	w.record([]byte(`{"print":{"command":"gcode_line","param":"M960 S4 P0 "}}`), "")
	if plateName(w.job) != "plate_2" {
		t.Fatalf("%q", w.job.Plate)
	}
}

// The real case behind this: 68 % of 83009 s, 58080 s recorded.
func TestInterruptedPrintShare(t *testing.T) {
	j := Job{ID: "k", SN: "ABC", State: "FAILED", Progress: 68, Start: 1000, Last: 1000 + 58107, Seconds: 58080}
	if why := filePlanCheck(j, 83009, false); why != "" {
		t.Fatal(why)
	}
	for _, c := range []struct {
		pred int64
		hash bool
		j    Job
	}{{20000, false, j}, {0, false, j}, {83009, true, Job{State: "FAILED"}}} {
		if filePlanCheck(c.j, c.pred, c.hash) == "" {
			t.Fatal("accepted", c.pred)
		}
	}
	j.LossParts = []Material{{Grams: 200, Meters: 50}}
	if g, m := lossAmounts(j); g != 136 || m != 34 {
		t.Fatal(g, m)
	}
	j.State = "FINISH"
	if g, _ := lossAmounts(j); g != 0 {
		t.Fatal("finished print has no loss")
	}
}

// Medals, challenges and rankings must not notice the estimate, and the
// online server refuses fields it does not know.
func TestInterruptedShareStaysOutOfAwards(t *testing.T) {
	at := time.Date(2027, 3, 20, 12, 0, 0, 0, time.UTC)
	jobs := []Job{}
	for i := int64(0); i < 30; i++ {
		start := at.Unix() - (40-i)*36000
		jobs = append(jobs, Job{ID: fmt.Sprint(i), SN: "ABC", Name: fmt.Sprint("m", i), State: []string{"FINISH", "FAILED"}[i%2], Progress: 90, Start: start, Last: start + 30000, Seconds: 30000, CachePlan: 33000, Parts: []Material{{Type: "PLA", Color: "#FF0000", Grams: 300, Meters: 100}}})
		if i%2 == 1 {
			jobs[i].Parts = nil
		}
	}
	with := append([]Job(nil), jobs...)
	for i := range with {
		if with[i].State == "FAILED" {
			with[i].LossParts = []Material{{Type: "TPU", Color: "#00FF00", Grams: 90000, Meters: 90000, MakerWorld: &MakerWorldMetadata{DesignerUserId: "682904995", DesignModelId: "x"}}}
		}
	}
	if !reflect.DeepEqual(collections(jobs, at), collections(with, at)) {
		t.Fatal("awards changed")
	}
	key := strings.Repeat("x", 43)
	fields := func(j Job) (string, onlineJob) {
		v, ok := onlineMap(j, key, at)
		if !ok {
			t.Fatal("not sent")
		}
		loose := v
		loose.Grams, loose.Meters = nil, nil
		b, _ := json.Marshal(loose)
		return string(b), v
	}
	a, _ := fields(jobs[1])
	b, v := fields(with[1])
	if a != b || v.Grams == nil || *v.Grams != 81000 || len(v.Materials) != 0 {
		t.Fatal(a, b, v.Grams)
	}
}

func TestOldJobsStayReadable(t *testing.T) {
	usageDB(t)
	old := `{"ID":"a","SN":"ABC","Name":"Box","State":"FAILED","Progress":40,"Start":10,"Last":20,"Seconds":9,"Parts":null}`
	db.Update(func(tx *bolt.Tx) error {
		b, _ := tx.CreateBucketIfNotExists([]byte("jobs"))
		return b.Put([]byte("a"), []byte(old))
	})
	j := readJob("a")
	if j.Name != "Box" || j.Progress != 40 || len(j.LossParts) != 0 || strings.Contains(string(encode(j)), "LossParts") {
		t.Fatal(string(encode(j)))
	}
}

func TestPastPrintsByDuration(t *testing.T) {
	part := []Material{{Grams: 5, Meters: 2}}
	jobs := []Job{
		{ID: "far", SN: "A", Name: "far", State: "FINISH", Seconds: 9000, Parts: part},
		{ID: "near", SN: "A", Name: "near", State: "FINISH", Seconds: 610, Parts: part},
		{ID: "again", SN: "A", Name: "near", State: "FINISH", Seconds: 700, Parts: part},
		{ID: "other", SN: "B", Name: "other", State: "FINISH", Seconds: 593, Parts: part},
		{ID: "empty", SN: "A", Name: "empty", State: "FINISH", Seconds: 593},
		{ID: "failed", SN: "A", Name: "failed", State: "FAILED", Seconds: 593, Parts: part},
	}
	got := pastPrints(Job{ID: "x", SN: "A", State: "FINISH", Seconds: 593}, jobs)
	if len(got) != 2 || got[0].ID != "near" || got[1].ID != "far" {
		t.Fatal(got)
	}
	if n := expectedSeconds(Job{State: "FAILED", Progress: 50, Seconds: 300}); n != 600 {
		t.Fatal(n)
	}
}
