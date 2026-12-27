package main

import (
 "crypto/sha256"
 "encoding/hex"
 "io"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
type hubTestTransport struct { tr http.RoundTripper; target string }
func (t hubTestTransport) RoundTrip(req *http.Request)(*http.Response,error){
 r:=req.Clone(req.Context());r.URL.Host=t.target;return t.tr.RoundTrip(r)
}
func TestHubAdminPinned(t *testing.T){
 session:=strings.Repeat("a",64)
 count:=0
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  u,p,ok:=r.BasicAuth();if !ok||u!="itzstats"||p!="TestPassword123456"{w.WriteHeader(401);return}
  switch r.URL.Path {
  case "/": io.WriteString(w,"'X-ItzStats-Token':'"+session+"'")
  case "/api": if r.Header.Get("X-ItzStats-Token")!=session{w.WriteHeader(403);return};count++;io.WriteString(w,`{"value":true}`)
  default: w.WriteHeader(404)
  }
 }))
 defer server.Close()
 fp:=sha256.Sum256(server.Certificate().Raw)
 g,e:=newGreen("192.168.1.10","itz1."+hex.EncodeToString(fp[:])+"."+strings.Repeat("b",64));if e!=nil{t.Fatal(e)}
 g.cfg.Kind="hub";g.cfg.AdminPassword="TestPassword123456"
 g.client.Transport=hubTestTransport{g.client.Transport,strings.TrimPrefix(server.URL,"https://")}
 if _,e=g.hubWrite("maintenanceDone",Device{Name:"demo"});e!=nil{t.Fatal(e)}
 if _,e=g.hubWrite("syncRotate",Device{});e==nil{t.Fatal("unexpected privileged action")}
 if count!=1{t.Fatalf("writes: %d",count)}
 g.cfg.Kind="";if _,e=g.hubWrite("remove",Device{});e==nil{t.Fatal("non-hub admin allowed")}
}

func TestUnifiedManagementKey(t *testing.T){
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/v1/write"||r.Header.Get("Authorization")!="Bearer "+strings.Repeat("c",64){w.WriteHeader(403);return}
  io.WriteString(w,`{"value":true}`)
 }))
 defer server.Close()
 fp:=sha256.Sum256(server.Certificate().Raw)
 suffix:="."+hex.EncodeToString(fp[:])+"."+strings.Repeat("c",64)
 g,e:=newGreen("192.168.1.10","itz2"+suffix);if e!=nil{t.Fatal(e)}
 g.client.Transport=hubTestTransport{g.client.Transport,strings.TrimPrefix(server.URL,"https://")}
 if !g.writable(){t.Fatal("management key not detected")}
 if _,e=g.serverWrite("maintenanceDone",Device{Name:"demo"});e!=nil{t.Fatal(e)}
 if _,e=g.serverWrite("syncAdminCreate",Device{});e==nil{t.Fatal("privilege escalation")}
 ro,e:=newGreen("192.168.1.10","itz1"+suffix);if e!=nil||ro.writable(){t.Fatal("read key became management key")}
 if _,e=ro.serverWrite("remove",Device{});e==nil{t.Fatal("read key permitted to write")}
}
