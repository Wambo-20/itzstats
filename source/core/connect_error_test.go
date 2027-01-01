package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/eclipse/paho.mqtt.golang/packets"
)

func TestConnectErrorsExplainTheCause(t *testing.T) {
	d := Device{IP: "127.0.0.1", SN: "SN1234567890"}
	try := func(d Device) *connectError {
		t.Helper()
		_, _, e := connect(d, "geheim12", func(mqtt.Client, mqtt.Message) {})
		var c *connectError
		if !errors.As(e, &c) {
			t.Fatalf("unexplained error %v", e)
		}
		for _, private := range []string{"geheim12", d.IP, d.SN} {
			if strings.Contains(c.text+c.short, private) {
				t.Fatalf("message exposes %q: %s", private, c.text)
			}
		}
		return c
	}
	if c := try(d); !strings.Contains(c.text, "antwortet nicht") {
		t.Fatal("closed port:", c.text)
	}

	l, _ := server(t, 8883)
	reply := make(chan []byte, 1)
	go func() {
		answer := []byte(nil)
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			select {
			case answer = <-reply:
			default:
			}
			c.SetDeadline(time.Now().Add(3 * time.Second))
			buf := make([]byte, 512)
			c.Read(buf)
			c.Write(answer)
			c.Close()
		}
	}()
	// 5 is what a printer answers to a wrong code, 4 is the older variant.
	for _, code := range []byte{5, 4} {
		reply <- []byte{32, 2, 0, code}
		if c := try(d); !strings.Contains(c.text, "Zugangscode stimmt nicht") {
			t.Fatal("wrong code:", c.text)
		}
	}
	reply <- []byte{}
	if c := try(d); c.short != "Gegenstelle hat sofort getrennt" {
		t.Fatal("closed at once:", c.text)
	}
	pinned := d
	pinned.Pin = "anderer"
	if c := try(pinned); !strings.Contains(c.text, "neu hinzu") || c.short != "Geräteschlüssel geändert" {
		t.Fatal("changed key:", c.text)
	}
}

func TestConnectErrorFallbacks(t *testing.T) {
	timeout := &net.OpError{Op: "read", Err: &net.DNSError{IsTimeout: true}}
	for want, err := range map[string]error{
		"antwortet nicht":               fmt.Errorf("%w : %w", packets.ErrorNetworkError, timeout),
		"TLS-Verbindung fehlgeschlagen": errors.New("tls: handshake failure 192.168.1.5"),
		"unbekannter Fehler":            errors.New("etwas mit 192.168.1.5"),
	} {
		if c := explainConnect(err); c.short != want || strings.Contains(c.text, "192.168") {
			t.Fatal(want, c)
		}
	}
	if explainConnect(nil).short != "antwortet nicht" {
		t.Fatal("unfinished attempt")
	}
	if got := offlineLink(explainConnect(packets.ErrorRefusedNotAuthorised)); got != "Offline · neuer Versuch in 30 s · Zugangscode abgelehnt" {
		t.Fatal(got)
	}
	if offlineLink(nil) != "Offline · neuer Versuch in 30 s" || offlineLink(io.EOF) != offlineLink(nil) {
		t.Fatal("plain status changed")
	}
}
