package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Schreibt das alte Umzugsformat, damit das Lesen dauerhaft geprüft bleibt.
func encryptTransfer(t Transfer) (data []byte, key string, err error) {
	k := make([]byte, 32)
	if _, err = rand.Read(k); err != nil {
		return
	}
	a, err := transferGCM(k)
	if err != nil {
		return nil, "", err
	}
	n := make([]byte, a.NonceSize())
	if _, err = rand.Read(n); err != nil {
		return
	}
	p, err := json.Marshal(t)
	if err != nil {
		return nil, "", err
	}
	data = append([]byte(transferMagic), n...)
	data = a.Seal(data, n, p, []byte(transferMagic))
	if len(data) > transferLimit {
		return nil, "", fmt.Errorf("Export größer als 64 MiB")
	}
	return data, hex.EncodeToString(k), nil
}

const testPassword = "Käse mit 8 Löchern"

// installation simuliert ein eigenständiges itzStats mit eigenem Zugangsschlüssel.
func installation(t *testing.T, key string) (started *[]string) {
	t.Helper()
	oldRoot, oldDB, oldProtect, oldStart, oldRounds, oldFleet := root, db, backupProtect, backupStart, backupKeyRounds, fleet
	root = t.TempDir()
	d, e := bolt.Open(filepath.Join(root, "statistik.db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	db, fleet, backupKeyRounds = d, map[string]*Watch{}, 1000
	backupProtect = func(s string, encrypt bool) (string, error) {
		if encrypt {
			return key + ":" + s, nil
		}
		if !strings.HasPrefix(s, key+":") {
			return "", fmt.Errorf("fremder Schlüssel")
		}
		return strings.TrimPrefix(s, key+":"), nil
	}
	started = &[]string{}
	backupStart = func(d Device, code string) { *started = append(*started, d.SN+"="+code) }
	t.Cleanup(func() {
		d.Close()
		root, db, backupProtect, backupStart, backupKeyRounds, fleet = oldRoot, oldDB, oldProtect, oldStart, oldRounds, oldFleet
	})
	return started
}
func put(t *testing.T, bucket, key string, v any) {
	t.Helper()
	if e := save(bucket, key, v); e != nil {
		t.Fatal(e)
	}
}
func fillInstallation(t *testing.T, key string) {
	t.Helper()
	bambu := Device{Name: "Werkstatt", IP: "192.168.178.100", SN: "01P00A123456", Secret: key + ":ABCDEFGH", Pin: strings.Repeat("a", 64)}
	moon := backupDevice{Device: Device{Name: "Voron", IP: "192.168.178.101", SN: "MOON12345678", Secret: key + ":geheim", Brand: "moonraker", HardwareSerial: "hw"}, Port: "7125", HistorySince: 5}
	put(t, "devices", bambu.SN, bambu)
	put(t, "devices", moon.SN, moon)
	job := Job{ID: "0000000001000-" + bambu.SN, SN: bambu.SN, Name: "Benchy", Start: 1000, Last: 1100, Seconds: 100, State: "FINISH", Parts: []Material{{Grams: 1.25, Meters: .42}}}
	put(t, "jobs", job.ID, job)
	imported := Job{ID: "alt", SN: "Altgerät 1", Last: 900, State: "FINISH", Imported: true}
	put(t, "jobs", imported.ID, imported)
	put(t, personalMarkBucket, job.ID, PersonalPrintMark{job.ID, "test", 1200})
	put(t, "maintenance", bambu.SN, maintenanceEntry{SN: bambu.SN, Profile: "generic-fdm", Marks: map[string]maintenanceMark{"clean": {1100, 100}}})
	put(t, "reminderPrefs", "prefs", ReminderPrefs{true, 18, 21, "frech"})
	put(t, "notificationState", "state", NotificationState{Seen: map[string]bool{"foo": true}})
	put(t, "onlineSync", "config", map[string]string{"Key": "ONLINE-" + key})
	if _, e := writeUISettings(root, `{"Theme":"dark"}`); e != nil {
		t.Fatal(e)
	}
	if _, e := storeStoryName(root, "Itz"); e != nil {
		t.Fatal(e)
	}
}
func rawBucket(bucket string) map[string]string {
	out := map[string]string{}
	db.View(func(tx *bolt.Tx) error {
		if b := tx.Bucket([]byte(bucket)); b != nil {
			return b.ForEach(func(k, v []byte) error { out[string(k)] = string(v); return nil })
		}
		return nil
	})
	return out
}

func TestBackupMovesEverything(t *testing.T) {
	installation(t, "alt")
	fillInstallation(t, "alt")
	want := map[string]map[string]string{}
	for _, name := range backupBuckets {
		want[name] = rawBucket(name)
	}
	name, data, warnings, e := createBackup(testPassword)
	if e != nil || len(warnings) != 0 || !strings.HasPrefix(name, "itzStats-Backup-") || !strings.HasSuffix(name, ".itzbackup") {
		t.Fatal(name, warnings, e)
	}
	for _, secret := range []string{"ABCDEFGH", "geheim", "Benchy", "ONLINE", "192.168"} {
		if bytes.Contains(data, []byte(secret)) {
			t.Fatal("unverschlüsselt:", secret)
		}
	}

	started := installation(t, "neu")
	put(t, "onlineSync", "config", map[string]string{"Key": "ONLINE-neu"})
	s, e := restoreData(data, testPassword, false, false)
	if e != nil || s.Kind != "backup" || s.Jobs != 2 || s.ExistingJobs != 0 || len(rawBucket("jobs")) != 0 || len(*started) != 0 {
		t.Fatal("Vorschau", s, e)
	}
	if _, e = restoreData(data, testPassword, true, false); e != nil {
		t.Fatal(e)
	}
	wantPrinters := 2
	if !backupBrands["moonraker"] {
		wantPrinters = 1
		if len(s.Unsupported) != 1 || s.Unsupported[0] != "Voron" {
			t.Fatal("nicht unterstützter Drucker fehlt im Hinweis", s)
		}
	}
	if s.Printers != wantPrinters || len(*started) != wantPrinters {
		t.Fatal(s, *started)
	}
	for _, name := range backupBuckets {
		got := rawBucket(name)
		if name == "devices" {
			if len(got) != wantPrinters || !strings.Contains(got["01P00A123456"], "neu:ABCDEFGH") {
				t.Fatal("Drucker", got)
			}
			continue
		}
		if string(encode(got)) != string(encode(want[name])) {
			t.Fatalf("%s: %v statt %v", name, got, want[name])
		}
	}
	if u, _ := readUISettings(root); u.Theme != "dark" {
		t.Fatal("Einstellungen fehlen")
	}
	if n, _ := storyNameAt(root); n != "Itz" {
		t.Fatal("Storyname fehlt")
	}
	if !strings.Contains(rawBucket("onlineSync")["config"], "ONLINE-neu") {
		t.Fatal("Onlinekopplung verändert")
	}
}
func TestRestoreReplacesOnlyWithConsentAndKeepsCopy(t *testing.T) {
	installation(t, "alt")
	fillInstallation(t, "alt")
	_, data, _, e := createBackup(testPassword)
	if e != nil {
		t.Fatal(e)
	}
	installation(t, "neu")
	put(t, "jobs", "vorhanden", Job{ID: "vorhanden", SN: "X", Last: 1})
	put(t, "trash", "weg", Job{ID: "weg", SN: "X", Last: 1})
	w := &Watch{stop: make(chan struct{})}
	fleet["X"] = w
	if s, e := restoreData(data, testPassword, true, false); e == nil || s.ExistingJobs != 1 {
		t.Fatal("ohne Zustimmung ersetzt", s, e)
	}
	if len(rawBucket("jobs")) != 1 || fleet["X"] != w {
		t.Fatal("Bestand verändert")
	}
	s, e := restoreData(data, testPassword, true, true)
	if e != nil {
		t.Fatal(e)
	}
	select {
	case <-w.stop:
	default:
		t.Fatal("alte Verbindung läuft weiter")
	}
	if fleet["X"] != nil || rawBucket("jobs")["vorhanden"] != "" || len(rawBucket("trash")) != 0 {
		t.Fatal("nicht ersetzt")
	}
	c, e := bolt.Open(filepath.Join(root, "Backups", s.Safety), 0600, &bolt.Options{ReadOnly: true})
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	c.View(func(tx *bolt.Tx) error {
		if tx.Bucket([]byte("jobs")).Get([]byte("vorhanden")) == nil {
			t.Fatal("Sicherheitskopie unvollständig")
		}
		return nil
	})
	// Beliebig oft wiederherstellbar; die tägliche Sicherung räumt die Kopien nicht weg.
	if _, e = restoreData(data, testPassword, true, true); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 9; i++ {
		if e = dailySnapshot(root, time.Date(2027, 1, 1+i, 12, 0, 0, 0, time.UTC)); e != nil {
			t.Fatal(e)
		}
	}
	copies, _ := filepath.Glob(filepath.Join(root, "Backups", "vor-wiederherstellung-*.db"))
	if len(copies) != 2 {
		t.Fatal(copies)
	}
}
func TestRestoreRejectsWithoutChanges(t *testing.T) {
	installation(t, "alt")
	fillInstallation(t, "alt")
	_, data, _, e := createBackup(testPassword)
	if e != nil {
		t.Fatal(e)
	}
	before := string(encode(rawBucket("jobs")))
	broken := append([]byte(nil), data...)
	broken[len(broken)-1] ^= 1
	invalid := func(change func(*BackupFile)) []byte {
		v, e := openBackup(data, testPassword)
		if e != nil {
			t.Fatal(e)
		}
		change(&v)
		b, e := sealBackup(v, testPassword)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for name, c := range map[string]struct {
		data     []byte
		password string
	}{
		"falsches Passwort": {data, "falsches Passwort"},
		"kein Passwort":     {data, ""},
		"beschädigt":        {broken, testPassword},
		"abgeschnitten":     {data[:40], testPassword},
		"leer":              {nil, testPassword},
		"fremde Datei":      {[]byte("PK\x03\x04"), testPassword},
		"neuere Version":    {invalid(func(v *BackupFile) { v.Version = 2 }), testPassword},
		"unbekannte Daten":  {invalid(func(v *BackupFile) { v.Buckets["neu"] = map[string]json.RawMessage{} }), testPassword},
		"öffentliche IP": {invalid(func(v *BackupFile) {
			v.Buckets["devices"]["01P00A123456"] = encode(Device{Name: "x", SN: "01P00A123456", IP: "1.1.1.1", Secret: "ABCDEFGH"})
		}), testPassword},
		"fehlerhafter Druck": {invalid(func(v *BackupFile) { v.Buckets["jobs"]["alt"] = json.RawMessage(`{"ID":"anders"}`) }), testPassword},
	} {
		if _, e := restoreData(c.data, c.password, true, true); e == nil {
			t.Error("angenommen:", name)
		}
	}
	if string(encode(rawBucket("jobs"))) != before {
		t.Fatal("Bestand verändert")
	}
	if _, e := os.Stat(filepath.Join(root, "Backups")); e == nil {
		t.Fatal("unnötige Sicherheitskopie")
	}
	if _, _, _, e = createBackup("kurz"); e == nil {
		t.Fatal("kurzes Passwort angenommen")
	}
}
func TestBackupReportsUnreadableRecords(t *testing.T) {
	installation(t, "alt")
	if _, _, _, e := createBackup(testPassword); e == nil {
		t.Fatal("leeres Backup erstellt")
	}
	fillInstallation(t, "alt")
	put(t, "devices", "01P00A999999", Device{Name: "Fremd", IP: "192.168.178.9", SN: "01P00A999999", Secret: "woanders:ABCDEFGH"})
	put(t, "jobs", "kaputt", Job{ID: "kaputt", SN: "X", Start: 10, Last: 5})
	_, data, warnings, e := createBackup(testPassword)
	if e != nil || len(warnings) != 2 || !strings.Contains(warnings[0], "Fremd") {
		t.Fatal(warnings, e)
	}
	if s, e := restoreData(data, testPassword, false, false); e != nil || s.Jobs != 2 {
		t.Fatal(s, e)
	}
}
func TestRestoreReadsOldFiles(t *testing.T) {
	sn := "01P00A123456"
	job := Job{ID: "0000000001000-" + sn, SN: sn, Name: "Alt", Start: 1000, Last: 1100, Seconds: 100, State: "FINISH"}
	old, key, e := encryptTransfer(Transfer{Version: 1, Created: 1200, Buckets: map[string]map[string]json.RawMessage{
		"devices": {sn: encode(Device{Name: "Alt", IP: "192.168.178.100", SN: sn, Secret: "ABCDEFGH"})},
		"jobs":    {job.ID: encode(job)},
	}})
	if e != nil {
		t.Fatal(e)
	}
	started := installation(t, "neu")
	put(t, "trash", "weg", Job{ID: "weg", SN: "X", Last: 1})
	put(t, "maintenance", sn, maintenanceEntry{SN: sn, Profile: "generic-fdm"})
	if _, e = restoreData(old, strings.Repeat("0", 64), true, true); e == nil {
		t.Fatal("falscher Schlüssel angenommen")
	}
	if s, e := restoreData(old, " "+key+"\n", true, false); e != nil || s.Printers != 1 || s.Jobs != 1 || len(*started) != 1 {
		t.Fatal(s, e, *started)
	}
	if len(rawBucket("trash")) != 0 || len(rawBucket("maintenance")) != 1 {
		t.Fatal("alte Umzugsdatei falsch übernommen")
	}
	// Statistikdatei ergänzt, ohne etwas zu ersetzen.
	t0 := time.Now()
	stats := encode(makeStatisticsTransfer([]Job{job, {ID: "zweiter", SN: "Y", State: "FINISH", Start: 2000, Last: 2100, Seconds: 100}}, t0))
	if s, e := restoreData(stats, "", false, false); e != nil || s.Kind != "statistics" || s.Jobs != 2 || len(rawBucket("jobs")) != 1 {
		t.Fatal(s, e)
	}
	if s, e := restoreData(stats, "", true, false); e != nil || s.Added != 1 || s.Skipped != 1 || len(rawBucket("devices")) != 1 {
		t.Fatal(s, e)
	}
}
