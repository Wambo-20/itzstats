package main

import (
	"encoding/json"
	"fmt"
	bolt "go.etcd.io/bbolt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var migrationStart = start

var hexPin = regexp.MustCompile("^[0-9a-f]{64}$")

type MigrationSummary struct {
	Printers, Jobs, Running, Cache int
	GreenPrinters, GreenJobs       int
	Created                        int64
}

func validTransferAccess(d Device) bool {
	switch d.Brand {
	case "", "bambu":
		return len(d.Secret) == 8
	case "prusa":
		return strings.HasPrefix(d.SN, "PRUSA") && d.HardwareSerial != "" && len(d.Secret) >= 4 && len(d.Secret) <= 128
	case "moonraker":
		p, e := strconv.Atoi(d.Port)
		return strings.HasPrefix(d.SN, "MOON") && d.HardwareSerial != "" && d.HistorySince > 0 && len(d.Secret) > 0 && len(d.Secret) <= 256 && e == nil && p > 0 && p <= 65535
	default:
		return false
	}
}
func validateTransfer(t Transfer) (s MigrationSummary, e error) {
	s.Created = t.Created
	for k, v := range t.Buckets["devices"] {
		var d Device
		if json.Unmarshal(v, &d) != nil || k != d.SN || !serial.MatchString(d.SN) || !local(d.IP) || !validTransferAccess(d) || strings.ContainsAny(d.Secret, "\r\n\x00") || len(d.Name) > 90 || strings.TrimSpace(d.Name) == "" {
			return s, fmt.Errorf("Ungültige Druckerdaten")
		}
		for _, p := range []string{d.Pin, d.FilePin} {
			if p != "" && (len(p) != 64 || !hexPin.MatchString(p)) {
				return s, fmt.Errorf("Ungültiger Geräteschlüssel")
			}
		}
		s.Printers++
	}
	for _, name := range []string{"jobs", "trash"} {
		for k, v := range t.Buckets[name] {
			var j Job
			if json.Unmarshal(v, &j) != nil || k != j.ID || !serial.MatchString(j.SN) || j.Start <= 0 || j.Last < j.Start || j.Seconds < 0 {
				return s, fmt.Errorf("Ungültiger Druckauftrag")
			}
			if name == "jobs" {
				s.Jobs++
				if active(j.State) {
					s.Running++
				}
			}
		}
	}
	for k, v := range t.Buckets["slicerCache"] {
		var c CacheEntry
		if json.Unmarshal(v, &c) != nil || c.ID != k {
			return s, fmt.Errorf("Ungültige Cache-Daten")
		}
		s.Cache++
	}
	for _, v := range t.Buckets["reminderPrefs"] {
		var p ReminderPrefs
		if json.Unmarshal(v, &p) != nil || p.First < 0 || p.Second > 23 || p.First >= p.Second {
			return s, fmt.Errorf("Ungültige Erinnerungen")
		}
	}
	for _, v := range t.Buckets["notificationState"] {
		var n NotificationState
		if json.Unmarshal(v, &n) != nil {
			return s, fmt.Errorf("Ungültige Meldungen")
		}
	}
	return s, nil
}
func migrationState(tx *bolt.Tx, s *MigrationSummary) error {
	if tx.Bucket([]byte("migrationV1")) != nil {
		return fmt.Errorf("Ein Transfer wurde in dieser Installation bereits übernommen.")
	}
	s.GreenPrinters, s.GreenJobs = 0, 0
	for _, name := range []string{"devices", "jobs", "trash"} {
		if b := tx.Bucket([]byte(name)); b != nil {
			if name == "devices" {
				s.GreenPrinters = b.Stats().KeyN
			} else {
				s.GreenJobs += b.Stats().KeyN
			}
		}
	}
	return nil
}
func migrate(t Transfer, preview bool, replace ...bool) (MigrationSummary, error) {
	s, e := validateTransfer(t)
	if e != nil {
		return s, e
	}
	pairMu.Lock()
	defer pairMu.Unlock()
	mu.Lock()
	if e = db.View(func(tx *bolt.Tx) error { return migrationState(tx, &s) }); e != nil {
		mu.Unlock()
		return s, e
	}
	if preview {
		mu.Unlock()
		return s, nil
	}
	allowed := len(replace) > 0 && replace[0]
	if (s.GreenPrinters > 0 || s.GreenJobs > 0 || len(fleet) > 0) && !allowed {
		mu.Unlock()
		return s, fmt.Errorf("Diese Installation enthält bereits Daten. Bitte Ersetzen ausdrücklich bestätigen.")
	}
	// Backup is created before any changes; every insert is part of one transaction.
	f, e := os.CreateTemp(root, "Vor-Windows-Import-*.db")
	if e != nil {
		mu.Unlock()
		return s, e
	}
	path := f.Name()
	e = db.View(func(tx *bolt.Tx) error { _, e := tx.WriteTo(f); return e })
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(path)
		mu.Unlock()
		return s, fmt.Errorf("Sicherung fehlgeschlagen")
	}
	type entry struct {
		d    Device
		code string
	}
	var devices []entry
	e = db.Update(func(tx *bolt.Tx) error {
		if e := migrationState(tx, &s); e != nil {
			return e
		}
		for _, name := range transferBuckets {
			src := t.Buckets[name]
			// Windows is authoritative; the pre-import Green backup preserves replaced data.
			if tx.Bucket([]byte(name)) != nil {
				if e := tx.DeleteBucket([]byte(name)); e != nil {
					return e
				}
			}
			b, e := tx.CreateBucket([]byte(name))
			if e != nil {
				return e
			}
			for k, v := range src {
				if name == "devices" {
					var d Device
					if e = json.Unmarshal(v, &d); e != nil {
						return e
					}
					code := d.Secret
					d.Secret, e = protect(code, true)
					if e != nil {
						return e
					}
					v = encode(d)
					devices = append(devices, entry{d, code})
				}
				if e = b.Put([]byte(k), v); e != nil {
					return e
				}
			}
		}
		b, e := tx.CreateBucket([]byte("migrationV1"))
		if e != nil {
			return e
		}
		return b.Put([]byte("completed"), encode(map[string]any{"At": time.Now().Unix(), "Backup": filepath.Base(path)}))
	})
	if e == nil {
		for sn, w := range fleet {
			close(w.stop)
			delete(fleet, sn)
		}
	}
	mu.Unlock()
	if e != nil {
		return s, e
	}
	for _, d := range devices {
		migrationStart(d.d, d.code)
	}
	return s, nil
}
