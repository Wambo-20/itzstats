package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	bolt "go.etcd.io/bbolt"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProgress(t *testing.T) {
	var j Job
	for _, p := range []struct {
		at int64
		s  string
	}{{1, "RUNNING"}, {31, "PAUSE"}, {61, "RUNNING"}, {91, "FINISH"}, {101, "FINISH"}} {
		j.step(Packet{State: p.s}, "abc", p.at)
	}
	if j.Seconds != 60 || j.Last != 91 || j.State != "FINISH" {
		t.Fatal(j)
	}
	if j.step(Packet{State: "IDLE"}, "abc", 102) {
		t.Fatal("duplicate")
	}
	j.step(Packet{State: "RUNNING"}, "abc", 120)
	j.step(Packet{State: "FAILED"}, "abc", 550)
	if j.Seconds != 0 || !j.Partial {
		t.Fatal(j)
	}
}
func TestStore(t *testing.T) {
	var e error
	file := t.TempDir() + "/test.db"
	db, e = bolt.Open(file, 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	w := &Watch{d: Device{SN: "SN1234567890"}}
	fleet[w.d.SN] = w
	for _, s := range []string{"RUNNING", "PAUSE", "RUNNING", "FINISH", "FINISH"} {
		w.record([]byte(fmt.Sprintf(`{"print":{"gcode_state":"%s","subtask_name":"Frosch","mc_percent":10}}`, s)), "")
	}
	db.Close()
	db, e = bolt.Open(file, 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	j := latest(w.d.SN)
	if len(rows[Job]("jobs")) != 1 || j.Name != "Frosch" || j.State != "FINISH" {
		t.Fatal(j)
	}
}
func archive() []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("Metadata/slice_info.config")
	io.WriteString(f, `<config><plate><metadata key="index" value="1"/><filament type="PETG" used_g="21.5" used_m="7"/></plate><plate><metadata key="index" value="2"/><metadata key="prediction" value="432000"/><filament type="PLA" color="#FF0000" used_g="12" used_m="4"/><filament type="PLA" used_g="3" used_m="1"/></plate></config>`)
	z.Close()
	return b.Bytes()
}
func TestPlates(t *testing.T) {
	a := archive()
	if _, e := parse3mf(a, ""); e == nil {
		t.Fatal("ambiguous plates")
	}
	p, e := parse3mf(a, "Metadata/plate_2.gcode")
	if e != nil || len(p) != 2 || p[0].Meters != 4 || p[1].Grams != 3 {
		t.Fatal(p, e)
	}
	if _, e = parse3mf([]byte("bad"), ""); e == nil {
		t.Fatal("invalid")
	}
}
func TestPaths(t *testing.T) {
	if local("8.8.8.8") || !local("192.168.10.2") || len(candidates(Job{File: "../bad"})) != 0 {
		t.Fatal()
	}
}
func server(t *testing.T, port int) (net.Listener, *tls.Config) {
	s := httptest.NewTLSServer(nil)
	cfg := s.TLS.Clone()
	cfg.NextProtos = nil
	s.Close()
	l, e := tls.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port), cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { l.Close() })
	return l, cfg
}
func TestReadOnlyMQTT(t *testing.T) {
	l, _ := server(t, 8883)
	ch := make(chan string, 1)
	go func() {
		c, e := l.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(5 * time.Second))
		r := bufio.NewReader(c)
		packet := func() []byte {
			r.ReadByte()
			n, _ := r.ReadByte()
			data := make([]byte, n)
			io.ReadFull(r, data)
			return data
		}
		packet()
		c.Write([]byte{32, 2, 0, 0})
		d := packet()
		if len(d) < 2 {
			return
		}
		c.Write([]byte{144, 3, d[0], d[1], 0})
		if !bytes.Contains(packet(), []byte("pushall")) {
			return
		}
		topic := "device/SN1234567890/report"
		body := append([]byte{0, byte(len(topic))}, []byte(topic)...)
		body = append(body, []byte(`{"print":{"gcode_state":"RUNNING"}}`)...)
		c.Write(append([]byte{48, byte(len(body))}, body...))
		packet()
	}()
	c, pin, e := connect(Device{IP: "127.0.0.1", SN: "SN1234567890"}, "00000000", func(_ mqtt.Client, m mqtt.Message) { ch <- string(m.Payload()) })
	if e != nil || pin == "" {
		t.Fatal(e)
	}
	defer c.Disconnect(0)
	select {
	case msg := <-ch:
		if !strings.Contains(msg, "RUNNING") {
			t.Fatal(msg)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no report")
	}
}
func TestFiles(t *testing.T) {
	l, cfg := server(t, 0)
	ftpPort = fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
	defer func() { ftpPort = "990" }()
	data, e := tls.Listen("tcp", "127.0.0.1:0", cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer data.Close()
	port := data.Addr().(*net.TCPAddr).Port
	go func() {
		c, e := l.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(6 * time.Second))
		r := bufio.NewScanner(c)
		send := func(s string) { fmt.Fprint(c, s+"\r\n") }
		send("220 ready")
		for r.Scan() {
			s := strings.Fields(r.Text())
			switch s[0] {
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
			case "RETR":
				send("150 ok")
				d, e := data.Accept()
				if e != nil {
					return
				}
				d.Write(archive())
				d.Close()
				send("226 done")
			default:
				send("200 ok")
			}
		}
	}()
	cert, _ := x509.ParseCertificate(cfg.Certificates[0].Certificate[0])
	pin := fmt.Sprintf("%x", sha256.Sum256(cert.RawSubjectPublicKeyInfo))
	p, n, _ := extract(Device{IP: "127.0.0.1", FilePin: pin}, "12345678", Job{File: "A.3mf", Plate: "plate_2.gcode", State:"FINISH",Start:100,Last:432100,Seconds:432000})
	if len(p) != 2 {
		t.Fatal(n)
	}
}

func TestInventoryFTPS(t *testing.T) {
	l, cfg := server(t, 0)
	ftpPort = fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
	defer func() { ftpPort = "990" }()
	data, e := tls.Listen("tcp", "127.0.0.1:0", cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer data.Close()
	port := data.Addr().(*net.TCPAddr).Port
	go func() {
		c, e := l.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(6 * time.Second))
		r := bufio.NewScanner(c)
		send := func(s string) { fmt.Fprint(c, s+"\r\n") }
		send("220 ready")
		for r.Scan() {
			s := strings.Fields(r.Text())
			switch s[0] {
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
			case "LIST", "NLST":
				send("150 ok")
				d, e := data.Accept()
				if e != nil {
					return
				}
				d.Write([]byte("-rw-r--r-- 1 owner group 292 Jun 20 12:31 Black cat tree ornament.gcode.3mf\r\n"))
				d.Close()
				send("226 done")
			default:
				send("200 ok")
			}
		}
	}()
	cert, _ := x509.ParseCertificate(cfg.Certificates[0].Certificate[0])
	pin := fmt.Sprintf("%x", sha256.Sum256(cert.RawSubjectPublicKeyInfo))
	conn, _, e := files(Device{IP: "127.0.0.1", FilePin: pin}, "12345678")
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Quit()
	r := inventory(conn, Job{Name: "Black_cat_tree_ornament"})
	if len(r.Names) != 8 || len(r.Lines) != 10 || len(r.Hints) != 8 {
		t.Fatal(r)
	}
}
