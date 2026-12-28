package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type syncIdentity struct { Cert, Key, Token []byte; AdminToken []byte `json:",omitempty"` }
type syncState struct {
	mu   sync.RWMutex
	id   syncIdentity
	cert tls.Certificate
}

var syncService *syncState

func makeSyncIdentity() (syncIdentity, error) {
	var id syncIdentity
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return id, e
	}
	n, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if e != nil {
		return id, e
	}
	now := time.Now()
	x := x509.Certificate{SerialNumber: n, Subject: pkix.Name{CommonName: "itzStats Green"}, NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(15, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	if hubMode() {
  x.Subject = pkix.Name{CommonName: "itzStats Hub"}
  x.DNSNames = []string{"itzstats.local", "localhost"}
  if h, err := os.Hostname(); err == nil && h != "" && h != "localhost" && h != "itzstats" {
   x.DNSNames = append(x.DNSNames, h, h+".local")
  }
 }
 id.Cert, e = x509.CreateCertificate(rand.Reader, &x, &x, &k.PublicKey, k)
	if e != nil {
		return id, e
	}
	id.Key, e = x509.MarshalECPrivateKey(k)
	if e != nil {
		return id, e
	}
	id.Token = make([]byte, 32)
	_, e = rand.Read(id.Token)
	return id, e
}
func syncCertificate(id syncIdentity) (tls.Certificate, error) {
	k, e := x509.ParseECPrivateKey(id.Key)
	if e != nil {
		return tls.Certificate{}, e
	}
	c, e := x509.ParseCertificate(id.Cert)
	if e != nil {
		return tls.Certificate{}, e
	}
	if len(id.Token) != 32 || (len(id.AdminToken)!=0 && len(id.AdminToken)!=32) || !k.PublicKey.Equal(c.PublicKey) {
		return tls.Certificate{}, fmt.Errorf("Sync-Identität ungültig")
	}
	return tls.Certificate{Certificate: [][]byte{id.Cert}, PrivateKey: k, Leaf: c}, nil
}
func writeIdentity(dir string, id syncIdentity) error {
	p, e := json.Marshal(id)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, "sync-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(p)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), filepath.Join(dir, "sync-identity.json"))
}
func loadSync(dir string) (*syncState, error) {
	p := filepath.Join(dir, "sync-identity.json")
	b, e := os.ReadFile(p)
	var id syncIdentity
	if os.IsNotExist(e) {
		id, e = makeSyncIdentity()
		if e == nil {
			e = writeIdentity(dir, id)
		}
	} else if e == nil {
		e = json.Unmarshal(b, &id)
	}
	if e != nil {
		return nil, e
	}
	c, e := syncCertificate(id)
	if e != nil {
		return nil, e
	}
	return &syncState{id: id, cert: c}, nil
}
func (s *syncState) pairCode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pin := sha256.Sum256(s.id.Cert)
	return "itz1." + hex.EncodeToString(pin[:]) + "." + hex.EncodeToString(s.id.Token)
}
func (s *syncState) rotate(dir string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.id
	id.Token = make([]byte, 32)
	if _, e := rand.Read(id.Token); e != nil {
		return e
	}
	if e := writeIdentity(dir, id); e != nil {
		return e
	}
	s.id = id
	return nil
}
// Management permission is separately issued by the authenticated server UI.
func (s *syncState) setAdmin(dir string, enable bool) (string,error) {
 s.mu.Lock();defer s.mu.Unlock()
 id:=s.id
 id.AdminToken=nil
 if enable { id.AdminToken=make([]byte,32); if _,e:=rand.Read(id.AdminToken);e!=nil{return "",e} }
 if e:=writeIdentity(dir,id);e!=nil{return "",e}
 s.id=id
 if !enable{return "",nil}
 pin:=sha256.Sum256(id.Cert)
 return "itz2."+hex.EncodeToString(pin[:])+"."+hex.EncodeToString(id.AdminToken),nil
}
func (s *syncState) adminEnabled() bool {
 s.mu.RLock();defer s.mu.RUnlock();return len(s.id.AdminToken)==32
}
func syncWriteAllowed(op string) bool {
 switch op {
 case "scan","pair","remove","maintenanceDone","maintenanceSelect","personalMark","retry","reminderSave": return true
 }
 return false
}
func (s *syncState) handler() http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  host,_,e:=net.SplitHostPort(r.RemoteAddr);ip:=net.ParseIP(host)
  if e!=nil||ip==nil||!ip.IsPrivate()||r.TLS==nil {http.Error(w,"Nur TLS im privaten Netzwerk",403);return}
  write:=r.URL.Path=="/v1/write"
  if (!write&&r.URL.Path!="/v1/read")||r.Method!="POST"{http.NotFound(w,r);return}
  auth:=[]byte(r.Header.Get("Authorization"))
  s.mu.RLock()
  readOK:=subtle.ConstantTimeCompare(auth,[]byte("Bearer "+hex.EncodeToString(s.id.Token)))==1
  adminOK:=len(s.id.AdminToken)==32 && subtle.ConstantTimeCompare(auth,[]byte("Bearer "+hex.EncodeToString(s.id.AdminToken)))==1
  s.mu.RUnlock()
  if !readOK&&!adminOK{http.Error(w,"Nicht autorisiert",401);return}
  if write&&!adminOK{http.Error(w,"Nur lesender Zugriff",403);return}
  max:=int64(1024);if write {max=16<<10}
  r.Body=http.MaxBytesReader(w,r.Body,max)
  var msg struct {Op string;Data Device}
  d:=json.NewDecoder(r.Body)
  if e:=d.Decode(&msg);e!=nil{http.Error(w,"Ungültige Anfrage",400);return}
  if e:=d.Decode(new(any));e!=io.EOF{http.Error(w,"Ungültige Anfrage",400);return}
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("Content-Type","application/json")
  if write{
   if !syncWriteAllowed(msg.Op){http.Error(w,"Aktion nicht freigegeben",403);return}
   value,e:=request(msg.Op,msg.Data)
   reply:=struct{Value any `json:"value"`;Error string `json:"error,omitempty"`}{Value:value}
   if e!=nil{reply.Error=e.Error()}
   json.NewEncoder(w).Encode(reply);return
  }
  switch msg.Op {
  case "syncAccess": json.NewEncoder(w).Encode(adminOK);return
  case "status","achievements","notificationLog","reminderPrefs","maintenanceState":
  default: http.Error(w,"Nur lesender Zugriff",403);return
  }
  value,e:=request(msg.Op,Device{})
  if e!=nil{http.Error(w,"Statistik nicht verfügbar",500);return}
  json.NewEncoder(w).Encode(value)
 })
}
func serveSync(s *syncState) {
	if s == nil {
		return
	}
	server := &http.Server{Addr: "0.0.0.0:8766", Handler: s.handler(), TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{s.cert}}, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 4096}
	if e := server.ListenAndServeTLS("", ""); e != nil {
		log.Print("Windows-Verbindung konnte nicht gestartet werden: ", strings.Split(e.Error(), "\n")[0])
	}
}

// Android's authenticated loopback UI may reuse a management key without rotating it.
func(s *syncState) androidPairKey(dir string, admin bool)(string,error){
 if !admin{return s.pairCode(),nil}
 s.mu.Lock();defer s.mu.Unlock()
 id:=s.id
 if len(id.AdminToken)!=32{
  id.AdminToken=make([]byte,32)
  if _,e:=rand.Read(id.AdminToken);e!=nil{return "",e}
  if e:=writeIdentity(dir,id);e!=nil{return "",e}
  s.id=id
 }
 pin:=sha256.Sum256(id.Cert)
 return "itz2."+hex.EncodeToString(pin[:])+"."+hex.EncodeToString(id.AdminToken),nil
}
