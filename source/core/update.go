package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	bolt "go.etcd.io/bbolt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func backup(root string) error {
	dst := filepath.Join(root, "Vor-0.3.7.db")
	if s, e := os.Stat(dst); e == nil {
		if s.Size() > 0 {
			return nil
		}
		return fmt.Errorf("Sicherung ist leer")
	}
	tmp, err := os.CreateTemp(root, "Sicherung*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	e := db.View(func(t *bolt.Tx) error { _, e := t.WriteTo(tmp); return e })
	if e == nil {
		e = tmp.Sync()
	}
	ce := tmp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(tmp.Name(), dst)
}
func readJob(id string) (j Job) {
	db.View(func(t *bolt.Tx) error {
		if b := t.Bucket([]byte("jobs")); b != nil {
			json.Unmarshal(b.Get([]byte(id)), &j)
		}
		return nil
	})
	return
}
func amend(id string, parts []Material, note string, manual bool) error {
	mu.Lock()
	defer mu.Unlock()
	j := readJob(id)
	if j.ID == "" || j.State != "FINISH" {
		return fmt.Errorf("Kein abgeschlossener Auftrag")
	}
	if len(j.Parts) > 0 && !manual {
		return fmt.Errorf("Verbrauch wurde bereits erfasst")
	}
	j.Parts = parts
 j.setFileNozzle(parts)
	j.Note = note
 if pred:=planFromNote(note);pred>0{j.CachePlan=pred}
	if e := save("jobs", j.ID, j); e != nil {
		return e
	}
	if w := fleet[j.SN]; w != nil && w.job.ID == id {
		w.job = j
	}
	return nil
}
func supplement(d Device) error {
	g, _ := strconv.ParseFloat(strings.ReplaceAll(d.IP, ",", "."), 64)
	m, _ := strconv.ParseFloat(strings.ReplaceAll(d.Pin, ",", "."), 64)
	if !(g > 0 && g < 1e6 && m > 0 && m < 1e6) || len(d.Secret) > 60 {
		return fmt.Errorf("Bitte Gramm und Meter größer als null eingeben")
	}
	return amend(d.Name, []Material{{Grams: g, Meters: m, Type: strings.TrimSpace(d.Secret)}}, "Manuell aus dem Slicer", true)
}
func plateName(j Job) string {
	if n := jobPlate(j); n > 0 {
		return fmt.Sprintf("plate_%d", n)
	}
	return ""
}

var headerLine = regexp.MustCompile("(?im)^;\\s*(?:total )?filament (?:used|length|weight)\\s*\\[(mm|m|g)\\]\\s*[:=]\\s*([0-9., ;\\t]+)")

func header(data []byte) []Material {
	var g, m float64
 var seenG,seenM bool
	for _, row := range headerLine.FindAllSubmatch(data, -1) {
		v := 0.0
		for _, p := range strings.FieldsFunc(string(row[2]), func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' }) {
			n, e := strconv.ParseFloat(p, 64)
			if e != nil || n < 0 || math.IsNaN(n) {
				return nil
			}
			v += n
		}
		switch strings.ToLower(string(row[1])) {
		case "g":
 seenG=true
			g = v
		case "mm":
 seenM=true
			m = v / 1000
		case "m":
 seenM=true
			m = v
		}
	}
	if seenG&&seenM&&g==0&&m==0 {return zeroMaterial()}
 if (g > 0 || m > 0) && g < 1e6 && m < 1e6 {
		if parts:=headerFilamentParts(data,g,m);len(parts)>0{return tagFilament(parts,readFilamentMetadata(bytes.NewReader(data)))}
  return tagFilament([]Material{{Grams: g, Meters: m, Type: "G-Code"}},readFilamentMetadata(bytes.NewReader(data)))
	}
	return nil
}
func usage(data []byte, j Job) (result []Material, note string) {
 defer func(){result=fileFilamentProfiles(tagNozzle(result,fileNozzles(data,j)),data,j)}()
	plate := plateName(j)
	parts, e := parse3mf(data, plate)
	if e == nil {
 if explicitZero(parts){return parts,"3MF · kein Filament geplant"}
		var g, m float64
		for _, p := range parts {
			g += p.Grams
			m += p.Meters
		}
		if g > 0 && m > 0 {
			return parts, "3MF · Plattendaten"
		}
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, "3MF unvollständig oder ungültig"
	}
	files := []*zip.File{}
	var target *zip.File
	for _, f := range z.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".gcode") {
			files = append(files, f)
			if plate != "" && strings.EqualFold(plateRE.FindString(f.Name), plate) {
				target = f
			}
		}
	}
	if target == nil && len(files) == 1 && plate == "" {
		target = files[0]
	}
	if target != nil {
		if f, err := target.Open(); err == nil {
			defer f.Close()
			b, _ := io.ReadAll(io.LimitReader(f, 128<<10))
			if p := header(b); len(p) > 0 {
				if len(parts) == 1 && len(p)==1 {
					if parts[0].Meters == 0 {
						parts[0].Meters = p[0].Meters
					}
					if parts[0].Grams == 0 {
						parts[0].Grams = p[0].Grams
					}
					return parts, "3MF und G-Code"
				}
				if len(parts) == 0 {
					return p, "G-Code aus 3MF"
				}
			}
		}
	}
	if len(parts) > 0 {
		return parts, "3MF · unvollständige Angaben"
	}
	if target == nil && len(files) > 0 {
		return nil, "Druckplatte nicht eindeutig zugeordnet"
	}
	return nil, "3MF gelesen, aber keine Verbrauchswerte gefunden"
}
func day(t time.Time) int64 {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400
}
func series(jobs []Job, t time.Time) (int, int) {
 jobs=awardJobs(jobs,t)
	days := map[int64]bool{}
	for _, j := range jobs {
		if j.State == "FINISH" && j.Last > 0 && j.Last <= t.Unix() {
			days[day(time.Unix(j.Last, 0).In(t.Location()))] = true
		}
	}
	best := 0
	for k := range days {
		if !days[k-1] {
			n := 1
			for days[k+int64(n)] {
				n++
			}
			best = max(best, n)
		}
	}
	end := day(t)
	if !days[end] {
		end--
	}
	current := 0
	for days[end-int64(current)] {
		current++
	}
	return current, best
}
