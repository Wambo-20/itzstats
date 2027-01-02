package main

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

type medalServer struct {
	takes bool
	code  int
	sent  []string
}

func (s *medalServer) RoundTrip(q *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(q.Body)
	code, reply := 200, `{"accepted":0,"protocol":2}`
	if s.takes {
		reply = `{"accepted":0,"protocol":2,"medals":true}`
	}
	if q.URL.Path == "/v1/medals" {
		if q.Method != "PUT" || !strings.HasPrefix(q.Header.Get("Authorization"), "Bearer ") {
			panic("unexpected request")
		}
		s.sent, code, reply = append(s.sent, string(body)), s.code, ""
	}
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(reply)), Header: http.Header{}, Request: q}, nil
}

func TestOnlineMedalsOnlyNumberAndTime(t *testing.T) {
	at := time.Date(2027, 3, 1, 15, 0, 0, 0, berlin)
	jobs := []Job{}
	for i := 0; i < 120; i++ {
		j := doneAt(at.AddDate(0, 0, i), "Geheimer Name")
		j.Parts = []Material{{Type: "PLA-S", Profile: "Wood Support", Color: "#FFFFFF", Grams: 30, Meters: 10}}
		jobs = append(jobs, j)
	}
	list := onlineMedals(jobs, at.AddDate(1, 0, 0))
	if len(list) == 0 {
		t.Fatal("no medal")
	}
	for i, m := range list {
		if m.ID < 83 || m.ID > 112 || m.At < at.Unix() || i > 0 && list[i-1].ID >= m.ID {
			t.Fatal(list)
		}
	}
	if got := string(encode(list[0])); strings.Count(got, ":") != 2 || !strings.Contains(got, `"id"`) || !strings.Contains(got, `"at"`) {
		t.Fatal("more than number and time", got)
	}
}

func TestOnlineMedalsSentOnlyWhenTakenAndChanged(t *testing.T) {
	oldDB, oldClient, oldTakes := db, onlineClient, onlineTakesMedals
	defer func() { db, onlineClient, onlineTakesMedals = oldDB, oldClient, oldTakes }()
	var e error
	if db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil); e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	s := &medalServer{code: 503}
	onlineClient = &http.Client{Transport: s}
	key, ctx := strings.Repeat("x", 43), context.Background()
	now := time.Date(2027, 3, 2, 12, 0, 0, 0, berlin)
	one := []onlineMedal{{83, 1803909600}}
	tell := func(list []onlineMedal, want int) {
		t.Helper()
		if e := onlineSend(ctx, key, []onlineJob{}); e != nil {
			t.Fatal(e)
		}
		onlineTellMedals(ctx, key, list, now)
		if len(s.sent) != want {
			t.Fatal(len(s.sent), "instead of", want, s.sent)
		}
	}
	tell(one, 0) // an older server hears nothing
	s.takes = true
	tell(nil, 0) // nothing earned yet
	tell(one, 1)
	s.code = 204
	tell(one, 2) // refused before, so once more
	tell(one, 2)
	if s.sent[1] != `{"medals":[{"id":83,"at":1803909600}]}` {
		t.Fatal(s.sent[1])
	}
	tell([]onlineMedal{}, 3) // its print was excluded
	if s.sent[2] != `{"medals":[]}` {
		t.Fatal(s.sent[2])
	}
	tell(one, 4)
	key = strings.Repeat("y", 43) // another account
	tell(one, 5)
	now = now.Add(23 * time.Hour)
	tell(one, 5)
	now = now.Add(time.Hour) // once a day without news
	tell(one, 6)
	tell(one, 6)
}
