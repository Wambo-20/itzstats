package main

import (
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
