package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	bolt "go.etcd.io/bbolt"
	"io"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Device struct {
	Name, IP, SN, Secret, Pin, FilePin, Brand, HardwareSerial, Port string
	HistorySince                                                    int64
}
type Material struct {
 MakerWorld *MakerWorldMetadata `json:",omitempty" xml:"-"`
 Profile string `json:",omitempty" xml:"-"`
 Vendor string `json:",omitempty" xml:"-"`
 PrusaPlan int64 `json:"-" xml:"-"`
 NozzlePlan string `json:",omitempty" xml:"-"`
	Type   string  `xml:"type,attr"`
	Color  string  `xml:"color,attr"`
	Grams  float64 `xml:"used_g,attr"`
	Meters float64 `xml:"used_m,attr"`
	ID     string  `xml:"id,attr"`
}
type Job struct {
 Imported bool `json:",omitempty"`
 MakerWorld *MakerWorldMetadata `json:",omitempty"`
 LossProgress int `json:",omitempty"`
 LossPlanGrams float64 `json:",omitempty"`
 LossParts []Material `json:",omitempty"`
 PersonalLabel string `json:",omitempty"`
 PreparationSeconds int64 `json:",omitempty"`
 NozzlePlan string `json:",omitempty"`
 NozzleConflict bool `json:",omitempty"`
	ID, SN, Name, State, Task, File, Plate, Nozzle, Note string
	Start, Last, Seconds                                 int64
	Progress                                             int
	Partial                                              bool
	MD5                                                  string
	LastFileCheckNote string `json:",omitempty"`
	LastFileCheckAt int64 `json:",omitempty"`
	CacheNote                                            string
	CachePlan                                            int64
	Remaining                                            int
	RemainingAt                                          int64
	Plausibility, PlausibilityReason                     string `json:",omitempty"`
	RankCandidate                                        bool `json:",omitempty"`
	Parts                                                []Material
	// What the file of a running print will use. Only for display: statistics, medals and
	// itzStats Online look at Parts, which are filled when the print has ended.
	RunParts []Material `json:",omitempty"`
	planSink *[]Material // receives RunParts while a file is being read
}
type Packet struct {
	State     string `json:"gcode_state"`
	Name      string `json:"subtask_name"`
	File      string `json:"gcode_file"`
	Plate     string `json:"param"`
	Task      string `json:"subtask_id"`
	Progress  *int   `json:"mc_percent"`
	Nozzle    string `json:"nozzle_diameter"`
	MD5       string `json:"md5"`
	Remaining *int   `json:"mc_remaining_time"`
}

var db *bolt.DB

func encode(v any) []byte { b, _ := json.Marshal(v); return b }
func save(bucket, key string, v any) error {
	if p, ok := v.(*Job); ok && p != nil {
		v = *p
	}
	if j, ok := v.(Job); ok && !active(j.State) && j.RunParts != nil {
		j.RunParts = nil
		v = j
	}
	e := db.Update(func(tx *bolt.Tx) error {
		b, e := tx.CreateBucketIfNotExists([]byte(bucket))
		if e != nil {
			return e
		}
		if v == nil {
			return b.Delete([]byte(key))
		}
		return b.Put([]byte(key), encode(v))
	})
	if j, ok := v.(Job); ok && e == nil && bucket == "jobs" {
		onlineNotice(j, encode(j))
	}
	return e
}
func rows[T any](bucket string) []T {
	out := []T{}
	db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucket))
		if b != nil {
			b.ForEach(func(_, data []byte) error {
				var v T
				if json.Unmarshal(data, &v) == nil {
					out = append(out, v)
				}
				return nil
			})
		}
		return nil
	})
	return out
}
func active(s string) bool { return s == "RUNNING" || s == "PAUSE" || s == "PREPARE" || s == "SLICING" }
func (j *Job) step(p Packet, sn string, now int64) bool {
	if p.State == "" && p.Progress == nil && p.File == "" && p.Name == "" && p.Plate == "" && p.Task == "" && p.Nozzle == "" && p.MD5 == "" && p.Remaining == nil {
		return false
	}
	if p.State == "" {
		p.State = j.State
	}
	if !active(j.State) {
		if !active(p.State) {
			return false
		}
		*j = Job{SN: sn, ID: fmt.Sprintf("%013d-%s", now, sn), Name: "Druckauftrag", Start: now, Last: now, Partial: p.Progress == nil || *p.Progress > 0}
	}
	if now-j.Last > outageLimit {
		j.Partial = true
	} else if now > j.Last && j.State == "RUNNING" {
		j.Seconds += now - j.Last
	} else if now > j.Last && j.State == "PREPARE" {
		j.PreparationSeconds += now - j.Last
	}
	if p.Name != "" {
		j.Name = p.Name
	} else if p.File != "" && j.Name == "Druckauftrag" {
		j.Name = path.Base(p.File)
	}
	if p.File != "" {
		j.File = p.File
	}
	if p.Plate != "" {
		j.Plate = p.Plate
	}
	if p.Task != "" {
		j.Task = p.Task
	}
	if validMD5(p.MD5) {
		j.MD5 = strings.ToLower(p.MD5)
	}
	if n:=nozzleSizes(p.Nozzle);n!="" && active(p.State) {
 j.Nozzle=mergeNozzles(j.Nozzle,n)
 j.NozzleConflict=j.NozzlePlan!=""&&j.Nozzle!=j.NozzlePlan
 }
	if p.Remaining != nil && *p.Remaining >= 0 && *p.Remaining < 20160 {
		j.Remaining = *p.Remaining
		j.RemainingAt = now
	}
	if p.Progress != nil {
		if *p.Progress>=0&&*p.Progress<=100&&(active(p.State)||*p.Progress>0){j.LossProgress=*p.Progress}
 j.Progress = *p.Progress
	}
	j.State = p.State
	j.Last = now
	return true
}

var plateRE = regexp.MustCompile("(?i)plate_([0-9]+)")

func parse3mf(data []byte, plate string) ([]Material, error) {
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return nil, e
	}
	wanted := ""
	if m := plateRE.FindStringSubmatch(plate); len(m) > 1 {
		wanted = m[1]
	}
	for _, f := range z.File {
		if strings.EqualFold(f.Name, "Metadata/slice_info.config") {
			r, e := f.Open()
			if e != nil {
				return nil, e
			}
			defer r.Close()
			var doc struct {
				Plates []struct {
					Meta []struct {
						Key   string `xml:"key,attr"`
						Value string `xml:"value,attr"`
					} `xml:"metadata"`
					Parts []struct {
 Profile string `xml:"filament_settings_id,attr"`
 Vendor string `xml:"filament_vendor,attr"`
 Type string `xml:"type,attr"`
 Color string `xml:"color,attr"`
 Grams *float64 `xml:"used_g,attr"`
 Meters *float64 `xml:"used_m,attr"`
 ID string `xml:"id,attr"`
 } `xml:"filament"`
				} `xml:"plate"`
			}
			if e = xml.NewDecoder(io.LimitReader(r, 4<<20)).Decode(&doc); e != nil {
				return nil, e
			}
			for i, p := range doc.Plates {
				index := strconv.Itoa(i + 1)
				for _, m := range p.Meta {
					if m.Key == "index" {
						index = m.Value
					}
				}
				if (wanted != "" && index != wanted) || (wanted == "" && len(doc.Plates) > 1) {
					continue
				}
				var valid []Material
				knownZero:=len(p.Parts)>0
				for _, raw := range p.Parts {
 m:=Material{Type:raw.Type,Color:raw.Color,ID:raw.ID,Profile:safeFilamentText(raw.Profile),Vendor:safeFilamentText(raw.Vendor)};if raw.Grams!=nil {m.Grams=*raw.Grams};if raw.Meters!=nil {m.Meters=*raw.Meters};if raw.Grams==nil||raw.Meters==nil||m.Grams!=0||m.Meters!=0 {knownZero=false}
					if (m.Grams > 0 || m.Meters > 0) && m.Grams >= 0 && m.Grams < 1e6 && m.Meters >= 0 && m.Meters < 1e6 {
						valid = append(valid, m)
					}
				}
				if len(valid) > 0 {
					valid[0].MakerWorld=makerWorldMetadata(z)
 return valid, nil
				}
 if knownZero{return zeroMaterial(),nil}
			}
		}
	}
	return nil, fmt.Errorf("Keine eindeutigen Plattendaten")
}
func latest(sn string) Job {
	var j Job
	db.View(func(tx *bolt.Tx) error {
		if b := tx.Bucket([]byte("jobs")); b != nil {
			c := b.Cursor()
			for k, v := c.Last(); k != nil; k, v = c.Prev() {
				if strings.HasSuffix(string(k), "-"+sn) {
					json.Unmarshal(v, &j)
					break
				}
			}
		}
		return nil
	})
	return j
}
var clock = time.Now // in Tests ersetzbar
func now() int64 { return clock().Unix() }
