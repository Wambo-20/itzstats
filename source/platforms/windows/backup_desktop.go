package main

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"sync"
	"time"
)

// Backup in den Desktop-Apps (Windows, macOS, Linux). Die gewählte Datei kommt
// stückweise aus der Oberfläche, weil die Brücke keine Dateipfade kennt.
type backupUpload struct {
	id   string
	data []byte
}

var uploadMu sync.Mutex
var upload backupUpload

func backupRequest(op string, d Device) (any, error) {
	if desktopMode != "local" {
		return nil, fmt.Errorf("Bitte das Backup direkt auf dem Server erstellen oder wiederherstellen.")
	}
	switch op {
	case "backupSave":
		name, data, warnings, e := createBackup(d.Secret)
		if e != nil {
			return nil, e
		}
		path, e := saveBackupFile(name, data)
		if e != nil {
			return nil, fmt.Errorf("Das Backup konnte nicht im Download-Ordner gespeichert werden.")
		}
		return map[string]any{"Path": path, "Warnings": warnings}, nil
	case "backupChunk":
		part, e := base64.StdEncoding.DecodeString(d.Secret)
		offset, oe := strconv.Atoi(d.Port)
		if e != nil || oe != nil || d.Name == "" {
			return nil, fmt.Errorf("Die Datei konnte nicht gelesen werden.")
		}
		uploadMu.Lock()
		defer uploadMu.Unlock()
		if offset == 0 {
			upload = backupUpload{id: d.Name}
			id := d.Name
			time.AfterFunc(10*time.Minute, func() { dropUpload(id) })
		}
		if upload.id != d.Name || offset != len(upload.data) || offset+len(part) > backupFileLimit {
			return nil, fmt.Errorf("Die Datei konnte nicht vollständig gelesen werden.")
		}
		upload.data = append(upload.data, part...)
		return len(upload.data), nil
	case "backupRestore":
		uploadMu.Lock()
		current := upload
		uploadMu.Unlock()
		if current.id == "" || current.id != d.Name {
			return nil, fmt.Errorf("Bitte die Datei erneut auswählen.")
		}
		apply := d.Brand == "apply"
		s, e := restoreData(current.data, d.Secret, apply, d.Pin == "yes")
		if e == nil && apply {
			dropUpload(current.id)
			backupRestored()
		}
		return s, e
	}
	return nil, fmt.Errorf("Unbekannte Aktion")
}
func dropUpload(id string) {
	uploadMu.Lock()
	defer uploadMu.Unlock()
	if upload.id == id {
		upload = backupUpload{}
	}
}

// Übernommene Buddy-Einstellungen gelten sofort, ohne Neustart der App.
func backupRestored() {
	if v, e := readUISettings(root); e == nil {
		ui.Dispatch(func() { applyDesktopBuddySettings(v) })
	}
}
