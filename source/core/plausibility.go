package main

import (
 "fmt"
 "math"
 "sort"
 "strings"
 "time"
)

// This is an evidence-based local quality check, not a proof of a real print.
const zeroMaterialID = "confirmed-zero"
func zeroMaterial() []Material { return []Material{{ID:zeroMaterialID}} }
func explicitZero(parts []Material) bool {
 if len(parts)==0 { return false }
 for _,p:=range parts { if p.Grams!=0 || p.Meters!=0 { return false } }
 for _,p:=range parts { if p.ID==zeroMaterialID { return true } }
 return false
}
func assessPrint(j Job, t time.Time) (string,string,bool) {
 if j.State!="FINISH" && j.State!="FAILED" { return "","",false }
 if j.Last<=0 || j.Seconds<0 || (j.Start>0 && j.Last<j.Start) {return "excluded","Ungültige Zeitangaben",false}
 if j.Start>0 && j.Seconds>j.Last-j.Start+120 {return "review","Erfasste Druckzeit überschreitet die gesamte Auftragsdauer",false}
 if j.Last>t.Unix()+300 {return "review","Abschlusszeit liegt in der Zukunft",false}
 if j.State=="FAILED" {return "","",false}
 var grams,meters float64
 for _,p:=range j.Parts {
  if math.IsNaN(p.Grams)||math.IsNaN(p.Meters)||math.IsInf(p.Grams,0)||math.IsInf(p.Meters,0)||p.Grams<0||p.Meters<0 {return "excluded","Ungültige Verbrauchswerte",false}
  grams+=p.Grams;meters+=p.Meters
 }
 if strings.Contains(j.Note,"Datei abgelehnt")||strings.Contains(j.CacheNote,"Datei abgelehnt") {return "review","Dateizuordnung konnte nicht bestätigt werden",false}
 if explicitZero(j.Parts) {return "excluded","Explizit kein Filamentverbrauch gemeldet",false}
 if j.CachePlan>0 && j.Seconds>0 && j.Start>0 && !j.Partial && !plausibleTime(j,j.CachePlan) {return "review","Erfasste Zeit weicht deutlich von der Slicerzeit ab",false}
 if grams>0 && meters>0 && (grams/meters<.1||grams/meters>25) {return "review","Gewicht und Filamentlänge passen ungewöhnlich schlecht zusammen",false}
 if j.Seconds>=6*3600 && (grams>0||meters>0) {
  hours:=float64(j.Seconds)/3600
  if (grams==0||grams/hours<.05)&&(meters==0||meters/hours<.02) {return "review","Sehr geringer Materialverbrauch für die lange Druckzeit",false}
 }
 if j.Seconds>0 && grams/(float64(j.Seconds)/3600)>1500 {return "review","Ungewöhnlich hoher Materialverbrauch pro Stunde",false}
 if grams<=0 && meters<=0 {return "unknown","Keine Verbrauchsdaten. Persönliche Statistik bleibt erhalten.",false}
 if j.Partial || j.Start<=0 || j.Seconds<=0 {return "unknown","Zeitmessung unvollständig",false}
 if strings.Contains(strings.ToLower(j.Note),"manuell") {return "unknown","Manuell ergänzte Verbrauchsdaten",false}
 if j.CachePlan<=0 {return "unknown","Keine zugeordnete Slicerzeit für unabhängigen Zeitvergleich",false}
 if j.Imported{return "unknown","Übertragener Druckauftrag; persönliche Statistik bleibt erhalten.",false}
 return "plausible","Zeit und verfügbare Materialdaten plausibel; keine externe Verifizierung",true
}

// Deduplicate only strong identities; identical filenames or reruns on later dates are valid.
func checkedJobs(jobs []Job,t time.Time) []Job {
 out:=append([]Job{},jobs...)
 order:=make([]int,0,len(out))
 for i:=range out {
  j:=&out[i]
  j.Nozzle=nozzleSizes(j.Nozzle)
  j.NozzlePlan=nozzleSizes(j.NozzlePlan)
  j.setFileNozzle(j.Parts)
  j.Plausibility,j.PlausibilityReason,j.RankCandidate=assessPrint(*j,t)
  j.SupplementSeconds=0
  if j.Plausibility!="excluded"&&j.Plausibility!="review" {j.SupplementSeconds=supplementSeconds(*j)}
  if j.SupplementSeconds>0 {j.PlausibilityReason="Zeitlücke erkannt; fehlende Druckzeit aus der Druckdatei ergänzt"}
  if j.State=="FINISH"||j.State=="FAILED" {order=append(order,i)}
 }
 score:=func(j Job)int {
  n:=0
  if j.Plausibility!="excluded" {n+=16}
  if j.State=="FINISH" {n+=8}
  if len(j.Parts)>0 {n+=4}
  if !j.Partial {n+=2}
  if j.CachePlan>0 {n++}
  return n
 }
 sort.SliceStable(order,func(i,k int)bool{
  a,b:=out[order[i]],out[order[k]]
  if score(a)!=score(b) {return score(a)>score(b)}
  if a.Last!=b.Last{return a.Last>b.Last}
  return a.ID<b.ID
 })
 seen:=map[string]bool{}
 for _,i:=range order {
  j:=&out[i]
  keys:=[]string{}
  if j.ID!="" {keys=append(keys,"id:"+j.ID)}
  if j.SN!=""&&j.Start>0 {
   if j.Task!=""&&j.Task!="0" {keys=append(keys,fmt.Sprintf("task:%s:%s:%d",j.SN,j.Task,j.Start))}
   if j.Last>j.Start {keys=append(keys,fmt.Sprintf("interval:%s:%d:%d",j.SN,j.Start,j.Last))}
  }
  dup:=false
  for _,k:=range keys {if seen[k] {dup=true}}
  if dup {j.Plausibility="excluded";j.SupplementSeconds=0;j.PlausibilityReason="Doppelt erfasster Druckauftrag";j.RankCandidate=false;continue}
  for _,k:=range keys {seen[k]=true}
 }
 // Short 100% fragments next to a confirmed finish are not new prints.
 for i:=range out {
  j:=&out[i]
  if j.State!="UNKNOWN" || !j.Partial || j.Progress!=100 || j.Seconds<0 || j.Seconds>5 || j.Start<=0 || j.Last<j.Start || j.Last-j.Start>20 {continue}
  for k:=range out {
   if i==k {continue}
   other:=out[k]
   if other.State!="FINISH" || other.Plausibility=="excluded" || other.Start<=0 || other.Last<other.Start || difference(j.Start,other.Start)>30 || difference(j.Last,other.Start)>30 || !sameBambuFile(*j,other) {continue}
   j.Plausibility="excluded";j.PlausibilityReason="Doppelter 100-%-Statuseintrag neben abgeschlossenem Druck";j.RankCandidate=false;break
  }
 }
 return out
}
func awardJobs(jobs []Job,t time.Time) []Job {
 out:=checkedJobs(jobs,t)
 n:=0
 for _,j:=range out {if j.Plausibility!="excluded" {out[n]=j;n++}}
 return out[:n]
}
