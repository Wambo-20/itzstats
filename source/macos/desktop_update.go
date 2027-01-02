package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const desktopReleaseAPI = "https://api.github.com/repos/Wambo-20/itzstats/releases?per_page=30"
const desktopReleaseBase = "https://github.com/Wambo-20/itzstats/releases/download/"
const desktopMaxUpdateBytes = 512 << 20

var desktopTagRE = regexp.MustCompile(`^(macos|linux)-v(\d{1,6}\.\d{1,6}\.\d{1,6})-beta\.(\d{1,6})$`)
var desktopDigestRE = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)

type desktopUpdateInfo struct {
	Current, Latest, SHA256, Tag, Asset, ChecksumAsset string
	Available, Installable                             bool
}
type desktopGithubAsset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}
type desktopGithubRelease struct {
	Tag    string               `json:"tag_name"`
	Draft  bool                 `json:"draft"`
	Assets []desktopGithubAsset `json:"assets"`
}

func desktopVersionParts(v string) ([3]int, bool) {
	var p [3]int
	fields := strings.Split(v, ".")
	if len(fields) != 3 {
		return p, false
	}
	for i, s := range fields {
		if len(s) == 0 || len(s) > 6 {
			return p, false
		}
		for _, c := range s {
			if c < '0' || c > '9' {
				return p, false
			}
		}
		n, e := strconv.Atoi(s)
		if e != nil {
			return p, false
		}
		p[i] = n
	}
	return p, true
}
func desktopCompare(a, b [3]int) int {
	for i := range a {
		if a[i] > b[i] {
			return 1
		}
		if a[i] < b[i] {
			return -1
		}
	}
	return 0
}
func desktopPlatform(goos, arch, version string) (string, string, string, error) {
	switch goos {
	case "darwin":
		label := ""
		switch arch {
		case "amd64":
			label = "Intel"
		case "arm64":
			label = "AppleSilicon"
		}
		if label != "" {
			return "macos", "itzStats-" + version + "-macOS-" + label + ".zip", "SHA256-macOS.txt", nil
		}
	case "linux":
		if arch == "amd64" || arch == "arm64" {
			return "linux", "itzStats-" + version + "-Linux-" + arch + ".deb", "SHA256-Linux.txt", nil
		}
	}
	return "", "", "", fmt.Errorf("Plattform nicht unterstützt")
}
func selectDesktopRelease(r io.Reader, current, goos, arch string) (desktopUpdateInfo, error) {
	result := desktopUpdateInfo{Current: current}
	cv, ok := desktopVersionParts(current)
	if !ok {
		return result, fmt.Errorf("Ungültige installierte Versionsnummer")
	}
	plat, _, _, e := desktopPlatform(goos, arch, current)
	if e != nil {
		return result, e
	}
	data, e := io.ReadAll(io.LimitReader(r, (2<<20)+1))
	if e != nil || len(data) > 2<<20 {
		return result, fmt.Errorf("Updateinformation nicht lesbar")
	}
	var releases []desktopGithubRelease
	if e = json.Unmarshal(data, &releases); e != nil {
		return result, fmt.Errorf("Updateinformation ungültig")
	}
	var best [3]int
	bestRevision := -1
	for _, rel := range releases {
		m := desktopTagRE.FindStringSubmatch(rel.Tag)
		if rel.Draft || m == nil || m[1] != plat {
			continue
		}
		v, ok := desktopVersionParts(m[2])
		if !ok {
			continue
		}
		rev, _ := strconv.Atoi(m[3])
		if result.Latest != "" && (desktopCompare(v, best) < 0 || (desktopCompare(v, best) == 0 && rev <= bestRevision)) {
			continue
		}
		_, asset, checksum, _ := desktopPlatform(goos, arch, m[2])
		// Auf dem Mac das Installationsfenster (DMG) laden; ältere Releases haben nur das ZIP.
		if dmg := strings.TrimSuffix(asset, ".zip") + ".dmg"; goos == "darwin" {
			for _, a := range rel.Assets {
				if a.Name == dmg {
					asset = dmg
				}
			}
		}
		found, hasChecksum := false, false
		digest := ""
		for _, a := range rel.Assets {
			if a.Name == asset {
				found = true
				digest = strings.TrimPrefix(a.Digest, "sha256:")
				if !desktopDigestRE.MatchString(digest) {
					digest = ""
				}
			}
			if a.Name == checksum {
				hasChecksum = true
			}
		}
		if !found || (!hasChecksum && digest == "") {
			continue
		}
		best, bestRevision = v, rev
		result = desktopUpdateInfo{Current: current, Latest: m[2], Tag: rel.Tag, Asset: asset, SHA256: digest}
		if hasChecksum {
			result.ChecksumAsset = checksum
		}
	}
	if result.Latest == "" {
		return result, fmt.Errorf("Kein veröffentlichtes Paket für diese Plattform gefunden")
	}
	result.Available = desktopCompare(best, cv) > 0
	result.Installable = result.Available
	return result, nil
}
func desktopAllowedURL(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Hostname() {
	case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	}
	return false
}
func desktopDownloadClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(r *http.Request, prev []*http.Request) error {
		if len(prev) > 4 || !desktopAllowedURL(r.URL) {
			return fmt.Errorf("Unerwartete Download-Adresse")
		}
		return nil
	}}
}
func desktopCheck() (desktopUpdateInfo, error) {
	c := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequest("GET", desktopReleaseAPI, nil)
	if e != nil {
		return desktopUpdateInfo{}, e
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Cache-Control", "no-cache")
	r, e := c.Do(req)
	if e != nil {
		return desktopUpdateInfo{}, fmt.Errorf("Updateprüfung nicht erreichbar")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return desktopUpdateInfo{}, fmt.Errorf("Updateprüfung nicht verfügbar (%d)", r.StatusCode)
	}
	return selectDesktopRelease(r.Body, desktopVersion, runtime.GOOS, runtime.GOARCH)
}

var desktopUpdateMu sync.Mutex
var desktopUpdateLast desktopUpdateInfo
var desktopUpdateAt time.Time
var desktopUpdateError error
var desktopDownloadMu sync.Mutex

func desktopRefresh(force bool) (desktopUpdateInfo, error) {
	desktopUpdateMu.Lock()
	defer desktopUpdateMu.Unlock()
	if !force && time.Since(desktopUpdateAt) < 5*time.Minute {
		return desktopUpdateLast, desktopUpdateError
	}
	if !force && desktopUpdateError == nil && desktopUpdateLast.Latest != "" && time.Since(desktopUpdateAt) < 6*time.Hour {
		return desktopUpdateLast, nil
	}
	x, e := desktopCheck()
	desktopUpdateAt = time.Now()
	desktopUpdateError = e
	if e == nil {
		desktopUpdateLast = x
	}
	return x, e
}
func desktopChecksum(r io.Reader, asset string) (string, error) {
	b, e := io.ReadAll(io.LimitReader(r, 16385))
	if e != nil || len(b) > 16384 {
		return "", fmt.Errorf("Prüfsummendatei ungültig")
	}
	found := ""
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == asset {
			if found != "" || !desktopDigestRE.MatchString(f[0]) {
				return "", fmt.Errorf("Prüfsumme mehrdeutig oder ungültig")
			}
			found = strings.ToLower(f[0])
		}
	}
	if found == "" {
		return "", fmt.Errorf("Prüfsumme fehlt")
	}
	return found, nil
}
func desktopVerifiedCopy(dst io.Writer, src io.Reader, sha string) (int64, error) {
	if !desktopDigestRE.MatchString(sha) {
		return 0, fmt.Errorf("Ungültige Prüfsumme")
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(dst, h), io.LimitReader(src, desktopMaxUpdateBytes+1))
	if e != nil || n == 0 || n > desktopMaxUpdateBytes {
		return n, fmt.Errorf("Download unvollständig oder zu groß")
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), sha) {
		return n, fmt.Errorf("Prüfsumme stimmt nicht; Update verworfen")
	}
	return n, nil
}
func desktopDownload(version string) (string, error) {
	if !desktopDownloadMu.TryLock() {
		return "", fmt.Errorf("Ein Download läuft bereits")
	}
	defer desktopDownloadMu.Unlock()
	x, e := desktopRefresh(true)
	if e != nil {
		return "", e
	}
	if !x.Available || !x.Installable || x.Latest != version {
		return "", fmt.Errorf("Kein geprüftes Update verfügbar")
	}
	c := desktopDownloadClient()
	get := func(name string) (*http.Response, error) {
		r, e := c.Get(desktopReleaseBase + x.Tag + "/" + name)
		if e != nil {
			return nil, e
		}
		if r.StatusCode != 200 {
			r.Body.Close()
			return nil, fmt.Errorf("Download nicht verfügbar (%d)", r.StatusCode)
		}
		return r, nil
	}
	if x.SHA256 == "" {
		if x.ChecksumAsset == "" {
			return "", fmt.Errorf("Prüfsumme fehlt")
		}
		r, e := get(x.ChecksumAsset)
		if e != nil {
			return "", e
		}
		x.SHA256, e = desktopChecksum(r.Body, x.Asset)
		r.Body.Close()
		if e != nil {
			return "", e
		}
	}
	dir, e := downloadsDir()
	if e != nil {
		return "", e
	}
	file, e := os.CreateTemp(dir, ".itzstats-update-*")
	if e != nil {
		return "", e
	}
	tmp := file.Name()
	defer os.Remove(tmp)
	defer file.Close()
	r, e := get(x.Asset)
	if e != nil {
		return "", e
	}
	defer r.Body.Close()
	if r.ContentLength > desktopMaxUpdateBytes {
		return "", fmt.Errorf("Update zu groß")
	}
	if _, e = desktopVerifiedCopy(file, r.Body, x.SHA256); e != nil {
		return "", e
	}
	if e = file.Sync(); e != nil {
		return "", e
	}
	if e = file.Close(); e != nil {
		return "", e
	}
	// Preserve existing downloads rather than replacing an unrelated file.
	dest := filepath.Join(dir, x.Asset)
	if _, e = os.Lstat(dest); e == nil {
		dest = filepath.Join(dir, fmt.Sprintf("%d-%s", time.Now().UnixNano(), x.Asset))
	}
	if e = os.Link(tmp, dest); e != nil {
		return "", e
	}
	return dest, nil
}
func monitorDesktopUpdates(stop <-chan struct{}) {
	// Reminds four times a day until the update is installed.
	run := func() {
		if x, e := desktopRefresh(true); e == nil && x.Available {
			ui.Dispatch(func() {
				enqueueDesktopBuddy("itzStats · Update verfügbar", "Version "+x.Latest+" steht bereit. In den Einstellungen kannst du sie installieren.")
			})
		}
	}
	timer := time.NewTicker(6 * time.Hour)
	defer timer.Stop()
	select {
	case <-stop:
		return
	case <-time.After(4 * time.Second):
	}
	run()
	for {
		select {
		case <-stop:
			return
		case <-timer.C:
			run()
		}
	}
}
