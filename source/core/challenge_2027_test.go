package main
import("archive/zip";"bytes";"fmt";"testing";"time";"strings")
func TestMakerWorldMetadata(t *testing.T){
 var b bytes.Buffer; w:=zip.NewWriter(&b);f,_:=w.Create("3D/3dmodel.model");fmt.Fprint(f,`<model><metadata name="DesignerUserId">682904995</metadata><metadata name="ProfileUserId">888</metadata><metadata name="DesignModelId">US534f66564ed115</metadata></model>`);w.Close();z,e:=zip.NewReader(bytes.NewReader(b.Bytes()),int64(b.Len()));if e!=nil{t.Fatal(e)};m:=makerWorldMetadata(z);if m==nil||m.DesignerUserId!="682904995"||m.ProfileUserId!="888"||m.DesignModelId!="US534f66564ed115"{t.Fatal(m)}
}
func TestNineSecretPins(t *testing.T){
 loc:=time.FixedZone("CET",3600);now:=time.Date(2027,12,31,23,59,59,0,loc);at:=time.Date(2027,8,13,12,0,0,0,loc);var jobs []Job
 for i:=0;i<25;i++{last:=at.Add(time.Duration(i)*time.Minute).Unix();j:=Job{ID:fmt.Sprint(i),State:"FINISH",Start:last-420,Last:last,Seconds:420,CachePlan:2520,Parts:[]Material{{Grams:500,Type:[]string{"PLA","PETG","ASA"}[i%3]}},MakerWorld:&MakerWorldMetadata{DesignerUserId:"682904995",DesignModelId:fmt.Sprint(i%5)}};jobs=append(jobs,j)}
 jobs=append(jobs,Job{ID:"birthday",State:"FINISH",Last:time.Date(2027,8,20,12,0,0,0,loc).Unix()},Job{ID:"loss1",State:"FAILED",Last:at.Add(30*time.Minute).Unix(),Progress:50,LossPlanGrams:1000},Job{ID:"loss2",State:"FAILED",Last:at.Add(31*time.Minute).Unix(),Progress:100,LossPlanGrams:500})
 got:=secretAwards(jobs,now);for _,p:=range got.Pins {if p.Goal>=23&&p.Goal<=31&&p.Date==0{t.Fatal(p.Goal)}}
 jobs[10].PersonalLabel="test";got=secretAwards(jobs,now);for _,p:=range got.Pins{if p.Goal==27&&p.Date!=0{t.Fatal("test print did not interrupt run")}}
 for i:=23;i<=112;i++{if _,e:=pinImage(fmt.Sprintf("secret-%d",i));e!=nil{t.Fatal(e)}}
}
func TestMonthlyYearAndNotice(t *testing.T){
 loc:=time.FixedZone("CET",3600);now:=time.Date(2027,12,31,23,59,59,0,loc);var jobs []Job
 add:=func(m time.Month,d,h int,grams,meters float64,color string,secs int64){last:=time.Date(2027,m,d,h,0,0,0,loc).Unix();jobs=append(jobs,Job{ID:fmt.Sprint(len(jobs)),Name:fmt.Sprintf("model %d",len(jobs)),State:"FINISH",Last:last,Start:last-secs,Seconds:secs,Parts:[]Material{{Grams:grams,Meters:meters,Color:color}}})}
 for i:=0;i<15;i++{add(1,i+1,12,1,1,"",60)};for i:=0;i<10;i++{add(2,i+1,12,10,2,"",21600);add(4,i+1,12,1,1,"",60);add(6,i+1,12,1,1,"",60);add(9,i+1,12,1,1,"",60)}
 add(3,1,12,250,250,"",3600);for i:=0;i<3;i++{add(5,i+1,12,1,1,fmt.Sprintf("#%06x",i+1),60)}
 add(7,1,12,10,2,"",10800);add(7,2,12,10,2,"",10800)
 for _,d:=range []int{1,7,14}{add(8,d,12,1,1,"",60)}
 for i:=0;i<5;i++{add(10,i+1,12,29,1,"",3600)};add(11,1,12,150,50,"",3600);for _,d:=range []int{1,8,15}{for h:=10;h<13;h++{add(12,d,h,1,1,"",60)}}
 c:=monthlyCollection(jobs,now);if c.Earned!=13{t.Fatalf("monthly: %+v",c)}
 for i:=1;i<=13;i++{if _,e:=pinImage(fmt.Sprintf("monthly-%d",i));e!=nil{t.Fatal(e)}}
 // Local midnight rather than UTC determines which month receives the print.
 end:=time.Date(2027,2,1,0,0,0,0,loc);edge:=Job{State:"FINISH",Last:end.Unix()};c=monthlyCollection([]Job{edge},end);if c.Categories[0].Pins[0].Value!=0{t.Fatal("month boundary")}
 leap:=time.Date(2028,2,29,12,0,0,0,loc);c=monthlyCollection(append(jobs,Job{State:"FINISH",Last:leap.Unix()}),leap);if c.Earned!=13{t.Fatal("historical import lost")}
 s:=NotificationState{};prefs:=ReminderPrefs{true,18,21,"sachlich"};count:=func(a []Notification)int{n:=0;for _,v:=range a{if strings.HasPrefix(v.Title,"Neue Monatsherausforderung"){n++}};return n}
 if count(s.advance(nil,end,prefs,true))!=1||count(s.advance(nil,end,prefs,false))!=0||count(s.advance(nil,end.AddDate(0,1,0),prefs,false))!=1{t.Fatal("monthly start notification")}
}
