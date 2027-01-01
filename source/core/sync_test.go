package main

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	bolt "go.etcd.io/bbolt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncIdentityAndReadOnly(t *testing.T) {
	dir := t.TempDir()
	s, e := loadSync(dir)
	if e != nil {
		t.Fatal(e)
	}
	parts := strings.Split(s.pairCode(), ".")
	if len(parts) != 3 || len(parts[1]) != 64 || len(parts[2]) != 64 {
		t.Fatal("invalid code")
	}
	old := s.pairCode()
	s2, e := loadSync(dir)
	if e != nil || s2.pairCode() != old {
		t.Fatal("not persistent", e)
	}
	if x, e := os.Stat(filepath.Join(dir, "sync-identity.json")); e != nil || x.Mode().Perm() != 0600 {
		t.Fatal(x, e)
	}
	db, e = bolt.Open(filepath.Join(dir, "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h := s.handler()
	call := func(op, token, addr string, secure bool) int {
		r := httptest.NewRequest("POST", "/v1/read", strings.NewReader(`{"Op":"`+op+`"}`))
		r.RemoteAddr = addr
		if secure {
			r.TLS = &tls.ConnectionState{}
		}
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	token := hex.EncodeToString(s.id.Token)
    // The new Core projection is read-only and uses the existing LAN token and TLS.
    if call("coreSnapshot", token, "192.168.1.2:1", true) != 200 ||
       call("coreSnapshot", "bad", "192.168.1.2:1", true) != 401 ||
       call("coreSnapshot", token, "192.168.1.2:1", false) != 403 ||
       call("coreSnapshot", token, "8.8.8.8:1", true) != 403 {
        t.Fatal("Core snapshot access rules")
    }
	if call("status", token, "192.168.1.2:1", true) != 200 || call("pair", token, "192.168.1.2:1", true) != 403 || call("personalMark", token, "192.168.1.2:1", true) != 403 || call("syncCode", token, "192.168.1.2:1", true) != 403 || call("status", "bad", "192.168.1.2:1", true) != 401 || call("status", token, "192.168.1.2:1", false) != 403 || call("status", token, "8.8.8.8:1", true) != 403 {
		t.Fatal("bad access rules")
	}
	if call("usageAssign", token, "192.168.1.2:1", true) != 403 {
		t.Fatal("read key may assign usage")
	}
	for _, op := range []string{"usageChoices", "usagePreview", "usageAssign"} {
		if !syncWriteAllowed(op) {
			t.Fatal("management key cannot use", op)
		}
	}
	if e = s.rotate(dir); e != nil {
		t.Fatal(e)
	}
	if s.pairCode() == old || call("status", token, "192.168.1.2:1", true) != 401 {
		t.Fatal("old token accepted")
	}
}
func TestSyncTLSHandshake(t *testing.T) {
	dir := t.TempDir()
	s, e := loadSync(dir)
	if e != nil {
		t.Fatal(e)
	}
	db, e = bolt.Open(filepath.Join(dir, "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	// Test loopback emulates the private LAN peer while preserving actual TLS.
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = "192.168.1.3:1234"
		s.handler().ServeHTTP(w, r)
	}))
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{s.cert}}
	srv.StartTLS()
	defer srv.Close()
	pin := sha256.Sum256(s.id.Cert)
	seen := false
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
		p := sha256.Sum256(cs.PeerCertificates[0].Raw)
		if p != pin {
			return fmt.Errorf("pin mismatch")
		}
		seen = true
		return nil
	}}}}
	req, e := http.NewRequest("POST", srv.URL+"/v1/read", strings.NewReader(`{"Op":"status"}`))
	if e != nil {
		t.Fatal(e)
	}
	req.Header.Set("Authorization", "Bearer "+hex.EncodeToString(s.id.Token))
	r, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	if !seen || r.StatusCode != 200 {
		t.Fatal("TLS not pinned or read failed", r.StatusCode)
	}
}

// Previously issued read tokens remain valid but can never perform writes.
func TestSyncManagementPermission(t *testing.T) {
 dir:=t.TempDir()
 s,e:=loadSync(dir);if e!=nil{t.Fatal(e)}
 db,e=bolt.Open(filepath.Join(dir,"db"),0600,nil);if e!=nil{t.Fatal(e)};defer db.Close()
 reader:=strings.Split(s.pairCode(),".")[2]
 h:=s.handler()
 call:=func(path,token,body,addr string,secure bool) (int,string){
  r:=httptest.NewRequest("POST",path,strings.NewReader(body));r.RemoteAddr=addr;if secure{r.TLS=&tls.ConnectionState{}}
  r.Header.Set("Authorization","Bearer "+token)
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w.Code,w.Body.String()
 }
 write:=`{"Op":"reminderSave","Data":{"Name":"on","IP":"10","Pin":"20","Secret":"frech"}}`
 if c,_:=call("/v1/write",reader,write,"192.168.1.2:1",true);c!=403{t.Fatalf("read-only write %d",c)}
 code,e:=s.setAdmin(dir,true);if e!=nil{t.Fatal(e)};admin:=strings.Split(code,".")[2]
 if admin==reader||!s.adminEnabled()||!strings.HasPrefix(code,"itz2."){t.Fatal("invalid separation")}
 if c,b:=call("/v1/read",admin,`{"Op":"syncAccess"}`,"192.168.1.2:1",true);c!=200||strings.TrimSpace(b)!="true"{t.Fatal(c,b)}
 if c,b:=call("/v1/read",reader,`{"Op":"syncAccess"}`,"192.168.1.2:1",true);c!=200||strings.TrimSpace(b)!="false"{t.Fatal(c,b)}
 if c,_:=call("/v1/write",admin,write,"8.8.8.8:1",true);c!=403{t.Fatal(c)}
 if c,_:=call("/v1/write",admin,write,"192.168.1.2:1",false);c!=403{t.Fatal(c)}
 if c,_:=call("/v1/write",admin,`{"Op":"syncAdminCreate"}`,"192.168.1.2:1",true);c!=403{t.Fatal(c)}
 if c,b:=call("/v1/write",admin,write,"192.168.1.2:1",true);c!=200||!strings.Contains(b,`"value":true`){t.Fatal(c,b)}
 if s2,e:=loadSync(dir);e!=nil||!s2.adminEnabled(){t.Fatal("management not persisted",e)}
 code2,e:=s.setAdmin(dir,true);if e!=nil||code2==code{t.Fatal("rotation failed",e)}
 if c,_:=call("/v1/write",admin,write,"192.168.1.2:1",true);c!=401{t.Fatal(c)}
 admin2:=strings.Split(code2,".")[2]
 if _,e=s.setAdmin(dir,false);e!=nil{t.Fatal(e)}
 if s.adminEnabled(){t.Fatal("admin still enabled")}
 if c,_:=call("/v1/write",admin2,write,"192.168.1.2:1",true);c!=401{t.Fatal(c)}
 if c,_:=call("/v1/read",reader,`{"Op":"status"}`,"192.168.1.2:1",true);c!=200{t.Fatal("reader revoked",c)}
}
