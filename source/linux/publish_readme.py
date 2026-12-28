from pathlib import Path
p=Path('README.md')
s=p.read_text(encoding='utf-8')
base='https://github.com/Wambo-20/itzstats/releases/download/linux-v0.6.19-beta.1/'
section=f"""## Linux (Beta)

**[Linux amd64 (.deb)]({base}itzStats-0.6.19-Linux-amd64.deb)** · **[Linux arm64 (.deb)]({base}itzStats-0.6.19-Linux-arm64.deb)** · [SHA256-Prüfsummen]({base}SHA256-Linux.txt) · [Installationsanleitung](source/linux/INSTALLATION.md)

Eigenständige Desktop-App für Debian, Ubuntu und Linux Mint (64 Bit) mit lokalem Tracker, Hub-Verbindung, Medaillen und Buddy. Native Desktop-Benachrichtigungen bei minimiertem Fenster, keine separate animierte Desktop-Figur. Installation über die Paketverwaltung, Start aus dem Anwendungsmenü. Die App muss für lokale Erfassung geöffnet bleiben; Schließen beendet den Tracker. Mit NAS, Home Assistant oder Hub läuft der Tracker unabhängig vom Desktop weiter. Updateprüfung in der App mit SHA256-geprüftem DEB-Download, Installation über die Paketverwaltung; noch nicht auf echten Linux-Desktops und Druckern abschließend getestet.

"""
if '## Linux (Beta)' in s:
    start=s.index('## Linux (Beta)')
    end=s.index('## macOS (Beta)',start)
    s=s[:start]+section+s[end:]
else:
    s=s.replace('## macOS (Beta)',section+'## macOS (Beta)',1)
if '[Linux herunterladen](#linux-beta)' not in s:
    s=s.replace('[macOS herunterladen](#macos-beta)','[macOS herunterladen](#macos-beta) · [Linux herunterladen](#linux-beta)',1)
s=s.replace('**Linux und Safari-Web-App:**','**Browser und Safari-Web-App:**')
p.write_text(s,encoding='utf-8')
