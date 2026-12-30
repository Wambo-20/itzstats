package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestOnlineMapPrivacyAndIdentity(t *testing.T) {
	j := Job{ID: "private-job", SN: "printer-secret", Name: "personal-model.3mf", File: "private-path.3mf", State: "FINISH", Start: 1700000000, Last: 1700000180, Seconds: 180, Parts: []Material{{Type: "PLA", Grams: 12, Meters: 3, Color: "#332211", Profile: "private-profile"}}}
	key := strings.Repeat("x", 43)
	v, ok := onlineMap(j, key, time.Now())
	if !ok {
		t.Fatal("valid record rejected")
	}
	if v.State != "completed" || v.Grams == nil || *v.Grams != 12 || v.Materials[0].Color != "332211" {
		t.Fatal(v)
	}
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	for _, secret := range []string{"private-job", "printer-secret", "personal-model", "private-path", "private-profile", key} {
		if strings.Contains(string(b), secret) {
			t.Fatal("private field leaked")
		}
	}
	w, _ := onlineMap(j, key, time.Now())
	if w.JobID != v.JobID || w.PrinterID != v.PrinterID {
		t.Fatal("identity unstable")
	}
	w, _ = onlineMap(j, strings.Repeat("y", 43), time.Now())
	if w.JobID == v.JobID {
		t.Fatal("identity must be scoped to key")
	}
	j.State = "RUNNING"
	if _, ok = onlineMap(j, key, time.Now()); ok {
		t.Fatal("active record accepted")
	}
	j.State = "FAILED"
	j.Parts = nil
	v, ok = onlineMap(j, key, time.Now())
	if !ok || v.State != "failed" || v.Grams != nil || v.Meters != nil {
		t.Fatal("unknown material was not preserved")
	}
}

func TestOnlineProfileConsent(t *testing.T) {
	j := Job{ID: "j", SN: "p", State: "FINISH", Start: 1700000000, Last: 1700000180, Seconds: 180, Parts: []Material{{Type: "PLA", Grams: 12, Profile: "PLA Basic", Vendor: "Bambu Lab"}}}
	key := strings.Repeat("x", 43)
	a, _ := onlineMap(j, key, time.Now())
	b, _ := onlineMap(j, key, time.Now(), true)
	if a.Materials[0].Profile != "" || a.Materials[0].Vendor != "" || b.Materials[0].Profile != "PLA Basic" || b.Materials[0].Vendor != "Bambu Lab" || a.JobID != b.JobID {
		t.Fatal("profile consent or stable identity failed")
	}
}

func TestOnlineRunningPrints(t *testing.T) {
	key := strings.Repeat("x", 43)
	at := time.Unix(1700000000, 0)
	job := func(id, state string, silent int64) Job {
		return Job{ID: id, SN: "printer-secret", Name: "personal-model", State: state, Start: at.Unix() - 4000, Seconds: 1000, Last: at.Unix() - silent}
	}
	jobs := []Job{job("private-run", "RUNNING", 10), job("pause", "PAUSE", 60), job("done", "FINISH", 5), job("lost", "RUNNING", 3600)}
	sent := map[string]onlineBeat{"gone": {at, "running"}}
	got := onlineRunning(jobs, key, sent, at)
	if len(got) != 2 || len(sent) != 0 {
		t.Fatal(got, sent)
	}
	done := jobs[0]
	done.State = "FINISH"
	final, ok := onlineMap(done, key, at)
	if !ok || final.JobID != got[0].JobID || final.PrinterID != got[0].PrinterID {
		t.Fatal("running and finished print must share their identity")
	}
	b, _ := json.Marshal(got)
	for _, secret := range []string{"printer-secret", "personal-model", "private-run", key} {
		if strings.Contains(string(b), secret) {
			t.Fatal("private field leaked")
		}
	}
	if got[0].State != "running" || got[1].State != "paused" || got[0].Seconds != 1010 || got[1].Seconds != 1000 || got[0].StartedAt.Unix() != jobs[0].Start {
		t.Fatal("live print time wrong", got)
	}
	for _, p := range got {
		sent[p.JobID] = onlineBeat{at, p.State}
	}
	for i := range jobs {
		jobs[i].Last += 240
	}
	if n := len(onlineRunning(jobs, key, sent, at.Add(4*time.Minute))); n != 0 {
		t.Fatal("reported too often", n)
	}
	// A pause is reported at once, a silent printer no longer counts.
	jobs[0].State, jobs[0].Last, jobs[1].Last = "PAUSE", at.Unix()+60, at.Unix()+60
	if got = onlineRunning(jobs, key, sent, at.Add(time.Minute)); len(got) != 1 || got[0].State != "paused" {
		t.Fatal("pause not reported", got)
	}
	jobs[0].State = "RUNNING"
	if state, seconds := onlineRunState(jobs[0], at.Add(5*time.Minute)); state != "silent" || seconds != 1000 {
		t.Fatal("silent printer must not count", state, seconds)
	}
	jobs[0].Last, jobs[1].Last = at.Unix()+300, at.Unix()+300
	if n := len(onlineRunning(jobs, key, sent, at.Add(5*time.Minute))); n != 2 {
		t.Fatal("sign of life missing", n)
	}
}

type onlineReply struct {
	code int
	seen []*http.Request
}

func (r *onlineReply) RoundTrip(q *http.Request) (*http.Response, error) {
	r.seen = append(r.seen, q)
	return &http.Response{StatusCode: r.code, Body: io.NopCloser(strings.NewReader("{}")), Header: http.Header{}, Request: q}, nil
}

func TestOnlineLiveAndOutdated(t *testing.T) {
	oldClient, oldSent, oldPause, oldVersion := onlineClient, onlineLiveSent, onlineLivePause, onlineVersion
	defer func() {
		onlineClient, onlineLiveSent, onlineLivePause, onlineVersion = oldClient, oldSent, oldPause, oldVersion
	}()
	reply := &onlineReply{code: 200}
	onlineClient, onlineLiveSent, onlineLivePause, onlineVersion = &http.Client{Transport: reply}, map[string]onlineBeat{}, time.Time{}, "0.8.0"
	key, at := strings.Repeat("x", 43), time.Unix(1700000000, 0)
	jobs := []Job{{ID: "a", SN: "p", State: "RUNNING", Start: at.Unix() - 60, Last: at.Unix()}}
	onlineLive(context.Background(), key, jobs, at)
	onlineLive(context.Background(), key, jobs, at.Add(time.Minute))
	if len(reply.seen) != 1 || reply.seen[0].URL.String() != onlineLiveEndpoint || reply.seen[0].Header.Get("X-ItzStats-Version") != "0.8.0" {
		t.Fatal("start must be reported exactly once", len(reply.seen))
	}
	// A server without this function is asked again only after an hour.
	reply.code, onlineLiveSent = 404, map[string]onlineBeat{}
	onlineLive(context.Background(), key, jobs, at)
	onlineLive(context.Background(), key, jobs, at.Add(5*time.Minute))
	if len(reply.seen) != 2 || len(onlineLiveSent) != 0 {
		t.Fatal("missing pause", len(reply.seen))
	}
	reply.code = 426
	if e := onlineSend(context.Background(), key, []onlineJob{}); e != errOnlineOutdated {
		t.Fatal(e)
	}
}

func TestOnlineUnclearEnd(t *testing.T) {
	key, at := strings.Repeat("x", 43), time.Unix(1700000000, 0)
	for state, want := range map[string]string{"UNKNOWN": "unclear", "IDLE": "unclear", "FINISH": "completed", "FAILED": "failed", "PAUSE": "", "PREPARE": "", "": ""} {
		v, ok := onlineMap(Job{ID: "a", SN: "p", State: state, Start: at.Unix() - 600, Last: at.Unix(), Seconds: 500, Partial: true}, key, at)
		if ok != (want != "") || v.State != want || (ok && v.Duration != 500) {
			t.Fatal(state, v.State, ok)
		}
	}
	old := onlineUnclear
	client := onlineClient
	defer func() { onlineUnclear, onlineClient = old, client }()
	for body, want := range map[string]bool{`{"accepted":0,"protocol":2}`: false, `{"accepted":0,"protocol":2,"unclear":true}`: true} {
		onlineClient = &http.Client{Transport: onlineBody(body)}
		if e := onlineSend(context.Background(), key, []onlineJob{}); e != nil || onlineUnclear != want {
			t.Fatal(body, e, onlineUnclear)
		}
	}
}

type onlineBody string

func (b onlineBody) RoundTrip(q *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(b))), Header: http.Header{}, Request: q}, nil
}

// A connection that dies silently must not take the following attempts down with it.
func TestOnlineSurvivesSilentConnection(t *testing.T) {
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	s.EnableHTTP2 = true
	s.StartTLS()
	defer s.Close()
	defer s.CloseClientConnections()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	var epoch atomic.Int64
	go func() {
		for {
			a, e := l.Accept()
			if e != nil {
				return
			}
			b, e := net.Dial("tcp", s.Listener.Addr().String())
			if e != nil {
				return
			}
			mine := epoch.Load()
			pipe := func(from, to net.Conn) {
				buf := make([]byte, 32768)
				for {
					n, e := from.Read(buf)
					if e != nil {
						to.Close()
						return
					}
					if epoch.Load() == mine {
						to.Write(buf[:n])
					}
				}
			}
			go pipe(a, b)
			go pipe(b, a)
		}
	}()
	transport := onlineTransport()
	transport.TLSClientConfig = s.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	c := &http.Client{Transport: transport, Timeout: 2 * time.Second}
	for i := 0; i < 3; i++ {
		r, e := c.Get("https://" + l.Addr().String())
		if e != nil {
			t.Fatal(i, e)
		}
		r.Body.Close()
		epoch.Add(1)
	}
}
