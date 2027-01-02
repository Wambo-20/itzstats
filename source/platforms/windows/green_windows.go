package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type greenConfig struct{ IP, Code, Kind, AdminPassword string }
type greenLink struct {
	cfg    greenConfig
	client *http.Client
	token  string
}

var greenMu sync.RWMutex
var green *greenLink

func newGreen(ip, code string) (*greenLink, error) {
	ip = strings.TrimSpace(ip)
	code = strings.TrimSpace(code)
	if !local(ip) {
		return nil, fmt.Errorf("Private IPv4-Adresse des Servers eingeben")
	}
	x := strings.Split(code, ".")
	if len(x) != 3 || (x[0] != "itz1" && x[0]!="itz2") {
		return nil, fmt.Errorf("Ungültiger Verbindungsschlüssel")
	}
	pin, e := hex.DecodeString(x[1])
	if e != nil || len(pin) != 32 {
		return nil, fmt.Errorf("Ungültiger Zertifikat-Fingerabdruck")
	}
	token, e := hex.DecodeString(x[2])
	if e != nil || len(token) != 32 {
		return nil, fmt.Errorf("Ungültiger Zugangsschlüssel")
	}
	// Pin must match the certificate received from authenticated HA settings before sending credentials.
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return fmt.Errorf("Kein Server-Zertifikat")
		}
		c := cs.PeerCertificates[0]
		fp := sha256.Sum256(c.Raw)
		if subtle.ConstantTimeCompare(pin, fp[:]) != 1 || time.Now().Before(c.NotBefore) || time.Now().After(c.NotAfter) {
			return fmt.Errorf("Server-Zertifikat stimmt nicht überein")
		}
		return nil
	}}
	tr := &http.Transport{TLSClientConfig: tlsConfig, DialContext: (&net.Dialer{Timeout: 4 * time.Second}).DialContext, MaxIdleConnsPerHost: 2, IdleConnTimeout: 60 * time.Second}
	c := &http.Client{Transport: tr, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &greenLink{cfg: greenConfig{IP:ip, Code:code}, client: c, token: hex.EncodeToString(token)}, nil
}
func (g *greenLink) read(op string) (json.RawMessage, error) { return g.readWith(op, Device{}) }
func (g *greenLink) readWith(op string, d Device) (json.RawMessage, error) {
	b, _ := json.Marshal(map[string]any{"Op": op, "Data": map[string]string{"Name": d.Name, "Secret": d.Secret}})
	if d.Name == "" && d.Secret == "" {
		b, _ = json.Marshal(map[string]string{"Op": op})
	}
	req, e := http.NewRequest("POST", "https://"+net.JoinHostPort(g.cfg.IP, "8766")+"/v1/read", bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Content-Type", "application/json")
	r, e := g.client.Do(req)
	if e != nil {
		return nil, fmt.Errorf("Server nicht erreichbar oder Zertifikat falsch. IP, Port und Schlüssel prüfen.")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("Server verweigert Zugriff (%d). Verbindung prüfen.", r.StatusCode)
	}
	p, e := io.ReadAll(io.LimitReader(r.Body, (64<<20)+1))
	if e != nil || len(p) > 64<<20 || !json.Valid(p) {
		return nil, fmt.Errorf("Statistik nicht lesbar")
	}
	return p, nil
}
func currentGreen() *greenLink { greenMu.RLock(); defer greenMu.RUnlock(); return green }
func loadGreen() {
	b, e := os.ReadFile(filepath.Join(root, "green-link.dat"))
	if e != nil {
		return
	}
	clear, e := protect(string(b), false)
	if e != nil {
		return
	}
	var c greenConfig
	if json.Unmarshal([]byte(clear), &c) != nil {
		return
	}
	g, e := newGreen(c.IP, c.Code)
	if e == nil {
        g.cfg.Kind, g.cfg.AdminPassword = c.Kind, c.AdminPassword
		greenMu.Lock()
		green = g
		greenMu.Unlock()
	}
}
func connectGreen(ip, code string) error { return connectServer(ip,code,"","") }
func connectServer(ip, code, kind, password string) error {
	g, e := newGreen(ip, code)
	if e != nil {
		return e
	}
	raw,e := g.read("status"); if e != nil {return e}
    var info struct { Platform string; AndroidHub bool }; if e=json.Unmarshal(raw,&info); e!=nil { return e }
    switch info.Platform {case "Hub": g.cfg.Kind="hub";case "Home Assistant":g.cfg.Kind="ha";case "NAS":g.cfg.Kind="nas"}
    if info.AndroidHub && info.Platform=="NAS" {g.cfg.Kind="android"}
    if kind!="" && g.cfg.Kind!=kind{return fmt.Errorf("Ausgewählte Datenquelle stimmt nicht mit dem verbundenen Server überein")}
    if g.adminKey() {raw,e:=g.read("syncAccess");if e!=nil||string(bytes.TrimSpace(raw))!="true"{return fmt.Errorf("Verwaltungsschlüssel nicht freigegeben oder Server muss aktualisiert werden")}}
    if password!="" {if g.cfg.Kind!="hub" {return fmt.Errorf("Schreibzugriff nur für Hub")}; g.cfg.AdminPassword=password; if _,e=g.hubSession();e!=nil{return e}}
	b, _ := json.Marshal(g.cfg)
	enc, e := protect(string(b), true)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(root, "green-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(enc)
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
	if e = os.Rename(f.Name(), filepath.Join(root, "green-link.dat")); e != nil {
		return e
	}
	greenMu.Lock()
	old := green
	green = g
	greenMu.Unlock()
	if old != nil {
		old.client.CloseIdleConnections()
	}
	return nil
}
func remoteRequest(op string, d Device) (any, error) {
	switch op {
	case "greenInfo":
		g := currentGreen()
		if g == nil {
			return map[string]any{"IP": "", "Connected": false}, nil
		}
		return map[string]any{"IP": g.cfg.IP, "Connected": true}, nil
	case "greenConnect":
		return true, connectGreen(d.IP, d.Secret)
	case "auto":
		return startup(d.Name)
	case "pinArt":
		return pinImage(d.Name)
	case "buddyTest":
		buddy("Buddy · Testbenachrichtigung", buddyTestText(d.Name))
		return true, nil
	case "full":
		ui.Dispatch(func() { display(false) })
		return true, nil
	case "quit":
		ui.Dispatch(func() { ui.Terminate() })
		return true, nil
	case "buddyMarks":
		g := currentGreen()
		if g == nil {
			return nil, fmt.Errorf("Bitte zuerst mit einem itzStats-Server verbinden.")
		}
		return g.readWith(op, Device{Name: d.Name, Secret: d.Secret})
	case "coreSnapshot", "status", "achievements", "notificationLog", "reminderPrefs", "maintenanceState":
		g := currentGreen()
		if g == nil {
			return nil, fmt.Errorf("Bitte zuerst mit einem itzStats-Server verbinden.")
		}
		v, e := g.read(op)
		if e != nil {
			return nil, e
		}
		if op == "status" {
			var m map[string]json.RawMessage
			if e = json.Unmarshal(v, &m); e != nil {
				return nil, e
			}
			a, _ := startup("")
			m["auto"] = json.RawMessage(encode(a))
			return m, nil
		}
		return v, nil
	default:
        if g:=currentGreen();g!=nil && hubWriteAllowed(op) {
            if g.adminKey() {return g.serverWrite(op,d)}
            if g.cfg.Kind=="hub" && g.cfg.AdminPassword!="" {return g.hubWrite(op,d)}
        }
		return nil, fmt.Errorf("Nur Lesezugriff. Einstellungen und Drucker auf dem Server verwalten.")
	}
}
type waitingNotice struct {
	n     Notification
	since time.Time
}

// buddyMark reports to the server and returns what other windows did. False: the server does not know this yet.
func (g *greenLink) buddyMark(kind string, keys []string) (buddyMarksReply, bool) {
	var m buddyMarksReply
	raw, e := g.readWith("buddyMarks", Device{Name: kind, Secret: strings.Join(keys, ",")})
	return m, e == nil && json.Unmarshal(raw, &m) == nil
}
func monitorGreenBuddy(stop <-chan struct{}) {
	tick := time.NewTicker(20 * time.Second)
	defer tick.Stop()
	var previous *greenLink
	seen := map[string]bool{}
	initial := true
	waiting := []waitingNotice{}
	run := func() {
		g := currentGreen()
		if g == nil {
			return
		}
		if g != previous {
			previous = g
			seen = map[string]bool{}
			initial = true
			waiting = nil
		}
		raw, e := g.read("notificationLog")
		if e != nil {
			return
		}
		var items []Notification
		if json.Unmarshal(raw, &items) != nil {
			return
		}
		fresh := []Notification{}
		next := map[string]bool{}
		for _, n := range items {
			k := string(encode(n))
			next[k] = true
			if !initial && !seen[k] {
				fresh = append(fresh, n)
			}
		}
		seen = next
		initial = false
		for i:=len(fresh)-1;i>=0;i-- {waiting=append(waiting,waitingNotice{fresh[i],time.Now()})}
		if len(items)==0 {return}
		// Older servers do not share marks; then every message is shown here as before.
		marks,known:=g.buddyMark("",nil)
		if known {clearSharedBuddy(items,marks)}
		// In front it speaks at once. In the background another open window gets the first chance.
		left:=waiting[:0]
		for _,w:=range waiting {
			if known&&!desktopInFront()&&time.Since(w.since)<15*time.Second {left=append(left,w);continue}
			k:=buddyKey(w.n)
			if slices.Contains(marks.Read,k)||slices.Contains(marks.Gone,k){continue}
			if m,ok:=g.buddyMark("shown",[]string{k});ok&&!m.Fresh{continue}
			buddy(w.n.Title,w.n.Text)
		}
		waiting=left
	}
	run()
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
			run()
		}
	}
}

func (g *greenLink) adminKey() bool { return strings.HasPrefix(g.cfg.Code,"itz2.") }
func (g *greenLink) writable() bool { return g.adminKey() || (g.cfg.Kind=="hub" && g.cfg.AdminPassword!="") }
func (g *greenLink) serverWrite(op string,d Device)(any,error){
 if !g.adminKey()||!hubWriteAllowed(op){return nil,fmt.Errorf("Verwaltung nicht freigegeben")}
 b,e:=json.Marshal(struct{Op string;Data Device}{op,d});if e!=nil{return nil,e}
 req,e:=http.NewRequest("POST","https://"+net.JoinHostPort(g.cfg.IP,"8766")+"/v1/write",bytes.NewReader(b));if e!=nil{return nil,e}
 req.Header.Set("Authorization","Bearer "+g.token);req.Header.Set("Content-Type","application/json")
 client:=*g.client;client.Timeout=90*time.Second
 res,e:=client.Do(req);if e!=nil{return nil,fmt.Errorf("Server nicht erreichbar. Ergebnis prüfen, bevor du den Vorgang wiederholst.")}
 defer res.Body.Close()
 if res.StatusCode!=200{return nil,fmt.Errorf("Server verweigert Verwaltung (%d). Schlüssel und Server-Version prüfen.",res.StatusCode)}
 const capBytes=16<<20
 p,e:=io.ReadAll(io.LimitReader(res.Body,capBytes+1));if e!=nil||len(p)>capBytes{return nil,fmt.Errorf("Server-Antwort nicht lesbar")}
 var reply struct{Value json.RawMessage;Error string}
 if e=json.Unmarshal(p,&reply);e!=nil{return nil,fmt.Errorf("Server-Antwort nicht lesbar")}
 if reply.Error!="" {return nil,fmt.Errorf("%s",reply.Error)}
 return reply.Value,nil
}
