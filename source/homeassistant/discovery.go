package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

// This is discovery only: no MQTT login, password or device commands.
// Certificates are hints, not trusted identities; pairing still requires a user-provided code.
func certDevice(c *x509.Certificate, ip string) (Device, bool) {
	if c == nil {
		return Device{}, false
	}
	cn := strings.TrimSpace(c.Subject.CommonName)
	low := strings.ToLower(cn)
	suffix := strings.HasSuffix(low, ".bambulab.com")
	if suffix {
		cn = cn[:len(cn)-len(".bambulab.com")]
	}
	issuer := strings.ToLower(c.Issuer.String() + " " + c.Subject.String())
	if !serial.MatchString(cn) || (!suffix && !strings.Contains(issuer, "bambu")) {
		return Device{}, false
	}
	return Device{Name: "Bambu " + cn, IP: ip, SN: cn}, true
}
func privateHosts(cidr string) ([]string, error) {
	_, sub, e := net.ParseCIDR(strings.TrimSpace(cidr))
	if e != nil {
		return nil, fmt.Errorf("Bitte lokales IPv4-Netz eingeben, z. B. 192.168.178.0/24")
	}
	ones, bits := sub.Mask.Size()
	if bits != 32 || ones < 24 || ones > 30 || !local(sub.IP.String()) {
		return nil, fmt.Errorf("Nur privates IPv4-Netz /24 bis /30 (maximal 254 Adressen)")
	}
	base := sub.IP.To4()
	out := []string{}
	for i := 1; i < (1<<uint(32-ones))-1; i++ {
		ip := net.IPv4(base[0], base[1], base[2], base[3]+byte(i)).String()
		if !local(ip) {
			return nil, fmt.Errorf("Nur private Adressen")
		}
		out = append(out, ip)
	}
	return out, nil
}

var subnetScanMu sync.Mutex

func scanSubnet(cidr string) ([]Device, error) {
	if !subnetScanMu.TryLock() {
		return nil, fmt.Errorf("Eine Netzwerksuche läuft bereits")
	}
	defer subnetScanMu.Unlock()
	hosts, e := privateHosts(cidr)
	if e != nil {
		return nil, e
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	out := []Device{}
	tasks := make(chan string)
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range tasks {
				// No application credentials/data are sent in the probe.
				conn, e := tls.DialWithDialer(&net.Dialer{Timeout: 1200 * time.Millisecond}, "tcp", net.JoinHostPort(ip, "8883"), &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12})
				if e != nil {
					continue
				}
				cs := conn.ConnectionState()
				conn.Close()
				if len(cs.PeerCertificates) > 0 {
					if d, ok := certDevice(cs.PeerCertificates[0], ip); ok {
						mu.Lock()
						out = append(out, d)
						mu.Unlock()
					}
				}
			}
		}()
	}
	for _, ip := range hosts {
		tasks <- ip
	}
	close(tasks)
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return out[i].IP < out[j].IP })
	return out, nil
}
