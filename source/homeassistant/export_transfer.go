package main

import (
	"encoding/json"
	"fmt"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Export a single consistent DB snapshot, re-encrypting device codes with the
// random transfer key (not the installation-specific key).
func exportTransfer() ([]byte, string, error) {
	pairMu.Lock()
	defer pairMu.Unlock()
	t := Transfer{Version: 1, Created: time.Now().Unix(), Buckets: map[string]map[string]json.RawMessage{}}
	e := db.View(func(tx *bolt.Tx) error {
		for _, name := range transferBuckets {
			records := map[string]json.RawMessage{}
			t.Buckets[name] = records
			b := tx.Bucket([]byte(name))
			if b == nil {
				continue
			}
			if e := b.ForEach(func(k, v []byte) error {
				if v == nil || !json.Valid(v) {
					return fmt.Errorf("Ungültiger Datensatz in %s", name)
				}
				value := append([]byte(nil), v...)
				if name == "devices" {
					var d Device
					if e := json.Unmarshal(v, &d); e != nil {
						return e
					}
					code, e := protect(d.Secret, false)
					if e != nil {
						return fmt.Errorf("Druckerzugang nicht lesbar; bitte Zugangscode am Drucker aktualisieren")
					}
					d.Secret = code
					value = encode(d)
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
		return nil, "", e
	}
	if len(t.Buckets["devices"])+len(t.Buckets["jobs"]) == 0 {
		return nil, "", fmt.Errorf("Keine Drucker oder Druckaufträge vorhanden")
	}
	if _, e = validateTransfer(t); e != nil {
		return nil, "", e
	}
	return encryptTransfer(t)
}
