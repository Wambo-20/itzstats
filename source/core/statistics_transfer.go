package main

import (
 "encoding/json"
 "fmt"
 "io"
 "math"
 "strings"
 "time"

 bolt "go.etcd.io/bbolt"
)

const statisticsTransferLimit = 32 << 20
const statisticsTransferKind = "itzstats-statistics-transfer"
type StatisticsTransfer struct {
 Kind string
 Version int
 Created int64
 Jobs []Job
}
type TransferResult struct{Added, Skipped int}
func terminalTransferState(s string) bool {return s=="FINISH"||s=="FAILED"||s=="UNKNOWN"}
func makeStatisticsTransfer(jobs []Job,t time.Time) StatisticsTransfer {
 out:=StatisticsTransfer{Kind:statisticsTransferKind,Version:1,Created:t.Unix(),Jobs:[]Job{}}
 for _,j:=range jobs {
  if j.ID==""||!terminalTransferState(j.State)||j.Last<=0||j.Last>t.Unix(){continue}
  out.Jobs=append(out.Jobs,j)
 }
 return out
}
func readStatisticsTransfer(r io.Reader,t time.Time)(StatisticsTransfer,error){
 var v StatisticsTransfer
 d:=json.NewDecoder(r)
 if err:=d.Decode(&v);err!=nil{return v,fmt.Errorf("Keine lesbare itzStats-Transferdatei")}
 var extra any
 if d.Decode(&extra)!=io.EOF{return v,fmt.Errorf("Unerwartete Daten in Transferdatei")}
 if v.Kind!=statisticsTransferKind||v.Version!=1||v.Created<=0||len(v.Jobs)>100000{return v,fmt.Errorf("Transferformat oder Version nicht unterstützt")}
 seen:=map[string]bool{}
 for _,j:=range v.Jobs{
  if j.ID==""||len(j.ID)>32768||j.SN==""||len(j.SN)>1024||!terminalTransferState(j.State)||j.Last<=0||j.Last>t.Add(time.Minute).Unix()||j.Progress<0||j.Progress>100||len(j.Parts)>64||seen[j.ID]{return v,fmt.Errorf("Ungültige oder doppelte Auftragsdaten in Transferdatei")}
  seen[j.ID]=true
  if j.PersonalLabel!=""&&(!validPersonalLabel(j.PersonalLabel)||(j.State=="FINISH"&&j.PersonalLabel!="test")||j.State=="UNKNOWN"){return v,fmt.Errorf("Ungültige Druckkennzeichnung")}
  if j.Start<0||j.Seconds<0||j.Start>j.Last{return v,fmt.Errorf("Ungültige Druckzeit in Transferdatei")}
  for _,p:=range j.Parts{if p.Grams<0||p.Meters<0||p.Grams>=1e6||p.Meters>=1e6||math.IsNaN(p.Grams)||math.IsNaN(p.Meters)||math.IsInf(p.Grams,0)||math.IsInf(p.Meters,0){return v,fmt.Errorf("Ungültige Materialdaten")}}
 }
 return v,nil
}
func transferKeys(j Job) []string {
 keys:=[]string{"id:"+j.ID}
 if j.SN!=""&&j.Start>0{
  if j.Task!=""&&j.Task!="0"{keys=append(keys,fmt.Sprintf("task:%s:%s:%d",j.SN,j.Task,j.Start))}
  if j.Last>j.Start{keys=append(keys,fmt.Sprintf("interval:%s:%d:%d",j.SN,j.Start,j.Last))}
 }
 return keys
}
func importStatisticsTransfer(v StatisticsTransfer,t time.Time)(TransferResult,error){
 mu.Lock();defer mu.Unlock()
 var result TransferResult
 err:=db.Update(func(tx *bolt.Tx)error{
  jobs,e:=tx.CreateBucketIfNotExists([]byte("jobs"));if e!=nil{return e}
  marks,e:=tx.CreateBucketIfNotExists([]byte(personalMarkBucket));if e!=nil{return e}
  known:=map[string]bool{};existing:=[]Job{}
  if e=jobs.ForEach(func(k,b []byte)error{var j Job;if json.Unmarshal(b,&j)==nil{for _,k:=range transferKeys(j){known[k]=true};var mark PersonalPrintMark;if json.Unmarshal(marks.Get(k),&mark)==nil&&mark.ID==j.ID{j.PersonalLabel=mark.Label};existing=append(existing,j)};return nil});e!=nil{return e}
  for _,j:=range v.Jobs{
   keys:=transferKeys(j);duplicate:=false
   for _,k:=range keys{if known[k]{duplicate=true}}
   if duplicate{result.Skipped++;continue}
   j.Imported=true;j.RankCandidate=false
   label:=j.PersonalLabel;j.PersonalLabel=""
   if e=jobs.Put([]byte(j.ID),encode(j));e!=nil{return e}
   if label!=""{if e=marks.Put([]byte(j.ID),encode(PersonalPrintMark{j.ID,label,t.Unix()}));e!=nil{return e}}
   j.PersonalLabel=label;existing=append(existing,j);for _,k:=range keys{known[k]=true};result.Added++
  }
  // Imported historic achievements must not replay all their notifications.
  nb,e:=tx.CreateBucketIfNotExists([]byte("notificationState"));if e!=nil{return e}
  var ns NotificationState;_ = json.Unmarshal(nb.Get([]byte("state")),&ns)
  if ns.Seen==nil{ns.Seen=map[string]bool{}}
  for _,c:=range collections(existing,t){for _,g:=range c.Categories{for _,p:=range g.Pins{if p.Date>0{ns.Seen[fmt.Sprintf("%d/%s/%g",c.Year,g.Key,p.Goal)]=true}}}}
  return nb.Put([]byte("state"),encode(ns))
 })
 return result,err
}
func transferSummary(r TransferResult)string{return fmt.Sprintf("%d Aufträge übernommen, %d bereits vorhanden und übersprungen.",r.Added,r.Skipped)}
func validTransferFilename(name string) bool{return strings.HasSuffix(strings.ToLower(name),".json")}
