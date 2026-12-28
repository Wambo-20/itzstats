package main

import (
	"strings"
	"testing"
)

func TestPlatformUpdateVersions(t *testing.T) {
	for _, x := range []struct{ kind, raw, want string }{
		{"ha", "name: itzStats\nversion: \"0.6.18-ha-beta1\"\n", "0.6.18-ha-beta1"},
		{"nas", "0.6.18-beta1\n", "0.6.18-beta1"},
		{"hub", "{\"version\":\"0.1.1-hub-beta1\"}", "0.1.1-hub-beta1"},
	} {
		v, e := readPlatformVersion(x.kind, strings.NewReader(x.raw))
		if e != nil || v != x.want {
			t.Fatal(v, e)
		}
	}
	for _, x := range []struct {
		a, b string
		want bool
	}{
		{"0.6.17-beta1", "0.6.18-beta1", true}, {"0.6.18-ha-beta1", "0.6.18-ha-beta1", false}, {"0.1.1-hub-beta2", "0.1.1-hub-beta1", false}, {"0.6.18-beta1", "0.6.18-beta2", true},
	} {
		v, e := platformNewer(x.a, x.b)
		if e != nil || v != x.want {
			t.Fatal(v, e)
		}
	}
	if _, e := readPlatformVersion("nas", strings.NewReader("0.6.18-beta1/evil")); e == nil {
		t.Fatal("invalid version accepted")
	}
}
