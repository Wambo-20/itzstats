# itzStats

Deine 3D-Druckstatistik. Lokal. Rund um die Uhr.

itzStats erfasst Druckzeit, Druckverlauf sowie den verfügbaren geschätzten Materialverbrauch deiner Bambu Lab Drucker. Medaillen und Druckserien machen aus den Zahlen eine persönliche Sammlung. Die App läuft auf Home Assistant OS auch bei ausgeschaltetem PC.

**Beta:** keine offizielle Bambu Lab oder Home Assistant App.

## Getestete Drucker

Nach bisherigen Praxistests funktioniert itzStats mit folgenden Bambu Lab Modellen:

- A1
- X1 Carbon (X1C)
- X2D
- H3C
- P3C

Weitere Modelle sind noch nicht bestätigt. Die verfügbaren Verbrauchsdaten können je nach Modell, Firmware und Speichereinstellungen variieren.

## PrusaLink (Home Assistant Beta)

Ab 0.5.0-ha-beta1: Prusa XL und CORE ONE experimentell in derselben Home-Assistant-App. Lokale IP und PrusaLink-API-Schlüssel eingeben, keine Cloud-Anmeldung. Reale Hardwaretests stehen noch aus; beim ersten Test normalen Text-G-Code verwenden. BGCODE wird noch nicht ausgewertet. Windows im Servermodus übernimmt dieselben Statistikdaten. Die lokale Windows- und NAS-Erfassung ist weiterhin Bambu-spezifisch.

## Downloads

### Windows (64 Bit)

**[itzStats 0.4.1 Beta für Windows herunterladen](downloads/itzStats-0.4.1-Windows-x64.zip?raw=true)**

Neu: automatische Versionsprüfung beim Start und manuell in den Einstellungen. Der Download bleibt manuell. Es werden dafür keine Druckerdaten übertragen.

[Vorherige Version 0.4.0](downloads/itzStats-0.4.0-Windows-x64.zip?raw=true)

ZIP vollständig entpacken und `itzStats.exe` starten. Ein Installer ist nicht erforderlich. Die Datenquelle kann entweder der PC selbst oder eine laufende itzStats-App auf Home Assistant bzw. NAS sein. Eine bereits laufende ältere itzStats-App zuerst vollständig beenden. Bestehende Datenbanken nicht löschen.

Windows benötigt Microsoft Edge WebView2 Runtime. Diese Beta ist nicht digital signiert; bei einer Sicherheitswarnung Quelle und Prüfsumme prüfen, Schutzfunktionen nicht deaktivieren. Hinweise zur Einrichtung liegen im ZIP.

[SHA256-Prüfsumme](downloads/SHA256.txt)

### NAS (Docker, Linux amd64)

[Installation und Updates über GitHub Container Registry](nas/README.md). Das Image `ghcr.io/wambo-20/itzstats-nas:beta` ist veröffentlicht. Beim Wechsel bestehende Datenvolumes und das individuelle Passwort beibehalten. Weitere Updates über Image-Download und erneute Bereitstellung. Linux amd64.

[Lokale Hub-API für eigene Anzeige-Clients](API.md).

## Home Assistant OS installieren

Home Assistant OS: **Einstellungen → Apps → App installieren → Menü (⋮) → Repositories**. Füge dort `https://github.com/Wambo-20/itzStats` hinzu und installiere **itzStats**. Seitenleiste aktivieren und App starten.

Unterstützt: aarch64 (z. B. Green) und amd64. Die App wird aus einem vorgebauten Programm ohne externen Basisimage-Download lokal als Container erstellt. Keine Cloud, kein Konto. Die Drucker müssen im lokalen Netz erreichbar sein.

Bestehende lokale itzStats-Installationen: **Nicht deinstallieren!** Die Repository-Installation hat einen eigenen Datenbereich. Für den Umzug von der alten lokalen 0.3.9-Version gibt es das [lokale Umzugsupdate](downloads/itzStats-0.4.0-HomeAssistant-Umzugsupdate.zip?raw=true). Nur auf die bisherige lokale App anwenden und die Dokumentation zum Datenumzug beachten.

## Umzug von Windows zu Home Assistant

**[Windows-Transfer-Helfer herunterladen](downloads/itzStats-Windows-Transfer.zip?raw=true)**

Die bisherige Windows-App vollständig beenden, ZIP entpacken und den Helfer als denselben Windows-Benutzer starten. Die erzeugte verschlüsselte Transferdatei und den separaten Schlüssel in der Home-Assistant-App unter Einstellungen → Daten übernehmen prüfen und importieren. Die Windows-Datenbank bleibt unverändert. Danach die Windows-App im Servermodus verwenden, um eine doppelte Erfassung zu vermeiden. Transferdatei und Schlüssel nicht veröffentlichen.

## FAQ

### Warum fehlen die Filamentdaten, obwohl der Druck als fertig angezeigt wird?

Druckstatus und Druckzeit werden unabhängig von den Materialdaten erfasst. Für die Schätzung des Filamentverbrauchs benötigt itzStats zusätzlich die passende geslicte Druckdatei (3MF/G-Code) mit Verbrauchsdaten. Ein Strich bedeutet daher nicht automatisch null Verbrauch.

Aktiviere am Bambu Lab Drucker in den Druckoptionen **„Speichern gesendeter Dateien auf externem Speicher“** bzw. die entsprechende Speicheroption für dein Modell. Falls der Drucker dafür eine SD-Karte oder einen USB-Stick benötigt, muss dieser vorhanden und einsatzbereit sein. Je nach Modell und Firmware unterscheidet sich die Verfügbarkeit des Druckerspeichers.

### Kann ich Verbrauchsdaten nachträglich ergänzen?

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

Die installierbaren itzStats-Programme werden hier als Beta zur Nutzung bereitgestellt. Dieses Repository veröffentlicht vorerst nicht den eigenen Quellcode. Drittanbieter-Lizenzen und Quellen: [LICENSES.txt](itzstats/LICENSES.txt), [THIRD-PARTY.md](itzstats/THIRD-PARTY.md).

Feedback und Fehler bitte als GitHub Issue melden.
