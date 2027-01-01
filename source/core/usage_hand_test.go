package main

import (
	"bufio"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestChooseUsageByHand(t *testing.T) {
	usageDB(t)
	l, cfg := server(t, 0)
	previous := ftpPort
	ftpPort = fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
	defer func() { ftpPort = previous }()
	data, e := tls.Listen("tcp", "127.0.0.1:0", cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer data.Close()
	port := data.Addr().(*net.TCPAddr).Port
	reads := 0
	session := func(c net.Conn) {
		defer c.Close()
		c.SetDeadline(time.Now().Add(6 * time.Second))
		send := func(s string) { fmt.Fprint(c, s+"\r\n") }
		pass := func(b []byte) {
			send("150 ok")
			if d, e := data.Accept(); e == nil {
				d.Write(b)
				d.Close()
			}
			send("226 done")
		}
		send("220 ready")
		for r := bufio.NewScanner(c); r.Scan(); {
			switch s := strings.Fields(r.Text()); s[0] {
			case "USER":
				send("331 pass")
			case "PASS":
				send("230 ok")
			case "FEAT":
				send("500 unknown")
			case "QUIT":
				send("221 bye")
				return
			case "PASV":
				send(fmt.Sprintf("227 Entering Passive Mode (127,0,0,1,%d,%d)", port/256, port%256))
			case "LIST":
				pass([]byte("-rw-r--r-- 1 1000 1000 100 Dec 01 2026 Katze.gcode.3mf\r\n"))
			case "RETR":
				reads++
				pass(archive())
			default:
				send("200 ok")
			}
		}
	}
	go func() {
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			session(c)
		}
	}()
	cert, _ := x509.ParseCertificate(cfg.Certificates[0].Certificate[0])
	oldKey := storageKey
	defer func() { storageKey = oldKey }()
	storageKey = make([]byte, 32)
	secret, e := protect("12345678", true)
	if e != nil {
		t.Fatal(e)
	}
	const sn = "ABCDEFGHIJ12"
	fleet[sn] = &Watch{d: Device{SN: sn, IP: "127.0.0.1", Secret: secret, FilePin: fmt.Sprintf("%x", sha256.Sum256(cert.RawSubjectPublicKeyInfo))}}
	at := now()
	save("jobs", "x", Job{ID: "x", SN: sn, Name: "plate_2.gcode", File: "Metadata/plate_2.gcode", State: "FINISH", Progress: 100, Start: at - 9000, Last: at - 8000, Seconds: 593})
	save("jobs", "f", Job{ID: "f", SN: sn, Name: "plate_2.gcode", File: "Metadata/plate_2.gcode", State: "FAILED", Progress: 50, Start: at - 7000, Last: at - 6000, Seconds: 300})
	save("jobs", "p", Job{ID: "p", SN: sn, Name: "Katze", State: "FINISH", Progress: 100, Start: at - 90000, Last: at - 89000, Seconds: 600, CachePlan: 620, Parts: []Material{{Type: "PLA", Grams: 5, Meters: 2}}})

	v, e := usageChoice("usageChoices", Device{Name: "x"})
	if e != nil {
		t.Fatal(e)
	}
	c := v.(usageChoices)
	if len(c.Past) != 1 || c.Past[0].ID != "p" || len(c.Files) == 0 || c.Files[0].Path != "/Katze.gcode.3mf" {
		t.Fatalf("%+v", c)
	}
	if _, e = usageChoice("usagePreview", Device{Name: "x", Secret: "/../etc/x.3mf"}); e == nil {
		t.Fatal("unsafe path")
	}
	if v, e = usageChoice("usagePreview", Device{Name: "x", Secret: c.Files[0].Path}); e != nil || len(v.(usagePreview).Parts) == 0 {
		t.Fatal(v, e)
	}
	if _, e = usageChoice("usageAssign", Device{Name: "x", Secret: "file:" + c.Files[0].Path}); e != nil || reads != 1 {
		t.Fatal(e, reads)
	}
	if _, e = usageChoice("usageAssign", Device{Name: "x", Secret: "job:p"}); e == nil {
		t.Fatal("assigned twice")
	}
	if _, e = usageChoice("usageAssign", Device{Name: "f", Secret: "job:p"}); e != nil {
		t.Fatal(e)
	}
	f := readJob("f")
	if len(f.Parts) != 0 || len(f.LossParts) != 1 || f.LossPlanGrams != 0 || f.State != "FAILED" {
		t.Fatalf("%+v", f)
	}
	for _, j := range checkedJobs(rows[Job]("jobs"), time.Now()) {
		if j.ID == "x" && (len(j.Parts) == 0 || j.RankCandidate) {
			t.Fatalf("%+v", j)
		}
	}
	if o, ok := onlineMap(readJob("x"), strings.Repeat("x", 43), time.Now()); !ok || !o.Facts.ManualMaterial {
		t.Fatal("online must see a manual entry")
	}
}
