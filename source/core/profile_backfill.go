package main

import (
 "fmt"
 "math"
 "sort"
 "strings"
 "sync"
 "time"
)

// Add metadata only. Never replace, redistribute or sum already recorded consumption.
func profileMissing(j Job) bool {
 if j.ID==""||j.State!="FINISH"||j.Plausibility=="excluded"||strings.HasPrefix(j.Note,"Manuell")||explicitZero(j.Parts)||strings.HasPrefix(j.SN,"MOON")||strings.HasPrefix(j.SN,"CREAL"){return false}
 for _,p:=range j.Parts {if p.Profile==""&&(p.Grams>0||p.Meters>0){return true}}
 return false
}
func sameProfileAmount(a,b float64,tol float64)bool{return !math.IsNaN(a)&&!math.IsNaN(b)&&!math.IsInf(a,0)&&!math.IsInf(b,0)&&a>=0&&b>=0&&math.Abs(a-b)<=tol}
func profilePartCompatible(a,b Material)bool{
 if a.ID!=""&&b.ID!=""&&a.ID!=b.ID{return false}
 if !sameProfileAmount(a.Grams,b.Grams,0.02)||!sameProfileAmount(a.Meters,b.Meters,0.0002){return false}
 if a.Type!=""&&a.Type!="G-Code"&&a.Type!="Unbekannt"&&b.Type!=""&&b.Type!="G-Code"&&b.Type!="Unbekannt"&&!strings.EqualFold(a.Type,b.Type){return false}
 if a.Color!=""&&b.Color!=""&&!strings.EqualFold(a.Color,b.Color){return false}
 if a.Profile!=""&&b.Profile!=""&&a.Profile!=b.Profile{return false}
 if a.Vendor!=""&&b.Vendor!=""&&a.Vendor!=b.Vendor{return false}
 return true
}
func mergeFilamentProfiles(original,parsed []Material)([]Material,bool){
 if len(original)==0||len(original)!=len(parsed)||len(original)>64||explicitZero(original)||explicitZero(parsed){return nil,false}
 out:=append([]Material(nil),original...);used:=map[int]bool{};changed:=false
 for i,a:=range original {
  match:=-1
  for k,b:=range parsed {if profilePartCompatible(a,b){if match!=-1{return nil,false};match=k}}
  if match<0||used[match]{return nil,false};used[match]=true
  b:=parsed[match]
  if v:=safeFilamentText(b.Profile);out[i].Profile==""&&v!=""{out[i].Profile=v;changed=true}
  if v:=safeFilamentText(b.Vendor);out[i].Vendor==""&&v!=""&&out[i].Profile!=""{out[i].Vendor=v;changed=true}
 }
 return out,changed
}
func saveBackfilledProfiles(id string,parsed []Material)bool{
 mu.Lock();defer mu.Unlock()
 j:=readJob(id)
 if !profileMissing(j){return false}
 parts,changed:=mergeFilamentProfiles(j.Parts,parsed);if !changed{return false}
 j.Parts=parts
 if save("jobs",id,j)!=nil{return false}
 if w:=fleet[j.SN];w!=nil&&w.job.ID==id{w.job=j}
 return true
}
func profilePrusaMissing(j Job)bool{return strings.HasPrefix(j.SN,"PRUSA")&&j.ID!=""&&j.State=="FINISH"&&j.Plausibility!="excluded"&&len(j.Parts)==0}

// Serialize historical reads. Background reads are attempted on idle online printers only;
// active recording and manual checks remain independent of this slow maintenance pass.
var profileBackfillMu sync.Mutex
func profileDevice(j Job)(Device,error){
 mu.Lock();defer mu.Unlock()
 w:=fleet[j.SN]
 if w==nil{return Device{},fmt.Errorf("Drucker nicht eingerichtet")}
 if !w.s.Online{return Device{},fmt.Errorf("Drucker offline")}
 if w.s.Printing||active(w.job.State)||(w.d.Brand=="prusa"&&w.fetching!="")||(w.d.Brand!="prusa"&&w.fetching==w.job.ID&&len(w.job.Parts)==0&&now()-w.job.Last<120){return Device{},fmt.Errorf("Drucker beschäftigt; bitte Druckende abwarten")}
 return w.d,nil
}
func backfillBambuParts(d Device,code string,j Job)([]Material,string){
 if validMD5(j.MD5){a,n,_:=extract(d,code,j);return a,n}
 if d.FilePin==""{return nil,"Dateizugriff nicht eingerichtet"}
 c,_,e:=files(d,code);if e!=nil{return nil,"FTPS · "+reason(e)};defer c.Quit()
 report:=inventory(c,j)
 p,count:=choose(report.Names,j)
 if count!=1||p==""{return nil,"Kein eindeutiger Dateiname im Druckerspeicher"}
 a,n,e:=readMedia(c,p,j);if e!=nil{return nil,"FTPS · "+reason(e)};return a,n
}
func recoverFilamentProfile(j Job,network bool) error {
 if !profileMissing(j)&&!profilePrusaMissing(j){return fmt.Errorf("Keine fehlenden Filamentprofile")}
 if !strings.HasPrefix(j.SN,"PRUSA") {
  if a,_:=cached(j);len(a)>0&&saveBackfilledProfiles(j.ID,a){return nil}
 }
 if !network{return fmt.Errorf("Keine eindeutigen Profile im lokalen Cache")}
 d,err:=profileDevice(j);if err!=nil{return err}
 var parts []Material;var note string
 if d.Brand=="prusa"||strings.HasPrefix(j.SN,"PRUSA"){
  parts,note,err=prusaHistoricalParts(j);if err!=nil{return err}
 }else if d.Brand=="moonraker"||d.Brand=="creality"||strings.HasPrefix(j.SN,"MOON")||strings.HasPrefix(j.SN,"CREAL") {return fmt.Errorf("Filamentprofile werden von dieser API nicht geliefert")
 }else{
  code,e:=protect(d.Secret,false);if e!=nil{return e}
  parts,note=backfillBambuParts(d,code,j)
 }
 if len(parts)==0{return fmt.Errorf("%s",note)}
 if profilePrusaMissing(j){return amend(j.ID,parts,note,false)}
 if !saveBackfilledProfiles(j.ID,parts){return fmt.Errorf("Kein eindeutiges Filamentprofil gefunden oder gespeicherte Verbrauchswerte stimmen nicht überein")}
 return nil
}
func retryFilamentProfile(j Job)error{
 if !profileBackfillMu.TryLock(){return fmt.Errorf("Eine Dateiprüfung läuft bereits. Bitte erneut versuchen.")};defer profileBackfillMu.Unlock()
 return recoverFilamentProfile(j,true)
}
func profileBackfillLoop(stop <-chan struct{}){
 recheckMu.Lock();recheckClose=stop;recheckMu.Unlock()
 // A small bounded background pass after startup, then gradually through the history.
 last:=map[string]time.Time{}
 tick:=time.NewTicker(12*time.Second);defer tick.Stop()
 for {
  select {case <-stop:return;case <-tick.C:}
  if !profileBackfillMu.TryLock(){continue}
  func(){
   defer profileBackfillMu.Unlock()
   jobs:=rows[Job]("jobs");sort.Slice(jobs,func(a,b int)bool{return jobs[a].Last>jobs[b].Last})
   settleTimes(jobs)
   t:=time.Now();checks:=0
   for _,j:=range jobs {
    select {case <-stop:return;default:}
    if cutNameMissing(j,t){
     // Once per start: the file is either still on the printer or gone.
     if !last[j.ID].IsZero(){continue}
     if _,e:=profileDevice(j);e!=nil{continue}
     last[j.ID]=t
     _=recoverCutName(j)
     return
    }
    if (!profileMissing(j)&&!profilePrusaMissing(j))||t.Sub(last[j.ID])<time.Hour{continue}
    if checks>=20{return};checks++
    if !strings.HasPrefix(j.SN,"PRUSA") {if a,_:=cached(j);len(a)>0&&saveBackfilledProfiles(j.ID,a){last[j.ID]=t;continue}}
    if _,e:=profileDevice(j);e!=nil{last[j.ID]=t.Add(-55*time.Minute);continue}
    last[j.ID]=t
    _=recoverFilamentProfile(j,true)
    // At most one network lookup per pass, regardless of outcome.
    return
   }
  }()
 }
}
