package main

import (
	"archive/zip"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type CacheEntry struct {
	ID, Name, MD5 string
	Time          int64
	Plates        map[string][]Material
	Prediction    map[string]int64
}

func validMD5(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 16 && strings.Trim(s, "0") != ""
}

// Only keep metadata, never copy the model or the G-code into the database.
func cacheEntry(data []byte, name string, t int64) (CacheEntry, error) {
	c := CacheEntry{Name: filepath.Base(name), Time: t, Plates: map[string][]Material{}, Prediction: map[string]int64{}}
	h := sha256.Sum256(data)
	c.ID = hex.EncodeToString(h[:])
	m := md5.Sum(data)
	c.MD5 = hex.EncodeToString(m[:])
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return c, e
	}
	plates := map[string]bool{}
	for _, f := range z.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".gcode") {
			if p := plateRE.FindString(strings.ToLower(f.Name)); p != "" {
				plates[p] = true
 if c.Prediction[p]==0 {if r,e:=f.Open();e==nil{b,_:=io.ReadAll(io.LimitReader(r,128<<10));r.Close();if pred:=headerPlan(b);pred>0{c.Prediction[p]=pred}}}
			}
		}
		if strings.EqualFold(f.Name, "Metadata/slice_info.config") {
			r, e := f.Open()
			if e != nil {
				continue
			}
			var doc struct {
				Plates []struct {
					Meta []struct {
						Key   string `xml:"key,attr"`
						Value string `xml:"value,attr"`
					} `xml:"metadata"`
				} `xml:"plate"`
			}
			e = xml.NewDecoder(io.LimitReader(r, 4<<20)).Decode(&doc)
			r.Close()
			if e == nil {
				for i, p := range doc.Plates {
					idx := fmt.Sprint(i + 1)
					var predicted int64
					for _, m := range p.Meta {
						if m.Key == "index" {
							idx = m.Value
						}
						if m.Key == "prediction" {
							predicted, _ = strconv.ParseInt(m.Value, 10, 64)
						}
					}
					if valid := plateRE.FindString("plate_" + idx); valid == "plate_"+idx {
						plates[valid] = true
						if predicted > 0 && predicted < 14*86400 {
							c.Prediction[valid] = predicted
						}
					}
				}
			}
		}
	}
	for p := range plates {
		if a, _ := usage(data, Job{Plate: p}); len(a) > 0 {
			if a[0].MakerWorld==nil{a[0].MakerWorld=makerWorldMetadata(z)}
 c.Plates[p] = a
		}
	}
	if len(c.Plates) == 0 {
		return c, fmt.Errorf("Keine Verbrauchsdaten")
	}
	return c, nil
}
func cacheParts(c CacheEntry, j Job) []Material {
	p := plateName(j)
	if p != "" {
		return c.Plates[p]
	}
	if len(c.Plates) == 1 {
		for _, a := range c.Plates {
			return a
		}
	}
	return nil
}

var copySuffix = regexp.MustCompile(`(?i)(?:[ _-]+(?:kopie|copy)(?:[ _-]*\(\d+\))?|[ _-]*\(\d+\))$`)

func cacheName(s string) string {
	s = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".3mf")
	s = copySuffix.ReplaceAllString(s, "")
	return tokens(s)
}
func sameCacheName(c CacheEntry, j Job) bool {
	key := cacheName(c.Name)
	for _, v := range []string{j.Name, j.File} {
		x := cacheName(v)
		if len(x) < 4 || x == "druckauftrag" || tailPlate.ReplaceAllString(x, "") == "" {
			continue
		}
		if x == key {
			return true
		}
		// Only ignore a suffix if the job explicitly reports the matching plate.
		if n := jobPlate(j); n > 0 && sheet(key) == n && tailPlate.ReplaceAllString(key, "") == x {
			return true
		}
	}
	stem := strings.TrimSuffix(c.Name, filepath.Ext(c.Name))
	return storedTitleRank(copySuffix.ReplaceAllString(stem, ""), j) > 0
}
// Extra runtime (preparation, calibration) is more common than a much shorter
// print. Cap the short-print allowance at half the planned runtime.
func tolerance(pred int64) int64 { return max(900, pred/4) }
func timeMatches(observed,pred int64) bool {
 if observed<=0||pred<=0{return false}
 if observed>=pred{return observed-pred<=tolerance(pred)}
 return pred-observed<=min(pred/2,max(300,pred*15/100))
}
func difference(a, b int64) int64 {
	if a > b {
		return a - b
	}
	return b - a
}
func plausibleTime(j Job, pred int64) bool {
	if pred <= 0 || j.Seconds <= 0 || j.Last <= j.Start {
		return false
	}
	if !timeMatches(j.Seconds, pred) {
		return false
	}
	// A partially observed print is useful only if the wall-clock observation also agrees.
	if j.Partial && !timeMatches(j.Last-j.Start, pred) {
		return false
	}
	return true
}
func cacheMatch(j Job, entries []CacheEntry) ([]Material, string, int64) {
	if validMD5(j.MD5) {
		for _, c := range entries {
			if strings.EqualFold(c.MD5, j.MD5) {
				if a := cacheParts(c, j); len(a) > 0 {
					pred:=cachePrediction(c,j)
 j.planned(a,pred,true)
 if j.State!="" {if why:=filePlanCheck(j,pred,true);why!=""{return nil,why,pred}}
 return a, "PC-Cache · Prüfsumme", pred
				}
			}
		}
		return nil, "PC-Cache · keine passende Prüfsumme", 0
	}
	plate := plateName(j)
	if plate == "" {
		return nil, "PC-Cache · Druckplatte unbekannt", 0
	}
	var found []Material
	var pred,rejected int64
	matches := 0
	for _, c := range entries {
		if !sameCacheName(c, j) || len(c.Plates[plate]) == 0 {
			continue
		}
		if n := sheet(cacheName(c.Name)); n > 0 && n != jobPlate(j) {
			continue
		}
		p := c.Prediction[plate]
		// A conflicting candidate without time metadata means we cannot disambiguate.
		if p <= 0 {
			return nil, "PC-Cache · Slicerzeit fehlt", 0
		}
		if active(j.State) {
			if j.Seconds > p+tolerance(p) {
				continue
			}
		} else if j.State == "FAILED" {
			if filePlanCheck(j, p, false) != "" {
				continue
			}
		} else if j.State != "FINISH" || !plausibleTime(j, p) {
 if j.State=="FINISH"{rejected=p}
			continue
		}
		found = c.Plates[plate]
		pred = p
		matches++
	}
	if matches > 1 {
		return nil, "PC-Cache · mehrere passende Dateien", 0
	}
	if matches == 0 {
 if rejected>0{return nil,filePlanCheck(j,rejected,false),rejected}
		return nil, "PC-Cache · Name, Platte oder Druckzeit passen nicht", 0
	}
	if active(j.State) {
		j.planned(found, pred, false)
		return nil, "PC-Cache · Druckdatei gefunden, Verbrauch zählt nach dem Druckende", pred
	}
	return found, "PC-Cache · Name, Platte und Zeit plausibel (Schätzung)", pred
}
func cached(j Job) ([]Material, string) {
	a, n, pred := cacheMatch(j, rows[CacheEntry]("slicerCache"))
	return a, withPlan(n,pred)
}
func extractWithCache(d Device, code string, j Job) ([]Material, string, string) {
	a0,cn:=cached(j);if len(a0)>0{return a0,cn,"ok"}
 a,n,k:=extract(d,code,j)
	if len(a) > 0 {
		return a, n, k
	}
	if strings.Contains(cn,"Datei abgelehnt"){return nil,cn,k}
 return nil, n + " · PC-Cache ohne sichere Zuordnung", k
}
func cacheList(j Job) []CacheEntry {
	out := []CacheEntry{}
	for _, c := range rows[CacheEntry]("slicerCache") {
		if a := cacheParts(c, j); len(a) > 0 {
			p := plateName(j)
			if p == "" {
				for k := range c.Plates {
					p = k
				}
			}
			c.Plates = map[string][]Material{p: a}
			c.Prediction = map[string]int64{p: c.Prediction[p]}
			out = append(out, c)
		}
	}
	sort.Slice(out, func(a, b int) bool {
		x, y := rank(out[a].Name, j), rank(out[b].Name, j)
		if x != y {
			return x > y
		}
		return out[a].Time > out[b].Time
	})
	return out
}

type fileStamp struct {
	size     int64
	modified int64
}

func scanCache(dirs []string, seen map[string]fileStamp) {
	cutoff := time.Now().Add(-14 * 24 * time.Hour).Unix()
	remaining := 50
	budget := int64(128 << 20)
	visited := 0
	for _, dir := range dirs {
		filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return nil
			}
			visited++
			if visited > 20000 || remaining <= 0 || budget <= 0 {
				return filepath.SkipAll
			}
			if d.IsDir() {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(strings.ToLower(d.Name()), ".3mf") {
				return nil
			}
			info, e := d.Info()
			if e != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 96<<20 || info.ModTime().Unix() < cutoff {
				return nil
			}
			stamp := fileStamp{info.Size(), info.ModTime().UnixNano()}
			if seen[p] == stamp {
				return nil
			}
			if time.Since(info.ModTime()) < time.Second {
				return nil
			}
			if info.Size() > budget {
				return nil
			}
			remaining--
			budget -= info.Size()
			f, e := os.Open(p)
			if e != nil {
				return nil
			}
			data, e := io.ReadAll(io.LimitReader(f, stamp.size+1))
			f.Close()
			if e != nil || int64(len(data)) != stamp.size {
				return nil
			}
			after, e := os.Stat(p)
			if e != nil || after.Size() != stamp.size || after.ModTime().UnixNano() != stamp.modified {
				return nil
			}
			c, e := cacheEntry(data, d.Name(), info.ModTime().Unix())
			if e == nil {
				if save("slicerCache", c.ID, c) == nil {
					seen[p] = stamp
				}
			}
			// Invalid/incomplete archives will be reconsidered if changed.
			if e != nil {
				seen[p] = stamp
			}
			return nil
		})
	}
	entries := rows[CacheEntry]("slicerCache")
	sort.Slice(entries, func(a, b int) bool { return entries[a].Time > entries[b].Time })
	for i, c := range entries {
		if i >= 500 || c.Time < cutoff {
			save("slicerCache", c.ID, nil)
		}
	}
	if len(seen) > 10000 {
		clear(seen)
	}
}
func cacheLoop(root string, stop <-chan struct{}) {
	folder := filepath.Join(root, "Slicer-Import")
	os.MkdirAll(folder, 0700)
	dirs := []string{folder, filepath.Join(os.TempDir(), "bamboo_model")}
	if app := os.Getenv("APPDATA"); app != "" {
		for _, dir := range []string{"BambuStudio", "OrcaSlicer"} {
			for _, sub := range []string{"cache", "temp", "tmp"} {
				dirs = append(dirs, filepath.Join(app, dir, sub))
			}
		}
	}
	seen := map[string]fileStamp{}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		default:
		}
		scanCache(dirs, seen)
		entries := rows[CacheEntry]("slicerCache")
		for _, previous := range rows[Job]("jobs") {
   if strings.HasPrefix(previous.SN,"PRUSA")||strings.HasPrefix(previous.SN,"MOON")||strings.HasPrefix(previous.SN,"CREAL"){continue}
			if strings.HasPrefix(previous.SN, "MOON") || strings.HasPrefix(previous.SN, "PRUSA") {
				continue
			}
			if (previous.State=="FAILED"&&previous.LossPlanGrams>0&&!usageMissing(previous))||(len(previous.Parts) > 0 && previous.NozzlePlan!="" && jobMakerWorld(previous)!=nil) || (!active(previous.State) && previous.State != "FINISH" && previous.State!="FAILED") || now()-previous.Last > 14*86400 {
				continue
			}
			mu.Lock()
			j := readJob(previous.ID)
			if w := fleet[j.SN]; w != nil && w.job.ID == j.ID {
				j = w.job
			}
			if j.State=="FAILED" && usageMissing(j) {
 if a,n,p:=cacheMatch(j,entries);len(a)>0{j.LossParts,j.Note,j.CachePlan=a,n,p;_ = save("jobs",j.ID,j);if w:=fleet[j.SN];w!=nil&&w.job.ID==j.ID{w.job=j}}
 }
			if j.ID!="" && j.State=="FAILED" && j.LossPlanGrams==0 {
 if g:=confirmedLossPlan(j,entries);g>0{j.LossPlanGrams=g;_ = save("jobs",j.ID,j);if w:=fleet[j.SN];w!=nil&&w.job.ID==j.ID{w.job=j}}
 } else if j.ID!="" && len(j.Parts)>0 && (j.NozzlePlan==""||jobMakerWorld(j)==nil) && j.State=="FINISH" {
    if a,_,_:=cacheMatch(j,entries);len(a)>0 {
     beforeNozzle,beforeMW:=j.NozzlePlan,jobMakerWorld(j)
 j.setFileNozzle(a)
     if (j.NozzlePlan!=beforeNozzle||(beforeMW==nil&&jobMakerWorld(j)!=nil))&&save("jobs",j.ID,j)==nil {if w:=fleet[j.SN];w!=nil&&w.job.ID==j.ID{w.job=j}}
    }
   } else if j.ID != "" && len(j.Parts) == 0 && (active(j.State) || j.State == "FINISH") {
				var run []Material
				j.planSink = &run
				a, n, p := cacheMatch(j, entries)
				j.planSink = nil
				changed := j.CacheNote != n || j.CachePlan != p
				if len(j.RunParts) == 0 && len(run) > 0 {
					j.RunParts, changed = run, true
				}
				j.CacheNote = n
				j.CachePlan = p
				if j.State == "FINISH" && len(a) > 0 {
					j.Parts = a
 j.setFileNozzle(a)
					j.Note = n
					changed = true
				}
				if changed {
					if save("jobs", j.ID, j) == nil {
						if w := fleet[j.SN]; w != nil && w.job.ID == j.ID {
							w.job = j
						}
					}
				}
			}
			mu.Unlock()
		}
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
	}
}

var planHeader = regexp.MustCompile("(?im)^;\\s*(?:total estimated time|estimated printing time(?:\\s*\\(normal mode\\))?|estimated print time|total printing time)\\s*[:=]\\s*([^\\r\\n;]+)")
var planUnits = regexp.MustCompile("(?i)([0-9]+)\\s*([dhms])")
var planNote = regexp.MustCompile(" · Slicerzeit ([0-9]+) s$")
func headerPlan(data []byte) int64 {
 m:=planHeader.FindSubmatch(data);if len(m)<2{return 0}
 raw:=strings.TrimSpace(string(m[1]));var seconds int64
 for _,p:=range planUnits.FindAllStringSubmatch(raw,-1){
  n,e:=strconv.ParseInt(p[1],10,64);if e!=nil||n>14*86400{return 0}
  factor:=map[string]int64{"d":86400,"h":3600,"m":60,"s":1}[strings.ToLower(p[2])]
  seconds+=n*factor
 }
 if strings.TrimSpace(planUnits.ReplaceAllString(raw,""))!=""||seconds<=0||seconds>=14*86400{return 0}
 return seconds
}
func cachePrediction(c CacheEntry,j Job) int64{
 if p:=plateName(j);p!=""{return c.Prediction[p]}
 if len(c.Plates)==1{for p:=range c.Plates{return c.Prediction[p]}}
 return 0
}
func withPlan(note string,pred int64)string{
 if pred>0{return fmt.Sprintf("%s · Slicerzeit %d s",note,pred)}
 return note
}
func planFromNote(note string)int64{
 m:=planNote.FindStringSubmatch(note);if len(m)!=2{return 0}
 p,_:=strconv.ParseInt(m[1],10,64);return p
}
// Never attach a name-only file without a matching plan; partial recordings
// also need a matching observed wall-clock interval. An exact content hash
// identifies the file even when the time differs; assessPrint separately
// marks the job as unverified for rankings.
func filePlanCheck(j Job,pred int64,hash bool)string{
 if active(j.State){return "Druckdatei gefunden, Verbrauch zählt nach dem Druckende"}
 if j.State=="FAILED"{
  if lossDone(j)<=0{return "Abbruch vor dem ersten Fortschritt"}
  if !hash&&(pred<=0||!plausibleLoss(j,pred)){return "Abbruch · Druckzeit und Fortschritt passen nicht zur Datei"}
  return ""
 }
 if j.State!="FINISH"{return "Druck nicht erfolgreich abgeschlossen"}
 if pred<=0{if hash{return ""};return "Datei abgelehnt: Slicerzeit fehlt"}
 if !hash&&!plausibleTime(j,pred){return fmt.Sprintf("Datei abgelehnt: Plan %d min, erfasst %d min; Druckzeit passt nicht",pred/60,j.Seconds/60)}
 return ""
}
