package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Zugriff in Home Assistant: Administratoren dürfen alles, alle anderen nur
// ansehen. Entschieden wird bei jeder Anfrage hier und nie in der Oberfläche.
// Neue Aktionen sind für Nur-Ansehen gesperrt, bis sie unten eingetragen sind.
var viewerOps = map[string]bool{"status": true, "achievements": true, "notificationLog": true, "maintenanceState": true, "pinArt": true, "storyQuotes": true}

const viewerDenied = "Nur ansehen: Dafür brauchst du ein Administrator-Konto in Home Assistant."
const adminGroup = "system-admin"
const groupsHeader = "X-Remote-User-Groups"

// Erst ab diesem Supervisor vertrauen wir der Gruppenangabe. Ältere kennen sie
// nicht und könnten einen vom Browser erfundenen Wert durchreichen.
var minSupervisor = [3]int{2026, 12, 0}

type supervisorCheck struct {
	mu   sync.Mutex
	ok   bool
	next time.Time
	read func() (string, error)
}

func (s *supervisorCheck) trusted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ok || time.Now().Before(s.next) {
		return s.ok
	}
	v, e := s.read()
	s.ok = e == nil && supervisorAtLeast(v, minSupervisor)
	s.next = time.Now().Add(5 * time.Second)
	return s.ok
}
func supervisorAtLeast(v string, min [3]int) bool {
	parts := strings.Split(v, ".")
	if len(parts) < 3 {
		return false
	}
	for i := range min {
		n, e := strconv.Atoi(parts[i])
		if e != nil || n < min[i] {
			return false
		}
		if n > min[i] {
			return true
		}
	}
	return true
}

// /info steht laut Home Assistant jeder App ohne weitere Rechte offen.
func supervisorVersion(base, token string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", base+"/info", nil)
	if e != nil {
		return "", e
	}
	req.Header.Set("Authorization", "Bearer "+token)
	r, e := haClient.Do(req)
	if e != nil {
		return "", e
	}
	defer r.Body.Close()
	var v struct {
		Data struct {
			Supervisor string `json:"supervisor"`
		} `json:"data"`
	}
	e = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&v)
	return v.Data.Supervisor, e
}

func isAdmin(r *http.Request) bool {
	values := r.Header.Values(groupsHeader)
	if len(values) != 1 {
		return false
	}
	for _, g := range strings.Split(values[0], ",") {
		if strings.TrimSpace(g) == adminGroup {
			return true
		}
	}
	return false
}

type viewerReply struct {
	head http.Header
	code int
	body bytes.Buffer
}

func (v *viewerReply) Header() http.Header         { return v.head }
func (v *viewerReply) WriteHeader(code int)        { v.code = code }
func (v *viewerReply) Write(b []byte) (int, error) { return v.body.Write(b) }

// ingressHandler ist der einzige Weg zur Oberfläche und läuft vor handler.
func ingressHandler(token string) http.Handler {
	check := &supervisorCheck{read: func() (string, error) { return supervisorVersion("http://supervisor", os.Getenv("SUPERVISOR_TOKEN")) }}
	return viewerGate(handler(token), check.trusted)
}
func viewerGate(next http.Handler, trusted func() bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok := trusted()
		if ok && isAdmin(r) {
			next.ServeHTTP(w, r)
			return
		}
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
				http.Error(w, viewerDenied, 403)
				return
			}
			// Nur die geprüfte Aktion weitergeben, nicht die ursprüngliche Anfrage.
			op = msg.Op
			b, _ := json.Marshal(rpcData{Op: op, Data: Device{Name: msg.Data.Name}})
			r = r.Clone(r.Context())
			r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(b)), int64(len(b))
		default:
			http.Error(w, viewerDenied, 403)
			return
		}
		reply := &viewerReply{head: http.Header{}, code: 200}
		next.ServeHTTP(reply, r)
		text := reply.body.String()
		if op == "" {
			reason := "user"
			if !ok {
				reason = "supervisor"
			}
			text = strings.Replace(text, `<html lang="de"`, `<html lang="de" data-viewer="`+reason+`"`, 1)
		} else if op != "pinArt" {
			text = hidePrivate(text)
		}
		for k, v := range reply.head {
			w.Header()[k] = v
		}
		w.WriteHeader(reply.code)
		io.WriteString(w, text)
	})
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
