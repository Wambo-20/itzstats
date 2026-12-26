package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

func saveStoryPNG(data string) (string, error) {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(data, prefix) || len(data) > 16<<20 {
		return "", fmt.Errorf("Ungültiges Story-Bild")
	}
	b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(data, prefix))
	if e != nil {
		return "", fmt.Errorf("Ungültiges Story-Bild")
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width != 1080 || cfg.Height != 1920 {
		return "", fmt.Errorf("Story-Bild muss 1080 × 1920 Pixel groß sein")
	}
	if _, e = png.Decode(bytes.NewReader(b)); e != nil {
		return "", fmt.Errorf("Story-Bild konnte nicht gelesen werden")
	}
	dir, e := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	if e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, "itzStats-Story-*.png")
	if e != nil {
		return "", e
	}
	_, e = f.Write(b)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}
