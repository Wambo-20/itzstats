package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	web "github.com/jchv/go-webview2"
	bolt "go.etcd.io/bbolt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

//go:embed index.html
var page string

//go:embed spool.jpg
var art []byte

var root string
var ui web.WebView
var hwnd, oldproc, taskbar uintptr
var u = windows.NewLazySystemDLL("user32.dll")
var shell = windows.NewLazySystemDLL("shell32.dll")

func ptr(s string) *uint16 { v, _ := windows.UTF16PtrFromString(s); return v }

//go:uintptrescapes
func call(n string, a ...uintptr) uintptr { r, _, _ := u.NewProc(n).Call(a...); return r }
func alert(s string) {
	call("MessageBoxW", 0, uintptr(unsafe.Pointer(ptr(s))), uintptr(unsafe.Pointer(ptr("itzStats"))), 16)
}

type notify struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, Mask        uint32
	Info               [256]uint16
	Version            uint32
	Title              [64]uint16
	InfoFlags          uint32
	Guid               windows.GUID
	Balloon            uintptr
}

var ni notify
var lastClick time.Time
var swallow bool

func tray(op uintptr) uintptr {
	r, _, _ := shell.NewProc("Shell_NotifyIconW").Call(op, uintptr(unsafe.Pointer(&ni)))
	return r
}
func display(small bool) {
	var rect [4]int32
	call("SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&rect)), 0)
	width, height := int(rect[2]-rect[0]), int(rect[3]-rect[1])
	w, h := min(width-18, 1000), min(height-22, 912)
	x, y := (width-w)/2, (height-h)/2
	if small {
		w, h = min(width, 388), min(height, 510)
		x, y = width-w-12, height-h-12
	}
	call("ShowWindow", hwnd, 9)
	call("SetWindowPos", hwnd, 0, uintptr(x+int(rect[0])), uintptr(y+int(rect[1])), uintptr(w), uintptr(h), 64)
	call("SetForegroundWindow", hwnd)
}
func proc(h, m, w, l uintptr) uintptr {
	switch m {
	case taskbar:
		tray(0)
		return 0
	case 0xa3:
		if w == 2 {
			display(false)
			return 0
		}
	case 16:

		if ni.Icon != 0 {
			call("ShowWindow", h, 0)
			return 0
		}
	case 0x8009:
		if l == 0x405 { // NIN_BALLOONUSERCLICK
			display(false)
			ui.Dispatch(func() { ui.Eval("openBuddyMessage()") })
			return 0
		}
		if l == 0x203 {
			swallow = true
			display(false)
		}
		if l == 0x202 {
			if swallow {
				swallow = false
				lastClick = time.Time{}
				return 0
			}
			if time.Since(lastClick) < time.Duration(call("GetDoubleClickTime"))*time.Millisecond {
				display(false)
				lastClick = time.Time{}
			} else {
				display(true)
				lastClick = time.Now()
			}
		}
		if l == 0x205 {
			menu := call("CreatePopupMenu")
			for i, s := range []string{"Statistik öffnen", "itzStats beenden"} {
				call("AppendMenuW", menu, 0, uintptr(i+1), uintptr(unsafe.Pointer(ptr(s))))
			}
			var p [2]int32
			call("GetCursorPos", uintptr(unsafe.Pointer(&p)))
			call("SetForegroundWindow", h)
			r := call("TrackPopupMenu", menu, 258, uintptr(p[0]), uintptr(p[1]), 0, h, 0)
			call("DestroyMenu", menu)
			if r == 1 {
				display(false)
			} else if r == 2 {
				ui.Terminate()
			}
		}
		return 0
	}
	return call("CallWindowProcW", oldproc, h, m, w, l)
}
func protect(s string, encrypt bool) (string, error) {
	b := []byte(s)
	if !encrypt {
		b, _ = base64.StdEncoding.DecodeString(s)
	}
	if len(b) == 0 {
		return "", fmt.Errorf("Zugangscode fehlt")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var e error
	if encrypt {
		e = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if e != nil {
		return "", e
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	raw := unsafe.Slice(out.Data, int(out.Size))
	if encrypt {
		return base64.StdEncoding.EncodeToString(raw), nil
	}
	return string(raw), nil
}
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
func startup(change string) (bool, error) {
	key, _, e := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		return false, e
	}
	defer key.Close()
	if change == "on" {
		exe, _ := os.Executable()
		e = key.SetStringValue("itzStats", `"`+exe+`" --tray`)
	} else if change == "off" {
		e = key.DeleteValue("itzStats")
		if e == registry.ErrNotExist {
			e = nil
		}
	}
	if change != "" && e == nil {
		e = os.WriteFile(filepath.Join(root, "autostart-initialized"), []byte("1"), 0600)
	}
	value, _, err := key.GetStringValue("itzStats")
	exe, _ := os.Executable()
	return err == nil && strings.EqualFold(value, `"`+exe+`" --tray`), e
}
func initializeStartup(newInstall bool) error {
	path := filepath.Join(root, "autostart-initialized")
	if _, e := os.Stat(path); e == nil {
		return nil
	} else if !os.IsNotExist(e) {
		return e
	}
	if newInstall {
		_, e := startup("on")
		return e
	}
	// Existing installs may have deliberately disabled autostart; don't change that.
	return os.WriteFile(path, []byte("1"), 0600)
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
		r, _, _ := shell.NewProc("ShellExecuteW").Call(hwnd, uintptr(unsafe.Pointer(ptr("open"))), uintptr(unsafe.Pointer(ptr(page))), 0, 0, 1)
		if r <= 32 {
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
		return refreshRelease()
	case "updateStatus":
		return cachedRelease(), nil
	case "updateInstall":
		return true, installRelease(d.Name)
	case "updateOpen":
		r, _, _ := shell.NewProc("ShellExecuteW").Call(hwnd, uintptr(unsafe.Pointer(ptr("open"))), uintptr(unsafe.Pointer(ptr(releaseDownloads))), 0, 0, 1)
		if r <= 32 {
			return nil, fmt.Errorf("GitHub konnte nicht geöffnet werden")
		}
		return true, nil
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
		shell.NewProc("ShellExecuteW").Call(hwnd, 0, uintptr(unsafe.Pointer(ptr(root))), 0, 0, 1)
		return true, nil
	case "medalDir":
		shell.NewProc("ShellExecuteW").Call(hwnd, 0, uintptr(unsafe.Pointer(ptr(filepath.Join(root, "Medaillen")))), 0, 0, 1)
		return true, nil
	case "importDir":
		path := filepath.Join(root, "Slicer-Import")
		if e := os.MkdirAll(path, 0700); e != nil {
			return nil, e
		}
		shell.NewProc("ShellExecuteW").Call(hwnd, 0, uintptr(unsafe.Pointer(ptr(path))), 0, 0, 1)
		return true, nil
	case "folder":
		shell.NewProc("ShellExecuteW").Call(hwnd, 0, uintptr(unsafe.Pointer(ptr(root))), 0, 0, 1)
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

func main() {
	runtime.LockOSThread()
	if len(os.Args) > 1 && os.Args[1] == "--apply-update" {
		if err := runUpdateHelper(os.Args[2:]); err != nil {
			alert("Softwareupdate: " + err.Error())
		}
		return
	}
	lock, e := windows.CreateMutex(nil, false, ptr("Local\\itzStats01"))
	if e != nil {
		alert("itzStats läuft möglicherweise schon. Schau unten rechts in der Taskleiste nach.")
		return
	}
	defer windows.CloseHandle(lock)
	root = filepath.Join(os.Getenv("LOCALAPPDATA"), "itzStats")
	_, previousDB := os.Stat(filepath.Join(root, "statistik.db"))
	_, previousMode := os.Stat(filepath.Join(root, "desktop-mode"))
	_, previousLink := os.Stat(filepath.Join(root, "green-link.dat"))
	newInstall := os.IsNotExist(previousDB) && os.IsNotExist(previousMode) && os.IsNotExist(previousLink)
	os.MkdirAll(root, 0700)
	loadGreen()
	desktopMode, e = chooseMode(root)
	if e != nil {
		alert(e.Error())
		return
	}
	if desktopMode == "local" {
		db, e = bolt.Open(filepath.Join(root, "statistik.db"), 0600, &bolt.Options{Timeout: time.Second})
		if e != nil {
			alert(e.Error())
			return
		}
		defer db.Close()
		if e = backup(root); e != nil {
			alert("Sicherung fehlgeschlagen: " + e.Error())
			return
		}
	}
	cacheStop := make(chan struct{})
	defer close(cacheStop)
	ui = web.NewWithOptions(web.WebViewOptions{DataPath: filepath.Join(root, "UI"), WindowOptions: web.WindowOptions{Title: "itzStats", Width: 1000, Height: 885, Center: true, IconId: 1}})
	if ui == nil {
		alert("Microsoft Edge WebView2 Runtime fehlt.")
		return
	}
	if e := initializeStartup(newInstall); e != nil {
		alert("Autostart konnte nicht eingerichtet werden: " + e.Error())
	}
	hwnd = uintptr(ui.Window())
	taskbar = call("RegisterWindowMessageW", uintptr(unsafe.Pointer(ptr("TaskbarCreated"))))
	oldproc = call("SetWindowLongPtrW", hwnd, ^uintptr(3), windows.NewCallback(proc))
	icon := call("SendMessageW", hwnd, 127, 1, 0)
	if icon == 0 {
		icon = call("GetClassLongPtrW", hwnd, ^uintptr(13))
	}
	if icon == 0 {
		icon = call("LoadIconW", 0, 32512)
	}
	ni = notify{Size: uint32(unsafe.Sizeof(ni)), Window: hwnd, Icon: icon, Flags: 7, Message: 0x8009, ID: 1}
	copy(ni.Tip[:], []uint16{'i', 't', 'z', 'S', 't', 'a', 't', 's'})
	if tray(0) == 0 {
		ni.Icon = 0
	} else {
		defer tray(2)
	}
	if desktopMode != "" && (desktopMode == "local" || currentGreen() != nil) && len(os.Args) > 1 && os.Args[1] == "--tray" && ni.Icon != 0 {
		call("ShowWindow", hwnd, 0)
	} else {
		display(false)
	}
	token := make([]byte, 24)
	if _, e = rand.Read(token); e != nil {
		return
	}
	secret := hex.EncodeToString(token)
	ui.Bind("native", func(key string, id int, op string, d Device) {
		if key != secret {
			return
		}
		go func() {
			value, e := request(op, d)
			err := ""
			if e != nil {
				err = e.Error()
			}
			js := fmt.Sprintf("done(%d,%s,%s)", id, encode(value), encode(err))
			ui.Dispatch(func() { ui.Eval(js) })
		}()
	})
	if desktopMode == "local" {
		go monitorOnline(cacheStop)
		go monitorDailySnapshots(root, cacheStop)
		go cacheLoop(root, cacheStop)
		go profileBackfillLoop(cacheStop)
		for _, d := range rows[Device]("devices") {
			if code, e := protect(d.Secret, false); e == nil {
				start(d, code)
			} else {
				alert("Code für " + d.Name + " nicht lesbar.")
			}
		}
		go monitorBuddy(cacheStop)
	} else if desktopMode == "server" {
		go monitorGreenBuddy(cacheStop)
	}
	ui.SetHtml(strings.NewReplacer("ARTDATA", base64.StdEncoding.EncodeToString(art), "BUDDYDATA", base64.StdEncoding.EncodeToString(buddyArt), "SESSIONKEY", secret).Replace(page))
	go monitorRelease(cacheStop)
	ui.Run()
}

func monitorRelease(stop <-chan struct{}) {
	tick := time.NewTicker(releaseInterval)
	defer tick.Stop()
	run := func() {
		x, e := refreshRelease()
		if e != nil {
			return
		}
		ui.Dispatch(func() { ui.Eval("if(typeof checkUpdate==='function')checkUpdate(false)") })
		// Reminds four times a day until the update is installed.
		if x.Available {
			buddy("itzStats · Update verfügbar", "Version "+x.Latest+" steht bereit. In den Einstellungen kannst du sie installieren.")
		}
	}
	select {
	case <-stop:
		return
	case <-time.After(4 * time.Second):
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
