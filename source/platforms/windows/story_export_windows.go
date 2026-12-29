package main

import (
	"bytes"
	"encoding/base64"
 "encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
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

func saveDiagnosticJSON(data string) (string,error) {
 if len(data)==0||len(data)>64<<10||!json.Valid([]byte(data)){return "",fmt.Errorf("Ungültige Druckdiagnose")}
 var header struct{ Schema string `json:"schema"` }
 if json.Unmarshal([]byte(data),&header)!=nil||header.Schema!="itzstats-job-diagnostic-v1"{return "",fmt.Errorf("Ungültiges Diagnoseformat")}
 dir,e:=windows.KnownFolderPath(windows.FOLDERID_Downloads,0);if e!=nil{return "",e}
 f,e:=os.CreateTemp(dir,"itzStats-Diagnose-*.json");if e!=nil{return "",e}
 _,e=f.WriteString(data+"\n");ce:=f.Close();if e==nil{e=ce}
 if e!=nil{os.Remove(f.Name());return "",e}
 return f.Name(),nil
}

// Speichert unter dem vorgesehenen Namen und überschreibt nie eine vorhandene Datei.
func saveBackupFile(name string, data []byte) (string, error) {
	dir, e := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	if e != nil {
		return "", e
	}
	base, ext := strings.TrimSuffix(name, filepath.Ext(name)), filepath.Ext(name)
	path := filepath.Join(dir, name)
	var f *os.File
	for i := 2; ; i++ {
		f, e = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e == nil {
			break
		}
		if !os.IsExist(e) || i > 999 {
			return "", e
		}
		path = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
	}
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	if ce := f.Close(); e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(path)
		return "", e
	}
	openFolder(dir)
	return path, nil
}
