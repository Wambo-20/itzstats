package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var installMu sync.Mutex
var installStarted bool

func copyFile(src, dst string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	if e == nil {
		e = out.Sync()
	}
	ce := out.Close()
	if e == nil {
		e = ce
	}
	return e
}

func installRelease(expected string) error {
	installMu.Lock()
	defer installMu.Unlock()
	if installStarted {
		return fmt.Errorf("Ein Update wird bereits installiert")
	}
	x, e := refreshRelease()
	if e != nil {
		return e
	}
	if !x.Installable || x.Latest != expected {
		return fmt.Errorf("Update hat sich geändert. Bitte erneut prüfen.")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	// Stage beside the installed EXE: replacement must be on the same volume.
	dir, e := os.MkdirTemp(filepath.Dir(exe), ".itzStats-update-")
	if e != nil {
		return fmt.Errorf("Programmordner nicht beschreibbar. Bitte itzStats in einen eigenen Ordner entpacken.")
	}
	started := false
	defer func() {
		if !started {
			os.RemoveAll(dir)
		}
	}()
	b, e := downloadRelease(x)
	if e != nil {
		return e
	}
	data, e := extractUpdate(b)
	if e != nil {
		return e
	}
	payload := filepath.Join(dir, "new.exe")
	if e = os.WriteFile(payload, data, 0700); e != nil {
		return e
	}
	// Retain Internet origin where the destination filesystem supports it.
	_ = os.WriteFile(payload+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0600)
	helper := filepath.Join(dir, "helper.exe")
	if e = copyFile(exe, helper); e != nil {
		return e
	}
	if e = copyFile(exe, filepath.Join(dir, "previous.exe")); e != nil {
		return e
	}
	h := sha256.Sum256(data)
	self, e := windows.GetCurrentProcess()
	if e != nil {
		return e
	}
	var parent windows.Handle
	if e = windows.DuplicateHandle(self, self, self, &parent, windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, true, 0); e != nil {
		return e
	}
	defer windows.CloseHandle(parent)
	cmd := exec.Command(helper, "--apply-update", strconv.FormatUint(uint64(parent), 10), hex.EncodeToString(h[:]))
	cmd.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: []syscall.Handle{syscall.Handle(parent)}}
	if e = cmd.Start(); e != nil {
		return fmt.Errorf("Update-Helfer konnte nicht gestartet werden: %w", e)
	}
	// Don't shut down until the helper has opened and checked our executable.
	ready := filepath.Join(dir, "ready")
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return fmt.Errorf("Update-Helfer meldet sich nicht. Die bisherige Version läuft weiter.")
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = cmd.Process.Release()
	started = true
	installStarted = true
	ui.Dispatch(func() { ui.Terminate() })
	return nil
}

func fileDigest(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func runUpdateHelper(args []string) error {
	if len(args) != 2 || !shaPattern.MatchString(args[1]) {
		return fmt.Errorf("Ungültiger Update-Aufruf")
	}
	n, e := strconv.ParseUint(args[0], 10, 64)
	if e != nil {
		return e
	}
	parent := windows.Handle(n)
	defer windows.CloseHandle(parent)
	me, e := os.Executable()
	if e != nil {
		return e
	}
	dir := filepath.Dir(me)
	if filepath.Base(me) != "helper.exe" || !strings.HasPrefix(filepath.Base(dir), ".itzStats-update-") {
		return fmt.Errorf("Ungültiger Update-Ordner")
	}
	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	if e = windows.QueryFullProcessImageName(parent, 0, &buf[0], &size); e != nil {
		return e
	}
	target := windows.UTF16ToString(buf[:size])
	if !strings.EqualFold(filepath.Dir(target), filepath.Dir(dir)) {
		return fmt.Errorf("Update-Ziel stimmt nicht überein")
	}
	old := filepath.Join(dir, "previous.exe")
	payload := filepath.Join(dir, "new.exe")
	meHash, e := fileDigest(me)
	if e != nil {
		return e
	}
	oldHash, e := fileDigest(old)
	if e != nil || oldHash != meHash {
		return fmt.Errorf("Sicherung stimmt nicht überein")
	}
	targetHash, e := fileDigest(target)
	if e != nil || targetHash != meHash {
		return fmt.Errorf("Installierte Version stimmt nicht überein")
	}
	if e = os.WriteFile(filepath.Join(dir, "ready"), []byte("ready"), 0600); e != nil {
		return e
	}
	result, e := windows.WaitForSingleObject(parent, 60000)
	if e != nil || result != windows.WAIT_OBJECT_0 {
		return fmt.Errorf("itzStats wurde nicht vollständig beendet. Bitte manuell aktualisieren.")
	}
	digest, e := fileDigest(payload)
	if e != nil || !strings.EqualFold(digest, args[1]) {
		return fmt.Errorf("Update-Prüfsumme stimmt nicht mehr")
	}
	if e = replaceProgram(payload, target); e != nil {
		return fmt.Errorf("Austausch fehlgeschlagen. Die bisherige Version bleibt erhalten: %w", e)
	}
	// Normal Windows shell launch, without elevation, exclusions or security bypass.
	if e = launchUpdated(target); e != nil {
		if restore := replaceProgram(old, target); restore != nil {
			return fmt.Errorf("Neustart fehlgeschlagen. Sicherung: %s (%v)", old, restore)
		}
		_ = launchUpdated(target)
		return fmt.Errorf("Neustart fehlgeschlagen. Vorherige Version wiederhergestellt: %w", e)
	}
	return nil
}

func replaceProgram(from, to string) error {
	a, e := windows.UTF16PtrFromString(from)
	if e != nil {
		return e
	}
	b, e := windows.UTF16PtrFromString(to)
	if e != nil {
		return e
	}
	return windows.MoveFileEx(a, b, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}
func launchUpdated(target string) error {
	r, _, _ := shell.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(ptr("open"))), uintptr(unsafe.Pointer(ptr(target))), 0, 0, 1)
	if r <= 32 {
		return fmt.Errorf("Windows-Startfehler %d", r)
	}
	return nil
}
