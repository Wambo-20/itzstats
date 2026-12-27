package main

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "regexp"
 "sync"
)

// UI preferences are deliberately independent of the statistics database and
// the encrypted pairing. In Windows server mode they remain on the PC.
type uiSettings struct {
 Theme string
 Expanded bool
 DesktopBuddyOff bool
 BuddySeconds int `json:",omitempty"`
 Read []string
 Dismissed []string
}
var uiSettingsMu sync.Mutex
var uiEventKey = regexp.MustCompile("^[0-9]+:[0-9a-f]{16}$")
func validBuddySeconds(seconds int)bool{return seconds==0||seconds==10||seconds==20||seconds==60}
func validUISettings(v uiSettings) bool {
 if !validBuddySeconds(v.BuddySeconds){return false}
 if v.Theme!="system"&&v.Theme!="light"&&v.Theme!="dark"{return false}
 for _,keys:=range [][]string{v.Read,v.Dismissed}{
  if len(keys)>180{return false}
  for _,k:=range keys{if !uiEventKey.MatchString(k){return false}}
 }
 return true
}
func readUISettings(dir string)(uiSettings,error){
 uiSettingsMu.Lock();defer uiSettingsMu.Unlock()
 v:=uiSettings{Theme:"system"}
 b,e:=os.ReadFile(filepath.Join(dir,"ui-settings.json"))
 if os.IsNotExist(e){return v,nil};if e!=nil{return v,e}
 if len(b)>16000||json.Unmarshal(b,&v)!=nil||!validUISettings(v){return uiSettings{Theme:"system"},fmt.Errorf("Oberflächeneinstellungen ungültig")}
 return v,nil
}
func writeUISettings(dir,payload string)(uiSettings,error){
 var v uiSettings
 if len(payload)>15000||json.Unmarshal([]byte(payload),&v)!=nil||!validUISettings(v){return v,fmt.Errorf("Oberflächeneinstellungen ungültig")}
 uiSettingsMu.Lock();defer uiSettingsMu.Unlock()
 f,e:=os.CreateTemp(dir,"ui-settings-*.tmp");if e!=nil{return v,e};defer os.Remove(f.Name())
 e=json.NewEncoder(f).Encode(v)
 if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e==nil{e=os.Rename(f.Name(),filepath.Join(dir,"ui-settings.json"))}
 return v,e
}
