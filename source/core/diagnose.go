package main

import (
 "bytes"
 "crypto/md5"
	"errors"
	"fmt"
	"github.com/jlaffaye/ftp"
	"io"
	"net"
	"net/textproto"
	"net/url"
	"path"

	"strings"
)

type Report struct {
	Lines, Names []string
	Times        map[string]int64
	Hints        map[string]string
}

func reason(err error) string {
	var e *textproto.Error
	var ne net.Error
	if errors.As(err, &e) {
		switch e.Code {
		case 522:
			return "522 · FTPS-Datenverbindung abgelehnt. TLS-Sitzung prüfen"
		case 550:
			return "550 · Pfad fehlt oder Zugriff abgelehnt"
		case 530:
			return "530 · Anmeldung abgelehnt"
		case 425, 426:
			return fmt.Sprintf("%d · Datenkanal nicht verfügbar", e.Code)
		}
		return fmt.Sprintf("FTP %d", e.Code)
	}
	if errors.As(err, &ne) && ne.Timeout() {
		return "Zeitüberschreitung"
	}
	if strings.Contains(err.Error(), "Geräteschlüssel") {
		return "Geräteschlüssel geändert"
	}
	if strings.Contains(err.Error(), "tls:") {
		return "TLS-Verbindung fehlgeschlagen"
	}
	return "Verbindungs- oder Lesefehler"
}
func safeFile(s string) bool {
	l := strings.ToLower(s)
	return (strings.HasSuffix(l, ".3mf") || strings.HasSuffix(l, ".gcode")) && !strings.ContainsAny(s, "\x00\r\n\\") && !leavesFolder(s)
}

// leavesFolder finds "..", but only as a whole path segment: Bambu Studio cuts
// long project names to 97 characters and adds "...".
func leavesFolder(s string) bool {
	for _, part := range strings.Split(s, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}
func canonical(s string) string {
	if v, e := url.PathUnescape(s); e == nil {
		s = v
	}
	s = strings.ToLower(path.Base(s))
	s = strings.TrimSuffix(strings.TrimSuffix(s, ".3mf"), ".gcode")
	return strings.Join(strings.Fields(s), "_")
}
func inventory(c *ftp.ServerConn, j Job) Report {
	report := Report{Times: map[string]int64{}, Lines: []string{"FTPS angemeldet"}, Names: []string{}}
	for _, v := range []string{j.File, j.Plate} {
		if v != "" {
			report.Lines = append(report.Lines, "Auftrag meldet "+path.Base(strings.Split(v, "?")[0]))
		}
	}
	seen := map[string]bool{}
	for _, dir := range []string{"/", "/cache", "/model", "/models", "/usb", "/usb/cache", "/sdcard", "/sdcard/cache"} {
		names := []string{}
		cmd := "LIST"
		entries, e := c.List(dir)
		for _, a := range entries {
			if a.Type == ftp.EntryTypeFile {
				names = append(names, a.Name)
				recordTime(report.Times, dir, a.Name, a.Time)
			}
		}
		if len(names) == 0 {
			alt, err := c.NameList(dir)
			if err == nil {
				names = alt
				cmd = "NLST"
				e = nil
			} else if e != nil {
				report.Lines = append(report.Lines, dir+" · "+reason(e))
				if !strings.HasPrefix(reason(e), "550") && !strings.HasPrefix(reason(e), "FTP") {
					break
				}
				continue
			}
		}
		count := 0
		for _, v := range names {
			v = strings.TrimPrefix(v, "./")
			if strings.Contains(v, "/") && path.Clean(path.Dir("/"+strings.TrimPrefix(v, "/"))) != dir {
				continue
			}
			v = path.Base(v)
			if !safeFile(v) {
				continue
			}
			p := path.Join(dir, v)
			if !seen[p] {
				seen[p] = true
				report.Names = append(report.Names, p)
				count++
			}
		}
		report.Lines = append(report.Lines, fmt.Sprintf("%s · %s · %d Druckdateien", dir, cmd, count))
	}
	orderReport(&report, j)
	return report
}

type media struct {
	parts []Material
	note  string
	pred  int64
	hash  bool
}

// loadMedia reads one file. A text instead of a result says why it cannot be used.
func loadMedia(c *ftp.ServerConn, p string, j Job) (media, string, error) {
	if !safeFile(p) {
		return media{}, "", fmt.Errorf("Dateiname ungültig")
	}
	r, err := c.Retr(p)
	if err != nil {
		return media{}, "", err
	}
	data, e := io.ReadAll(io.LimitReader(r, (96<<20)+1))
	ce := r.Close()
	if len(data) > 96<<20 {
		return media{}, "Datei größer als 96 MiB", nil
	}
	if e != nil {
		return media{}, "Übertragung · " + reason(e), nil
	}
	if ce != nil {
		return media{}, "Datenkanal · " + reason(ce), nil
	}

 hash:=validMD5(j.MD5)&&strings.EqualFold(j.MD5,fmt.Sprintf("%x",md5.Sum(data)))
 if validMD5(j.MD5)&&!hash{return media{},"Datei abgelehnt: Prüfsumme stimmt nicht überein",nil}
 var parts []Material;var note string;var pred int64
 if strings.HasSuffix(strings.ToLower(p),".gcode"){
  head:=data[:min(len(data),128<<10)];parts=tagFilament(tagNozzle(header(head),headerNozzles(data)),readFilamentMetadata(bytes.NewReader(data)));pred=headerPlan(head);note="G-Code"
 }else{
  c,_:=cacheEntry(data,p,0);pred=cachePrediction(c,j);parts,note=usage(data,j)
 if len(parts)>0&&parts[0].MakerWorld==nil{for _,a:=range c.Plates {if len(a)>0&&a[0].MakerWorld!=nil {parts[0].MakerWorld=a[0].MakerWorld;break}}}
 }
 return media{parts,note,pred,hash},"",nil
}
func readMedia(c *ftp.ServerConn, p string, j Job) ([]Material, string, error) {
 m,why,err:=loadMedia(c,p,j);if err!=nil||why!=""{return nil,why,err}
 parts,note,pred,hash:=m.parts,m.note,m.pred,m.hash
 j.planned(parts,pred,hash)
 if hash && (active(j.State)||j.State=="FAILED") && len(parts)>0 {return parts,withPlan("FTPS · Prüfsumme · Sollverbrauch",pred),nil}
 if why:=filePlanCheck(j,pred,hash);why!=""{return nil,withPlan(why,pred),nil}
 if len(parts)==0{return nil,"Datei ohne Verbrauchswerte",nil}
 if j.State=="FAILED"{note+=" · Anteil bis zum Abbruch"}
 return parts,withPlan(note,pred),nil
}
func extract(d Device, code string, j Job) ([]Material, string, string) {
	if d.FilePin == "" {
		return nil, "Dateizugriff nicht eingerichtet", ""
	}
	c, _, e := files(d, code)
	if e != nil {
		return nil, "FTPS · " + reason(e), ""
	}
	defer c.Quit()
	note, last := "", ""
	for _, p := range candidates(j) {
		a, n, err := readMedia(c, p, j)
		if err != nil {
			last = reason(err)
			if !strings.HasPrefix(last, "550") && !strings.HasPrefix(last, "FTP") {
				return nil, "FTPS · " + last, ""
			}
			continue
		}
		if len(a) > 0 {
			return a, n, "ok"
		}
		if !strings.Contains(note,"Datei abgelehnt")||strings.Contains(n,"Datei abgelehnt"){note=n}
	}
	if note != "" {
		return nil, note, ""
	}
	inv := inventory(c, j)
	p, count := choose(inv.Names, j)
	if count > 1 {
		return nil, "Mehrere passende Dateien. Bitte Zuordnung prüfen.", ""
	}
	if p != "" {
		a, n, err := readMedia(c, p, j)
		if err != nil {
			return nil, "Datei sichtbar · " + reason(err), ""
		}
		if len(a) > 0 {
			return a, n, "ok"
		}
		return nil, n, ""
	}
	if len(inv.Names) > 0 {
		reported:=path.Base(strings.Split(j.File,"?")[0])
		if j.File=="" {reported="nicht gemeldet"}
		if r:=[]rune(reported);len(r)>100{reported=string(r[:100])+"…"}
		reported=strings.Map(func(r rune)rune{if r<32||r==127{return -1};return r},reported)
		checksum:="fehlt";if validMD5(j.MD5){checksum="vorhanden"}
		return nil, fmt.Sprintf("%d Druckdateien sichtbar, kein passender Dateiname · Druckerdatei: %s · Prüfsumme: %s",len(inv.Names),reported,checksum), ""
	}
	if len(inv.Lines) > 1 {
		for _, l := range inv.Lines {
			if strings.HasPrefix(l, "/ · ") {
				return nil, "Speicherprüfung " + l + " · " + last, ""
			}
		}
	}
	return nil, "Keine lesbare Druckdatei · " + last, ""
}
