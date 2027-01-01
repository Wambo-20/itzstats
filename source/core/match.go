package main

import (
	"fmt"
	"html"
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

// Characters a file name on the printer cannot contain. The printer stores
// them as hex without "%" ("A / B" becomes "A 2f B"), as "_" or not at all,
// while the job still reports the original title.
const illegalNameChars = `/\:*?"<>|`
const titleGap = " \t_.-" + illegalNameChars
const (
	storedTitle    = 98 // the title itself contains such characters
	maybeStoredGap = 85 // "_" may stand for one (P1 and A1): last resort only
)

var titlePlate = regexp.MustCompile(`(?i)[ _.-]+plate[ _.-]?[0-9]+$`)

func hexOrSelf(c rune) string {
	return fmt.Sprintf("(?:%02x|%s)", c, regexp.QuoteMeta(string(c)))
}

// storedTitleRank compares a file with the spellings the printer uses for a title.
func storedTitleRank(file string, j Job) int {
	title := strings.ToLower(strings.TrimSpace(html.UnescapeString(j.Name)))
	special := title != strings.ToLower(strings.TrimSpace(j.Name)) || strings.ContainsAny(title, illegalNameChars)
	if !special && !strings.Contains(title, "_") {
		return 0
	}
	title = strings.TrimSuffix(strings.TrimSuffix(title, ".3mf"), ".gcode")
	title = titlePlate.ReplaceAllString(title, "")
	v := tokens(file)
	if n, expected := sheet(v), jobPlate(j); n > 0 && expected > 0 && n != expected {
		return 0
	}
	isGap := func(c rune) bool { return strings.ContainsRune(titleGap, c) }
	if len([]rune(strings.Join(strings.FieldsFunc(title, isGap), ""))) < 4 || title == "druckauftrag" {
		return 0
	}
	var pattern strings.Builder
	pattern.WriteString("^")
	r := []rune(title)
	for i := 0; i < len(r); {
		if !isGap(r[i]) {
			pattern.WriteString(regexp.QuoteMeta(string(r[i])))
			i++
			continue
		}
		start, hex, spaced, underscore := i, "", false, false
		for ; i < len(r) && isGap(r[i]); i++ {
			if strings.ContainsRune(illegalNameChars, r[i]) {
				hex += hexOrSelf(r[i]) + "_?"
			} else {
				spaced = true
				underscore = underscore || r[i] == '_'
			}
		}
		if hex == "" && underscore {
			codes := []string{}
			for _, c := range illegalNameChars {
				codes = append(codes, hexOrSelf(c))
			}
			hex = "(?:" + strings.Join(codes, "|") + ")_?"
		}
		switch {
		case hex == "" && (start == 0 || i == len(r)):
			pattern.WriteString("_?")
		case hex == "":
			pattern.WriteString("_")
		case start == 0 || i == len(r) || !spaced:
			pattern.WriteString("(?:_?" + hex + "|_?)")
		default:
			pattern.WriteString("(?:_?" + hex + "|_)")
		}
	}
	pattern.WriteString("$")
	re, e := regexp.Compile(pattern.String())
	if e != nil || !re.MatchString(tailPlate.ReplaceAllString(v, "")) {
		return 0
	}
	if special {
		return storedTitle
	}
	return maybeStoredGap
}

// storedTitleNames lists the usual spellings for a direct read on the printer.
func storedTitleNames(name string) []string {
	title := strings.TrimSpace(html.UnescapeString(name))
	if !strings.ContainsAny(title, illegalNameChars) {
		return []string{title}
	}
	var hex, line strings.Builder
	for _, c := range title {
		if strings.ContainsRune(illegalNameChars, c) {
			fmt.Fprintf(&hex, "%02x", c)
			line.WriteRune('_')
			continue
		}
		hex.WriteRune(c)
		line.WriteRune(c)
	}
	return []string{hex.String(), line.String()}
}
func rank(file string, j Job) int {
	if !safeFile(file) {
		return 0
	}
	if score:=reportedFileRank(file,j);score>0{return score}
	stored := storedTitleRank(file, j)
	if stored == storedTitle {
		return stored
	}
	return max(stored, titleRank(file, j))
}
func titleRank(file string, j Job) int {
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
	// The full title beats a title cut at "/"; a guessed "_" comes last.
	for _, fits := range []func(int) bool{
		func(x int) bool { return x == storedTitle },
		func(x int) bool { return x >= 88 },
		func(x int) bool { return x == maybeStoredGap },
	} {
		if count > 0 {
			break
		}
		for _, f := range names {
			if fits(rank(f, j)) {best=f;count++}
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
		if x >= maybeStoredGap {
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
