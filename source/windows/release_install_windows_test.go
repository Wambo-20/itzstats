package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceProgram(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "new.exe"), filepath.Join(dir, "itzStats.exe")
	if e := os.WriteFile(from, []byte("new"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(to, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := replaceProgram(from, to); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(to); e != nil || string(b) != "new" {
		t.Fatal(string(b), e)
	}
	if _, e := os.Stat(from); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if e := replaceProgram(from, to); e == nil {
		t.Fatal("missing source accepted")
	}
	if b, e := os.ReadFile(to); e != nil || string(b) != "new" {
		t.Fatal(string(b), e)
	}
}
