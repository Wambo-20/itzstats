package main
import("encoding/json";"fmt";"os";"path/filepath";"time";"unsafe")
func exportStatisticsFile()(string,error){
 var jobs []Job
 if desktopMode=="server" {
  g:=currentGreen();if g==nil{return "",fmt.Errorf("Keine Datenquelle verbunden")}
  raw,e:=g.read("status");if e!=nil{return "",e}
  var snapshot struct{Jobs []Job};if e=json.Unmarshal(raw,&snapshot);e!=nil||snapshot.Jobs==nil{return "",fmt.Errorf("Druckverlauf konnte nicht gelesen werden")};jobs=snapshot.Jobs
 }else if desktopMode=="local"{jobs=withPersonalMarks(rows[Job]("jobs"))}else{return "",fmt.Errorf("Bitte eine Datenquelle auswählen")}
 now:=time.Now();v:=makeStatisticsTransfer(jobs,now)
 b,e:=json.Marshal(v);if e!=nil{return "",e};if len(b)>statisticsTransferLimit{return "",fmt.Errorf("Transferdatei überschreitet 32 MiB")}
 dir:=filepath.Join(root,"Transfer");if e=os.MkdirAll(dir,0700);e!=nil{return "",e}
 file,e:=os.CreateTemp(dir,"itzStats-Transfer-"+now.Format("20060102-150405")+"-*.json");if e!=nil{return "",e}
 name:=file.Name();_,e=file.Write(b);ce:=file.Close();if e==nil{e=ce};if e!=nil{os.Remove(name);return "",e}
 openFolder(dir)
 return name,nil
}
func openFolder(dir string){
 shell.NewProc("ShellExecuteW").Call(hwnd,0,uintptr(unsafe.Pointer(ptr(dir))),0,0,1)
}
