package main

import (
	"strings"
	"testing"
	"time"
)
func TestBambuStoredReprintFragments(t *testing.T){
 start:=int64(1760000000)
 ghost:=Job{ID:"ghost",SN:"P1S",Name:"tray",File:"/cache/tray.3mf",Start:start,Last:start+1,State:"UNKNOWN",Progress:100,Partial:true}
 ok:=Job{ID:"real",SN:ghost.SN,Name:ghost.Name,File:ghost.File,Start:start+9,Last:start+2409,Seconds:2400,State:"FINISH",Progress:100}
 second:=ok;second.ID="second";second.Start=start+3000;second.Last=start+5400
 distant:=ghost;distant.ID="distant";distant.Start=start+6000;distant.Last=distant.Start
 different:=ghost;different.ID="other";different.File="different.3mf"
 realGap:=ghost;realGap.ID="partial";realGap.Seconds=60;realGap.Last=realGap.Start+60
 jobs:=[]Job{ghost,ok,second,distant,different,realGap}
 out:=checkedJobs(jobs,time.Unix(start+8000,0))
 if out[0].Plausibility!="excluded"||out[0].State!="UNKNOWN"||jobs[0].Plausibility!="" {t.Fatal(out[0])}
 for _,j:=range out[1:] {if j.Plausibility=="excluded"{t.Fatal("valid/unresolved print hidden",j)}}
 if len(awardJobs(jobs,time.Unix(start+8000,0)))!=5{t.Fatal("award filter")}
 p100,p0:=100,0
 p:=Packet{State:"RUNNING",File:ok.File,Progress:&p100,Task:"new"}
 if !staleBambuCompletion(ok,p,ok.Last+9){t.Fatal("stale 100% packet")}
 p.Progress=&p0
 if staleBambuCompletion(ok,p,ok.Last+9){t.Fatal("new reprint suppressed")}
 ok.State="RUNNING";ok.Progress=100
 p.Progress=&p100
 if !sameBambuTail(ok,p){t.Fatal("end-of-print duplicate")}
 p.Progress=&p0
 if sameBambuTail(ok,p){t.Fatal("repeat reset lost")}
}

// A new print that still reports the 100 % of the one before must stay one entry.
func TestBambuCarriedProgress(t *testing.T) {
	for _, state := range []string{"PREPARE", "RUNNING"} {
		for _, wait := range []int{2, 24, 90, 400} {
			usageDB(t)
			at := int64(1760000000)
			clock = func() time.Time { return time.Unix(at, 0) }
			w := &Watch{d: Device{SN: "ABCDEFGHIJ12"}, stop: make(chan struct{})}
			fleet = map[string]*Watch{w.d.SN: w}
			last := "0"
			send := func(seconds int, body string) {
				for ; seconds > 10; seconds -= 10 {
					at += 10
					w.record([]byte(`{"print":{"mc_percent":`+last+`}}`), "")
				}
				at += int64(seconds)
				w.record([]byte(`{"print":{`+body+`}}`), "")
				last = body[strings.LastIndex(body, ":")+1:]
			}
			w.record([]byte(`{"print":{"gcode_state":"IDLE"}}`), "")
			send(5, `"gcode_state":"RUNNING","subtask_name":"Alt","subtask_id":"1","mc_percent":0`)
			send(60, `"mc_percent":100`)
			send(5, `"gcode_state":"FINISH","subtask_name":"Alt","subtask_id":"1","mc_percent":100`)
			send(5, `"gcode_state":"`+state+`","subtask_name":"Neu","subtask_id":"2","mc_percent":100`)
			send(wait, `"mc_percent":100`)
			if w.job.Progress != 0 {
				t.Fatal(state, wait, "shows the old progress", w.job.Progress)
			}
			send(5, `"gcode_state":"RUNNING","subtask_name":"Neu","subtask_id":"2","mc_percent":0`)
			send(600, `"mc_percent":50`)
			send(600, `"gcode_state":"FINISH","mc_percent":100`)
			jobs := rows[Job]("jobs")
			if len(jobs) != 2 || jobs[1].State != "FINISH" || jobs[1].Partial || jobs[1].Name != "Neu" || jobs[1].Seconds < 1190 {
				t.Fatalf("%s %d %+v", state, wait, jobs)
			}
			// Printing the same file again right away is still a second print.
			send(60, `"gcode_state":"RUNNING","subtask_name":"Neu","subtask_id":"3","mc_percent":0`)
			if len(rows[Job]("jobs")) != 3 {
				t.Fatal("reprint lost")
			}
		}
	}
}
func TestBambuStoredCarryOver(t *testing.T) {
	at := int64(1760000000)
	ghost := Job{ID: "ghost", SN: "H2C", Name: "Box", Start: at, Last: at + 90, Seconds: 90, State: "UNKNOWN", Progress: 100, Partial: true}
	done := Job{ID: "real", SN: "H2C", Name: "Box", Start: at + 92, Last: at + 4000, Seconds: 3900, State: "FINISH", Progress: 100}
	hidden := func(change func(g, d *Job)) bool {
		g, d := ghost, done
		change(&g, &d)
		return checkedJobs([]Job{g, d}, time.Unix(at+9000, 0))[0].Plausibility == "excluded"
	}
	if !hidden(func(g, d *Job) {}) {
		t.Fatal("ghost still counts")
	}
	for name, change := range map[string]func(g, d *Job){
		"other file":      func(g, d *Job) { d.Name = "Deckel" },
		"long print":      func(g, d *Job) { g.Start -= 3600; g.Seconds += 3600 },
		"not full":        func(g, d *Job) { g.Progress = 60 },
		"later":           func(g, d *Job) { d.Start += 120 },
		"overlapping":     func(g, d *Job) { d.Start = g.Start + 9 },
		"second not done": func(g, d *Job) { d.State = "FAILED" },
		"other printer":   func(g, d *Job) { d.SN = "P1S" },
	} {
		if hidden(change) {
			t.Fatal(name)
		}
	}
}
