package main

import (
 "crypto/ecdsa"
 "crypto/elliptic"
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "crypto/tls"
 "crypto/x509"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "math/big"
 "net"
 "net/http"
 "sync"
 "time"

 qrcode "github.com/skip2/go-qrcode"
)

type androidPairOffer struct {
 Version int `json:"v"`
 Hosts []string `json:"hosts"`
 Port int `json:"port"`
 Nonce string `json:"nonce"`
 Pin string `json:"pin"`
}
type androidPairSession struct {
 mu sync.Mutex
 offer androidPairOffer
 deadline time.Time
 server *http.Server
 ip, code string
 closed bool
}
var androidPairLock sync.Mutex
var androidPairCurrent *androidPairSession

func androidPairIPs() []string {
 var ips []string
 interfaces,_:=net.Interfaces()
 for _,i:=range interfaces {
  if i.Flags&net.FlagUp==0||i.Flags&net.FlagLoopback!=0{continue}
  addrs,_:=i.Addrs()
  for _,a:=range addrs {
   ip,_,e:=net.ParseCIDR(a.String());if e!=nil||!local(ip.String()){continue}
   duplicate:=false;for _,p:=range ips{if p==ip.String(){duplicate=true}}
   if !duplicate&&len(ips)<8{ips=append(ips,ip.String())}
  }
 }
 return ips
}
func androidPairCert()(tls.Certificate,string,error){
 k,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{return tls.Certificate{},"",e}
 serial,e:=rand.Int(rand.Reader,new(big.Int).Lsh(big.NewInt(1),128));if e!=nil{return tls.Certificate{},"",e}
 t:=x509.Certificate{SerialNumber:serial,NotBefore:time.Now().Add(-time.Minute),NotAfter:time.Now().Add(5*time.Minute),KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
 der,e:=x509.CreateCertificate(rand.Reader,&t,&t,&k.PublicKey,k);if e!=nil{return tls.Certificate{},"",e}
 pin:=sha256.Sum256(der)
 return tls.Certificate{Certificate:[][]byte{der},PrivateKey:k},hex.EncodeToString(pin[:]),nil
}
func (s *androidPairSession) close(){
 s.mu.Lock();s.closed=true;s.code="";s.mu.Unlock()
 if s.server!=nil{_ = s.server.Close()}
}
func cancelAndroidPair(){
 androidPairLock.Lock();s:=androidPairCurrent;androidPairCurrent=nil;androidPairLock.Unlock()
 if s!=nil{s.close()}
}
func activeAndroidPair()*androidPairSession{androidPairLock.Lock();defer androidPairLock.Unlock();return androidPairCurrent}
func (s *androidPairSession) handle(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 ip,_,err:=net.SplitHostPort(r.RemoteAddr)
 if err!=nil||!local(ip)||r.TLS==nil{http.Error(w,"Nur privates Netz",403);return}
 if r.Method!="POST"||r.URL.Path!="/pair"{http.NotFound(w,r);return}
 var p struct{Nonce string `json:"nonce"`;Code string `json:"code"`}
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,2048));if d.Decode(&p)!=nil||d.Decode(new(any))!=io.EOF{http.Error(w,"Ungültige Anfrage",400);return}
 if subtle.ConstantTimeCompare([]byte(p.Nonce),[]byte(s.offer.Nonce))!=1{http.Error(w,"Kopplung ungültig",403);return}
 if _,err:=newGreen(ip,p.Code);err!=nil{http.Error(w,"Ungültiger Schlüssel",400);return}
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed||time.Now().After(s.deadline)||s.code!=""{http.Error(w,"Kopplung abgelaufen oder bereits verwendet",409);return}
 s.ip=ip;s.code=p.Code
 w.WriteHeader(204)
}
func startAndroidPair()(any,error){
 cancelAndroidPair()
 hosts:=androidPairIPs();if len(hosts)==0{return nil,fmt.Errorf("Keine private IPv4-Adresse gefunden")}
 cert,pin,e:=androidPairCert();if e!=nil{return nil,e}
 b:=make([]byte,32);if _,e=rand.Read(b);e!=nil{return nil,e}
 listener,e:=net.Listen("tcp4","0.0.0.0:0");if e!=nil{return nil,e}
 offer:=androidPairOffer{1,hosts,listener.Addr().(*net.TCPAddr).Port,hex.EncodeToString(b),pin}
 raw,e:=json.Marshal(offer);if e!=nil{listener.Close();return nil,e}
 png,e:=qrcode.Encode("itzstats-pair:"+string(raw),qrcode.Medium,420);if e!=nil{listener.Close();return nil,e}
 s:=&androidPairSession{offer:offer,deadline:time.Now().Add(2*time.Minute)}
 s.server=&http.Server{Handler:http.HandlerFunc(s.handle),TLSConfig:&tls.Config{MinVersion:tls.VersionTLS12,Certificates:[]tls.Certificate{cert}},ReadHeaderTimeout:4*time.Second,ReadTimeout:8*time.Second,WriteTimeout:8*time.Second,MaxHeaderBytes:4096}
 androidPairLock.Lock();androidPairCurrent=s;androidPairLock.Unlock()
 go s.server.ServeTLS(listener,"","")
 time.AfterFunc(2*time.Minute,s.close)
 return map[string]any{"QR":"data:image/png;base64,"+base64.StdEncoding.EncodeToString(png),"Seconds":120},nil
}
func androidPairStatus()(any,error){
 s:=activeAndroidPair();if s==nil{return map[string]any{"State":"expired"},nil}
 s.mu.Lock();defer s.mu.Unlock()
 if s.closed||time.Now().After(s.deadline){return map[string]any{"State":"expired"},nil}
 if s.code!=""{return map[string]any{"State":"ready","IP":s.ip,"Admin":len(s.code)>5&&s.code[:5]=="itz2."},nil}
 return map[string]any{"State":"waiting"},nil
}
func finishAndroidPair() (any,error){
 s:=activeAndroidPair();if s==nil{return nil,fmt.Errorf("Kopplung abgelaufen")}
 s.mu.Lock();if s.closed||time.Now().After(s.deadline)||s.code==""{s.mu.Unlock();return nil,fmt.Errorf("Kopplung noch nicht bestätigt oder abgelaufen")}
 ip,code:=s.ip,s.code;s.mu.Unlock()
 sourceMu.Lock();defer sourceMu.Unlock()
 if e:=connectServer(ip,code,"android","");e!=nil{return nil,e}
 if e:=writeMode(root,"server");e!=nil{return nil,e}
 cancelAndroidPair()
 return true,nil
}
