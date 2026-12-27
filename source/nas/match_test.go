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

func TestReportedFileAndObjectList(t *testing.T) {
 j:=Job{Name:"Körper12 + Körper12 + Aufsatz_FFS (1) + Halter Außen",File:"/cache/Projekt_2026.gcode.3mf",Plate:"plate_1.gcode"}
 files:=[]string{"/model/different.3mf","/model/Projekt 2026.gcode.3mf","/cache/anything.3mf"}
 if p,n:=choose(files,j); p!=files[1]||n!=1 {t.Fatal(p,n)}
 if _,n:=choose([]string{"/cache/plate_1.gcode"},Job{Name:"Something",File:"plate_1.gcode"}); n!=0 {t.Fatal("internal plate is not a model identity")}
 j=Job{Name:"Körper12 + Aufsatz_FFS (1) + Halter Außen",Plate:"plate_1.gcode"}
 f:="/cache/Körper12_Aufsatz_FFS_(1)_Halter_Außen.gcode.3mf"
 if p,n:=choose([]string{f},j); p!=f||n!=1 {t.Fatal(p,n)}
 if _,n:=choose([]string{f,"/model/Körper12_Aufsatz_FFS_(1)_Halter_Außen.3mf"},j); n!=2 {t.Fatal("multiple equivalent names must remain ambiguous")}
 if _,n:=choose([]string{"/cache/Körper12_Aufsatz_FFS_(1).3mf"},j); n!=0 {t.Fatal("partial object list must not match")}
}
