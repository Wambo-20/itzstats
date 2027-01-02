package main

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "sync"
)

// UI preferences are deliberately independent of the statistics database and
// the encrypted pairing. In Windows server mode they remain on the PC.
type uiSettings struct {
 Theme string
 Expanded bool
 DesktopBuddyOff bool
 BuddySeconds int `json:",omitempty"`
 BuddyAppSeconds int `json:",omitempty"` // speech bubble; 0 = short default, -1 = until closed
 BuddySaid []int `json:",omitempty"` // last remarks, desktop windows only
 BuddySaidAt []int `json:",omitempty"` // hour of each remark since 1970
 BuddyStill bool `json:",omitempty"`
 BuddyQuiet bool `json:",omitempty"`
 BuddyMute []string `json:",omitempty"`
 BuddyAppOff *bool `json:",omitempty"`
 StoryLook string `json:",omitempty"` // background of shared medal pictures, empty = colour of the medal
 RecapLook string `json:",omitempty"` // background of the year in pictures, empty = mixed
 Read []string
 Dismissed []string
}
var uiSettingsMu sync.Mutex
var uiStoryLook = regexp.MustCompile("^[a-z]{0,12}$")
var uiEventKey = regexp.MustCompile("^[0-9]+:[0-9a-f]{16}$")
var buddyMedalTitle = regexp.MustCompile(` · [0-9.e+]+ .+ \([^)]+\)`)
func validBuddySeconds(seconds int)bool{return seconds==0||seconds==10||seconds==20||seconds==60}
func validBubbleSeconds(seconds int)bool{return seconds==-1||seconds==0||seconds==5||seconds==20||seconds==60}
func validUISettings(v uiSettings) bool {
 if !validBuddySeconds(v.BuddySeconds)||!validBubbleSeconds(v.BuddyAppSeconds){return false}
 if v.Theme!="system"&&v.Theme!="light"&&v.Theme!="dark"{return false}
 if !uiStoryLook.MatchString(v.StoryLook)||!uiStoryLook.MatchString(v.RecapLook){return false}
 if len(v.BuddyMute)>5||len(v.BuddySaid)>1500||len(v.BuddySaidAt)>1500{return false}
 for _,n:=range v.BuddySaid{if n<0||n>=1000000007{return false}}
 for _,n:=range v.BuddySaidAt{if n<0||n>10000000{return false}}
 for _,k:=range v.BuddyMute{if k!="medal"&&k!="streak"&&k!="challenge"&&k!="care"&&k!="days"{return false}}
 for _,keys:=range [][]string{v.Read,v.Dismissed}{
  if len(keys)>180{return false}
  for _,k:=range keys{if !uiEventKey.MatchString(k){return false}}
 }
 return true
}
// buddyAppOff: whoever had switched Buddy off before this choice existed keeps a silent app window, too.
func (v uiSettings) buddyAppOff()bool{if v.BuddyAppOff==nil{return v.DesktopBuddyOff};return *v.BuddyAppOff}
// buddyMuted reports whether the person switched this kind of message off. The message stays in the history.
func (v uiSettings) buddyMuted(title string)bool{
 kind:=""
 switch{
 case strings.HasPrefix(title,"Wartung prüfen"):kind="care"
 case festiveTitle(title):kind="days"
 case strings.HasPrefix(title,"Neue Monatsherausforderung"):kind="challenge"
 case strings.HasPrefix(title,"Deine Druckserie"),strings.HasPrefix(title,"Serie gerettet"),strings.HasPrefix(title,"Druckserie unterbrochen"):kind="streak"
 case strings.HasPrefix(title,"Monatliche Herausforderung · "),strings.HasPrefix(title,"Geheime Medaille · "),title==aprilTitle,title==lostTitle,title=="Neue geheime Medaillen",buddyMedalTitle.MatchString(title):kind="medal"
 }
 for _,k:=range v.BuddyMute{if k==kind{return true}}
 return false
}
func readUISettings(dir string)(uiSettings,error){
 uiSettingsMu.Lock();defer uiSettingsMu.Unlock()
 v:=uiSettings{Theme:"system"}
 b,e:=os.ReadFile(filepath.Join(dir,"ui-settings.json"))
 if os.IsNotExist(e){return v,nil};if e!=nil{return v,e}
 if len(b)>64000||json.Unmarshal(b,&v)!=nil||!validUISettings(v){return uiSettings{Theme:"system"},fmt.Errorf("Oberflächeneinstellungen ungültig")}
 return v,nil
}
func writeUISettings(dir,payload string)(uiSettings,error){
 var v uiSettings
 if len(payload)>60000||json.Unmarshal([]byte(payload),&v)!=nil||!validUISettings(v){return v,fmt.Errorf("Oberflächeneinstellungen ungültig")}
 uiSettingsMu.Lock();defer uiSettingsMu.Unlock()
 f,e:=os.CreateTemp(dir,"ui-settings-*.tmp");if e!=nil{return v,e};defer os.Remove(f.Name())
 e=json.NewEncoder(f).Encode(v)
 if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e==nil{e=os.Rename(f.Name(),filepath.Join(dir,"ui-settings.json"))}
 return v,e
}
