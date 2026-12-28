package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// No default diameter: keep unknown sizes empty. The printer's observations and
// the matched file's planned sizes are distinct and never silently overwrite one another.
func nozzleSizes(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.Trim(raw, "[]\"")
	raw = strings.TrimSpace(strings.TrimSuffix(raw, "mm"))
	if raw == "" {
		return ""
	}
	seen := map[float64]bool{}
	for _, v := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '/' || r == '\t' }) {
		n, e := strconv.ParseFloat(strings.Trim(v, "\""), 64)
		if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0.1 || n > 2 {
			return ""
		}
		seen[n] = true
	}
	nums := []float64{}
	for n := range seen {
		nums = append(nums, n)
	}
	sort.Float64s(nums)
	out := []string{}
	for _, n := range nums {
		out = append(out, strconv.FormatFloat(n, 'f', -1, 64))
	}
	return strings.Join(out, " / ")
}
func nozzleJSON(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return nozzleSizes(s)
	}
	return nozzleSizes(string(raw))
}
func mergeNozzles(a, b string) string {
	if a == "" {
		return nozzleSizes(b)
	}
	if b == "" {
		return nozzleSizes(a)
	}
	return nozzleSizes(a + " / " + b)
}

var nozzleLine = regexp.MustCompile("(?im)^;\\s*nozzle_diameter\\s*[:=]\\s*([^\\r\\n]+)")

func headerNozzles(b []byte) string {
	var n string
	for _, m := range nozzleLine.FindAllSubmatch(b, -1) {
		v := nozzleSizes(string(m[1]))
		if v == "" {
			continue
		}
		if n != "" && n != v {
			return ""
		}
		n = v
	}
	return n
}
func fileNozzles(data []byte, j Job) string {
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return ""
	}
	wanted := plateName(j)
	files := []*zip.File{}
	var selected *zip.File
	var xmlNozzle string
	for _, f := range z.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".gcode") {
			files = append(files, f)
			if wanted != "" && strings.EqualFold(plateRE.FindString(f.Name), wanted) {
				selected = f
			}
		}
		if strings.EqualFold(f.Name, "Metadata/slice_info.config") {
			var doc struct {
				Plates []struct {
					Meta []struct {
						Key   string `xml:"key,attr"`
						Value string `xml:"value,attr"`
					} `xml:"metadata"`
				} `xml:"plate"`
			}
			r, e := f.Open()
			if e != nil {
				continue
			}
			e = xml.NewDecoder(io.LimitReader(r, 4<<20)).Decode(&doc)
			r.Close()
			if e != nil {
				continue
			}
			for i, p := range doc.Plates {
				idx := strconv.Itoa(i + 1)
				for _, m := range p.Meta {
					if m.Key == "index" {
						idx = m.Value
					}
				}
				if (wanted != "" && wanted != "plate_"+idx) || (wanted == "" && len(doc.Plates) != 1) {
					continue
				}
				for _, m := range p.Meta {
					if m.Key == "nozzle_diameter" {
						xmlNozzle = mergeNozzles(xmlNozzle, nozzleSizes(m.Value))
					}
				}
			}
		}
	}
	if selected == nil && wanted == "" && len(files) == 1 {
		selected = files[0]
	}
	if selected != nil {
		if r, e := selected.Open(); e == nil {
			b, _ := io.ReadAll(io.LimitReader(r, 256<<10))
			n := headerNozzles(b)
			if n == "" && selected.UncompressedSize64 > 256<<10 && selected.UncompressedSize64 <= 64<<20 {
				skip := int64(selected.UncompressedSize64) - int64(len(b)) - (256 << 10)
				if skip > 0 {
					_, _ = io.CopyN(io.Discard, r, skip)
				}
				tail, _ := io.ReadAll(io.LimitReader(r, 256<<10))
				n = headerNozzles(tail)
			}
			r.Close()
			if n != "" {
				if xmlNozzle != "" && xmlNozzle != n {
					return ""
				}
				return n
			}
		}
	}
	return xmlNozzle
}
func tagNozzle(parts []Material, n string) []Material {
	n = nozzleSizes(n)
	if n != "" && len(parts) > 0 {
		parts[0].NozzlePlan = n
	}
	return parts
}
func (j *Job) setFileNozzle(parts []Material) {
 for _,p:=range parts{if p.MakerWorld!=nil {j.MakerWorld=p.MakerWorld;break}}
	var n string
	for _, p := range parts {
		n = mergeNozzles(n, p.NozzlePlan)
	}
	if n != "" {
		j.NozzlePlan = n
	}
	j.NozzleConflict = j.Nozzle != "" && j.NozzlePlan != "" && j.Nozzle != j.NozzlePlan
}
