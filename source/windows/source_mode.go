package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Never fall back to collecting locally if a paired server is unavailable.
func chooseMode(dir string) (string, error) {
	b, e := os.ReadFile(filepath.Join(dir, "desktop-mode"))
	if e == nil {
		m := strings.TrimSpace(string(b))
		if m == "local" || m == "server" {
			return m, nil
		}
		return "", fmt.Errorf("Ungültige Datenquellen-Konfiguration")
	}
	if !os.IsNotExist(e) {
		return "", e
	}
	if _, e = os.Stat(filepath.Join(dir, "green-link.dat")); e == nil {
		return "server", nil
	} else if !os.IsNotExist(e) {
		return "", e
	}
	return "", nil
}
func writeMode(dir, m string) error {
	if m != "server" && m != "local" {
		return fmt.Errorf("Ungültige Datenquelle")
	}
	f, e := os.CreateTemp(dir, "mode-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(m)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), filepath.Join(dir, "desktop-mode"))
}
