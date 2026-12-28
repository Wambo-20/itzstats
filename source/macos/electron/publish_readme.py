from pathlib import Path
p=Path('README.md')
s=p.read_text(encoding='utf-8')
guide = Path('source/macos/electron/INSTALLATION-macOS.md').read_text(encoding='utf-8').strip()
base='https://github.com/Wambo-20/itzstats/releases/download/macos-v0.6.19-beta.1/'
section=f"""## macOS (Beta)

**[Apple Silicon (M-Serie)]({base}itzStats-0.6.19-macOS-AppleSilicon.zip)** · **[Intel-Mac]({base}itzStats-0.6.19-macOS-Intel.zip)** · [SHA256-Prüfsummen]({base}SHA256-macOS.txt)

Datenquelle auswählen: dieser Mac, Android Hub per QR, Raspberry Pi Hub, Home Assistant oder NAS. Lokal erfasst die App nur bei laufendem, wachem Mac. Der Hub arbeitet unabhängig davon.

Die App übernimmt die Statistiklogik, Druckserien, Medaillen, Monatsherausforderungen, CSV und Transferexport von 0.6.19. Der Buddy steht in der App zur Verfügung; Updateprüfung und SHA256-geprüfter Download sind integriert; Installation über das Betriebssystem. Die separate Desktop-Buddy-Einblendung und Autostart-Einrichtung fehlen zunächst. Kein Cloudkonto nötig.

{guide}

"""
if '## macOS (Beta)' in s:
    start = s.index('## macOS (Beta)')
    end = next((s.index(marker,start) for marker in ('**Browser und Safari-Web-App:**','**Linux und Safari-Web-App:**') if marker in s[start:]),-1)
    assert end >= 0
    s = s[:start] + section + s[end:]
else:
    start=s.index('**macOS und Linux:**')
    end=s.index('\n\n## Raspberry Pi Hub',start)
    s=s[:start]+section+'**Linux und Safari-Web-App:** Bei erreichbarer Hub-Weboberfläche im Heimnetz kannst du Linux per Browser bzw. macOS ab Sonoma 14 per Safari („Ablage → Zum Dock hinzufügen“) nutzen. [Apple-Anleitung](https://support.apple.com/de-de/104996). Android Hub stellt seine Weboberfläche nur lokal am Android-Gerät bereit; die macOS-App nutzt stattdessen die sichere Hub-Verbindung.'+s[end:]
    s=s.replace('[Windows herunterladen](#windows-64-bit)', '[Windows herunterladen](#windows-64-bit) · [macOS herunterladen](#macos-beta)',1)
p.write_text(s,encoding='utf-8')
