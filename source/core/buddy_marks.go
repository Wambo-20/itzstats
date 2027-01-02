package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode/utf16"
)

// Shared memory for Buddy's messages. Every open window and device on the same data asks here
// before it shows a message, and learns what was read or removed elsewhere.
type buddyMarks struct{ Shown, Read, Gone []string }
type buddyMarksReply struct {
	Fresh      bool // nobody had shown these messages before
	Read, Gone []string
}

var buddyMarksMu sync.Mutex

const buddyMarksMax = 300

func markBuddy(kind, list string) (buddyMarksReply, error) {
	keys := []string{}
	if list != "" {
		keys = strings.Split(list, ",")
	}
	if len(keys) > 200 {
		return buddyMarksReply{}, fmt.Errorf("Zu viele Meldungen")
	}
	for _, k := range keys {
		if len(k) > 40 || !uiEventKey.MatchString(k) {
			return buddyMarksReply{}, fmt.Errorf("Meldung ungültig")
		}
	}
	buddyMarksMu.Lock()
	defer buddyMarksMu.Unlock()
	var m buddyMarks
	for _, v := range rows[buddyMarks]("buddyMarks") {
		m = v
	}
	var target *[]string
	switch kind {
	case "":
	case "shown":
		target = &m.Shown
	case "read":
		target = &m.Read
	case "gone":
		target = &m.Gone
	default:
		return buddyMarksReply{}, fmt.Errorf("Aktion ungültig")
	}
	fresh := false
	if target != nil {
		for _, k := range keys {
			if !slices.Contains(*target, k) {
				*target = append(*target, k)
				fresh = true
			}
		}
		if n := len(*target); n > buddyMarksMax {
			*target = (*target)[n-buddyMarksMax:]
		}
		if fresh {
			if e := save("buddyMarks", "state", m); e != nil {
				return buddyMarksReply{}, e
			}
		}
	}
	return buddyMarksReply{fresh, append([]string{}, m.Read...), append([]string{}, m.Gone...)}, nil
}

// buddyKey is the same key that the page calculates in eventKey: FNV-1a over UTF-16 units.
func buddyKey(n Notification) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.Encode([]any{n.At, n.Title, n.Text})
	sum := uint64(14695981039346656037)
	for _, c := range utf16.Encode([]rune(strings.TrimSuffix(b.String(), "\n"))) {
		sum = (sum ^ uint64(c)) * 1099511628211
	}
	return fmt.Sprintf("%d:%016x", n.At, sum)
}
