# itzStats

<img src="source/branding/itzStats.png" alt="itzStats Logo" width="100">

Deine 3D-Druckstatistik. Lokal. Rund um die Uhr.

itzStats erfasst lokal deine Druckzeit, Druckaufträge, Erfolgsquote und den verfügbaren geschätzten Filamentverbrauch. Druckserien, Medaillen und Jahreskollektionen machen aus den Zahlen eine persönliche Sammlung. Windows, macOS und Linux können selbst aufzeichnen oder die Daten einer dauerhaft laufenden Home-Assistant- bzw. NAS-Installation oder eines eigenständigen Raspberry-Pi- oder Android-Hubs anzeigen. Ein altes Android-Handy kann die Drucke auch bei ausgeschaltetem PC im Heimnetz erfassen.

**Aktuelle Beta: 0.9.8** · [Windows herunterladen](#windows-64-bit) · [macOS herunterladen](#macos-beta) · [Linux herunterladen](#linux-beta) · [Home Assistant installieren](#home-assistant-os-installieren) · [NAS / Docker](#nas-docker-linux-amd64) · [Android Hub](#android-hub-beta) · [Creality](#creality-beta) · [Raspberry Pi Hub](#raspberry-pi-hub) · **[Drucker verbinden](docs/DRUCKER-VERBINDEN.md)** · [Alle Versionsänderungen](CHANGELOG.md)

**Unabhängiges Projekt von itzdruckt:** itzStats ist keine offizielle App der Druckerhersteller oder Plattformen und steht in keiner Verbindung zu ihnen. Bambu Lab, MakerWorld, Prusa, Creality, Anycubic, Snapmaker, Klipper, Moonraker, Home Assistant, Raspberry Pi, Android und andere genannte Namen gehören ihren jeweiligen Inhabern und stehen hier nur, um zu beschreiben, womit itzStats zusammenarbeitet.

**Gut zu wissen:** itzStats zählt und zeigt an. Es überwacht keine Drucker und ersetzt weder deine Aufsicht noch einen Rauchmelder. Verbrauch und Zeiten sind Schätzungen und können unvollständig sein.

## Linux (Beta)

**[Linux amd64 (.deb)](https://github.com/Wambo-20/itzstats/releases/download/linux-v0.9.8-beta.1/itzStats-0.9.8-Linux-amd64.deb)** · **[Linux arm64 (.deb)](https://github.com/Wambo-20/itzstats/releases/download/linux-v0.9.8-beta.1/itzStats-0.9.8-Linux-arm64.deb)** · [SHA256-Prüfsummen](https://github.com/Wambo-20/itzstats/releases/download/linux-v0.9.8-beta.1/SHA256-Linux.txt) · [Installationsanleitung](source/linux/INSTALLATION.md)

Eigenständige Desktop-App für Debian, Ubuntu und Linux Mint (64 Bit) mit lokalem Tracker, Hub-Verbindung, Medaillen und Buddy. Native Desktop-Benachrichtigungen bei minimiertem Fenster, keine separate animierte Desktop-Figur. Installation über die Paketverwaltung, Start aus dem Anwendungsmenü. Die App muss für lokale Erfassung geöffnet bleiben; Schließen beendet den Tracker. Mit NAS, Home Assistant oder Hub läuft der Tracker unabhängig vom Desktop weiter. Updateprüfung in der App mit SHA256-geprüftem DEB-Download, Installation über die Paketverwaltung; noch nicht auf echten Linux-Desktops und Druckern abschließend getestet.

## macOS (Beta)

**[Apple Silicon (M-Serie)](https://github.com/Wambo-20/itzstats/releases/download/macos-v0.9.8-beta.1/itzStats-0.9.8-macOS-AppleSilicon.dmg)** · **[Intel-Mac](https://github.com/Wambo-20/itzstats/releases/download/macos-v0.9.8-beta.1/itzStats-0.9.8-macOS-Intel.dmg)** · [SHA256-Prüfsummen](https://github.com/Wambo-20/itzstats/releases/download/macos-v0.9.8-beta.1/SHA256-macOS.txt)

Datenquelle auswählen: dieser Mac, Android Hub per QR, Raspberry Pi Hub, Home Assistant oder NAS. Lokal erfasst die App nur bei laufendem, wachem Mac. Der Hub arbeitet unabhängig davon.

Die App übernimmt die Statistiklogik, Druckserien, Medaillen, Monatsherausforderungen, CSV und Backup der aktuellen Version. Der Buddy steht in der App zur Verfügung; Updateprüfung und SHA256-geprüfter Download sind integriert; Installation über das Betriebssystem. Die separate Desktop-Buddy-Einblendung und Autostart-Einrichtung fehlen zunächst. Kein Cloudkonto nötig.

### Installation auf dem Mac

1. Lade die passende Datei oben herunter. Im Apple-Menü unter **Über diesen Mac** siehst du, ob dein Mac einen Apple Chip oder einen Intel Prozessor hat.
2. Öffne die Datei per Doppelklick und zieh das itzStats-Symbol im Fenster auf den Ordner **Programme**. Hast du schon eine ältere Version, beende sie vorher und wähle **Ersetzen**. Bis Version 0.7.1 ist es ein ZIP: entpacken und **itzStats.app** im Finder in **Programme** ziehen.
3. Starte itzStats aus **Programme**. Falls macOS eine Sicherheitsmeldung zeigt, schließe sie und prüfe unter **Systemeinstellungen → Datenschutz & Sicherheit**, ob **Dennoch öffnen** für itzStats angeboten wird.

### Wenn macOS „itzStats ist beschädigt“ meldet

Die Beta ist nicht von Apple notarisiert. Bei einem früheren ZIP war außerdem die Signatur des Electron-Pakets fehlerhaft. Verwende den folgenden Weg nur für den Download aus dem [offiziellen itzStats-Release](https://github.com/Wambo-20/itzstats/releases/tag/macos-v0.9.8-beta.1). Vergleiche vorher die SHA256-Prüfsumme der Datei mit der Datei `SHA256-macOS.txt` im Release. Tippe dazu `shasum -a 256` mit einem Leerzeichen dahinter ins Terminal, zieh die Datei ins Fenster und drücke Enter.

Wenn die Prüfsumme stimmt und die App in **Programme** liegt, kopiere den ganzen Block ins Terminal. Er signiert die App und ihre Komponenten lokal neu, prüft die Signatur und entfernt erst danach die Download-Quarantäne für diese Kopie. Er benötigt kein `sudo`.

```bash
(
  set -e
  app="/Applications/itzStats.app"
  if [ ! -d "$app" ]; then
    echo "Bitte itzStats.app zuerst in den Ordner Programme ziehen."
    exit 1
  fi

  for helper in "Electron Helper.app" "Electron Helper (Plugin).app" \
    "Electron Helper (Renderer).app" "Electron Helper (GPU).app"; do
    codesign --force --sign - --preserve-metadata=entitlements \
      "$app/Contents/Frameworks/$helper"
  done

  for framework in "Electron Framework" ReactiveObjC Mantle Squirrel; do
    codesign --force --sign - --preserve-metadata=entitlements \
      "$app/Contents/Frameworks/$framework.framework/Versions/Current"
  done

  codesign --force --sign - --preserve-metadata=entitlements "$app"
  codesign --verify --deep --strict --verbose=2 "$app"
  if xattr -p com.apple.quarantine "$app" >/dev/null 2>&1; then
    xattr -dr com.apple.quarantine "$app"
  fi
  open "$app"
)
```

Bricht der Block mit einem Fehler ab, teile die letzten Zeilen im [itzStats-Repository](https://github.com/Wambo-20/itzstats/issues). Wenn itzStats startet, kannst du die App künftig direkt aus **Programme** öffnen oder im Dock behalten. Nach einem Austausch der App kann die Freigabe für die neue Kopie erneut nötig sein.

Unter Einstellungen → Nach Updates suchen prüft itzStats die nächste veröffentlichte Version und lädt das passende, SHA256-geprüfte Paket. Die App nach laufenden Drucken beenden und die vorhandene App in Programme durch die neue ersetzen. Die lokale Statistik liegt separat im Benutzerordner.

**Browser und Safari-Web-App:** Bei erreichbarer Hub-Weboberfläche im Heimnetz kannst du Linux per Browser bzw. macOS ab Sonoma 14 per Safari („Ablage → Zum Dock hinzufügen“) nutzen. [Apple-Anleitung](https://support.apple.com/de-de/104996). Beim Android Hub geht das ab 0.9.0 nur zum Ansehen, siehe [Android Hub](#android-hub-beta).

## Raspberry Pi Hub

**itzStats Hub für den Raspberry Pi (Beta)**. Ein eigener kleiner Statistikserver ohne Home Assistant, ohne dauerhaft laufenden PC und ohne Cloudkonto. Zugriff im Heimnetz über die Weboberfläche am Handy oder PC sowie die Windows-App.

- **[Native Installation und Update (ZIP)](https://github.com/Wambo-20/itzstats/releases/download/hub-v0.9.8-beta.1/itzStats-Hub-0.9.8-Native.zip)** · [SHA256-Prüfsumme](https://github.com/Wambo-20/itzstats/releases/download/hub-v0.9.8-beta.1/SHA256.txt)
- **[Fertiges SD-Karten-Image (ZIP, ca. 700 MB)](https://github.com/Wambo-20/itzstats/releases/download/hub-v0.1.0-beta.1/itzStats-Hub-Pi-Image.zip)** für Raspberry Pi Zero W und vorgesehen für Zero 2 W.
- [Ausführliche Anleitung und Hinweise zur Sicherheit](hub/README.md)
- [Weitere Downloads und Versionshinweise](https://github.com/Wambo-20/itzstats/releases/tag/hub-v0.9.8-beta.1)

**Update ohne erneutes Flashen:** Erst laufende Drucke abschließen und Daten sichern. Das native ZIP herunterladen, die SHA256-Prüfsumme prüfen, entpacken und auf dem Pi aus dem entpackten Ordner `sudo bash update.sh` ausführen. Die Datenbank und Kopplung bleiben erhalten. Die Updateprüfung ist in den Hub-Einstellungen integriert. Das bestehende SD-Image 0.1.0 dient weiterhin zur Ersteinrichtung; anschließend auf die aktuelle Version aktualisieren. Die neue Beta wurde automatisiert, aber noch nicht auf echter Pi-Hardware getestet.

**Kurzinstallation (Windows):** ZIP entpacken, Raspberry Pi Imager 2.x installieren, `itzStats-Hub-Installieren.cmd` starten. Hub-Image auswählen, WLAN (2,4 GHz) und Benutzerkonto konfigurieren und die microSD-Karte schreiben. Achtung: Die Karte wird vollständig gelöscht. Anschließend `Hub-Passwort.html` öffnen und die erzeugte Passwortdatei direkt auf die bootfs-Partition kopieren. Pi starten, die private IPv4-Adresse im Router nachsehen und `https://<IP>:8765` öffnen. Benutzername: itzstats. Zertifikat vor dem Vertrauen gemäß Anleitung prüfen. Keine Internet-Portfreigaben einrichten. Drucker über die Oberfläche hinzufügen.

Der **Zero W 1.1** wurde bereits auf echter Hardware gestartet und die Druckersuche, Druckerverbindung sowie der iPhone-Zugriff getestet. Druckerfassung im Dauerbetrieb und mehrere parallele Drucke sind noch nicht abschließend erprobt. Zero 2 W verwendet dasselbe 32-Bit-Image; Hardwaretest steht aus. Der Hub kann direkt in der Windows-App als Datenquelle eingerichtet werden. Vorhandene Druckstatistiken werden nicht automatisch übernommen, lassen sich aber mit einem [Backup](#backup-und-umzug) umziehen.

**Eine Windows-App für alle Datenquellen:** Unter Einstellungen → Datenquelle zwischen diesem PC, Home Assistant, NAS / Docker und itzStats Hub wählen. Auf HA/NAS (ab 0.6.12) unter Einstellungen → Windows verbinden den Leseschlüssel oder separat einen Verwaltungsschlüssel erstellen. Port 8766 muss im privaten Netz erreichbar sein. Beim bestehenden Hub 0.1.0 weiterhin den Verbindungsschlüssel und optional das Hub-Passwort eingeben. Druckerverwaltung, Wartung, Testdruck-Kennzeichnung, Dateiprüfung und Erinnerungen sind mit Verwaltungsfreigabe direkt in Windows möglich. Ein Verwaltungszugang kann auf HA/NAS separat widerrufen oder erneuert werden. Keine automatische Datenmigration zwischen Quellen. Der Pi muss nicht neu geflasht werden.

## Open Source

itzStats steht unter der [GNU GPLv3](LICENSE) (GPL-3.0-only). Der [Quellcode mit Build-Anleitung](source/README.md) ist für alle Plattformen öffentlich. [Mitmachen](CONTRIBUTING.md) · [Datenschutz](PRIVACY.md) · [Code signing policy (in Vorbereitung)](CODE_SIGNING.md) · [Sicherheit](SECURITY.md) · [Impressum](https://app.itzstats.de/rechtstexte) · [Kontakt](https://app.itzstats.de/kontakt).

Du darfst itzStats selbst bauen und verändern, auch veränderte Fassungen zeichnen zu Hause alles auf. Nur der getrennte Dienst itzStats Online gehört nicht dazu: Sein Server ist nicht öffentlich, und er kann Programme ablehnen, die kein offizielles Paket sind.

Die Downloads für Windows, macOS und Linux tragen noch keine Herausgeber-Signatur. Die Android-App ist seit 0.7.0 mit einem dauerhaften Schlüssel signiert. Neue Builds aus den öffentlichen Quellen werden automatisiert geprüft. Die Vorbereitung für eine öffentliche Windows-Signatur läuft; derzeit besteht keine SignPath-Freigabe.

## Was kann itzStats?

- **Druckstatistik:** Verbrauch in Gramm und Metern, Druckzeit, Auftragsverlauf, Erfolgsquote, Material-, Profil- und Farbstatistik sowie Filter nach Drucker und Zeitraum.
- **Medaillen & Druckserien:** Jahreskollektionen mit eingelassener Jahreszahl, Monatsherausforderungen, Lebenswerk, Medaillenvitrine, Freischaltregeln und über 110 geheime Pins, gestaltet wie polierte Emaille. Die Story-Bilder im Format 1080 × 1920 lassen sich mit eigenem Benutzernamen und wechselnden Sprüchen teilen.
- **Jahresrückblick:** dein Druckjahr als Bilderfolge im Story-Format zum Ansehen und Speichern.
- **Buddy:** Dein leicht sarkastischer Begleiter auf der Startseite. Er bewegt sich, zeigt den Stand deiner Drucke und meldet Medaillen, Druckserie, Monatsherausforderungen und Wartung in einer Sprechblase, unter Windows auch auf dem Desktop. Unter Einstellungen → Buddy legst du fest, wo, wie lange und worüber er sich meldet; Sprüche und Bewegung sind abschaltbar.
- **Filamentspule:** zeigt den Filamentverbrauch auf der Startseite und dreht sich, solange ein Drucker arbeitet.
- **Wartung:** eigene Wartungsübersicht für alle eingerichteten Drucker oder einen einzelnen Drucker, Fortschritt, letzte Wartung, Wartungsverlauf und Erinnerungen. Jedes Bauteil hat seinen eigenen Abstand nach Zeit, Druckstunden oder Filament; für Bambu Lab und weitere Hersteller nach deren Angaben je Modell, sonst allgemeine Empfehlungen.
- **Testdrucke:** Fehler oder bewusst abgebrochene Aufträge für die persönliche Erfolgsquote kennzeichnen. Ursprünglicher Druckstatus und Druckzeit bleiben erhalten.
- **Plausibilitätsprüfung:** Dateizuordnung anhand von Prüfsummen bzw. eindeutigen Dateinamen, Druckplatte und Zeitvergleich. Auffällige Datensätze bleiben nachvollziehbar; bestätigte Doppelaufzeichnungen werden nicht gewertet.
- **Darstellung:** heller und dunkler Modus, einklappbare Navigation, transparente Pins und an die Bildschirmgröße angepasste Weboberfläche.
- **Datensicherung:** tägliche lokale Datenbanksicherungen (sieben Stände), eine passwortgeschützte Backup-Datei für Sicherung und Umzug auf allen Plattformen und verschlüsselter Lese- oder ausdrücklich freigegebener Verwaltungszugriff für den Windows-Client. Kein Cloudkonto nötig.
- **itzStats Online (optional):** Auf Wunsch lassen sich beendete Aufträge mit `app.itzstats.de` synchronisieren, mit eigener Freigabe auch laufende. Das ist ausgeschaltet, bis du es mit einem eigenen Schlüssel einschaltest: [So verbindest du es](#mit-itzstats-online-verbinden). Was dabei übertragen wird, steht unter [Datenschutz](PRIVACY.md).

## Neu in 0.9.9

- **Problem melden:** Das Formular sagt jetzt, wann wir dir antworten können: mit E-Mail-Adresse oder verbundenem Online-Konto.
- **Bambu Lab:** Ein Druck steht nicht mehr doppelt im Verlauf, wenn der Drucker am Anfang noch die 100 % des vorigen meldet.

## Neu in 0.9.8

- **Alle fehlenden prüfen:** Ein Knopf im Druckverlauf liest die Druckdateien aller Drucke ohne Verbrauch noch einmal, im Hintergrund und nur, wenn der Drucker frei ist. Gefundene Werte gehen auch an itzStats Online, wenn du es verbunden hast.

## Neu in 0.9.7

- **Filament schon während des Drucks:** Beim laufenden Druck siehst du das geplante Filament und ob die Druckdatei erkannt ist. Gezählt wird weiterhin erst nach dem Druckende.
- **Bambu Lab einrichten:** Beim Hinzufügen zeigt itzStats deutlich die zwei Punkte, ohne die kein Filament zählt: Speicher im Drucker und die Speicheroption.
- **Medaillen:** 30 neue geheime Medaillen warten darauf, entdeckt zu werden.

## Neu in 0.9.6

- **Zeitmessung:** Kurze Verbindungsaussetzer machen einen Druck nicht mehr unvollständig, bei allen Druckermarken. Ältere Drucke zählen nachträglich, wenn kaum Zeit fehlt.
- **Filamentverbrauch bei Bambu Lab:** Auch Druckdateien mit sehr langen Projektnamen werden gefunden.
- **Buddy und Medaillen:** Buddy erzählt an besonderen Tagen, was dahintersteckt, und es gibt neue geheime Medaillen zu entdecken.
- **Weniger Wiederholungen:** Eine Meldung erscheint nur noch in dem Fenster, in dem du gerade bist, und ist nach dem Wegklicken überall weg. Derselbe Buddy-Spruch kommt frühestens nach einer Woche wieder, und aus 140 Sprüchen sind 922 geworden.
- **itzStats Online:** „Jetzt synchronisieren“ dort stößt auch den Abgleich zu Hause an.
- **Update-Hinweis:** itzStats erinnert bis zu viermal am Tag an eine neue Version.

## Neu in 0.9.5

- **Hilfe:** Antworten auf häufige Fragen findest du jetzt unter Einstellungen → Hilfe.
- **Bambu Lab verbinden:** Klappt es nicht, steht jetzt dabei, woran es liegt und was du prüfen kannst.

## Neu in 0.9.4

- **Mit itzStats Online verbinden:** Die Anleitung in den Einstellungen erklärt jetzt jeden Schritt, und Fehlermeldungen sagen, was zu tun ist.

## Neu in 0.9.3

- **Teilen am PC und Mac:** „Story teilen“ und der Jahresrückblick funktionieren in den Apps für Windows, macOS und Linux wieder.
- **Fehlender Verbrauch bei Bambu Lab:** Findet itzStats die Druckdatei nicht, kannst du sie im Druckverlauf selbst auswählen.
- **Abgebrochene Drucke:** Bei Bambu Lab und Prusa zählt der geschätzte Verbrauch bis zum Abbruch jetzt in der Statistik mit, nicht bei Medaillen.

## Neu in 0.9.2

- **Alle Medaillen auf einen Blick:** Auf der Übersicht und über deiner Sammlung steht jetzt, wie viele Medaillen du insgesamt gesammelt hast.
- **Marathondruck im Lebenswerk:** Ab dem 15. Januar 2027 zählt ein Druck nur noch für die höchste Stufe, die er erreicht. Schon verdiente Medaillen bleiben.
- **itzStats Online (optional):** Offizielle Pakete weisen sich jetzt beim Server aus. So kann er veränderte Programme leichter erkennen.
- **Filamentverbrauch bei Bambu Lab:** Druckdateien mit Sonderzeichen im Namen werden zuverlässiger gefunden, vor allem bei Drucken vom Handy.

## Neu in 0.9.1

- **Medaillen der gemeinsamen Reise:** In itzStats Online verdiente Etappenmedaillen erscheinen auch in deiner Vitrine zu Hause.
- **Glanz, der sich bewegt:** Alle Medaillen haben neue Bilder ohne festen Lichtstreifen. Am PC folgt der Glanz der Maus.

## Neu in 0.9.0

- **Checkliste beim Drucker hinzufügen:** Schritt für Schritt bis zum Filamentverbrauch, für jede Marke. Was itzStats selbst erkennt, hakt es selbst ab.
- **Buddy:** 98 neue Sprüche, die zu Uhrzeit, Fortschritt, Material und Ergebnis passen, und kaum noch Wiederholungen.
- **NAS / Docker:** eigene Anmeldeseite, „Angemeldet bleiben“ und ein frei wählbarer Benutzername.
- **Android:** Bilder speichern und teilen. Auf Wunsch zeigt die App deine Statistik auch anderen Geräten im WLAN, nur zum Ansehen und per QR-Code.
- **Creality (experimentell):** Slicerzeit, Gewicht, Material und Farbe, wenn der Drucker sie herausgibt.
- **Druckverlauf:** Zeiten wie „1 Std. 12 Min.“ statt „72,9 min“.

## Neu in 0.8.0

- **Jahresrückblick als Bilderfolge:** Dein Druckjahr zum Durchtippen und Teilen, mit Druckzeit, Filament, stärkstem Monat, Farben, Medaillen und einer Zusammenfassung.
- **Medaillen teilen:** neu gestaltetes Story-Bild mit zehn Farbverläufen zur Auswahl und deinem Namen groß im Bild.
- **Home Assistant für alle Benutzer:** Wer kein Administrator ist, kann itzStats jetzt öffnen, aber nur ansehen. Dafür ist der Home Assistant Supervisor ab 2026.12.0 nötig, siehe [Dokumentation](itzstats/DOCS.md#zugriff-für-andere-benutzer).
- **itzStats Online (optional):** Fertige Drucke kommen wenige Sekunden nach dem Ende an, auch solche mit unklarem Ende. Neu sind „Jetzt synchronisieren“ und ein Hinweis, wenn der Abgleich ausbleibt. Auf Wunsch zählen laufende Drucke live mit; das ist ausgeschaltet, bis du es einschaltest.
- **Problem melden:** neu unter Einstellungen, mit allen nötigen Angaben und ohne Zugangsdaten.
- **Creality und Klipper:** stabilere Verbindung im Leerlauf, Verbrauch in Metern, Druckzeit schon während des Drucks.
- **NAS und Hub:** Die Sperre nach falschen Passwörtern wird mit jedem Fehlversuch länger.

## Neu in 0.7.4

- **Sicherheitsupdate:** Bitte alle Geräte aktualisieren, vor allem NAS, Raspberry Pi Hub und Android. NAS und Hub bremsen falsche Passwörter, die Android-App schützt gespeicherte Zugänge besser, und die Netzwerk-Bausteine sind auf aktuellem Stand.
- **Creality (Beta):** Creality-Drucker lassen sich direkt in itzStats einrichten, auf allen Plattformen und nur mit der IP-Adresse. Getestet mit dem K2 Combo, andere Modelle sind experimentell. Mehr dazu unter [Creality](#creality-beta).
- **Buddy:** Er wechselt seine Sprüche ab, auch nach einem Neustart.

## Neu in 0.7.3

- **Neue Medaillen:** Alle Medaillen sind als polierte Emaille mit Metallrand neu gestaltet, mit eigener Form je Kategorie, in Silber für die ersten vier Stufen und in Gold für die höheren. Motive, Freischaltregeln und erreichte Medaillen bleiben gleich.
- **Jahr und Monat im Pin:** Die Jahreskollektion trägt das Jahr, die Monatsherausforderungen Monat und Jahr.
- **Licht:** Beim Freischalten und Öffnen huscht es einmal über die Medaille, am PC folgt der Maus ein schwacher Schein.

## Neu in 0.7.2

- **Wartung je Bauteil:** Lüfter, Spindeln, Filamentmesser und alle anderen Teile haben jetzt eigene Abstände nach Zeit, Druckstunden oder Filament, bei Bambu Lab passend zum Modell.
- **Neue Wartungsansicht:** Fälliges steht oben, jede Zeile zeigt, wie viel noch bleibt. „Ab heute zählen“ richtet einen Drucker auf einmal ein.
- **macOS:** Der Download öffnet das übliche Installationsfenster zum Ziehen auf „Programme“, und das aktuelle Logo erscheint auch im Dock.

## Neu in 0.7.1

- **Buddy in Bewegung:** Er blinzelt, reagiert auf Antippen und spricht auf der Startseite in einer Sprechblase. Alle Einstellungen stehen im neuen Menü „Buddy“. Die Auswahl „Ton der Meldungen“ entfällt, es gibt nur noch einen, leicht sarkastischen Ton.
- **Neue Filamentspule:** schärfer gezeichnet. Sie dreht sich ruhig, solange ein Drucker arbeitet.
- „Bewegung reduzieren“ im Betriebssystem wird bei beiden beachtet.
- **Update vom NAS mit 0.6.19 oder älter:** Diese Versionen zeigen neue Updates nicht an. Bitte das neue Image einmal von Hand laden, siehe [NAS-Anleitung](nas/README.md). Danach meldet itzStats Updates wieder selbst.

## Neu in 0.7.0

- **Ein Update für alle:** Windows, macOS, Linux, Home Assistant, NAS, Raspberry Pi und Android tragen jetzt dieselbe Versionsnummer und erhalten Neuerungen gemeinsam.
- **Backup:** Eine passwortgeschützte Datei sichert alle Daten und lässt sich auf jeder Plattform wiederherstellen, siehe [Backup und Umzug](#backup-und-umzug).
- **Oberfläche:** Balken für jeden Tag in der Monatsansicht, nach Herkunft gegliederte Medaillenvitrine, einheitliche Knöpfe mit weichen Übergängen und ein neuer Hintergrund.
- **Zeitmessung:** Pausen, Druckstarts und kurze Funkstille bei Bambu-Druckern werden zuverlässiger erfasst.

## Neu in 0.6.19

- Rechteckigen Schatten hinter den Medaillen-Reitern entfernt; abgerundete Darstellung bleibt erhalten.
- Vitamin Itz, Bankrott und der 42-Minuten-Pin zeigen verständliche Freischaltbedingungen ohne interne Prüfhinweise.
- Freischaltlogik und bestehende Medaillen sind unverändert.

## Neu in 0.6.18

- Neues einheitliches itzStats-Monogramm und überarbeitete Medaillenansicht.
- Plattformgerechte Updateprüfung; Home Assistant und NAS weisen auf den jeweiligen Installationsweg hin.
- macOS und Linux erhalten geprüfte Paketdownloads, Android den APK-Updateweg und Raspberry Pi den nativen Update-Installer. Die Betriebssysteme bestätigen die Installation; keine stillen Installationen.
- Alle Plattformen sind veröffentlicht. Der Android Hub erfordert wegen der bisherigen Testsignatur einmalig eine parallele Installation mit Statistiktransfer.

## Neu in 0.6.17

Korrekturupdate für die Veröffentlichung von 0.6.16. Home Assistant erhält die aktualisierten Programmdateien und Versionsnummer gemeinsam. Windows prüft neue Versionen mit einer frischen Abfrage. Falls in Windows noch kein Update angezeigt wird, kann der aktuelle Installer unten direkt verwendet werden. Alle Funktionen aus 0.6.16 bleiben enthalten.

## Neu in 0.6.16

- **Monatliche Herausforderungen 2027:** Zwölf wechselnde Aufgaben mit Fortschritt und exklusiven Pins. Der Buddy meldet neue Herausforderungen einmal im Monat.
- **30 geheime Medaillen:** Neun neue Motive, Freischaltungen mit MakerWorld-Metadaten bei eindeutig zugeordneten Dateien sowie neue Buddy-Sprüche. Geheime Bedingungen bleiben bis zur Freischaltung verborgen.
- **Neue Medaillenübersicht:** Drei halbtransparente Glas-Buttons für Herausforderungen, Jahreskollektion und Lebenswerk. Jede Sammlung bleibt für sich, einschließlich der Story-Bilder zum Teilen.
- **Statistik übertragen:** Du kannst den Druckverlauf aus deinem Windows-PC oder der verbundenen Android-Datenquelle in eine Transferdatei exportieren und auf dem Android Hub, NAS oder in Home Assistant übernehmen. Bereits vorhandene Aufträge werden übersprungen. Seit 0.7.0 ersetzt das gemeinsame Backup diesen Weg.
- Filamentlänge und Gewicht werden mit maximal zwei Nachkommastellen angezeigt. Die gespeicherten Werte bleiben unverändert. Unbekannte Verbrauchsdaten werden nicht erfunden.

## Aktuelle Neuerungen (0.6.13 bis 0.6.15)

- **Android Hub:** Ein altes Android-Gerät als lokaler Dauertracker. Unter Windows als eigene Datenquelle auswählen; die Kopplung erfolgt bequem per QR-Code statt Abtippen eines langen Schlüssels.
- **Windows-Installer:** Installation mit Startmenü-Eintrag, alternativ weiterhin die portable ZIP-Version. Updates der regulären Windows-Version werden in der App angeboten.
- **PrusaLink:** Unterstützung neuer binärer G-Code-Dateien mit zusätzlichem JSON-Metadatenblock. Verbrauchswerte aus geprüften INI-Metadaten bleiben maßgeblich; kein Abschalten von binärem G-Code nötig. Der automatische Zugriff auf Druckdateien bleibt modell- und firmwareabhängig.
- **Druckdiagnose:** Technische JSON-Diagnose eines Druckauftrags exportieren; Dateinamen vor dem Teilen prüfen. Verbesserte Bambu-Dateizuordnung und Nachprüfung fehlender Prusa-Verbrauchsdaten.
- **Desktop-Buddy:** Einstellungen unter Benachrichtigungen, statt separatem Einstellungsbereich (seit 0.7.1 im eigenen Menü „Buddy“).

## Neu in 0.6.12

- Eine gemeinsame Windows-App für lokale Erfassung, Home Assistant, NAS / Docker und Raspberry Pi Hub, mit einer einheitlichen Datenquellenauswahl.
- HA und NAS unterstützen getrennte, widerrufbare Verwaltungsschlüssel über den vorhandenen TLS-gesicherten Anschluss. Bestehende Leseschlüssel bleiben lesend.
- Verwaltungszugriff auf den Hub 0.1.0 bleibt kompatibel. Windows und bei HA/NAS auch den Server aktualisieren.
- Kein automatischer Import oder Zusammenführen vorhandener Druckdaten.

## Neu in 0.6.10

- PrusaLink berücksichtigt USB-Verzeichnisse und separate kurze FAT-Dateinamen aus der Auftragsantwort. Auch ältere Aufträge, in denen nur das USB-Verzeichnis gespeichert war, können erneut geprüft werden.
- Fehlende Filamentprofile werden automatisch aus eindeutig zugeordneten Originaldateien im lokalen Cache oder Druckerspeicher ergänzt. Die bisherigen Gramm- und Meterwerte, Druckzeiten und Aufträge bleiben unverändert. Bei nicht eindeutiger Zuordnung bleibt das Profil unbekannt.
- Im Druckverlauf kann die Filamentdatei zusätzlich manuell erneut geprüft werden. Der Hintergrundabgleich erfolgt schrittweise, Dateiabrufe möglichst bei nicht beschäftigt gemeldeten Druckern. Fehlende Prusa-Verbrauchsdaten können bei nachweislich passender Datei ebenfalls nachgetragen werden.
- Die Änderungen gelten für Windows, Home Assistant und NAS. Bei Windows im Servermodus ist das Serverupdate nötig.

## Weitere Änderungen seit 0.6.0

| Version | Änderungen |
| --- | --- |
| 0.6.9 | Filamentprofile und Hersteller aus Slicer-Metadaten, separate Client-/Serverversionen, einstellbare Buddy-Anzeigedauer. |
| 0.6.8 | PrusaLink: kurze FAT-Dateinamen und echte USB-Downloadpfade; asymmetrischer Zeitvergleich und getrennt erfasste Vorbereitungszeit. |
| 0.6.7 | Wiederholungsdrucke vom Druckerspeicher: kurze doppelte 100-%-Statuseinträge werden bei eindeutigem Nachweis nicht gewertet. PrusaLink und BGCODE auch für NAS; USB-Dateisuche und nachträgliche Dateiprüfung. |
| 0.6.6 | Testdrucke und bewusste Abbrüche separat kennzeichnen; persönliche Quote bleibt aussagekräftig. Buddy-Sprüche und schließbare Kommentare (20 Sekunden). |
| 0.6.5 | Graphitfarbener Buddy, abgerundete Glasoptik und überarbeitete Benachrichtigungen. |
| 0.6.4 | 21 geheime Pins, 11 neue Motive und 44 neue Story-Sprüche. Verbesserte Düsenerkennung, auch mit mehreren Durchmessern; dauerhafte und abschaltbare Buddy-Meldungen. |
| 0.6.3 | Zurück-Navigation von der Einzelwartung zunächst zur Druckerübersicht. |
| 0.6.2 | Wartung als eigene Seite, alle Drucker auf einen Blick, Einzelansicht mit Aufgaben und Fortschritt. |
| 0.6.1 | Plausibilitätsprüfung, sichere Dateizuordnung und responsive Weboberfläche. |
| 0.6.0 | Dunkelmodus, Navigation, Medaillenvitrine, Jahresrückblick, Sicherungen und Wartung. |

[Ausführliche Versionshistorie](CHANGELOG.md)

## Drucker verbinden

Neu hier? **[Schritt-für-Schritt-Anleitung: Drucker verbinden](docs/DRUCKER-VERBINDEN.md)**. Mit Fundort des Bambu-Zugangscodes, IP-Adresse, Seriennummer, manueller Einrichtung, PrusaLink, Moonraker und Hilfe bei fehlenden Verbrauchsdaten.

## Getestete Drucker

Nach bisherigen Praxistests funktioniert itzStats mit folgenden Bambu Lab Modellen:

- A1
- P1S
- X1 Carbon (X1C)
- X2D
- H3C
- P3C

Weitere Bambu Lab Modelle sind noch nicht bestätigt. Die verfügbaren Verbrauchsdaten können je nach Modell, Firmware und Speichereinstellungen variieren. PrusaLink wird unter anderem auf XL und CORE ONE L+ erprobt, Moonraker bleibt experimentell (siehe unten). Von Creality ist der K2 Combo getestet, siehe [Creality](#creality-beta).

## PrusaLink (Beta)

Prusa XL und CORE ONE lassen sich auf allen Plattformen experimentell einrichten: **Drucker → Manuell hinzufügen → Prusa (Beta)**. Benötigt werden die lokale IPv4-Adresse und der PrusaLink-API-Schlüssel, kein Cloudkonto.

Unterstützt werden normaler Text-G-Code und binärer G-Code (.bgcode). itzStats liest Metadaten für Grammmengen, Filamentlänge, Materialtyp, Filamentprofil, Hersteller (falls vorhanden) und Farben, ohne die Werkzeugbewegungen zu dekomprimieren. Unterstützt sind unkomprimierte, Deflate- und Heatshrink-Metadaten sowie der zusätzliche JSON-Slicer-Block in neueren BGCODE-Dateien.

Seit 0.6.7 ist PrusaLink auch im NAS-Container verfügbar. 0.6.8 berücksichtigt die kurzen USB-Dateinamen und direkten Downloadpfade der PrusaLink-API sowie die langen Anzeigenamen. Im Druckverlauf kann ein abgeschlossener Auftrag ohne Verbrauchsdaten erneut geprüft werden, sofern die ursprüngliche Datei noch vorhanden und eindeutig zuzuordnen ist.

Druckzeit und Status wurden bereits auf einem Prusa XL erfasst. Beim CORE ONE L+ wurden nach dem BGCODE-Update 0.6.15 auch Verbrauchswerte angezeigt. Der USB-Dateidownload und die Materialdatenerfassung benötigen weiterhin Tests auf unterschiedlichen Geräten und Firmwareversionen. Je nach Firmware sind Unterschiede möglich. HTTP nur im privaten Netz, kein Portforwarding.

## Moonraker (Windows, macOS, Linux und Home Assistant, Beta)

Moonraker / Klipper (Beta): Snapmaker U1 und andere Drucker mit erreichbarer Moonraker-API und aktivierter Druckhistorie. Drucker → Manuell hinzufügen → Moonraker / Klipper, Name, IPv4, Port (normalerweise 7125) und optional API-Schlüssel. Die App liest die Historie lokal ab Einrichtung; aufgezeichnete Drucke können nach einem Neustart nachgeladen werden. Bereits abgeschlossene ältere Drucke werden nicht importiert. Länge laut Moonraker (ggf. Slicer-Plandaten), Gewicht laut Slicer, soweit vorhanden. Mehrfarbwerte werden als Gesamtsumme angezeigt, keine erfundene Einzelspulenzuordnung. Hardwaretests stehen noch aus; je nach Firmware und Modell können Port, Authentifizierung und Funktionen abweichen. Auf NAS, Raspberry Pi und Android gibt es Moonraker derzeit nicht. HTTP nur im privaten Netz, kein Portforwarding.

## Creality (Beta)

Drucker mit der Originalsoftware von Creality (Creality OS) lassen sich ab 0.7.4 direkt in itzStats einrichten, auf allen Plattformen.

- **Getestet:** K2 Combo
- **Experimentell:** K1, Hi, Ender-3 V3, V3 KE, V3 Plus und weitere K2-Modelle. Hier fehlt noch ein Test am echten Drucker.
- **Nicht möglich:** Ender-3 V3 SE ohne Netzwerk-Erweiterung, weil er im Heimnetz nicht erreichbar ist.

1. Gib dem Drucker im Router eine feste IP-Adresse und notiere sie. Ändert sie sich später, musst du den Drucker neu hinzufügen.
2. In itzStats **Drucker + → Manuell hinzufügen → Creality (Beta)** wählen.
3. Namen und IP-Adresse eintragen und **Verbindung testen und speichern** drücken. Ein Zugangscode oder Cloudkonto ist nicht nötig, Root auch nicht.

itzStats fragt nur den Status im Heimnetz ab (Port 9999) und steuert den Drucker nicht. Erfasst werden Fortschritt, Druckzeit und die gemeldete Filamentlänge. Im Praxistest wich der Verbrauch minimal ab. **Gewicht, Material, Farbe und Slicerzeit** übernimmt itzStats aus den Angaben zur Druckdatei, wenn der Drucker sie herausgibt (experimentell, mit einem echten Drucker noch nicht geprüft). Fehlt eine Angabe, bleibt sie leer. Drucke, die laufen, während itzStats aus ist, fehlen; ältere Drucke werden nicht importiert. Keine Portfreigabe ins Internet einrichten.

## Anycubic: warum es keine Anbindung gibt

itzStats unterstützt keine Anycubic-Drucker, auch nicht den Kobra S1. Technisch hatten wir einen Weg geprüft und Anycubic im Dezember 2026 um Erlaubnis gefragt. Die Antwort war eine Absage:

- Es gibt dort keine offizielle Schnittstelle und kein Entwicklerprogramm für Apps von Drittanbietern.
- Nach Auskunft von Anycubic darf itzStats die Druckdaten weder aus der Anycubic Cloud noch über den lokalen LAN-Modus auslesen.
- Anycubic kann nicht ausschließen, dass ein solcher Zugriff Folgen für Konto oder Drucker hat.

Ohne diese Erlaubnis bauen wir keine Anbindung, denn das Risiko läge bei euch und euren Druckern. Falls Anycubic später eine offizielle Schnittstelle anbietet, prüfen wir das Thema neu.

## Mit itzStats Online verbinden

Das ist freiwillig, itzStats zu Hause läuft auch ohne. Du brauchst zwei Dinge: itzStats auf einem Gerät, das deine Drucker erfasst, und ein Konto bei [itzStats Online](https://app.itzstats.de), zurzeit nur mit Einladung und ab 18 Jahren.

1. Öffne `app.itzstats.de` und melde dich an.
2. Tippe unten auf **ItzStats** und dort auf **Gerät verbinden**.
3. Tippe dein Gerät an oder gib ihm einen Namen, zum Beispiel „Home Assistant“. Den Namen suchst du dir aus, er hilft dir nur beim Wiedererkennen.
4. Tippe auf **Schlüssel erstellen** und kopiere den Schlüssel gleich. Er wird nur einmal gezeigt.
5. Öffne itzStats zu Hause, dann **Einstellungen → itzStats Online**. Füge den Schlüssel ein, schalte darunter die Zustimmung ein und tippe auf **Verbinden** (bis Version 0.9.3 heißt der Knopf „Koppeln“).

**Welches Gerät?** Das, auf dem itzStats deine Drucker erfasst, am besten eines, das immer läuft: Home Assistant, NAS, Raspberry Pi oder ein Android-Handy als Hub. Auch die Apps für Windows, macOS und Linux lassen sich verbinden, sie erfassen aber nur, solange der Computer läuft. Zeigt die App nur die Daten eines anderen Geräts an, gehört der Schlüssel auf dieses Gerät. Erfassen mehrere Geräte dieselben Drucker, verbinde nur eines davon.

**Der Schlüssel wird nicht angenommen?** Meist wurde er nicht ganz kopiert, oder die Verbindung wurde in itzStats Online getrennt. Erstelle dort einen neuen. Was übertragen wird, steht unter [Datenschutz](PRIVACY.md).

## Medaillen teilen (ab 0.5.2)

Unter Einstellungen → Benutzername für Storys einen Namen speichern. Eine freigeschaltete Medaille öffnen und „Story teilen“ auswählen. Die Vorschau zeigt einen von vier zufälligen Sprüchen; „Anderen Spruch anzeigen“ wechselt die Variante. Unter dem Bild stehen zehn Farbverläufe zur Wahl, der erste passt sich der Farbe der Medaille an. itzStats merkt sich die Auswahl. Als PNG im Format 1080 × 1920 speichern. Die Bilder enthalten keine Druckernamen oder Zugangsdaten und werden nicht automatisch veröffentlicht.

## Downloads

### Windows (64 Bit)

**[itzStats Beta für Windows herunterladen](downloads/itzStats-0.9.8-Windows-x64.zip?raw=true)**

**[Windows-Installer herunterladen](downloads/itzStats-0.9.8-Setup-x64.exe?raw=true)**

Automatische Versionsprüfung beim Start und alle zwölf Stunden im Hintergrund (auch im Infobereich). Manuelle Prüfung unter Einstellungen → Nach Updates suchen. Ab Windows 0.5.1 können künftige Updates direkt in der App heruntergeladen und nach SHA256-Prüfung installiert werden. Bei einer älteren Installation vor 0.5.1 muss eine aktuelle Version zunächst einmalig manuell installiert werden. Neuinstallationen starten standardmäßig mit Windows; vorhandene Autostart-Einstellungen bleiben unverändert. Es werden dafür keine Druckerdaten übertragen.

[Version 0.5.0](downloads/itzStats-0.5.0-Windows-x64.zip?raw=true) · [Version 0.5.1](downloads/itzStats-0.5.1-Windows-x64.zip?raw=true) · [Version 0.5.2](downloads/itzStats-0.5.2-Windows-x64.zip?raw=true) · [Version 0.5.3](downloads/itzStats-0.5.3-Windows-x64.zip?raw=true) · [Version 0.5.4](downloads/itzStats-0.5.4-Windows-x64.zip?raw=true) · [Version 0.6.0](downloads/itzStats-0.6.0-Windows-x64.zip?raw=true) · [Version 0.6.1](downloads/itzStats-0.6.1-Windows-x64.zip?raw=true) · [Version 0.6.2](downloads/itzStats-0.6.2-Windows-x64.zip?raw=true) · [Version 0.6.3](downloads/itzStats-0.6.3-Windows-x64.zip?raw=true) · [Version 0.6.4](downloads/itzStats-0.6.4-Windows-x64.zip?raw=true) · [Version 0.6.5](downloads/itzStats-0.6.5-Windows-x64.zip?raw=true) · [Version 0.6.6](downloads/itzStats-0.6.6-Windows-x64.zip?raw=true) · [Version 0.6.7](downloads/itzStats-0.6.7-Windows-x64.zip?raw=true) · [Version 0.6.8](downloads/itzStats-0.6.8-Windows-x64.zip?raw=true) · [Version 0.6.9](downloads/itzStats-0.6.9-Windows-x64.zip?raw=true) · [Version 0.6.10](downloads/itzStats-0.6.10-Windows-x64.zip?raw=true) · [Version 0.6.12](downloads/itzStats-0.6.12-Windows-x64.zip?raw=true) · [Version 0.6.13](downloads/itzStats-0.6.13-Windows-x64.zip?raw=true) · [Version 0.6.14](downloads/itzStats-0.6.14-Windows-x64.zip?raw=true) · [Version 0.6.15](downloads/itzStats-0.6.15-Windows-x64.zip?raw=true) · [Version 0.6.16](downloads/itzStats-0.6.16-Windows-x64.zip?raw=true) · [Version 0.6.17](downloads/itzStats-0.6.17-Windows-x64.zip?raw=true) · [Version 0.6.18](downloads/itzStats-0.6.18-Windows-x64.zip?raw=true) · [Version 0.6.19](downloads/itzStats-0.6.19-Windows-x64.zip?raw=true) · [Version 0.6.20](downloads/itzStats-0.6.20-Windows-x64.zip?raw=true) · [Version 0.7.0](downloads/itzStats-0.7.0-Windows-x64.zip?raw=true) · [Version 0.7.1](downloads/itzStats-0.7.1-Windows-x64.zip?raw=true) · [Version 0.7.2](downloads/itzStats-0.7.2-Windows-x64.zip?raw=true) · [Version 0.7.3](downloads/itzStats-0.7.3-Windows-x64.zip?raw=true) · [Version 0.7.4](downloads/itzStats-0.7.4-Windows-x64.zip?raw=true) · [Version 0.8.0](downloads/itzStats-0.8.0-Windows-x64.zip?raw=true) · [Version 0.9.0](downloads/itzStats-0.9.0-Windows-x64.zip?raw=true) · [Version 0.9.1](downloads/itzStats-0.9.1-Windows-x64.zip?raw=true) · [Version 0.9.2](downloads/itzStats-0.9.2-Windows-x64.zip?raw=true) · [Version 0.9.3](downloads/itzStats-0.9.3-Windows-x64.zip?raw=true) · [Version 0.9.4](downloads/itzStats-0.9.4-Windows-x64.zip?raw=true) · [Version 0.9.5](downloads/itzStats-0.9.5-Windows-x64.zip?raw=true) · [Version 0.9.6](downloads/itzStats-0.9.6-Windows-x64.zip?raw=true) · [Version 0.9.7](downloads/itzStats-0.9.7-Windows-x64.zip?raw=true) · [Vorherige Version 0.4.1](downloads/itzStats-0.4.1-Windows-x64.zip?raw=true) · [0.4.0](downloads/itzStats-0.4.0-Windows-x64.zip?raw=true)

Empfohlen: Den Windows-Installer ausführen. Alternativ das ZIP vollständig entpacken und `itzStats.exe` starten. Die Datenquelle kann der PC selbst, Home Assistant, NAS / Docker, der Raspberry Pi Hub oder der Android Hub sein. Eine bereits laufende ältere itzStats-App zuerst vollständig beenden. Bestehende Datenbanken nicht löschen.

Windows benötigt Microsoft Edge WebView2 Runtime. Diese Beta ist nicht digital signiert; bei einer Sicherheitswarnung Quelle und Prüfsumme prüfen, Schutzfunktionen nicht deaktivieren. Hinweise zur Einrichtung liegen im ZIP.

[SHA256-Prüfsumme](downloads/SHA256.txt)

### Android Hub (Beta)

**[itzStats Android Hub herunterladen (APK)](https://github.com/Wambo-20/itzstats/releases/download/android-hub-v0.9.8-beta1/itzStats-Hub-0.9.8-beta1.apk)** · [SHA256-Prüfsumme](https://github.com/Wambo-20/itzstats/releases/download/android-hub-v0.9.8-beta1/SHA256SUMS.txt) · [Vorherige Beta 6](https://github.com/Wambo-20/itzstats/releases/download/android-hub-v0.2.4-beta6/itzStats-Hub-0.2.4-beta6.apk) · [Beta 5](downloads/itzStats-Hub-0.2.3-beta5.apk?raw=true)

Android 8 oder neuer. Ein altes Android-Handy kann die Druckstatistik von Bambu-, Prusa- und Creality-Druckern im Heimnetz erfassen, während der PC ausgeschaltet ist. Starten, Drucker hinzufügen und optional den Autostart aktivieren.

Unter Windows, macOS oder Linux „itzStats Android Hub“ als Datenquelle auswählen, auf dem Handy „PC koppeln“ tippen, den QR-Code scannen und die Verbindung bestätigen. Bei einer Firewall-Rückfrage nur private Netzwerke zulassen. Alternativ den vollständigen Schlüssel mit der Kopierfunktion verwenden.

**Im Browser auf anderen Geräten (ab 0.9.0):** In der App „Auf anderen Geräten im WLAN öffnen“ einschalten und den QR-Code mit dem anderen Gerät scannen. Es sieht die Statistik im Browser, kann nichts ändern und bekommt keine IP-Adressen und Seriennummern. Über „Zum Startbildschirm“ im Browser gibt es ein eigenes Symbol. Der Schalter ist ab Werk aus; Ausschalten sperrt alle Geräte, erneutes Einschalten erzeugt einen neuen Code. Die Verbindung (Port 8767) ist nicht verschlüsselt: nur im eigenen WLAN nutzen, keine Portweiterleitung. Ändert sich die IP-Adresse des Android-Geräts, den Code neu scannen.

Ab Version 0.7.0 ist die App mit einem dauerhaften Schlüssel signiert. Sie prüft automatisch und auf Wunsch von Hand, ob es ein Update gibt, lädt es SHA256-geprüft herunter und übergibt die Installation nach deiner Bestätigung an Android. Ältere Betas mit Testsignatur können installiert bleiben, aber immer nur einen Tracker gleichzeitig starten. Akkusparfunktionen können den Dauerbetrieb je nach Gerätehersteller beeinträchtigen.

**Umzug von einer älteren Android-Beta (ab Version 0.7.0):**

1. In itzStats auf dem PC die alte Android-Beta als Datenquelle wählen. Unter Einstellungen → Backup „Druckhistorie speichern“ antippen.
2. Die Datei aufs Handy kopieren. Laufende Drucke abschließen, den alten Android-Tracker stoppen und dessen Autostart deaktivieren. Die alte App und ihre Daten nicht löschen.
3. Den neuen Android Hub installieren und starten. Unter Einstellungen → Backup die Datei bei „Backup wiederherstellen“ auswählen. Ein Passwort ist dafür nicht nötig.
4. Drucker erneut verbinden und den PC per QR-Code neu koppeln. Die alte Erfassung ausgeschaltet lassen.

Die alten Android-Betas können noch kein vollständiges Backup erstellen. Diese Datei enthält deshalb nur abgeschlossene Drucke mit Material und Testdruck-Kennzeichnung, keine Drucker und Zugangscodes. Medaillen werden aus dem Verlauf neu berechnet. Doppelte Drucke werden übersprungen. Die Datei kann private Modellnamen enthalten und gehört nicht ins Internet.

### NAS (Docker, Linux amd64)

[Installation und Updates über GitHub Container Registry](nas/README.md). Das Image `ghcr.io/wambo-20/itzstats-nas:beta` ist veröffentlicht. Beim Wechsel bestehende Datenvolumes und das individuelle Passwort beibehalten. Weitere Updates über Image-Download und erneute Bereitstellung. Linux amd64.

[Lokale Hub-API für eigene Anzeige-Clients](API.md).

## Home Assistant OS installieren

[![itzStats zu Home Assistant hinzufügen](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FWambo-20%2Fitzstats)

Klicke auf den Button, um das itzStats-Repository direkt in deiner Home-Assistant-Instanz hinzuzufügen. Anschließend kannst du itzStats im App-Shop installieren.

Alternativ manuell:

Home Assistant OS: **Einstellungen → Apps → App installieren → Menü (⋮) → Repositories**. Füge dort `https://github.com/Wambo-20/itzstats` hinzu und installiere **itzStats**. Seitenleiste aktivieren und App starten.

Unterstützt: aarch64 (z. B. Green) und amd64. Die App wird aus einem vorgebauten Programm ohne externen Basisimage-Download lokal als Container erstellt. Cloud und Konto sind nicht nötig. Die Drucker müssen im lokalen Netz erreichbar sein.

Bestehende lokale itzStats-Installationen: **Nicht deinstallieren!** Die Repository-Installation hat einen eigenen Datenbereich. Für den Umzug von der alten lokalen 0.3.9-Version gibt es das [lokale Umzugsupdate](downloads/itzStats-0.4.0-HomeAssistant-Umzugsupdate.zip?raw=true). Nur auf die bisherige lokale App anwenden und die Dokumentation zum Datenumzug beachten.

## Backup und Umzug

Ab Version 0.7.0 gibt es auf jeder Plattform denselben Menüpunkt **Einstellungen → Backup**. Eine einzige Datei enthält Druckhistorie, Medaillen, Wartung, Einstellungen und Drucker mit Zugangscodes. Sie ist mit einem selbst gewählten Passwort verschlüsselt und passt auf jedes itzStats, zum Beispiel von Windows zu Home Assistant oder vom NAS auf den Mac.

1. **Backup speichern:** Passwort wählen und die Datei an einem sicheren Ort ablegen. Ohne Passwort lässt sie sich nicht mehr öffnen.
2. **Umziehen:** Laufende Drucke abschließen, auf dem alten Gerät ein Backup speichern und itzStats dort beenden, damit nicht beide Geräte aufzeichnen.
3. **Backup wiederherstellen:** Auf dem neuen Gerät die Datei auswählen und das Passwort eingeben. itzStats zeigt vorher, was in der Datei steckt. Vorhandene Daten werden nur nach deiner Bestätigung ersetzt; davor legt itzStats eine Sicherheitskopie im Ordner `Backups` an.

Ist die Desktop-App mit einem Server verbunden, das Backup bitte direkt auf dem Server machen. itzStats Online ist nicht enthalten und wird auf einem neuen Gerät neu gekoppelt. NAS, Raspberry Pi und Android unterstützen kein Moonraker/Klipper: Solche Drucker werden beim Wiederherstellen ausgelassen, ihre Druckhistorie bleibt erhalten.

Ältere Transferdateien (`.itztransfer` mit Transferschlüssel) und Statistikdateien (`.json`) lassen sich an derselben Stelle einlesen. Backup-Dateien und Passwörter nie veröffentlichen.

## FAQ

Weitere Antworten stehen auf der [Hilfeseite](https://app.itzstats.de/hilfe), auch ohne Konto lesbar.

### Warum fehlen die Filamentdaten, obwohl der Druck als fertig angezeigt wird?

Druckstatus und Druckzeit werden unabhängig von den Materialdaten erfasst. Für die Schätzung des Filamentverbrauchs benötigt itzStats zusätzlich die passende geslicte Druckdatei (3MF/G-Code) mit Verbrauchsdaten. Ein Strich bedeutet daher nicht automatisch null Verbrauch.

Aktiviere am Bambu Lab Drucker in den Druckoptionen **„Speichern gesendeter Dateien auf externem Speicher“** bzw. die entsprechende Speicheroption für dein Modell. Außerdem muss ein Speicher im Drucker stecken: ein USB-Stick bei P2S, P3C, X2D, H2 und H3C, eine microSD-Karte bei A1, A1 mini, A2L, P1 und X1. Ohne beides gibt es keinen Filamentverbrauch. Je nach Modell und Firmware unterscheidet sich die Verfügbarkeit des Druckerspeichers.

### Kann ich Bambu-Verbrauchsdaten nachträglich ergänzen?

Ja, sofern der Druckauftrag bereits erfasst wurde und seine ursprüngliche geslicte Druckdatei noch vorliegt. Das Nachladen wurde auch praktisch am X2D erfolgreich getestet.

1. Aktiviere die Speicheroption am Drucker, falls sie bisher ausgeschaltet war.
2. Sende **dieselbe geslicte Druckdatei mit derselben Druckplatte** aus Bambu Studio erneut an denselben Drucker, ohne einen neuen Druck zu starten. Verwende die Funktion zum Senden bzw. Speichern der Datei.
3. Öffne in itzStats die Statistik und den **Druckverlauf**. Wähle bei Bedarf **„Nur Drucke ohne Verbrauchsdaten“**.
4. Klappe den betroffenen Auftrag auf und klicke auf **„Datei erneut prüfen“**.
5. Wenn die passende Datei erkannt wird, ergänzt itzStats die vorhandenen Auftragsdaten. Es wird kein zusätzlicher Druckauftrag angelegt.

**Datei selbst auswählen (ab 0.9.3):** Findet itzStats die Datei nicht von selbst, tippe beim betroffenen Auftrag auf **„Datei selbst auswählen“**. Oben stehen frühere Drucke desselben Druckers mit ähnlicher Dauer, darunter die Dateien auf dem Drucker. Vor dem Zuordnen zeigt itzStats den Verbrauch an. Eine ähnliche Dauer ist nur ein Hinweis, wähle deshalb nur, was wirklich gedruckt wurde. Von Hand zugeordnete Drucke zählen nicht für Ranglisten.

**Abgebrochene Drucke:** Bei älteren Abbrüchen ergänzt „Datei erneut prüfen“ den geschätzten Verbrauch bis zum Abbruch, solange die Datei noch vorhanden ist.

**Windows im Servermodus:** Die Dateiprüfung läuft auf Home Assistant oder dem NAS. Starten lässt sie sich dort oder, mit einem Verwaltungsschlüssel, direkt in der Windows-App. Für „Datei selbst auswählen“ brauchen App und Server mindestens 0.9.3.

Verwende keine neu geslicte oder veränderte Datei als Ersatz für den ursprünglichen Auftrag. Die Zuordnung kann scheitern, wenn die Datei nicht eindeutig erkannt wird oder die Verbrauchsdaten fehlen. Nicht nachweisbare Werte werden nicht einfach als tatsächlicher Verbrauch eingetragen.

### Warum steht in der kleinen Übersicht ein Strich?

Die kompakte Windows-Übersicht zeigt den geschätzten Verbrauch des aktuellen Tages. Gezählt werden abgeschlossene Drucke mit verfügbaren Materialdaten und seit 0.9.3 bei Bambu Lab und Prusa auch abgebrochene Drucke, geschätzt bis zum Abbruch. Laufende Drucke zählen noch nicht. Unter **Statistik öffnen → Gesamt** findest du die bisher erfassten Werte. Die Filter ordnen Drucke derzeit nach ihrem Startdatum ein.

Die angezeigten Materialwerte stammen aus den Druckplandaten und sind keine direkte Messung am Extruder.

## Datenschutz

Druckhistorie und Druckerzugänge bleiben bei dir zu Hause. Ausnahmen gibt es nur, wenn du sie selbst auslöst: die optionale Synchronisierung mit itzStats Online überträgt Druckdaten, aber keine Druckerzugänge, und „Problem melden“ überträgt den angezeigten Text. Für die Updateprüfung fragt itzStats GitHub nach der neuesten Version. Alles Weitere steht in der [Datenschutzbeschreibung](PRIVACY.md).

Der Zugang für die Desktop-App im Heimnetz ist verschlüsselt und auf Wunsch nur lesend. Port 8766 niemals ins Internet weiterleiten. Zugangscodes, Verbindungsschlüssel, Transferdateien und Drucker-IP-Adressen nicht in Issues veröffentlichen.

## Lizenz

itzStats und der öffentlich bereitgestellte eigene Quellcode stehen unter der [GNU GPLv3](LICENSE) (GPL-3.0-only). Die Software wird kostenlos und wie in der Lizenz beschrieben ohne Gewährleistung bereitgestellt, soweit das Gesetz es zulässt. Die Lizenz umfasst keine Rechte an den Namen und Logos itzStats und itzdruckt als Kennzeichen, siehe [Quellcode](source/README.md#license). Drittanbieter-Lizenzen und Quellen: [LICENSES.txt](itzstats/LICENSES.txt), [THIRD-PARTY.md](itzstats/THIRD-PARTY.md).

Feedback und Fehler bitte als [GitHub Issue](https://github.com/Wambo-20/itzstats/issues) oder in itzStats unter Einstellungen → Problem melden. Sicherheitslücken bitte vertraulich, siehe [Sicherheit](SECURITY.md).

