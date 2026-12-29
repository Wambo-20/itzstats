package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

//go:embed medals/*.3mf
var medals embed.FS

func reward(root, name string) (string, error) {
	_, best := series(rows[Job]("jobs"), time.Now())
	n, err := strconv.Atoi(name)
	if err != nil || n < 1 || n > best || strconv.Itoa(n) != name {
		return "", fmt.Errorf("Medaillenziel noch nicht erreicht")
	}
	data, e := medals.ReadFile("medals/" + name + ".3mf")
	if e != nil {
		return "", e
	}
	dir := filepath.Join(root, "Medaillen")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	dst := filepath.Join(dir, "itzStats-"+name+"-Tage.3mf")
	f, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if os.IsExist(e) {
		return dst, nil
	}
	if e != nil {
		return "", e
	}
	_, e = f.Write(data)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(dst)
		return "", e
	}
	return dst, nil
}
