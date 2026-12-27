package main

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestNozzleDetection(t *testing.T) {
	for raw, want := range map[string]string{"0.40": "0.4", "0.6 / 0.2 / 0.6": "0.2 / 0.6", "[0.4,0.6]": "0.4 / 0.6", "0": "", "NaN": "", "oops": "", "0.4 / 999": ""} {
		if got := nozzleSizes(raw); got != want {
			t.Fatalf("%q = %q want %q", raw, got, want)
		}
	}
	j := Job{}
	j.step(Packet{State: "RUNNING", Nozzle: "0.2"}, "a", 1)
	j.step(Packet{Nozzle: "0.6"}, "a", 2)
	j.step(Packet{State: "FINISH", Nozzle: "0.4"}, "a", 3)
	if j.Nozzle != "0.2 / 0.6" {
		t.Fatal(j.Nozzle)
	}
	j.setFileNozzle([]Material{{NozzlePlan: "0.6"}})
	if !j.NozzleConflict || j.NozzlePlan != "0.6" {
		t.Fatal(j)
	}
	j.step(Packet{State: "RUNNING", Nozzle: "0.8"}, "a", 4)
	if j.Nozzle != "0.8" || j.NozzlePlan != "" {
		t.Fatal(j)
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, _ := z.Create("Metadata/plate_1.gcode")
	io.WriteString(f, "; nozzle_diameter = 0.2,0.6\n")
	f, _ = z.Create("Metadata/plate_2.gcode")
	io.WriteString(f, "; nozzle_diameter = 0.8\n")
	z.Close()
	if n := fileNozzles(buf.Bytes(), Job{Plate: "plate_1"}); n != "0.2 / 0.6" {
		t.Fatal(n)
	}
	if n := fileNozzles(buf.Bytes(), Job{}); n != "" {
		t.Fatal(n)
	}
}
