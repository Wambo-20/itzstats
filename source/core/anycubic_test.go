package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

// Erfundene Kennungen, Aufbau wie in der Auftragsliste.
const anycubicSample = `{"id":100000001,"taskid":100000001,"printer_id":200001,"gcode_name":"Beispielteil.3mf_temp/Beispielteil_plate(01).gcode","print_status":2,"reason":0,"pause":0,
"create_time":1798475315,"start_time":1798475315,"end_time":1798480174,"print_time":1485,"total_time":"24hour45min",
"settings":"{\"state\":\"printing\",\"print_time\":66,\"remain_time\":0,\"supplies_usage\":7511,\"progress\":100}",
"slice_param":"{\"filament_type\":\"PETG\",\"nozzle_diameter\":[0.4],\"paint_infos\":[{\"material_type\":\"PETG\",\"filament_used\":21.94,\"paint_color\":[255,127,50]}]}",
"slice_result":"{\"print_time\":\"1h 6m 46s\"}"}`

const anycubicNow = int64(1798490000)

func anycubicTest(t *testing.T, change map[string]any) Job {
	t.Helper()
	var m map[string]any
	if e := json.Unmarshal([]byte(anycubicSample), &m); e != nil {
		t.Fatal(e)
	}
	for k, v := range change {
		m[k] = v
	}
	list, e := anycubicOrders(encode([]any{m}))
	if e != nil || len(list) != 1 {
		t.Fatal(list, e)
	}
	j, ok := anycubicJob(anycubicIdentity("200001"), 0, list[0], anycubicNow)
	if !ok {
		t.Fatal("Auftrag abgelehnt")
	}
	return j
}
func near(a, b float64) bool { return math.Abs(a-b) < 0.02 }

func TestAnycubicFinished(t *testing.T) {
	j := anycubicTest(t, nil)
	if j.State != "FINISH" || j.Seconds != 66*60 || j.PreparationSeconds != 4859-66*60 || j.CachePlan != 4006 || j.Name != "Beispielteil_plate(01)" || j.NozzlePlan != "0.4" || j.Partial {
		t.Fatalf("%+v", j)
	}
	if len(j.Parts) != 1 || !near(j.Parts[0].Grams, 22.94) || !near(j.Parts[0].Meters, 7.511) || j.Parts[0].Color != "#FF7F32" {
		t.Fatalf("%+v", j.Parts)
	}
	if !serial.MatchString(j.SN) || !strings.HasSuffix(j.ID, "-"+j.SN) {
		t.Fatal(j.ID)
	}
	if state, why, _ := assessPrint(j, clock().AddDate(50, 0, 0)); state != "plausible" {
		t.Fatal(state, why)
	}
	// Objekt statt Text und Zahlen als Text ergeben denselben Auftrag.
	k := anycubicTest(t, map[string]any{"id": "100000001", "print_status": "2", "settings": map[string]any{"print_time": "66", "supplies_usage": "7511", "progress": 100}})
	if string(encode(j)) != string(encode(k)) {
		t.Fatalf("%s\n%s", encode(j), encode(k))
	}
}
func TestAnycubicFailed(t *testing.T) {
	stale := `{"print_time":433,"supplies_usage":0,"progress":100}`
	j := anycubicTest(t, map[string]any{"print_status": 3, "reason": 10601, "settings": stale, "end_time": 1798475375})
	if j.State != "FAILED" || j.Seconds != 0 || j.Progress != 0 || j.LossPlanGrams != 0 || len(j.Parts) != 0 || j.Note != "Anycubic · Vom Nutzer abgebrochen" {
		t.Fatalf("%+v", j)
	}
	j = anycubicTest(t, map[string]any{"print_status": 3, "reason": "Unknown reason", "settings": nil})
	if j.State != "FAILED" || j.Seconds != 0 {
		t.Fatalf("%+v", j)
	}
	j = anycubicTest(t, map[string]any{"print_status": 3, "settings": `{"print_time":30,"supplies_usage":3000,"progress":40}`})
	if j.Seconds != 1800 || j.LossProgress != 40 || !near(j.LossPlanGrams, 21.94) || len(j.Parts) != 0 {
		t.Fatalf("%+v", j)
	}
}
func TestAnycubicMaterial(t *testing.T) {
	two := `{"paint_infos":[{"material_type":"PLA","filament_used":7.57,"paint_color":[0,0,0]},{"material_type":"PETG","filament_used":0},{"material_type":"PLA","filament_used":22.96,"paint_color":[255,255,255]}]}`
	j := anycubicTest(t, map[string]any{"slice_param": two, "settings": `{"print_time":66,"supplies_usage":12092}`})
	if len(j.Parts) != 2 || !near(j.Parts[0].Meters+j.Parts[1].Meters, 12.092) || !near(j.Parts[0].Grams/j.Parts[1].Grams, 7.57/22.96) || !strings.Contains(j.Note, "geschätzt") {
		t.Fatalf("%+v", j)
	}
	j = anycubicTest(t, map[string]any{"start_time": 0, "slice_param": `{"filament_type":"PLA;PLA"}`})
	if j.Start != 1798475315 || len(j.Parts) != 1 || j.Parts[0].Type != "PLA" || j.Parts[0].Color != "" || !near(j.Parts[0].Grams, 22.40) {
		t.Fatalf("%+v", j)
	}
	for _, kind := range []string{"PLA;PETG", "PLA-CF", ""} {
		j = anycubicTest(t, map[string]any{"slice_param": map[string]any{"filament_type": kind}})
		if len(j.Parts) != 1 || j.Parts[0].Grams != 0 || !near(j.Parts[0].Meters, 7.511) {
			t.Fatalf("%s %+v", kind, j.Parts)
		}
	}
	j = anycubicTest(t, map[string]any{"settings": `{"print_time":66,"supplies_usage":0}`})
	if len(j.Parts) != 1 || !near(j.Parts[0].Grams, 21.94) || !strings.Contains(j.Note, "laut Slicer") {
		t.Fatalf("%+v", j)
	}
	j = anycubicTest(t, map[string]any{"settings": nil, "slice_param": "kaputt", "slice_result": "{"})
	if j.State != "FINISH" || !j.Partial || len(j.Parts) != 0 {
		t.Fatalf("%+v", j)
	}
}
func TestAnycubicRunning(t *testing.T) {
	// S1 Max meldet unterwegs Sekunden statt Minuten; mehr als die verstrichene Zeit zählt nie.
	j := anycubicTest(t, map[string]any{"print_status": 1, "end_time": 0, "settings": `{"print_time":14000,"remain_time":20,"supplies_usage":900,"progress":42}`})
	if j.State != "RUNNING" || j.Progress != 42 || j.Remaining != 20 || j.Seconds != anycubicNow-j.Start || len(j.Parts) != 0 {
		t.Fatalf("%+v", j)
	}
	if done := anycubicTest(t, nil); done.ID != j.ID {
		t.Fatal("Kennung ändert sich")
	}
	if j = anycubicTest(t, map[string]any{"print_status": 1, "pause": 1}); j.State != "PAUSE" {
		t.Fatal(j.State)
	}
	if j = anycubicTest(t, map[string]any{"print_status": 6}); j.State != "PREPARE" || j.Seconds != 0 || j.Progress != 0 {
		t.Fatalf("%+v", j)
	}
}
func TestAnycubicRejected(t *testing.T) {
	list, e := anycubicOrders([]byte(`["defekt",{"id":1},null,{"id":-1,"printer_id":200001,"print_status":2,"create_time":1798475315},{"id":5,"printer_id":200001,"print_status":0,"create_time":1798475315},{"id":6,"printer_id":9,"print_status":2,"create_time":1798475315},{"id":7,"printer_id":200001,"print_status":2,"create_time":1798475315}]`))
	if e != nil || len(list) != 4 {
		t.Fatal(list, e)
	}
	for _, o := range list {
		since := int64(0)
		if o.ID == "7" {
			since = 1798475316 // vor der Einrichtung
		}
		if j, ok := anycubicJob(anycubicIdentity("200001"), since, o, anycubicNow); ok {
			t.Fatalf("%+v", j)
		}
	}
	if _, e = anycubicOrders([]byte(`{"code":0}`)); e == nil {
		t.Fatal("Fehlerantwort angenommen")
	}
}
