package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// All update requests use the official public repository. No printer data is sent.
const platformUpdateBase = "https://raw.githubusercontent.com/Wambo-20/itzstats/main/"

var platformVersionRE = regexp.MustCompile(`^([0-9]{1,6})\.([0-9]{1,6})\.([0-9]{1,6})(?:-(?:ha-|hub-)?beta\.?([0-9]{1,6}))?$`)
var haVersionRE = regexp.MustCompile(`(?m)^version:\s*"?([0-9.]+-ha-beta[0-9]+)"?\s*$`)

type platformUpdateStatus struct {
	Current, Latest, Method, URL string
	Available                    bool
}

func platformParts(v string) ([4]int, error) {
	var p [4]int
	m := platformVersionRE.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return p, fmt.Errorf("Versionsnummer ungültig")
	}
	for i := 1; i < len(m); i++ {
		if m[i] != "" {
			p[i-1], _ = strconv.Atoi(m[i])
		}
	}
	return p, nil
}
func platformNewer(current, latest string) (bool, error) {
	a, e := platformParts(current)
	if e != nil {
		return false, e
	}
	b, e := platformParts(latest)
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
func readPlatformVersion(kind string, r io.Reader) (string, error) {
	b, e := io.ReadAll(io.LimitReader(r, 32769))
	if e != nil || len(b) > 32768 {
		return "", fmt.Errorf("Versionsinformation nicht lesbar")
	}
	var v string
	switch kind {
	case "ha":
		m := haVersionRE.FindSubmatch(b)
		if m != nil {
			v = string(m[1])
		}
	case "nas":
		v = strings.TrimSpace(string(b))
	case "hub":
		var info struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(b, &info) == nil {
			v = info.Version
		}
	}
	if _, e = platformParts(v); e != nil {
		return "", e
	}
	return v, nil
}
func platformUpdate(kind, current string) (platformUpdateStatus, error) {
	x := platformUpdateStatus{Current: current}
	var target string
	switch kind {
	case "ha":
		target = "itzstats/config.yaml"
		x.Method = "In Home Assistant unter Einstellungen → Apps die Aktualisierung installieren. Der Supervisor verwaltet die Daten und Installation."
		x.URL = "https://github.com/Wambo-20/itzstats#home-assistant-os-installieren"
	case "nas":
		target = "nas/VERSION"
		x.Method = "Im Container-Manager das neue Image laden und den Container mit unverändertem Datenvolume und Passwort neu bereitstellen."
		x.URL = "https://github.com/Wambo-20/itzstats/tree/main/nas"
	case "hub":
		target = "updates/hub.json"
		x.Method = "Native Hub-Aktualisierung nach Anleitung durchführen. Keine SD-Karte neu flashen. Laufende Drucke zuerst beenden."
		x.URL = "https://github.com/Wambo-20/itzstats#raspberry-pi-hub"
	default:
		return x, fmt.Errorf("Update bitte in der Android-Hub-App prüfen")
	}
	c := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequest("GET", platformUpdateBase+target, nil)
	if e != nil {
		return x, e
	}
	req.Header.Set("Cache-Control", "no-cache")
	response, e := c.Do(req)
	if e != nil {
		return x, fmt.Errorf("Updateprüfung nicht erreichbar")
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return x, fmt.Errorf("Updateinformation nicht verfügbar (%d)", response.StatusCode)
	}
	x.Latest, e = readPlatformVersion(kind, response.Body)
	if e != nil {
		return x, e
	}
	x.Available, e = platformNewer(current, x.Latest)
	if e != nil {
		return x, e
	}
	// NAS source metadata is written before the image is pushed. Confirm the
	// published public registry manifest before advertising an available update.
	if kind == "nas" && x.Available {
		if e = confirmNASImage(c, x.Latest); e != nil {
			return x, e
		}
	}
	return x, nil
}
func confirmNASImage(c *http.Client, version string) error {
	if _, e := platformParts(version); e != nil {
		return e
	}
	tokenURL := "https://ghcr.io/token?service=ghcr.io&scope=repository:wambo-20/itzstats-nas:pull"
	r, e := c.Get(tokenURL)
	if e != nil {
		return fmt.Errorf("Container-Registry nicht erreichbar")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("Container-Registry noch nicht verfügbar")
	}
	var auth struct {
		Token string `json:"token"`
	}
	if e = json.NewDecoder(io.LimitReader(r.Body, 32768)).Decode(&auth); e != nil || auth.Token == "" {
		return fmt.Errorf("Container-Registry nicht erreichbar")
	}
	req, e := http.NewRequest("HEAD", "https://ghcr.io/v2/wambo-20/itzstats-nas/manifests/"+version, nil)
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+auth.Token)
	req.Header.Set("Accept", "application/vnd.oci.image.manifest.v1+json, application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.docker.distribution.manifest.list.v2+json")
	r2, e := c.Do(req)
	if e != nil {
		return fmt.Errorf("Container-Registry nicht erreichbar")
	}
	defer r2.Body.Close()
	if r2.StatusCode != 200 {
		return fmt.Errorf("Container-Update wird noch veröffentlicht")
	}
	return nil
}
