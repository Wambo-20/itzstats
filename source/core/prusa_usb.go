package main

import (
 "fmt"
 "net/url"
 "path"
 "strings"
 "time"
)

// All paths originate on the configured printer. Never follow redirects, outside URLs,
// path traversal or ambiguous long/short filenames.
type prusaUSBEntry struct {
 Name string `json:"name"`
 DisplayName string `json:"display_name"`
 Path string `json:"path"`
 Type string `json:"type"`
 MTime int64 `json:"m_timestamp"`
 Refs struct{ Download string `json:"download"` } `json:"refs"`
 Children []prusaUSBEntry `json:"children"`
 Files []prusaUSBEntry `json:"files"`
}
func prusaURL(p string) string {return (&url.URL{Path:p}).EscapedPath()}
func prusaUSBPath(s string) string {
 if s=="" || strings.ContainsAny(s,"\\\r\n\x00") || strings.Contains(s,"//") {return ""}
 if !strings.HasPrefix(s,"/") {s="/usb/"+s}
 if path.Clean(s)!=s || !strings.HasPrefix(s,"/usb/") {return ""}
 return s
}
// Directory listings on Buddy firmware may require a trailing slash.
func prusaUSBDirectory(p string) bool {
 if !strings.HasSuffix(p,"/"){return false}
 clean:=strings.TrimSuffix(p,"/")
 if path.Clean(clean)!=clean{return false}
 for _,prefix:=range []string{"/api/v1/files/usb","/api/files/usb"} {
  if clean==prefix||strings.HasPrefix(clean,prefix+"/"){return true}
 }
 return false
}
// Normalize only known relative local USB paths. Preserve exact case and FAT aliases.
func prusaJobUSBPath(s string) string {
 if s==""{return ""}
 if strings.HasPrefix(s,"/api/v1/files/usb/"){s=strings.TrimPrefix(s,"/api/v1/files");s=strings.TrimSuffix(s,"/raw")}
 if strings.HasPrefix(s,"/api/files/usb/"){s=strings.TrimPrefix(s,"/api/files");s=strings.TrimSuffix(s,"/raw")}
 if strings.HasPrefix(s,"usb/"){s="/"+s}
 if strings.HasPrefix(s,"/usb/") {
  if u,e:=url.ParseRequestURI(s);e==nil&&u.RawQuery==""&&u.Fragment=="" {s=u.Path}
 }
 p:=prusaUSBPath(s)
 if !prusaPrintName(p){return ""}
 return p
}
// PrusaLink JobFilePrint reports path as a directory and name as the short FAT
// filename on some firmware versions. Other versions report a full file path.
// A bare name is deliberately returned as bare: the USB walk must disambiguate it.
func prusaFileLocation(file, name, display string) string {
 var bare string
 for _,v:=range []string{name,display} {
  if v!=""&&!strings.ContainsAny(v,"/\\\r\n\x00")&&prusaPrintName(v) {bare=v;break}
 }
 if file=="" {return bare}
 if prusaJobUSBPath(file)!="" {
  if strings.Contains(file,"/") {return prusaJobUSBPath(file)}
  return file
 }
 dir:=file
 if dir=="usb"||strings.HasPrefix(dir,"usb/"){dir="/"+dir}
 if u,e:=url.ParseRequestURI(dir);e==nil&&!u.IsAbs()&&u.Host==""&&u.RawQuery==""&&u.Fragment=="" {dir=u.Path}else{return ""}
 dir=strings.TrimSuffix(dir,"/")
 if bare==""||strings.ContainsAny(dir,"\\\r\n\x00")||strings.Contains(dir,"//")||path.Clean(dir)!=dir||(dir!="/usb"&&!strings.HasPrefix(dir,"/usb/")){return ""}
 return prusaJobUSBPath(dir+"/"+bare)
}
func prusaJobLocation(j prusaJob) string {
 f:=prusaFileLocation(j.File.Path,j.File.Name,j.File.DisplayName)
 if prusaDownloadValid(j.File.Refs.Download) {
  ref:=prusaJobUSBPath(j.File.Refs.Download)
  if ref!=""&&(f==""||(!strings.Contains(f,"/")&&(prusaNameEqual(f,path.Base(ref))||prusaNameEqual(j.File.Name,path.Base(ref))))) {return ref}
 }
 return f
}
func prusaSameJobFile(a,b prusaJob,task string) bool {
 if a.ID==nil||b.ID==nil||fmt.Sprint(*a.ID)!=task||fmt.Sprint(*b.ID)!=task{return false}
 x,y:=prusaJobLocation(a),prusaJobLocation(b)
 if x==""||y==""||!strings.EqualFold(x,y){return false}
 if a.File.Name!=""&&b.File.Name!=""&&!prusaNameEqual(a.File.Name,b.File.Name){return false}
 if a.File.DisplayName!=""&&b.File.DisplayName!=""&&!prusaNameEqual(a.File.DisplayName,b.File.DisplayName){return false}
 if a.File.Refs.Download!=""&&b.File.Refs.Download!=""&&a.File.Refs.Download!=b.File.Refs.Download {
  r1,r2:=prusaJobUSBPath(a.File.Refs.Download),prusaJobUSBPath(b.File.Refs.Download)
  if r1==""||r2==""||!strings.EqualFold(r1,r2){return false}
 }
 return true
}
func prusaRecordedFileMatches(j Job,d prusaJob) bool {
 f:=prusaJobLocation(d)
 if j.File=="" {return f!=""}
 if strings.EqualFold(j.File,f){return true}
 if strings.Contains(j.File,"/"){return false}
 return prusaNameEqual(j.File,d.File.Name)||prusaNameEqual(j.File,d.File.DisplayName)||prusaNameEqual(j.File,path.Base(f))
}
func prusaPrintName(n string) bool {
 switch strings.ToLower(path.Ext(n)){case ".gcode",".gco",".g",".bgcode",".bgc":return true};return false
}
func prusaNameEqual(a,b string) bool {return a!=""&&b!=""&&strings.EqualFold(a,b)}
func prusaDownloadValid(ref string) bool {
 u,e:=url.ParseRequestURI(ref)
 return e==nil&&!u.IsAbs()&&u.Host==""&&u.RawQuery==""&&u.Fragment==""&&!strings.ContainsAny(u.Path,"\\\r\n\x00")&&path.Clean(u.Path)==u.Path&&(strings.HasPrefix(u.Path,"/usb/")||strings.HasPrefix(u.Path,"/api/files/usb/")||strings.HasPrefix(u.Path,"/api/v1/files/usb/"))
}

// Query the directory holding the recorded file. Match exact FAT short name or
// exact long display name, not a fuzzy filename. A bare name permits a bounded
// walk of USB folders; an ambiguous result is never assigned.
func prusaUSBLookup(c *prusaClient, file, display string)(prusaUSBEntry,string,error){
 file=prusaFileLocation(file,"",display)
 f:=prusaJobUSBPath(file)
 if f==""||!prusaPrintName(f){return prusaUSBEntry{},"",fmt.Errorf("PrusaLink · kein eindeutiger USB-Dateipfad")}
 base:=path.Base(f)
 folder:=path.Dir(f)
 bare:=!strings.Contains(strings.TrimPrefix(file,"/"),"/")
 queue:=[]string{folder};seen:=map[string]bool{}
 var found prusaUSBEntry;var foundPath string
 for len(queue)>0 {
  if len(seen)>=24 {return prusaUSBEntry{},"",fmt.Errorf("PrusaLink · USB-Suche zu umfangreich")}
  dir:=queue[0];queue=queue[1:];if seen[dir]{continue};seen[dir]=true
  var listing prusaUSBEntry
  // Try both directory URL forms, then the legacy endpoint. Never retry
  // authorization failures or redirects across endpoint variants.
  var err error
  for _,prefix:=range []string{"/api/v1/files","/api/files"} {
   for _,suffix:=range []string{"","/"} {
    listing=prusaUSBEntry{}
    err=c.json(prusaURL(prefix+dir+suffix),&listing)
    if err==nil{break}
    if strings.Contains(err.Error(),"HTTP 401")||strings.Contains(err.Error(),"HTTP 403")||strings.Contains(err.Error(),"HTTP 30"){return prusaUSBEntry{},"",err}
   }
   if err==nil{break}
  }
  if err!=nil{return prusaUSBEntry{},"",fmt.Errorf("PrusaLink · USB-Dateiliste nicht erreichbar: %v",err)}
  items:=listing.Children
  if len(items)==0&&len(listing.Files)>0 {for _,entry:=range listing.Files {if strings.EqualFold(entry.Name,path.Base(dir))&&strings.EqualFold(entry.Type,"folder"){items=append(items,entry.Children...)}else{items=append(items,entry)}}}
  for _,e:=range items {
   if e.Name==""||e.Name=="."||e.Name==".."||strings.ContainsAny(e.Name,"/\\\r\n\x00"){continue}
   candidate:=dir+"/"+e.Name
   if strings.EqualFold(e.Type,"FOLDER"){if bare{queue=append(queue,candidate)};continue}
   if !prusaPrintName(e.Name)&&!prusaPrintName(e.DisplayName){continue}
   // The listing's actual path is authoritative only within this directory.
   if real:=prusaJobUSBPath(e.Path);e.Path!=""&&real!=""&&path.Dir(real)==dir{candidate=real}
   if !prusaNameEqual(e.Name,base)&&!prusaNameEqual(e.DisplayName,base)&&!prusaNameEqual(e.DisplayName,display){continue}
   if foundPath!=""&&foundPath!=candidate{return prusaUSBEntry{},"",fmt.Errorf("PrusaLink · mehrere passende USB-Dateien")}
   found=e;foundPath=candidate
  }
 }
 if foundPath=="" {return prusaUSBEntry{},"",fmt.Errorf("PrusaLink · Datei nicht eindeutig auf dem USB gefunden")}
 return found,foundPath,nil
}
func prusaReadUSB(c *prusaClient,e prusaUSBEntry,p string)([]Material,string){
 var j prusaJob
 j.File.Name=e.Name;j.File.DisplayName=e.DisplayName;j.File.Path=p
 refs:=[]string{e.Refs.Download,prusaURL(p),prusaURL("/api/files"+p+"/raw"),prusaURL("/api/v1/files"+p+"/raw")}
 seen:=map[string]bool{};last:="PrusaLink · kein USB-Download"
 for _,ref:=range refs {
  if !prusaDownloadValid(ref)||seen[ref]{continue};seen[ref]=true
  j.File.Refs.Download=ref
  a,n:=prusaReadMaterialRaw(c,j);last=n
  if len(a)>0{return a,withPlan(strings.Split(n," · Slicerzeit")[0]+" · USB",prusaPlan(a))}
  // An authentication or redirect problem should not be bypassed.
  if strings.Contains(n,"HTTP 401")||strings.Contains(n,"HTTP 403")||strings.Contains(n,"HTTP 30"){return nil,n}
 }
 return nil,last
}
func prusaReadMaterial(c *prusaClient,j prusaJob)([]Material,string){
 a,n:=prusaReadMaterialRaw(c,j)
 if len(a)>0{return a,n}
 if !strings.Contains(n,"HTTP 404")&&!strings.Contains(n,"kein Dateilink")&&!strings.Contains(n,"keine sicheren Verbrauchsdaten")&&!strings.Contains(n,"ungültiger Dateilink")&&!strings.Contains(n,"Dateipfad nicht unterstützt")&&!strings.Contains(n,"kein unterstützter G-Code"){return nil,n}
 // The verified current job may already tell us its actual short USB path.
 // No directory listing is needed if the direct raw download succeeds.
 // Only use paths supplied by the job, not guessed FAT aliases.
 file:=prusaJobLocation(j)
 if file!=""&&strings.Contains(file,"/") {
  direct:=j;direct.File.Path=file;direct.File.Refs.Download=prusaURL(file)
  if direct.File.Refs.Download!=j.File.Refs.Download {
   if a,why:=prusaReadMaterialRaw(c,direct);len(a)>0{return a,withPlan(strings.Split(why," · Slicerzeit")[0]+" · USB",prusaPlan(a))}else if strings.Contains(why,"HTTP 401")||strings.Contains(why,"HTTP 403")||strings.Contains(why,"HTTP 30"){return nil,why}
  }
 }
 e,p,err:=prusaUSBLookup(c,file,j.File.DisplayName)
 if err!=nil{return nil,n+" · "+err.Error()}
 return prusaReadUSB(c,e,p)
}
func prusaTagPlan(parts []Material,values ...string) []Material {
 for _,v:=range values {
  pred:=headerPlan([]byte("; estimated printing time (normal mode) = "+v+"\n"))
  if pred>0&&len(parts)>0 {parts[0].PrusaPlan=pred;break}
 }
 return parts
}
func prusaPlan(parts []Material) int64 {for _,p:=range parts{if p.PrusaPlan>0{return p.PrusaPlan}};return 0}

// Explicit historical retry: exact USB match, unchanged file timestamp, and
// independent slicer-time comparison. No use of the current unrelated job.
func prusaHistoricalParts(j Job) ([]Material,string,error) {
 if j.State!="FINISH"||j.ID==""||j.Start<=0{return nil,"",fmt.Errorf("Auftrag nicht verfügbar")}
 mu.Lock();w:=fleet[j.SN];var d Device;if w!=nil{d=w.d};mu.Unlock()
 if w==nil||d.Brand!="prusa"{return nil,"",fmt.Errorf("Prusa-Drucker nicht eingerichtet")}
 key,err:=protect(d.Secret,false);if err!=nil{return nil,"",err}
 c:=newPrusaClient(d.IP,key);defer c.client.CloseIdleConnections()
 c.client.Timeout=15*time.Second
 var info prusaInfo
 if c.json("/api/v1/info",&info)!=nil||strings.TrimSpace(info.Serial)!=d.HardwareSerial{return nil,"",fmt.Errorf("PrusaLink · Druckeridentität nicht bestätigt")}
 return prusaReadHistorical(c,j)
}
func prusaReadHistorical(c *prusaClient,j Job)([]Material,string,error) {
 file:=j.File;if file==""{file=j.Name}
 e,p,err:=prusaUSBLookup(c,file,j.Name);if err!=nil{return nil,"",err}
 if e.MTime<=0||e.MTime>j.Start+120{return nil,"",fmt.Errorf("PrusaLink · Dateizeit nicht passend zum ursprünglichen Auftrag")}
 parts,n:=prusaReadUSB(c,e,p)
 if len(parts)==0{return nil,"",fmt.Errorf("%s",n)}
 pred:=planFromNote(n)
 if why:=filePlanCheck(j,pred,false);why!=""{return nil,"",fmt.Errorf("%s",why)}
 e2,p2,err:=prusaUSBLookup(c,file,j.Name)
 if err!=nil||p2!=p||e.MTime!=e2.MTime{return nil,"",fmt.Errorf("PrusaLink · USB-Datei während Prüfung geändert")}
 return parts,n,nil
}
// The terminal job may remain in /api/v1/job, or disappear once the user
// dismisses it. In the latter case use the historical verification path.
func prusaReadFinished(c *prusaClient,j Job)([]Material,string){
 var detail,verify prusaJob
 note:="PrusaLink · abgeschlossener Auftrag nicht mehr in der Job-API"
 if c.json("/api/v1/job",&detail)==nil&&detail.ID!=nil&&fmt.Sprint(*detail.ID)==j.Task&&prusaRecordedFileMatches(j,detail) {
  parts,n:=prusaReadMaterial(c,detail);note=n
  if len(parts)>0 {
   if c.json("/api/v1/job",&verify)==nil&&prusaSameJobFile(detail,verify,j.Task) {
    return parts,withPlan(strings.Split(n," · Slicerzeit")[0]+" · nach Druckende",prusaPlan(parts))
   }
   note="PrusaLink · Dateizuordnung nach Druckende nicht bestätigt"
  }
 }
 if parts,n,err:=prusaReadHistorical(c,j);err==nil {
  return parts,withPlan(strings.Split(n," · Slicerzeit")[0]+" · nach Druckende",prusaPlan(parts))
 }else{return nil,note+" · "+err.Error()}
}
func retryPrusaJob(j Job)error{
 if len(j.Parts)>0{return fmt.Errorf("Verbrauch wurde bereits erfasst")}
 parts,n,err:=prusaHistoricalParts(j);if err!=nil{return err};return amend(j.ID,parts,n,false)
}
