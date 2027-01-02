package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Only the actual collecting process uploads. This is disabled until the owner
// explicitly supplies a scoped Online hub key. No credentials in the UI response.
const onlineEndpoint = "https://app.itzstats.de/v1/sync"
const onlineLiveEndpoint = "https://app.itzstats.de/v1/live"
const onlineWakeEndpoint = "https://app.itzstats.de/v1/wake"
const onlineBucket = "onlineSync"
const onlineSentBucket = "onlineSyncSent"

var onlineKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{30,128}$`)
var onlineMu sync.Mutex

// Set by each platform. The server may refuse outdated versions; this is no proof of origin.
var onlineVersion string

// Running prints are reported when they start, pause or resume and then at this interval.
const onlineLiveEvery = 5 * time.Minute

// Finished prints wake the synchronisation. Without news the server is only contacted at this interval.
const onlineIdleEvery = 5 * time.Minute
const onlineTick = 30 * time.Second
const onlineSettle = 3 * time.Second
const onlineGap = 10 * time.Second

type onlineBeat struct {
	at    time.Time
	state string
}

var onlineLiveSent = map[string]onlineBeat{}
var onlineLivePause time.Time

// Whether the server takes prints whose end was not observed. Older servers would put them aside as invalid.
var onlineUnclear bool
var onlineLast int64
var onlineMessage = "Noch keine Übertragung."
var onlineWake = make(chan struct{}, 1)
var onlineFull atomic.Bool
var onlineKnownMu sync.Mutex
var onlineKnown = map[string]string{}

// The last success and the last failure survive a restart, so an interrupted synchronisation stays visible.
type onlineHistory struct {
	Last    int64
	Error   string
	ErrorAt int64
}

var onlineFailure onlineHistory

// Regular contact is every five minutes, longer silence is worth a hint.
const onlineLateAfter = 15 * time.Minute

// Each request opens its own connection. A kept HTTP/2 connection that has silently died in a router
// is otherwise reused for every retry, and all of them time out although the server is reachable.
func onlineTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DisableKeepAlives = true
	return t
}

var onlineClient = &http.Client{Transport: onlineTransport(), Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type onlineSettings struct {
	Cipher        string
	ShareProfiles bool
	ShareLive     bool
}
type onlinePart struct {
	Type    string   `json:"type"`
	Color   string   `json:"color,omitempty"`
	Profile string   `json:"profile,omitempty"`
	Vendor  string   `json:"vendor,omitempty"`
	Grams   *float64 `json:"grams"`
	Meters  *float64 `json:"meters"`
}
type onlineFacts struct {
	ModelKey       string  `json:"model_key,omitempty"`
	ExactModelKey  string  `json:"exact_model_key,omitempty"`
	TaskKey        string  `json:"task_key,omitempty"`
	Partial        bool    `json:"partial"`
	Imported       bool    `json:"imported"`
	RejectedFile   bool    `json:"rejected_file"`
	ManualMaterial bool    `json:"manual_material"`
	ExplicitZero   bool    `json:"explicit_zero"`
	Prusa          bool    `json:"prusa"`
	PersonalLabel  string  `json:"personal_label,omitempty"`
	Progress       int     `json:"progress"`
	LossProgress   int     `json:"loss_progress"`
	LossPlanGrams  float64 `json:"loss_plan_grams"`
	CachePlan      int64   `json:"cache_plan"`
	DesignerID     string  `json:"designer_id,omitempty"`
	DesignModelID  string  `json:"design_model_id,omitempty"`
}
type onlineJob struct {
	JobID      string       `json:"job_id"`
	PrinterID  string       `json:"printer_id"`
	StartedAt  time.Time    `json:"started_at"`
	FinishedAt time.Time    `json:"finished_at"`
	Duration   int64        `json:"duration_seconds"`
	State      string       `json:"state"`
	Grams      *float64     `json:"grams"`
	Meters     *float64     `json:"meters"`
	Materials  []onlinePart `json:"materials"`
	Facts      *onlineFacts `json:"facts,omitempty"`
}

// onlineNudge wakes the synchronisation. With full unset only running prints are looked at,
// so without consent the start of a print does not cause any contact with the server.
func onlineNudge(full bool) {
	if full {
		onlineFull.Store(true)
	}
	select {
	case onlineWake <- struct{}{}:
	default:
	}
}

// onlineNotice is called after every stored job. Telemetry of a running print changes nothing here;
// a new state or a new or corrected final record wakes the synchronisation.
func onlineNotice(j Job, data []byte) {
	seen := j.State
	if !active(j.State) {
		sum := sha256.Sum256(data)
		seen = string(sum[:])
	}
	onlineKnownMu.Lock()
	changed := onlineKnown[j.ID] != seen
	onlineKnown[j.ID] = seen
	onlineKnownMu.Unlock()
	if changed {
		onlineNudge(!active(j.State))
	}
}

func onlineDigest(key, domain, value string) []byte {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(domain + "\x00" + value))
	return h.Sum(nil)
}
func onlineUUID(key, domain, value string) string {
	h := onlineDigest(key, domain, value)[:16]
	h[6] = h[6]&15 | 64
	h[8] = h[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", h[:4], h[4:6], h[6:8], h[8:10], h[10:])
}
func onlineHash(key, domain, value string) string {
	if value == "" {
		return ""
	}
	return hex.EncodeToString(onlineDigest(key, domain, value))
}
func onlineAmount(v float64) *float64 {
	if v <= 0 || v > 1e6 || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	return &v
}
func onlineTotal(parts []onlinePart, grams bool) *float64 {
	if len(parts) == 0 {
		return nil
	}
	var n float64
	for _, p := range parts {
		v := p.Meters
		if grams {
			v = p.Grams
		}
		if v == nil {
			return nil
		}
		n += *v
	}
	return onlineAmount(n)
}
func onlineProfileText(s string, n int) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) > n || strings.ContainsAny(s, "\r\n\x00") {
		return ""
	}
	return s
}
func onlineMap(j Job, key string, now time.Time, shareProfiles ...bool) (onlineJob, bool) {
	var out onlineJob
	if j.ID == "" || j.SN == "" || j.Start <= 0 || j.Last < j.Start || j.Last > now.Unix()+300 || j.Seconds < 0 || j.Seconds > 31*86400 || len(j.Parts) > 32 {
		return out, false
	}
	switch j.State {
	case "FINISH":
		out.State = "completed"
	case "FAILED":
		out.State = "failed"
	case "UNKNOWN", "IDLE":
		// The end was not observed. The local statistics count these prints and their time as well.
		out.State = "unclear"
	default:
		return out, false
	}
	out.JobID = onlineUUID(key, "job", j.SN+"\x00"+j.ID)
	out.PrinterID = onlineUUID(key, "printer", j.SN)
	out.StartedAt = time.Unix(j.Start, 0).UTC()
	out.FinishedAt = time.Unix(j.Last, 0).UTC()
	out.Duration = j.Seconds
	out.Materials = []onlinePart{}
	for _, p := range j.Parts {
		name := strings.TrimSpace(p.Type)
		// Export custom profile strings only with explicit additional consent.
		if name == "" || len(name) > 64 || strings.ContainsAny(name, "\r\n\x00") {
			name = "Unbekannt"
		}
		part := onlinePart{Type: name, Color: usableColor(p), Grams: onlineAmount(p.Grams), Meters: onlineAmount(p.Meters)}
		if len(shareProfiles) > 0 && shareProfiles[0] {
			part.Profile = onlineProfileText(p.Profile, 160)
			part.Vendor = onlineProfileText(p.Vendor, 80)
		}
		out.Materials = append(out.Materials, part)
	}
	out.Grams = onlineTotal(out.Materials, true)
	out.Meters = onlineTotal(out.Materials, false)
	if j.State == "FAILED" {
		// Only the totals: the material list stays as it was, battles look at it.
		g, m := lossAmounts(j)
		out.Grams, out.Meters = onlineAmount(g), onlineAmount(m)
	}
	f := &onlineFacts{Partial: j.Partial, Imported: j.Imported, ExplicitZero: explicitZero(j.Parts), Prusa: strings.HasPrefix(j.SN, "PRUSA"),
		RejectedFile:   strings.Contains(j.Note, "Datei abgelehnt") || strings.Contains(j.CacheNote, "Datei abgelehnt"),
		ManualMaterial: strings.Contains(strings.ToLower(j.Note), "manuell"), Progress: max(0, min(100, j.Progress)), LossProgress: max(0, min(100, j.LossProgress))}
	if j.CachePlan > 0 && j.CachePlan <= 31*86400 {
		f.CachePlan = j.CachePlan
	}
	if v := onlineAmount(j.LossPlanGrams); v != nil {
		f.LossPlanGrams = *v
	}
	if validPersonalLabel(j.PersonalLabel) {
		f.PersonalLabel = j.PersonalLabel
	}
	name := strings.ToLower(strings.TrimSpace(j.Name))
	if name == "" {
		name = strings.ToLower(strings.TrimSpace(j.File))
	}
	f.ExactModelKey = onlineHash(key, "exact", name)
	f.ModelKey = onlineHash(key, "model", challengeModel(j))
	if j.Task != "0" {
		f.TaskKey = onlineHash(key, "task", j.Task)
	}
	if m := jobMakerWorld(j); m != nil {
		if mwNumeric.MatchString(m.DesignerUserId) {
			f.DesignerID = m.DesignerUserId
		}
		if mwModel.MatchString(m.DesignModelId) {
			f.DesignModelID = m.DesignModelId
		}
	}
	out.Facts = f
	return out, true
}
func onlineRead() (onlineSettings, error) {
	var cfg onlineSettings
	if db == nil {
		return cfg, fmt.Errorf("Verbinde itzStats Online auf dem Gerät, das deine Drucker erfasst.")
	}
	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(onlineBucket))
		if b == nil || b.Get([]byte("settings")) == nil {
			return nil
		}
		return json.Unmarshal(b.Get([]byte("settings")), &cfg)
	})
	return cfg, err
}
func onlineSend(ctx context.Context, key string, jobs []onlineJob, materialProfiles ...*bool) error {
	data, e := json.Marshal(struct {
		Jobs []onlineJob `json:"jobs"`
	}{jobs})
	if e != nil {
		return e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", onlineEndpoint, bytes.NewReader(data))
	if e != nil {
		return fmt.Errorf("Online-Anfrage konnte nicht erstellt werden")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("X-ItzStats-Version", onlineVersion)
	onlineSeal(req, key, data)
	response, e := onlineClient.Do(req)
	if e != nil {
		return fmt.Errorf("Online-Server nicht erreichbar. Lokale Erfassung läuft weiter.")
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusUpgradeRequired {
		return errOnlineOutdated
	}
	switch code := response.StatusCode; {
	case code == http.StatusOK:
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return errOnlineKey
	case code == http.StatusTooManyRequests:
		return fmt.Errorf("itzStats Online nimmt gerade nichts mehr an, weil zu viele Anfragen kamen. Versuch es in ein paar Minuten noch mal. Zu Hause wird alles weiter aufgezeichnet.")
	case code >= 500:
		return fmt.Errorf("itzStats Online hat gerade eine Störung (HTTP %d). Versuch es später noch mal. Zu Hause wird alles weiter aufgezeichnet.", code)
	default:
		return fmt.Errorf("itzStats Online hat die Übertragung nicht angenommen (HTTP %d). Zu Hause wird alles weiter aufgezeichnet.", code)
	}
	var reply struct {
		Accepted         int  `json:"accepted"`
		Protocol         int  `json:"protocol"`
		MaterialProfiles bool `json:"material_profiles"`
		Unclear          bool `json:"unclear"`
		Medals           bool `json:"medals"`
		Stages           *[]onlineStage `json:"stages"`
	}
	if e = json.NewDecoder(io.LimitReader(response.Body, 8192)).Decode(&reply); e != nil || reply.Accepted != len(jobs) || reply.Protocol < 2 {
		return fmt.Errorf("Unvollständige Online-Bestätigung")
	}
	onlineUnclear, onlineTakesMedals = reply.Unclear, reply.Medals
	onlineKeepStages(reply.Stages, time.Now())
	if len(materialProfiles) > 0 && materialProfiles[0] != nil {
		*materialProfiles[0] = reply.MaterialProfiles
	}
	return nil
}

var errOnlineKey = fmt.Errorf("itzStats Online kennt diesen Schlüssel nicht. Vielleicht wurde er nicht ganz kopiert, oder die Verbindung wurde dort getrennt. Erstelle dort unter „Gerät verbinden“ einen neuen Schlüssel. Zu Hause wird alles weiter aufgezeichnet.")
var errOnlineOutdated = fmt.Errorf("Diese itzStats-Version ist für itzStats Online zu alt oder kein offizielles Paket. Bitte die aktuelle Version installieren. Lokale Erfassung läuft weiter, danach wird alles nachgereicht.")

type onlineLivePrint struct {
	JobID     string    `json:"job_id"`
	PrinterID string    `json:"printer_id"`
	State     string    `json:"state"`
	StartedAt time.Time `json:"started_at"`
	Seconds   int64     `json:"seconds"`
}

// onlineRunState follows Job.step: only a printer that is printing and reporting adds print time.
func onlineRunState(j Job, t time.Time) (string, int64) {
	silent := t.Unix() - j.Last
	state, seconds := "paused", j.Seconds
	switch {
	case silent > 150:
		state = "silent"
	case j.State == "RUNNING":
		state = "running"
		seconds += max(0, silent)
	case j.State != "PAUSE":
		state = "preparing"
	}
	return state, max(0, min(seconds, 31*86400))
}

// onlineRunning lists prints that are running right now and changed their state or are due for a sign of life.
// Only the pseudonymous identifiers, the state and the print time leave the device. The server uses its own clock.
func onlineRunning(jobs []Job, key string, sent map[string]onlineBeat, t time.Time) []onlineLivePrint {
	out := []onlineLivePrint{}
	running := map[string]bool{}
	for _, j := range jobs {
		if !active(j.State) || j.ID == "" || j.SN == "" || j.Start <= 0 || j.Last < t.Unix()-600 {
			continue
		}
		id := onlineUUID(key, "job", j.SN+"\x00"+j.ID)
		running[id] = true
		state, seconds := onlineRunState(j, t)
		if last, ok := sent[id]; ok && last.state == state && t.Sub(last.at) < onlineLiveEvery-5*time.Second {
			continue
		}
		if len(out) < 200 {
			out = append(out, onlineLivePrint{id, onlineUUID(key, "printer", j.SN), state, time.Unix(j.Start, 0).UTC(), seconds})
		}
	}
	for id := range sent {
		if !running[id] {
			delete(sent, id)
		}
	}
	return out
}

func onlineSendLive(ctx context.Context, key, method string, prints []onlineLivePrint) (int, error) {
	data, e := json.Marshal(map[string]any{"prints": prints})
	if e != nil {
		return 0, e
	}
	if method == "DELETE" {
		data = nil
	}
	req, e := http.NewRequestWithContext(ctx, method, onlineLiveEndpoint, bytes.NewReader(data))
	if e != nil {
		return 0, e
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("X-ItzStats-Version", onlineVersion)
	onlineSeal(req, key, data)
	response, e := onlineClient.Do(req)
	if e != nil {
		return 0, e
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 8192))
	return response.StatusCode, nil
}

// onlineForgetLive removes running prints from the server when the consent is withdrawn.
// If the server cannot be reached, it drops them by itself after a few days without a sign of life.
func onlineForgetLive(cfg onlineSettings) {
	onlineLiveSent = map[string]onlineBeat{}
	onlineLivePause = time.Time{}
	if !cfg.ShareLive || cfg.Cipher == "" {
		return
	}
	key, e := protect(cfg.Cipher, false)
	if e != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = onlineSendLive(ctx, key, "DELETE", nil)
}

// A failed report never holds up the regular synchronisation; it is tried again in the next round.
func onlineLive(ctx context.Context, key string, jobs []Job, t time.Time) {
	prints := onlineRunning(jobs, key, onlineLiveSent, t)
	if len(prints) == 0 || t.Before(onlineLivePause) {
		return
	}
	code, e := onlineSendLive(ctx, key, "POST", prints)
	switch {
	case e != nil:
	case code == 200:
		for _, p := range prints {
			onlineLiveSent[p.JobID] = onlineBeat{t, p.State}
		}
	case code == 404 || code == 405:
		// The server does not offer this yet.
		onlineLivePause = t.Add(time.Hour)
	default:
		onlineLivePause = t.Add(time.Minute)
	}
}
func onlineLoadHistory() {
	if onlineLast != 0 || onlineFailure.ErrorAt != 0 || db == nil {
		return
	}
	_ = db.View(func(tx *bolt.Tx) error {
		if b := tx.Bucket([]byte(onlineBucket)); b != nil && b.Get([]byte("history")) != nil {
			_ = json.Unmarshal(b.Get([]byte("history")), &onlineFailure)
		}
		return nil
	})
	onlineLast = onlineFailure.Last
}
func onlineSaveHistory() {
	onlineFailure.Last = onlineLast
	_ = save(onlineBucket, "history", onlineFailure)
}
func onlineClearHistory() {
	onlineLast, onlineFailure = 0, onlineHistory{}
	_ = save(onlineBucket, "history", nil)
}
func onlineRequest(op string, d Device) (any, error) {
	if op == "onlineSync" {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		onlineCycle(ctx, true)
		op = "onlineStatus"
	}
	onlineMu.Lock()
	defer onlineMu.Unlock()
	cfg, e := onlineRead()
	if e != nil {
		return nil, e
	}
	onlineLoadHistory()
	status := func() map[string]any {
		late := cfg.Cipher != "" && onlineLast > 0 && time.Since(time.Unix(onlineLast, 0)) > onlineLateAfter
		return map[string]any{"late": late, "error": onlineFailure.Error, "errorAt": onlineFailure.ErrorAt, "enabled": cfg.Cipher != "", "last": onlineLast, "message": onlineMessage, "shareProfiles": cfg.ShareProfiles, "shareLive": cfg.ShareLive}
	}
	switch op {
	case "onlineStatus":
		return status(), nil
	case "onlineEnable":
		if cfg.Cipher != "" {
			return nil, fmt.Errorf("Online-Synchronisation ist bereits aktiviert.")
		}
		key := strings.TrimSpace(d.Secret)
		if !onlineKeyPattern.MatchString(key) {
			return nil, fmt.Errorf("Das ist kein vollständiger Schlüssel. Kopiere ihn in itzStats Online noch mal mit „Kopieren“ und füge ihn hier ein.")
		}
		if e = onlineSend(context.Background(), key, []onlineJob{}); e != nil {
			return nil, e
		}
		cipher, e := protect(key, true)
		if e != nil {
			return nil, fmt.Errorf("Online-Schlüssel konnte nicht sicher gespeichert werden.")
		}
		cfg = onlineSettings{Cipher: cipher}
		if e = save(onlineBucket, "settings", cfg); e != nil {
			return nil, e
		}
		onlineMessage = "Verbunden. Deine Drucke werden jetzt automatisch übertragen."
		onlineClearHistory()
		onlineNudge(true)
		return status(), nil
	case "onlineProfiles":
		if cfg.Cipher == "" {
			return nil, fmt.Errorf("Verbinde zuerst itzStats Online.")
		}
		cfg.ShareProfiles = d.Secret == "yes"
		if e = save(onlineBucket, "settings", cfg); e != nil {
			return nil, e
		}
		onlineNudge(true)
		return status(), nil
	case "onlineLive":
		if cfg.Cipher == "" {
			return nil, fmt.Errorf("Verbinde zuerst itzStats Online.")
		}
		before := cfg
		cfg.ShareLive = d.Secret == "yes"
		if e = save(onlineBucket, "settings", cfg); e != nil {
			return nil, e
		}
		if cfg.ShareLive {
			onlineNudge(false)
		} else {
			onlineForgetLive(before)
		}
		return status(), nil
	case "onlineDisable":
		if e = save(onlineBucket, "settings", nil); e != nil {
			return nil, e
		}
		onlineForgetLive(cfg)
		cfg = onlineSettings{}
		onlineMessage = "Verbindung getrennt."
		onlineClearHistory()
		return status(), nil
	}
	return nil, fmt.Errorf("Unbekannte Online-Aktion")
}

// onlinePage knows the only addresses the desktop windows may open in the system browser.
func onlinePage(name string) (string, error) {
	switch name {
	case "", "hilfe", "hilfe#verbinden", "hilfe#verbrauch":
		return "https://app.itzstats.de/" + name, nil
	}
	return "", fmt.Errorf("Unbekannte Seite")
}

type onlineResult int

const (
	onlineDone   onlineResult = iota // nothing left to do
	onlineMore                       // a long history is transferred in several rounds
	onlineFailed                     // try again
)

// onlineCycle reports running prints that are due and, if full is set, synchronises the final records.
func onlineCycle(ctx context.Context, full bool) onlineResult {
	onlineMu.Lock()
	defer onlineMu.Unlock()
	onlineLoadHistory()
	before := onlineLast
	onlineLast = 0
	result := onlineRound(ctx, full)
	success := onlineLast != 0
	if !success {
		onlineLast = before
	}
	if result == onlineFailed && ctx.Err() != context.Canceled {
		onlineFailure.Error, onlineFailure.ErrorAt = onlineMessage, time.Now().Unix()
		onlineSaveHistory()
	} else if success {
		onlineSaveHistory()
	}
	return result
}
func onlineRound(ctx context.Context, full bool) onlineResult {
	cfg, e := onlineRead()
	if e != nil || cfg.Cipher == "" || (!full && !cfg.ShareLive) {
		return onlineDone
	}
	key, e := protect(cfg.Cipher, false)
	if e != nil {
		onlineMessage = "Online-Schlüssel nicht lesbar."
		return onlineFailed
	}
	jobs := withPersonalMarks(rows[Job]("jobs"))
	if cfg.ShareLive {
		onlineLive(ctx, key, jobs, time.Now())
	}
	if !full {
		return onlineDone
	}
	// Local data stays untouched; only final records are exported.
	// Keep excluded final records as well so late plausibility decisions can be recalculated server-side.
	shareProfiles := false
	if cfg.ShareProfiles {
		if e := onlineSend(ctx, key, []onlineJob{}, &shareProfiles); e != nil {
			onlineMessage = e.Error()
			return onlineFailed
		}
	}
	now := time.Now()
	batch := []onlineJob{}
	hashes := map[string]string{}
	sentCount := 0
	waiting := false
	flush := func() bool {
		if len(batch) == 0 {
			return true
		}
		if e := onlineSend(ctx, key, batch); e != nil {
			onlineMessage = e.Error()
			return false
		}
		e := db.Update(func(tx *bolt.Tx) error {
			b, e := tx.CreateBucketIfNotExists([]byte(onlineSentBucket))
			if e != nil {
				return e
			}
			for id, h := range hashes {
				if e = b.Put([]byte(id), []byte(h)); e != nil {
					return e
				}
			}
			return nil
		})
		if e != nil {
			onlineMessage = "Übertragung bestätigt, lokaler Checkpoint nicht gespeichert."
			return false
		}
		sentCount += len(batch)
		batch = []onlineJob{}
		hashes = map[string]string{}
		return true
	}
	for _, j := range jobs {
		if ctx.Err() != nil {
			return onlineFailed
		}
		v, ok := onlineMap(j, key, now, shareProfiles)
		if !ok {
			continue
		}
		if v.State == "unclear" && !onlineUnclear {
			waiting = true
			continue
		}
		payload, e := json.Marshal(v)
		if e != nil {
			continue
		}
		sum := sha256.Sum256(payload)
		hash := hex.EncodeToString(sum[:])
		known := false
		_ = db.View(func(tx *bolt.Tx) error {
			if b := tx.Bucket([]byte(onlineSentBucket)); b != nil {
				known = string(b.Get([]byte(v.JobID))) == hash
			}
			return nil
		})
		if known {
			continue
		}
		batch = append(batch, v)
		hashes[v.JobID] = hash
		if len(batch) >= 10 && !flush() {
			return onlineFailed
		}
		if sentCount >= 200 {
			break
		}
	}
	if !flush() {
		return onlineFailed
	}
	if sentCount == 0 {
		if e := onlineSend(ctx, key, []onlineJob{}); e != nil {
			onlineMessage = e.Error()
			return onlineFailed
		}
	}
	if onlineTakesMedals {
		onlineTellMedals(ctx, key, onlineMedals(jobs, now), now)
	}
	onlineLast = time.Now().Unix()
	onlineMessage = fmt.Sprintf("Synchronisiert: %d neue/geänderte Aufträge.", sentCount)
	// The server has just told that it takes prints with an unclear end: send them in the next round.
	if sentCount >= 200 || (waiting && onlineUnclear) {
		return onlineMore
	}
	return onlineDone
}

// onlinePause says how long to wait after a round. Failures are retried ever more slowly,
// so a server that comes back is not flooded.
func onlinePause(r onlineResult, failures int) time.Duration {
	switch r {
	case onlineMore:
		return onlineTick
	case onlineFailed:
		return min(onlineIdleEvery, onlineTick<<min(max(failures, 1)-1, 8))
	}
	return onlineIdleEvery
}

// onlineAsk asks whether somebody tapped "Jetzt synchronisieren" in itzStats Online. Nothing about prints is sent.
// It returns how long to wait before the next question. The regular synchronisation reports errors, this one stays silent.
func onlineAsk(ctx context.Context, key string) (bool, time.Duration) {
	req, e := http.NewRequestWithContext(ctx, "GET", onlineWakeEndpoint, nil)
	if e != nil {
		return false, onlineIdleEvery
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("X-ItzStats-Version", onlineVersion)
	onlineSeal(req, key, nil)
	response, e := onlineClient.Do(req)
	if e != nil {
		return false, onlineIdleEvery
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound, http.StatusMethodNotAllowed:
		// The server does not offer this yet.
		return false, time.Hour
	default:
		seconds, _ := strconv.Atoi(response.Header.Get("Retry-After"))
		return false, min(max(onlineIdleEvery, time.Duration(min(max(seconds, 0), 3600))*time.Second), time.Hour)
	}
	var reply struct {
		Sync  bool `json:"sync"`
		Again int  `json:"again"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 1024)).Decode(&reply) != nil {
		return false, onlineIdleEvery
	}
	return reply.Sync, time.Duration(min(max(reply.Again, 15), 300)) * time.Second
}

// onlineListen keeps asking while a key is stored. A new key is asked about at once, whatever the old one was told.
func onlineListen(ctx context.Context) {
	asked := ""
	var next time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
		cfg, e := onlineRead()
		if e != nil || cfg.Cipher == "" {
			asked = ""
			continue
		}
		if cfg.Cipher == asked && time.Now().Before(next) {
			continue
		}
		key, e := protect(cfg.Cipher, false)
		if e != nil {
			continue
		}
		sync, wait := onlineAsk(ctx, key)
		asked, next = cfg.Cipher, time.Now().Add(wait)
		if sync {
			onlineNudge(true)
		}
	}
}

func monitorOnline(stop <-chan struct{}) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	go onlineListen(ctx)
	t := time.NewTicker(onlineTick)
	defer t.Stop()
	failures := 0
	last := time.Now()
	next := last.Add(onlineTick)
	for {
		select {
		case <-ctx.Done():
			return
		case <-onlineWake:
			// Material often follows a moment after the end of a print, so collect changes briefly.
			select {
			case <-ctx.Done():
				return
			case <-time.After(max(onlineSettle, onlineGap-time.Since(last))):
			}
			select {
			case <-onlineWake:
			default:
			}
		case <-t.C:
		}
		full := onlineFull.Swap(false) || !time.Now().Before(next)
		result := onlineCycle(ctx, full)
		if !full {
			continue
		}
		if result == onlineFailed {
			failures++
		} else {
			failures = 0
		}
		last = time.Now()
		next = last.Add(onlinePause(result, failures))
	}
}
