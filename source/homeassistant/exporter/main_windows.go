package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	bolt "go.etcd.io/bbolt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

func unprotect(s string) (string, error) {
	b, e := base64.StdEncoding.DecodeString(s)
	if e != nil || len(b) == 0 {
		return "", fmt.Errorf("Zugangscode nicht lesbar")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out); e != nil {
		return "", e
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return string(unsafe.Slice(out.Data, int(out.Size))), nil
}
func export() error {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return fmt.Errorf("LOCALAPPDATA fehlt")
	}
	path := filepath.Join(base, "itzStats", "statistik.db")
	if s, e := os.Stat(path); e != nil || s.IsDir() {
		return fmt.Errorf("itzStats-Datenbank nicht gefunden: %s", path)
	}
	db, e := bolt.Open(path, 0600, &bolt.Options{ReadOnly: true, Timeout: 2 * time.Second})
	if e != nil {
		return fmt.Errorf("Datenbank belegt oder nicht lesbar. itzStats unten rechts im Tray wirklich beenden und erneut versuchen.")
	}
	defer db.Close()
	t := Transfer{Version: 1, Created: time.Now().Unix(), Buckets: map[string]map[string]json.RawMessage{}}
	e = db.View(func(tx *bolt.Tx) error {
		for _, name := range transferBuckets {
			b := tx.Bucket([]byte(name))
			if b == nil {
				continue
			}
			r := map[string]json.RawMessage{}
			t.Buckets[name] = r
			if e := b.ForEach(func(k, v []byte) error {
				if v == nil || !json.Valid(v) {
					return fmt.Errorf("Datensatz nicht lesbar: %s", name)
				}
				if name == "devices" {
					var d TransferDevice
					if e := json.Unmarshal(v, &d); e != nil {
						return e
					}
					code, e := unprotect(d.Secret)
					if e != nil || len(code) != 8 || strings.ContainsAny(code, "\r\n\x00") {
						return fmt.Errorf("Zugangscode eines Druckers nicht lesbar. Bitte als derselbe Windows-Benutzer starten.")
					}
					d.Secret = code
					v, e = json.Marshal(d)
					if e != nil {
						return e
					}
				}
				r[string(k)] = append(json.RawMessage(nil), v...)
				return nil
			}); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return e
	}
	if len(t.Buckets["devices"])+len(t.Buckets["jobs"]) == 0 {
		return fmt.Errorf("Keine Drucker oder Drucke vorhanden")
	}
	data, key, e := encryptTransfer(t)
	if e != nil {
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	dst := filepath.Join(filepath.Dir(exe), "itzStats-Transfer-"+time.Now().Format("20060102-150405")+".itztransfer")
	f, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(dst)
		return e
	}
	fmt.Printf("\nExport erfolgreich: %d Drucker, %d Druckauftraege.\n\nDatei: %s\n\nTransferschluessel (privat halten):\n%s\n\n", len(t.Buckets["devices"]), len(t.Buckets["jobs"]), dst, key)
	fmt.Println("In Home Assistant: itzStats > Einstellungen > Windows-Umzug. Datei und Schluessel eingeben.\nWindows-Client beendet lassen, bis der Green uebernommen hat.")
	return nil
}
func main() {
	fmt.Println("itzStats - Windows-Umzug\nDie alte Datenbank wird nur gelesen. Keine Daten werden gesendet.")
	if e := export(); e != nil {
		fmt.Println("\nFEHLER:", e)
	}
	fmt.Println("\nEnter zum Schliessen.")
	bufio.NewReader(os.Stdin).ReadString('\n')
}
