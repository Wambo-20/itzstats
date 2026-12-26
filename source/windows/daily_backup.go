package main

import (
 "log"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"

 bolt "go.etcd.io/bbolt"
)

// Daily consistent database snapshot, independent of the legacy migration backup.
// Keep the latest seven dated snapshots. Never remove the only copy on error.
func dailySnapshot(dir string, now time.Time) error {
 folder:=filepath.Join(dir,"Backups")
 if err:=os.MkdirAll(folder,0700); err!=nil{return err}
 dst:=filepath.Join(folder,"statistik-"+now.Format("2006-01-02")+".db")
 if info,err:=os.Stat(dst);err==nil && info.Size()>0{return nil}
 f,err:=os.CreateTemp(folder,"snapshot-*.tmp")
 if err!=nil{return err}
 defer os.Remove(f.Name())
 err=db.View(func(tx *bolt.Tx)error{_,e:=tx.WriteTo(f);return e})
 if err==nil{err=f.Sync()}
 closeErr:=f.Close()
 if err!=nil{return err}
 if closeErr!=nil{return closeErr}
 if err=os.Rename(f.Name(),dst);err!=nil{return err}
 entries,err:=os.ReadDir(folder)
 if err!=nil{return err}
 var files []string
 for _,e:=range entries{
  name:=e.Name()
  if e.Type().IsRegular() && strings.HasPrefix(name,"statistik-") && strings.HasSuffix(name,".db"){
   if _,err:=time.Parse("2006-01-02",strings.TrimSuffix(strings.TrimPrefix(name,"statistik-"),".db"));err==nil{files=append(files,name)}
  }
 }
 sort.Strings(files)
 if len(files)>7{for _,name:=range files[:len(files)-7]{if err=os.Remove(filepath.Join(folder,name));err!=nil{return err}}}
 return nil
}
func monitorDailySnapshots(dir string,stop <-chan struct{}) {
 tick:=time.NewTicker(time.Hour)
 defer tick.Stop()
 for {
  if err:=dailySnapshot(dir,time.Now());err!=nil{log.Print("Tägliche Datensicherung fehlgeschlagen: ",err)}
  select{case <-stop:return;case <-tick.C:}
 }
}
