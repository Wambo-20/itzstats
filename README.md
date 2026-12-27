# itzStats

Deine 3D-Druckstatistik. Lokal. Rund um die Uhr.

itzStats erfasst Druckzeit, Druckverlauf sowie den verfügbaren geschätzten Materialverbrauch deiner Bambu Lab Drucker. Medaillen und Druckserien machen aus den Zahlen eine persönliche Sammlung. Die App läuft auf Home Assistant OS auch bei ausgeschaltetem PC.

**Beta:** keine offizielle Bambu Lab oder Home Assistant App.

## Open Source

itzStats ist ein Communityprojekt unter der [GNU GPLv3](LICENSE). Der bereinigte [Quellcode mit Build-Anleitung](source/README.md) für Windows, Home Assistant und NAS ist öffentlich. [Mitmachen](CONTRIBUTING.md) · [Datenschutz](PRIVACY.md) · [Code signing policy (in Vorbereitung)](CODE_SIGNING.md) · [Sicherheit](SECURITY.md).

Die Beta-Downloads sind noch nicht digital signiert. Neue Builds aus den öffentlichen Quellen werden automatisiert geprüft. Die Vorbereitung für eine öffentliche Windows-Signatur läuft; derzeit besteht keine SignPath-Freigabe.

## Neu in 0.6.0

- Light/Dark Mode, einklappbare Navigation, Medaillenvitrine und transparente Pins.
- Elf geheime Lebenswerk-Medaillen mit 44 frechen Story-Sprüchen. Bedingungen werden erst nach dem Erreichen angezeigt.
- Jahresrückblick, tägliche lokale Datenbanksicherungen (sieben Stände), verbesserte Buddy-Meldungen und Wartungsübersicht (Beta, Praxistests ausstehend).
- Windows-Client im Servermodus liest dieselben Statistiken; Wartung wird auf dem Server verwaltet.

## Getestete Drucker

Nach bisherigen Praxistests funktioniert itzStats mit folgenden Bambu Lab Modellen:

- A1
- X1 Carbon (X1C)
- X2D
- H3C
- P3C

Weitere Modelle sind noch nicht bestätigt. Die verfügbaren Verbrauchsdaten können je nach Modell, Firmware und Speichereinstellungen variieren.

## PrusaLink (Home Assistant / Windows Beta)

Ab 0.5.0-ha-beta1: Prusa XL und CORE ONE experimentell in derselben Home-Assistant-App. Lokale IP und PrusaLink-API-Schlüssel eingeben, keine Cloud-Anmeldung. Ab 0.5.4 werden normaler Text-G-Code und binärer G-Code (.bgcode) ausgewertet. itzStats liest die Prusa-Metadaten für Grammmengen, Filamentlänge, Materialtyp und Farben, ohne die Werkzeugbewegungen zu dekomprimieren. Unterstützt sind unkomprimierte, Deflate- und Heatshrink-Metadaten. Reale Hardwaretests mit XL und CORE ONE stehen noch aus. Windows im Servermodus übernimmt dieselben Statistikdaten. Ab Windows 0.5.0 auch in der lokalen Windows-Erfassung. Die NAS-Erfassung ist weiterhin Bambu-spezifisch.

## Moonraker (Home Assistant / Windows Beta)

Moonraker / Klipper (Beta): Snapmaker U1 und andere Drucker mit erreichbarer Moonraker-API und aktivierter Druckhistorie. Drucker → Manuell hinzufügen → Moonraker / Klipper, Name, IPv4, Port (normalerweise 7125) und optional API-Schlüssel. Die App liest die Historie lokal ab Einrichtung; aufgezeichnete Drucke können nach einem Neustart nachgeladen werden. Bereits abgeschlossene ältere Drucke werden nicht importiert. Länge laut Moonraker (ggf. Slicer-Plandaten), Gewicht laut Slicer, soweit vorhanden. Mehrfarbwerte werden als Gesamtsumme angezeigt, keine erfundene Einzelspulenzuordnung. Hardwaretests stehen noch aus; je nach Firmware und Modell können Port, Authentifizierung und Funktionen abweichen. HTTP nur im privaten Netz, kein Portforwarding.

## Medaillen teilen (ab 0.5.2)

Unter Einstellungen → Benutzername für Storys einen Namen speichern. Eine freigeschaltete Medaille öffnen und „Story teilen“ auswählen. Die Vorschau zeigt einen von vier zufälligen Sprüchen; „Anderen Spruch anzeigen“ wechselt die Variante. Als PNG im Format 1080 × 1920 speichern. Die Bilder enthalten keine Druckernamen oder Zugangsdaten und werden nicht automatisch veröffentlicht.

## Downloads

### Windows (64 Bit)

**[itzStats 0.6.8 Beta für Windows herunterladen](downloads/itzStats-0.6.8-Windows-x64.zip?raw=true)**

Neu: automatische Versionsprüfung beim Start und alle zwölf Stunden im Hintergrund (auch im Infobereich). Manuelle Prüfung unter Einstellungen → Nach Updates suchen. Ab Windows 0.5.1 können künftige Updates direkt in der App heruntergeladen und nach SHA256-Prüfung installiert werden. Die 0.5.1 muss einmalig manuell installiert werden. Neuinstallationen starten standardmäßig mit Windows; vorhandene Autostart-Einstellungen bleiben unverändert. Es werden dafür keine Druckerdaten übertragen.

[Version 0.5.0](downloads/itzStats-0.5.0-Windows-x64.zip?raw=true) · [Version 0.5.1](downloads/itzStats-0.5.1-Windows-x64.zip?raw=true) · [Version 0.5.2](downloads/itzStats-0.5.2-Windows-x64.zip?raw=true) · [Version 0.5.3](downloads/itzStats-0.5.3-Windows-x64.zip?raw=true) · [Version 0.5.4](downloads/itzStats-0.5.4-Windows-x64.zip?raw=true) · [Version 0.6.0](downloads/itzStats-0.6.0-Windows-x64.zip?raw=true) · [Version 0.6.1](downloads/itzStats-0.6.1-Windows-x64.zip?raw=true) · [Version 0.6.2](downloads/itzStats-0.6.2-Windows-x64.zip?raw=true) · [Version 0.6.3](downloads/itzStats-0.6.3-Windows-x64.zip?raw=true) · [Version 0.6.4](downloads/itzStats-0.6.4-Windows-x64.zip?raw=true) · [Version 0.6.5](downloads/itzStats-0.6.5-Windows-x64.zip?raw=true) · [Version 0.6.6](downloads/itzStats-0.6.6-Windows-x64.zip?raw=true) · [Version 0.6.7](downloads/itzStats-0.6.7-Windows-x64.zip?raw=true) · [Vorherige Version 0.4.1](downloads/itzStats-0.4.1-Windows-x64.zip?raw=true) · [0.4.0](downloads/itzStats-0.4.0-Windows-x64.zip?raw=true)

ZIP vollständig entpacken und `itzStats.exe` starten. Ein Installer ist nicht erforderlich. Die Datenquelle kann entweder der PC selbst oder eine laufende itzStats-App auf Home Assistant bzw. NAS sein. Eine bereits laufende ältere itzStats-App zuerst vollständig beenden. Bestehende Datenbanken nicht löschen.

Windows benötigt Microsoft Edge WebView2 Runtime. Diese Beta ist nicht digital signiert; bei einer Sicherheitswarnung Quelle und Prüfsumme prüfen, Schutzfunktionen nicht deaktivieren. Hinweise zur Einrichtung liegen im ZIP.

[SHA256-Prüfsumme](downloads/SHA256.txt)

### NAS (Docker, Linux amd64)

[Installation und Updates über GitHub Container Registry](nas/README.md). Das Image `ghcr.io/wambo-20/itzstats-nas:beta` ist veröffentlicht. Beim Wechsel bestehende Datenvolumes und das individuelle Passwort beibehalten. Weitere Updates über Image-Download und erneute Bereitstellung. Linux amd64.

[Lokale Hub-API für eigene Anzeige-Clients](API.md).

## Home Assistant OS installieren

[![itzStats zu Home Assistant hinzufügen](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FWambo-20%2Fitzstats)

Klicke auf den Button, um das itzStats-Repository direkt in deiner Home-Assistant-Instanz hinzuzufügen. Anschließend kannst du itzStats im App-Shop installieren.

Alternativ manuell:

Home Assistant OS: **Einstellungen → Apps → App installieren → Menü (⋮) → Repositories**. Füge dort `https://github.com/Wambo-20/itzStats` hinzu und installiere **itzStats**. Seitenleiste aktivieren und App starten.

Unterstützt: aarch64 (z. B. Green) und amd64. Die App wird aus einem vorgebauten Programm ohne externen Basisimage-Download lokal als Container erstellt. Keine Cloud, kein Konto. Die Drucker müssen im lokalen Netz erreichbar sein.

Bestehende lokale itzStats-Installationen: **Nicht deinstallieren!** Die Repository-Installation hat einen eigenen Datenbereich. Für den Umzug von der alten lokalen 0.3.9-Version gibt es das [lokale Umzugsupdate](downloads/itzStats-0.4.0-HomeAssistant-Umzugsupdate.zip?raw=true). Nur auf die bisherige lokale App anwenden und die Dokumentation zum Datenumzug beachten.

## Umzug von Windows zu Home Assistant

Der bisherige Transfer-Helfer ist für Bambu-Drucker gedacht. Moonraker- und Prusa-Drucker zunächst direkt auf der gewünschten Datenquelle einrichten.

**[Windows-Transfer-Helfer herunterladen](downloads/itzStats-Windows-Transfer.zip?raw=true)**

Die bisherige Windows-App vollständig beenden, ZIP entpacken und den Helfer als denselben Windows-Benutzer starten. Die erzeugte verschlüsselte Transferdatei und den separaten Schlüssel in der Home-Assistant-App unter Einstellungen → Daten übernehmen prüfen und importieren. Die Windows-Datenbank bleibt unverändert. Danach die Windows-App im Servermodus verwenden, um eine doppelte Erfassung zu vermeiden. Transferdatei und Schlüssel nicht veröffentlichen.

## FAQ

### Warum fehlen die Filamentdaten, obwohl der Druck als fertig angezeigt wird?

Druckstatus und Druckzeit werden unabhängig von den Materialdaten erfasst. Für die Schätzung des Filamentverbrauchs benötigt itzStats zusätzlich die passende geslicte Druckdatei (3MF/G-Code) mit Verbrauchsdaten. Ein Strich bedeutet daher nicht automatisch null Verbrauch.

Aktiviere am Bambu Lab Drucker in den Druckoptionen **„Speichern gesendeter Dateien auf externem Speicher“** bzw. die entsprechende Speicheroption für dein Modell. Falls der Drucker dafür eine SD-Karte oder einen USB-Stick benötigt, muss dieser vorhanden und einsatzbereit sein. Je nach Modell und Firmware unterscheidet sich die Verfügbarkeit des Druckerspeichers.

### Kann ich Bambu-Verbrauchsdaten nachträglich ergänzen?

Ja, sofern der Druckauftrag bereits erfasst wurde und seine ursprüngliche geslicte Druckdatei noch vorliegt. Das Nachladen wurde auch praktisch am X2D erfolgreich getestet.

1. Aktiviere die Speicheroption am Drucker, falls sie bisher ausgeschaltet war.
2. Sende **dieselbe geslicte Druckdatei mit derselben Druckplatte** aus Bambu Studio erneut an denselben Drucker, ohne einen neuen Druck zu starten. Verwende die Funktion zum Senden bzw. Speichern der Datei.
3. Öffne in itzStats die Statistik und den **Druckverlauf**. Wähle bei Bedarf **„Nur Drucke ohne Verbrauchsdaten“**.
4. Klappe den betroffenen abgeschlossenen Auftrag auf und klicke auf **„Datei erneut prüfen“**.
5. Wenn die passende Datei erkannt wird, ergänzt itzStats die vorhandenen Auftragsdaten. Es wird kein zusätzlicher Druckauftrag angelegt.

**Windows im Servermodus:** Die Dateiprüfung muss in der itzStats-Oberfläche auf Home Assistant oder dem NAS erfolgen. Die Windows-App übernimmt anschließend die aktualisierte Statistik automatisch.

Verwende keine neu geslicte oder veränderte Datei als Ersatz für den ursprünglichen Auftrag. Die Zuordnung kann scheitern, wenn die Datei nicht eindeutig erkannt wird oder die Verbrauchsdaten fehlen. Nicht nachweisbare Werte werden nicht einfach als tatsächlicher Verbrauch eingetragen.

### Warum steht in der kleinen Übersicht ein Strich?

Die kompakte Windows-Übersicht zeigt den geschätzten Verbrauch des aktuellen Tages. Gezählt werden abgeschlossene Drucke mit verfügbaren Materialdaten; laufende und abgebrochene Drucke zählen nicht zum Verbrauch. Unter **Statistik öffnen → Gesamt** findest du die bisher erfassten Werte. Die Filter ordnen Drucke derzeit nach ihrem Startdatum ein.

Die angezeigten Materialwerte stammen aus den Druckplandaten und sind keine direkte Messung am Extruder.

## Datenschutz

Druckhistorie und Druckerzugänge bleiben lokal. Optionaler verschlüsselter Nur-Lesezugang für die Windows-App im Heimnetz. Port 8766 niemals ins Internet weiterleiten. Zugangscodes, Verbindungsschlüssel, Transferdateien und Drucker-IP-Adressen nicht in Issues veröffentlichen.

## Lizenz

itzStats und der öffentlich bereitgestellte eigene Quellcode stehen unter der [GNU GPLv3](LICENSE). Drittanbieter-Lizenzen und Quellen: [LICENSES.txt](itzstats/LICENSES.txt), [THIRD-PARTY.md](itzstats/THIRD-PARTY.md).

Feedback und Fehler bitte als GitHub Issue melden.

