package main

import (
	"crypto/sha256"
 "encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const moonNoKey = "itzstats:moonraker:no-key"

type moonStatus struct {
	Result struct {
		Status struct {
			Print    struct {
				State, Filename string
				Duration        float64 `json:"print_duration"`
			} `json:"print_stats"`
			SD       struct{ Progress float64 }       `json:"virtual_sdcard"`
			Webhooks struct{ State string }           `json:"webhooks"`
		}
	}
}
type moonMetadata struct {
 Nozzle json.RawMessage `json:"nozzle_diameter"`
	FilamentTotal float64  `json:"filament_total"`
	Weight        float64  `json:"filament_weight_total"`
	Type          string   `json:"filament_type"`
	Colors        []string `json:"filament_colors"`
}
type moonHistory struct {
	ID       string `json:"job_id"`
	Filename string
	Status   string
	Start    float64 `json:"start_time"`
	End      float64 `json:"end_time"`
	Duration float64 `json:"print_duration"`
	Used     float64 `json:"filament_used"`
	Metadata moonMetadata
}
type moonList struct {
	Result struct {
		Jobs  []moonHistory
		Count int
	}
}

func moonClient(d Device, key string) *prusaClient {
	if key == moonNoKey {
		key = ""
	}
	return newPrusaClient(d.IP+":"+d.Port, key)
}
func moonIdentity(c *prusaClient, d Device) (string, error) {
	var s struct {
		Result struct {
			System struct {
				CPU struct {
					Serial string `json:"serial_number"`
				} `json:"cpu_info"`
			} `json:"system_info"`
		}
	}
	// Not all printer forks expose a hardware serial. Fall back to the fixed configured endpoint.
	if c.json("/machine/system_info", &s) == nil {
		if v := strings.TrimSpace(s.Result.System.CPU.Serial); v != "" && v != "unknown" && strings.Trim(v, "0") != "" {
			return "cpu:" + v + ":" + d.Port, nil
		}
	}
	return "endpoint:" + d.IP + ":" + d.Port, nil
}
func moonReadStatus(c *prusaClient) (moonStatus, error) {
	var s moonStatus
	e := c.json("/printer/objects/query?print_stats&virtual_sdcard&webhooks", &s)
	if e == nil && s.Result.Status.Print.State == "" {
		e = fmt.Errorf("Moonraker meldet keinen Druckstatus")
	}
	return s, e
}
func moonReadHistory(c *prusaClient, since int64, offset, limit int) ([]moonHistory, error) {
	q := fmt.Sprintf("/server/history/list?limit=%d&start=%d&order=asc&since=%d", limit, offset, since)
	var r moonList
	if e := c.json(q, &r); e != nil {
		return nil, e
	}
	if r.Result.Jobs == nil {
		return nil, fmt.Errorf("Moonraker-Historie nicht verfügbar")
	}
	return r.Result.Jobs, nil
}
func pairMoon(d Device) (string, error) {
	key := strings.TrimSpace(d.Secret)
	d.Secret, d.Pin, d.FilePin = "", "", ""
	d.Port = strings.TrimSpace(d.Port)
	if d.Port == "" {
		d.Port = "7125"
	}
	port, e := strconv.Atoi(d.Port)
	if e != nil || port < 1 || port > 65535 || !local(d.IP) || strings.TrimSpace(d.Name) == "" || len(d.Name) > 90 || len(key) > 256 || strings.ContainsAny(key, "\r\n\x00") || key == moonNoKey {
		return "", fmt.Errorf("Name, private IPv4, Port und optionalen API-Schlüssel prüfen")
	}
	d.Port = strconv.Itoa(port)
	c := moonClient(d, key)
	defer c.client.CloseIdleConnections()
	st, e := moonReadStatus(c)
	if e != nil {
		return "", e
	}
	// Validate that history is accessible before saving or replacing the device.
	var rec moonList
	if e = c.json("/server/history/list?limit=1&order=desc", &rec); e != nil || rec.Result.Jobs == nil {
		return "", fmt.Errorf("Moonraker-Druckhistorie nicht verfügbar")
	}
	identity, _ := moonIdentity(c, d)
	h := sha256.Sum256([]byte("moonraker:" + identity))
	sn := fmt.Sprintf("MOON%x", h[:10])
	if d.SN != "" && d.SN != sn {
		return "", fmt.Errorf("Geräte-ID stimmt nicht überein; IP, Port und Drucker prüfen")
	}
	d.SN, d.HardwareSerial, d.Brand = sn, identity, "moonraker"
	d.HistorySince = now()
	// Include an already-running job only when the history and live status agree.
	if len(rec.Result.Jobs) > 0 {
		j := rec.Result.Jobs[0]
		if j.Status == "in_progress" && j.Filename == st.Result.Status.Print.Filename && (st.Result.Status.Print.State == "printing" || st.Result.Status.Print.State == "paused") && j.Start > 0 && j.Start < float64(now()) {
			d.HistorySince = int64(j.Start)
		}
	}
	for _, v := range rows[Device]("devices") {
		if v.SN == sn {
			if v.Brand != "moonraker" {
				return "", fmt.Errorf("Geräte-ID bereits belegt")
			}
			if v.HistorySince > 0 {
				d.HistorySince = v.HistorySince
			}
		}
	}
	if key == "" {
		key = moonNoKey
	}
	d.Secret, e = protect(key, true)
	if e != nil {
		return "", e
	}
	if e = save("devices", sn, d); e != nil {
		return "", e
	}
	start(d, key)
	return "Moonraker verbunden · Historie verfügbar · Beta", nil
}
func moonFinite(n, max float64) bool {
	return n >= 0 && n <= max && !math.IsNaN(n) && !math.IsInf(n, 0)
}
func moonJob(d Device, h moonHistory, st moonStatus, current int64) (Job, bool) {
	if h.ID == "" || len(h.ID) > 128 || h.Filename == "" || len(h.Filename) > 1024 || !moonFinite(h.Start, float64(current)+300) || int64(h.Start) < d.HistorySince || !moonFinite(h.Duration, 365*86400) {
		return Job{}, false
	}
	hash := sha256.Sum256([]byte(h.ID + ":" + strconv.FormatFloat(h.Start, 'f', 6, 64)))
	j := Job{ID: fmt.Sprintf("%013d-%x-%s", int64(h.Start), hash[:6], d.SN), SN: d.SN, Task: h.ID, Name: h.Filename, File: h.Filename, Start: int64(h.Start), Last: current, Seconds: int64(h.Duration), Note: "Moonraker · Druckerhistorie"}
	switch h.Status {
	case "completed":
		j.State = "FINISH"
		j.Progress = 100
	case "cancelled", "error", "klippy_shutdown", "klippy_disconnect":
		j.State = "FAILED"
	case "interrupted":
		j.State = "UNKNOWN"
		j.Partial = true
	case "in_progress":
		j.State = "RUNNING"
		if st.Result.Status.Print.State == "paused" && h.Filename == st.Result.Status.Print.Filename {
			j.State = "PAUSE"
		}
		// The history stores the duration only when the job ends; until then it is 0.
		if live := st.Result.Status.Print; h.Filename == live.Filename && (live.State == "printing" || live.State == "paused") && moonFinite(live.Duration, 365*86400) && int64(live.Duration) > j.Seconds {
			j.Seconds = int64(live.Duration)
		}
		if h.Filename == st.Result.Status.Print.Filename && moonFinite(st.Result.Status.SD.Progress, 1) {
			j.Progress = int(st.Result.Status.SD.Progress * 100)
		}
	default:
		return Job{}, false
	}
	if !active(j.State) {
		if h.End >= h.Start && h.End <= float64(current)+300 {
			j.Last = int64(h.End)
		} else {
			j.Last = j.Start + j.Seconds
		}
	}
	j.NozzlePlan=nozzleJSON(h.Metadata.Nozzle)
 if active(j.State) {
		g, m := h.Metadata.Weight, h.Metadata.FilamentTotal
		if moonFinite(g, 1e6) && moonFinite(m, 1e9) && (g > 0 || m > 0) {
			j.RunParts = []Material{{ID: "gesamt", Type: "Unbekannt", Grams: g, Meters: m / 1000}}
		}
	}
	if j.State == "FINISH" {
		// History's length is reported by the printer. Slicer weight is a separate estimate.
		// Never invent a weight or attribute a multicolor total to an individual tool.
		g, m := h.Metadata.Weight, h.Used
		if !moonFinite(g, 1e6) || !moonFinite(m, 1e9) {
			return j, true
		}
		if m <= 0 && moonFinite(h.Metadata.FilamentTotal, 1e9) {
			m = h.Metadata.FilamentTotal
			j.Note += " · Länge aus Slicer"
		}
		if m > 0 || g > 0 {
			t := strings.TrimSpace(h.Metadata.Type)
			if t == "" || strings.ContainsAny(t, ";,") || len(h.Metadata.Colors) > 1 || len(t) > 60 {
				t = "Unbekannt / gemischt"
			}
			p := Material{ID: "gesamt", Type: t, Grams: g, Meters: m / 1000}
			if len(h.Metadata.Colors) == 1 && len(h.Metadata.Colors[0]) == 7 && strings.HasPrefix(h.Metadata.Colors[0], "#") {
				p.Color = h.Metadata.Colors[0]
			}
			j.Parts = []Material{p}
			if g <= 0 {
				j.Note += " · Gewicht unbekannt"
			} else {
				j.Note += " · Gewicht laut Slicer"
			}
		} else {
			j.Note += " · Verbrauch unbekannt"
		}
	}
	return j, true
}
func startMoon(d Device, key string) {
	mu.Lock()
	if old := fleet[d.SN]; old != nil {
		close(old.stop)
	}
	w := &Watch{d: d, s: Status{Name: d.Name, IP: d.IP, SN: d.SN, Brand: "moonraker", Port: d.Port, Link: "Moonraker · verbinde …", Files: "Druckerhistorie"}, stop: make(chan struct{}), job: latest(d.SN)}
	fleet[d.SN] = w
	mu.Unlock()
	go w.moonLoop(key)
}
func (w *Watch) moonLoop(key string) {
	c := moonClient(w.d, key)
	defer c.client.CloseIdleConnections()
	verified := false
	// Resume from the last recorded terminal job; overlap one second for same-second starts.
	if w.d.HistorySince <= 0 {
		w.d.HistorySince = now()
	}
	cursor := w.d.HistorySince - 1
	for _, j := range rows[Job]("jobs") {
		if j.SN == w.d.SN && !active(j.State) && j.Start-1 > cursor {
			cursor = j.Start - 1
		}
	}
	nextHistory := int64(0)
	for {
		select {
		case <-w.stop:
			return
		default:
		}
		if !verified {
			id, _ := moonIdentity(c, w.d)
			if id != w.d.HardwareSerial {
				w.prusaOffline("Moonraker · Geräteidentität prüfen")
				if !w.prusaWait(15) {
					return
				}
				continue
			}
			verified = true
		}
		st, e := moonReadStatus(c)
		if e != nil {
			verified = false
			w.prusaOffline("Moonraker · offline")
			if !w.prusaWait(5) {
				return
			}
			continue
		}
		t := now()
		mu.Lock()
		if fleet[w.d.SN] != w {
			mu.Unlock()
			return
		}
		w.s.Online = true
		w.s.Link = "Moonraker · " + st.Result.Status.Print.State
		w.s.Printing = st.Result.Status.Print.State == "printing"
		if moonFinite(st.Result.Status.SD.Progress, 1) {
			w.s.Progress = int(st.Result.Status.SD.Progress * 100)
		}
		mu.Unlock()
		if t >= nextHistory {
			nextHistory = t + 15
			nextCursor := cursor
			for page := 0; page < 20; page++ {
				hist, e := moonReadHistory(c, cursor, page*40, 40)
				if e != nil {
					mu.Lock()
					if fleet[w.d.SN] == w {
						w.s.Files = "Moonraker · Historie nicht erreichbar"
					}
					mu.Unlock()
					break
				}
				mu.Lock()
				if fleet[w.d.SN] != w {
					mu.Unlock()
					return
				}
				w.s.Files = "Moonraker · Druckerhistorie"
				ok := true
				for _, h := range hist {
					j, good := moonJob(w.d, h, st, t)
					if !good {
						continue
					}
					old := readJob(j.ID)
					if old.ID != "" && !active(old.State) {
						continue
					}
					// Some firmware resets its counters before the history entry is
					// closed. Keep the time already observed for this same job.
					if old.Seconds > j.Seconds {
						j.Seconds = old.Seconds
					}
					if old.ID == "" || string(encode(old)) != string(encode(j)) {
						if save("jobs", j.ID, j) != nil {
							ok = false
							break
						}
					}
					if !active(j.State) && j.Start-1 > nextCursor {
						nextCursor = j.Start - 1
					}
					if j.Start >= w.job.Start {
						w.job = j
					}
				}
				mu.Unlock()
				if !ok {
					break
				}
				if len(hist) < 40 || page == 19 {
					cursor = nextCursor
					break
				}
			}
		}
		if !w.prusaWait(5) {
			return
		}
	}
}
