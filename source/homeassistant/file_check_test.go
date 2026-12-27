package main

import (
 "fmt"
 "path/filepath"
 "testing"
 bolt "go.etcd.io/bbolt"
)
func TestRecordFileCheckPreservesJob(t *testing.T) {
 old:=db
 var e error
 db,e=bolt.Open(filepath.Join(t.TempDir(),"test.db"),0600,nil);if e!=nil{t.Fatal(e)}
 defer func(){db.Close();db=old}()
 j:=Job{ID:"test-job",SN:"test-device",Task:"42",State:"FINISH",Start:100,Last:200,Seconds:100,Parts:[]Material{{Grams:12,Meters:4}}}
 if e:=save("jobs",j.ID,j);e!=nil{t.Fatal(e)}
 recordFileCheck(j.ID,fmt.Errorf("Datei HTTP 404"))
 got:=readJob(j.ID)
 if got.LastFileCheckNote!="Datei HTTP 404"||got.LastFileCheckAt<=0||got.Seconds!=100||got.Last!=200||len(got.Parts)!=1||got.Parts[0].Grams!=12{t.Fatalf("%+v",got)}
 recordFileCheck(j.ID,nil)
 if got=readJob(j.ID);got.LastFileCheckNote!="Dateiprüfung abgeschlossen"{t.Fatalf("%+v",got)}
}
