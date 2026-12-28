package main
import("bytes";"encoding/json";"strings";"testing";"time";bolt "go.etcd.io/bbolt")
func TestStatisticsTransferRoundTrip(t *testing.T){
 old:=db;var err error;db,err=bolt.Open(t.TempDir()+"/test.db",0600,nil);if err!=nil{t.Fatal(err)};defer func(){db.Close();db=old}()
 now:=time.Date(2027,1,16,12,0,0,0,time.UTC);job:=Job{ID:"first",SN:"printer",State:"FINISH",Start:now.Unix()-3600,Last:now.Unix(),Seconds:3600,Parts:[]Material{{Grams:20,Meters:5}},PersonalLabel:"test"}
 file:=makeStatisticsTransfer([]Job{job,{ID:"active",SN:"printer",State:"RUNNING",Last:now.Unix()}},now);if len(file.Jobs)!=1{t.Fatal(file)}
 raw,_:=json.Marshal(file);if strings.Contains(string(raw),"Secret")||strings.Contains(string(raw),"FilePin"){t.Fatal("credentials in transfer")}
 decoded,e:=readStatisticsTransfer(bytes.NewReader(raw),now);if e!=nil{t.Fatal(e)}
 result,e:=importStatisticsTransfer(decoded,now);if e!=nil||result.Added!=1||result.Skipped!=0{t.Fatal(result,e)}
 result,e=importStatisticsTransfer(decoded,now);if e!=nil||result.Added!=0||result.Skipped!=1{t.Fatal(result,e)}
 got:=withPersonalMarks(rows[Job]("jobs"));if len(got)!=1||got[0].PersonalLabel!="test"||!got[0].Imported||got[0].Parts[0].Grams!=20{t.Fatal(got)}
 bad:=append(append([]byte(nil),raw...),[]byte("{}")...);if _,e=readStatisticsTransfer(bytes.NewReader(bad),now);e==nil{t.Fatal("trailing data accepted")}
 decoded.Jobs=append(decoded.Jobs,job);dup,_:=json.Marshal(decoded);if _,e=readStatisticsTransfer(bytes.NewReader(dup),now);e==nil{t.Fatal("duplicate id accepted")}
 if _,e=readStatisticsTransfer(strings.NewReader("{\"Kind\":\"wrong\",\"Version\":1}"),now);e==nil{t.Fatal("wrong format accepted")}
}
