#!/usr/bin/env python3
"""Stage the tested shared desktop tracker, with Linux-specific adapters."""
from pathlib import Path
import subprocess, sys
root=Path(__file__).resolve().parents[2]
stage=Path(sys.argv[1]).resolve()
subprocess.run([sys.executable,str(root/'source/macos/prepare.py'),str(stage)],check=True)
for path in stage.glob('*_darwin*.go'):
    path.rename(path.with_name(path.name.replace('_darwin','_linux')))
p=stage/'main_linux.go'
s=p.read_text(encoding='utf-8')
def replace(s,a,b):
    if a not in s: raise RuntimeError('Missing expected fragment: '+a[:100])
    return s.replace(a,b)
s=replace(s,'exec.Command("/usr/bin/open",path)','exec.Command("xdg-open",path)')
s=replace(s,'Autostart bitte in macOS unter Anmeldeobjekte verwalten','Autostart bitte in den Einstellungen deiner Linux-Desktopumgebung verwalten')
s=replace(s,'#macos-beta','#linux-beta')
s=replace(s,'func enqueueDesktopBuddy(title,msg string) { ui.Eval(fmt.Sprintf("showBuddy(%s,%s)",encode(title),encode(msg))) }','''func enqueueDesktopBuddy(title,msg string) {
 ui.Eval(fmt.Sprintf("showBuddy(%s,%s)",encode(title),encode(msg)))
 prefs,_:=readUISettings(root)
 send(map[string]any{"kind":"buddy","title":title,"text":msg,"disabled":prefs.DesktopBuddyOff||prefs.buddyMuted(title),"force":strings.Contains(title,"Testbenachrichtigung")})
}''')
p.write_text(s,encoding='utf-8')
p=stage/'index.html'
s=p.read_text(encoding='utf-8')
s=s.replace('Dieser Mac','Dieser PC').replace('solange der Mac läuft','solange Linux läuft').replace('Wenn der Mac ausgeschaltet ist oder schläft','Wenn der PC ausgeschaltet ist oder schläft').replace('auch wenn der Mac aus ist','auch wenn der PC aus ist').replace('macOS','Linux').replace('in Linux erlauben','in Linux erlauben')
s=replace(s,"{Name:'frech'}),'Wenn du gerade nicht auf der Startseite bist'","{Name:'frech'}),'Als Benachrichtigung, auch wenn itzStats im Hintergrund ist'")
s=replace(s,'Der Buddy zeigt Meldungen in der App an.','Der Buddy zeigt Meldungen in der App und bei minimiertem Fenster als Linux-Benachrichtigung an.')
link='<hr><button class="wide" onclick="desktopBuddySettings()">Desktop-Buddy</button>'
s=replace(s,'id="buddyTest">Buddy testen</button>','id="buddyTest">Buddy testen</button>'+link)
s=replace(s,'id="remSave">Speichern</button>','id="remSave">Speichern</button>'+link)
s=s.replace('Automatisch ausgeblendete Meldungen bleiben ungelesen im Buddy. Mehrere Meldungen warten nacheinander.','Anzeigedauer in der App. Die Anzeigedauer der Linux-Benachrichtigungen verwaltet deine Desktopumgebung.')
p.write_text(s,encoding='utf-8')
