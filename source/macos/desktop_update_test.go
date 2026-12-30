package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestDesktopSelectArchitecture(t *testing.T) {
	data := `[
 {"tag_name":"linux-v0.6.19-beta.1","assets":[{"name":"itzStats-0.6.19-Linux-amd64.deb"},{"name":"SHA256-Linux.txt"}]},
 {"tag_name":"macos-v0.6.20-beta.1","draft":true,"assets":[{"name":"itzStats-0.6.20-macOS-Intel.zip"},{"name":"SHA256-macOS.txt"}]},
 {"tag_name":"macos-v0.6.18-beta.1","assets":[{"name":"itzStats-0.6.18-macOS-Intel.zip"},{"name":"SHA256-macOS.txt"}]},
 {"tag_name":"macos-v0.6.19-beta.1","assets":[{"name":"itzStats-0.6.19-macOS-AppleSilicon.zip"},{"name":"SHA256-macOS.txt"}]}
 ]`
	for _, tt := range []struct{ os, arch, want string }{
		{"darwin", "amd64", "0.6.18"}, {"darwin", "arm64", "0.6.19"}, {"linux", "amd64", "0.6.19"},
	} {
		got, e := selectDesktopRelease(strings.NewReader(data), "0.6.17", tt.os, tt.arch)
		if e != nil || !got.Available || !got.Installable || got.Latest != tt.want {
			t.Fatalf("%+v %v", got, e)
		}
	}
	got, e := selectDesktopRelease(strings.NewReader(data), "0.6.18", "darwin", "amd64")
	if e != nil || got.Available {
		t.Fatalf("%+v %v", got, e)
	}
}
func TestDesktopPrefersDMG(t *testing.T) {
	data := `[{"tag_name":"macos-v0.7.2-beta.1","assets":[{"name":"itzStats-0.7.2-macOS-Intel.zip"},{"name":"itzStats-0.7.2-macOS-Intel.dmg"},{"name":"itzStats-0.7.2-macOS-AppleSilicon.zip"},{"name":"SHA256-macOS.txt"}]}]`
	for arch, want := range map[string]string{"amd64": "itzStats-0.7.2-macOS-Intel.dmg", "arm64": "itzStats-0.7.2-macOS-AppleSilicon.zip"} {
		got, e := selectDesktopRelease(strings.NewReader(data), "0.7.1", "darwin", arch)
		if e != nil || got.Asset != want {
			t.Fatalf("%+v %v", got, e)
		}
	}
}
func TestDesktopChecksum(t *testing.T) {
	data := []byte("test")
	h := sha256.Sum256(data)
	sum := hex.EncodeToString(h[:])
	got, e := desktopChecksum(strings.NewReader(sum+"  package.zip\n"), "package.zip")
	if e != nil || got != sum {
		t.Fatal(got, e)
	}
	if _, e = desktopChecksum(strings.NewReader(sum+" package.zip\n"+sum+" package.zip"), "package.zip"); e == nil {
		t.Fatal("duplicate accepted")
	}
	var dst bytes.Buffer
	if _, e = desktopVerifiedCopy(&dst, bytes.NewReader(data), sum); e != nil || !bytes.Equal(dst.Bytes(), data) {
		t.Fatal(e)
	}
	if _, e = desktopVerifiedCopy(&dst, strings.NewReader("wrong"), sum); e == nil {
		t.Fatal("corrupt payload accepted")
	}
}
