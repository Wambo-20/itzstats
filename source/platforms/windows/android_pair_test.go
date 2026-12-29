package main
import (
 "crypto/sha256"
 "encoding/hex"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
 "crypto/tls"
)
func TestAndroidPairCert(t *testing.T){
 c,p,e:=androidPairCert();if e!=nil{t.Fatal(e)}
 h:=sha256.Sum256(c.Certificate[0]);if p!=hex.EncodeToString(h[:]){t.Fatal("pin mismatch")}
}
func TestAndroidPairOnce(t *testing.T){
 s:=&androidPairSession{offer:androidPairOffer{Nonce:strings.Repeat("a",64)},deadline:time.Now().Add(time.Minute)}
 code:="itz2."+strings.Repeat("b",64)+"."+strings.Repeat("c",64)
 req:=func(nonce string,ip string,tlsEnabled bool)int{
  r:=httptest.NewRequest("POST","https://example.test/pair",strings.NewReader(`{"nonce":"`+nonce+`","code":"`+code+`"}`))
  r.RemoteAddr=ip+":1234";if tlsEnabled{r.TLS=&tls.ConnectionState{}}else{r.TLS=nil}
  w:=httptest.NewRecorder();s.handle(w,r);return w.Code
 }
 if req("wrong","192.168.10.2",true)!=http.StatusForbidden{t.Fatal("wrong nonce accepted")}
 if req(s.offer.Nonce,"8.8.8.8",true)!=http.StatusForbidden{t.Fatal("public client accepted")}
 if req(s.offer.Nonce,"192.168.10.2",false)!=http.StatusForbidden{t.Fatal("cleartext accepted")}
 if req(s.offer.Nonce,"192.168.10.2",true)!=204{t.Fatal("valid offer rejected")}
 if req(s.offer.Nonce,"192.168.10.2",true)!=409{t.Fatal("replay accepted")}
}
