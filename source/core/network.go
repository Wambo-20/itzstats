package main

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/jlaffaye/ftp"
	bolt "go.etcd.io/bbolt"
	"net"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Status struct {
	Printing                                      bool
	Progress                                      int
	Name, IP, SN, Link, Files, Issue, Brand, Port string
	Online                                        bool
}
type Watch struct {
	d             Device
	s             Status
	stop          chan struct{}
	job           Job
	fetching      string
	attempt       int
	planAt        int64 // last search for the file of a running print
	planTries     int
	seen, flushed int64
	reported      string // letzter Druckerstatus seit dem Verbindungsaufbau
	startSeen     string // Auftrag mit beobachtetem Beginn, Fortschritt noch nicht gemeldet
	carried       string // Auftrag, der noch die 100 % des vorigen Drucks meldet
}

var mu sync.Mutex
var fleet = map[string]*Watch{}
var serial = regexp.MustCompile("^[A-Za-z0-9]{10,24}$")

func local(ip string) bool { i := net.ParseIP(ip); return i.To4() != nil && i.IsPrivate() }
func discover() []Device {
	ch := make(chan []Device, 3)
	for _, port := range []int{0, 1990, 2021} {
		go func(p int) { ch <- listen(p) }(port)
	}
	var out = []Device{}
	seen := map[string]bool{}
	tries := 3
	for i := 0; i < tries; i++ {
		for _, d := range <-ch {
			if !seen[d.SN] {
				out = append(out, d)
				seen[d.SN] = true
			}
		}
	}
	return out
}
func listen(port int) []Device {
	out := []Device{}
	var c *net.UDPConn
	var e error
	if port == 0 {
		c, e = net.ListenUDP("udp4", nil)
	} else {
		c, e = net.ListenMulticastUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: port})
	}
	if e != nil {
		return out
	}
	defer c.Close()
	req := "M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1990\r\nMAN: \"ssdp:discover\"\r\nMX: 2\r\nST: urn:bambulab-com:device:3dprinter:1\r\n\r\n"
	if port == 0 {
		for _, port := range []int{1990, 2021} {
			c.WriteToUDP([]byte(req), &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: port})
		}
	}
	c.SetReadDeadline(time.Now().Add(4 * time.Second))
	buf := make([]byte, 8192)
	seen := map[string]bool{}
	for {
		n, a, e := c.ReadFromUDP(buf)
		if e != nil {
			break
		}
		ip := a.IP.String()
		if !local(ip) || seen[ip] {
			continue
		}
		headers := map[string]string{}
		for _, line := range strings.Split(string(buf[:n]), "\n") {
			k, v, ok := strings.Cut(line, ":")
			if ok {
				headers[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
			}
		}
		sn := headers["usn"]
		if !serial.MatchString(sn) || (!strings.Contains(strings.ToLower(string(buf[:n])), "bambulab") && headers["devname.bambu.com"] == "") {
			continue
		}
		seen[ip] = true
		name := headers["devname.bambu.com"]
		if name == "" {
			name = "Bambu " + sn
		}
		out = append(out, Device{Name: name, IP: ip, SN: sn})
	}
	return out
}

// Trust the device key on initial pairing in the user's private network.
// Reject subsequent key changes before supplying credentials.
func secure(pin *string) *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: true, ClientSessionCache: tls.NewLRUClientSessionCache(4), VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) < 1 {
			return fmt.Errorf("Kein Zertifikat")
		}
		key := fmt.Sprintf("%x", sha256.Sum256(cs.PeerCertificates[0].RawSubjectPublicKeyInfo))
		if *pin == "" {
			*pin = key
		}
		if *pin != key {
			return errPinChanged
		}
		return nil
	}}
}

var ftpPort = "990"

func files(d Device, code string) (*ftp.ServerConn, string, error) {
	cfg := secure(&d.FilePin)
	// Use a single cache key for this printer across the control and passive ports.
	cfg.ServerName = d.IP
	c, e := ftp.Dial(d.IP+":"+ftpPort, ftp.DialWithTLS(cfg), ftp.DialWithDisabledEPSV(true), ftp.DialWithDialFunc(func(_, addr string) (net.Conn, error) {
		_, port, e := net.SplitHostPort(addr)
		if e != nil {
			return nil, e
		}
		conn, e := net.DialTimeout("tcp", d.IP+":"+port, 5*time.Second)
		if e != nil {
			return nil, e
		}
		conn.SetDeadline(time.Now().Add(60 * time.Second))
		return tls.Client(conn, cfg), nil
	}))
	if e == nil {
		e = c.Login("bblp", code)
		if e != nil {
			c.Quit()
		}
	}
	return c, d.FilePin, e
}
func candidates(j Job) []string {
	var out []string
	seen := map[string]bool{}
	add := func(v string) {
		if !seen[v] {
			out = append(out, v)
			seen[v] = true
		}
	}
	names := []string{j.File}
	if !strings.Contains(j.Name, "://") {
		names = append(names, storedTitleNames(j.Name)...)
	}
	for _, v := range names {
		if strings.Contains(v, "://") && !strings.HasPrefix(v, "file:///") {
			continue
		}
		if decoded, e := url.PathUnescape(v); e == nil {
			v = decoded
		}
		v = strings.TrimPrefix(v, "file:///")
		if tailPlate.ReplaceAllString(tokens(v), "") == "" {
			continue
		}
		v = strings.TrimPrefix(v, "/")
		v = strings.TrimPrefix(v, "sdcard/")
		v = strings.TrimPrefix(v, "mnt/sdcard/")
		if v == "" || strings.ContainsAny(v, "\r\n\\\x00") || leavesFolder(v) {
			continue
		}
		low := strings.ToLower(v)
		if strings.HasSuffix(low, ".3mf") {
			add("/" + v)
			add("/cache/" + path.Base(v))
			add("/" + path.Base(v))
			continue
		}
		if strings.HasPrefix(low, "metadata/") {
			continue
		}
		stem := strings.TrimSuffix(v, ".gcode")
		for _, ext := range []string{".3mf", ".gcode.3mf"} {
			add("/" + stem + ext)
			add("/cache/" + path.Base(stem) + ext)
		}
		if strings.HasSuffix(low, ".gcode") {
			add("/" + v)
			add("/cache/" + path.Base(v))
		}
	}
	return out
}
func connect(d Device, code string, cb mqtt.MessageHandler) (mqtt.Client, string, error) {
	o := mqtt.NewClientOptions().AddBroker("ssl://" + d.IP + ":8883").SetTLSConfig(secure(&d.Pin)).SetUsername("bblp").SetPassword(code).SetClientID(fmt.Sprintf("itz%x", time.Now().UnixNano())).SetConnectTimeout(7 * time.Second).SetAutoReconnect(false).SetKeepAlive(25 * time.Second)
	c := mqtt.NewClient(o)
	t := c.Connect()
	if !t.WaitTimeout(12*time.Second) || t.Error() != nil {
		c.Disconnect(0)
		return nil, "", explainConnect(t.Error())
	}
	t = c.Subscribe("device/"+d.SN+"/report", 0, cb)
	if !t.WaitTimeout(6*time.Second) || t.Error() != nil {
		c.Disconnect(0)
		return nil, "", &connectError{"Anmeldung erfolgreich, aber der Drucker gibt keinen Status frei. Prüfe die Seriennummer.", "Status nicht verfügbar"}
	}
	requestFullStatus(c, d.SN)
	requestModel(c, d.SN)
	return c, d.Pin, nil
}
func (w *Watch) record(b []byte, code string) {
	var msg struct {
		Print *Packet `json:"print"`
	}
	if json.Unmarshal(b, &msg) != nil {
		var env struct{ Print map[string]any }
		if json.Unmarshal(b, &env) != nil || env.Print == nil {
			return
		}
		for _, k := range []string{"subtask_id", "nozzle_diameter", "param", "md5"} {
			if v, ok := env.Print[k]; ok {
 if k=="nozzle_diameter" {env.Print[k]=nozzleJSON(encode(v));continue}
				if _, bad := v.(map[string]any); bad {
					delete(env.Print, k)
				} else {
					env.Print[k] = fmt.Sprint(v)
				}
			}
		}
		for _, key := range []string{"mc_percent", "mc_remaining_time"} {
			if v, ok := env.Print[key].(string); ok {
				var n int
				if _, err := fmt.Sscan(v, &n); err == nil {
					env.Print[key] = n
				} else {
					delete(env.Print, key)
				}
			}
		}
		if json.Unmarshal(encode(env.Print), &msg.Print) != nil {
			return
		}
	}
	if msg.Print == nil {
		noteBambuModel(w.d.SN, b)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if fleet[w.d.SN] != w {
		return
	}
	if !w.s.Online {
		event(w.d.Name + " · Status empfangen")
	}
	contact := now()-w.seen <= 150
	w.seen = now()
	w.s.Link = "Status empfangen"
	w.s.Online = true
	p := *msg.Print
	// Other commands use "param" as well, for example a G-code line for the light.
	if sheet(tokens(p.Plate)) == 0 {
		p.Plate = ""
	}
	j := &w.job
	// The printer was idle a moment ago: this start is observed, even if
	// P1 and A1 omit an unchanged progress of 0 from the first message.
	idle := w.reported != "" && !active(w.reported)
	observedIdle := idle
	startObserved := contact && idle && active(p.State) && (p.Progress == nil || *p.Progress <= 2)
	if p.State != "" {
		w.reported = p.State
	}
	// P1 and A1 report changed fields only. During a pause that can be nothing
	// but temperatures: contact exists, so time continues in the known state.
	if active(w.reported) && active(j.State) && p == (Packet{}) && now()-j.Last <= 150 {
		p.State = j.State
	}
	// A delta for a different task must not be merged into the preceding job.
	if active(j.State) && p.State == "" && p.Task != "" && p.Task != "0" && j.Task != "" && j.Task != "0" && p.Task != j.Task {
		return
	}
	if p.Task == "0" && j.Task != "" && j.Task != "0" {
		p.Task = ""
	}
	// A stale high-progress packet after completion can be emitted during a local reprint.
 if staleBambuCompletion(*j,p,now()) {return}
 // A changing task at the same terminal progress is not evidence of a new print.
 if sameBambuTail(*j,p) {p.Task=j.Task}
	full := p.Progress != nil && *p.Progress == 100 && (active(p.State) || p.State == "")
	if active(j.State) && w.carried == j.ID && samePacketOrDelta(*j, p) {
		if full {
			p.Progress = nil
			if p.State == "" {
				p.State = j.State
			}
		} else if p.Progress != nil {
			w.carried = ""
		}
	}
 if active(j.State) && active(p.State) && ((p.Task != "" && p.Task != "0" && j.Task != "" && j.Task != "0" && p.Task != j.Task) || (p.Progress != nil && *p.Progress+5 < j.Progress)) {
		j.State = "UNKNOWN"
		j.Partial = true
		save("jobs", j.ID, j)
		idle = idle || active(p.State)
	}
	// A new print can still report the 100 % of the one before until it really
	// starts. Taken as its own progress, the later drop would look like a second print.
	carry := full && p.Progress != nil && active(p.State) && (!active(j.State) && (idle || p.State == "PREPARE") || active(j.State) && p.State == "PREPARE" && j.Progress < 100)
	if carry {
		p.Progress = nil
		startObserved = contact && observedIdle
	}
	if now()-j.Last > 150 {
		w.startSeen = ""
	}
	before := j.State
	prevID := j.ID
	prevFile := j.File
	prevName := j.Name
	prevPlate := j.Plate
	prevTask, prevNozzle, prevMD5 := j.Task, j.Nozzle, j.MD5
	prevRemaining := j.Remaining
	if !j.step(p, w.d.SN, now()) {
		return
	}
	if carry {
		w.carried = j.ID
	}
	if j.ID != prevID {
		w.startSeen = ""
		if startObserved && p.Progress == nil {
			w.startSeen = j.ID
		} else if startObserved {
			j.Partial = false
		}
	} else if w.startSeen == j.ID && p.Progress != nil {
		// The first reported progress confirms or refutes the observed start.
		if *p.Progress <= 2 {
			j.Partial = false
		}
		w.startSeen = ""
	}
	if before == j.State && j.Last-w.flushed < 15 && j.File == prevFile && prevName == j.Name && prevPlate == j.Plate && prevTask == j.Task && prevNozzle == j.Nozzle && prevMD5 == j.MD5 && prevRemaining == j.Remaining {
		return
	}
	w.flushed = j.Last
	if e := save("jobs", j.ID, j); e != nil {
		w.s.Issue = "Speichern fehlgeschlagen"
	}

	if w.d.FilePin == "" && !validMD5(j.MD5) {
		j.Note = "Kein FTPS-Zugriff · lokaler Cache wird geprüft"
		save("jobs", j.ID, j)
		return
	}
	if len(j.Parts) > 0 || len(j.LossParts) > 0 || j.File == "" && j.Name == "Druckauftrag" {
		return
	}
	if w.fetching != j.ID || ((j.State == "FINISH" || j.State=="FAILED") && before != j.State) {
		w.attempt = 0
		w.fetching = j.ID
		w.planAt, w.planTries = now(), 0
	}
	// Without a plan the file is looked for again, rarely, so that a long print does not stay unclear.
	if active(j.State) && len(j.RunParts) == 0 && w.planTries < 3 && now()-w.planAt >= 600 {
		w.attempt = 0
		w.planAt = now()
		w.planTries++
	}
	if w.attempt != 0 {
		return
	}
	w.attempt++
	again := w.planTries > 0 && active(j.State)
	go func(d Device, x Job) {
		tries := 3
		if x.State == "FINISH" || again {
			tries = 1
		}
		for i := 0; i < tries; i++ {
			if i > 0 {
				select {
				case <-w.stop:
					return
				case <-time.After(25 * time.Second):
				}
			}
			mu.Lock()
			if w.job.ID != x.ID {
				mu.Unlock()
				return
			}
			x = w.job
			mu.Unlock()
			var run []Material
			x.planSink = &run
			parts, note, _ := extractWithCache(d, code, x)
			x.planSink = nil
			mu.Lock()
			if fleet[d.SN] != w {
				mu.Unlock()
				return
			}
			var old Job
			db.View(func(tx *bolt.Tx) error {
				if bucket := tx.Bucket([]byte("jobs")); bucket != nil {
					json.Unmarshal(bucket.Get([]byte(x.ID)), &old)
				}
				return nil
			})
			if old.ID != "" {
				if w.job.ID == old.ID {
					old = w.job
				}
				if old.Plate != x.Plate || old.File != x.File || old.Task != x.Task || old.MD5 != x.MD5 {
					mu.Unlock()
					continue
				}
				if len(old.Parts) > 0 {
					mu.Unlock()
					return
				}
				event(w.d.Name + " · " + note)
				if x.State!="FINISH" {
 if len(parts)>0&&validMD5(x.MD5)&&strings.Contains(note,"Prüfsumme"){if n:=plannedGrams(parts);n>0{old.LossPlanGrams=n}}
 if x.State=="FAILED"&&old.State=="FAILED"&&len(parts)>0{old.LossParts=parts}
 } else {old.Parts=parts;old.setFileNozzle(parts)}
 if pred:=planFromNote(note);pred>0{old.CachePlan=pred}
				if active(old.State) && len(run) > 0 {
					old.RunParts = run
				}
				old.Note = note
				save("jobs", old.ID, old)
				if w.job.ID == old.ID {
					w.job = old
					if len(parts) > 0 && x.State=="FINISH" {
						w.s.Files = "Verbrauch erfasst"
					} else {
						w.s.Files = note
					}
				}
			}
			mu.Unlock()
			if len(parts) > 0 || len(run) > 0 {
				return
			}
		}
	}(w.d, *j)
}
func start(d Device, code string) {
	if d.Brand == "creality" {
		startCreality(d)
		return
	}
	if d.Brand == "moonraker" {
		startMoon(d, code)
		return
	}
	if d.Brand == "prusa" {
		startPrusa(d, code)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if old := fleet[d.SN]; old != nil {
		close(old.stop)
	}
	w := &Watch{d: d, s: Status{Name: d.Name, SN: d.SN, IP: d.IP, Link: "Verbinde …", Files: "Kein Dateizugriff"}, stop: make(chan struct{}), job: latest(d.SN)}
	if d.FilePin != "" {
		w.s.Files = "FTPS verbunden · 3MF noch offen"
	}
	fleet[d.SN] = w
	tick := statusTick
	go func() {
		for {
			select {
			case <-w.stop:
				return
			default:
			}
			mu.Lock()
			w.reported = ""
			mu.Unlock()
			c, _, e := connect(d, code, func(_ mqtt.Client, m mqtt.Message) { w.record(m.Payload(), code) })
			if e == nil {
				mu.Lock()
				connected := now()
				fullAt := connected
				if w.seen == 0 {
					w.s.Link = "Warte auf Status"
				}
				mu.Unlock()
				for c.IsConnected() {
					select {
					case <-w.stop:
						c.Disconnect(100)
						return
					case <-time.After(tick):
					}
					mu.Lock()
					if now()-w.seen > 120 {
						w.s.Online = false
						w.s.Link = "Warte auf Status"
					}
					action := silenceAction(active(w.job.State), now()-max(w.seen, connected), now()-fullAt)
					if action != "" {
						fullAt = now()
					}
					mu.Unlock()
					if action == "reconnect" {
						break
					}
					if action == "request" {
						requestFullStatus(c, d.SN)
					}
				}
				c.Disconnect(0)
			}
			mu.Lock()
			w.s.Online = false
			if !strings.HasPrefix(w.s.Link, offlineLink(nil)) {
				event(w.d.Name + " · Statusverbindung getrennt")
			}
			w.s.Link = offlineLink(e)
			mu.Unlock()
			select {
			case <-w.stop:
				return
			case <-time.After(30 * time.Second):
			}
		}
	}()
}
