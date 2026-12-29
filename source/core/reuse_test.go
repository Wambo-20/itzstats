package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestStrictFTPS(t *testing.T) {
	for _, ver := range []uint16{tls.VersionTLS12, tls.VersionTLS13} {
		t.Run(tls.VersionName(ver), func(t *testing.T) {
			l, cfg := server(t, 0)
			cfg.MinVersion = ver
			cfg.MaxVersion = ver
			previous := ftpPort
			ftpPort = fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
			defer func() { ftpPort = previous }()
			go func() {
				c, e := l.Accept()
				if e != nil {
					return
				}
				defer c.Close()
				c.SetDeadline(time.Now().Add(10 * time.Second))
				send := func(s string) { fmt.Fprint(c, s+"\r\n") }
				send("220 ready")
				r := bufio.NewScanner(c)
				var data net.Listener
				defer func() {
					if data != nil {
						data.Close()
					}
				}()
				var prot bool
				for r.Scan() {
					cmd := strings.Fields(r.Text())[0]
					switch cmd {
					case "USER":
						send("331 pass")
					case "PASS":
						send("230 ok")
					case "FEAT":
						send("500 unknown")
					case "PROT":
						prot = r.Text() == "PROT P"
						send("200 ok")
					case "QUIT":
						send("221 bye")
						return
					case "PASV":
						data, e = tls.Listen("tcp", "127.0.0.1:0", cfg)
						if e != nil {
							return
						}
						port := data.Addr().(*net.TCPAddr).Port
						send(fmt.Sprintf("227 Entering Passive Mode (127,0,0,1,%d,%d)", port/256, port%256))
					case "LIST", "RETR":
						if !prot || data == nil {
							send("425 no protected channel")
							return
						}
						send("150 data")
						d, e := data.Accept()
						data.Close()
						if e != nil {
							return
						}
						d.SetDeadline(time.Now().Add(3 * time.Second))
						tc := d.(*tls.Conn)
						if tc.Handshake() != nil || !tc.ConnectionState().DidResume {
							d.Close()
							send("522 SSL connection failed: session reuse required")
							continue
						}
						if cmd == "LIST" {
							io.WriteString(d, "-rw-r--r-- 1 owner group 292 Jun 20 12:31 Black cat tree ornament.gcode.3mf\r\n")
						} else {
							d.Write(archive())
						}
						d.Close()
						send("226 done")
					default:
						send("200 ok")
					}
				}
			}()
			c, pin, e := files(Device{IP: "127.0.0.1"}, "testcode")
			if e != nil || pin == "" {
				t.Fatal(e)
			}
			defer c.Quit()
			for _, dir := range []string{"/", "/cache"} {
				a, e := c.List(dir)
				if e != nil || len(a) != 1 {
					t.Fatalf("%s: %v (%d files)", dir, e, len(a))
				}
			}
			p, n, e := readMedia(c, "/cache/Black cat tree ornament.gcode.3mf", Job{Plate: "plate_2.gcode", State:"FINISH",Start:100,Last:432100,Seconds:432000})
			if e != nil || len(p) != 2 {
				t.Fatal(e, n, p)
			}
 p,n,e=readMedia(c,"/cache/Black cat tree ornament.gcode.3mf",Job{Plate:"plate_2.gcode",State:"FINISH",Start:100,Last:400,Seconds:300})
 if e!=nil||len(p)!=0||!strings.Contains(n,"Datei abgelehnt"){t.Fatal("120 h file wrongly attributed to 5 min",e,n,p)}
		})
	}
}
