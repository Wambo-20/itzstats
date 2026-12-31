package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// Neue Aktionen sind für Nur-Ansehen gesperrt, bis sie hier eingetragen sind.
var viewerOps = map[string]bool{"status": true, "achievements": true, "notificationLog": true, "maintenanceState": true, "pinArt": true, "storyQuotes": true}

type viewerReply struct {
	head http.Header
	code int
	body bytes.Buffer
}

func (v *viewerReply) Header() http.Header         { return v.head }
func (v *viewerReply) WriteHeader(code int)        { v.code = code }
func (v *viewerReply) Write(b []byte) (int, error) { return v.body.Write(b) }

// viewOnly reicht nur Seite und erlaubte Leseaktionen weiter und nimmt Seriennummern und lokale Adressen heraus.
func viewOnly(next http.Handler, w http.ResponseWriter, r *http.Request, reason, denied string) {
	op := ""
	switch {
	case r.URL.Path == "/" && r.Method == "GET":
	case r.URL.Path == "/api" && r.Method == "POST":
		var msg rpcData
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&msg); e != nil {
			http.Error(w, "Ungültige Anfrage", 400)
			return
		}
		if !viewerOps[msg.Op] {
			http.Error(w, denied, 403)
			return
		}
		// Nur die geprüfte Aktion weitergeben, nicht die ursprüngliche Anfrage.
		op = msg.Op
		b, _ := json.Marshal(rpcData{Op: op, Data: Device{Name: msg.Data.Name}})
		r = r.Clone(r.Context())
		r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(b)), int64(len(b))
	default:
		http.Error(w, denied, 403)
		return
	}
	reply := &viewerReply{head: http.Header{}, code: 200}
	next.ServeHTTP(reply, r)
	text := reply.body.String()
	if op == "" {
		text = strings.Replace(text, `<html lang="de"`, `<html lang="de" data-viewer="`+reason+`"`, 1)
	} else if op != "pinArt" {
		text = hidePrivate(text)
	}
	for k, v := range reply.head {
		w.Header()[k] = v
	}
	w.WriteHeader(reply.code)
	io.WriteString(w, text)
}

var privateIP = regexp.MustCompile(`\b(?:10(?:\.[0-9]{1,3}){3}|192\.168(?:\.[0-9]{1,3}){2}|172\.(?:1[6-9]|2[0-9]|3[01])(?:\.[0-9]{1,3}){2}|169\.254(?:\.[0-9]{1,3}){2})\b`)

// hidePrivate ersetzt Seriennummern durch feste Decknamen, damit Filter und
// Zuordnung weiter funktionieren, und entfernt lokale Netzwerkadressen.
func hidePrivate(text string) string {
	known := map[string]bool{}
	for _, d := range rows[Device]("devices") {
		known[d.SN], known[d.HardwareSerial] = true, true
	}
	mu.Lock()
	for sn := range fleet {
		known[sn] = true
	}
	mu.Unlock()
	for _, j := range rows[Job]("jobs") {
		known[j.SN] = true
	}
	list := []string{}
	for sn := range known {
		if sn != "" {
			list = append(list, sn)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return len(list[i]) > len(list[j]) || len(list[i]) == len(list[j]) && list[i] < list[j]
	})
	pairs := []string{}
	for _, sn := range list {
		raw, _ := json.Marshal(sn)
		from, to := string(raw), viewerAlias(sn)
		if len(sn) >= 8 { // auch innerhalb von Auftragskennungen und Hinweisen
			from = from[1 : len(from)-1]
		} else {
			to = `"` + to + `"`
		}
		pairs = append(pairs, from, to)
	}
	return privateIP.ReplaceAllString(strings.NewReplacer(pairs...).Replace(text), "")
}
func viewerAlias(sn string) string {
	prefix := ""
	for _, p := range []string{"PRUSA", "MOON", "CREAL"} { // daran erkennt die Oberfläche den Hersteller
		if strings.HasPrefix(sn, p) {
			prefix = p
		}
	}
	h := hmac.New(sha256.New, storageKey)
	h.Write([]byte("viewer\x00" + sn))
	return prefix + "geheim" + hex.EncodeToString(h.Sum(nil))[:12]
}
