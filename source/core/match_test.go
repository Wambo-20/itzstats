package main

import (
	"fmt"
	"testing"
)

func TestCard224(t *testing.T) {
	j := Job{Name: "Black_cat_tree_ornament", File: "plate_1.gcode"}
	r := Report{Times: map[string]int64{}}
	for i := 0; i < 223; i++ {
		r.Names = append(r.Names, fmt.Sprintf("/cache/model-%d.3mf", i))
	}
	f := "/cache/Black cat-tree.ornament_Plate 1.gcode.3mf"
	r.Names = append(r.Names, f)
	orderReport(&r, j)
	if r.Names[0] != f {
		t.Fatal(r.Names[0])
	}
	if p, n := choose(r.Names, j); p != f || n != 1 {
		t.Fatal(p, n)
	}
	for _, x := range []string{"plate_1.gcode", "Black_cat_tree_ornament_plate_2.3mf", "Black_cat_tree_ornament_backup.3mf", "20261225_010000_Black_cat_tree_ornament.3mf"} {
		if _, n := choose([]string{x}, j); n != 0 {
			t.Fatal(x)
		}
	}
	if _, n := choose(append(r.Names, "/Black_cat_tree_ornament.3mf"), j); n != 2 {
		t.Fatal("ambiguous")
	}
	if _, n := choose([]string{"Sample_Print_V4.gcode.3mf"}, Job{Name: "Sample_Print_V4_plate_4"}); n != 1 {
		t.Fatal("plate 4")
	}
}

func TestReportedFileBeatsObjectList(t *testing.T) {
 j:=Job{Name:"Körper12 + Körper12 + Aufsatz_FFS (1) + Aufsatz_FFS (1)",File:"Metadata/Fixture Assembly_Plate 1.gcode",Plate:"plate_1"}
 f:="/cache/Fixture Assembly_Plate 1.gcode.3mf"
 files:=[]string{"/cache/other.3mf",f,"/cache/Körper12 + Körper12 + Aufsatz_FFS (1) + Aufsatz_FFS (1).3mf","/cache/Fixture Assembly_Plate 2.gcode.3mf"}
 if p,n:=choose(files,j);p!=f||n!=1{t.Fatalf("file %q %d",p,n)}
 if p,n:=choose(append(files,"/usb/Fixture Assembly_Plate 1.3mf"),j);p!=""||n!=2{t.Fatalf("ambiguous %q %d",p,n)}
 j.File="Metadata/plate_1.gcode";j.Name="Körper12 + Aufsatz"
 if p,n:=choose([]string{"/cache/plate_1.gcode","/cache/Fixture Assembly_Plate 1.gcode.3mf"},j);p!=""||n!=0{t.Fatalf("generic %q %d",p,n)}
}
