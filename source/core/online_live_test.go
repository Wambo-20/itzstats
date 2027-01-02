package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	bolt "go.etcd.io/bbolt"
)

type onlineContact struct {
	at     time.Duration
	method string
	path   string
	jobs   int
	state  string
}

// onlineFake answers like the server and notes when it was contacted.
type onlineFake struct {
	mu    sync.Mutex
	start time.Time
	down  bool
	seen  []onlineContact
	// Answers to "should I synchronise now?": status, body and when it was asked.
	wakeCode int
	wake     string
	asked    []time.Duration
}

func (f *onlineFake) RoundTrip(q *http.Request) (*http.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if q.URL.Path == "/v1/wake" {
		if q.Method != "GET" || q.Body != nil || !strings.HasPrefix(q.Header.Get("Authorization"), "Bearer ") {
			panic("unexpected question")
		}
		f.asked = append(f.asked, time.Since(f.start))
		code, reply := f.wakeCode, f.wake
		if code == 0 {
			code = 404
		}
		f.wake = strings.Replace(f.wake, "true", "false", 1) // delivered once
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(reply)), Header: http.Header{"Retry-After": {"600"}}, Request: q}, nil
	}
	var body struct {
		Jobs   []onlineJob       `json:"jobs"`
		Prints []onlineLivePrint `json:"prints"`
	}
	if q.Body != nil {
		_ = json.NewDecoder(q.Body).Decode(&body)
	}
	c := onlineContact{at: time.Since(f.start), method: q.Method, path: q.URL.Path, jobs: len(body.Jobs)}
	for _, p := range body.Prints {
		c.state += p.State
	}
	f.seen = append(f.seen, c)
	code := 200
	if f.down {
		code = 503
	}
	reply := encode(map[string]any{"accepted": len(body.Jobs), "protocol": 2})
	return &http.Response{StatusCode: code, Body: io.NopCloser(bytes.NewReader(reply)), Header: http.Header{}, Request: q}, nil
}
func (f *onlineFake) take() []onlineContact {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.seen
	f.seen = nil
	return out
}

// onlineScene runs the synchronisation with an empty database and a clock that only moves on Sleep.
func onlineScene(t *testing.T, cfg onlineSettings, play func(f *onlineFake)) {
	oldDB, oldKey, oldClient := db, storageKey, onlineClient
	defer func() { db, storageKey, onlineClient = oldDB, oldKey, oldClient }()
	var e error
	if db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil); e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	storageKey = bytes.Repeat([]byte{7}, 32)
	if cfg.Cipher, e = protect(strings.Repeat("x", 43), true); e != nil {
		t.Fatal(e)
	}
	if e = save(onlineBucket, "settings", cfg); e != nil {
		t.Fatal(e)
	}
	synctest.Test(t, func(t *testing.T) {
		oldWake := onlineWake
		onlineWake, onlineLiveSent, onlineLivePause, onlineKnown = make(chan struct{}, 1), map[string]onlineBeat{}, time.Time{}, map[string]string{}
		onlineFull.Store(false)
		f := &onlineFake{start: time.Now()}
		onlineClient = &http.Client{Transport: f}
		stop, done := make(chan struct{}), make(chan struct{})
		go func() { monitorOnline(stop); close(done) }()
		play(f)
		close(stop)
		<-done
		synctest.Wait()
		onlineWake = oldWake
	})
}

// onlineTelemetry stores the job like a printer does, every ten seconds.
func onlineTelemetry(t *testing.T, j *Job, state string, d time.Duration) {
	j.State = state
	for end := time.Now().Add(d); ; time.Sleep(10 * time.Second) {
		n := time.Now().Unix()
		if state == "RUNNING" {
			j.Seconds += n - j.Last
		}
		j.Last = n
		if e := save("jobs", j.ID, *j); e != nil {
			t.Fatal(e)
		}
		if !time.Now().Before(end) {
			return
		}
	}
}

func TestOnlineReportsFinishAtOnceAndIsQuietOtherwise(t *testing.T) {
	onlineScene(t, onlineSettings{}, func(f *onlineFake) {
		time.Sleep(time.Hour)
		synctest.Wait()
		if n := len(f.take()); n < 11 || n > 13 {
			t.Fatal("idle contact should be about every five minutes", n)
		}
		n := time.Now().Unix()
		j := Job{ID: "a", SN: "p", Start: n, Last: n}
		onlineTelemetry(t, &j, "RUNNING", 20*time.Minute)
		synctest.Wait()
		for _, c := range f.take() {
			if c.path != "/v1/sync" || c.jobs != 0 {
				t.Fatal("running print reported without consent", c)
			}
		}
		end := time.Since(f.start)
		onlineTelemetry(t, &j, "FINISH", 0)
		time.Sleep(11 * time.Second)
		synctest.Wait()
		got := f.take()
		if len(got) != 1 || got[0].jobs != 1 || got[0].at-end > 10*time.Second {
			t.Fatal("finished print must be sent at once", end, got)
		}
	})
}

func TestOnlineStartIsNotRevealedWithoutConsent(t *testing.T) {
	onlineScene(t, onlineSettings{}, func(f *onlineFake) {
		time.Sleep(40 * time.Second)
		synctest.Wait()
		f.take()
		n := time.Now().Unix()
		j := Job{ID: "a", SN: "p", Start: n, Last: n}
		onlineTelemetry(t, &j, "RUNNING", time.Minute)
		onlineTelemetry(t, &j, "PAUSE", time.Minute)
		synctest.Wait()
		if got := f.take(); len(got) != 0 {
			t.Fatal("start or pause caused a contact", got)
		}
	})
}

func TestOnlineLiveFollowsThePrint(t *testing.T) {
	onlineScene(t, onlineSettings{ShareLive: true}, func(f *onlineFake) {
		time.Sleep(time.Minute)
		n := time.Now().Unix()
		j := Job{ID: "a", SN: "p", Start: n, Last: n}
		synctest.Wait()
		f.take()
		onlineTelemetry(t, &j, "RUNNING", 12*time.Minute)
		onlineTelemetry(t, &j, "PAUSE", 2*time.Minute)
		onlineTelemetry(t, &j, "RUNNING", time.Minute)
		onlineTelemetry(t, &j, "FINISH", 0)
		time.Sleep(11 * time.Second)
		synctest.Wait()
		states, final := []string{}, 0
		for _, c := range f.take() {
			if c.path == "/v1/live" {
				states = append(states, c.state)
			}
			final += c.jobs
		}
		if strings.Join(states, " ") != "running running running paused running" || final != 1 {
			t.Fatal(states, final)
		}
		onlineTelemetry(t, &j, "FINISH", 0)
		time.Sleep(20 * time.Second)
		if _, e := onlineRequest("onlineLive", Device{Secret: "no"}); e != nil {
			t.Fatal(e)
		}
		got := f.take()
		if len(got) == 0 || got[len(got)-1].method != "DELETE" || got[len(got)-1].path != "/v1/live" {
			t.Fatal("withdrawn consent must remove running prints", got)
		}
	})
}

func TestOnlineFailuresBackOffAndRecover(t *testing.T) {
	onlineScene(t, onlineSettings{}, func(f *onlineFake) {
		f.down = true
		n := time.Now().Unix()
		j := Job{ID: "a", SN: "p", Start: n - 60, Last: n, State: "FINISH", Seconds: 60}
		if e := save("jobs", j.ID, j); e != nil {
			t.Fatal(e)
		}
		time.Sleep(time.Hour)
		synctest.Wait()
		if got := len(f.take()); got < 10 || got > 18 {
			t.Fatal("retries should slow down", got)
		}
		f.mu.Lock()
		f.down = false
		f.mu.Unlock()
		time.Sleep(6 * time.Minute)
		synctest.Wait()
		sent := 0
		for _, c := range f.take() {
			sent += c.jobs
		}
		if sent != 1 {
			t.Fatal("print must arrive after the failure", sent)
		}
	})
}

func TestOnlyFixedOnlinePagesOpen(t *testing.T) {
	if p, e := onlinePage("hilfe"); e != nil || p != "https://app.itzstats.de/hilfe" {
		t.Fatal(p, e)
	}
	for _, name := range []string{"../x", "hilfe?x", "@example.com", "file:///etc/passwd"} {
		if p, e := onlinePage(name); e == nil {
			t.Fatal("opened", p)
		}
	}
}

// A wrong key must be explained in plain words and must not be stored.
func TestOnlineExplainsRefusedKey(t *testing.T) {
	oldDB, client := db, onlineClient
	defer func() { db, onlineClient = oldDB, client }()
	var e error
	if db, e = bolt.Open(t.TempDir()+"/x.db", 0600, nil); e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	for code, want := range map[int]string{401: "kennt diesen Schlüssel nicht", 403: "kennt diesen Schlüssel nicht", 429: "zu viele Anfragen", 503: "Störung", 422: "nicht angenommen"} {
		onlineClient = &http.Client{Transport: &onlineReply{code: code}}
		_, e := onlineRequest("onlineEnable", Device{Secret: strings.Repeat("x", 43)})
		if e == nil || !strings.Contains(e.Error(), want) {
			t.Fatal(code, e)
		}
		if cfg, e := onlineRead(); e != nil || cfg.Cipher != "" {
			t.Fatal("refused key was stored", code, e)
		}
	}
	if _, e := onlineRequest("onlineEnable", Device{Secret: "zu kurz"}); e == nil || !strings.Contains(e.Error(), "kein vollständiger Schlüssel") {
		t.Fatal(e)
	}
}

func TestOnlineHistoryAndManualSync(t *testing.T) {
	oldDB, oldKey, client, last, failure, message := db, storageKey, onlineClient, onlineLast, onlineFailure, onlineMessage
	defer func() {
		db, storageKey, onlineClient, onlineLast, onlineFailure, onlineMessage = oldDB, oldKey, client, last, failure, message
	}()
	var e error
	if db, e = bolt.Open(t.TempDir()+"/x.db", 0600, nil); e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	storageKey, onlineLast, onlineFailure = make([]byte, 32), 0, onlineHistory{}
	reply := &onlineReply{code: 503}
	ok := &http.Client{Transport: onlineBody(`{"accepted":0,"protocol":2}`)}
	ask := func(op, secret string) map[string]any {
		v, e := onlineRequest(op, Device{Secret: secret})
		if e != nil {
			t.Fatal(op, e)
		}
		return v.(map[string]any)
	}
	onlineClient = ok
	ask("onlineEnable", strings.Repeat("x", 43))
	if v := ask("onlineSync", ""); v["last"].(int64) == 0 || v["late"].(bool) || v["errorAt"].(int64) != 0 {
		t.Fatal(v)
	}
	onlineLast -= 3600
	onlineClient = &http.Client{Transport: reply}
	v := ask("onlineSync", "")
	if !v["late"].(bool) || v["errorAt"].(int64) == 0 || !strings.Contains(v["error"].(string), "503") {
		t.Fatal(v)
	}
	// Both survive a restart, and the failure stays visible after the next success.
	stale := onlineLast
	onlineLast, onlineFailure = 0, onlineHistory{}
	if v = ask("onlineStatus", ""); v["last"].(int64) != stale || v["errorAt"].(int64) == 0 {
		t.Fatal(v)
	}
	onlineClient = ok
	if v = ask("onlineSync", ""); v["late"].(bool) || v["last"].(int64) <= stale || !strings.Contains(v["error"].(string), "503") {
		t.Fatal(v)
	}
	if v = ask("onlineDisable", ""); v["last"].(int64) != 0 || v["errorAt"].(int64) != 0 {
		t.Fatal(v)
	}
}

func TestOnlineSynchronisesOnRequest(t *testing.T) {
	onlineScene(t, onlineSettings{}, func(f *onlineFake) {
		set := func(code int, reply string) int {
			f.mu.Lock()
			defer f.mu.Unlock()
			n := len(f.asked)
			f.wakeCode, f.wake, f.asked = code, reply, nil
			return n
		}
		// An older server is asked about once an hour.
		time.Sleep(61 * time.Minute)
		synctest.Wait()
		if n := set(200, `{"sync":false,"again":20}`); n != 2 {
			t.Fatal("older server asked", n)
		}
		time.Sleep(time.Hour)
		f.take()
		set(200, `{"sync":false,"again":20}`)
		time.Sleep(4 * time.Minute)
		synctest.Wait()
		quiet := len(f.take())
		if n := set(200, `{"sync":true,"again":1}`); n < 11 || n > 13 || quiet > 1 {
			t.Fatal("questions must not synchronise", n, quiet)
		}
		asked := time.Since(f.start)
		time.Sleep(time.Minute)
		synctest.Wait()
		got := f.take()
		if len(got) == 0 || got[0].path != "/v1/sync" || got[0].at-asked > 35*time.Second || len(got) > 2 {
			t.Fatal("request not followed", got, asked)
		}
		if n := set(429, ""); n > 4 {
			t.Fatal("asked too often", n)
		}
		time.Sleep(30 * time.Minute)
		synctest.Wait()
		if n := set(200, ""); n < 3 || n > 4 {
			t.Fatal("Retry-After ignored", n)
		}
		// Without a key nobody is asked; a new key is asked about at once.
		if e := save(onlineBucket, "settings", nil); e != nil {
			t.Fatal(e)
		}
		time.Sleep(6 * time.Second)
		set(401, "")
		time.Sleep(time.Hour)
		synctest.Wait()
		if n := set(200, `{"sync":false,"again":300}`); n != 0 {
			t.Fatal("asked without a key", n)
		}
		cipher, e := protect(strings.Repeat("y", 43), true)
		if e != nil {
			t.Fatal(e)
		}
		if e = save(onlineBucket, "settings", onlineSettings{Cipher: cipher}); e != nil {
			t.Fatal(e)
		}
		time.Sleep(6 * time.Second)
		synctest.Wait()
		if n := set(200, ""); n != 1 {
			t.Fatal("new key not asked about", n)
		}
	})
}
