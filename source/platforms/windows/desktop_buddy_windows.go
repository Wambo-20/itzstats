package main

import (
	"encoding/json"
	"slices"
	"strings"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Layered tool window: no rectangular window frame or activation.
type buddyMessage struct {
	Title, Text string
	Until       time.Time
 Seconds     int
 Comment     bool
}

var buddyDrawWidth int
var buddyDrawScale float64

var buddyQueue []buddyMessage
var buddyWindow uintptr
var buddyGD = windows.NewLazySystemDLL("gdi32.dll")

type buddyRect struct{ Left, Top, Right, Bottom int32 }
type buddyPoint struct{ X, Y int32 }
type buddyClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type buddyBitmapInfo struct {
	Size                   uint32
	Width, Height          int32
	Planes, Bits           uint16
	Compression, ImageSize uint32
	XPels, YPels           int32
	Colors, Important      uint32
}

//go:uintptrescapes
func buddyGDI(name string, a ...uintptr) uintptr {
	r, _, _ := buddyGD.NewProc(name).Call(a...)
	return r
}
func buddyDrawText(dc uintptr, s string, rect buddyRect, size int, weight uintptr, flags uintptr) {
	font := buddyGDI("CreateFontW", uintptr(int32(-size)), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(ptr("Segoe UI"))))
	if font != 0 {
		old := buddyGDI("SelectObject", dc, font)
		defer func() { buddyGDI("SelectObject", dc, old); buddyGDI("DeleteObject", font) }()
	}
	buddyGDI("SetBkMode", dc, 1)
	buddyGDI("SetTextColor", dc, 0xffffff)
	call("DrawTextW", dc, uintptr(unsafe.Pointer(ptr(s))), ^uintptr(0), uintptr(unsafe.Pointer(&rect)), flags|0x800)
}
func buddyDark() bool {
	settings, _ := readUISettings(root)
	switch settings.Theme {
	case "dark":
		return true
	case "light":
		return false
	}
	k, e := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if e != nil {
		return false
	}
	defer k.Close()
	v, _, e := k.GetIntegerValue("AppsUseLightTheme")
	return e == nil && v == 0
}
func renderDesktopBuddy(h uintptr, x, y, width, height int, scale float64, opacity byte) bool {
	if len(buddyQueue) == 0 {
		return false
	}
	screen := call("GetDC", 0)
	if screen == 0 {
		return false
	}
	defer call("ReleaseDC", 0, screen)
	dc := buddyGDI("CreateCompatibleDC", screen)
	if dc == 0 {
		return false
	}
	defer buddyGDI("DeleteDC", dc)
	info := buddyBitmapInfo{Size: 40, Width: int32(width), Height: -int32(height), Planes: 1, Bits: 32}
	var raw unsafe.Pointer
	bitmap := buddyGDI("CreateDIBSection", dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&raw)), 0, 0)
	if bitmap == 0 || raw == nil {
		return false
	}
	defer buddyGDI("DeleteObject", bitmap)
	old := buddyGDI("SelectObject", dc, bitmap)
	defer buddyGDI("SelectObject", dc, old)
	pix := unsafe.Slice((*byte)(raw), width*height*4)
	clear(pix)
	dark := buddyDark()
	im := buddyGlass(width, height, scale, dark)
	sr := func(l, t, r, b float64) buddyRect {
		return buddyRect{int32(l * scale), int32(t * scale), int32(r * scale), int32(b * scale)}
	}
	right := float64(width)/scale - 24
	titleRight := right - 28
	paintBuddyClose(im, scale, dark)
	msg := buddyQueue[0]
	buddyDrawText(dc, msg.Title, sr(106, 25, titleRight, 48), int(17*scale), 650, 0x20|0x8000)
	buddyDrawText(dc, msg.Text, sr(106, 52, right, 112), int(14*scale), 400, 0x10|0x8000)
	footer := "Meldung ansehen"
	if msg.Comment {
  footer = "20 Sekunden · Anklicken zum Schließen"
 } else if msg.Seconds>0 {
  footer=fmt.Sprintf("Meldung ansehen · %d s",msg.Seconds)
 }
	if len(buddyQueue) > 1 {
		footer += fmt.Sprintf("  ·  %d weitere", len(buddyQueue)-1)
	}
	buddyDrawText(dc, footer, sr(106, 115, right, 137), int(12*scale), 600, 0x20|0x8000)
	// GDI produces a grayscale text mask in the otherwise empty DIB.
	buddyGDI("GdiFlush")
	for i := 0; i < len(pix); i += 4 {
		p := i / 4
		py := float64(p/width) / scale
		a := pix[i+1]
		if a > 0 {
			ink := color.NRGBA{22, 33, 49, a}
			if dark {
				ink = color.NRGBA{243, 247, 255, a}
			}
			if py >= 114 {
				if dark {
					ink = color.NRGBA{134, 189, 255, a}
				} else {
					ink = color.NRGBA{0, 99, 203, a}
				}
			}
			px := p % width
			yy := p / width
			draw.Draw(im, image.Rect(px, yy, px+1, yy+1), &image.Uniform{ink}, image.Point{}, draw.Over)
		}
		pix[i], pix[i+1], pix[i+2], pix[i+3] = im.Pix[i+2], im.Pix[i+1], im.Pix[i], im.Pix[i+3]
	}
	dest := buddyPoint{int32(x), int32(y)}
	size := buddyPoint{int32(width), int32(height)}
	src := buddyPoint{}
	blend := uint32(0x01000000) | uint32(opacity)<<16
	ok := call("UpdateLayeredWindow", h, screen, uintptr(unsafe.Pointer(&dest)), uintptr(unsafe.Pointer(&size)), dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	return ok != 0
}
func buddyWindowProc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x21:
		return 3 // MA_NOACTIVATE
	case 0x0113: // WM_TIMER
		if w == 1 {
			refreshDesktopBuddy()
			return 0
		}
	case 0x0202:
		if len(buddyQueue) > 0 {
			msg := buddyQueue[0]
			buddyQueue = buddyQueue[1:]
			closeHit := buddyCloseHit(buddyDrawWidth, buddyDrawScale, int(int16(l&0xffff)), int(int16((l>>16)&0xffff)))
			refreshDesktopBuddy()
			if closeHit && !msg.Comment {
				go markDesktopBuddy(msg)
			}
			if closeHit || msg.Comment {
				return 0
			}
			display(false)
			ui.Dispatch(func() { ui.Eval(fmt.Sprintf("openDesktopBuddy(%s)", encode(msg.Title))) })
		}
		return 0
	case 0x0010:
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}
func pruneBuddyQueue(queue []buddyMessage,now time.Time) []buddyMessage {
 kept:=queue[:0]
 for _,m:=range queue {
  if m.Until.IsZero()||now.Before(m.Until){kept=append(kept,m)}
 }
 return kept
}
func startBuddyCountdown(m *buddyMessage,now time.Time) {
 if !m.Comment&&m.Seconds>0&&m.Until.IsZero(){m.Until=now.Add(time.Duration(m.Seconds)*time.Second)}
}
func refreshDesktopBuddy() {
 buddyQueue=pruneBuddyQueue(buddyQueue,time.Now())
	if buddyWindow != 0 {
		call("KillTimer", buddyWindow, 1)
	}
	if len(buddyQueue) == 0 {
		if buddyWindow != 0 {
			call("ShowWindow", buddyWindow, 0)
		}
		return
	}
	if buddyWindow == 0 {
		kernel := windows.NewLazySystemDLL("kernel32.dll")
		instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
		c := buddyClass{Size: uint32(unsafe.Sizeof(buddyClass{})), Proc: windows.NewCallback(buddyWindowProc), Instance: instance, Cursor: call("LoadCursorW", 0, 32649), Name: ptr("itzStatsDesktopBuddy")}
		call("RegisterClassExW", uintptr(unsafe.Pointer(&c)))
		buddyWindow = call("CreateWindowExW", 0x08000000|0x80|0x8|0x80000, uintptr(unsafe.Pointer(c.Name)), uintptr(unsafe.Pointer(ptr("itzStats Buddy"))), 0x80000000, 0, 0, 420, 150, 0, 0, instance, 0)
	}
	if buddyWindow == 0 {
		return
	}
	var rect buddyRect
	if call("SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&rect)), 0) == 0 {
		return
	}
	scale := 1.0
	dpi := u.NewProc("GetDpiForWindow")
	if dpi.Find() == nil {
		if v, _, _ := dpi.Call(hwnd); v >= 96 && v <= 384 {
			scale = float64(v) / 96
		}
	}
	width, height := int(420*scale), int(150*scale)
	if available := int(rect.Right-rect.Left) - 24; available < width {
		width = available
	}
	if width < int(240*scale) {
		return
	}
	x, y := int(rect.Right)-width-8, int(rect.Bottom)-height-8
	if renderDesktopBuddy(buddyWindow, x, y, width, height, scale, 255) {
		buddyDrawWidth, buddyDrawScale = width, scale
  startBuddyCountdown(&buddyQueue[0],time.Now())
		if until := buddyQueue[0].Until; !until.IsZero() {
			ms := time.Until(until).Milliseconds()
			call("SetTimer", buddyWindow, 1, uintptr(max(ms, 15)), 0)
		}
		call("SetWindowPos", buddyWindow, ^uintptr(0), 0, 0, 0, 0, 0x0010|0x0040|0x0001|0x0002)
	}
}
// A message closed in the corner counts as read everywhere.
func markDesktopBuddy(msg buddyMessage) {
	items, g := []Notification{}, currentGreen()
	if desktopMode == "server" && g != nil {
		raw, e := g.read("notificationLog")
		if e != nil || json.Unmarshal(raw, &items) != nil {
			return
		}
	} else {
		items = notificationLog()
	}
	for _, n := range items {
		if n.Title != msg.Title || n.Text != msg.Text {
			continue
		}
		if desktopMode == "server" && g != nil {
			g.buddyMark("read", []string{buddyKey(n)})
		} else {
			markBuddy("read", buddyKey(n))
		}
		return
	}
}

// Messages read or removed elsewhere leave the corner, too.
func clearSharedBuddy(items []Notification, m buddyMarksReply) {
	gone := map[string]bool{}
	for _, n := range items {
		if k := buddyKey(n); slices.Contains(m.Read, k) || slices.Contains(m.Gone, k) {
			gone[n.Title+"\x00"+n.Text] = true
		}
	}
	ui.Dispatch(func() {
		kept := buddyQueue[:0]
		for _, q := range buddyQueue {
			if q.Comment || !gone[q.Title+"\x00"+q.Text] {
				kept = append(kept, q)
			}
		}
		if len(kept) != len(buddyQueue) {
			buddyQueue = kept
			refreshDesktopBuddy()
		}
	})
}
func clearDesktopBuddy() { buddyQueue = nil; refreshDesktopBuddy() }
func applyDesktopBuddySettings(v uiSettings) {
 if v.DesktopBuddyOff{clearDesktopBuddy();return}
 for i:=range buddyQueue {if !buddyQueue[i].Comment{buddyQueue[i].Seconds=v.BuddySeconds;buddyQueue[i].Until=time.Time{}}}
 refreshDesktopBuddy()
}
func desktopInFront() bool {
	return call("IsWindowVisible", hwnd) != 0 && call("IsIconic", hwnd) == 0 && call("GetForegroundWindow") == hwnd
}
func buddyInApp(title string) bool {
	return title != "Wartung prüfen" && !strings.HasPrefix(title, "itzStats ·") && !strings.HasPrefix(title, "Buddy ·")
}
func enqueueDesktopBuddy(title, msg string) {
	settings, e := readUISettings(root)
	if e != nil || settings.buddyMuted(title) {
		return
	}
	// The window tells it when it is in front, or when the corner of the desktop is switched off.
	// Otherwise update and maintenance messages keep their own click target on the desktop.
	if !settings.buddyAppOff() && (settings.DesktopBuddyOff || desktopInFront() && buddyInApp(title)) {
		ui.Eval(fmt.Sprintf("buddyInApp(%s,%s)", encode(title), encode(msg)))
		return
	}
	if settings.DesktopBuddyOff {
		return
	}
	for _, item := range buddyQueue {
		if item.Title == title && item.Text == msg {
			return
		}
	}
	if len(buddyQueue) >= 180 {
		buddyQueue = buddyQueue[1:]
	}
	buddyQueue = append(buddyQueue, buddyMessage{Title: title, Text: msg, Seconds:settings.BuddySeconds})
	refreshDesktopBuddy()
}

// The comment is cosmetic, unlike important notifications: it never changes
// notification history and is automatically dismissed after 20 seconds.
func routePersonalBuddyComment(text string) {
	if desktopInFront() {
		ui.Eval(fmt.Sprintf("showPersonalComment(%s)", encode(text)))
		return
	}
	settings, e := readUISettings(root)
	if e != nil || settings.DesktopBuddyOff {
		return
	}
	// Keep important notifications ahead of temporary comments.
	buddyQueue = append(buddyQueue, buddyMessage{Title: "Buddy", Text: text, Comment:true, Until: time.Now().Add(20 * time.Second)})
	refreshDesktopBuddy()
}
