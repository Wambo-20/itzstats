package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMode(t *testing.T) {
	d := t.TempDir()
	check := func(w string) {
		t.Helper()
		m, e := chooseMode(d)
		if e != nil || m != w {
			t.Fatalf("%q %v, want %q", m, e, w)
		}
	}
	check("")
	os.WriteFile(filepath.Join(d, "green-link.dat"), []byte("unreadable"), 0600)
	check("server")
	if e := writeMode(d, "local"); e != nil {
		t.Fatal(e)
	}
	check("local")
	if e := writeMode(d, "server"); e != nil {
		t.Fatal(e)
	}
	check("server")
	if writeMode(d, "bad") == nil {
		t.Fatal("invalid source accepted")
	}
}
