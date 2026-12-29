package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Backup im Browser: erstellen, als normaler Download abholen, hochladen.
func init() { backupGuard = &pairMu }

const backupDownloadTime = 10 * time.Minute

type preparedBackup struct {
	id, name string
	data     []byte
	until    time.Time
}

var preparedMu sync.Mutex
var prepared *preparedBackup

func keepPrepared(name string, data []byte) (string, error) {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		return "", e
	}
	p := &preparedBackup{hex.EncodeToString(b[:]), name, data, time.Now().Add(backupDownloadTime)}
	preparedMu.Lock()
	prepared = p
	preparedMu.Unlock()
	time.AfterFunc(backupDownloadTime, func() {
		preparedMu.Lock()
		if prepared == p {
			prepared = nil
		}
		preparedMu.Unlock()
	})
	return p.id, nil
}

// serveBackup läuft nach der Zugangsprüfung der Plattform und meldet, ob der Pfad zum Backup gehört.
func serveBackup(w http.ResponseWriter, r *http.Request, token string) bool {
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/backup/") {
		preparedMu.Lock()
		p := prepared
		preparedMu.Unlock()
		if p == nil || time.Now().After(p.until) || subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(r.URL.Path, "/backup/")), []byte(p.id)) != 1 {
			http.Error(w, "Dieser Download ist abgelaufen. Bitte das Backup neu erstellen.", http.StatusNotFound)
			return true
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="`+p.name+`"`)
		w.Header().Set("Content-Length", strconv.Itoa(len(p.data)))
		w.Write(p.data)
		return true
	}
	if r.Method != http.MethodPost || r.URL.Path != "/backup" && r.URL.Path != "/restore" {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-ItzStats-Token")), []byte(token)) != 1 {
		http.Error(w, "Ungültige Sitzung. Seite neu laden.", http.StatusForbidden)
		return true
	}
	password, e := url.PathUnescape(r.Header.Get("X-Backup-Password"))
	if e != nil {
		http.Error(w, "Ungültiges Passwort", http.StatusBadRequest)
		return true
	}
	var reply any
	if r.URL.Path == "/backup" {
		var name string
		var data []byte
		var warnings []string
		if name, data, warnings, e = createBackup(password); e == nil {
			var id string
			id, e = keepPrepared(name, data)
			reply = map[string]any{"ID": id, "Name": name, "Warnings": warnings}
		}
	} else {
		data, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, backupFileLimit))
		mode := r.Header.Get("X-Backup-Mode")
		if readErr != nil {
			e = fmt.Errorf("Die Datei ist nicht lesbar oder größer als 64 MB.")
		} else if mode != "preview" && mode != "apply" {
			e = fmt.Errorf("Ungültige Anfrage")
		} else {
			reply, e = restoreData(data, password, mode == "apply", r.Header.Get("X-Backup-Replace") == "yes")
		}
	}
	if e != nil {
		http.Error(w, e.Error(), http.StatusConflict)
		return true
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(reply)
	return true
}
