from pathlib import Path
p=Path('README.md')
s=p.read_text(encoding='utf-8')
base='https://github.com/Wambo-20/itzstats/releases/download/macos-v0.6.17-beta.2/'
section=f"""## macOS (Beta)

**[Apple Silicon (M-Serie)]({base}itzStats-0.6.17-macOS-AppleSilicon.zip)** · **[Intel-Mac]({base}itzStats-0.6.17-macOS-Intel.zip)** · [SHA256-Prüfsummen]({base}SHA256-macOS.txt)

Erste eigenständige macOS-Testversion (Electron-Fenster). ZIP entpacken und itzStats.app in den Programme-Ordner ziehen. Datenquelle auswählen: dieser Mac, Android Hub per QR, Raspberry Pi Hub, Home Assistant oder NAS. Lokal erfasst die App nur bei laufendem, wachem Mac. Der Hub arbeitet unabhängig davon.

Die App übernimmt die Statistiklogik, Druckserien, Medaillen, Monatsherausforderungen, CSV und Transferexport von 0.6.17. Der Buddy steht in der App zur Verfügung; die separate Desktop-Buddy-Einblendung, automatische Updates und Autostart-Einrichtung fehlen zunächst. Kein Cloudkonto nötig.

**Test-Beta:** nicht signiert und nicht notarisiert. macOS kann beim ersten Öffnen „unbekannter Entwickler“ anzeigen. Beim Öffnen kann macOS warnen. Die Backend-Tests und die Cross-Kompilierung wurden auf Linux durchgeführt. Die App wurde noch nicht auf einem echten Mac mit Druckern getestet. Nutzung auf eigene Verantwortung; Prüfsummen und Quelle prüfen.

"""
if '## macOS (Beta)' not in s:
    start=s.index('**macOS und Linux:**')
    end=s.index('\n\n## Raspberry Pi Hub',start)
    s=s[:start]+section+'**Linux und Safari-Web-App:** Bei erreichbarer Hub-Weboberfläche im Heimnetz kannst du Linux per Browser bzw. macOS ab Sonoma 14 per Safari („Ablage → Zum Dock hinzufügen“) nutzen. [Apple-Anleitung](https://support.apple.com/de-de/104996). Android Hub stellt seine Weboberfläche nur lokal am Android-Gerät bereit; die macOS-App nutzt stattdessen die sichere Hub-Verbindung.'+s[end:]
    s=s.replace('[Windows herunterladen](#windows-64-bit)', '[Windows herunterladen](#windows-64-bit) · [macOS herunterladen](#macos-beta)',1)
p.write_text(s,encoding='utf-8')
