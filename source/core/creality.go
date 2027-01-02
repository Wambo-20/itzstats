package main

// Stock Creality LAN telemetry, tested on a K2 Combo, experimental on other models. No device-control commands are sent.
// Field names and units cross-checked against the public ha_creality_ws project
// and Creality stock UI protocol notes. This implementation is independent.
import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const crealityNoKey = "itzstats:creality:no-key"

// Replaced in tests by a simulated printer.
var crealityHost = func(ip string) string { return ip + ":9999" }

// Status is requested every ten seconds; three missed answers mean a dead link.
var crealitySilence = 35 * time.Second

type crealityFrame map[string]json.RawMessage

func crealityFields(data []byte) (crealityFrame, bool) {
	var raw crealityFrame
	if json.Unmarshal(data, &raw) != nil || raw == nil {
		return nil, false
	}
	result := crealityFrame{}
	// Some firmware wraps telemetry in params; top-level values take precedence.
	var wrapped crealityFrame
	_ = json.Unmarshal(raw["params"], &wrapped)
	for _, k := range []string{"state", "printFileName", "printProgress", "dProgress", "printJobTime", "printStartTime", "printLeftTime", "usedMaterialLength", "retGcodeFileInfo", "retGcodeFileInfo2"} {
		if v, ok := wrapped[k]; ok {
			result[k] = v
		}
		if v, ok := raw[k]; ok {
			result[k] = v
		}
	}
	var mode string
	_ = json.Unmarshal(raw["ModeCode"], &mode)
	return result, mode == "heart_beat"
}

func (f crealityFrame) num(k string, max float64) (float64, bool) {
	b := f[k]
	if len(b) == 0 {
		return 0, false
	}
	var n float64
	if string(b) == "null" {
		return 0, false
	}
	if json.Unmarshal(b, &n) != nil {
		var s string
		if json.Unmarshal(b, &s) != nil {
			return 0, false
		}
		var e error
		n, e = strconv.ParseFloat(s, 64)
		if e != nil {
			return 0, false
		}
	}
	return n, !math.IsNaN(n) && !math.IsInf(n, 0) && n >= 0 && n <= max
}
func (f crealityFrame) file() string {
	var s string
	_ = json.Unmarshal(f["printFileName"], &s)
	if len(s) > 1024 || strings.ContainsAny(s, "\r\n\x00") {
		return ""
	}
	return strings.TrimSpace(s)
}
func (f crealityFrame) start(t int64) int64 {
	n, ok := f.num("printStartTime", float64(t)+300)
	if !ok || n < 946684800 || n != math.Trunc(n) {
		return 0
	}
	return int64(n)
}
func (f crealityFrame) state() (int, bool) {
	n, ok := f.num("state", 99)
	return int(n), ok && n == math.Trunc(n)
}
func (f crealityFrame) progress() (int, bool) {
	n, ok := f.num("printProgress", 100)
	if !ok {
		n, ok = f.num("dProgress", 100)
	}
	return int(n), ok
}
func crealityMerge(s, delta crealityFrame, t int64) {
	// New identity invalidates cumulative per-print measurements from the old job.
	newFile := delta.file()
	oldStart, newStart := s.start(t), delta.start(t)
	if (newFile != "" && s.file() != "" && newFile != s.file()) || (oldStart > 0 && newStart > 0 && newStart != oldStart) {
		for _, k := range []string{"printProgress", "dProgress", "printJobTime", "printStartTime", "printLeftTime", "usedMaterialLength"} {
			delete(s, k)
		}
		if oldStart > 0 && newStart > 0 && newStart != oldStart && delta["printFileName"] == nil {
			delete(s, "printFileName")
		}
	}
	for k, v := range delta {
		s[k] = v
	}
	// Explicit progress wins over an older alias, including zero.
	if _, ok := delta["dProgress"]; ok {
		if _, ok := delta["printProgress"]; !ok {
			delete(s, "printProgress")
		}
	}
}

// Returns the current job plus an optional interrupted predecessor. Only an
// observed active job is recorded; stale finished telemetry cannot create one.
func crealityJob(old Job, s, delta crealityFrame, sn string, t int64) (Job, *Job, bool) {
	state, good := s.state()
	if !good {
		return old, nil, false
	}
	file := s.file()
	start := s.start(t)
	task := ""
	if start > 0 {
		task = strconv.FormatInt(start, 10)
	}
	elapsed, hasElapsed := s.num("printJobTime", 365*86400)
	if hasElapsed && start > 0 && elapsed > float64(t-start+120) {
		hasElapsed = false
	}
	progress, hasProgress := s.progress()
	running := state == 1 || state == 5
	// Different reported start or file, or elapsed reset on firmware without timestamps.
	changed := old.ID != "" && ((file != "" && old.File != file) || (task != "" && old.Task != task && !strings.HasPrefix(old.Task, "observed-")))
	reset := task == "" && file == old.File && hasElapsed && old.Seconds > int64(elapsed)+10 && running
	// A start timestamp can arrive before its new filename. Wait for the filename.
	if running && file == "" {
		return old, nil, false
	}
	if active(old.State) && state == 0 && file == "" && delta["printFileName"] != nil && delta["state"] != nil {
		old.State = "UNKNOWN"
		old.Partial = true
		old.Last = t
		old.Note = "Creality · Abschlussstatus nicht beobachtet"
		return old, nil, true
	}
	// A completed job never reopens on a stale active packet with the same timestamp.
	if !active(old.State) && old.ID != "" && !changed && !reset {
		return old, nil, false
	}
	var interrupted *Job
	if active(old.State) && (changed || reset) {
		previous := old
		previous.State = "UNKNOWN"
		previous.Partial = true
		previous.Note = "Creality · vorheriger Abschluss nicht beobachtet"
		interrupted = &previous
		old = Job{}
	}
	fresh := old.ID == "" || !active(old.State)
	if fresh {
		if !running || file == "" {
			return old, interrupted, interrupted != nil
		}
		// State/progress/elapsed must be fresh; a file-only delta is not a new job.
		if delta["state"] == nil && delta["printJobTime"] == nil && delta["printProgress"] == nil && delta["dProgress"] == nil {
			return old, interrupted, interrupted != nil
		}
		if start == 0 {
			start = t
			task = "observed-" + strconv.FormatInt(t, 10)
			if hasElapsed && elapsed > 0 && elapsed < float64(t-946684800) {
				start = t - int64(elapsed)
			}
		}
		hash := sha256.Sum256([]byte(task + ":" + file))
		old = Job{ID: fmt.Sprintf("%013d-%x-%s", start, hash[:6], sn), SN: sn, Task: task, Name: path.Base(strings.ReplaceAll(file, "\\", "/")), File: file, Start: start, Last: t, Partial: !hasProgress || progress > 0 || task[0] == 'o'}
	} else if file != "" && file != old.File {
		return old, interrupted, false
	}
	// A reconnect or missing identity must not mistake a different terminal print
	// for the active job. Require reported file match and consistent start.
	if !running {
		_, explicit := delta.state()
		if !explicit || file == "" || file != old.File || (task != "" && !strings.HasPrefix(old.Task, "observed-") && task != old.Task) {
			return old, interrupted, false
		}
		if state != 2 && state != 4 {
			return old, interrupted, false
		}
	}
	if t-old.Last > outageLimit {
		// The printer's own clock covers an outage, but only while the very same
		// print, identified by its start time, is still going on.
		if !running || task == "" || task != old.Task || !hasElapsed || !resumedRuntime(old, int64(elapsed), t) || (hasProgress && progress < old.Progress) {
			old.Partial = true
		}
	}
	if hasElapsed && int64(elapsed) >= old.Seconds && elapsed <= float64(t-old.Start+120) {
		old.Seconds = int64(elapsed)
	} else if !fresh && old.State == "RUNNING" && t > old.Last && t-old.Last <= outageLimit && !hasElapsed {
		old.Seconds += t - old.Last
	}
	if hasProgress {
		old.Progress = progress
	}
	if remaining, ok := s.num("printLeftTime", 1209600); ok {
		old.Remaining = int(math.Ceil(remaining / 60))
		old.RemainingAt = t
	}
	// Length is in millimetres. Use only a fresh sample, never the stale cached
	// length from a previous print. Weight/material cannot be inferred reliably.
	if mm, ok := delta.num("usedMaterialLength", 1e9); ok && mm > 0 && (!fresh || (hasElapsed && elapsed > 0)) {
		if len(old.Parts) == 0 || mm/1000 >= old.Parts[0].Meters {
			old.Parts = []Material{{ID: "gesamt", Type: "Unbekannt", Meters: mm / 1000}}
		}
	}
	old.Last = t
	old.Note = "Creality · Live-Telemetrie · Gewicht/Material unbekannt"
	switch state {
	case 1:
		old.State = "RUNNING"
	case 5:
		old.State = "PAUSE"
	case 2:
		old.State = "FINISH"
		old.Progress = 100
		if len(old.Parts) > 0 {
			old.Note += " · zuletzt gemeldete Filamentlänge"
		} else {
			old.Note += " · Verbrauch unbekannt"
		}
	case 4:
		old.State = "FAILED"
		old.Parts = nil
	}
	return old, interrupted, true
}

type crealitySession struct {
	c  *websocket.Conn
	mu sync.Mutex
}

func (s *crealitySession) send(v string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.c.SetWriteDeadline(time.Now().Add(4 * time.Second))
	return s.c.WriteMessage(websocket.TextMessage, []byte(v))
}
func crealityDial(ip string) (*crealitySession, error) {
	if !local(ip) {
		return nil, fmt.Errorf("Private IPv4-Adresse erforderlich")
	}
	d := websocket.Dialer{HandshakeTimeout: 6 * time.Second}
	u := url.URL{Scheme: "ws", Host: crealityHost(ip), Path: "/"}
	c, resp, e := d.Dial(u.String(), nil)
	if e != nil && resp != nil && resp.Body != nil {
		resp.Body.Close()
	}
	if e != nil {
		return nil, fmt.Errorf("Creality-Drucker nicht erreichbar. IP-Adresse prüfen und ob der Drucker eingeschaltet ist (Port 9999).")
	}
	c.SetReadLimit(crealityMaxMessage)
	s := &crealitySession{c: c}
	if e = s.send(`{"method":"get","params":{"ReqPrinterPara":1}}`); e != nil {
		c.Close()
		return nil, e
	}
	return s, nil
}
func (s *crealitySession) read(silence time.Duration) (crealityFrame, error) {
	for {
		// Every message proves that the link is alive, including heartbeats and
		// frames without print fields. An idle printer sends little else.
		_ = s.c.SetReadDeadline(time.Now().Add(silence))
		_, b, e := s.c.ReadMessage()
		if e != nil {
			return nil, e
		}
		if string(b) == "heart_beat" {
			if e = s.send("ok"); e != nil {
				return nil, e
			}
			continue
		}
		f, heartbeat := crealityFields(b)
		if heartbeat {
			if e = s.send("ok"); e != nil {
				return nil, e
			}
			continue
		}
		if len(f) > 0 {
			return f, nil
		}
	}
}
func pairCreality(d Device) (string, error) {
	d.Name = strings.TrimSpace(d.Name)
	d.IP = strings.TrimSpace(d.IP)
	if !local(d.IP) || d.Name == "" || len(d.Name) > 90 {
		return "", fmt.Errorf("Name und private IPv4-Adresse prüfen")
	}
	// Fixed endpoint identity until real model/serial telemetry is validated.
	h := sha256.Sum256([]byte("creality:" + d.IP))
	sn := fmt.Sprintf("CREAL%x", h[:10])[:24]
	if d.SN != "" && d.SN != sn {
		return "", fmt.Errorf("IP geändert. Drucker als neue Verbindung hinzufügen.")
	}
	s, e := crealityDial(d.IP)
	if e != nil {
		return "", e
	}
	defer s.c.Close()
	snapshot := crealityFrame{}
	limit := time.AfterFunc(12*time.Second, func() { s.c.Close() })
	defer limit.Stop()
	for {
		f, e := s.read(12 * time.Second)
		if e != nil {
			return "", fmt.Errorf("Keine Creality-Drucktelemetrie empfangen")
		}
		crealityMerge(snapshot, f, now())
		if st, ok := snapshot.state(); ok && st <= 9 {
			break
		}
	}
	d.SN = sn
	d.Brand = "creality"
	d.Pin = ""
	d.FilePin = ""
	d.HardwareSerial = ""
	d.Secret, e = protect(crealityNoKey, true)
	if e != nil {
		return "", e
	}
	if e = save("devices", sn, d); e != nil {
		return "", e
	}
	startCreality(d)
	return "Creality verbunden · Live-Status · Beta", nil
}
func startCreality(d Device) {
	mu.Lock()
	if old := fleet[d.SN]; old != nil {
		close(old.stop)
	}
	w := &Watch{d: d, s: Status{Name: d.Name, IP: d.IP, SN: d.SN, Brand: "creality", Link: "Creality · verbinde …", Files: "Live-Telemetrie · keine Dateiprüfung"}, stop: make(chan struct{}), job: latest(d.SN)}
	fleet[d.SN] = w
	mu.Unlock()
	go w.crealityLoop()
}
func (w *Watch) crealityLoop() {
	var plan crealityPlan
	var ask crealityAsk
	for {
		select {
		case <-w.stop:
			return
		default:
		}
		s, e := crealityDial(w.d.IP)
		received := false
		if e == nil {
			done := make(chan struct{})
			go func() {
				ticker := time.NewTicker(10 * time.Second)
				defer ticker.Stop()
				for {
					select {
					case <-done:
						return
					case <-w.stop:
						s.c.Close()
						return
					case <-ticker.C:
						if s.send(`{"method":"get","params":{"ReqPrinterPara":1}}`) != nil {
							s.c.Close()
							return
						}
						if s.send(fmt.Sprintf(`{"ModeCode":"heart_beat","msg":"%s"}`, time.Now().Format(time.RFC3339))) != nil {
							s.c.Close()
							return
						}
					}
				}
			}()
			snapshot := crealityFrame{}
			for {
				f, e := s.read(crealitySilence)
				if e != nil {
					break
				}
				t := now()
				list := f.fileList()
				crealityMerge(snapshot, f, t)
				st, valid := snapshot.state()
				if !valid {
					continue
				}
				mu.Lock()
				if fleet[w.d.SN] != w {
					mu.Unlock()
					break
				}
				w.s.Online = true
				received = true
				w.s.Printing = st == 1
				w.s.Link = "Creality · Status empfangen"
				if p, ok := snapshot.progress(); ok {
					w.s.Progress = p
				}
				j, previous, changed := crealityJob(w.job, snapshot, f, w.d.SN, t)
				if previous != nil {
					if save("jobs", previous.ID, *previous) != nil {
						w.s.Issue = "Speichern fehlgeschlagen"
						mu.Unlock()
						continue
					}
				}
				if changed && j.ID == "" && previous != nil {
					w.job = Job{}
				}
				if j.ID != "" {
					if found, ok := crealityFind(list, j.ID, j.File); ok {
						plan = found
					}
					if j2, ok := plan.apply(j, t); ok {
						j, changed = j2, true
					}
				}
				if q := ask.next(j, plan, t); q != "" {
					_ = s.send(q)
				}
				if changed && j.ID != "" {
					if save("jobs", j.ID, j) == nil {
						w.job = j
						w.s.Issue = ""
					} else {
						w.s.Issue = "Speichern fehlgeschlagen"
					}
				}
				mu.Unlock()
			}
			close(done)
			s.c.Close()
		}
		// A dropped session that delivered data is redialled first. Only a failed
		// attempt shows the printer as offline.
		if received {
			if !w.prusaWait(2) {
				return
			}
			continue
		}
		w.prusaOffline("Creality · offline · neuer Versuch")
		if !w.prusaWait(5) {
			return
		}
	}
}
