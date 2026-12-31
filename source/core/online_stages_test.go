package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type toServer struct{ to *url.URL }

func (s toServer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = s.to.Scheme, s.to.Host
	return http.DefaultTransport.RoundTrip(r)
}

func stageCategory(list []Collection) *Category {
	for _, c := range list {
		for i, g := range c.Categories {
			if g.Key == "stage" {
				if c.Year != 0 {
					return nil
				}
				return &c.Categories[i]
			}
		}
	}
	return nil
}

func TestOnlineStagesStayHiddenUntilEarned(t *testing.T) {
	installation(t, "neu")
	reply := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"accepted":0,"protocol":2%s}`, reply)
	}))
	defer srv.Close()
	to, _ := url.Parse(srv.URL)
	old := onlineClient
	onlineClient = &http.Client{Transport: toServer{to}}
	defer func() { onlineClient = old }()
	sync := func(v string) {
		t.Helper()
		reply = v
		if e := onlineSend(context.Background(), strings.Repeat("x", 43), []onlineJob{}); e != nil {
			t.Fatal(e)
		}
	}
	at := time.Now().Unix() - 60
	now := time.Now()
	view := func() *Category { return stageCategory(withStages(collections(nil, now), earnedStages())) }
	prefs := ReminderPrefs{}
	var s NotificationState
	s.advance(nil, now, prefs, true)

	sync("")
	sync(`,"stages":[]`)
	if view() != nil {
		t.Fatal("stages shown before they were earned")
	}
	// Unknown distances, doubles and impossible dates are left out.
	sync(fmt.Sprintf(`,"stages":[{"km":400,"at":%d},{"km":100,"at":%d},{"km":100,"at":5},{"km":7,"at":5},{"km":1230,"at":0},{"km":2850,"at":%d}]`, at, at-10, at+9e6))
	g := view()
	if g == nil || len(g.Pins) != 2 || g.Pins[0].Goal != 100 || g.Pins[0].Date != at-10 || g.Pins[1].Name != "Höhe der Raumstation ISS" {
		t.Fatalf("%+v", g)
	}
	s.stages = earnedStages()
	fresh := s.advance(nil, now, prefs, false)
	if len(fresh) != 2 || fresh[0].Title != "Gemeinsame Reise · 100 km (Lebenswerk)" || fresh[0].Text != "Grenze zum Weltraum. Du hast mitgedruckt." {
		t.Fatalf("%+v", fresh)
	}
	if again := s.advance(nil, now, prefs, false); len(again) != 0 {
		t.Fatalf("announced twice: %+v", again)
	}
	if b, _ := json.Marshal(s); strings.Contains(string(b), "stages") {
		t.Fatal("stages stored twice")
	}
	// An older server does not know the field and must not take the medals away.
	sync("")
	if len(earnedStages()) != 2 {
		t.Fatal("stages lost")
	}
	sync(`,"stages":[]`)
	if view() != nil {
		t.Fatal("list of the server not taken over")
	}
}

func TestOnlineStageStories(t *testing.T) {
	quotes := storyQuotes()["stage"]
	if len(quotes) != len(stageNames) {
		t.Fatal("stage without text")
	}
	for km := range stageNames {
		if _, e := pinImage(fmt.Sprintf("stage-%d", km)); e != nil {
			t.Error(e)
		}
	}
	if _, e := pinImage("stage-7"); e == nil {
		t.Fatal("unknown stage")
	}
}
