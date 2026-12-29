package main

import (
 "os"
 "path/filepath"
 "testing"
 "time"

 bolt "go.etcd.io/bbolt"
)

func TestMaintenanceAndDailySnapshot(t *testing.T) {
 dir:=t.TempDir()
 old:=db
 var err error
 db,err=bolt.Open(filepath.Join(dir,"statistik.db"),0600,nil)
 if err!=nil{t.Fatal(err)}
 defer func(){db.Close();db=old}()
 if err:=save("devices","test-sn",Device{SN:"test-sn"});err!=nil{t.Fatal(err)}
 if err:=save("jobs","test-job",Job{SN:"test-sn",Seconds:3600});err!=nil{t.Fatal(err)}
 if _,err:=maintenanceRequest("maintenanceDone",Device{SN:"test-sn",Name:"general_inspection"});err!=nil{t.Fatal(err)}
 e:=maintenanceEntryFor("test-sn")
 if e.Marks["general_inspection"].Seconds!=3600 || e.Marks["general_inspection"].At<=0{t.Fatal("baseline missing")}
 s:=NotificationState{}
 now:=time.Unix(e.Marks["general_inspection"].At,0)
 if got:=maintenanceReminders(&s,[]Job{{SN:"test-sn",Seconds:251*3600}},now);len(got)!=1{t.Fatalf("expected one reminder: %v",got)}
 if got:=maintenanceReminders(&s,[]Job{{SN:"test-sn",Seconds:251*3600}},now);len(got)!=0{t.Fatal("duplicate reminder")}
 if _,err:=maintenanceRequest("maintenanceDone",Device{SN:"test-sn",Name:"not-a-task"});err==nil{t.Fatal("invalid task accepted")}
 if _,err:=maintenanceRequest("maintenanceSelect",Device{SN:"test-sn",Name:"prusa-xl"});err!=nil{t.Fatal(err)}
 if e:=maintenanceEntryFor("test-sn");e.Profile!="prusa-xl"||len(e.Marks)!=0{t.Fatal("profile change did not reset marks")}
 if _,err:=maintenanceRequest("maintenanceSelect",Device{SN:"unknown",Name:"prusa-xl"});err==nil{t.Fatal("unknown device accepted")}
 start:=time.Date(2027,1,1,12,0,0,0,time.UTC)
 for i:=0;i<9;i++{if err:=dailySnapshot(dir,start.AddDate(0,0,i));err!=nil{t.Fatal(err)}}
 entries,err:=os.ReadDir(filepath.Join(dir,"Backups"))
 if err!=nil||len(entries)!=7{t.Fatalf("expected 7 backups: %v %v",entries,err)}
 copyDB,err:=bolt.Open(filepath.Join(dir,"Backups","statistik-2027-01-09.db"),0600,&bolt.Options{ReadOnly:true})
 if err!=nil{t.Fatal(err)}
 defer copyDB.Close()
 if err:=copyDB.View(func(tx *bolt.Tx)error{if tx.Bucket([]byte("maintenance"))==nil {t.Fatal("maintenance missing in snapshot")};return nil});err!=nil{t.Fatal(err)}
}


func TestMaintenanceSplitAndMigration(t *testing.T) {
 old:=maintenanceMark{At:100,Seconds:3600}
 updated:=maintenanceMark{At:200,Seconds:7200}
 e:=maintenanceNormalize(maintenanceEntry{SN:"test",Profile:"generic-fdm",Marks:map[string]maintenanceMark{"general_inspection":old,"belts":updated}})
 if e.Marks["guides"]!=old||e.Marks["bed"]!=old||e.Marks["belts"]!=updated {t.Fatalf("migration lost marks: %#v",e.Marks)}
 if len(e.Marks)!=6 {t.Fatalf("expected five checks plus legacy mark: %#v",e.Marks)}
}

func TestMaintenanceAutoProfile(t *testing.T) {
 for _,tc:=range []struct{device Device;want string}{
  {Device{Name:"Prusa XL",Brand:"prusa"},"prusa-xl"},
  {Device{Name:"CORE One",Brand:"prusa"},"prusa-core-one"},
  {Device{Name:"Franks Drucker",Brand:"prusa"},"generic-fdm"},
  {Device{Name:"XL",Brand:"bambu"},"generic-fdm"},
  {Device{Name:"Snapmaker U1",Brand:"moonraker"},"snapmaker-u1"},
 } {if got:=maintenanceAutoProfile(tc.device);got!=tc.want{t.Errorf("%s: got %s want %s",tc.device.Name,got,tc.want)}}
}
