package main
import("testing";"time")
func TestPlausibilityChecks(t *testing.T){
 now:=time.Now(); at:=now.Unix()-10; j:=Job{ID:"first",SN:"printer",State:"FINISH",Start:at-3600,Last:at,Seconds:3600,CachePlan:3600,Parts:[]Material{{Grams:12,Meters:4}}}
 p,_,rank:=assessPrint(j,now);if p!="plausible"||!rank{t.Fatal(p,rank)}
 missing:=j;missing.Parts=nil; p,_,rank=assessPrint(missing,now);if p!="unknown"||rank{t.Fatal(p,rank)}
 empty:=j;empty.Parts=zeroMaterial();p,_,_=assessPrint(empty,now);if p!="excluded"{t.Fatal(p)}
 mismatch:=j;mismatch.CachePlan=30;p,_,_=assessPrint(mismatch,now);if p!="review"{t.Fatal(p)}
 dup:=j;dup.ID="copy";other:=j;other.ID="other";other.Start-=7200;other.Last-=7200
 if a:=awardJobs([]Job{j,dup,other},now);len(a)!=2{t.Fatal(len(a))}
 if a:=awardJobs([]Job{empty,missing},now);len(a)!=1{t.Fatal(len(a))}
 if !explicitZero(header([]byte("; filament used [g] = 0\n; filament used [mm] = 0\n"))){t.Fatal("explicit zero header")}
 if explicitZero(header([]byte("; no data\n"))){t.Fatal("unknown header")}
}

func TestPlausibleFileAssignment(t *testing.T){
 j:=Job{State:"FINISH",Start:100,Last:400,Seconds:300,Name:"same",Plate:"plate_1.gcode"}
 if filePlanCheck(j,120*3600,false)==""{t.Fatal("120 h file assigned to 5 min job")}
 if filePlanCheck(j,120*3600,true)!=""{t.Fatal("verified content hash should retain identity")}
 j.CachePlan=120*3600;j.Parts=[]Material{{Grams:12,Meters:4}}
 if p,_,rank:=assessPrint(j,time.Now());p!="review"||rank{t.Fatal("time mismatch must not qualify for rankings",p,rank)}
 if filePlanCheck(j,310,false)!=""{t.Fatal("reasonable duration rejected")}
 if filePlanCheck(j,0,false)==""{t.Fatal("name alone accepted")}
 if headerPlan([]byte("; total estimated time: 1h 2m 3s\n"))!=3723{t.Fatal("header time")}
 j.State="RUNNING";if filePlanCheck(j,310,true)==""{t.Fatal("uncompleted print assigned")}
}

func TestAsymmetricTimeTolerance(t *testing.T){
 j:=Job{State:"FINISH",Start:100,Last:4342,Seconds:4242}
 if !plausibleTime(j,3786)||filePlanCheck(j,3786,false)!=""{t.Fatal("H3C 63.1 planned / 70.7 observed rejected")}
 if timeMatches(300,120*3600)||timeMatches(2,300)||timeMatches(3600,7200){t.Fatal("short mismatched print accepted")}
 if !timeMatches(3600,4200)||!timeMatches(4500,3600)||timeMatches(4501,3600){t.Fatal("incorrect asymmetric limits")}
 if timeMatches(2999,3600)||!timeMatches(3060,3600){t.Fatal("incorrect shorter allowance")}
 j.Partial=true;j.Last=20000
 if plausibleTime(j,3786){t.Fatal("partial wall clock mismatch accepted")}
}
func TestPreparationMeasuredSeparately(t *testing.T){
 var j Job
 zero:=0
 j.step(Packet{State:"PREPARE",Progress:&zero},"p",100)
 j.step(Packet{State:"PREPARE"},"p",130)
 j.step(Packet{State:"RUNNING"},"p",160)
 j.step(Packet{State:"RUNNING"},"p",200)
 j.step(Packet{State:"FINISH"},"p",250)
 if j.PreparationSeconds!=60||j.Seconds!=90{t.Fatalf("prep=%d print=%d",j.PreparationSeconds,j.Seconds)}
}
