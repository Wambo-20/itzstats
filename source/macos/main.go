package main

import (
 "bufio"
 "crypto/rand"
 _ "embed"
 "encoding/base64"
 "encoding/csv"
 "encoding/hex"
 "encoding/json"
 "fmt"
 mqtt "github.com/eclipse/paho.mqtt.golang"
 bolt "go.etcd.io/bbolt"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "syscall"
 "time"
)

//go:embed index.html
var page string
//go:embed spool.jpg
var art []byte

var root string
var storageKey []byte
var desktopVersion = "0.0.0"
func init() { onlineVersion = desktopVersion }
var outputMu sync.Mutex
var ui macUI
type macUI struct{}
func send(v any) {
 outputMu.Lock(); defer outputMu.Unlock()
 _ = json.NewEncoder(os.Stdout).Encode(v)
}
func (macUI) Dispatch(f func()) { f() }
func (macUI) Eval(js string) { send(map[string]any{"kind":"js","text":js}) }
func (macUI) Terminate() { send(map[string]any{"kind":"quit"}) }
func display(_ bool) { send(map[string]any{"kind":"show"}) }
func alert(s string) { send(map[string]any{"kind":"warning","text":s}) }
func openPath(path string) error { return exec.Command("/usr/bin/open",path).Run() }
func startup(change string)(bool,error) {
 if change!="" {return false,fmt.Errorf("Autostart bitte in macOS unter Anmeldeobjekte verwalten")}
 return false,nil
}
func applyDesktopBuddySettings(v uiSettings) {}
// The page notices by itself when a message was read elsewhere.
func clearSharedBuddy([]Notification,buddyMarksReply) {}
func desktopInFront() bool { return false }
func clearDesktopBuddy() { ui.Eval("hideBuddyOverlay()") }
func enqueueDesktopBuddy(title,msg string) { ui.Eval(fmt.Sprintf("showBuddy(%s,%s)",encode(title),encode(msg))) }
func routePersonalBuddyComment(msg string) { ui.Eval(fmt.Sprintf("showPersonalComment(%s)",encode(msg))) }

func pair(d Device) (string, error) {
	if d.Brand == "creality" {
		return pairCreality(d)
	}
	if d.Brand == "prusa" {
		return pairPrusa(d)
	}
	if d.Brand == "moonraker" {
		return pairMoon(d)
	}
	code := d.Secret
	d.Secret = ""
	d.Pin = ""
	d.FilePin = ""
	if !local(d.IP) || !serial.MatchString(d.SN) || len(code) != 8 || len(d.Name) > 90 || strings.TrimSpace(d.Name) == "" || strings.ContainsAny(code, "\r\n\x00") {
		return "", fmt.Errorf("Bitte Name, private IPv4, Seriennummer und achtstelligen Code prüfen.")
	}
	for _, v := range rows[Device]("devices") {
		if v.SN == d.SN {
			d.Pin = v.Pin
			d.FilePin = v.FilePin
		}
	}
	got := make(chan bool, 1)
	c, pin, e := connect(d, code, func(_ mqtt.Client, m mqtt.Message) {
		if strings.Contains(string(m.Payload()), "\"print\"") {
			select {
			case got <- true:
			default:
			}
		}
	})
	if e != nil {
		return "", e
	}
	select {
	case <-got:
	case <-time.After(14 * time.Second):
		c.Disconnect(0)
		return "", fmt.Errorf("Anmeldung erfolgreich, aber keine Druckdaten. Seriennummer prüfen und erneut versuchen.")
	}
	c.Disconnect(100)
	d.Pin = pin
	msg := "Status verfügbar. Dateizugriff fehlt. Verbrauch bleibt unbekannt."
	f, fp, e := files(d, code)
	if e == nil {
		f.Quit()
		d.FilePin = fp
		msg = "Status und Dateizugriff verfügbar. Verbrauch wird beim nächsten Druck geprüft."
	}
	d.Secret, e = protect(code, true)
	if e != nil {
		return "", e
	}
	if e = save("devices", d.SN, d); e != nil {
		return "", e
	}
	start(d, code)
	return msg, nil
}
func export() error {
	f, e := os.Create(filepath.Join(root, time.Now().Format("Drucke-20060102-150405.csv")))
	if e != nil {
		return e
	}
	defer f.Close()
	f.WriteString("\ufeff")
	c := csv.NewWriter(f)
	c.Comma = ';'
	c.Write([]string{"Beginn", "Seriennummer", "Auftrag", "Status", "Sekunden beobachtet", "Lücke", "Düse", "Plan g", "Plan m", "Materialien", "Düse laut Slicer", "Düsenabweichung", "Persönliche Kennzeichnung"})
	for _, j := range withPersonalMarks(rows[Job]("jobs")) {
  j.Nozzle=nozzleSizes(j.Nozzle);j.setFileNozzle(j.Parts)
		var g, m float64
		var list []string
		for _, p := range j.Parts {
			g += p.Grams
			m += p.Meters
			list = append(list, materialDescription(p))
		}
		num := func(v float64) string {
			if v == 0 {
				return ""
			}
			return strings.ReplaceAll(fmt.Sprintf("%.3f", v), ".", ",")
		}
		line := []string{time.Unix(j.Start, 0).Format("02.01.2006 15:04:05"), j.SN, j.Name, j.State, fmt.Sprint(j.Seconds), fmt.Sprint(j.Partial), j.Nozzle, num(g), num(m), strings.Join(list, ", "), j.NozzlePlan, fmt.Sprint(j.NozzleConflict), j.PersonalLabel}
		for i, s := range line {
			if strings.ContainsAny(first(s), "=+-@") {
				line[i] = "'" + s
			}
		}
		c.Write(line)
	}
	c.Flush()
	return c.Error()
}
func first(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return s[:1]
}

var desktopMode string
var sourceMu sync.Mutex

func request(op string, d Device) (any, error) {
	switch op {
 case "problemSend":
 return problemSend(d,desktopVersion)
 case "onlineStatus","onlineEnable","onlineDisable","onlineProfiles","onlineLive","onlineSync":
 if desktopMode!="local"{return nil,fmt.Errorf("Deine Drucke erfasst ein anderes Gerät. Öffne itzStats dort und verbinde es unter Einstellungen → itzStats Online.")}
 return onlineRequest(op,d)

	case "openOnline":
		page, e := onlinePage(d.Name)
		if e != nil {
			return nil, e
		}
		if openPath(page) != nil {
			return nil, fmt.Errorf("Browser konnte nicht geöffnet werden. Die Adresse ist %s", page)
		}
		return true, nil
	case "uiSettings":
		return readUISettings(root)
	case "uiSettingsSave":
  previous,_:=readUISettings(root)
  v,e:=writeUISettings(root,d.Secret)
  if e==nil&&(v.DesktopBuddyOff!=previous.DesktopBuddyOff||v.BuddySeconds!=previous.BuddySeconds) {ui.Dispatch(func(){applyDesktopBuddySettings(v)})}
  return v,e
 case "buddyComment":
  for _,q:=range personalPrintQuotes {if d.Name==q {ui.Dispatch(func(){routePersonalBuddyComment(q)});return true,nil}}
  return nil,fmt.Errorf("Ungültiger Kommentar")
 case "buddyClear":
  ui.Dispatch(clearDesktopBuddy)
  return true,nil
	case "storyName":
		return storyNameAt(root)
	case "storyNameSave":
		return storeStoryName(root, d.Name)
	case "storyQuotes":
		return storyQuotes(), nil
	case "backupSave", "backupChunk", "backupRestore":
		return backupRequest(op, d)
	case "statisticsTransferExport":
 return exportStatisticsFile()
 case "storyExport":
		return saveStoryPNG(d.Secret)
	case "diagnosticExport":
		return saveDiagnosticJSON(d.Secret)
	case "updateCheck":
 return desktopRefresh(true)
 case "updateStatus":
 return desktopRefresh(false)
 case "updateInstall":
 return desktopDownload(d.Name)
 case "updateFolder":
 dir,e:=downloadsDir();if e!=nil{return nil,e};return true,openPath(dir)
 case "updateOpen":
 return true,openPath("https://github.com/Wambo-20/itzstats#macos-beta")
 case "androidPairStart":
        return startAndroidPair()
    case "androidPairStatus":
        return androidPairStatus()
    case "androidPairCancel":
        cancelAndroidPair(); return true,nil
    case "androidPairFinish":
        return finishAndroidPair()
    case "sourceInfo":
		a, _ := startup("")
		ip,kind := "",""
        writable:=false
		if g := currentGreen(); g != nil {
			ip,kind = g.cfg.IP,g.cfg.Kind
            writable=desktopMode=="server" && g.writable()
		}
		return map[string]any{"Mode": desktopMode, "IP": ip, "Kind":kind, "Writable":writable, "auto": a, "Version": desktopVersion}, nil
	case "sourceSave":
		sourceMu.Lock()
		defer sourceMu.Unlock()
		if d.Name != "local" && d.Name != "server" {
			return nil, fmt.Errorf("Ungültige Datenquelle")
		}
		if d.Name == "server" {
			if strings.TrimSpace(d.IP) != "" || d.Secret != "" {
				if e := connectServer(d.IP, d.Secret, d.Brand, d.Pin); e != nil {
					return nil, e
				}
			} else if currentGreen() == nil {
				return nil, fmt.Errorf("Server verbinden")
			}
		}
		return true, writeMode(root, d.Name)
	case "auto", "pinArt", "buddyTest", "full", "quit":
		return remoteRequest(op, d)
	}
	if desktopMode == "local" {
		return localRequest(op, d)
	}
	if desktopMode == "server" {
		switch op {
		case "buddyMarks", "coreSnapshot", "status", "achievements", "notificationLog", "reminderPrefs", "maintenanceState", "scan", "pair", "remove", "maintenanceDone", "maintenanceSelect", "personalMark", "retry", "recheckAll", "usageChoices", "usagePreview", "usageAssign", "reminderSave":
			return remoteRequest(op, d)
		}
	}
	return nil, fmt.Errorf("Aktion für diese Datenquelle nicht verfügbar")
}
func localRequest(op string, d Device) (_ any, requestErr error) {
	switch op {
 case "personalMark":
 return setPersonalPrintMark(d.Name,d.Secret)
	case "maintenanceState", "maintenanceSelect", "maintenanceDone":
		return maintenanceRequest(op, d)
	case "recheckAll":
		return recheckRequest(d.Name)
	case "usageChoices", "usagePreview", "usageAssign":
		return usageChoice(op, d)
	case "retry":
		j := readJob(d.Name)
		if j.ID!=""&&(j.State=="FINISH"||j.State=="FAILED"){defer func(){recordFileCheck(j.ID,requestErr)}()}
        if len(j.Parts)>0 && profileMissing(j) {return true,retryFilamentProfile(j)}
		if !usageMissing(j) {
			return nil, fmt.Errorf("Auftrag nicht verfügbar")
		}
		if strings.HasPrefix(j.SN, "PRUSA") {return true,retryPrusaJob(j)}
		if strings.HasPrefix(j.SN, "CREAL") {return nil, fmt.Errorf("Creality meldet nur die Filamentlänge während des Drucks. Nachträglich lässt sich nichts ergänzen.")}
		if strings.HasPrefix(j.SN, "MOON") {
			return nil, fmt.Errorf("Materialdaten für diesen Drucker werden über seine API erfasst.")
		}
		if a, n := cached(j); len(a) > 0 {
			return true, amendUsage(j.ID, a, n)
		}
		mu.Lock()
		w := fleet[j.SN]
		mu.Unlock()
		if w == nil {
			return nil, fmt.Errorf("Drucker nicht eingerichtet")
		}
		if w.d.Brand == "moonraker" || w.d.Brand == "prusa" {
			return nil, fmt.Errorf("Materialdaten werden über die jeweilige Drucker-API erfasst.")
		}
		code, err := protect(w.d.Secret, false)
		if err != nil {
			return nil, err
		}
		parts, note, _ := extractWithCache(w.d, code, j)
		if len(parts) == 0 {
			return nil, fmt.Errorf("%s", note)
		}
		return true, amendUsage(j.ID, parts, note)
	case "buddyMarks":
		return markBuddy(d.Name, d.Secret)
	case "notificationLog":
		return notificationLog(), nil
	case "buddyTest":
		buddy("Buddy · Testbenachrichtigung", buddyTestText(d.Name))
		return true, nil
	case "reminderPrefs":
		return prefs(), nil
	case "reminderSave":
		first, e := strconv.Atoi(d.IP)
		if e != nil {
			return nil, e
		}
		second, e := strconv.Atoi(d.Pin)
		if e != nil {
			return nil, e
		}
		if first < 0 || second > 23 || first >= second {
			return nil, fmt.Errorf("Bitte zwei aufsteigende Uhrzeiten auswählen.")
		}
		return true, save("reminderPrefs", "prefs", ReminderPrefs{d.Name == "on", first, second, validTone(d.Secret)})
	case "pinArt":
		return pinImage(d.Name)
	case "coreSnapshot":
        return localCoreSnapshot(), nil
	case "achievements":
		return withStages(collections(withPersonalMarks(rows[Job]("jobs")), time.Now()), earnedStages()), nil
	case "reward":
		return reward(root, d.Name)
	case "status":
		mu.Lock()
		defer mu.Unlock()
		ss := []Status{}
		for _, w := range fleet {
			s := w.s
			if s.Online && w.d.Brand != "moonraker" && active(w.job.State) {
				s.Printing = w.job.State == "RUNNING"
				s.Progress = w.job.Progress
			}
			ss = append(ss, s)
		}
		a, _ := startup("")
		jobs := rows[Job]("jobs")
		now := time.Now()
 jobs=withPersonalMarks(checkedJobs(jobs,now))
		cur, best := series(jobs, now)
		return map[string]any{"devices": ss, "jobs": jobs, "auto": a, "version":desktopVersion, "cur": cur, "best": best, "seriesStatus": streakStatus(cur, jobs, now), "festive": festiveTalk(now)}, nil
	case "scan":
		return discover(), nil
	case "pair":
		return pair(d)
	case "remove":
		mu.Lock()
		defer mu.Unlock()
		if w := fleet[d.SN]; w != nil {
			close(w.stop)
			delete(fleet, d.SN)
		}
		return true, save("devices", d.SN, nil)
	case "auto":
		return startup(d.Name)
	case "export":
		if e := export(); e != nil {
			return nil, e
		}
		_ = openPath(root)
		return true, nil
	case "medalDir":
		_ = openPath(filepath.Join(root, "Medaillen"))
		return true, nil
	case "importDir":
		path := filepath.Join(root, "Slicer-Import")
		if e := os.MkdirAll(path, 0700); e != nil {
			return nil, e
		}
		_ = openPath(path)
		return true, nil
	case "folder":
		_ = openPath(root)
		return true, nil
	case "full":
		ui.Dispatch(func() { display(false) })
		return true, nil
	case "quit":
		ui.Dispatch(func() { ui.Terminate() })
		return true, nil
	}
	return nil, fmt.Errorf("Unbekannte Aktion")
}


type bridgeRequest struct { Key string; ID int; Op string; Data Device }
func run() error {
 config,e:=os.UserConfigDir(); if e!=nil{return e}
 root=filepath.Join(config,"itzStats")
 if e=os.MkdirAll(root,0700);e!=nil{return e}
 lock,e:=os.OpenFile(filepath.Join(root,".lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return e};defer lock.Close()
 if e=syscall.Flock(int(lock.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{return fmt.Errorf("itzStats läuft bereits")}
 defer syscall.Flock(int(lock.Fd()),syscall.LOCK_UN)
 storageKey,e=loadKey(root);if e!=nil{return e}
 loadGreen()
 desktopMode,e=chooseMode(root);if e!=nil{return e}
 if desktopMode=="local" {
  db,e=bolt.Open(filepath.Join(root,"statistik.db"),0600,&bolt.Options{Timeout:time.Second});if e!=nil{return e};defer db.Close()
  if e=backup(root);e!=nil{return fmt.Errorf("Sicherung fehlgeschlagen: %w",e)}
 }
 stop:=make(chan struct{});defer close(stop)
 go monitorDesktopUpdates(stop)
 defer cancelAndroidPair()
 token:=make([]byte,24);if _,e=rand.Read(token);e!=nil{return e};secret:=hex.EncodeToString(token)
 html:=strings.NewReplacer("ARTDATA",base64.StdEncoding.EncodeToString(art),"BUDDYDATA",base64.StdEncoding.EncodeToString(buddyArt),"SESSIONKEY",secret).Replace(page)
 send(map[string]any{"kind":"html","text":html})
 if desktopMode=="local" {
  go monitorOnline(stop);go monitorDailySnapshots(root,stop);go cacheLoop(root,stop);go profileBackfillLoop(stop)
  for _,d:=range rows[Device]("devices"){if code,e:=protect(d.Secret,false);e==nil{start(d,code)}else{alert("Code für "+d.Name+" nicht lesbar.")}}
  go monitorBuddy(stop)
 }else if desktopMode=="server"{go monitorGreenBuddy(stop)}
 scanner:=bufio.NewScanner(os.Stdin);scanner.Buffer(make([]byte,64<<10),20<<20)
 limit:=make(chan struct{},64)
 for scanner.Scan(){
  var r bridgeRequest
  if json.Unmarshal(scanner.Bytes(),&r)!=nil||r.Key!=secret||r.ID<=0{continue}
  select {case limit<-struct{}{}: default: ui.Eval(fmt.Sprintf("done(%d,null,%s)",r.ID,encode("Zu viele gleichzeitige Anfragen")));continue}
  go func(r bridgeRequest){defer func(){<-limit}(); value,e:=request(r.Op,r.Data);err:="";if e!=nil{err=e.Error()};ui.Eval(fmt.Sprintf("done(%d,%s,%s)",r.ID,encode(value),encode(err)))}(r)
 }
 return scanner.Err()
}
func main(){if e:=run();e!=nil{send(map[string]any{"kind":"error","text":e.Error()});os.Exit(1)}}
