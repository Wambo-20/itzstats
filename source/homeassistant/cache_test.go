package main

import (
	"archive/zip"
	"bytes"
	bolt "go.etcd.io/bbolt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheIdentity(t *testing.T) {
	var e error
	db, e = bolt.Open(filepath.Join(t.TempDir(), "cache.db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	c, e := cacheEntry(archive(), "Katze.3mf", now())
	if e != nil {
		t.Fatal(e)
	}
	if len(c.Plates) != 2 {
		t.Fatal(c)
	}
	if e = save("slicerCache", c.ID, c); e != nil {
		t.Fatal(e)
	}
	j := Job{Name: "Katze", Plate: "plate_2.gcode"}
	if p, _ := cached(j); len(p) != 0 {
		t.Fatal("Name alone assigned")
	}
	j.MD5 = c.MD5
	if p, _ := cached(j); len(p) != 2 || p[0].Grams != 12 {
		t.Fatal(p)
	}
	j.Plate = "plate_3"
	if p, _ := cached(j); len(p) != 0 {
		t.Fatal("Wrong plate assigned")
	}
	j.Plate = ""
	if p, _ := cached(j); len(p) != 0 {
		t.Fatal("Ambiguous plate")
	}
}
func TestCacheScanPersistsMetadataOnly(t *testing.T) {
	dir := t.TempDir()
	var e error
	db, e = bolt.Open(filepath.Join(dir, "cache.db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	file := filepath.Join(dir, "Katze.3mf")
	if e = os.WriteFile(file, archive(), 0600); e != nil {
		t.Fatal(e)
	}
	past := time.Now().Add(-3 * time.Second)
	os.Chtimes(file, past, past)
	scanCache([]string{dir}, map[string]fileStamp{})
	os.Remove(file)
	entries := rows[CacheEntry]("slicerCache")
	if len(entries) != 1 || len(entries[0].Plates) != 2 {
		t.Fatal(entries)
	}
}
func TestLateJobData(t *testing.T) {
	var j Job
	p := 0
	j.step(Packet{State: "RUNNING", Progress: &p}, "SN", 1)
	j.step(Packet{Name: "Katze", Plate: "Metadata/plate_2.gcode", Task: "432", Nozzle: "0.4"}, "SN", 2)
	j.step(Packet{State: "FINISH"}, "SN", 4)
	if j.Name != "Katze" || j.Plate != "Metadata/plate_2.gcode" || j.Task != "432" || j.Nozzle != "0.4" || j.Seconds != 3 {
		t.Fatal(j)
	}
}
func TestSingleWrongPlate(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("Metadata/slice_info.config")
	io.WriteString(f, `<config><plate><metadata key="index" value="2"/><filament used_m=".12" used_g=".38"/></plate></config>`)
	z.Close()
	if p, _ := usage(b.Bytes(), Job{Plate: "plate_1.gcode"}); len(p) > 0 {
		t.Fatal(p)
	}
	c, e := cacheEntry(b.Bytes(), "tiny.3mf", now())
	if e != nil || len(c.Plates["plate_2"]) != 1 {
		t.Fatal(c, e)
	}
}
func TestPredictionFromArchive(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("Metadata/slice_info.config")
	io.WriteString(f, `<config><plate><metadata key="index" value="1"/><metadata key="prediction" value="86400"/><filament used_m="71.7" used_g="217.28"/></plate></config>`)
	z.Close()
	c, e := cacheEntry(b.Bytes(), "Sample_Model_Plate 1.gcode - Kopie.3mf", now())
	if e != nil || c.Prediction["plate_1"] != 86400 || c.Plates["plate_1"][0].Grams != 217.28 {
		t.Fatal(c, e)
	}
}
