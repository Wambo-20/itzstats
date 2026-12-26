package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const maxUpdateBytes = 64 << 20

var shaPattern = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)

func releasePackageURL(version string) (string, error) {
	if _, err := versionParts(version); err != nil {
		return "", err
	}
	return "https://raw.githubusercontent.com/Wambo-20/itzstats/main/downloads/itzStats-" + version + "-Windows-x64.zip", nil
}

func allowedDownloadURL(u *url.URL) bool {
	return u.Scheme == "https" && u.Host == "raw.githubusercontent.com" && u.User == nil
}

func downloadRelease(x releaseInfo) ([]byte, error) {
	if !x.Available || !x.Installable || !shaPattern.MatchString(x.SHA256) {
		return nil, fmt.Errorf("Kein geprüftes Update verfügbar")
	}
	u, err := releasePackageURL(x.Latest)
	if err != nil {
		return nil, err
	}
	c := &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(r *http.Request, prev []*http.Request) error {
		if len(prev) > 2 || !allowedDownloadURL(r.URL) || r.URL.String() != u {
			return fmt.Errorf("Unerwartete Download-Adresse")
		}
		return nil
	}}
	r, err := c.Get(u)
	if err != nil {
		return nil, fmt.Errorf("Update konnte nicht geladen werden: %w", err)
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Download nicht verfügbar (%d)", r.StatusCode)
	}
	if r.ContentLength > maxUpdateBytes {
		return nil, fmt.Errorf("Update zu groß")
	}
	return verifiedPackage(r.Body, x.SHA256)
}

func verifiedPackage(r io.Reader, digest string) ([]byte, error) {
	if !shaPattern.MatchString(digest) {
		return nil, fmt.Errorf("Ungültige Prüfsumme")
	}
	b, err := io.ReadAll(io.LimitReader(r, maxUpdateBytes+1))
	if err != nil || len(b) > maxUpdateBytes {
		return nil, fmt.Errorf("Update unvollständig oder zu groß")
	}
	h := sha256.Sum256(b)
	if !strings.EqualFold(hex.EncodeToString(h[:]), digest) {
		return nil, fmt.Errorf("Prüfsumme stimmt nicht. Update wurde verworfen.")
	}
	return b, nil
}

// Only the one expected executable is extracted; no archive paths are written.
func extractUpdate(b []byte) ([]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, fmt.Errorf("Update-Archiv ungültig")
	}
	var target *zip.File
	for _, f := range z.File {
		if strings.EqualFold(f.Name, "itzStats.exe") {
			if target != nil || !f.Mode().IsRegular() || f.UncompressedSize64 > maxUpdateBytes {
				return nil, fmt.Errorf("Mehrdeutige oder ungültige Programmdatei")
			}
			target = f
		}
	}
	if target == nil {
		return nil, fmt.Errorf("Programmdatei fehlt")
	}
	r, err := target.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, maxUpdateBytes+1))
	if err != nil || len(data) > maxUpdateBytes || uint64(len(data)) != target.UncompressedSize64 {
		return nil, fmt.Errorf("Programmdatei unvollständig")
	}
	p, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Keine gültige Windows-Programmdatei")
	}
	defer p.Close()
	if p.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || p.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 || p.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return nil, fmt.Errorf("Falsche Windows-Architektur")
	}
	return data, nil
}
