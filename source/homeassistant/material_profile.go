package main

import (
 "archive/zip"
 "bufio"
 "bytes"
 "encoding/csv"
 "encoding/json"
 "fmt"
 "io"
 "math"
 "strconv"
 "strings"
 "unicode"
)

// These are the slicer's declared profiles, not verified physical spools.
type filamentMetadata struct {
 Profiles, Vendors, Types, Colors []string
}
const filamentMetadataLimit = 96 << 20

func safeFilamentText(v string) string {
 v = strings.TrimSpace(v)
 if len(v)>240 || strings.IndexFunc(v,unicode.IsControl)>=0 {return ""}
 return v
}

func profileList(s string) []string {
 s=strings.TrimSpace(s)
 if s=="" || len(s)>32768{return nil}
 if strings.HasPrefix(s,"[") {
  var a []string
  if json.Unmarshal([]byte(s),&a)==nil&&len(a)<=64{return a}
  return nil
 }
 // Slicer string vectors use semicolons with optional CSV-style quoting.
 r:=csv.NewReader(strings.NewReader(s))
 r.Comma=';';r.FieldsPerRecord=-1;r.TrimLeadingSpace=true
 a,e:=r.Read()
 if e!=nil||len(a)>64{return nil}
 if _,e=r.Read();e!=io.EOF{return nil}
 for i,v:=range a {a[i]=safeFilamentText(v)}
 return a
}
func metadataFromValues(get func(string)string) filamentMetadata {
 c:=get("filament_colour");if c==""{c=get("filament_color")}
 return filamentMetadata{Profiles:profileList(get("filament_settings_id")),Vendors:profileList(get("filament_vendor")),Types:profileList(get("filament_type")),Colors:profileList(c)}
}
func (m filamentMetadata) size() int {return max(len(m.Profiles),len(m.Vendors),len(m.Types),len(m.Colors))}
func (m filamentMetadata) at(i int) (profile,vendor,typ,color string) {
 value:=func(a []string)string{if i<0||i>=len(a){return ""};return safeFilamentText(a[i])}
 return value(m.Profiles),value(m.Vendors),value(m.Types),value(m.Colors)
}
func filamentColor(v string) string {
 if len(v)!=7&&len(v)!=9{return ""}
 if !strings.HasPrefix(v,"#"){return ""}
 if _,e:=strconv.ParseUint(v[1:],16,32);e!=nil{return ""}
 return strings.ToUpper(v)
}
func tagFilament(parts []Material,m filamentMetadata) []Material {
 for i:=range parts {
  p:=&parts[i]
  if p.ID==zeroMaterialID{continue}
  id,e:=strconv.Atoi(p.ID)
  if e!=nil||id<1 {
   // A single aggregate can only be labelled when exactly one slot is present.
   if len(parts)!=1||m.size()!=1{continue};id=1
  }
  profile,vendor,typ,color:=m.at(id-1)
  if p.Profile==""{p.Profile=profile}
  if p.Vendor==""{p.Vendor=vendor}
  if p.Type==""||p.Type=="G-Code"||p.Type=="Unbekannt"{if typ!=""{p.Type=typ}}
  if p.Color==""{p.Color=filamentColor(color)}
 }
 return parts
}
func readFilamentMetadata(r io.Reader) filamentMetadata {
 scanner:=bufio.NewScanner(io.LimitReader(r,filamentMetadataLimit))
 scanner.Buffer(make([]byte,4096),256<<10)
 values:=map[string]string{};conflict:=map[string]bool{}
 for scanner.Scan(){
  line:=strings.TrimSpace(scanner.Text())
  if !strings.HasPrefix(line,";"){continue}
  k,v,ok:=strings.Cut(strings.TrimPrefix(line,";"),"=");if !ok{continue}
  k,v=strings.TrimSpace(k),strings.TrimSpace(v)
  switch k {
  case "filament_settings_id","filament_vendor","filament_type","filament_colour","filament_color":
   if len(v)>32768{conflict[k]=true;continue}
   if old,ok:=values[k];ok&&old!=v{conflict[k]=true}
   values[k]=v
  }
 }
 if scanner.Err()!=nil{return filamentMetadata{}}
 return metadataFromValues(func(k string)string{if conflict[k]{return ""};return values[k]})
}
func projectFilamentMetadata(r io.Reader) filamentMetadata {
 var fields map[string]json.RawMessage
 b,e:=io.ReadAll(io.LimitReader(r,(4<<20)+1))
 if e!=nil||len(b)>4<<20||json.Unmarshal(b,&fields)!=nil{return filamentMetadata{}}
 return metadataFromValues(func(k string)string{
  b:=fields[k];var s string
  if json.Unmarshal(b,&s)==nil{return s}
  return string(b)
 })
}
func fileFilamentProfiles(parts []Material,data []byte,j Job) []Material {
 if len(parts)==0||explicitZero(parts){return parts}
 z,e:=zip.NewReader(bytes.NewReader(data),int64(len(data)));if e!=nil{return parts}
 var project,gcode *zip.File;var gcodeCount,exactCount int
 wanted:=plateName(j)
 for _,f:=range z.File{
  if strings.EqualFold(f.Name,"Metadata/project_settings.config"){if project!=nil{return parts};project=f}
  if strings.HasSuffix(strings.ToLower(f.Name),".gcode"){
   gcodeCount++
   if wanted!=""&&strings.EqualFold(plateRE.FindString(f.Name),wanted){gcode=f;exactCount++}
   if wanted==""{gcode=f}
  }
 }
 if project!=nil{if r,e:=project.Open();e==nil{parts=tagFilament(parts,projectFilamentMetadata(r));r.Close()}}
 // The selected G-code may contain the profile even when no project settings are present.
 missing:=false;for _,p:=range parts{if p.Profile==""||p.Vendor==""{missing=true}}
 if missing && gcode!=nil && ((wanted!=""&&exactCount==1)||(wanted==""&&gcodeCount==1)){
  if r,e:=gcode.Open();e==nil{parts=tagFilament(parts,readFilamentMetadata(r));r.Close()}
 }
 return parts
}

// Only split a G-code header's consumption when independent per-slot vectors
// exist, are valid and add back up to the original totals. Do not divide totals
// among profiles or guess inactive tool indices.
func headerFilamentParts(data []byte,g,m float64) []Material {
 var grams,meters []float64
 for _,row:=range headerLine.FindAllSubmatch(data,-1){
  if strings.Contains(strings.ToLower(string(row[0])),"total filament"){continue}
  raw:=strings.FieldsFunc(string(row[2]),func(r rune)bool{return r==','||r==';'||unicode.IsSpace(r)})
  if len(raw)<2||len(raw)>64{continue}
  ns:=make([]float64,0,len(raw))
  for _,v:=range raw{n,e:=strconv.ParseFloat(v,64);if e!=nil||n<0||math.IsNaN(n)||math.IsInf(n,0){return nil};ns=append(ns,n)}
  switch strings.ToLower(string(row[1])){
  case "g":grams=ns
  case "m":meters=ns
  case "mm":for i:=range ns{ns[i]/=1000};meters=ns
  }
 }
 if len(grams)<2||len(grams)!=len(meters){return nil}
 var gs,ms float64;parts:=[]Material{}
 for i:=range grams{
  a,b:=grams[i],meters[i]
  if a==0&&b==0{continue}
  if a<=0||b<=0{return nil}
  gs+=a;ms+=b;parts=append(parts,Material{ID:fmt.Sprint(i+1),Type:"G-Code",Grams:a,Meters:b})
 }
 if math.Abs(gs-g)>1e-6||math.Abs(ms-m)>1e-6{return nil}
 return parts
}
func materialDescription(p Material) string {
 if p.Profile!=""{return strings.TrimSpace(p.Vendor+" "+p.Profile+" "+p.Type+" "+p.Color)}
 if p.Vendor!=""{return strings.TrimSpace(p.Vendor+" "+p.Type+" "+p.Color)}
 return strings.TrimSpace(p.Type+" "+p.Color)
}
