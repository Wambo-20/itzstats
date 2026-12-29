package main

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"testing"
)

func TestSubnetAndCert(t *testing.T) {
	hosts, e := privateHosts("192.168.178.42/24")
	if e != nil || len(hosts) != 254 || hosts[0] != "192.168.178.1" || hosts[253] != "192.168.178.254" {
		t.Fatal(hosts, e)
	}
	for _, x := range []string{"1.1.1.0/24", "192.168.0.0/16", "::1/128", "192.168.0.0/31"} {
		if _, e = privateHosts(x); e == nil {
			t.Fatal(x)
		}
	}
	c := &x509.Certificate{Subject: pkix.Name{CommonName: "01P00A123456"}, Issuer: pkix.Name{Organization: []string{"Bambu Lab"}}}
	if d, ok := certDevice(c, "192.168.178.100"); !ok || d.SN != "01P00A123456" {
		t.Fatal(d, ok)
	}
	c.Issuer = pkix.Name{Organization: []string{"Other"}}
	if _, ok := certDevice(c, "192.168.178.100"); ok {
		t.Fatal("other broker")
	}
}
