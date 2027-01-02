package main
import("testing";"encoding/json")
func TestUISettingsRoundTrip(t *testing.T){
 dir:=t.TempDir()
 initial,e:=readUISettings(dir);if e!=nil||initial.Theme!="system"{t.Fatal(initial,e)}
 for _,theme:=range []string{"dark","light","system"}{
  v:=uiSettings{Theme:theme,Expanded:true,Read:[]string{"123:0000000000000001"},Dismissed:[]string{"124:0000000000000002"}}
  b,_:=json.Marshal(v);if _,e=writeUISettings(dir,string(b));e!=nil{t.Fatal(e)}
  got,e:=readUISettings(dir);if e!=nil||got.Theme!=theme||!got.Expanded||len(got.Read)!=1||len(got.Dismissed)!=1{t.Fatal(got,e)}
 }
 if _,e:=writeUISettings(dir,"{\"Theme\":\"invalid\"}");e==nil{t.Fatal("invalid setting accepted")}
}

func TestBuddyDurationCompatibility(t *testing.T){
 dir:=t.TempDir()
 old,e:=writeUISettings(dir,`{"Theme":"system","DesktopBuddyOff":false}`);if e!=nil||old.BuddySeconds!=0{t.Fatal(old,e)}
 for _,seconds:=range []int{0,10,20,60}{
  v:=uiSettings{Theme:"system",BuddySeconds:seconds}
  b,_:=json.Marshal(v);if _,e=writeUISettings(dir,string(b));e!=nil{t.Fatal(e)}
  got,e:=readUISettings(dir);if e!=nil||got.BuddySeconds!=seconds{t.Fatal(got,e)}
 }
 if _,e=writeUISettings(dir,`{"Theme":"system","BuddySeconds":100}`);e==nil{t.Fatal("invalid duration accepted")}
}

func TestBubbleDuration(t *testing.T){
 dir:=t.TempDir()
 for _,seconds:=range []int{-1,0,5,20,60}{
  b,_:=json.Marshal(uiSettings{Theme:"system",BuddySeconds:10,BuddyAppSeconds:seconds});if _,e:=writeUISettings(dir,string(b));e!=nil{t.Fatal(e)}
  got,e:=readUISettings(dir);if e!=nil||got.BuddyAppSeconds!=seconds||got.BuddySeconds!=10{t.Fatal(got,e)}
 }
 if _,e:=writeUISettings(dir,`{"Theme":"system","BuddyAppSeconds":100}`);e==nil{t.Fatal("invalid duration accepted")}
}

func TestBuddyRemembersRemarks(t *testing.T){
 dir:=t.TempDir()
 if _,e:=writeUISettings(dir,`{"Theme":"system","BuddySaid":[5,1000000006]}`);e!=nil{t.Fatal(e)}
 got,e:=readUISettings(dir);if e!=nil||len(got.BuddySaid)!=2||got.BuddySaid[1]!=1000000006{t.Fatal(got,e)}
 // A full memory together with all message marks must still be saved and read back.
 full:=uiSettings{Theme:"system"}
 for range 1500{full.BuddySaid=append(full.BuddySaid,1000000006);full.BuddySaidAt=append(full.BuddySaidAt,499680)}
 for range 180{full.Read=append(full.Read,"1799000000:0123456789abcdef");full.Dismissed=append(full.Dismissed,"1799000000:0123456789abcdef")}
 if _,e:=writeUISettings(dir,string(encode(full)));e!=nil{t.Fatal("full memory refused",e)}
 if got,e=readUISettings(dir);e!=nil||len(got.BuddySaidAt)!=1500||len(got.Dismissed)!=180{t.Fatal("full memory lost",e)}
 b,_:=json.Marshal(uiSettings{Theme:"system",BuddySaid:make([]int,1501)})
 for _,bad:=range []string{string(b),`{"Theme":"system","BuddySaidAt":[-1]}`,`{"Theme":"system","BuddySaid":[-1]}`,`{"Theme":"system","BuddySaid":[1000000007]}`}{if _,e:=writeUISettings(dir,bad);e==nil{t.Fatal("accepted",bad)}}
}

func TestBuddyMotionSetting(t *testing.T){
 dir:=t.TempDir()
 old,e:=writeUISettings(dir,`{"Theme":"system","BuddySeconds":20}`);if e!=nil||old.BuddyStill||old.BuddyQuiet{t.Fatal(old,e)}
 if _,e=writeUISettings(dir,`{"Theme":"system","BuddySeconds":20,"BuddyStill":true,"BuddyQuiet":true}`);e!=nil{t.Fatal(e)}
 got,e:=readUISettings(dir);if e!=nil||!got.BuddyStill||!got.BuddyQuiet||got.BuddySeconds!=20{t.Fatal(got,e)}
}

func TestBuddyPlaces(t *testing.T){
 dir:=t.TempDir()
 for payload,want:=range map[string]bool{`{"Theme":"system"}`:false,`{"Theme":"system","DesktopBuddyOff":true}`:true,`{"Theme":"system","DesktopBuddyOff":true,"BuddyAppOff":false}`:false,`{"Theme":"system","BuddyAppOff":true}`:true}{
  if _,e:=writeUISettings(dir,payload);e!=nil{t.Fatal(e)}
  got,e:=readUISettings(dir);if e!=nil||got.buddyAppOff()!=want{t.Fatal(payload,got,e)}
 }
}
func TestBuddyMutedKinds(t *testing.T){
 for kind,titles:=range map[string][]string{
  "medal":{"Druckaufträge · 100 Drucke (2027 / Lebenswerk)","Geheime Medaille · Bankrott (Lebenswerk)","Monatliche Herausforderung · Test (2027)"},
  "streak":{"Deine Druckserie","Serie gerettet!","Druckserie unterbrochen"},
  "challenge":{"Neue Monatsherausforderung · Test"},"care":{"Wartung prüfen"},
 }{
  for _,title:=range titles{for _,k:=range []string{"medal","streak","challenge","care"}{
   if (uiSettings{BuddyMute:[]string{k}}).buddyMuted(title)!=(k==kind){t.Fatal(title,k)}
  }}
 }
 all:=uiSettings{BuddyMute:[]string{"medal","streak","challenge","care"}}
 if all.buddyMuted("Buddy · Testbenachrichtigung")||all.buddyMuted("itzStats · Update verfügbar"){t.Fatal("test and update messages must stay")}
 if _,e:=writeUISettings(t.TempDir(),`{"Theme":"system","BuddyMute":["other"]}`);e==nil{t.Fatal("unknown kind accepted")}
}

func TestStoryBackgroundSetting(t *testing.T){
 dir:=t.TempDir()
 if _,e:=writeUISettings(dir,`{"Theme":"system","StoryLook":"lagune","RecapLook":"gold"}`);e!=nil{t.Fatal(e)}
 got,e:=readUISettings(dir);if e!=nil||got.StoryLook!="lagune"||got.RecapLook!="gold"{t.Fatal(got,e)}
 if _,e:=writeUISettings(dir,`{"Theme":"system","RecapLook":"<b>"}`);e==nil{t.Fatal("invalid background accepted")}
 if _,e:=writeUISettings(dir,`{"Theme":"system","StoryLook":"<b>"}`);e==nil{t.Fatal("invalid background accepted")}
}
