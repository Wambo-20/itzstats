package main

import (
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestPrusaUSB404Fallback(t *testing.T){
 const name="MODEL~1.BGC"
 const full="benchy_0.4n_0.2mm_PETG_XL5IS_50m.bgcode"
 b:=bgTestFile(1,true,bgPrintTest+"estimated printing time (normal mode)=50m\n",bgSlicerTest+"nozzle_diameter=0.4,0.6,0.4\n")
 ambiguous:=false
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"||r.Header.Get("X-Api-Key")!="test-key"{t.Error("wrong request")}
  switch r.URL.Path {
  case "/api/v1/files/usb":
   if r.Header.Get("Accept")!="application/json"{t.Error("missing accept")}
   extra:="";if ambiguous{extra=fmt.Sprintf(`,{"name":"MODEL~2.BGC","display_name":%q,"type":"PRINT_FILE"}`,full)}
   fmt.Fprintf(w,`{"children":[{"name":%q,"display_name":%q,"type":"PRINT_FILE","m_timestamp":100,"refs":{"download":"/api/files/usb/MODEL~1.BGC/raw"}}%s]}`,name,full,extra)
  case "/api/files/usb/MODEL~1.BGC/raw":w.Write(b)
  default:http.NotFound(w,r)
  }
 }))
 defer s.Close()
 c:=newPrusaClient(strings.TrimPrefix(s.URL,"http://"),"test-key")
 var j prusaJob;j.File.Path="/usb/"+name;j.File.DisplayName=full;j.File.Refs.Download="/usb/broken.bgcode"
 a,n:=prusaReadMaterial(c,j)
 if len(a)!=2||planFromNote(n)!=3000||a[0].NozzlePlan!="0.4 / 0.6" {t.Fatalf("%+v %s",a,n)}
 ambiguous=true
 if a,n=prusaReadMaterial(c,j);len(a)!=0||!strings.Contains(n,"mehrere"){t.Fatalf("ambiguous %v %s",a,n)}
 if _,_,e:=prusaUSBLookup(c,"/usb/../secret.bgcode","");e==nil{t.Fatal("traversal accepted")}
}

func TestPrusaUSBShortNameDirectAndTrailingSlash(t *testing.T){
 const name="REGULA~5.BGC"
 const full="regular+skeleton_0.1mm_PLA_XL5IS_12h0m.bgcode"
 b:=bgTestFile(1,true,bgPrintTest+"estimated printing time (normal mode)=12h\n",bgSlicerTest+"nozzle_diameter=0.4,0.6,0.4\n")
 listed:=0
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("X-Api-Key")!="test-key"{t.Error("wrong key")}
  switch r.URL.Path {
  case "/api/v1/files/usb/":
   listed++
   fmt.Fprintf(w,`{"children":[{"name":%q,"display_name":%q,"type":"PRINT_FILE","m_timestamp":100,"refs":{"download":"/usb/REGULA~5.BGC"}}]}`,name,full)
  case "/usb/"+name:w.Write(b)
  default:http.NotFound(w,r)
  }
 }))
 defer s.Close()
 c:=newPrusaClient(strings.TrimPrefix(s.URL,"http://"),"test-key")
 var j prusaJob
 j.File.Path="/usb/"+name;j.File.DisplayName=full;j.File.Refs.Download="/usb/missing.bgcode"
 if a,n:=prusaReadMaterial(c,j);len(a)==0||planFromNote(n)!=43200||listed!=0{t.Fatalf("direct %v %s %d",a,n,listed)}
 j.File.Path="/usb/"+full
 if a,n:=prusaReadMaterial(c,j);len(a)==0||planFromNote(n)!=43200||listed!=1{t.Fatalf("listing %v %s %d",a,n,listed)}
}

func TestPrusaUSBJobDirectoryAndSeparateShortName(t *testing.T){
 const short="REG~4DCA.BGC"
 const display="regular+skeleton_0.1mm_PLA_XL5IS_15h23m.bgcode"
 b:=bgTestFile(1,true,bgPrintTest+"estimated printing time (normal mode)=15h 22m\n",bgSlicerTest)
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path {
  case "/api/v1/files/usb/":fmt.Fprintf(w,`{"children":[{"name":%q,"display_name":%q,"type":"PRINT_FILE","m_timestamp":100,"refs":{"download":"/usb/REG~4DCA.BGC"}}]}`,short,display)
  case "/usb/"+short:w.Write(b)
  default:http.NotFound(w,r)
  }
 }))
 defer s.Close()
 c:=newPrusaClient(strings.TrimPrefix(s.URL,"http://"),"test-key")
 var j prusaJob;j.File.Path="/usb/";j.File.Name=short;j.File.DisplayName=display;j.File.Refs.Download="/usb/wrong.bgcode"
 if a,n:=prusaReadMaterial(c,j);len(a)!=2||planFromNote(n)!=55320{t.Fatalf("separate directory and short name %v %s",a,n)}
 // Pre-fix jobs recorded only /usb/ rather than the filename.
 e,p,err:=prusaUSBLookup(c,"/usb/",display)
 if err!=nil||p!="/usb/"+short||e.DisplayName!=display{t.Fatalf("legacy directory %v %q %v",e,p,err)}
 if a,n:=prusaReadUSB(c,e,p);len(a)!=2{t.Fatalf("legacy material %v %s",a,n)}
 for _,tt:=range []struct{file,name,display,want string}{
  {"/usb",short,display,"/usb/"+short}, {"usb/folder/",short,display,"/usb/folder/"+short}, {"/usb/", "",display,"/usb/"+display}, {"",short,display,short}, {"/usb/../secret",short,display,""}, {"https://elsewhere/usb/",short,display,""}, {"/usb/", "../"+short,"",""},
 } {if got:=prusaFileLocation(tt.file,tt.name,tt.display);got!=tt.want{t.Errorf("location %q %q: got %q want %q",tt.file,tt.name,got,tt.want)}}
}

func TestPrusaFinishFileAvailableOnlyAfterPrint(t *testing.T){
 const name="REGULA~5.BGC"
 const full="regular+skeleton_0.1mm_PLA_XL5IS_12h0m.bgcode"
 b:=bgTestFile(1,true,bgPrintTest+"estimated printing time (normal mode)=12h\n",bgSlicerTest)
 finished:=false
 present:=true
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path {
  case "/api/v1/job":
   if !present {w.WriteHeader(http.StatusNoContent);return}
   fmt.Fprintf(w,`{"id":42,"file":{"path":"/usb/","name":%q,"display_name":%q,"refs":{"download":"/usb/REGULA~5.BGC"}}}`,name,full)
  case "/api/v1/files/usb":fmt.Fprintf(w,`{"children":[{"name":%q,"display_name":%q,"type":"PRINT_FILE","m_timestamp":100,"refs":{"download":"/usb/REGULA~5.BGC"}}]}`,name,full)
  case "/usb/"+name:
   if !finished{http.NotFound(w,r);return};w.Write(b)
  default:http.NotFound(w,r)
  }
 }))
 defer s.Close()
 c:=newPrusaClient(strings.TrimPrefix(s.URL,"http://"),"test-key")
 var d prusaJob
 if e:=c.json("/api/v1/job",&d);e!=nil{t.Fatal(e)}
 if a,_:=prusaReadMaterial(c,d);len(a)!=0{t.Fatal("file unexpectedly available")}
 j:=Job{ID:"test",Task:"42",Name:full,File:"/usb/"+name,State:"FINISH",Start:1000,Last:44200,Seconds:43200}
 if !prusaFinishedRetryDue(j,"",44201,0)||prusaFinishedRetryDue(j,j.ID,44201,0)||prusaFinishedRetryDue(j,"",44201,44245)||prusaFinishedRetryDue(j,"",45200,0){t.Fatal("retry conditions")}
 finished=true
 if a,n:=prusaReadFinished(c,j);len(a)!=2||planFromNote(n)!=43200{t.Fatalf("terminal job %v %s",a,n)}
 present=false
 if a,n:=prusaReadFinished(c,j);len(a)!=2||planFromNote(n)!=43200{t.Fatalf("historical job %v %s",a,n)}
 j.Seconds=60
 if a,n:=prusaReadFinished(c,j);len(a)!=0||!strings.Contains(n,"Druckzeit passt nicht"){t.Fatalf("wrong plan %v %s",a,n)}
}
