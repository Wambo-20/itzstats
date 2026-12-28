from pathlib import Path
p=Path('README.md')
s=p.read_text(encoding='utf-8')
section="""## macOS (Beta)

**[Apple Silicon (M1, M2, M3, M4 und neuer)](downloads/itzStats-0.6.17-macOS-AppleSilicon.zip?raw=true)** · **[Intel-Mac](downloads/itzStats-0.6.17-macOS-Intel.zip?raw=true)** · [SHA256-Prüfsummen](downloads/SHA256-macOS.txt)

Eigenständige itzStats-App ab macOS 12. ZIP entpacken und itzStats.app in den Programme-Ordner ziehen. Beim ersten Start als Datenquelle „Dieser Mac“, Android Hub (QR-Kopplung), Raspberry Pi Hub, Home Assistant oder NAS wählen. Die lokale Erfassung benötigt einen wachen, laufenden Mac. Ein Hub zeichnet unabhängig vom Mac auf.

Die erste macOS-Beta verwendet dieselbe Statistiklogik und Oberfläche wie Windows 0.6.17, einschließlich Druckserien, Medaillen, Monatsherausforderungen, CSV und Transferexport. Der separate Windows-Desktop-Buddy, automatische App-Updates und die automatische Einrichtung des Autostarts fehlen noch. Der Buddy in der App bleibt verfügbar. Drucker-Zugangsdaten werden verschlüsselt im privaten lokalen App-Datenordner gespeichert; keine Windows-Datenbank direkt kopieren. Der Quellcode liegt unter [source/macos](source/macos/).

Die App ist nur ad-hoc signiert, nicht mit einem Apple-Developer-Zertifikat signiert und nicht notarisiert. macOS kann daher beim ersten Öffnen warnen oder die App blockieren. Beta auf eigene Verantwortung; Prüfsummen und Quelle prüfen. Die automatisierten Builds und der lokale Backend-Test sind erfolgreich, echte Mac-/Drucker-Tests stehen noch aus.

"""
if '## macOS (Beta)' not in s:
    start=s.index('**macOS und Linux:**')
    end=s.index('\n\n## Raspberry Pi Hub',start)
    s=s[:start]+section+'**Linux und Safari-Web-App:** Bei erreichbarer Hub-Weboberfläche im Heimnetz kannst du Linux per Browser bzw. macOS ab Sonoma 14 per Safari („Ablage → Zum Dock hinzufügen“) nutzen. [Apple-Anleitung](https://support.apple.com/de-de/104996). Android Hub stellt seine Weboberfläche nur lokal am Android-Gerät bereit; die macOS-App nutzt stattdessen die sichere Hub-Verbindung.'+s[end:]
    s=s.replace('[Windows herunterladen](#windows-64-bit)', '[Windows herunterladen](#windows-64-bit) · [macOS herunterladen](#macos-beta)',1)
p.write_text(s,encoding='utf-8')
