package main

import (
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var separators = regexp.MustCompile("[ _.+-]+")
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
// The human-readable subtask name can be a concatenation of object names.
 // Prefer the actual file reported by the printer, when it identifies a model
 // rather than merely the internal plate G-code.
func reportedModelFile(j Job) string {
 f := strings.TrimSpace(j.File)
 if strings.Contains(f, "://") && !strings.HasPrefix(f,"file:///") { return "" }
 if !safeFile(f) { return "" }
 k := tokens(f)
 if k == "" || k == "druckauftrag" || tailPlate.ReplaceAllString(k,"") == "" { return "" }
 return f
}
func rank(file string, j Job) int {
 if f:=reportedModelFile(j); f!="" {
  if r:=rankName(file,j,f); r>=88 { return r+10 }
 }
 return rankName(file,j,j.Name)
}
func rankName(file string, j Job, name string) int {
	if !safeFile(file) {
		return 0
	}
	key, v := tokens(name), tokens(file)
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
	if canonical(file) == canonical(name) {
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
	for _, f := range names {
		if rank(f, j) >= 88 {
			best = f
			count++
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
