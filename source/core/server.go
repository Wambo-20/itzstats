package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	bolt "go.etcd.io/bbolt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

//go:embed index.html
var page string

//go:embed spool.jpg
var art []byte

//go:embed buddy.png
var buddyArt []byte
var root string
var pairMu sync.Mutex
var storageKey []byte

func pair(d Device) (string, error) {
	if d.Brand == "moonraker" {
		return pairMoon(d)
	}
	if d.Brand == "prusa" {
		return pairPrusa(d)
	}
	if d.Brand != "" && d.Brand != "bambu" {
		return "", fmt.Errorf("Unbekannter Hersteller")
	}
	d.Brand = ""
	code := d.Secret
	d.Secret = ""
	d.Pin = ""
	d.FilePin = ""
	if !local(d.IP) || !serial.MatchString(d.SN) || len(code) != 8 || len(d.Name) > 90 || strings.TrimSpace(d.Name) == "" || strings.ContainsAny(code, "\r\n\x00") {
		return "", fmt.Errorf("Bitte Name, private IPv4, Seriennummer und achtstelligen Code prüfen.")
	}
	for _, v := range rows[Device]("devices") {
		if v.SN == d.SN {
			d.Pin = v.Pin
			d.FilePin = v.FilePin
		}
	}
	got := make(chan bool, 1)
	c, pin, e := connect(d, code, func(_ mqtt.Client, m mqtt.Message) {
		if strings.Contains(string(m.Payload()), "\"print\"") {
			select {
			case got <- true:
			default:
			}
		}
	})
	if e != nil {
		return "", e
	}
	select {
	case <-got:
	case <-time.After(14 * time.Second):
		c.Disconnect(0)
		return "", fmt.Errorf("Anmeldung erfolgreich, aber keine Druckdaten. Seriennummer prüfen und erneut versuchen.")
	}
	c.Disconnect(100)
	d.Pin = pin
	msg := "Status verfügbar. Dateizugriff fehlt. Verbrauch bleibt unbekannt."
	f, fp, e := files(d, code)
	if e == nil {
		f.Quit()
		d.FilePin = fp
		msg = "Status und Dateizugriff verfügbar. Verbrauch wird beim nächsten Druck geprüft."
	}
	d.Secret, e = protect(code, true)
	if e != nil {
		return "", e
	}
	if e = save("devices", d.SN, d); e != nil {
		return "", e
	}
	start(d, code)
	return msg, nil
}
func exportCSV(f io.Writer) error {
	io.WriteString(f, "\ufeff")
	c := csv.NewWriter(f)
	c.Comma = ';'
	c.Write([]string{"Beginn", "Seriennummer", "Auftrag", "Status", "Sekunden beobachtet", "Lücke", "Düse", "Plan g", "Plan m", "Materialien", "Düse laut Slicer", "Düsenabweichung", "Persönliche Kennzeichnung", "Sekunden ergänzt"})
	for _, j := range withPersonalMarks(checkedJobs(rows[Job]("jobs"), time.Now())) {
  j.Nozzle=nozzleSizes(j.Nozzle);j.setFileNozzle(j.Parts)
		var g, m float64
		var list []string
		for _, p := range j.Parts {
			g += p.Grams
			m += p.Meters
			list = append(list, materialDescription(p))
		}
		num := func(v float64) string {
			if v == 0 {
				return ""
			}
			return strings.ReplaceAll(fmt.Sprintf("%.3f", v), ".", ",")
		}
		line := []string{time.Unix(j.Start, 0).Format("02.01.2006 15:04:05"), j.SN, j.Name, j.State, fmt.Sprint(j.Seconds), fmt.Sprint(j.Partial), j.Nozzle, num(g), num(m), strings.Join(list, ", "), j.NozzlePlan, fmt.Sprint(j.NozzleConflict), j.PersonalLabel, fmt.Sprint(j.SupplementSeconds)}
		for i, s := range line {
			if strings.ContainsAny(first(s), "=+-@") {
				line[i] = "'" + s
			}
		}
		c.Write(line)
	}
	c.Flush()
	return c.Error()
}
func first(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return s[:1]
}
func request(op string, d Device) (_ any, requestErr error) {
	switch op {
 case "onlineStatus","onlineEnable","onlineDisable","onlineProfiles":
 return onlineRequest(op,d)

 case "personalMark":
 return setPersonalPrintMark(d.Name,d.Secret)
	case "platformUpdate":
 return platformUpdate("ha",serverVersion)
 case "uiSettings":
		return readUISettings(root)
	case "uiSettingsSave":
		return writeUISettings(root, d.Secret)
	case "maintenanceState", "maintenanceSelect", "maintenanceDone":
		return maintenanceRequest(op, d)
	case "storyName":
		return storyNameAt(root)
	case "storyNameSave":
		return storeStoryName(root, d.Name)
	case "storyQuotes":
		return storyQuotes(), nil
	case "syncCode":
		if syncService == nil {
			return nil, fmt.Errorf("Windows-Verbindung nicht verfügbar")
		}
		return syncService.pairCode(), nil
	case "syncAdminState":
        if syncService==nil{return nil,fmt.Errorf("Windows-Verbindung nicht verfügbar")}
        return syncService.adminEnabled(),nil
    case "syncAdminCreate","syncAdminRevoke":
        if syncService==nil{return nil,fmt.Errorf("Windows-Verbindung nicht verfügbar")}
        return syncService.setAdmin(root,op=="syncAdminCreate")
    case "syncRotate":
		if syncService == nil {
			return nil, fmt.Errorf("Windows-Verbindung nicht verfügbar")
		}
		if e := syncService.rotate(root); e != nil {
			return nil, e
		}
		return syncService.pairCode(), nil
	case "retry":
		j := readJob(d.Name)
		if j.ID!=""&&j.State=="FINISH"{defer func(){recordFileCheck(j.ID,requestErr)}()}
        if len(j.Parts)>0 && profileMissing(j) {return true,retryFilamentProfile(j)}
		if j.ID == "" || j.State != "FINISH" || len(j.Parts) > 0 {
			return nil, fmt.Errorf("Auftrag nicht verfügbar")
		}
		if strings.HasPrefix(j.SN, "PRUSA") {return true,retryPrusaJob(j)}
		if strings.HasPrefix(j.SN, "MOON") {
			return nil, fmt.Errorf("Materialdaten für diesen Drucker werden über seine API erfasst.")
		}
		if a, n := cached(j); len(a) > 0 {
			return true, amend(j.ID, a, n, false)
		}
		mu.Lock()
		w := fleet[j.SN]
		var device Device
		if w != nil {
			device = w.d
		}
		mu.Unlock()
		if w == nil {
			return nil, fmt.Errorf("Drucker nicht eingerichtet")
		}
		code, err := protect(device.Secret, false)
		if err != nil {
			return nil, err
		}
		if device.Brand == "moonraker" {
			return nil, fmt.Errorf("Moonraker-Verbrauchsdaten kommen aus der Druckerhistorie.")
		}
		if device.Brand == "prusa" {
			return nil, fmt.Errorf("Prusa-Dateiprüfung nur während des beobachteten Auftrags (Beta).")
		}
		parts, note, _ := extractWithCache(device, code, j)
		if len(parts) == 0 {
			return nil, fmt.Errorf("%s", note)
		}
		return true, amend(j.ID, parts, note, false)
	case "notificationLog":
		return notificationLog(), nil
	case "buddyTest":
		msg := buddyTestText(d.Name)
		if err := sendHA(Notification{Title: "Buddy · Testbenachrichtigung", Text: msg}); err != nil {
			msg += " (Handy-Webhook fehlgeschlagen; siehe Protokoll.)"
		}
		return msg, nil
	case "reminderPrefs":
		return prefs(), nil
	case "reminderSave":
		first, e := strconv.Atoi(d.IP)
		if e != nil {
			return nil, e
		}
		second, e := strconv.Atoi(d.Pin)
		if e != nil {
			return nil, e
		}
		if first < 0 || second > 23 || first >= second {
			return nil, fmt.Errorf("Bitte zwei aufsteigende Uhrzeiten auswählen.")
		}
		return true, save("reminderPrefs", "prefs", ReminderPrefs{d.Name == "on", first, second, validTone(d.Secret)})
	case "pinArt":
		return pinImage(d.Name)
	case "coreSnapshot":
        return localCoreSnapshot(), nil
	case "achievements":
		return collections(withPersonalMarks(rows[Job]("jobs")), time.Now()), nil
	case "status":
		mu.Lock()
		defer mu.Unlock()
		ss := []Status{}
		for _, w := range fleet {
			s := w.s
			if s.Online && w.d.Brand != "moonraker" && active(w.job.State) {
				s.Printing = w.job.State == "RUNNING"
				s.Progress = w.job.Progress
			}
			ss = append(ss, s)
		}
		jobs := rows[Job]("jobs")
		now := time.Now()
 jobs=withPersonalMarks(checkedJobs(jobs,now))
		cur, best := series(jobs, now)
		return map[string]any{"devices": ss, "jobs": jobs, "version":serverVersion, "platform":"Home Assistant", "cur": cur, "best": best, "seriesStatus": streakStatus(cur, jobs, now)}, nil
	case "scan":
		return discover(), nil
	case "scanSubnet":
		return scanSubnet(d.IP)
	case "pair":
		pairMu.Lock()
		defer pairMu.Unlock()
		return pair(d)
	case "remove":
		pairMu.Lock()
		defer pairMu.Unlock()
		mu.Lock()
		defer mu.Unlock()
		if w := fleet[d.SN]; w != nil {
			close(w.stop)
			delete(fleet, d.SN)
		}
		return true, save("devices", d.SN, nil)
	}
	return nil, fmt.Errorf("Unbekannte Aktion")
}

// A per-installation key is kept in the same private data directory as the DB.
// This protects the credential values in a database copy alone, not against a NAS administrator.
func loadKey(dir string) ([]byte, error) {
	p := filepath.Join(dir, "access.key")
	b, e := os.ReadFile(p)
	if e == nil {
		if len(b) != 32 {
			return nil, fmt.Errorf("Ungültiger lokaler Schlüssel")
		}
		return b, nil
	}
	if !os.IsNotExist(e) {
		return nil, e
	}
	b = make([]byte, 32)
	if _, e = rand.Read(b); e != nil {
		return nil, e
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return nil, e
	}
	return b, nil
}
func protect(s string, encrypt bool) (string, error) {
	block, e := aes.NewCipher(storageKey)
	if e != nil {
		return "", e
	}
	a, e := cipher.NewGCM(block)
	if e != nil {
		return "", e
	}
	if encrypt {
		n := make([]byte, a.NonceSize())
		if _, e = rand.Read(n); e != nil {
			return "", e
		}
		return "nas1:" + base64.StdEncoding.EncodeToString(a.Seal(n, n, []byte(s), nil)), nil
	}
	if !strings.HasPrefix(s, "nas1:") {
		return "", fmt.Errorf("Zugangscode erneut eingeben")
	}
	b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, "nas1:"))
	if e != nil || len(b) < a.NonceSize() {
		return "", fmt.Errorf("Zugangscode ungültig")
	}
	p, e := a.Open(nil, b[:a.NonceSize()], b[a.NonceSize():], nil)
	return string(p), e
}
func monitorServer(stop <-chan struct{}) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	run := func() {
		pairMu.Lock()
		defer pairMu.Unlock()
		jobs := rows[Job]("jobs")
		p := prefs()
		s := NotificationState{}
		initial := true
		for _, v := range rows[NotificationState]("notificationState") {
			s = v
			initial = false
			break
		}
		now := time.Now()
		fresh := s.advance(withPersonalMarks(jobs), now, p, initial)
		fresh = append(fresh, maintenanceReminders(&s, jobs, now)...)
		if e := save("notificationState", "state", s); e != nil {
			log.Print("Meldungen konnten nicht gespeichert werden")
			return
		}
		if len(fresh) > 0 {
			n := fresh[len(fresh)-1]
			if len(fresh) > 1 {
				n.Title = fmt.Sprintf("%s (+%d Meldungen)", n.Title, len(fresh)-1)
			}
			if e := sendHA(n); e != nil {
				log.Print("HA-Buddy: Webhook nicht erreichbar")
			}
		}
	}
	run()
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
			run()
		}
	}
}

type rpcData struct {
	Op   string
	Data Device
}
type rpcReply struct {
	Value any    `json:"value"`
	Error string `json:"error,omitempty"`
}

func handler(token string) http.Handler {
	content := strings.NewReplacer("ARTDATA", base64.StdEncoding.EncodeToString(art), "BUDDYDATA", base64.StdEncoding.EncodeToString(buddyArt), "SESSIONKEY", token).Replace(page)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, e := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if e != nil || ip == nil || !ip.Equal(net.ParseIP("172.30.32.2")) {
			http.Error(w, "Nur über Home Assistant Ingress verfügbar", 403)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'self'; frame-ancestors 'self'; form-action 'self'; base-uri 'none'")
		switch {
		case r.URL.Path == "/" && r.Method == "GET":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, content)
		case r.URL.Path == "/api" && r.Method == "POST":
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-ItzStats-Token")), []byte(token)) != 1 {
				http.Error(w, "Ungültige Sitzung. Seite neu laden.", 403)
				return
			}
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				http.Error(w, "JSON erforderlich", 415)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			var msg rpcData
			if e := json.NewDecoder(r.Body).Decode(&msg); e != nil {
				http.Error(w, "Ungültige Anfrage", 400)
				return
			}
			value, e := request(msg.Op, msg.Data)
			reply := rpcReply{Value: value}
			if e != nil {
				reply.Error = e.Error()
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			json.NewEncoder(w).Encode(reply)
		case r.URL.Path == "/export.csv" && r.Method == "GET":
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="itzStats-Drucke.csv"`)
			if e := exportCSV(w); e != nil {
				log.Print("CSV-Export fehlgeschlagen")
			}
		case r.URL.Path == "/transfer-export" && r.Method == "POST":
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-ItzStats-Token")), []byte(token)) != 1 {
				http.Error(w, "Ungültige Sitzung", 403)
				return
			}
			data, key, e := exportTransfer()
			if e != nil {
				http.Error(w, e.Error(), 409)
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment; filename=itzStats-Sicherung.itztransfer")
			w.Header().Set("X-Transfer-Key", key)
			w.Write(data)
		case r.URL.Path == "/migrate" && r.Method == "POST":
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-ItzStats-Token")), []byte(token)) != 1 {
				http.Error(w, "Ungültige Sitzung", 403)
				return
			}
			data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, transferLimit))
			if e != nil {
				http.Error(w, "Transferdatei nicht lesbar oder zu groß", 400)
				return
			}
			t, e := decryptTransfer(data, r.Header.Get("X-Transfer-Key"))
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			mode := r.Header.Get("X-Transfer-Mode")
			if mode != "preview" && mode != "apply" {
				http.Error(w, "Ungültiger Importmodus", 400)
				return
			}
			s, e := migrate(t, mode == "preview", r.Header.Get("X-Transfer-Replace") == "yes")
			if e != nil {
				http.Error(w, e.Error(), 409)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			json.NewEncoder(w).Encode(s)
		case r.URL.Path == "/transfer/import" && r.Method == "POST":
 if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-ItzStats-Token")),[]byte(token))!=1{http.Error(w,"Ungültige Sitzung",403);return}
 if !validTransferFilename(r.Header.Get("X-Transfer-Name")){http.Error(w,"Bitte eine Transferdatei (.json) wählen",400);return}
 now:=time.Now()
 v,e:=readStatisticsTransfer(http.MaxBytesReader(w,r.Body,statisticsTransferLimit),now);if e!=nil{http.Error(w,e.Error(),400);return}
 result,e:=importStatisticsTransfer(v,now);if e!=nil{http.Error(w,"Import konnte nicht gespeichert werden",500);return}
 w.Header().Set("Content-Type","application/json; charset=utf-8");json.NewEncoder(w).Encode(result)
 case r.URL.Path == "/import" && r.Method == "POST":
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-ItzStats-Token")), []byte(token)) != 1 {
				http.Error(w, "Ungültige Sitzung", 403)
				return
			}
			name, decodeErr := url.PathUnescape(r.Header.Get("X-File-Name"))
			if decodeErr != nil {
				http.Error(w, "Ungültiger Dateiname", 400)
				return
			}
			if len(name) > 1024 {
				http.Error(w, "Dateiname zu lang", 400)
				return
			}
			// Filename is used only as matching metadata, not as a filesystem path.
			name = strings.TrimSpace(name)
			if !strings.HasSuffix(strings.ToLower(name), ".3mf") || strings.ContainsAny(name, "/\\\r\n\x00") {
				http.Error(w, "Bitte eine 3MF-Datei wählen", 400)
				return
			}
			data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 96<<20))
			if e != nil {
				http.Error(w, "Datei zu groß oder nicht lesbar (max. 96 MiB)", 400)
				return
			}
			c, e := cacheEntry(data, name, time.Now().Unix())
			if e != nil {
				http.Error(w, "Keine geslicte 3MF mit Verbrauchsdaten", 400)
				return
			}
			if e = save("slicerCache", c.ID, c); e != nil {
				http.Error(w, "Speichern fehlgeschlagen", 500)
				return
			}
			io.WriteString(w, "Import gespeichert. Passende Aufträge werden automatisch geprüft.")
		default:
			http.NotFound(w, r)
		}
	})
}
func main() {
	root = os.Getenv("ITZSTATS_DATA")
	if root == "" {
		root = "/data"
	}
	if e := os.MkdirAll(root, 0700); e != nil {
		log.Fatal(e)
	}
	var e error
	db, e = bolt.Open(filepath.Join(root, "statistik.db"), 0600, &bolt.Options{Timeout: time.Second})
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	storageKey, e = loadKey(root)
	if e != nil {
		log.Fatal(e)
	}
	if e = backup(root); e != nil {
		log.Fatal(e)
	}
	for _, d := range rows[Device]("devices") {
		if code, e := protect(d.Secret, false); e == nil {
			start(d, code)
		} else {
			log.Print("Gespeicherter Druckerzugang nicht lesbar; bitte erneut hinzufügen")
		}
	}
	syncService, e = loadSync(root)
	if e != nil {
		log.Print("Windows-Verbindung nicht verfügbar")
	} else {
		go serveSync(syncService)
	}
	loadHAOptions()
	stop := make(chan struct{})
	defer close(stop)
	go monitorOnline(stop)
	go monitorDailySnapshots(root, stop)
	go cacheLoop(root, stop)
		go profileBackfillLoop(stop)
	go monitorServer(stop)
	var b [32]byte
	if _, e = rand.Read(b[:]); e != nil {
		log.Fatal(e)
	}
	addr := os.Getenv("ITZSTATS_LISTEN")
	if addr == "" {
		addr = "0.0.0.0:8099"
	}
	server := &http.Server{Addr: addr, Handler: handler(hex.EncodeToString(b[:])), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 90 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10}
	log.Print("itzStats Home Assistant bereit: ", addr)
	log.Fatal(server.ListenAndServe())
}

// Optional private Home Assistant webhook, no administrator token needed.
var webhookID string
var webhookPattern = regexp.MustCompile("^[A-Za-z0-9_-]{24,128}$")
var haClient = &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}

func loadHAOptions() {
	b, e := os.ReadFile("/data/options.json")
	if e != nil {
		return
	}
	var opt struct {
		Notify string `json:"notify_webhook_id"`
	}
	if json.Unmarshal(b, &opt) != nil {
		log.Print("HA-Konfiguration nicht lesbar")
		return
	}
	if opt.Notify != "" && !webhookPattern.MatchString(opt.Notify) {
		log.Print("Ungültige Webhook-ID; Push bleibt deaktiviert")
		return
	}
	webhookID = opt.Notify
}
func sendHA(n Notification) error {
	if webhookID == "" {
		return nil
	}
	return postWebhook(haClient, "http://homeassistant:8123/api/webhook/", webhookID, n)
}
func postWebhook(client *http.Client, base, id string, n Notification) error {
	if !webhookPattern.MatchString(id) {
		return fmt.Errorf("Ungültiger Webhook")
	}
	b, e := json.Marshal(map[string]string{"title": n.Title, "message": n.Text})
	if e != nil {
		return e
	}
	req, e := http.NewRequest("POST", base+id, bytes.NewReader(b))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	r, e := client.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode < 200 || r.StatusCode >= 300 {
		return fmt.Errorf("Webhook HTTP %d", r.StatusCode)
	}
	return nil
}
