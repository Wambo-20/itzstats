package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Story preferences are separate from print statistics and work in desktop read-only mode.
func cleanStoryName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > 32 {
		return "", fmt.Errorf("Maximal 32 Zeichen für den Benutzernamen")
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return "", fmt.Errorf("Ungültiges Zeichen im Benutzernamen")
		}
	}
	return name, nil
}
func storyNameAt(dir string) (string, error) {
	b, e := os.ReadFile(filepath.Join(dir, "story-name.txt"))
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	return cleanStoryName(string(b))
}
func storeStoryName(dir, name string) (string, error) {
	name, e := cleanStoryName(name)
	if e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, "story-name-*.tmp")
	if e != nil {
		return "", e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(name)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = os.Rename(f.Name(), filepath.Join(dir, "story-name.txt"))
	}
	return name, e
}

// The original existing wording is retained. Additional confirmed variants can
// be appended per milestone without changing achievement or notification state.
func storyQuotes() map[string][][]string {
	out := map[string][][]string{}
	for key, group := range jokes {
		for _, q := range group {
			out[key] = append(out[key], []string{q})
		}
	}
	out["distance"][3] = append(out["distance"][3], "Zehn Kilometer. Langsam wäre ein Kilometerzähler am Drucker angebracht. Ach ne, haste ja jetzt.")
	out["time"][4] = append(out["time"][4], "Tausend Stunden. Gib dem Ding endlich einen Mitarbeiterausweis.")
	return out
}
