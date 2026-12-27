package main

import (
 "fmt"
 "unsafe"
 "golang.org/x/sys/windows"
)

// A separate, non-activating Windows tool window on the WebView's UI thread.
// The user can keep working while notifications wait for an explicit click.
type buddyMessage struct{Title,Text string}
var buddyQueue []buddyMessage
var buddyWindow uintptr
var buddyRegistered bool
var buddyGD = windows.NewLazySystemDLL("gdi32.dll")
type buddyRect struct{Left,Top,Right,Bottom int32}
type buddyPaint struct{DC uintptr;Erase int32;Rect buddyRect;Restore,IncUpdate int32;Reserved [32]byte}
type buddyClass struct{
 Size,Style uint32
 Proc uintptr
 ClassExtra,WindowExtra int32
 Instance,Icon,Cursor,Background uintptr
 Menu,Name *uint16
 SmallIcon uintptr
}
func buddyGDI(name string,a ...uintptr)uintptr{r,_,_:=buddyGD.NewProc(name).Call(a...);return r}
func buddyColor(r,g,b uintptr)uintptr{return r|g<<8|b<<16}
func buddyDrawText(dc uintptr,s string,rect buddyRect,color uintptr,size int,weight uintptr,flags uintptr){
 font:=buddyGDI("CreateFontW",uintptr(int32(-size)),0,0,0,weight,0,0,0,1,0,0,5,0,uintptr(unsafe.Pointer(ptr("Segoe UI"))))
 if font!=0 {old:=buddyGDI("SelectObject",dc,font);defer func(){buddyGDI("SelectObject",dc,old);buddyGDI("DeleteObject",font)}()}
 buddyGDI("SetBkMode",dc,1)
 buddyGDI("SetTextColor",dc,color)
 call("DrawTextW",dc,uintptr(unsafe.Pointer(ptr(s))),^uintptr(0),uintptr(unsafe.Pointer(&rect)),flags|0x800)
}
func buddyShape(dc uintptr,rect buddyRect,radius int,color uintptr){
 brush:=buddyGDI("CreateSolidBrush",color);if brush==0{return}
 oldBrush:=buddyGDI("SelectObject",dc,brush)
 pen:=buddyGDI("GetStockObject",8);oldPen:=buddyGDI("SelectObject",dc,pen)
 buddyGDI("RoundRect",dc,uintptr(rect.Left),uintptr(rect.Top),uintptr(rect.Right),uintptr(rect.Bottom),uintptr(radius),uintptr(radius))
 buddyGDI("SelectObject",dc,oldPen);buddyGDI("SelectObject",dc,oldBrush);buddyGDI("DeleteObject",brush)
}
func buddyWindowProc(h,m,w,l uintptr)uintptr{
 switch m{
 case 0x000f: // WM_PAINT
  var ps buddyPaint
  dc:=call("BeginPaint",h,uintptr(unsafe.Pointer(&ps)))
  if dc!=0{
   var rect buddyRect;call("GetClientRect",h,uintptr(unsafe.Pointer(&rect)))
   settings,_:=readUISettings(root)
   dark:=settings.Theme=="dark"
   bg,fg,muted:=buddyColor(249,251,255),buddyColor(23,35,55),buddyColor(69,87,111)
   if dark {bg,fg,muted=buddyColor(29,37,50),buddyColor(241,246,255),buddyColor(172,187,209)}
   brush:=buddyGDI("CreateSolidBrush",bg)
   call("FillRect",dc,uintptr(unsafe.Pointer(&rect)),brush);buddyGDI("DeleteObject",brush)
   // Original little hotend mascot, drawn from simple metal-like shapes.
   buddyShape(dc,buddyRect{18,13,70,62},15,buddyColor(228,235,245))
   buddyShape(dc,buddyRect{33,4,55,19},8,buddyColor(178,190,205))
   buddyShape(dc,buddyRect{26,26,62,47},10,buddyColor(36,119,216))
   buddyShape(dc,buddyRect{34,32,40,39},5,buddyColor(255,255,255))
   buddyShape(dc,buddyRect{48,32,54,39},5,buddyColor(255,255,255))
   buddyShape(dc,buddyRect{39,48,49,53},4,buddyColor(79,98,123))
   buddyShape(dc,buddyRect{31,60,57,70},5,buddyColor(222,170,43))
   buddyShape(dc,buddyRect{38,69,50,80},5,buddyColor(184,130,20))
   if len(buddyQueue)>0 {
    msg:=buddyQueue[0]
    buddyDrawText(dc,"itzStats · Buddy",buddyRect{83,10,rect.Right-12,31},muted,13,600,0x20|0x8000)
    buddyDrawText(dc,msg.Title,buddyRect{83,32,rect.Right-12,57},fg,16,700,0x20|0x8000)
    buddyDrawText(dc,msg.Text,buddyRect{83,59,rect.Right-13,rect.Bottom-28},fg,14,400,0x10|0x8000)
    footer:="Anklicken zum Öffnen";if len(buddyQueue)>1 {footer+=fmt.Sprintf(" · %d weitere",len(buddyQueue)-1)}
    buddyDrawText(dc,footer,buddyRect{83,rect.Bottom-23,rect.Right-12,rect.Bottom-5},buddyColor(35,128,231),12,600,0x20|0x8000)
   }
  }
  call("EndPaint",h,uintptr(unsafe.Pointer(&ps)));return 0
 case 0x21: return 3 // MA_NOACTIVATE
 case 0x0202:
  if len(buddyQueue)>0{
   msg:=buddyQueue[0];buddyQueue=buddyQueue[1:];refreshDesktopBuddy()
   display(false)
   ui.Dispatch(func(){ui.Eval(fmt.Sprintf("openDesktopBuddy(%s)",encode(msg.Title)))})
  };return 0
 case 0x0010:
  // The popup is dismissed only by clicking it or disabling the preference.
  return 0
 }
 return call("DefWindowProcW",h,m,w,l)
}
func refreshDesktopBuddy(){
 if len(buddyQueue)==0 {if buddyWindow!=0{call("ShowWindow",buddyWindow,0)};return}
 if !buddyRegistered{
  kernel:=windows.NewLazySystemDLL("kernel32.dll")
  instance,_,_:=kernel.NewProc("GetModuleHandleW").Call(0)
  c:=buddyClass{Size:uint32(unsafe.Sizeof(buddyClass{})),Proc:windows.NewCallback(buddyWindowProc),Instance:instance,Cursor:call("LoadCursorW",0,32649),Name:ptr("itzStatsDesktopBuddy")}
  if call("RegisterClassExW",uintptr(unsafe.Pointer(&c)))==0{return}
  buddyRegistered=true
  buddyWindow=call("CreateWindowExW",0x08000000|0x80|0x8,uintptr(unsafe.Pointer(c.Name)),uintptr(unsafe.Pointer(ptr("itzStats Buddy"))),0x80000000|0x00800000,0,0,400,142,0,0,instance,0)
 }
 if buddyWindow==0{return}
 var rect buddyRect
 if call("SystemParametersInfoW",48,0,uintptr(unsafe.Pointer(&rect)),0)==0{return}
 width,height:=int32(400),int32(142)
 if rect.Right-rect.Left<width+24{width=rect.Right-rect.Left-24}
 call("SetWindowPos",buddyWindow,^uintptr(0),uintptr(rect.Right-width-16),uintptr(rect.Bottom-height-16),uintptr(width),uintptr(height),0x0010|0x0040)
 call("InvalidateRect",buddyWindow,0,1)
}
func clearDesktopBuddy(){buddyQueue=nil;refreshDesktopBuddy()}
func enqueueDesktopBuddy(title,msg string){
 settings,e:=readUISettings(root);if e!=nil||settings.DesktopBuddyOff{return}
 for _,item:=range buddyQueue {if item.Title==title&&item.Text==msg{return}}
 if len(buddyQueue)>=180{buddyQueue=buddyQueue[1:]}
 buddyQueue=append(buddyQueue,buddyMessage{title,msg});refreshDesktopBuddy()
}
