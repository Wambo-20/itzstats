package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestManifestInstaller(t *testing.T) {
	digest := strings.Repeat("a", 64)
	x, e := readRelease(strings.NewReader(`{"version":"9.9.9","sha256":"` + digest + `","url":"https://evil.example/evil.zip"}`))
	if e != nil || !x.Installable || x.SHA256 != digest {
		t.Fatal(x, e)
	}
	u, e := releasePackageURL(x.Latest)
	if e != nil || !strings.HasPrefix(u, "https://raw.githubusercontent.com/Wambo-20/itzstats/main/downloads/") {
		t.Fatal(u, e)
	}
	if _, e = releasePackageURL("../bad"); e == nil {
		t.Fatal("unsafe version")
	}
	if _, e = readRelease(strings.NewReader(`{"version":"9.9.9","sha256":"bad"}`)); e == nil {
		t.Fatal("invalid digest")
	}
	x, e = readRelease(strings.NewReader(`{"version":"9.9.9"}`))
	if e != nil || x.Installable {
		t.Fatal(x, e)
	}
}
func TestPackageHash(t *testing.T) {
	b := []byte("test")
	h := sha256.Sum256(b)
	digest := hex.EncodeToString(h[:])
	if out, e := verifiedPackage(bytes.NewReader(b), digest); e != nil || !bytes.Equal(out, b) {
		t.Fatal(e)
	}
	if _, e := verifiedPackage(bytes.NewReader([]byte("tampered")), digest); e == nil {
		t.Fatal("tampered package accepted")
	}
}
func TestPackageExtractionRejectsInvalid(t *testing.T) {
	for _, names := range [][]string{{"../itzStats.exe"}, {"itzStats.exe", "ITZSTATS.EXE"}, {"itzStats.exe"}} {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for _, n := range names {
			f, e := w.Create(n)
			if e != nil {
				t.Fatal(e)
			}
			f.Write([]byte("not PE"))
		}
		w.Close()
		if _, e := extractUpdate(b.Bytes()); e == nil {
			t.Fatal("invalid package accepted", names)
		}
	}
}
