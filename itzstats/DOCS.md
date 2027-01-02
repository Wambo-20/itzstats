# Einrichtung

1. App starten und in der Seitenleiste öffnen.
2. Drucker mit lokaler IP, Seriennummer und LAN-Zugangscode hinzufügen. LAN-Only ist nicht generell erforderlich. Ab Version 0.9.0 führt dich dabei eine Checkliste zum Abhaken.
3. Ohne diese zwei Punkte gibt es keinen Filamentverbrauch: Im Drucker steckt ein USB-Stick (P2S, P3C, X2D, H2, H3C) oder eine microSD-Karte (A1, A2L, P1, X1), und „Gesendete Dateien auf externem Speicher speichern“ ist am Drucker eingeschaltet, sofern das Modell die Option hat. Verbrauchswerte aus 3MF sind Schätzungen; fehlende Daten werden nicht als Null gewertet.
4. App bei Bedarf automatisch starten lassen. Die Statistik bleibt auf Home Assistant.

## PrusaLink (Beta)

Prusa XL und CORE ONE können mit derselben App manuell verbunden werden. Der Prusa XL wurde bereits bei der Erfassung von Druckstatus und Druckzeit praktisch getestet; insbesondere der Dateidownload und die Erfassung des Materials werden weiterhin getestet.

Im Druckermenü unter Netzwerk / PrusaLink die lokale IP-Adresse und den API-Schlüssel nachsehen. In itzStats: Drucker → Manuell hinzufügen → Prusa (Beta). Name, IP und API-Schlüssel eingeben, Verbindung testen. Nur GET-Anfragen an die lokale PrusaLink-API; kein Cloudkonto erforderlich. HTTP im lokalen Netz ist unverschlüsselt, kein Portforwarding.

Normaler Text-G-Code und BGCODE mit unterstützten Metadaten werden ausgewertet. PrusaLink muss die zum aktuellen Auftrag gehörende Datei zum Download bereitstellen. Dateien bis 64 MiB mit passenden Filamentwerten werden unterstützt. itzStats berücksichtigt die USB-Dateiliste, kurze Dateinamen (FAT), lange Anzeigenamen und direkte Downloadpfade. Abgeschlossene Drucke ohne Verbrauchsdaten können unter Druckverlauf → Datei erneut prüfen nachträglich ergänzt werden, wenn die ursprüngliche Datei noch vorhanden und anhand von Name, Dateizeit und Slicerzeit eindeutig zugeordnet werden kann.

Fehlende Materialdaten werden als unbekannt angezeigt, nicht als Null. Druckzeit wird nur während der Beobachtung erfasst. Windows im Servermodus verwendet die Statistik der Home-Assistant-App; lokales Windows sowie NAS unterstützen Prusa ebenfalls in der aktuellen Beta.

## Moonraker / Klipper (Beta)

Moonraker / Klipper (Beta): Snapmaker U1 und andere Drucker mit erreichbarer Moonraker-API und aktivierter Druckhistorie. Drucker → Manuell hinzufügen → Moonraker / Klipper, Name, IPv4, Port (normalerweise 7125) und optional API-Schlüssel. Die App liest die Historie lokal ab Einrichtung; aufgezeichnete Drucke können nach einem Neustart nachgeladen werden. Bereits abgeschlossene ältere Drucke werden nicht importiert. Länge laut Moonraker (ggf. Slicer-Plandaten), Gewicht laut Slicer, soweit vorhanden. Mehrfarbwerte werden als Gesamtsumme angezeigt, keine erfundene Einzelspulenzuordnung. Hardwaretests stehen noch aus; je nach Firmware und Modell können Port, Authentifizierung und Funktionen abweichen. HTTP nur im privaten Netz, kein Portforwarding.

## Creality (Beta)

Drucker mit der Originalsoftware von Creality (Creality OS) lassen sich ab 0.7.4 direkt in itzStats einrichten, auf allen Plattformen.

- **Getestet:** K2 Combo
- **Experimentell:** K1, Hi, Ender-3 V3, V3 KE, V3 Plus und weitere K2-Modelle. Hier fehlt noch ein Test am echten Drucker.
- **Nicht möglich:** Ender-3 V3 SE ohne Netzwerk-Erweiterung, weil er im Heimnetz nicht erreichbar ist.

1. Gib dem Drucker im Router eine feste IP-Adresse und notiere sie. Ändert sie sich später, musst du den Drucker neu hinzufügen.
2. In itzStats **Drucker + → Manuell hinzufügen → Creality (Beta)** wählen.
3. Namen und IP-Adresse eintragen und **Verbindung testen und speichern** drücken. Ein Zugangscode oder Cloudkonto ist nicht nötig, Root auch nicht.

itzStats fragt nur den Status im Heimnetz ab (Port 9999) und steuert den Drucker nicht. Erfasst werden Fortschritt, Druckzeit und die gemeldete Filamentlänge. Im Praxistest wich der Verbrauch minimal ab. **Gewicht, Material, Farbe und Slicerzeit** übernimmt itzStats aus den Angaben zur Druckdatei, wenn der Drucker sie herausgibt (experimentell, mit einem echten Drucker noch nicht geprüft). Fehlt eine Angabe, bleibt sie leer. Drucke, die laufen, während itzStats aus ist, fehlen; ältere Drucke werden nicht importiert. Keine Portfreigabe ins Internet einrichten.

## Anycubic (nicht unterstützt)

itzStats unterstützt keine Anycubic-Drucker, auch nicht den Kobra S1. Technisch hatten wir einen Weg geprüft und Anycubic im Dezember 2026 um Erlaubnis gefragt. Die Antwort war eine Absage:

- Es gibt dort keine offizielle Schnittstelle und kein Entwicklerprogramm für Apps von Drittanbietern.
- Nach Auskunft von Anycubic darf itzStats die Druckdaten weder aus der Anycubic Cloud noch über den lokalen LAN-Modus auslesen.
- Anycubic kann nicht ausschließen, dass ein solcher Zugriff Folgen für Konto oder Drucker hat.

Ohne diese Erlaubnis bauen wir keine Anbindung, denn das Risiko läge bei euch und euren Druckern. Falls Anycubic später eine offizielle Schnittstelle anbietet, prüfen wir das Thema neu.

## Umzug aus der lokalen itzStats-App

Die Repository-App ist eine getrennte Installation. Ein identischer Name bedeutet nicht, dass die alte Datenbank automatisch übernommen wird.

1. Vollständiges Home-Assistant-Backup der **alten** itzStats-App anlegen. Nicht deinstallieren.
2. Die alte lokale App ggf. mit dem lokalen Umzugspaket auf 0.4.0-ha-beta1 aktualisieren (über Samba, Dateien ersetzen, keine Deinstallation).
3. Möglichst alle Drucke fertigstellen und keine weiteren starten. In der alten App Einstellungen → Daten sichern / Umzug öffnen (ab 0.7.0: Einstellungen → Backup). Verschlüsselte Sicherung erstellen, Schlüssel getrennt vom Download aufbewahren. Download auf dem PC prüfen.
4. Alte lokale App stoppen und Autostart deaktivieren. Altes Datenverzeichnis behalten. Erst jetzt die Repository-App installieren bzw. starten. Keine doppelte Erfassung.
5. In der neuen App Einstellungen → Backup öffnen. Bei „Backup wiederherstellen“ die Transferdatei auswählen, den Schlüssel als Passwort eingeben und die Datei prüfen. Drucker- und Auftragsanzahl kontrollieren, danach übernehmen.
6. Verlauf, Drucker, Medaillen und Meldungen kontrollieren. Die App übernimmt die einschlägigen Datenbanktabellen, inklusive Druckerzugängen, Cache-Metadaten und Erinnerungseinstellungen. Die Datenbanken werden nicht zusammengemischt. Vorhandene Zieldaten werden nur nach ausdrücklicher Bestätigung ersetzt.
7. Wenn Windows verbunden war: alten Port 8766 an der alten App deaktivieren, an der neuen aktivieren, App neu starten. In der neuen App Einstellungen → Windows verbinden: neuen Verbindungsschlüssel kopieren, in Windows erneut koppeln. Der TLS-Schlüssel wird absichtlich nicht exportiert.
8. Falls Buddy-Automation verwendet wurde, die bestehende notify_webhook_id in die Konfiguration der neuen App übertragen. HA-Optionen und Netzwerkports werden nicht exportiert.

Beim Fehler neue App stoppen und alte App wieder starten (ggf. Port 8766 zurücksetzen). Das geht nur verlustfrei für die Statistik vor dem Umzug; später neu erfasste Aufträge werden nicht automatisch zurückübertragen. Erst nach erfolgreichem Test alte App und Transferdatei nach eigenem Ermessen aufräumen. Transferdatei samt Schlüssel ist vertraulich, niemals auf GitHub ablegen.

## Zugriff für andere Benutzer

Ab Version 0.8.0 können alle Benutzer deines Home Assistant itzStats öffnen, nicht nur Administratoren.

- **Administratoren** verwalten alles wie bisher.
- **Alle anderen** können nur ansehen: Statistik, Druckverlauf, Medaillen, Wartungsstand und Meldungen. Drucker, Wartung, Backup, Export, Import und Verbindungsschlüssel sind gesperrt. IP-Adressen und Seriennummern werden nicht angezeigt. Namen von Druckern und Druckdateien sind sichtbar.
- Darstellung, Buddy und der Name für Storys gelten bei ihnen nur im eigenen Browser.

itzStats fragt bei jeder Aktion ab, ob Home Assistant dich als Administrator meldet. Dafür ist der Home Assistant Supervisor ab 2026.12.0 nötig (nachsehen in Home Assistant unter Einstellungen → Info). Ist er älter oder nicht erreichbar, gilt für alle nur ansehen, bis er aktualisiert ist. Die Erfassung der Drucke läuft dabei weiter.

## Hilfe

Unter Einstellungen → Hilfe (ab Version 0.9.5) öffnet sich die Seite [app.itzstats.de/hilfe](https://app.itzstats.de/hilfe) mit Antworten auf häufige Fragen. Sie ist ohne Konto lesbar. itzStats überträgt dabei keine Druckdaten, dein Browser ruft nur die Seite auf.

## Problem melden

Unter Einstellungen → Problem melden (ab Version 0.8.0) beschreibst du kurz, was nicht klappt. itzStats legt Druckermodell, Version, Plattform und Verbindungsstatus dazu, ohne IP-Adressen, Seriennummern, Zugangscodes, Druckernamen und Dateinamen. Du siehst vorher genau, was gesendet wird. Die Meldung lässt sich direkt senden, auch ohne Online-Konto, oder als Text kopieren. In Home Assistant können das nur Administratoren.

## Mit itzStats Online verbinden

Das ist freiwillig, itzStats zu Hause läuft auch ohne. Du brauchst zwei Dinge: itzStats auf einem Gerät, das deine Drucker erfasst, und ein Konto bei [itzStats Online](https://app.itzstats.de), zurzeit nur mit Einladung und ab 18 Jahren.

1. Öffne `app.itzstats.de` und melde dich an.
2. Tippe unten auf **ItzStats** und dort auf **Gerät verbinden**.
3. Tippe dein Gerät an oder gib ihm einen Namen, zum Beispiel „Home Assistant“. Den Namen suchst du dir aus, er hilft dir nur beim Wiedererkennen.
4. Tippe auf **Schlüssel erstellen** und kopiere den Schlüssel gleich. Er wird nur einmal gezeigt.
5. Öffne itzStats zu Hause, dann **Einstellungen → itzStats Online**. Füge den Schlüssel ein, schalte darunter die Zustimmung ein und tippe auf **Verbinden** (bis Version 0.9.3 heißt der Knopf „Koppeln“).

**Welches Gerät?** Das, auf dem itzStats deine Drucker erfasst, am besten eines, das immer läuft: Home Assistant, NAS, Raspberry Pi oder ein Android-Handy als Hub. Auch die Apps für Windows, macOS und Linux lassen sich verbinden, sie erfassen aber nur, solange der Computer läuft. Zeigt die App nur die Daten eines anderen Geräts an, gehört der Schlüssel auf dieses Gerät. Erfassen mehrere Geräte dieselben Drucker, verbinde nur eines davon.

**Der Schlüssel wird nicht angenommen?** Meist wurde er nicht ganz kopiert, oder die Verbindung wurde in itzStats Online getrennt. Erstelle dort einen neuen. Was übertragen wird, steht unter [Datenschutz](https://github.com/Wambo-20/itzstats/blob/main/PRIVACY.md).

## Windows

In der Windows-App: Einstellungen → Datenquelle ändern → Home Assistant / NAS. In der App-Konfiguration von Home Assistant Port 8766/tcp auf 8766 stellen, speichern, neu starten. Private IP und Verbindungsschlüssel aus Einstellungen → Windows verbinden eingeben. Kein Router-Portforwarding. Der Leseschlüssel (itz1) erlaubt Windows nur das Ansehen. Sollen Drucker, Wartung und Kennzeichnungen auch aus Windows verwaltet werden, dort zusätzlich einen Verwaltungsschlüssel (itz2) erstellen. Er lässt sich getrennt widerrufen.

## Buddy und Filamentspule

Buddy sitzt auf der Startseite, reagiert auf Antippen und meldet Medaillen, Druckserie, Monatsherausforderungen und Wartung in einer Sprechblase. Unter Einstellungen → Buddy lässt sich einstellen, wo, wie lange und worüber er sich meldet. Sprüche und Bewegung sind einzeln abschaltbar. Im Meldungsverlauf steht immer alles. Es gibt nur noch einen, leicht sarkastischen Ton; die frühere Tonauswahl entfällt.

Die Filamentspule zeigt den Verbrauch im gewählten Zeitraum und dreht sich, solange ein Drucker arbeitet. „Bewegung reduzieren“ im Betriebssystem schaltet die Animationen ab.

## Wartung, Medaillen und Testdrucke

Über die Seitennavigation gelangst du zu Wartung, Medaillen, Vitrine, Jahresrückblick und Meldungen. In der Wartung kannst du alle eingerichteten Drucker ansehen oder einen einzelnen auswählen und erledigte Aufgaben bestätigen. Bei unbekannter Wartungshistorie wird kein Wartungsstand erfunden. „Ab heute zählen“ setzt für alle Aufgaben ohne Stand den heutigen Tag als Beginn. Jedes Bauteil hat seinen eigenen Abstand; das Modell von Bambu-Lab-Druckern erkennt itzStats selbst. Für unbekannte Modelle gelten allgemeine Empfehlungen.

Medaillen der Jahreskollektion tragen das Jahr, Monatsherausforderungen den Monat und das Jahr. Die ersten vier Stufen einer Reihe sind silbern, die höheren golden. Ein Tippen auf eine Medaille zeigt sie groß mit ihrer Freischaltregel. Über „Story teilen“ entsteht daraus ein Bild im Format 1080 × 1920 mit einem von zehn Farbverläufen als Hintergrund. Der Jahresrückblick zeigt dein Druckjahr als Folge solcher Bilder: Rechts oder links ins Bild tippen blättert, speichern lassen sie sich einzeln oder alle auf einmal.

Aufträge mit Fehler oder Abbruch lassen sich im Druckverlauf als Testdruck oder bewusst abgebrochen kennzeichnen. Dies ändert nur die persönliche Erfolgsquote, nicht den ursprünglichen Druckstatus oder die erfasste Zeit. Der Windows-Client im Servermodus zeigt die Serverdaten; Änderungen sind dort nur mit Verwaltungsschlüssel möglich, sonst in der Serveroberfläche.

Bei abgebrochenen Drucken auf Bambu Lab und Prusa zählt der geschätzte Verbrauch bis zum Abbruch in der Statistik mit: geplanter Verbrauch mal erreichter Fortschritt. Für Medaillen zählt er nicht, und im CSV-Export steht er nicht. Ältere Abbrüche auf Bambu-Druckern lassen sich im Druckverlauf mit „Datei erneut prüfen“ ergänzen. „Alle fehlenden prüfen“ oben im Druckverlauf macht das für alle Drucke ohne Verbrauch nacheinander, sobald der jeweilige Drucker frei ist. Nach einem Neustart von itzStats startest du die Prüfung bei Bedarf neu. Creality und Klipper zeigen bei Abbrüchen keinen Verbrauch.

Fehlt bei einem Bambu-Druck der Verbrauch, kannst du im Druckverlauf mit „Datei selbst auswählen“ einen früheren Druck desselben Druckers oder eine Datei auf dem Drucker zuordnen. Solche Drucke zählen nicht für Ranglisten. Aus einer verbundenen Windows-, macOS- oder Linux-App geht das mit einem Verwaltungsschlüssel, App und Server brauchen dafür mindestens 0.9.3.

Die täglichen lokalen Datenbanksicherungen behalten sieben Stände. Unter Einstellungen → Backup lässt sich zusätzlich eine passwortgeschützte Datei mit allen Daten speichern und auf jedem itzStats wiederherstellen, auch für den Umzug von oder zu Windows, macOS, Linux, NAS, Raspberry Pi oder Android. Vor dem Wiederherstellen legt die App eine Sicherheitskopie im Ordner `Backups` an.

## Updates

Bei einer neuen Version in diesem Repository erscheint ein Update in Home Assistant. Updates derselben Repository-Installation behalten den privaten Datenbereich. Vor Beta-Updates Backups erstellen.

## Bekannte Grenzen

Der Collector muss zur Erfassung laufen. Keine automatische Rekonstruktion verpasster Drucke. Unterstützte Verbrauchsdaten hängen von Druckermodell, Firmware und Dateispeicher ab. Die Beta wird automatisiert getestet und wurde bereits auf Home Assistant OS im Praxistest eingesetzt. Modell- und firmwareabhängige Funktionen, insbesondere Prusa-USB-Dateizugriff und Moonraker, benötigen weitere Hardwaretests. 
