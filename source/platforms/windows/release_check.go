package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const desktopVersion = "0.0.0"

func init() { onlineVersion = desktopVersion }

const releaseManifest = "https://raw.githubusercontent.com/Wambo-20/itzstats/main/updates/windows.json"
const releaseDownloads = "https://github.com/Wambo-20/itzstats#downloads"

type releaseInfo struct {
	Current     string
	Latest      string
	Available   bool
	SHA256      string
	Installable bool
}

var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})$`)

func versionParts(v string) ([3]int, error) {
	var p [3]int
	if !versionPattern.MatchString(v) {
		return p, fmt.Errorf("Ungültige Versionsnummer")
	}
	for i, x := range strings.Split(v, ".") {
		p[i], _ = strconv.Atoi(x)
	}
	return p, nil
}
func newerVersion(current, latest string) (bool, error) {
	a, e := versionParts(current)
	if e != nil {
		return false, e
	}
	b, e := versionParts(latest)
	if e != nil {
		return false, e
	}
	for i := range a {
		if a[i] != b[i] {
			return b[i] > a[i], nil
		}
	}
	return false, nil
}
func readRelease(r io.Reader) (releaseInfo, error) {
	info := releaseInfo{Current: desktopVersion}
	data, e := io.ReadAll(io.LimitReader(r, 4097))
	if e != nil || len(data) > 4096 {
		return info, fmt.Errorf("Updateinformation nicht lesbar")
	}
	var m struct {
		Version string `json:"version"`
		SHA256  string `json:"sha256"`
	}
	if e = json.Unmarshal(data, &m); e != nil {
		return info, fmt.Errorf("Updateinformation ungültig")
	}
	info.Latest = m.Version
	info.Available, e = newerVersion(desktopVersion, m.Version)
	if m.SHA256 != "" && !shaPattern.MatchString(m.SHA256) {
		return info, fmt.Errorf("Ungültige Update-Prüfsumme")
	}
	info.SHA256 = strings.ToLower(m.SHA256)
	info.Installable = info.Available && info.SHA256 != ""
	return info, e
}
func checkRelease() (releaseInfo, error) {
	c := &http.Client{Timeout: 7 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequest("GET", releaseManifest+"?check="+strconv.FormatInt(time.Now().UnixNano(), 10), nil)
	if e != nil {
		return releaseInfo{}, e
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Cache-Control", "no-cache")
	r, e := c.Do(req)
	if e != nil {
		return releaseInfo{}, fmt.Errorf("Updateprüfung nicht erreichbar")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return releaseInfo{}, fmt.Errorf("Updateprüfung nicht verfügbar (%d)", r.StatusCode)
	}
	return readRelease(r.Body)
}

var releaseMu sync.Mutex
var releaseLast releaseInfo

func cachedRelease() releaseInfo {
	releaseMu.Lock()
	defer releaseMu.Unlock()
	return releaseLast
}
func refreshRelease() (releaseInfo, error) {
	releaseMu.Lock()
	defer releaseMu.Unlock()
	x, e := checkRelease()
	if e == nil {
		releaseLast = x
	}
	return x, e
}

const releaseInterval = 12 * time.Hour

