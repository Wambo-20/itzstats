package main

import (
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var separators = regexp.MustCompile("[ _.-]+")
var tailPlate = regexp.MustCompile("(?:^|_)plate_?([0-9]+)$")
var clockPrefix = regexp.MustCompile("^(?:[12][0-9]{7}_?[0-9]{6}|[0-9]{10,13})_")

func tokens(s string) string {
	return strings.Trim(separators.ReplaceAllString(canonical(s), "_"), "_")
}
func sheet(s string) int {
	if r := tailPlate.FindStringSubmatch(s); len(r) == 2 {
		n, _ := strconv.Atoi(r[1])
		return n
	}
	return 0
}
func jobPlate(j Job) int {
	for _, s := range []string{j.Plate, j.File, j.Name} {
		if n := sheet(tokens(s)); n > 0 {
			return n
		}
	}
	return 0
}
// The MQTT file path describes the stored print file, while subtask_name
// can be a concatenation of object names. A generic plate_N.gcode is not
// a file identity. Never match it to another project's plate.
func reportedFileRank(file string,j Job) int {
 if !safeFile(file)||!safeFile(j.File){return 0}
 key,v:=tokens(j.File),tokens(file)
 base:=tailPlate.ReplaceAllString(key,"")
 if len(base)<4||base=="druckauftrag"{return 0}
 n,expected:=sheet(v),jobPlate(j)
 if n>0&&expected>0&&n!=expected{return 0}
 if canonical(file)==canonical(j.File){return 120}
 if v==key{return 115}
 if tailPlate.ReplaceAllString(v,"")==base&&(n==0||expected==n){return 110}
 return 0
}
func rank(file string, j Job) int {
	if !safeFile(file) {
		return 0
	}
	if score:=reportedFileRank(file,j);score>0{return score}
	key, v := tokens(j.Name), tokens(file)
	if v == "" || key == "" || key == "druckauftrag" {
		return 0
	}
	n, expected := sheet(v), jobPlate(j)
	if n > 0 && expected > 0 && n != expected {
		return 0
	}
	if sheet(key) > 0 && expected != sheet(key) {
		return 0
	}
	base := tailPlate.ReplaceAllString(key, "")
	if base == "" {
		return 0
	}
	if canonical(file) == canonical(j.Name) {
		return 100
	}
	if v == key && len(base) >= 4 {
		return 95
	}
	stem := tailPlate.ReplaceAllString(v, "")
	if stem == base && len(base) >= 4 && (n == 0 || expected == n) {
		return 90
	}
	task := strings.TrimSpace(j.Task)
	if len(task) >= 5 && strings.Trim(task, "0123456789") == "" && task != "00000" && strings.TrimPrefix(stem, task+"_") == base && strings.HasPrefix(stem, task+"_") && (n == 0 || expected == n) {
		return 88
	}
	if stem == base || clockPrefix.ReplaceAllString(stem, "") == base || strings.Contains("_"+stem+"_", "_"+base+"_") {
		return 70
	}
	score := 0
	for _, w := range strings.Split(base, "_") {
		if len(w) >= 3 && strings.Contains("_"+stem+"_", "_"+w+"_") {
			score += 10
		}
	}
	return min(score, 60)
}
func choose(names []string, j Job) (string, int) {
	best := ""
	count := 0
	// A real reported filename is stronger than the display title. All
	// equally identifying copies remain ambiguous unless uniquely resolved.
	for _, f:=range names {
		if reportedFileRank(f,j)>0{best=f;count++}
	}
	if count==0 {
		for _, f := range names {
			if rank(f, j) >= 88 {best=f;count++}
		}
	}
	if count != 1 {
		return "", count
	}
	return best, 1
}
func orderReport(r *Report, j Job) {
	sort.SliceStable(r.Names, func(i, k int) bool {
		a, b := r.Names[i], r.Names[k]
		x, y := rank(a, j), rank(b, j)
		if x != y {
			return x > y
		}
		if r.Times[a] != r.Times[b] {
			return r.Times[a] > r.Times[b]
		}
		return a < b
	})
	r.Hints = map[string]string{}
	suggestions := 0
	for _, file := range r.Names {
		x := rank(file, j)
		if x >= 88 {
			r.Hints[file] = "Passender Name"
		} else if x > 0 {
			r.Hints[file] = "Ähnlicher Name"
		}
		if x > 0 {
			suggestions++
		}
	}
	if suggestions > 0 {
		r.Lines = append(r.Lines, "Namensvorschläge · "+strconv.Itoa(suggestions))
	}
}
func recordTime(times map[string]int64, dir, name string, t time.Time) {
	if !t.IsZero() {
		times[path.Join(dir, path.Base(name))] = t.Unix()
	}
}
