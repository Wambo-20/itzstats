package main

import (
	"strings"
	"testing"
	"time"
)

func TestStoryName(t *testing.T) {
	dir := t.TempDir()
	if n, e := storyNameAt(dir); e != nil || n != "" {
		t.Fatal(n, e)
	}
	if n, e := storeStoryName(dir, "  @itzdruckt  "); e != nil || n != "@itzdruckt" {
		t.Fatal(n, e)
	}
	if _, e := storeStoryName(dir, "Frank"); e != nil {
		t.Fatal(e)
	}
	if n, e := storyNameAt(dir); e != nil || n != "Frank" {
		t.Fatal(n, e)
	}
	for _, bad := range []string{"abc\nxyz", "it\u202ez", strings.Repeat("x", 33)} {
		if _, e := storeStoryName(dir, bad); e == nil {
			t.Fatalf("invalid name was accepted: %q", bad)
		}
	}
	if n, e := storyNameAt(dir); e != nil || n != "Frank" {
		t.Fatal(n, e)
	}
	if _, e := storeStoryName(dir, ""); e != nil {
		t.Fatal(e)
	}
	if n, e := storyNameAt(dir); e != nil || n != "" {
		t.Fatal(n, e)
	}
}
func TestStoryQuotes(t *testing.T) {
	q := storyQuotes()
	n := 0
	c := collections(nil, time.Now())
	for _, g := range c[len(c)-1].Categories {
		if len(q[g.Key]) != len(g.Pins) {
			t.Fatal(g.Key)
		}
		for _, variants := range q[g.Key] {
			n++
			if len(variants) != 4 {
				t.Fatal("missing story text")
			}
			for _, v := range variants {
				if strings.TrimSpace(v) == "" || strings.Contains(v, "verfickte") {
					t.Fatal(v)
				}
			}
		}
	}
	if n != 135 {
		t.Fatal(n)
	}
	if q["distance"][3][1] != "Zehn Kilometer. Langsam wäre ein Kilometerzähler am Drucker angebracht. Ach ne, haste ja jetzt." {
		t.Fatal(q["distance"][3])
	}
}
