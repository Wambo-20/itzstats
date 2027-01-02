package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "regexp"
 "time"
)

// The Hub 0.1.0 uses the same pinned certificate on its web and read ports.
// Admin credentials are optional, protected by DPAPI with the existing pairing.
// Do not send them to Home Assistant/NAS or through redirects.
var hubTokenPattern = regexp.MustCompile(`'X-ItzStats-Token':'([0-9a-f]{64})'`)
func hubWriteAllowed(op string) bool {
 switch op {
 case "scan","pair","remove","maintenanceDone","maintenanceSelect","personalMark","retry","recheckAll","usageChoices","usagePreview","usageAssign","reminderSave": return true
 }
 return false
}
func (g *greenLink) hubCall(method,path string,body []byte,session string)([]byte,error) {
 if g.cfg.Kind!="hub" || g.cfg.AdminPassword=="" || !local(g.cfg.IP) {return nil,fmt.Errorf("Hub-Verwaltung nicht aktiviert")}
 req,e:=http.NewRequest(method,"https://"+net.JoinHostPort(g.cfg.IP,"8765")+path,bytes.NewReader(body));if e!=nil{return nil,e}
 req.SetBasicAuth("itzstats",g.cfg.AdminPassword)
 if method=="POST"{req.Header.Set("Content-Type","application/json");req.Header.Set("X-ItzStats-Token",session)}
 client:=*g.client
 client.Timeout=90*time.Second
 res,e:=client.Do(req);if e!=nil{return nil,fmt.Errorf("Hub nicht erreichbar oder Zertifikat falsch")}
 defer res.Body.Close()
 if res.StatusCode==http.StatusTooManyRequests{return nil,fmt.Errorf("Zu viele falsche Passwörter. Der Hub sperrt diesen PC noch für kurze Zeit, höchstens eine Stunde.")}
 if res.StatusCode!=http.StatusOK{return nil,fmt.Errorf("Hub verweigert Zugriff (%d). Passwort und Verbindung prüfen.",res.StatusCode)}
 const capBytes=16<<20
 p,e:=io.ReadAll(io.LimitReader(res.Body,capBytes+1));if e!=nil||len(p)>capBytes{return nil,fmt.Errorf("Hub-Antwort nicht lesbar")}
 return p,nil
}
func (g *greenLink) hubSession()(string,error){
 p,e:=g.hubCall("GET","/",nil,"");if e!=nil{return "",e}
 matches:=hubTokenPattern.FindSubmatch(p);if len(matches)!=2{return "",fmt.Errorf("Hub-Verwaltung nicht kompatibel")}
 return string(matches[1]),nil
}
func (g *greenLink) hubWrite(op string,d Device)(any,error){
 if !hubWriteAllowed(op){return nil,fmt.Errorf("Aktion nicht erlaubt")}
 if op=="pair" && d.Brand!="" && d.Brand!="bambu" && d.Brand!="prusa" && d.Brand!="creality"{return nil,fmt.Errorf("Druckermarke vom Hub noch nicht unterstützt")}
 token,e:=g.hubSession();if e!=nil{return nil,e}
 body,e:=json.Marshal(struct{Op string;Data Device}{op,d});if e!=nil{return nil,e}
 p,e:=g.hubCall("POST","/api",body,token);if e!=nil{return nil,e}
 var reply struct{Value json.RawMessage;Error string}
 if e=json.Unmarshal(p,&reply);e!=nil{return nil,fmt.Errorf("Hub-Antwort nicht lesbar")}
 if reply.Error!="" {return nil,fmt.Errorf("%s",reply.Error)}
 return reply.Value,nil
}
