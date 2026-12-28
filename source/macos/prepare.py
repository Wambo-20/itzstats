#!/usr/bin/env python3
"""Stage the maintained Windows engine with the macOS platform adapters."""
from pathlib import Path
import shutil
import sys
import re
root=Path(__file__).resolve().parents[2]
src=root/'source/windows'
stage=Path(sys.argv[1]).resolve()
if stage.exists(): raise SystemExit("Use a new staging directory")
shutil.copytree(src,stage)
for p in stage.glob('*'):
    if '_windows' in p.name or p.suffix=='.syso' or p.name.startswith(('release_check','release_package')):
        if p.is_file(): p.unlink()
for name in ('green_windows.go','hub_admin_windows.go','buddy_windows.go'):
    shutil.copyfile(src/name,stage/name.replace('_windows','_darwin'))
for name in ('hub_admin_windows_test.go',):
    shutil.copyfile(src/name,stage/name.replace('_windows','_darwin'))
shutil.copyfile(Path(__file__).with_name('main.go'),stage/'main_darwin.go')
def replace(s,a,b):
    if a not in s: raise RuntimeError(f"Expected platform fragment missing: {a[:80]}")
    return s.replace(a,b)
s=(src/'story_export_windows.go').read_text(encoding='utf-8')
s=replace(s,'"golang.org/x/sys/windows"','"path/filepath"')
s=replace(s,'windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)','downloadsDir()')
s=replace(s,'windows.KnownFolderPath(windows.FOLDERID_Downloads,0)','downloadsDir()')
s+='''
func downloadsDir()(string,error){
 home,e:=os.UserHomeDir();if e!=nil{return "",e}
 dir:=filepath.Join(home,"Downloads");if e=os.MkdirAll(dir,0700);e!=nil{return "",e}
 return dir,nil
}
'''
(stage/'story_export_darwin.go').write_text(s,encoding='utf-8')
s=(src/'transfer_windows.go').read_text(encoding='utf-8')
s=replace(s,';"unsafe"','')
s=replace(s,'shell.NewProc("ShellExecuteW").Call(hwnd,0,uintptr(unsafe.Pointer(ptr(dir))),0,0,1)','_ = openPath(dir)')
(stage/'transfer_darwin.go').write_text(s,encoding='utf-8')
# Reuse the NAS engine's AES-GCM credential storage, scoped to the user's private directory.
s=(root/'source/nas/server.go').read_text(encoding='utf-8')
s=s[s.index('func loadKey('):s.index('func monitorServer(')]
(stage/'credentials_darwin.go').write_text('package main\nimport("crypto/aes";"crypto/cipher";"crypto/rand";"encoding/base64";"fmt";"os";"path/filepath";"strings")\n'+s,encoding='utf-8')
html=(src/'index.html').read_text(encoding='utf-8')
html=replace(html,'<label><input id="auto" type="checkbox" \'+(state.auto?\'checked\':\'\')+\'> Mit Windows im Hintergrund starten</label>','')
html=replace(html,"$('auto').onchange=async e=>{e.target.checked=await rpc('auto',{Name:e.target.checked?'on':'off'})};","")
html=replace(html,'<hr><button class="wide" onclick="desktopBuddySettings()">Desktop-Buddy</button>','')
html=replace(html,'Der Buddy zeigt neue Meldungen auch bei geschlossenem Windows-Fenster an.','Der Buddy zeigt Meldungen in der App an.')
html=replace(html,'<button class="wide" onclick="checkUpdate(true)">Nach Updates suchen</button>','<button class="wide" onclick="rpc(&quot;updateOpen&quot;)">macOS-Downloads auf GitHub</button>')
html=replace(html,"checkUpdate();setInterval(()=>checkUpdate(false),60000);document.addEventListener('visibilitychange',()=>{if(!document.hidden)checkUpdate(false)});","")
html=html.replace('Windows lokal','macOS lokal').replace('Windows: ','macOS: ').replace('Dieser PC','Dieser Mac').replace('solange Windows läuft','solange der Mac läuft').replace('Wenn der PC ausgeschaltet ist','Wenn der Mac ausgeschaltet ist oder schläft').replace('auch wenn Windows aus ist','auch wenn der Mac aus ist').replace('Bei Bedarf itzStats in der Windows-Firewall für private Netzwerke zulassen.','Bei Bedarf den Zugriff auf das lokale Netzwerk in macOS erlauben.')
(stage/'index.html').write_text(html,encoding='utf-8')
