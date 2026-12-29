package main
import("testing";"reflect";bolt "go.etcd.io/bbolt")
func TestProfileBackfillPreservesConsumption(t *testing.T){
 old:=[]Material{{ID:"1",Type:"PLA",Color:"#FFFFFF",Grams:12.345,Meters:4.0123},{ID:"2",Type:"PLA",Color:"#FFFFFF",Grams:12.345,Meters:4.0123}}
 parsed:=[]Material{{ID:"2",Type:"PLA",Color:"#ffffff",Grams:12.35,Meters:4.0124,Profile:"PLA Matte",Vendor:"Bambu Lab"},{ID:"1",Type:"PLA",Color:"#ffffff",Grams:12.345,Meters:4.0123,Profile:"PLA Basic",Vendor:"Bambu Lab"}}
 a,changed:=mergeFilamentProfiles(old,parsed)
 if !changed||len(a)!=2||a[0].Profile!="PLA Basic"||a[1].Profile!="PLA Matte"{t.Fatal(a,changed)}
 for i:=range a {if a[i].Grams!=old[i].Grams||a[i].Meters!=old[i].Meters||a[i].Color!=old[i].Color||a[i].Type!=old[i].Type||old[i].Profile!=""{t.Fatal("consumption or original changed")}}
 if _,changed=mergeFilamentProfiles(a,parsed);changed{t.Fatal("not idempotent")}
 for _,x:=range [][]Material{
  {{ID:"1",Type:"PLA",Grams:99,Meters:4,Profile:"Wrong"}},
  {{ID:"2",Type:"PLA",Color:"#ffffff",Grams:12.345,Meters:4.0123,Profile:"PLA Matte"},{ID:"1",Type:"PLA",Color:"#000000",Grams:12.345,Meters:4.0123,Profile:"PLA Basic"}},
  {{Type:"PLA",Grams:12.345,Meters:4.0123,Profile:"A"},{Type:"PLA",Grams:12.345,Meters:4.0123,Profile:"B"}},
  {{ID:"1",Type:"PETG",Grams:12.345,Meters:4.0123,Profile:"A"},{ID:"2",Type:"PLA",Grams:12.345,Meters:4.0123,Profile:"B"}},
 }{if _,ok:=mergeFilamentProfiles(old,x);ok{t.Fatal("accepted ambiguous or incompatible materials",x)}}
}
func TestProfileBackfillDatabase(t *testing.T){
 var e error;db,e=bolt.Open(t.TempDir()+"/test.db",0600,nil);if e!=nil{t.Fatal(e)};defer db.Close()
 old:=Job{ID:"A",SN:"BAMBUTEST",Name:"Part",Task:"42",File:"Part.3mf",State:"FINISH",Start:100,Last:220,Seconds:120,Parts:[]Material{{ID:"1",Type:"PLA",Color:"#ffffff",Grams:5,Meters:1.55}}}
 if e=save("jobs",old.ID,old);e!=nil{t.Fatal(e)}
 if !profileMissing(old){t.Fatal("legacy profile not detected")}
 a:=append([]Material(nil),old.Parts...);a[0].Profile="PLA Basic";a[0].Vendor="Bambu Lab"
 if !saveBackfilledProfiles(old.ID,a){t.Fatal("not saved")}
 want:=old;want.Parts=a
 got:=readJob(old.ID);if !reflect.DeepEqual(got,want){t.Fatalf("changed original job: %+v %+v",got,want)}
 if saveBackfilledProfiles(old.ID,a)||len(rows[Job]("jobs"))!=1||profileMissing(got){t.Fatal("duplicate or repeated update")}
 old.Plausibility="excluded";if profileMissing(old){t.Fatal("excluded job")}
 old.Plausibility="";old.Note="Manuell aus dem Slicer";if profileMissing(old){t.Fatal("manual job")}
}
