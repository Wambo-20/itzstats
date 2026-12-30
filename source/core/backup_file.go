package main

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	bolt "go.etcd.io/bbolt"
)

// Gemeinsame Backup-Datei aller Plattformen. Aufbau: Kennung, 16 Byte Salt,
// Nonce, danach AES-256-GCM über gzip(JSON). Der Schlüssel entsteht aus dem
// Passwort; Druckerzugänge stehen deshalb nie unverschlüsselt in der Datei.
const backupMagic = "itzStats-backup-v1\n"
const backupSaltSize = 16
const backupFileLimit = 64 << 20

var backupKeyRounds = 600000
var backupContentLimit int64 = 256 << 20

// Onlinekopplung (onlineSync, onlineSyncSent) gehört zur Installation und
// bleibt bewusst außen vor, sonst würden zwei Geräte denselben Hub melden.
var backupBuckets = []string{"devices", "jobs", "trash", "slicerCache", "reminderPrefs", "reminderSent", "notificationState", "maintenance", personalMarkBucket}

// Hersteller, die diese Plattform erfassen kann. Adapter dürfen kürzen.
var backupBrands = map[string]bool{"": true, "bambu": true, "prusa": true, "moonraker": true, "creality": true}

// Server setzen hier die Sperre ihrer Druckerverwaltung ein.
var backupGuard sync.Locker = &sync.Mutex{}
var backupStart = start
var backupProtect = protect // in Tests ersetzbar

type BackupFile struct {
	Version  int
	Created  int64
	Buckets  map[string]map[string]json.RawMessage
	UI       *uiSettings `json:",omitempty"`
	Story    string      `json:",omitempty"`
	Warnings []string    `json:",omitempty"`
}

// RestoreSummary beschreibt Datei und Zielinstallation für die Rückfrage.
type RestoreSummary struct {
	Kind                           string // backup oder statistics
	Created                        int64
	Printers, Jobs, Running        int
	ExistingPrinters, ExistingJobs int
	Added, Skipped                 int
	Unsupported                    []string
	Safety                         string
}

var hexPin = regexp.MustCompile("^[0-9a-f]{64}$")

func backupPassword(p string) error {
	if utf8.RuneCountInString(p) < 8 || len(p) > 512 {
		return fmt.Errorf("Das Passwort braucht mindestens 8 Zeichen.")
	}
	return nil
}

// Port und HistorySince gibt es nicht in jeder Variante, geprüft werden sie überall.
type backupDevice struct {
	Device
	Port         string
	HistorySince int64
}

func validBackupDevice(key string, raw []byte) bool {
	var d backupDevice
	if json.Unmarshal(raw, &d) != nil {
		return false
	}
	if key != d.SN || !serial.MatchString(d.SN) || !local(d.IP) || strings.ContainsAny(d.Secret, "\r\n\x00") || len(d.Name) > 90 || strings.TrimSpace(d.Name) == "" {
		return false
	}
	for _, p := range []string{d.Pin, d.FilePin} {
		if p != "" && !hexPin.MatchString(p) {
			return false
		}
	}
	switch d.Brand {
	case "", "bambu":
		return len(d.Secret) == 8
	case "prusa":
		return strings.HasPrefix(d.SN, "PRUSA") && d.HardwareSerial != "" && len(d.Secret) >= 4 && len(d.Secret) <= 128
	case "creality":
		return strings.HasPrefix(d.SN, "CREAL") && d.Secret == crealityNoKey
	case "moonraker":
		p, e := strconv.Atoi(d.Port)
		return strings.HasPrefix(d.SN, "MOON") && d.HardwareSerial != "" && d.HistorySince > 0 && len(d.Secret) > 0 && len(d.Secret) <= 256 && e == nil && p > 0 && p <= 65535
	}
	return false
}

// validBackupRecord prüft einen Datensatz beim Sichern und beim Wiederherstellen
// nach denselben Regeln, damit jede erstellte Datei auch wieder lesbar ist.
func validBackupRecord(bucket, key string, raw []byte) bool {
	if key == "" || len(key) > 32768 || !json.Valid(raw) {
		return false
	}
	switch bucket {
	case "devices":
		return validBackupDevice(key, raw)
	case "jobs", "trash":
		var j Job
		return json.Unmarshal(raw, &j) == nil && key == j.ID && j.SN != "" && len(j.SN) <= 1024 && j.Start >= 0 && j.Last >= j.Start && j.Seconds >= 0
	case "slicerCache":
		var c CacheEntry
		return json.Unmarshal(raw, &c) == nil && c.ID == key
	case "reminderPrefs":
		var p ReminderPrefs
		return json.Unmarshal(raw, &p) == nil && p.First >= 0 && p.Second <= 23 && p.First < p.Second
	case "reminderSent":
		var m ReminderMark
		return json.Unmarshal(raw, &m) == nil
	case "notificationState":
		var n NotificationState
		return json.Unmarshal(raw, &n) == nil
	case "maintenance":
		var m maintenanceEntry
		return json.Unmarshal(raw, &m) == nil && m.SN == key
	case personalMarkBucket:
		var m PersonalPrintMark
		return json.Unmarshal(raw, &m) == nil && m.ID == key && validPersonalLabel(m.Label)
	}
	return false
}

// collectBackup liest einen einheitlichen Stand der Datenbank.
func collectBackup(t time.Time) (BackupFile, error) {
	backupGuard.Lock()
	defer backupGuard.Unlock()
	v := BackupFile{Version: 1, Created: t.Unix(), Buckets: map[string]map[string]json.RawMessage{}}
	unreadable := 0
	e := db.View(func(tx *bolt.Tx) error {
		for _, name := range backupBuckets {
			records := map[string]json.RawMessage{}
			v.Buckets[name] = records
			b := tx.Bucket([]byte(name))
			if b == nil {
				continue
			}
			if e := b.ForEach(func(k, raw []byte) error {
				value := append([]byte(nil), raw...)
				if name == "devices" {
					var d Device
					var fields map[string]json.RawMessage
					if json.Unmarshal(raw, &d) != nil || json.Unmarshal(raw, &fields) != nil || fields == nil {
						unreadable++
						return nil
					}
					code, e := backupProtect(d.Secret, false)
					fields["Secret"] = encode(code)
					value = encode(fields)
					if e != nil || !validBackupDevice(string(k), value) {
						v.Warnings = append(v.Warnings, "Der Zugang von „"+d.Name+"“ ist nicht lesbar. Dieser Drucker fehlt im Backup.")
						return nil
					}
				}
				if !validBackupRecord(name, string(k), value) {
					if name != "slicerCache" { // nur ein Zwischenspeicher
						unreadable++
					}
					return nil
				}
				records[string(k)] = value
				return nil
			}); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return v, fmt.Errorf("Daten konnten nicht gelesen werden")
	}
	if unreadable > 0 {
		v.Warnings = append(v.Warnings, fmt.Sprintf("%d beschädigte Einträge konnten nicht gesichert werden.", unreadable))
	}
	if len(v.Buckets["devices"])+len(v.Buckets["jobs"]) == 0 {
		return v, fmt.Errorf("Es gibt noch keine Drucker oder Drucke zum Sichern.")
	}
	if s, e := readUISettings(root); e == nil {
		v.UI = &s
	}
	v.Story, _ = storyNameAt(root)
	return v, nil
}
func sealBackup(v BackupFile, password string) ([]byte, error) {
	if e := backupPassword(password); e != nil {
		return nil, e
	}
	plain, e := json.Marshal(v)
	if e != nil {
		return nil, e
	}
	if int64(len(plain)) > backupContentLimit {
		return nil, fmt.Errorf("Die Daten sind zu groß für eine Backup-Datei.")
	}
	var packed bytes.Buffer
	z := gzip.NewWriter(&packed)
	if _, e = z.Write(plain); e != nil {
		return nil, e
	}
	if e = z.Close(); e != nil {
		return nil, e
	}
	salt := make([]byte, backupSaltSize)
	if _, e = rand.Read(salt); e != nil {
		return nil, e
	}
	key, e := backupKey(password, salt)
	if e != nil {
		return nil, e
	}
	a, e := transferGCM(key)
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return nil, e
	}
	out := append([]byte(backupMagic), salt...)
	out = append(out, nonce...)
	out = a.Seal(out, nonce, packed.Bytes(), []byte(backupMagic))
	if len(out) > backupFileLimit {
		return nil, fmt.Errorf("Die Daten sind zu groß für eine Backup-Datei.")
	}
	return out, nil
}
func openBackup(data []byte, password string) (v BackupFile, e error) {
	key, e := func() ([]byte, error) {
		if len(data) < len(backupMagic)+backupSaltSize || !bytes.HasPrefix(data, []byte(backupMagic)) {
			return nil, fmt.Errorf("Keine gültige itzStats-Backup-Datei")
		}
		return backupKey(password, data[len(backupMagic):len(backupMagic)+backupSaltSize])
	}()
	if e != nil {
		return v, e
	}
	a, e := transferGCM(key)
	if e != nil {
		return v, e
	}
	data = data[len(backupMagic)+backupSaltSize:]
	if len(data) < a.NonceSize()+a.Overhead() {
		return v, fmt.Errorf("Die Backup-Datei ist unvollständig.")
	}
	packed, e := a.Open(nil, data[:a.NonceSize()], data[a.NonceSize():], []byte(backupMagic))
	if e != nil {
		return v, fmt.Errorf("Das Passwort ist falsch oder die Datei ist beschädigt.")
	}
	z, e := gzip.NewReader(bytes.NewReader(packed))
	if e != nil {
		return v, fmt.Errorf("Die Backup-Datei ist beschädigt.")
	}
	plain, e := io.ReadAll(io.LimitReader(z, backupContentLimit+1))
	if e != nil || int64(len(plain)) > backupContentLimit || json.Unmarshal(plain, &v) != nil {
		return v, fmt.Errorf("Die Backup-Datei ist beschädigt.")
	}
	if v.Version != 1 {
		return v, fmt.Errorf("Dieses Backup stammt aus einer neueren itzStats-Version. Bitte zuerst itzStats aktualisieren.")
	}
	return v, nil
}

func validateBackup(v BackupFile) (s RestoreSummary, e error) {
	s.Kind, s.Created = "backup", v.Created
	known := map[string]bool{}
	for _, name := range backupBuckets {
		known[name] = true
	}
	for name, records := range v.Buckets {
		if !known[name] {
			return s, fmt.Errorf("Dieses Backup enthält unbekannte Daten. Bitte zuerst itzStats aktualisieren.")
		}
		for k, raw := range records {
			if !validBackupRecord(name, k, raw) {
				return s, fmt.Errorf("Die Datei enthält ungültige Daten und wurde nicht übernommen.")
			}
			switch name {
			case "devices":
				var d Device
				_ = json.Unmarshal(raw, &d)
				if backupBrands[d.Brand] {
					s.Printers++
				} else {
					s.Unsupported = append(s.Unsupported, d.Name)
				}
			case "jobs":
				var j Job
				_ = json.Unmarshal(raw, &j)
				s.Jobs++
				if active(j.State) {
					s.Running++
				}
			}
		}
	}
	if len(v.Buckets["devices"])+len(v.Buckets["jobs"]) == 0 {
		return s, fmt.Errorf("Die Datei enthält weder Drucker noch Drucke.")
	}
	return s, nil
}

// restoreData liest neue Backups, alte Umzugsdateien und alte Statistikdateien.
// Backup und Umzugsdatei ersetzen den Bestand, Statistikdateien ergänzen ihn.
func restoreData(data []byte, password string, apply, replace bool) (RestoreSummary, error) {
	if len(data) > backupFileLimit {
		return RestoreSummary{}, fmt.Errorf("Die Datei ist größer als 64 MB.")
	}
	var v BackupFile
	switch {
	case bytes.HasPrefix(data, []byte(backupMagic)):
		if password == "" {
			return RestoreSummary{}, fmt.Errorf("Bitte das Passwort des Backups eingeben.")
		}
		var e error
		if v, e = openBackup(data, password); e != nil {
			return RestoreSummary{}, e
		}
	case bytes.HasPrefix(data, []byte(transferMagic)):
		if strings.TrimSpace(password) == "" {
			return RestoreSummary{}, fmt.Errorf("Bitte den Transferschlüssel der alten Umzugsdatei eingeben.")
		}
		t, e := decryptTransfer(data, password)
		if e != nil {
			return RestoreSummary{}, e
		}
		v = BackupFile{Version: 1, Created: t.Created, Buckets: t.Buckets}
		for _, name := range transferBuckets {
			if v.Buckets[name] == nil {
				v.Buckets[name] = map[string]json.RawMessage{}
			}
		}
	case bytes.HasPrefix(bytes.TrimSpace(data[:min(len(data), 64)]), []byte("{")):
		return restoreStatistics(data, apply)
	default:
		return RestoreSummary{}, fmt.Errorf("Das ist keine itzStats-Backup-Datei.")
	}
	s, e := validateBackup(v)
	if e != nil {
		return s, e
	}
	return replaceData(v, s, apply, replace)
}
func restoreStatistics(data []byte, apply bool) (RestoreSummary, error) {
	t := time.Now()
	if len(data) > statisticsTransferLimit {
		return RestoreSummary{}, fmt.Errorf("Die Statistikdatei ist größer als 32 MB.")
	}
	v, e := readStatisticsTransfer(bytes.NewReader(data), t)
	s := RestoreSummary{Kind: "statistics", Created: v.Created, Jobs: len(v.Jobs)}
	if e != nil || !apply {
		return s, e
	}
	r, e := importStatisticsTransfer(v, t)
	if e != nil {
		return s, fmt.Errorf("Die Statistik konnte nicht gespeichert werden.")
	}
	s.Added, s.Skipped = r.Added, r.Skipped
	return s, nil
}

// safetyCopy hält den Stand vor dem Ersetzen fest. Diese Kopien werden nie automatisch gelöscht.
func safetyCopy() (string, error) {
	folder := filepath.Join(root, "Backups")
	if e := os.MkdirAll(folder, 0700); e != nil {
		return "", e
	}
	f, e := os.CreateTemp(folder, "vor-wiederherstellung-"+time.Now().Format("20060102-150405")+"-*.db")
	if e != nil {
		return "", e
	}
	e = db.View(func(tx *bolt.Tx) error { _, e := tx.WriteTo(f); return e })
	if e == nil {
		e = f.Sync()
	}
	if ce := f.Close(); e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return filepath.Base(f.Name()), nil
}
func replaceData(v BackupFile, s RestoreSummary, apply, replace bool) (RestoreSummary, error) {
	type entry struct {
		d    Device
		code string
	}
	var devices []entry
	e := func() error {
		maintenanceMu.Lock()
		defer maintenanceMu.Unlock()
		backupGuard.Lock()
		defer backupGuard.Unlock()
		mu.Lock()
		defer mu.Unlock()
		if e := db.View(func(tx *bolt.Tx) error {
			for name, n := range map[string]*int{"devices": &s.ExistingPrinters, "jobs": &s.ExistingJobs} {
				if b := tx.Bucket([]byte(name)); b != nil {
					*n = b.Stats().KeyN
				}
			}
			return nil
		}); e != nil {
			return e
		}
		if !apply {
			return nil
		}
		if s.ExistingPrinters+s.ExistingJobs > 0 && !replace {
			return fmt.Errorf("Hier sind bereits Daten vorhanden. Bitte das Ersetzen ausdrücklich bestätigen.")
		}
		var e error
		if s.Safety, e = safetyCopy(); e != nil {
			return fmt.Errorf("Die Sicherheitskopie konnte nicht erstellt werden. Es wurde nichts geändert.")
		}
		if e = db.Update(func(tx *bolt.Tx) error {
			for _, name := range backupBuckets {
				records, included := v.Buckets[name]
				if !included { // alte Umzugsdateien kennen Wartung und Kennzeichnungen nicht
					continue
				}
				if tx.Bucket([]byte(name)) != nil {
					if e := tx.DeleteBucket([]byte(name)); e != nil {
						return e
					}
				}
				b, e := tx.CreateBucket([]byte(name))
				if e != nil {
					return e
				}
				for k, raw := range records {
					value := []byte(raw)
					if name == "devices" {
						var d Device
						if e = json.Unmarshal(raw, &d); e != nil {
							return e
						}
						if !backupBrands[d.Brand] {
							continue
						}
						code := d.Secret
						if d.Secret, e = backupProtect(code, true); e != nil {
							return e
						}
						value = encode(d)
						devices = append(devices, entry{d, code})
					}
					if e = b.Put([]byte(k), value); e != nil {
						return e
					}
				}
			}
			return nil
		}); e != nil {
			return fmt.Errorf("Wiederherstellen fehlgeschlagen. Der bisherige Stand ist unverändert.")
		}
		// Alte Verbindungen beenden; sie dürfen danach nichts mehr speichern.
		for sn, w := range fleet {
			close(w.stop)
			delete(fleet, sn)
		}
		return nil
	}()
	if e != nil || !apply {
		return s, e
	}
	if v.UI != nil {
		_, _ = writeUISettings(root, string(encode(*v.UI)))
	}
	if v.Story != "" {
		_, _ = storeStoryName(root, v.Story)
	}
	for _, d := range devices {
		backupStart(d.d, d.code)
	}
	return s, nil
}
func backupFilename(t time.Time) string {
	return "itzStats-Backup-" + t.Format("2006-01-02") + ".itzbackup"
}
func createBackup(password string) (name string, data []byte, warnings []string, e error) {
	if e = backupPassword(password); e != nil {
		return
	}
	t := time.Now()
	v, e := collectBackup(t)
	if e != nil {
		return "", nil, nil, e
	}
	if data, e = sealBackup(v, password); e != nil {
		return "", nil, nil, e
	}
	return backupFilename(t), data, v.Warnings, nil
}
