# itzStats für Linux (Beta)

Eigenständige Desktop-Version von itzStats 0.0.0, mit lokalem Tracker oder vorhandener Datenquelle (NAS, Home Assistant, Raspberry Pi Hub, Android Hub). Buddy-Meldungen in der App und native Linux-Benachrichtigungen auch bei minimiertem Fenster. Die separate animierte Windows-Buddy-Figur auf dem Desktop ist noch nicht enthalten. Die Desktopumgebung bestimmt die Darstellung und Anzeigedauer der nativen Meldungen.

## Installation

Für Debian, Ubuntu und Linux Mint (64 Bit). Architektur mit `uname -m` prüfen: x86_64 = amd64, aarch64 = arm64. Die tatsächliche Kompatibilität hängt von Distribution und Version ab.

Passende .deb-Datei und SHA256-Linux.txt aus dem offiziellen Release laden, Prüfsummen vergleichen. Die Beta ist nicht digital signiert. Nur aus dem offiziellen Repository installieren.

Datei per Paketverwaltung öffnen oder im Downloadordner im Terminal:

```sh
sudo apt install ./itzStats-0.0.0-Linux-amd64.deb
```

Auf ARM64 stattdessen den Dateinamen mit arm64 verwenden. itzStats anschließend über das Anwendungsmenü öffnen. Nicht mit sudo starten. Die lokalen Daten bleiben in `~/.config/itzStats` (bzw. XDG_CONFIG_HOME) gespeichert.

Bei lokaler Erfassung muss der PC eingeschaltet und die App geöffnet bleiben. Das Fenster darf minimiert werden. Schließen beendet die Erfassung. Bei einer externen Datenquelle zeichnet der Hub unabhängig weiter auf. Ein Autostart ist nicht eingerichtet, Updates installierst du selbst über die Paketverwaltung. NAS-Daten werden nicht automatisch übernommen: bei bestehendem NAS dieses als Datenquelle auswählen oder mit einem Backup umziehen.

Beta: automatisierte Tracker- und Starttests, keine abschließenden Tests auf echten Linux-Desktops und Druckern. Bitte Distribution, Desktopumgebung und Druckermodell bei Fehlern angeben.

Unter Einstellungen → Nach Updates suchen kann die App die neue Version laden und anhand der SHA256-Prüfsumme prüfen. Danach itzStats nach laufenden Drucken beenden und das DEB über die Paketverwaltung installieren.
