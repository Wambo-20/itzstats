package main

import (
	"net/textproto"
	"strings"
	"testing"
)

func TestDiagnostics(t *testing.T) {
	j := Job{Name: "Black_cat_tree_ornament"}
	p, n := choose([]string{"/usb/cache/Black cat tree ornament.gcode.3mf", "/cache/other.3mf"}, j)
	if p == "" || n != 1 {
		t.Fatal(p, n)
	}
	p, n = choose([]string{"/usb/cache/Black cat tree ornament.gcode.3mf", "/cache/Black_cat_tree_ornament.3mf"}, j)
	if p != "" || n != 2 {
		t.Fatal("ambiguous")
	}
	if !strings.Contains(reason(&textproto.Error{Code: 550}), "550") {
		t.Fatal("ftp")
	}
}
