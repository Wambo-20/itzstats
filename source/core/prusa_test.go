package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrusaStatus(t *testing.T) {
	var st prusaStatus
	if err := json.Unmarshal([]byte(`{"printer":{"state":"PRINTING"},"job":{"id":42,"progress":55.8,"time_remaining":121}}`), &st); err != nil {
		t.Fatal(err)
	}
	p, ok := prusaPacket(st)
	if !ok || p.State != "RUNNING" || p.Task != "42" || *p.Progress != 55 || *p.Remaining != 3 {
		t.Fatalf("%+v %v", p, ok)
	}
	st.Printer.State = "FINISHED"
	p, ok = prusaPacket(st)
	if !ok || p.State != "FINISH" {
		t.Fatal(p)
	}
	st.Job = nil
	st.Printer.State = "PRINTING"
	_, ok = prusaPacket(st)
	if ok {
		t.Fatal("missing job id accepted")
	}
	if prusaIdentity("XL123") == prusaIdentity("CORE123") || len(prusaIdentity("XL123")) != 24 {
		t.Fatal("identity")
	}
}
func TestPrusaMaterials(t *testing.T) {
	const gcode = "; filament used [mm] = 123.45, 6000, 0\n; filament used [g] = 0.39, 18.6, 0\n; filament_type = PLA;PETG;PLA\n; filament_colour = #112233;#abcdef;#ffffff\n"
	p, e := parsePrusaGcode(strings.NewReader(gcode))
	if e != nil || len(p) != 2 || p[0].Meters != 0.12345 || p[0].Grams != 0.39 || p[1].Type != "PETG" || p[1].Color != "#abcdef" {
		t.Fatalf("%+v %v", p, e)
	}
	for _, bad := range []string{"; filament used [mm] = 123", "; filament used [mm] = NaN\n; filament used [g] = 1", "; filament used [mm] = 10,20\n; filament used [g] = 1"} {
		if _, e := parsePrusaGcode(strings.NewReader(bad)); e == nil {
			t.Fatal("accepted", bad)
		}
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("X-Api-Key") != "test-key" {
			t.Error("wrong request")
		}
		if r.URL.Path == "/usb/model.gcode" {
			w.Write([]byte(gcode))
			return
		}
		http.Redirect(w, r, "https://example.invalid", 302)
	}))
	defer s.Close()
	c := newPrusaClient(strings.TrimPrefix(s.URL, "http://"), "test-key")
	var j prusaJob
	j.File.Refs.Download = "/usb/model.gcode"
	p, note := prusaReadMaterial(c, j)
	if len(p) != 2 {
		t.Fatal(note)
	}
	j.File.Refs.Download = "/usb/other.gcode"
	if p, _ := prusaReadMaterial(c, j); len(p) != 0 {
		t.Fatal("redirect accepted")
	}
	j.File.Refs.Download = "//example.invalid/model.gcode"
	if p, _ := prusaReadMaterial(c, j); len(p) != 0 {
		t.Fatal("external URL accepted")
	}
	j.File.Refs.Download = "/usb/model.bgcode"
	if p, _ := prusaReadMaterial(c, j); len(p) != 0 {
		t.Fatal("binary accepted without decoding")
	}
}
