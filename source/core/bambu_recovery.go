package main

import "strings"

// Only compare real file identities (not merely a task ID reused by a reprint).
func sameBambuFile(a,b Job) bool {
 if a.SN=="" || a.SN!=b.SN || strings.HasPrefix(a.SN,"PRUSA") || strings.HasPrefix(a.SN,"MOON") || strings.HasPrefix(a.SN,"CREAL") {return false}
 if a.Plate!="" && b.Plate!="" && a.Plate!=b.Plate {return false}
 if validMD5(a.MD5)&&validMD5(b.MD5)&&!strings.EqualFold(a.MD5,b.MD5){return false}
 if a.File!="" && b.File!="" {return strings.EqualFold(a.File,b.File)}
 return a.Name!="" && a.Name!="Druckauftrag" && strings.EqualFold(a.Name,b.Name)
}
func samePacketFile(j Job,p Packet) bool {
 if p.Plate!=""&&j.Plate!=""&&p.Plate!=j.Plate{return false}
 if validMD5(p.MD5)&&validMD5(j.MD5)&&!strings.EqualFold(p.MD5,j.MD5){return false}
 if p.File!=""&&j.File!="" {return strings.EqualFold(j.File,p.File)}
 if p.Name!=""&&j.Name!=""&&j.Name!="Druckauftrag" {return strings.EqualFold(j.Name,p.Name)}
 return p.Task!=""&&p.Task!="0"&&p.Task==j.Task
}
// Most messages are deltas without any name of the print.
func samePacketOrDelta(j Job,p Packet) bool {
 return p.File==""&&p.Name==""&&p.Task==""||samePacketFile(j,p)
}
// bambuCarryOver finds the entry that an older itzStats made of the first
// minutes of a print, while the printer still reported the 100 % of the one
// before. It ends where the real entry of the same file begins.
func bambuCarryOver(j,next Job) bool {
 return j.Last-j.Start<=600 && j.Seconds<=600 && j.Last<=next.Start && next.Start-j.Last<=30
}
func staleBambuCompletion(j Job,p Packet,t int64) bool {
 return j.State=="FINISH" && t>=j.Last && t-j.Last<=30 && p.State=="RUNNING" && p.Progress!=nil && *p.Progress==100 && samePacketFile(j,p)
}
func sameBambuTail(j Job,p Packet) bool {
 return active(j.State) && j.Progress==100 && p.State=="RUNNING" && p.Progress!=nil && *p.Progress==100 && samePacketFile(j,p)
}
