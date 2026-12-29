package main

import (
	"strings"
	"testing"
)

func TestVersionComparison(t *testing.T) {
	for _, x := range []struct {
		a, b string
		want bool
	}{{"0.4.1", "0.4.2", true}, {"0.4.1", "0.4.1", false}, {"0.4.1", "0.3.9", false}, {"0.4.9", "0.4.10", true}, {"0.4.9", "1.0.0", true}} {
		v, e := newerVersion(x.a, x.b)
		if e != nil || v != x.want {
			t.Fatal(x, v, e)
		}
	}
	for _, v := range []string{"0.04.1", "1.0", "1.0.0-beta", "9999999.1.1", "https://bad.example"} {
		if _, e := newerVersion("0.4.1", v); e == nil {
			t.Fatal(v)
		}
	}
}
func TestReleaseManifest(t *testing.T) {
	for _, v := range []string{`{"version":"0.4.1"}`, `{"version":"0.4.2"}`} {
		i, e := readRelease(strings.NewReader(v))
		if e != nil || i.Current != desktopVersion {
			t.Fatal(i, e)
		}
	}
	if i, e := readRelease(strings.NewReader(`{"version":"999999.0.0","url":"https://evil.example"}`)); e != nil || !i.Available {
		t.Fatal(i, e)
	}
	for _, v := range []string{`{"version":"bad"}`, `{}`, `{"version":"0.4.1"} {}`, strings.Repeat("x", 4097)} {
		if _, e := readRelease(strings.NewReader(v)); e == nil {
			t.Fatal("invalid manifest accepted")
		}
	}
}
