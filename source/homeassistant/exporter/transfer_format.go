package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const transferMagic = "itzStats-transfer-v1\n"
const transferLimit = 64 << 20

var transferBuckets = []string{"devices", "jobs", "trash", "slicerCache", "reminderPrefs", "reminderSent", "notificationState"}

type Transfer struct {
	Version int
	Created int64
	Buckets map[string]map[string]json.RawMessage
}
type TransferDevice struct{ Name, IP, SN, Secret, Pin, FilePin string }

func transferGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("Ungültiger Transferschlüssel")
	}
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(block)
}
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
func decryptTransfer(data []byte, key string) (t Transfer, err error) {
	k, e := hex.DecodeString(strings.TrimSpace(key))
	if e != nil {
		return t, fmt.Errorf("Ungültiger Transferschlüssel")
	}
	a, e := transferGCM(k)
	if e != nil {
		return t, e
	}
	if len(data) > transferLimit || len(data) < len(transferMagic)+a.NonceSize()+a.Overhead() || string(data[:len(transferMagic)]) != transferMagic {
		return t, fmt.Errorf("Keine gültige itzStats-Transferdatei")
	}
	data = data[len(transferMagic):]
	p, e := a.Open(nil, data[:a.NonceSize()], data[a.NonceSize():], []byte(transferMagic))
	if e != nil {
		return t, fmt.Errorf("Schlüssel falsch oder Datei beschädigt")
	}
	if e = json.Unmarshal(p, &t); e != nil || t.Version != 1 || t.Buckets == nil {
		return t, fmt.Errorf("Transferformat nicht unterstützt")
	}
	allowed := map[string]bool{}
	for _, name := range transferBuckets {
		allowed[name] = true
	}
	for name, rows := range t.Buckets {
		if !allowed[name] {
			return t, fmt.Errorf("Unbekannter Datentyp")
		}
		for k, v := range rows {
			if len(k) == 0 || len(k) > 32768 || !json.Valid(v) {
				return t, fmt.Errorf("Ungültiger Datensatz")
			}
		}
	}
	if len(t.Buckets["devices"])+len(t.Buckets["jobs"]) == 0 {
		return t, fmt.Errorf("Transfer enthält weder Drucker noch Aufträge")
	}
	return t, nil
}
