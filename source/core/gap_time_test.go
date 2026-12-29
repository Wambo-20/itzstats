package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

const hour = int64(3600)

type gapSim struct {
	t    *testing.T
	w    *Watch
	base int64
	at   int64
}

func newGapSim(t *testing.T) *gapSim {
	oldDB, oldFleet, oldClock := db, fleet, clock
	var err error
	db, err = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := &gapSim{t: t, base: time.Date(2027, 3, 10, 6, 0, 0, 0, time.UTC).Unix()}
	clock = func() time.Time { return time.Unix(s.base+s.at, 0).UTC() }
	s.restart()
	t.Cleanup(func() { db.Close(); db, fleet, clock = oldDB, oldFleet, oldClock })
	return s
}
func (s *gapSim) restart() {
	d := Device{SN: "ABCDEFGHIJ12", Name: "Test"}
	s.w = &Watch{d: d, stop: make(chan struct{}), job: latest(d.SN)}
	fleet = map[string]*Watch{d.SN: s.w}
}
func (s *gapSim) send(at int64, body string) {
	s.at = at
	s.w.record([]byte(`{"print":{`+body+`}}`), "")
}
func status(state string, printed, plan int64) string {
	return fmt.Sprintf(`"gcode_state":"%s","subtask_name":"Teil","subtask_id":"7","mc_percent":%d,"mc_remaining_time":%d`, state, printed*100/plan, (plan-printed)/60)
}

// play sendet alle 10 s den Stand; printedAt rechnet Uhrzeit in Druckzeit um.
func (s *gapSim) play(from, to int64, state string, printedAt func(int64) int64) {
	for at := from; at < to; at += 10 {
		s.send(at, status(state, printedAt(at), 12*hour))
	}
}
func (s *gapSim) jobs() []Job {
	jobs := rows[Job]("jobs")
	for i := range jobs {
		jobs[i].CachePlan = 12 * hour
		jobs[i].Parts = []Material{{Type: "PLA", Color: "#FFFFFF", Grams: 300, Meters: 100}}
	}
	return checkedJobs(jobs, clock().Add(time.Minute))
}
func (s *gapSim) one() Job {
	s.t.Helper()
	jobs := s.jobs()
	if len(jobs) != 1 {
		s.t.Fatalf("%d Einträge statt 1: %+v", len(jobs), jobs)
	}
	return jobs[0]
}
func near(a, b int64) bool { return difference(a, b) <= 120 }
func plain(at int64) int64 { return at }

func TestGapTimeWithoutGap(t *testing.T) {
	s := newGapSim(t)
	s.play(0, 6*hour, "RUNNING", plain)
	s.restart()
	s.play(6*hour+60, 12*hour, "RUNNING", plain)
	s.send(12*hour, status("FINISH", 12*hour, 12*hour))
	if j := s.one(); j.Partial || j.Seconds != 12*hour || j.SupplementSeconds != 0 || !j.RankCandidate {
		t.Fatalf("%+v", j)
	}
}
func TestGapTimeSupplemented(t *testing.T) {
	s := newGapSim(t)
	s.play(0, hour, "RUNNING", plain)
	s.restart()
	s.play(11*hour, 12*hour, "RUNNING", plain)
	s.send(12*hour, status("FINISH", 12*hour, 12*hour))
	j := s.one()
	if !near(j.Seconds, 2*hour) || !near(countedSeconds(j), 12*hour) || countedSeconds(j) > 12*hour || j.State != "FINISH" || j.RankCandidate {
		t.Fatalf("%+v", j)
	}
	if saved := readJob(j.ID); saved.SupplementSeconds != 0 || saved.Seconds != j.Seconds {
		t.Fatal("ergänzte Zeit wurde als Messung gespeichert")
	}
	again := checkedJobs(checkedJobs([]Job{j}, clock()), clock())[0]
	if again.SupplementSeconds != j.SupplementSeconds {
		t.Fatal("mehrfaches Prüfen verändert die Zeit")
	}
}

// Druckende verpasst, der Drucker meldet Stunden später noch "fertig".
func TestGapTimeLateFinish(t *testing.T) {
	s := newGapSim(t)
	s.play(0, hour, "RUNNING", plain)
	s.send(20*hour, status("FINISH", 12*hour, 12*hour))
	if j := s.one(); !near(countedSeconds(j), 12*hour) {
		t.Fatalf("%+v", j)
	}
}
func TestGapTimePauses(t *testing.T) {
	// Gesehene Pause von 3 h, danach keine Lücke: nichts ergänzen.
	s := newGapSim(t)
	s.play(0, 4*hour, "RUNNING", plain)
	s.play(4*hour, 7*hour, "PAUSE", func(int64) int64 { return 4 * hour })
	s.play(7*hour, 15*hour, "RUNNING", func(at int64) int64 { return at - 3*hour })
	s.send(15*hour, status("FINISH", 12*hour, 12*hour))
	if j := s.one(); j.SupplementSeconds != 0 || !near(j.Seconds, 12*hour) || j.Partial {
		t.Fatalf("%+v", j)
	}
	// 5 h Lücke, in der nur 3 h gedruckt wurden. Der Rest des Drucks fehlt noch.
	s = newGapSim(t)
	s.play(0, 2*hour, "RUNNING", plain)
	s.play(7*hour, 7*hour+60, "RUNNING", func(at int64) int64 { return at - 2*hour })
	if j := s.w.job; !near(j.GapProven, 3*hour) || j.GapOpen != 0 || !near(j.GapSeconds, 5*hour) {
		t.Fatalf("%+v", j)
	}
	// Gesehene Pause plus Lücke: nur die Lücke wird ergänzt.
	s = newGapSim(t)
	s.play(0, 4*hour, "RUNNING", plain)
	s.play(4*hour, 6*hour, "PAUSE", func(int64) int64 { return 4 * hour })
	s.play(6*hour, 7*hour, "RUNNING", func(at int64) int64 { return at - 2*hour })
	s.play(9*hour, 14*hour, "RUNNING", func(at int64) int64 { return at - 2*hour })
	s.send(14*hour, status("FINISH", 12*hour, 12*hour))
	if j := s.one(); !near(j.SupplementSeconds, 2*hour) || !near(countedSeconds(j), 12*hour) {
		t.Fatalf("%+v", j)
	}
}
func TestGapTimeShortGlitches(t *testing.T) {
	for name, glitch := range map[string]string{
		"bereit":         `"gcode_state":"IDLE","mc_percent":0`,
		"Fortschritt 0":  `"gcode_state":"RUNNING","mc_percent":0`,
		"nur Status":     `"gcode_state":"IDLE"`,
		"Restzeit weg":   `"gcode_state":"IDLE","mc_remaining_time":0`,
		"Fortschritt 40": `"gcode_state":"RUNNING","mc_percent":40`,
	} {
		t.Run(name, func(t *testing.T) {
			s := newGapSim(t)
			s.play(0, 11*hour, "RUNNING", plain)
			s.send(11*hour, glitch)
			s.play(11*hour+10, 12*hour, "RUNNING", plain)
			s.send(12*hour, status("FINISH", 12*hour, 12*hour))
			if j := s.one(); j.Seconds != 12*hour || j.Partial {
				t.Fatalf("%+v", j)
			}
		})
	}
}

// Echte Wiederholungen bleiben eigene Drucke, auch ohne neue Auftragsnummer.
func TestGapTimeRealReprint(t *testing.T) {
	s := newGapSim(t)
	s.play(0, 6*hour, "RUNNING", plain)
	s.play(6*hour, 8*hour, "RUNNING", func(at int64) int64 { return at - 6*hour })
	jobs := s.jobs()
	if len(jobs) != 2 || jobs[0].State != "UNKNOWN" || !near(jobs[0].Seconds, 6*hour) || jobs[1].Start != s.base+6*hour || !near(jobs[1].Seconds, 2*hour) || jobs[1].Partial {
		t.Fatalf("%+v", jobs)
	}
	// Nach einer Lücke wird ein fremder Abschluss nicht dem alten Druck zugeschrieben.
	s = newGapSim(t)
	s.play(0, hour, "RUNNING", plain)
	s.send(20*hour, `"gcode_state":"FINISH","subtask_name":"Anderes","subtask_id":"8","mc_percent":100`)
	if j := s.one(); j.State != "UNKNOWN" || j.Name != "Teil" || j.SupplementSeconds != 0 {
		t.Fatalf("%+v", j)
	}
}
func TestGapTimeConfirmEnd(t *testing.T) {
	for _, after := range []string{`"gcode_state":"IDLE"`, `"gcode_state":"RUNNING","subtask_name":"Neu","subtask_id":"8","mc_percent":0`} {
		s := newGapSim(t)
		s.play(0, hour, "RUNNING", plain)
		s.send(20*hour, after)
		j := s.jobs()[0]
		if j.State == "FINISH" || j.SupplementSeconds != 0 {
			t.Fatalf("Ende angenommen: %+v", j)
		}
		original := string(encode(readJob(j.ID)))
		if _, e := setPersonalPrintMark(j.ID, "finished"); e != nil {
			t.Fatal(e)
		}
		if _, e := setPersonalPrintMark(j.ID, "finished"); e == nil {
			t.Fatal("doppelt bestätigt")
		}
		done := s.jobs()[0]
		if done.State != "FINISH" || !near(countedSeconds(done), 12*hour) || !near(done.Last, s.base+12*hour) || done.RankCandidate {
			t.Fatalf("%+v", done)
		}
		if _, ok := onlineMap(done, "0123456789abcdef0123456789abcdef", clock()); ok {
			t.Fatal("bestätigter Druck wird online gemeldet")
		}
		if _, e := setPersonalPrintMark(j.ID, "unfinished"); e != nil {
			t.Fatal(e)
		}
		if string(encode(readJob(j.ID))) != original {
			t.Fatal("Original nicht wiederhergestellt")
		}
	}
	// Bereits geteilte Drucke dürfen durch Bestätigen nicht doppelt zählen.
	s := newGapSim(t)
	a := Job{ID: "a", SN: s.w.d.SN, Name: "Teil", State: "IDLE", Start: s.base, Last: s.base + hour, Seconds: hour}
	b := Job{ID: "b", SN: a.SN, Name: "Teil", State: "FINISH", Start: a.Last + 10, Last: a.Last + hour, Seconds: hour, Partial: true}
	save("jobs", a.ID, a)
	save("jobs", b.ID, b)
	s.at = 3 * hour
	if confirmPrintEnd("a", true) == nil || confirmPrintEnd("b", true) == nil {
		t.Fatal("Bestätigung hätte abgelehnt werden müssen")
	}
}

// Aufzeichnungen vor 0.7.0 werden ohne Umbau der Datenbank ergänzt.
func TestGapTimeOldRecordsAndUncertainFiles(t *testing.T) {
	end := time.Date(2027, 3, 10, 18, 0, 0, 0, time.UTC)
	j := Job{ID: "alt", SN: "ABCDEFGHIJ12", State: "FINISH", Start: end.Unix() - 12*hour, Last: end.Unix(), Seconds: 90 * 60, Partial: true, CachePlan: 12 * hour, Parts: []Material{{Type: "PLA", Grams: 300, Meters: 100}}}
	check := func(j Job) Job { return checkedJobs([]Job{j}, end.Add(time.Hour))[0] }
	if v := check(j); countedSeconds(v) != 12*hour || v.Seconds != 90*60 {
		t.Fatalf("%+v", v)
	}
	for name, change := range map[string]func(*Job){
		"abgelehnte Datei":      func(j *Job) { j.Note = "Datei abgelehnt: Prüfsumme stimmt nicht überein" },
		"keine Slicerzeit":      func(j *Job) { j.CachePlan = 0 },
		"Fehldruck":             func(j *Job) { j.State = "FAILED" },
		"Ende unklar":           func(j *Job) { j.State = "UNKNOWN" },
		"vollständig":           func(j *Job) { j.Partial = false },
		"Plan bereits erreicht": func(j *Job) { j.CachePlan = 80 * 60 },
		"mittendrin gesehen":    func(j *Job) { j.Tracked = true; j.Start = j.Last - j.Seconds },
	} {
		x := j
		change(&x)
		if v := check(x); v.SupplementSeconds != 0 {
			t.Fatalf("%s: %+v", name, v)
		}
	}
	// Eine nur wegen der Lücke abgelehnte Datei wird erneut geprüft, eine unpassende nicht.
	x := j
	x.Parts, x.CachePlan = nil, 0
	x.Note = withPlan("Datei abgelehnt: Plan 720 min, erfasst 90 min; Druckzeit passt nicht", 12*hour)
	if !gapFileRejected(x) || filePlanCheck(x, 12*hour, false) != "" {
		t.Fatal("passende Datei bleibt abgelehnt")
	}
	x.Note = withPlan("Datei abgelehnt: Plan 2400 min, erfasst 90 min; Druckzeit passt nicht", 40*hour)
	if gapFileRejected(x) || filePlanCheck(x, 40*hour, false) == "" {
		t.Fatal("unpassende Datei angenommen")
	}
}

func TestGapTimeMedals(t *testing.T) {
	defer func(v bool) { supplementCountsForRecords = v }(supplementCountsForRecords)
	end := time.Date(2027, 3, 10, 18, 0, 0, 0, time.UTC)
	j := Job{ID: "a", SN: "ABCDEFGHIJ12", State: "FINISH", Start: end.Unix() - 12*hour, Last: end.Unix(), Seconds: 2 * hour, Partial: true, Tracked: true, GapSeconds: 10 * hour, GapProven: 10 * hour, CachePlan: 12 * hour, Parts: []Material{{Type: "PLA", Grams: 300, Meters: 100}}}
	values := func() (total, marathon float64, monthly bool) {
		for _, c := range collections([]Job{j}, end.Add(time.Hour)) {
			if c.Year == 2027 {
				total, marathon = c.Categories[4].Pins[0].Value, c.Categories[5].Pins[0].Value
			}
		}
		return total, marathon, observedTime(checkedJobs([]Job{j}, end.Add(time.Hour))[0])
	}
	supplementCountsForRecords = false
	if a, b, c := values(); a != 12 || b != 2 || c {
		t.Fatal(a, b, c)
	}
	supplementCountsForRecords = true
	if a, b, c := values(); a != 12 || b != 12 || !c {
		t.Fatal(a, b, c)
	}
	if checkedJobs([]Job{j}, end.Add(time.Hour))[0].RankCandidate {
		t.Fatal("ergänzte Zeit in Rangliste")
	}
}
func TestSilenceAction(t *testing.T) {
	for _, c := range []struct {
		printing     bool
		silent, last int64
		want         string
	}{{false, 900, 900, ""}, {true, 30, 900, ""}, {true, 70, 900, "request"}, {true, 70, 60, ""}, {true, 100, 30, "reconnect"}} {
		if got := silenceAction(c.printing, c.silent, c.last); got != c.want {
			t.Fatal(c, got)
		}
	}
}

// Prusa: ein Aussetzer teilt den Druck nicht, "beschäftigt" beendet ihn nicht.
func TestGapTimePrusaLoop(t *testing.T) {
	s := newGapSim(t)
	states := []string{"PRINTING", "", "BUSY", "PRINTING", "FINISHED"}
	step := 0
	served := make(chan struct{}, 16)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/info" {
			fmt.Fprint(w, `{"serial":"XL123"}`)
			return
		}
		if r.URL.Path != "/api/v1/status" {
			http.NotFound(w, r)
			return
		}
		st := states[min(step, len(states)-1)]
		step++
		defer func() { served <- struct{}{} }()
		if st == "" {
			http.Error(w, "", 503)
			return
		}
		fmt.Fprintf(w, `{"printer":{"state":"%s"},"job":{"id":42,"progress":50,"time_remaining":600,"time_printing":5}}`, st)
	}))
	defer srv.Close()
	clock = time.Now
	d := Device{SN: prusaIdentity("XL123"), HardwareSerial: "XL123", Brand: "prusa", Name: "XL", IP: strings.TrimPrefix(srv.URL, "http://")}
	mu.Lock()
	w := &Watch{d: d, stop: make(chan struct{})}
	fleet[d.SN] = w
	mu.Unlock()
	done := make(chan struct{})
	go func() { w.prusaLoop("key"); close(done) }()
	for range len(states) + 1 {
		<-served
	}
	close(w.stop)
	<-done
	jobs := rows[Job]("jobs")
	if len(jobs) != 1 || jobs[0].State != "FINISH" || jobs[0].GapSeconds != 0 || jobs[0].Seconds < 8 {
		t.Fatalf("%+v", jobs)
	}
	_ = s
}
