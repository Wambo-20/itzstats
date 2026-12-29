package main
import (
 "archive/zip"
 "encoding/xml"
 "io"
 "math"
 "regexp"
 "strings"
)
type MakerWorldMetadata struct {
 DesignerUserId, Designer, DesignModelId, DesignProfileId, ProfileUserId, ProfileUserName, Title string
}
var mwNumeric=regexp.MustCompile(`^[1-9][0-9]{0,24}$`)
var mwModel=regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)
func makerWorldMetadata(z *zip.Reader) *MakerWorldMetadata {
 for _,f:=range z.File {
  if !strings.EqualFold(f.Name,"3D/3dmodel.model")||f.UncompressedSize64>4<<20{continue}
  r,e:=f.Open();if e!=nil{return nil}
  var doc struct {XMLName xml.Name `xml:"model"`; Meta []struct{Name string `xml:"name,attr"`; Text string `xml:",chardata"`} `xml:"metadata"`}
  e=xml.NewDecoder(io.LimitReader(r,4<<20)).Decode(&doc);r.Close();if e!=nil{return nil}
  fields:=map[string]string{};conflict:=map[string]bool{}
  for _,v:=range doc.Meta {
   val:=strings.TrimSpace(v.Text);if len(val)>512{continue}
   switch v.Name {
    case "DesignerUserId","ProfileUserId","DesignProfileId":if !mwNumeric.MatchString(val){continue}
    case "DesignModelId":if !mwModel.MatchString(val){continue}
    case "Designer","ProfileUserName","Title":val=safeFilamentText(val)
    default:continue
   }
   if val==""{continue};if old,ok:=fields[v.Name];ok&&old!=val{conflict[v.Name]=true};fields[v.Name]=val
  }
  for k:=range conflict{delete(fields,k)}
  m:=&MakerWorldMetadata{fields["DesignerUserId"],fields["Designer"],fields["DesignModelId"],fields["DesignProfileId"],fields["ProfileUserId"],fields["ProfileUserName"],fields["Title"]}
  if m.DesignerUserId==""&&m.DesignModelId==""&&m.DesignProfileId==""&&m.ProfileUserId==""{return nil};return m
 }
 return nil
}
func jobMakerWorld(j Job) *MakerWorldMetadata {
 if j.MakerWorld!=nil{return j.MakerWorld}
 for _,p:=range j.Parts{if p.MakerWorld!=nil{return p.MakerWorld}}
 return nil
}
// Only a strong file checksum and an unambiguous plate can establish the loss
// plan for an interrupted print. Never move estimated loss into Parts.
func plannedGrams(parts []Material) float64 {
 if len(parts)==0{return 0};var sum float64
 for _,p:=range parts{if p.Grams<=0||p.Grams>=1e6||math.IsNaN(p.Grams)||math.IsInf(p.Grams,0){return 0};sum+=p.Grams}
 if sum>=1e6{return 0};return sum
}
func confirmedLossPlan(j Job,entries []CacheEntry) float64 {
 if !validMD5(j.MD5){return 0}
 var result float64
 for _,c:=range entries{
  if !strings.EqualFold(c.MD5,j.MD5){continue}
  a:=cacheParts(c,j);if len(a)==0{continue}
  sum:=plannedGrams(a);if sum<=0{return 0}
  if result!=0&&result!=sum{return 0};result=sum
 }
 return result
}
