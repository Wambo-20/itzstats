package main

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"io"
	"net"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

func TestSilenceAction(t *testing.T) {
	for _, c := range []struct {
		printing          bool
		silent, sinceFull int64
		want              string
	}{
		{true, 59, 9000, ""}, {true, 60, 9000, "request"}, {true, 60, 299, ""}, {true, 299, 300, "request"},
		{true, 300, 299, ""}, {true, 300, 300, "reconnect"}, {false, 9000, 9000, ""},
	} {
		if got := silenceAction(c.printing, c.silent, c.sinceFull); got != c.want {
			t.Fatal(c, got)
		}
	}
	// Dauerhafte Funkstille: nie mehr als eine Abfrage je fünf Minuten.
	last := int64(0)
	for at := int64(0); at < 7200; at += 5 {
		if silenceAction(true, at, at-last) != "" {
			if at-last < 300 {
				t.Fatal("zu häufige Abfrage")
			}
			last = at
		}
	}
}

// quietPrinter ist ein kleiner MQTT-Server, der nur auf Abfragen oder send antwortet.
type quietPrinter struct {
	mu       sync.Mutex
	conn     net.Conn
	sn       string
	reply    string
	mute     bool
	connects int
	requests int
}

func (p *quietPrinter) send(body string) {
	topic := "device/" + p.sn + "/report"
	data := append([]byte{0, byte(len(topic))}, topic...)
	data = append(data, `{"print":{`+body+`}}`...)
	head := []byte{48}
	for n := len(data); ; {
		b := byte(n % 128)
		if n /= 128; n > 0 {
			head = append(head, b|128)
			continue
		}
		head = append(head, b)
		break
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.conn != nil {
		p.conn.Write(append(head, data...))
	}
}
func (p *quietPrinter) counts() (int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.connects, p.requests
}
func (p *quietPrinter) serve(l net.Listener) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func() {
			defer c.Close()
			r := bufio.NewReader(c)
			for {
				kind, err := r.ReadByte()
				if err != nil {
					return
				}
				size, shift := 0, 0
				for {
					b, err := r.ReadByte()
					if err != nil {
						return
					}
					size |= int(b&127) << shift
					shift += 7
					if b < 128 {
						break
					}
				}
				data := make([]byte, size)
				if _, err = io.ReadFull(r, data); err != nil {
					return
				}
				p.mu.Lock()
				answer := false
				switch kind >> 4 {
				case 1:
					p.connects++
					p.conn = c
					c.Write([]byte{32, 2, 0, 0})
				case 8:
					c.Write([]byte{144, 3, data[0], data[1], 0})
				case 12:
					c.Write([]byte{208, 0})
				case 3:
					if bytes.Contains(data, []byte("pushall")) {
						p.requests++
						answer = !p.mute
					}
				}
				p.mu.Unlock()
				if answer {
					p.send(p.reply)
				}
			}
		}()
	}
}

func TestSilentPrinterIsAskedAgain(t *testing.T) {
	oldDB, oldFleet, oldClock, oldTick := db, fleet, clock, statusTick
	var err error
	db, err = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	var skipped atomic.Int64
	clock = func() time.Time { return time.Now().Add(time.Duration(skipped.Load()) * time.Second) }
	statusTick = 10 * time.Millisecond
	fleet = map[string]*Watch{}
	template := httptest.NewTLSServer(nil)
	cfg := template.TLS.Clone()
	cfg.NextProtos = nil
	template.Close()

	const running, paused, finished = `"gcode_state":"RUNNING","subtask_name":"Teil","subtask_id":"7","mc_percent":0`, `"gcode_state":"PAUSE","subtask_name":"Teil","subtask_id":"7","mc_percent":0`, `"gcode_state":"FINISH","mc_percent":100`
	quiet := &quietPrinter{sn: "QUIET1234567", reply: running}
	pausing := &quietPrinter{sn: "PAUSE1234567", reply: paused}
	chatty := &quietPrinter{sn: "CHATTY123456", reply: running}
	idle := &quietPrinter{sn: "IDLE12345678", reply: finished}
	all := []*quietPrinter{quiet, pausing, chatty, idle}
	for i, p := range all {
		ip := "127.0.0." + string(rune('1'+i))
		l, err := tls.Listen("tcp", ip+":8883", cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		go p.serve(l)
		start(Device{Name: p.sn, IP: ip, SN: p.sn}, "code")
	}
	defer func() {
		mu.Lock()
		for _, w := range fleet {
			close(w.stop)
		}
		mu.Unlock()
		time.Sleep(300 * time.Millisecond)
		mu.Lock()
		db.Close()
		db, fleet, clock, statusTick = oldDB, oldFleet, oldClock, oldTick
		mu.Unlock()
	}()
	wait := func(what string, ok func() bool) {
		t.Helper()
		for i := 0; i < 500; i++ {
			if ok() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("nicht eingetreten: ", what)
	}
	seen := func(p *quietPrinter) (Job, int64) {
		mu.Lock()
		defer mu.Unlock()
		return fleet[p.sn].job, now() - fleet[p.sn].seen
	}
	pass := func(seconds int64, talking ...*quietPrinter) {
		t.Helper()
		skipped.Add(seconds)
		for _, p := range talking {
			p.send(`"nozzle_temper":219.8`)
			wait("Meldung "+p.sn, func() bool { _, silent := seen(p); return silent < 5 })
		}
		time.Sleep(60 * time.Millisecond)
	}
	for _, p := range all {
		wait("erster Status "+p.sn, func() bool { _, n := p.counts(); _, silent := seen(p); return n == 1 && silent < 5 })
	}
	// Normaler Betrieb über 5 Minuten: keine zusätzlichen Abfragen.
	for range 7 {
		pass(50, quiet, pausing, chatty)
	}
	for _, p := range all {
		if c, n := p.counts(); c != 1 || n != 1 {
			t.Fatalf("%s: %d Verbindungen, %d Abfragen im Normalbetrieb", p.sn, c, n)
		}
	}
	// Zwei Drucker verstummen 65 s lang. Nur sie werden gefragt, je einmal.
	pass(40, chatty)
	pass(25, chatty)
	for _, p := range []*quietPrinter{quiet, pausing} {
		wait("Abfrage "+p.sn, func() bool { _, n := p.counts(); _, silent := seen(p); return n == 2 && silent < 5 })
	}
	pass(50, quiet, pausing, chatty)
	if j, _ := seen(quiet); j.Partial || j.Seconds < 460 || j.Seconds > 475 || j.State != "RUNNING" {
		t.Fatalf("Zeit nicht lückenlos: %+v", j)
	}
	if j, _ := seen(pausing); j.Partial || j.Seconds != 0 || j.State != "PAUSE" {
		t.Fatalf("Pause verändert: %+v", j)
	}
	for _, p := range []*quietPrinter{chatty, idle} {
		if c, n := p.counts(); c != 1 || n != 1 {
			t.Fatalf("%s: %d Verbindungen, %d Abfragen", p.sn, c, n)
		}
	}
	// Antwortet der Drucker gar nicht, wird später einmal neu verbunden.
	// Die Zeit danach bleibt eine ehrliche Lücke.
	quiet.mu.Lock()
	quiet.mute = true
	quiet.mu.Unlock()
	pass(240, pausing, chatty)
	if c, n := quiet.counts(); c != 1 || n != 2 {
		t.Fatal("zu früh erneut gefragt", c, n)
	}
	pass(65, pausing, chatty)
	mu.Lock()
	link := fleet[quiet.sn].s.Link
	mu.Unlock()
	if link != "Offline · neuer Versuch in 30 s" {
		t.Fatal("keine Neuverbindung", link)
	}
	if _, n := quiet.counts(); n != 2 {
		t.Fatal("Abfragegrenze verletzt", n)
	}
}
