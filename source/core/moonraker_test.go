package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMoonHistory(t *testing.T) {
	var h moonHistory
	if e := json.Unmarshal([]byte(`{"job_id":"000001","filename":"cat.gcode","status":"completed","start_time":1700000000.1,"end_time":1700000600.1,"print_duration":550.1,"filament_used":123.45,"metadata":{"filament_total":120,"filament_weight_total":0.38,"filament_type":"PLA","filament_colors":["#123456"]}}`), &h); e != nil {
		t.Fatal(e)
	}
	d := Device{SN: "MOON0123456789abcdef0123", HistorySince: 1700000000}
	j, ok := moonJob(d, h, moonStatus{}, 1700000700)
	if !ok || j.State != "FINISH" || j.Seconds != 550 || len(j.Parts) != 1 || j.Parts[0].Meters != 0.12345 || j.Parts[0].Grams != 0.38 || j.Parts[0].Color != "#123456" {
		t.Fatalf("%+v %v", j, ok)
	}
	k, _ := moonJob(d, h, moonStatus{}, 1700000800)
	if j.ID != k.ID {
		t.Fatal("unstable ID")
	}
	h.Metadata.Colors = []string{"#ffffff", "#000000"}
	k, _ = moonJob(d, h, moonStatus{}, 1700000800)
	if k.Parts[0].Color != "" || k.Parts[0].Type != "Unbekannt / gemischt" {
		t.Fatal("misattributed multicolor")
	}
	h.Status = "cancelled"
	k, _ = moonJob(d, h, moonStatus{}, 1700000800)
	if k.State != "FAILED" || len(k.Parts) != 0 {
		t.Fatal("counted failed material")
	}
	h.Start = 1699999999
	if _, ok = moonJob(d, h, moonStatus{}, 1700000800); ok {
		t.Fatal("imported pre-pair job")
	}
}
func TestMoonLiveDuration(t *testing.T) {
	d := Device{SN: "MOON0123456789abcdef0123", HistorySince: 1700000000}
	h := moonHistory{ID: "000002", Filename: "cat.gcode", Status: "in_progress", Start: 1700000000}
	var st moonStatus
	if e := json.Unmarshal([]byte(`{"result":{"status":{"print_stats":{"state":"printing","filename":"cat.gcode","print_duration":1234.5}}}}`), &st); e != nil {
		t.Fatal(e)
	}
	if j, ok := moonJob(d, h, st, 1700002000); !ok || j.State != "RUNNING" || j.Seconds != 1234 {
		t.Fatalf("laufende Druckzeit fehlt: %+v", j)
	}
	st.Result.Status.Print.Filename = "dog.gcode"
	if j, _ := moonJob(d, h, st, 1700002000); j.Seconds != 0 {
		t.Fatal("Zeit eines anderen Drucks übernommen")
	}
}
func TestMoonAPI(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("X-Api-Key") != "test-key" {
			t.Error("wrong request")
		}
		switch r.URL.Path {
		case "/printer/objects/query":
			w.Write([]byte(`{"result":{"status":{"print_stats":{"state":"printing","filename":"cat.gcode"},"virtual_sdcard":{"progress":0.42},"webhooks":{"state":"ready"}}}}`))
		case "/server/history/list":
			if r.URL.Query().Get("since") != "1700000000" {
				t.Error("since missing")
			}
			w.Write([]byte(`{"result":{"count":0,"jobs":[]}}`))
		default:
			http.Error(w, "bad", 404)
		}
	}))
	defer s.Close()
	c := newPrusaClient(strings.TrimPrefix(s.URL, "http://"), "test-key")
	st, e := moonReadStatus(c)
	if e != nil || st.Result.Status.SD.Progress != 0.42 {
		t.Fatal(st, e)
	}
	jobs, e := moonReadHistory(c, 1700000000, 0, 40)
	if e != nil || len(jobs) != 0 {
		t.Fatal(jobs, e)
	}
}

// Klipper keeps its own history, so an outage of any length costs nothing.
func TestMoonrakerOutages(t *testing.T) {
	d := Device{SN: "MOON0123456789abcdef0123", HistorySince: outageBase}
	h := moonHistory{ID: "1", Filename: "a.gcode", Status: "completed", Start: float64(outageBase), End: float64(outageBase + 3600), Duration: 3500}
	if j, ok := moonJob(d, h, moonStatus{}, outageBase+7200); !ok || j.Partial || j.State != "FINISH" || j.Seconds != 3500 {
		t.Fatalf("%+v", j)
	}
}
