# itzStats Hub 0.1.0 Beta 1

Erste eigenständige Testversion auf Basis von itzStats 0.6.10. Der Hub erfasst deine Drucke rund um die Uhr im Heimnetz, unabhängig von Windows und Home Assistant.

**Status:** ARMv6-Testbuild für den Raspberry Pi Zero W 1.1. Dasselbe 32-Bit-Image ist auch für den Zero 2 W vorgesehen. Ein echter Hardwaretest und Langzeittest stehen noch aus.

## Was du brauchst

- Raspberry Pi Zero W oder Zero 2 W mit Netzteil.
- MicroSD-Karte, idealerweise 16 GB oder größer und für Dauerbetrieb geeignet.
- WLAN mit 2,4 GHz, PC mit Kartenleser sowie [Raspberry Pi Imager 2.x](https://www.raspberrypi.com/software/).

## Das Image installieren (Windows)

1. Das GitHub-Actions-Artefakt **itzStats-Hub-Pi-Image** herunterladen und vollständig entpacken. Es enthält das komprimierte Image, die Imager-Manifestvorlage sowie den Installationshelfer. Imager 2.x installieren.
2. `itzStats-Hub-Installieren.cmd` doppelklicken. Der Helfer erstellt eine **lokale** Imager-Manifestdatei, die dem Imager die korrekte WLAN-Anpassungsmethode mitteilt. Er flasht selbst nichts und startet keine Downloads. Falls Imager nicht automatisch startet, die dabei erzeugte Datei `itzStats-Hub.rpi-imager-manifest` mit Raspberry Pi Imager 2.x öffnen.
3. Deinen Pi auswählen, dann **itzStats Hub 0.1.0 Beta (32 Bit)**. Imager soll die OS-Anpassung anbieten. Hostname `itzstats` (bei mehreren Hubs einen anderen eindeutigen Namen), Benutzername und eigenes Linux-Passwort, Zeitzone und WLAN inklusive WLAN-Land einstellen. SSH muss für den Betrieb nicht aktiviert sein. Die Zugangsdaten bleiben im Imager bzw. auf deiner SD-Karte, nicht bei itzStats.
4. Die richtige microSD-Karte auswählen. **Sie wird beim Flashen vollständig gelöscht.** Nicht die Windows-Systemplatte auswählen. Imager schreiben und verifizieren lassen.
5. Die Karte gegebenenfalls aus- und wieder einstecken. Im Windows-Explorer erscheint **bootfs**. `Hub-Passwort.html` aus dem entpackten GitHub-Ordner öffnen, das zufällig erzeugte Hub-Passwort sicher aufbewahren und die Passwortdatei herunterladen. **itzstats-password.txt auf bootfs kopieren** (nicht in einen Unterordner). Das Hub-Passwort ist unabhängig vom WLAN- und Linux-Passwort.
6. Karte sicher auswerfen, in den Pi stecken und Strom anschließen. Der erste Start kann auf dem älteren Zero einige Minuten dauern.
7. Am PC oder Handy im selben WLAN die Adresse **https://itzstats.local:8765** öffnen. Falls .local nicht funktioniert, die IP des Pi im Router nachschauen und `https://<IP>:8765` verwenden. Auf der Anmeldeseite: Benutzername **itzstats**. Passwort: dein zuvor gewähltes Hub-Passwort.

Der Hub verwendet ein eigenes, beim ersten Start generiertes TLS-Zertifikat. Der Browser kennt es zunächst nicht. Verwende nur dein vertrauenswürdiges Heimnetz. Prüfe den Fingerabdruck des Zertifikats über den Pi (lokale Konsole oder bereits sicher eingerichtetes SSH, `sudo journalctl -u itzstats-hub -b | grep 'Zertifikat SHA256'`) vor dem Akzeptieren einer Zertifikatsausnahme. Keine Ports ins Internet weiterleiten. Die Windows-Verbindung prüft den Zertifikat-Fingerabdruck aus dem Verbindungsschlüssel automatisch. Die Passwortdatei wird nach der Einrichtung auf der Karte gelöscht; lösche auch die unverschlüsselte Kopie auf dem PC.

Wenn Imager keine OS-Anpassung anbietet, **nicht flashen**, sondern Imager aktualisieren und die Manifestdatei verwenden (nicht manuell "Eigenes Image" auswählen). Alternativ die native Installation unten verwenden.

## Drucker und Windows verbinden

1. Im Hub auf **Drucker +** klicken. Bambu Lab, PrusaLink oder Creality wählen und Drucker-IP sowie entsprechenden lokalen Zugangscode eingeben (Creality braucht keinen Code). Die Einrichtung entspricht der NAS-Oberfläche.
2. Einstellungen > **Windows verbinden**. Verbindungsschlüssel kopieren (geheim halten).
3. In der bereits installierten Windows-App die Datenquelle **Home Assistant / NAS** auswählen. Private IPv4 des Pi und den Verbindungsschlüssel eingeben.

Der Pi erfasst die Daten; Windows zeigt sie an. In dieser ersten Beta werden Änderungen über die Hub-Weboberfläche vorgenommen. Die bestehende Windows-App unterstützt zunächst nur Lesen über die NAS-Schnittstelle. Automatische Erkennung und remote Schreibzugriff sind noch nicht Bestandteil dieser Beta. Bestehende Windows- oder HA-Daten werden nicht automatisch importiert. Parallele Aufzeichnung derselben Drucker auf zwei Servern vermeiden.

## Alternative für bereits installiertes Raspberry Pi OS

Das Artefakt **itzStats-Hub-Native** enthält die nativen ARMv6- und ARM64-Builds. Auf einem Raspberry Pi mit Raspberry Pi OS Lite Bookworm oder Trixie (32 bzw. 64 Bit) vollständig entpacken und im Ordner `sudo bash install.sh` ausführen. Beim ersten Mal das Hub-Passwort interaktiv festlegen. Das Skript wählt die richtige Architektur, prüft die Prüfsummen, installiert die systemd-Dienste und richtet den Autostart ein. Vor einem Update Datensicherung erstellen.

## Speicher & Diagnose

- Daten: `/var/lib/itzstats` (inklusive Datenbank, Zugangsschlüssel und täglicher Sicherungen). Nicht löschen oder beim Reflashen überschreiben. Eine Sicherung auf einem anderen Gerät ist zusätzlich sinnvoll.
- Dienst: `sudo systemctl status itzstats-hub --no-pager`
- Protokoll: `sudo journalctl -u itzstats-hub -b --no-pager`
- Erstinstallationsdienst: `sudo journalctl -u itzstats-hub-init -b --no-pager`
- Auf dem Zero W zunächst mit einem Drucker beginnen, anschließend mehrere parallele Drucke und große 3MF/BGCODE-Dateien testen. Die Go-Speichergrenze von 240 MiB ist ein weiches Ziel, keine Garantie gegen Speichermangel.
- Ohne `itzstats-password.txt` startet der Hub absichtlich nicht. Pi sauber herunterfahren und Datei auf bootfs ergänzen, dann neu booten.
- Bei Zeitabweichungen die Uhrzeit/Zeitzone und Netzwerksynchronisation des Pi prüfen.

Automatische Hub-Updates, Migration und direkter Schreibzugriff aus der Windows-App sind für die nächste Ausbaustufe vorgesehen. Die erste Beta soll den unabhängigen Recorder und die vorhandene Weboberfläche im Praxisbetrieb absichern.

## Quellen und Lizenz

itzStats ist GPLv3. Der vollständige Quellcode und der Image-Build befinden sich im GitHub-Repository, Verzeichnis `hub/` und `source/` (Core und NAS-Variante). Das Systemimage basiert auf einem unveränderten offiziellen Raspberry Pi OS Lite mit hinzugefügtem itzStats-Dienst. Die genaue Basis inklusive SHA256 und Download-URL steht in `base-image.json`; Hinweise zu OS-Quellen: https://www.raspberrypi.com/software/operating-systems/ und https://www.raspberrypi.com/licensing/ . Die OS-Paketlizenzen befinden sich in `/usr/share/doc` auf dem Pi. itzStats-Lizenzen: `/usr/local/share/doc/itzstats-hub`.

## Aktualisierung von Hub 0.1.0

Das native Updatepaket aus dem offiziellen GitHub-Release herunterladen und
zuerst dessen SHA256-Prüfsumme mit der veröffentlichten Prüfsummendatei abgleichen.
ZIP vollständig entpacken. Auf dem Hub das Verzeichnis öffnen, laufende Drucke
abschließen, eine Datensicherung anlegen und `sudo bash update.sh` ausführen.
Die SD-Karte bleibt unverändert. Das Skript ersetzt ausschließlich die
Programmdatei und stellt die bisherige Datei bei erkanntem Startfehler wieder her.
Die Datenbank, Zugangsdaten, Kopplung und TLS-Identität werden nicht absichtlich
verändert. Neue Versionen können unter Einstellungen → Nach Updates suchen
geprüft werden. Diese Aktualisierung ist eine Beta und wurde noch nicht auf
echter Zero-W-Hardware validiert.

## Änderungen in 0.1.2

Die Medaillen-Reiter haben keinen rechteckigen Außenschatten mehr. Technische Prüfhinweise in Freischaltbeschreibungen wurden entfernt; Freischaltlogik und bereits erreichte Pins bleiben unverändert.
