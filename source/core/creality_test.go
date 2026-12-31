package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestCrealityLiveTracking(t *testing.T) {
	var j Job
	snapshot := crealityFrame{}
	base := int64(1798410000)
	feed := func(raw string, at int64) (Job, *Job, bool) {
		f, _ := crealityFields([]byte(raw))
		crealityMerge(snapshot, f, at)
		n, p, ok := crealityJob(j, snapshot, f, "CREALtest", at)
		if ok {
			j = n
		}
		return n, p, ok
	}
	if n, _, ok := feed(`{"state":2,"printFileName":"old.gcode","printProgress":100}`, base); ok || n.ID != "" {
		t.Fatal("stale completion counted")
	}
	n, _, ok := feed(fmt.Sprintf(`{"params":{"state":"1","printFileName":"/data/benchy.gcode","printStartTime":%d,"printProgress":0,"printJobTime":0,"usedMaterialLength":9999}}`, base+1), base+1)
	if !ok || n.State != "RUNNING" || len(n.Parts) != 0 || n.Name != "benchy.gcode" {
		t.Fatalf("new job: %+v", n)
	}
	id := n.ID
	n, _, _ = feed(`{"printProgress":50,"printJobTime":120,"usedMaterialLength":"1500"}`, base+121)
	if n.ID != id || n.Seconds != 120 || n.Progress != 50 || len(n.Parts) != 1 || n.Parts[0].Meters != 1.5 || n.Parts[0].Grams != 0 {
		t.Fatalf("delta: %+v", n)
	}
	n, _, _ = feed(`{"state":5,"printProgress":50}`, base+125)
	if n.State != "PAUSE" {
		t.Fatalf("pause: %+v", n)
	}
	n, _, _ = feed(`{"state":1,"printProgress":100,"printJobTime":240,"usedMaterialLength":3000}`, base+250)
	if n.State != "RUNNING" {
		t.Fatal("100 is not explicit finish")
	}
	n, _, _ = feed(`{"state":2,"printJobTime":245,"usedMaterialLength":3100}`, base+255)
	if n.State != "FINISH" || n.Progress != 100 || n.Seconds != 245 || n.Parts[0].Meters != 3.1 {
		t.Fatalf("finish: %+v", n)
	}
	if _, _, ok = feed(`{"state":2,"printProgress":100}`, base+270); ok {
		t.Fatal("duplicate completion")
	}
	n, _, ok = feed(fmt.Sprintf(`{"state":1,"printFileName":"/data/benchy.gcode","printStartTime":%d,"printProgress":0,"printJobTime":0}`, base+300), base+300)
	if !ok || n.ID == id || n.Progress != 0 || len(n.Parts) != 0 {
		t.Fatalf("same-file reprint: %+v", n)
	}
	n, _, _ = feed(`{"state":4,"printProgress":20}`, base+350)
	if n.State != "FAILED" || len(n.Parts) != 0 {
		t.Fatalf("cancel: %+v", n)
	}
}
func TestCrealityValidation(t *testing.T) {
	f, h := crealityFields([]byte(`{"ModeCode":"heart_beat"}`))
	if !h || len(f) != 0 {
		t.Fatal("heartbeat")
	}
	f, _ = crealityFields([]byte(`{"state":"bad","printProgress":101,"usedMaterialLength":"NaN","printJobTime":-2,"printFileName":"a\nb.gcode"}`))
	if _, ok := f.state(); ok {
		t.Fatal("bad state")
	}
	if _, ok := f.progress(); ok {
		t.Fatal("bad progress")
	}
	if _, ok := f.num("usedMaterialLength", 1e9); ok {
		t.Fatal("NaN accepted")
	}
	if _, ok := f.num("printJobTime", 1e9); ok {
		t.Fatal("negative accepted")
	}
	if f.file() != "" {
		t.Fatal("bad file")
	}
	if _, e := crealityDial("8.8.8.8"); e == nil {
		t.Fatal("public IP accepted")
	}
}
func TestCrealityInterruptedAndReconnected(t *testing.T) {
	base := int64(1798410000)
	s := crealityFrame{}
	f, _ := crealityFields([]byte(fmt.Sprintf(`{"state":1,"printFileName":"a.gcode","printStartTime":%d,"printProgress":20,"printJobTime":60,"usedMaterialLength":120}`, base)))
	crealityMerge(s, f, base+60)
	j, _, ok := crealityJob(Job{}, s, f, "CREALtest", base+60)
	if !ok || !j.Partial {
		t.Fatal(j)
	}
	// An explicit terminal status for a different file cannot finish the old job.
	delta, _ := crealityFields([]byte(fmt.Sprintf(`{"state":2,"printFileName":"b.gcode","printStartTime":%d,"printProgress":100}`, base+120)))
	crealityMerge(s, delta, base+300)
	n, p, ok := crealityJob(j, s, delta, "CREALtest", base+300)
	if !ok || p == nil || p.State != "UNKNOWN" || n.ID != "" {
		t.Fatalf("wrong terminal matched: %+v %+v", n, p)
	}
}

func TestCrealityTimestampBeforeFilename(t *testing.T) {
	base := int64(1798410000)
	s := crealityFrame{}
	f, _ := crealityFields([]byte(fmt.Sprintf(`{"state":2,"printFileName":"old.gcode","printStartTime":%d,"printProgress":100}`, base)))
	crealityMerge(s, f, base+100)
	delta, _ := crealityFields([]byte(fmt.Sprintf(`{"state":1,"printStartTime":%d,"printProgress":0}`, base+200)))
	crealityMerge(s, delta, base+200)
	if j, _, ok := crealityJob(Job{}, s, delta, "CREALtest", base+200); ok || j.ID != "" {
		t.Fatal("old filename reused")
	}
	next, _ := crealityFields([]byte(`{"printFileName":"new.gcode","state":1,"printJobTime":1,"printProgress":1}`))
	crealityMerge(s, next, base+201)
	j, _, ok := crealityJob(Job{}, s, next, "CREALtest", base+201)
	if !ok || j.File != "new.gcode" {
		t.Fatal(j)
	}
}

// Simulated printer: the whole path from the socket to the stored job, including
// a connection loss during the print. Only status requests may be sent.
func TestCrealitySimulatedPrinter(t *testing.T) {
	installation(t, "neu")
	begin := now() - 100
	var connections atomic.Int32
	bad := make(chan string, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, e := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if e != nil {
			return
		}
		defer c.Close()
		_, first, _ := c.ReadMessage()
		if !strings.Contains(string(first), `"method":"get"`) {
			bad <- string(first)
		}
		send := func(s string) { c.WriteMessage(websocket.TextMessage, []byte(s)) }
		if connections.Add(1) == 1 {
			send(fmt.Sprintf(`{"state":1,"printFileName":"/usr/data/benchy.gcode","printStartTime":%d,"printProgress":0,"printJobTime":0}`, begin))
			send(`{"printProgress":40,"printJobTime":40,"usedMaterialLength":1200}`)
			time.Sleep(200 * time.Millisecond)
			return
		}
		send(`heart_beat`)
		if _, reply, _ := c.ReadMessage(); string(reply) != "ok" {
			bad <- string(reply)
		}
		send(fmt.Sprintf(`{"state":2,"printFileName":"/usr/data/benchy.gcode","printStartTime":%d,"printProgress":100,"printJobTime":95,"usedMaterialLength":3100}`, begin))
		time.AfterFunc(1500*time.Millisecond, func() { send(`{"printProgress":100}`) })
		for {
			_, ask, e := c.ReadMessage()
			if e != nil {
				return
			}
			// Like a K1: only the combined request is answered.
			if strings.Contains(string(ask), "reqGcodeList") {
				send(`{"method":"report","retGcodeFileInfo2":[{"name":"other.gcode","path":"/usr/data/other.gcode","timeCost":60},{"name":"benchy.gcode","path":"/usr/data/benchy.gcode","timeCost":4300,"material":"PLA;PETG","materialColors":"#0FF6A13;#FFFFFF","filamentWeight":"0.00, 9.30"}]}`)
			}
		}
	}))
	defer srv.Close()
	oldAsk := crealityAskAfter
	// Two seconds: longer than the first connection lasts, shorter than the reconnect takes.
	// With one second, a clock tick between its two messages used up the answered request.
	crealityAskAfter = 2
	defer func() { crealityAskAfter = oldAsk }()
	old := crealityHost
	crealityHost = func(string) string { return strings.TrimPrefix(srv.URL, "http://") }
	d := Device{Name: "K2 Combo", IP: "192.168.178.50", SN: "CREAL0123456789abcdef012", Brand: "creality"}
	startCreality(d)
	defer func() {
		mu.Lock()
		w := fleet[d.SN]
		delete(fleet, d.SN)
		mu.Unlock()
		close(w.stop)
		time.Sleep(100 * time.Millisecond)
		crealityHost = old
	}()
	var jobs []Job
	for i := 0; i < 150; i++ {
		if jobs = rows[Job]("jobs"); len(jobs) == 1 && jobs[0].State == "FINISH" && jobs[0].CachePlan > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(jobs) != 1 || jobs[0].State != "FINISH" || jobs[0].Name != "benchy.gcode" || jobs[0].Seconds != 95 || jobs[0].Partial || len(jobs[0].Parts) != 1 || jobs[0].Parts[0].Meters != 3.1 || jobs[0].Parts[0].Grams != 9.3 || jobs[0].Parts[0].Type != "PETG" || jobs[0].Parts[0].Color != "#FFFFFF" || jobs[0].CachePlan != 4300 {
		t.Fatalf("%+v", jobs)
	}
	if profileMissing(jobs[0]) {
		t.Fatal("Creality liefert keine Filamentprofile")
	}
	select {
	case s := <-bad:
		t.Fatal("unerwartete Nachricht an den Drucker:", s)
	default:
	}
}
func TestCrealityBackupDevice(t *testing.T) {
	d := Device{Name: "K2 Combo", IP: "192.168.178.50", SN: "CREAL0123456789abcdef012", Brand: "creality", Secret: crealityNoKey}
	raw, _ := json.Marshal(d)
	if !backupBrands["creality"] || !validBackupDevice(d.SN, raw) {
		t.Fatal("Creality fehlt im Backup")
	}
}

// An idle printer may send only heartbeats and temperatures. That must not count
// as a lost connection.
func TestCrealityIdleKeepsConnection(t *testing.T) {
	installation(t, "neu")
	var connections atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, e := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if e != nil {
			return
		}
		defer c.Close()
		connections.Add(1)
		go func() {
			for {
				if _, _, e := c.ReadMessage(); e != nil {
					return
				}
			}
		}()
		c.WriteMessage(websocket.TextMessage, []byte(`{"state":0,"printFileName":""}`))
		for {
			time.Sleep(100 * time.Millisecond)
			if c.WriteMessage(websocket.TextMessage, []byte(`{"nozzleTemp":"25.1"}`)) != nil {
				return
			}
			if c.WriteMessage(websocket.TextMessage, []byte(`{"ModeCode":"heart_beat"}`)) != nil {
				return
			}
		}
	}))
	defer srv.Close()
	oldHost, oldSilence := crealityHost, crealitySilence
	crealityHost = func(string) string { return strings.TrimPrefix(srv.URL, "http://") }
	crealitySilence = 600 * time.Millisecond
	d := Device{Name: "K2 Combo", IP: "192.168.178.51", SN: "CREAL0123456789abcdef013", Brand: "creality"}
	startCreality(d)
	time.Sleep(4 * time.Second)
	mu.Lock()
	w := fleet[d.SN]
	online := w.s.Online
	delete(fleet, d.SN)
	mu.Unlock()
	close(w.stop)
	time.Sleep(300 * time.Millisecond)
	crealityHost, crealitySilence = oldHost, oldSilence
	if n := connections.Load(); n != 1 || !online {
		t.Fatalf("Verbindung im Leerlauf getrennt: %d Verbindungen, online=%v", n, online)
	}
}
