package main

import (
 "archive/zip"
 "bytes"
 "io"
 "strings"
 "testing"
 "encoding/json"
)

func TestFilamentProfilesThreeMF(t *testing.T) {
 var b bytes.Buffer;z:=zip.NewWriter(&b)
 f,_:=z.Create("Metadata/slice_info.config")
 io.WriteString(f,`<config><plate><metadata key="index" value="1"/><filament id="1" type="PLA" color="#FFFFFF" used_g="12" used_m="4"/><filament id="3" type="PLA" color="#FFFFFF" used_g="21" used_m="7"/></plate></config>`)
 f,_=z.Create("Metadata/project_settings.config")
 io.WriteString(f,`{"filament_settings_id":["Bambu PLA Basic @BBL X1C","Unused","Bambu PLA Matte @BBL X1C"],"filament_vendor":["Bambu Lab","Other","Bambu Lab"],"filament_type":["PLA","PETG","PLA"],"filament_colour":["#FFFFFF","#888888","#FFFFFF"]}`)
 z.Close()
 parts,note:=usage(b.Bytes(),Job{Plate:"plate_1.gcode"})
 if len(parts)!=2||parts[0].Profile!="Bambu PLA Basic @BBL X1C"||parts[1].Profile!="Bambu PLA Matte @BBL X1C"||parts[1].Vendor!="Bambu Lab"||parts[1].Grams!=21||parts[1].Meters!=7{t.Fatalf("%+v %s",parts,note)}
 c,e:=cacheEntry(b.Bytes(),"plate.3mf",10)
 if e!=nil||len(c.Plates["plate_1"])!=2||c.Plates["plate_1"][1].Profile!=parts[1].Profile{t.Fatalf("%+v %v",c,e)}
 data,e:=json.Marshal(parts);var roundTrip []Material
 if e!=nil||json.Unmarshal(data,&roundTrip)!=nil||roundTrip[1].Profile!=parts[1].Profile{t.Fatal("profile not persisted")}
}
func TestFilamentProfilesGcode(t *testing.T) {
 headerText:="; filament used [mm] = 1000, 0, 2000\n; filament used [g] = 3, 0, 6\n"
 config:="; filament_settings_id = \"Basic White\";\"Unused\";\"Matt White\"\n; filament_vendor = Vendor;Other;Vendor\n; filament_type = PLA;PETG;PLA\n; filament_colour = #ffffff;#000000;#FFFFFF\n"
 p:=header([]byte(headerText+config))
 if len(p)!=2||p[0].ID!="1"||p[1].ID!="3"||p[0].Profile!="Basic White"||p[1].Profile!="Matt White"||p[1].Grams!=6||p[1].Color!="#FFFFFF"||p[0].Vendor!="Vendor"{t.Fatalf("%+v",p)}
 text:=headerText+"G1 X0 Y0\n"+config
 p,e:=parsePrusaGcode(strings.NewReader(text))
 if e!=nil||len(p)!=2||p[1].Profile!="Matt White"||p[1].Vendor!="Vendor"{t.Fatalf("%+v %v",p,e)}
 p,e=parsePrusaBGCode(bytes.NewReader(bgTestFile(1,true,bgPrintTest,bgSlicerTest+"filament_settings_id=\"Profile A\";\"Profile B\";\"Profile C\"\nfilament_vendor=One;Two;Three\n")))
 if e!=nil||len(p)!=2||p[0].Profile!="Profile A"||p[1].Profile!="Profile B"||p[1].Vendor!="Two"{t.Fatalf("%+v %v",p,e)}
 p=header([]byte("; total filament used [g] = 9\n; total filament used [mm] = 3000\n"+config))
 if len(p)!=1||p[0].Profile!=""||p[0].Grams!=9{t.Fatalf("%+v",p)}
}
func TestFilamentProfileGcodeArchiveFallback(t *testing.T) {
 var b bytes.Buffer;z:=zip.NewWriter(&b)
 f,_:=z.Create("Metadata/slice_info.config")
 io.WriteString(f,`<config><plate><metadata key="index" value="2"/><filament id="2" type="PLA" color="#000000" used_g="3" used_m="1"/></plate></config>`)
 f,_=z.Create("Metadata/plate_1.gcode")
 io.WriteString(f,"; filament_settings_id = wrong;wrong\n")
 f,_=z.Create("Metadata/plate_2.gcode")
 io.WriteString(f,"G1 X10\n; filament_settings_id = unused;\"Custom Profile @ Printer\"\n; filament_vendor = unused;Maker\n")
 z.Close()
 parts,note:=usage(b.Bytes(),Job{Plate:"plate_2.gcode"})
 if len(parts)!=1||parts[0].Profile!="Custom Profile @ Printer"||parts[0].Vendor!="Maker"{t.Fatalf("%+v %s",parts,note)}
}
func TestFilamentUnknownAndConflict(t *testing.T){
 old:=[]Material{{ID:"2",Type:"PLA",Grams:10,Color:"#FFFFFF"}}
 if p:=tagFilament(old,filamentMetadata{Profiles:[]string{"Not second"},Vendors:[]string{"Not second"}});p[0].Profile!=""||p[0].Vendor!=""{t.Fatal(p)}
 m:=readFilamentMetadata(strings.NewReader("; filament_settings_id = A\n; filament_settings_id = B\n"))
 if len(m.Profiles)>0{t.Fatal("conflicting metadata accepted")}
}
