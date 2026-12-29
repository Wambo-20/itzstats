package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

// All PrusaLink requests are GET-only, restricted to the configured private IPv4.
type prusaClient struct {
	base, key string
	client    *http.Client
}

func newPrusaClient(ip, key string) *prusaClient {
	tr := &http.Transport{DialContext: (&net.Dialer{Timeout: 4 * time.Second}).DialContext, MaxIdleConnsPerHost: 2, IdleConnTimeout: 30 * time.Second}
	return &prusaClient{"http://" + ip, key, &http.Client{Transport: tr, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c *prusaClient) get(p string) (*http.Response, error) {return c.getAccept(p,"")}
func (c *prusaClient) getAccept(p,accept string) (*http.Response, error) {
	u, e := url.ParseRequestURI(p)
	if e != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.ContainsAny(u.Path, "\\\r\n\x00") || (path.Clean(u.Path) != u.Path && !(accept == "application/json" && prusaUSBDirectory(u.Path))) {
		return nil, fmt.Errorf("Ungültiger PrusaLink-Pfad")
	}
	r, e := http.NewRequest(http.MethodGet, c.base+p, nil)
	if e != nil {
		return nil, e
	}
	if accept!="" {r.Header.Set("Accept",accept)}
 if c.key != "" {
		r.Header.Set("X-Api-Key", c.key)
	}
	return c.client.Do(r)
}
func (c *prusaClient) json(p string, v any) error {
	r, e := c.getAccept(p,"application/json")
	if e != nil {
		return fmt.Errorf("PrusaLink nicht erreichbar")
	}
	defer r.Body.Close()
	if r.StatusCode == 204 {
		return io.EOF
	}
	if r.StatusCode != 200 {
		return fmt.Errorf("PrusaLink HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, (1<<20)+1))
	if e != nil || len(b) > 1<<20 || json.Unmarshal(b, v) != nil {
		return fmt.Errorf("PrusaLink Antwort ungültig")
	}
	return nil
}

type prusaInfo struct {
	Serial string  `json:"serial"`
	Nozzle json.RawMessage `json:"nozzle_diameter"`
}
type prusaJob struct {
	ID            *int64   `json:"id"`
	Progress      *float64 `json:"progress"`
	TimeRemaining *int     `json:"time_remaining"`
	TimePrinting  *int     `json:"time_printing"`
	State         string   `json:"state"`
	File          struct {
		Name, Path  string
		DisplayName string `json:"display_name"`
		Refs        struct{ Download string }
	}
}
type prusaStatus struct {
	Printer struct{ State string }
	Job     *prusaJob
}

func prusaIdentity(serial string) string {
	h := sha256.Sum256([]byte("prusa:" + serial))
	return fmt.Sprintf("PRUSA%x", h[:10])[:24]
}
func pairPrusa(d Device) (string, error) {
	key := d.Secret
	d.Secret = ""
	d.Pin = ""
	d.FilePin = ""
	if !local(d.IP) || strings.TrimSpace(d.Name) == "" || len(d.Name) > 90 || len(key) < 4 || len(key) > 128 || strings.ContainsAny(key, "\r\n\x00") {
		return "", fmt.Errorf("Name, private IPv4 und PrusaLink-Schlüssel prüfen")
	}
	c := newPrusaClient(d.IP, key)
	defer c.client.CloseIdleConnections()
	var info prusaInfo
	if e := c.json("/api/v1/info", &info); e != nil {
		return "", e
	}
	info.Serial = strings.TrimSpace(info.Serial)
	if info.Serial == "" || len(info.Serial) > 128 {
		return "", fmt.Errorf("PrusaLink meldet keine gültige Seriennummer")
	}
	sn := prusaIdentity(info.Serial)
	if d.SN != "" && d.SN != sn {
		return "", fmt.Errorf("Seriennummer stimmt nicht mit dem bestehenden Drucker überein")
	}
	d.SN = sn
	d.HardwareSerial = info.Serial
	d.Brand = "prusa"
	var st prusaStatus
	if e := c.json("/api/v1/status", &st); e != nil {
		return "", e
	}
	if st.Printer.State == "" {
		return "", fmt.Errorf("Kein Druckerstatus")
	}
	for _, v := range rows[Device]("devices") {
		if v.SN == sn && v.Brand != "prusa" {
			return "", fmt.Errorf("Geräte-ID bereits belegt")
		}
	}
	var e error
	d.Secret, e = protect(key, true)
	if e != nil {
		return "", e
	}
	if e = save("devices", d.SN, d); e != nil {
		return "", e
	}
	start(d, key)
	return "PrusaLink verbunden · " + info.Serial + " · Beta", nil
}
func prusaState(s string) string {
	switch strings.ToUpper(s) {
	case "PRINTING":
		return "RUNNING"
	case "PAUSED", "ATTENTION":
		return "PAUSE"
	case "FINISHED":
		return "FINISH"
	case "STOPPED":
		return "FAILED"
	default:
		return "UNKNOWN"
	}
}
func prusaPacket(st prusaStatus) (Packet, bool) {
	p := Packet{State: prusaState(st.Printer.State)}
	if st.Job != nil && st.Job.ID != nil && *st.Job.ID >= 0 {
		p.Task = strconv.FormatInt(*st.Job.ID, 10)
	}
	if st.Job != nil && st.Job.Progress != nil {
		v := *st.Job.Progress
		if v >= 0 && v <= 100 {
			n := int(v)
			p.Progress = &n
		}
	}
	if st.Job != nil && st.Job.TimeRemaining != nil && *st.Job.TimeRemaining >= 0 && *st.Job.TimeRemaining < 1209600 {
		n := (*st.Job.TimeRemaining + 59) / 60
		p.Remaining = &n
	}
	if active(p.State) && p.Task == "" {
		return p, false
	}
	return p, true
}
func startPrusa(d Device, key string) {
	mu.Lock()
	if old := fleet[d.SN]; old != nil {
		close(old.stop)
	}
	w := &Watch{d: d, s: Status{Name: d.Name, IP: d.IP, SN: d.SN, Brand: "prusa", Link: "PrusaLink · verbinde …", Files: "Materialdaten aus G-Code (Beta)"}, stop: make(chan struct{}), job: latest(d.SN)}
	fleet[d.SN] = w
	mu.Unlock()
	go w.prusaLoop(key)
}
func (w *Watch) prusaLoop(key string) {
	c := newPrusaClient(w.d.IP, key)
	defer c.client.CloseIdleConnections()
	verified := false
 var nozzle string
 var nozzleTask string
	lastSeen := int64(0)
	nextFile := int64(0)
	var finishedRetryID string
	var nextFinishedRetry int64
	for {
		select {
		case <-w.stop:
			return
		default:
		}
		if !verified {
			var i prusaInfo
			e := c.json("/api/v1/info", &i)
			if e != nil || strings.TrimSpace(i.Serial) != w.d.HardwareSerial {
				w.prusaOffline("PrusaLink · Identität oder Verbindung prüfen")
				if !w.prusaWait(10) {
					return
				}
				continue
			}
			verified = true
		}
		var st prusaStatus
		if e := c.json("/api/v1/status", &st); e != nil || st.Printer.State == "" {
			verified = false
			lastSeen = 0
			w.prusaOffline("PrusaLink · offline")
			if !w.prusaWait(5) {
				return
			}
			continue
		}
		p, valid := prusaPacket(st)
  if active(p.State)&&p.Task!="" {
   if p.Task!=nozzleTask {nozzleTask=p.Task;nozzle="";var info prusaInfo;if c.json("/api/v1/info",&info)==nil&&strings.TrimSpace(info.Serial)==w.d.HardwareSerial{nozzle=nozzleJSON(info.Nozzle)}}
   p.Nozzle=nozzle
  }else{nozzleTask="";nozzle=""}
  t := now()
		mu.Lock()
		if fleet[w.d.SN] != w {
			mu.Unlock()
			return
		}
		w.s.Online = true
		w.s.Link = "PrusaLink · " + st.Printer.State
		w.s.Printing = p.State == "RUNNING"
		if p.Progress != nil {
			w.s.Progress = *p.Progress
		}
		j := &w.job
		// Never label an unobserved, terminal job as completed. After gaps or a changed job ID, keep the old job unknown.
		gap := lastSeen == 0 || t-lastSeen > 15
		wasActive := active(j.State)
		// BUSY during the same job is a short interruption, not its end.
		if wasActive && strings.EqualFold(st.Printer.State, "BUSY") && p.Task != "" && p.Task == j.Task && t-j.Last <= gapLimit {
			lastSeen = t
			mu.Unlock()
			if !w.prusaWait(3) {
				return
			}
			continue
		}
		if wasActive && ((p.Task != "" && p.Task != j.Task) || p.State == "UNKNOWN" || (!active(p.State) && gap && !((p.State == "FINISH" || p.State == "FAILED") && p.Task != "" && p.Task == j.Task)) || (gap && p.Progress != nil && *p.Progress+5 < j.Progress)) {
			j.State = "UNKNOWN"
			j.Partial = true
			j.Note = "PrusaLink · Ende nicht eindeutig beobachtet"
			_ = save("jobs", j.ID, j)
		}
		if valid && (active(p.State) || active(j.State)) {
			oldID := j.ID
			if j.step(p, w.d.SN, t) {
				if oldID != j.ID {
					j.Note = "PrusaLink · Materialdaten noch offen"
					nextFile = 0
					if st.Job != nil && st.Job.TimePrinting != nil && *st.Job.TimePrinting > 15 {
						j.Partial = true
					}
				}
				// step already measures gaps within a continuing print.
				if gap && oldID != j.ID {
					j.Partial = true
				}
				if p.State == "FINISH" {
					j.Progress = 100
				}
				_ = save("jobs", j.ID, j)
			}
		}
		current := *j
		shouldFetch := valid && current.Task != "" && p.Task == current.Task && active(current.State) && (current.File == "" || len(current.Parts) == 0) && t >= nextFile
		if shouldFetch {
			nextFile = t + 45
		}
		// After successful completion, retry independently of the active-job
		// timer and terminal status job ID (which may be absent).
		if finishedRetryID != current.ID {
			finishedRetryID, nextFinishedRetry = current.ID, 0
		}
		recoverFinished := prusaFinishedRetryDue(current, w.fetching, t, nextFinishedRetry)
		if recoverFinished {
			w.fetching = current.ID
			nextFinishedRetry = t + 45
		}
		lastSeen = t
		mu.Unlock()
		if recoverFinished { go w.prusaFinishedMaterial(key, current) }
		if shouldFetch {
			var detail prusaJob
			if c.json("/api/v1/job", &detail) == nil && detail.ID != nil && strconv.FormatInt(*detail.ID, 10) == current.Task {
				name := detail.File.DisplayName
				if name == "" {
					name = detail.File.Name
				}
				file := prusaJobLocation(detail)
				mu.Lock()
				if fleet[w.d.SN] == w && w.job.ID == current.ID && w.job.Task == current.Task && (w.job.File == "" || file == w.job.File || (len(w.job.Parts) == 0 && file != "" && (w.job.File == detail.File.Path || w.job.File == detail.File.Name))) {
					if name != "" {
						w.job.Name = name
					}
					if file != "" {
						w.job.File = file
					}
					_ = save("jobs", w.job.ID, w.job)
					if len(w.job.Parts) == 0 && w.fetching != w.job.ID {
						w.fetching = w.job.ID
						go w.prusaMaterial(key, current.ID, current.Task, detail)
					}
				}
				mu.Unlock()
			}
		}
		if !w.prusaWait(3) {
			return
		}
	}
}
func (w *Watch) prusaWait(seconds int) bool {
	select {
	case <-w.stop:
		return false
	case <-time.After(time.Duration(seconds) * time.Second):
		return true
	}
}
func (w *Watch) prusaOffline(msg string) {
	mu.Lock()
	defer mu.Unlock()
	if fleet[w.d.SN] == w {
		w.s.Online = false
		w.s.Printing = false
		w.s.Link = msg
	}
}
func (w *Watch) prusaMaterial(key, id, task string, detail prusaJob) {
	c := newPrusaClient(w.d.IP, key)
	defer c.client.CloseIdleConnections()
	c.client.Timeout = 45 * time.Second
	parts, note := prusaReadMaterial(c, detail)
	c.client.Timeout = 12 * time.Second
	// Re-check the job identity after downloading; never attach material from a different print.
	var verify prusaJob
	if len(parts)>0 && (c.json("/api/v1/job", &verify) != nil || !prusaSameJobFile(detail,verify,task)) {
		parts = nil
		note = "PrusaLink · Dateizuordnung nicht bestätigt"
	}
	mu.Lock()
	defer mu.Unlock()
	if fleet[w.d.SN] != w {
		return
	}
	if w.fetching == id {
		w.fetching = ""
	}
	if w.job.ID != id || w.job.Task != task || len(w.job.Parts) > 0 {
		return
	}
	w.job.Parts = parts
 w.job.LossPlanGrams=plannedGrams(parts)
 w.job.setFileNozzle(parts)
	w.job.Note = note
 if pred:=planFromNote(note);pred>0 {w.job.CachePlan=pred}
	w.s.Files = note
	_ = save("jobs", id, w.job)
}
// Only recently completed, observed jobs without consumption are retried.
func prusaFinishedRetryDue(j Job, fetching string, now, next int64) bool {
	return j.ID!="" && j.Task!="" && j.State=="FINISH" && len(j.Parts)==0 &&
		j.Last>0 && now>=j.Last && now-j.Last<=15*60 && now>=next && fetching!=j.ID
}
func (w *Watch) prusaFinishedMaterial(key string,j Job) {
	c:=newPrusaClient(w.d.IP,key)
	defer c.client.CloseIdleConnections()
	c.client.Timeout=45*time.Second
	var info prusaInfo
	var parts []Material
	note:="PrusaLink · Druckeridentität nicht bestätigt"
	if c.json("/api/v1/info",&info)==nil&&strings.TrimSpace(info.Serial)==w.d.HardwareSerial {
		parts,note=prusaReadFinished(c,j)
	}
	mu.Lock()
	defer mu.Unlock()
	if fleet[w.d.SN]!=w{return}
	if w.fetching==j.ID{w.fetching=""}
	saved:=readJob(j.ID)
	if saved.ID!=j.ID||saved.SN!=j.SN||saved.Task!=j.Task||saved.State!="FINISH"||saved.File!=j.File||len(saved.Parts)!=0{return}
	saved.Note=note
	if len(parts)>0 {
		saved.Parts=parts
		saved.setFileNozzle(parts)
		if pred:=planFromNote(note);pred>0{saved.CachePlan=pred}
	}
	if save("jobs",saved.ID,saved)==nil&&w.job.ID==saved.ID {w.job=saved;w.s.Files=note}
}
func prusaReadMaterialRaw(c *prusaClient, j prusaJob) ([]Material, string) {
	ref := j.File.Refs.Download
	if ref == "" {
		return nil, "PrusaLink · kein Dateilink"
	}
	u, e := url.ParseRequestURI(ref)
	if e != nil || u.IsAbs() || u.Host != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, "PrusaLink · ungültiger Dateilink"
	}
	if !strings.HasPrefix(u.Path, "/usb/") && !strings.HasPrefix(u.Path, "/api/files/") && !strings.HasPrefix(u.Path, "/api/v1/files/") {
		return nil, "PrusaLink · Dateipfad nicht unterstützt"
	}
	// PrusaLink can expose FAT 8.3 short names (e.g. MODEL~1.BGC) and a separate long display name.
	binaryCode, textCode := false, false
	for _, name := range []string{u.Path, j.File.Name, j.File.DisplayName} {
		switch path.Ext(strings.TrimSuffix(strings.ToLower(name), "/raw")) {
		case ".bgcode", ".bgc":
			binaryCode = true
		case ".gcode", ".gco", ".g":
			textCode = true
		}
	}
	if !binaryCode && !textCode {
		return nil, "PrusaLink · kein unterstützter G-Code"
	}
	r, e := c.get(ref)
	if e != nil {
		return nil, "PrusaLink · Datei nicht erreichbar"
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Sprintf("PrusaLink · Datei HTTP %d", r.StatusCode)
	}
	const capBytes = 64 << 20
	lr := &io.LimitedReader{R: r.Body, N: capBytes + 1}
	buffer := bufio.NewReader(lr)
	magic, _ := buffer.Peek(4)
	if binaryCode || string(magic) == "GCDE" {
		parts, err := parsePrusaBGCode(buffer)
		if err != nil || len(parts) == 0 || lr.N == 0 {
			return nil, "PrusaLink · BGCODE: keine sicheren Verbrauchsdaten"
		}
		return parts, withPlan("PrusaLink · BGCODE Plandaten",prusaPlan(parts))
	}
	if r.ContentLength > capBytes {
		return nil, "PrusaLink · Datei größer als 64 MiB"
	}
	parts, e := parsePrusaGcode(buffer)
	if e != nil || lr.N == 0 || len(parts) == 0 {
		return nil, "PrusaLink · keine sicheren Verbrauchsdaten"
	}
	return parts, withPlan("PrusaLink · G-Code Plandaten",prusaPlan(parts))
}
func prusaNums(v string) []float64 {
	fields := strings.Split(v, ",")
	if len(fields) > 32 {
		return nil
	}
	out := make([]float64, 0, len(fields))
	for _, s := range fields {
		n, e := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if e != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) || n > 1e9 {
			return nil
		}
		out = append(out, n)
	}
	return out
}
func parsePrusaGcode(r io.Reader) ([]Material, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 256<<10)
	var mm, g []float64
	var types, colors []string
 var profiles,vendors string
 var nozzle string
 var plan string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, ";") {
			continue
		}
		k, v, ok := strings.Cut(strings.TrimPrefix(line, ";"), "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		switch k {
		case "filament used [mm]":
			mm = prusaNums(v)
		case "filament used [g]":
			g = prusaNums(v)
		case "estimated printing time (normal mode)", "estimated printing time":
 plan=v
 case "nozzle_diameter":
 nozzle=nozzleSizes(v)
 case "filament_settings_id":
 profiles=v
 case "filament_vendor":
 vendors=v
 case "filament_type":
			types = profileList(v)
		case "filament_colour", "filament_color":
			colors = profileList(v)
		}
	}
	if e := scanner.Err(); e != nil {
		return nil, e
	}
	parts,e:=prusaMaterials(mm,g,types,colors);return prusaTagPlan(tagFilament(tagNozzle(parts,nozzle),filamentMetadata{Profiles:profileList(profiles),Vendors:profileList(vendors)}),plan),e
}
func prusaMaterials(mm, g []float64, types, colors []string) ([]Material, error) {
	if len(mm) == 0 || len(mm) != len(g) {
		return nil, fmt.Errorf("Keine zusammenpassenden Filamentwerte")
	}
	parts := []Material{}
	for i := range mm {
		if mm[i] == 0 && g[i] == 0 {
			continue
		}
		if mm[i] <= 0 || g[i] <= 0 || mm[i]/1000 > 1e6 || g[i] > 1e6 {
			return nil, fmt.Errorf("Ungültige Filamentwerte")
		}
		p := Material{ID: strconv.Itoa(i + 1), Grams: g[i], Meters: mm[i] / 1000, Type: "Unbekannt"}
		if i < len(types) {
			v := strings.Trim(strings.TrimSpace(types[i]), "\"")
			if len(v) <= 60 && strings.TrimSpace(v) != "" {
				p.Type = v
			}
		}
		if i < len(colors) {
			v := strings.Trim(strings.TrimSpace(colors[i]), "\"")
			if len(v) == 7 && strings.HasPrefix(v, "#") {
				if _, err := strconv.ParseUint(v[1:], 16, 24); err == nil {
					p.Color = v
				}
			}
		}
		parts = append(parts, p)
	}
	if len(parts)==0 {return zeroMaterial(),nil}
 return parts, nil
}
