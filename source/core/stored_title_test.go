package main

import (
	"slices"
	"testing"
)

func TestStoredTitleSpellings(t *testing.T) {
	const ram = "/data/Metadata/plate_1.gcode"
	for _, c := range []struct{ title, file string }{
		{"Hase / Osterhase", "/cache/Hase 2f Osterhase.gcode.3mf"},
		{"Hase / Osterhase", "/cache/Hase _ Osterhase.3mf"},
		{"Hase / Osterhase", "/Hase_Osterhase.gcode.3mf"},
		{"Hase/Osterhase", "/cache/Hase2fOsterhase.3mf"},
		{"Box: klein", "/cache/Box3a klein.3mf"},
		{"Wer ist da?", "/cache/Wer ist da3f.3mf"},
		{"Wer ist da?", "/cache/Wer ist da.3mf"},
		{"Cats &amp; Dogs", "/cache/Cats & Dogs.3mf"},
		{"&quot;Hallo&quot; Schild", "/cache/22Hallo22 Schild.3mf"},
		{"Hase _ Osterhase", "/cache/Hase 2f Osterhase.3mf"},
		{"Hase / Osterhase", "/cache/Hase 2f Osterhase_plate_1.gcode.3mf"},
	} {
		j := Job{Name: c.title, File: ram}
		if p, n := choose([]string{"/cache/Fremd.3mf", c.file}, j); p != c.file || n != 1 {
			t.Errorf("%q: %q %d", c.title, p, n)
		}
		if !sameCacheName(CacheEntry{Name: c.file[len("/"):]}, j) && !sameCacheName(CacheEntry{Name: c.file[len("/cache/"):]}, j) {
			t.Errorf("import %q %q", c.title, c.file)
		}
	}
}

func TestStoredTitleNoFalseMatch(t *testing.T) {
	const ram = "/data/Metadata/plate_1.gcode"
	for _, c := range []struct{ title, file string }{
		{"Hase / Osterhase", "/cache/Hase und Osterhase.3mf"},
		{"Hase / Osterhase", "/cache/Hase 2f Osterhase 2.3mf"},
		{"Hase / Osterhase", "/cache/Hase 3a Osterhase.3mf"},
		{"Hase / Osterhase", "/cache/Hase 2f Osterhase_plate_2.3mf"},
		{"Hase Osterhase", "/cache/Hase 2f Osterhase.3mf"},
		{"A/B", "/cache/A2fB.3mf"},
		{"???", "/cache/3f3f3f.3mf"},
		{"Cube", "/cache/project_file.gcode.3mf"},
	} {
		if p, n := choose([]string{c.file}, Job{Name: c.title, File: ram}); n != 0 {
			t.Errorf("%q matched %q", c.title, p)
		}
	}
	// The full title wins over the part after the slash; equal names stay ambiguous.
	j := Job{Name: "Hase / Osterhase", File: ram}
	full := "/cache/Hase 2f Osterhase.3mf"
	if p, n := choose([]string{"/Osterhase.3mf", full}, j); p != full || n != 1 {
		t.Fatal(p, n)
	}
	if _, n := choose([]string{full, "/cache/Hase _ Osterhase.3mf"}, j); n != 2 {
		t.Fatal("ambiguous", n)
	}
	// An exact name still beats a guessed "_".
	j.Name = "Hase_Osterhase"
	if p, n := choose([]string{full, "/Hase_Osterhase.3mf"}, j); p != "/Hase_Osterhase.3mf" || n != 1 {
		t.Fatal(p, n)
	}
}

func TestStoredTitleDirectPaths(t *testing.T) {
	paths := candidates(Job{Name: "Hase/Osterhase", File: "/data/Metadata/plate_1.gcode"})
	if !slices.Contains(paths, "/cache/Hase2fOsterhase.3mf") || slices.Contains(paths, "/cache/Osterhase.3mf") {
		t.Fatal(paths)
	}
	if paths = candidates(Job{Name: "Cube big"}); paths[0] != "/Cube big.3mf" || len(paths) != 4 {
		t.Fatal(paths)
	}
}
