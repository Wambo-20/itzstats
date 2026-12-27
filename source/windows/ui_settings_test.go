package main
import("testing";"encoding/json")
func TestUISettingsRoundTrip(t *testing.T){
 dir:=t.TempDir()
 initial,e:=readUISettings(dir);if e!=nil||initial.Theme!="system"{t.Fatal(initial,e)}
 for _,theme:=range []string{"dark","light","system"}{
  v:=uiSettings{Theme:theme,Expanded:true,DesktopBuddyOff:true,BuddySeconds:20,Read:[]string{"123:0000000000000001"},Dismissed:[]string{"124:0000000000000002"}}
  b,_:=json.Marshal(v);if _,e=writeUISettings(dir,string(b));e!=nil{t.Fatal(e)}
  got,e:=readUISettings(dir);if e!=nil||got.Theme!=theme||!got.Expanded||!got.DesktopBuddyOff||got.BuddySeconds!=20||len(got.Read)!=1||len(got.Dismissed)!=1{t.Fatal(got,e)}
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
