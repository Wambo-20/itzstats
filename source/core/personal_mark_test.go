package main

import (
	"bytes"
	bolt "go.etcd.io/bbolt"
	"testing"
)

func TestPersonalPrintMarkPreservesOriginal(t *testing.T) {
	old := db
	var e error
	db, e = bolt.Open(t.TempDir()+"/test.db", 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { db.Close(); db = old }()
	j := Job{ID: "test", SN: "p", State: "FAILED", Seconds: 360, Progress: 10}
	if e = save("jobs", j.ID, j); e != nil {
		t.Fatal(e)
	}
	raw := encode(readJob(j.ID))
	for _, label := range []string{"test", "intentional", ""} {
		quote, e := setPersonalPrintMark(j.ID, label)
		if e != nil {
			t.Fatal(e)
		}
		if label != "" && quote == "" {
			t.Fatal("missing comment")
		}
		v := withPersonalMarks(rows[Job]("jobs"))[0]
		if v.PersonalLabel != label || v.State != "FAILED" || v.Seconds != 360 || !bytes.Equal(raw, encode(readJob(j.ID))) {
			t.Fatalf("raw job changed: %+v", v)
		}
	}
	if _, e = setPersonalPrintMark("missing", "test"); e == nil {
		t.Fatal("missing job accepted")
	}
	if _, e = setPersonalPrintMark(j.ID, "made-up"); e == nil {
		t.Fatal("invalid mark accepted")
	}
	j.State = "FINISH"
	_ = save("jobs", j.ID, j)
	if _, e = setPersonalPrintMark(j.ID, "intentional"); e == nil {
		t.Fatal("success marked as failure")
	}
 if _,e=setPersonalPrintMark(j.ID,"test");e!=nil{t.Fatal(e)};if withPersonalMarks(rows[Job]("jobs"))[0].PersonalLabel!="test"{t.Fatal("missing test flag")}
}
