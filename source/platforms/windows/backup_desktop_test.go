package main

import (
	"encoding/base64"
	"strconv"
	"testing"
)

func TestDesktopBackupUpload(t *testing.T) {
	installation(t, "pc")
	fillInstallation(t, "pc")
	oldMode := desktopMode
	defer func() { desktopMode = oldMode }()
	desktopMode = "server"
	if _, e := backupRequest("backupSave", Device{Secret: testPassword}); e == nil {
		t.Fatal("Servermodus darf lokal nichts sichern")
	}
	desktopMode = "local"
	_, data, _, e := createBackup(testPassword)
	if e != nil {
		t.Fatal(e)
	}
	send := func(offset, end int) error {
		_, e := backupRequest("backupChunk", Device{Name: "a", Port: strconv.Itoa(offset), Secret: base64.StdEncoding.EncodeToString(data[offset:end])})
		return e
	}
	half := len(data) / 2
	if e = send(0, half); e != nil {
		t.Fatal(e)
	}
	if e = send(half+1, len(data)); e == nil {
		t.Fatal("Lücke angenommen")
	}
	if e = send(half, len(data)); e != nil {
		t.Fatal(e)
	}
	if _, e = backupRequest("backupRestore", Device{Name: "b", Secret: testPassword}); e == nil {
		t.Fatal("fremde Datei angenommen")
	}
	v, e := backupRequest("backupRestore", Device{Name: "a", Secret: testPassword, Brand: "preview"})
	if s, ok := v.(RestoreSummary); e != nil || !ok || s.Jobs != 2 || s.Printers != 2 || s.ExistingJobs != 2 {
		t.Fatal(v, e)
	}
	if _, e = backupRequest("backupRestore", Device{Name: "a", Secret: testPassword, Brand: "apply"}); e == nil {
		t.Fatal("ohne Zustimmung ersetzt")
	}
}
