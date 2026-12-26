# Einrichtung

1. App starten und in der Seitenleiste öffnen.
2. Drucker mit lokaler IP, Seriennummer und LAN-Zugangscode hinzufügen. LAN-Only ist nicht generell erforderlich.
3. Am Drucker die Option zum Speichern gesendeter Druckdateien aktivieren, sofern verfügbar. Je nach Modell wird eine SD-Karte oder USB-Speicher benötigt. Verbrauchswerte aus 3MF sind Schätzungen; fehlende Daten werden nicht als Null gewertet.
4. App bei Bedarf automatisch starten lassen. Die Statistik bleibt auf Home Assistant.

## PrusaLink (Beta)

Prusa XL und CORE ONE können mit derselben App manuell verbunden werden. Die Unterstützung ist experimentell und noch nicht an realen Druckern bestätigt. Im Druckermenü unter Netzwerk / PrusaLink die lokale IP-Adresse und den API-Schlüssel nachsehen. In itzStats: Drucker → Manuell hinzufügen → Prusa (Beta). Name, IP und API-Schlüssel eingeben, Verbindung testen. Nur GET-Anfragen an die lokale PrusaLink-API; kein Cloudkonto erforderlich. HTTP im lokalen Netz ist unverschlüsselt, kein Portforwarding.

Für den ersten Test in PrusaSlicer den binären G-Code deaktivieren und eine normale .gcode-Datei über PrusaLink zum Drucker senden. PrusaLink muss die zum aktuellen Auftrag gehörende Datei zum Download bereitstellen. Dateien bis 64 MiB mit passenden Filamentwerten werden unterstützt. BGCODE wird noch nicht ausgewertet. Fehlende Materialdaten werden als unbekannt angezeigt, nicht als Null. Druckzeit wird nur während der Beobachtung erfasst. Nachträgliche Dateizuordnung und der ältere Windows-Transfer-Helfer für Prusa sind noch nicht unterstützt. Windows im Servermodus verwendet die Statistik der Home-Assistant-App; Windows lokal unterstützt Prusa ab 0.5.0; NAS vorerst Bambu-spezifisch.

## Moonraker / Klipper (Beta)

Moonraker / Klipper (Beta): Snapmaker U1 und andere Drucker mit erreichbarer Moonraker-API und aktivierter Druckhistorie. Drucker → Manuell hinzufügen → Moonraker / Klipper, Name, IPv4, Port (normalerweise 7125) und optional API-Schlüssel. Die App liest die Historie lokal ab Einrichtung; aufgezeichnete Drucke können nach einem Neustart nachgeladen werden. Bereits abgeschlossene ältere Drucke werden nicht importiert. Länge laut Moonraker (ggf. Slicer-Plandaten), Gewicht laut Slicer, soweit vorhanden. Mehrfarbwerte werden als Gesamtsumme angezeigt, keine erfundene Einzelspulenzuordnung. Hardwaretests stehen noch aus; je nach Firmware und Modell können Port, Authentifizierung und Funktionen abweichen. HTTP nur im privaten Netz, kein Portforwarding.

## Umzug aus der lokalen itzStats-App

Die Repository-App ist eine getrennte Installation. Ein identischer Name bedeutet nicht, dass die alte Datenbank automatisch übernommen wird.

1. Vollständiges Home-Assistant-Backup der **alten** itzStats-App anlegen. Nicht deinstallieren.
2. Die alte lokale App ggf. mit dem lokalen Umzugspaket auf 0.4.0-ha-beta1 aktualisieren (über Samba, Dateien ersetzen, keine Deinstallation).
3. Möglichst alle Drucke fertigstellen und keine weiteren starten. In der alten App Einstellungen → Daten sichern / Umzug öffnen. Verschlüsselte Sicherung erstellen, Schlüssel getrennt vom Download aufbewahren. Download auf dem PC prüfen.
4. Alte lokale App stoppen und Autostart deaktivieren. Altes Datenverzeichnis behalten. Erst jetzt die Repository-App installieren bzw. starten. Keine doppelte Erfassung.
5. In der neuen App Einstellungen → Daten übernehmen öffnen. Transferdatei und Schlüssel eingeben, Transfer prüfen. Drucker- und Auftragsanzahl kontrollieren, danach übernehmen.
6. Verlauf, Drucker, Medaillen und Meldungen kontrollieren. Die App übernimmt die einschlägigen Datenbanktabellen, inklusive Druckerzugängen, Cache-Metadaten und Erinnerungseinstellungen. Die Datenbanken werden nicht zusammengemischt. Vorhandene Zieldaten werden nur nach ausdrücklicher Bestätigung ersetzt.
7. Wenn Windows verbunden war: alten Port 8766 an der alten App deaktivieren, an der neuen aktivieren, App neu starten. In der neuen App Einstellungen → Windows verbinden: neuen Verbindungsschlüssel kopieren, in Windows erneut koppeln. Der TLS-Schlüssel wird absichtlich nicht exportiert.
8. Falls Buddy-Automation verwendet wurde, die bestehende notify_webhook_id in die Konfiguration der neuen App übertragen. HA-Optionen und Netzwerkports werden nicht exportiert.

Beim Fehler neue App stoppen und alte App wieder starten (ggf. Port 8766 zurücksetzen). Das geht nur verlustfrei für die Statistik vor dem Umzug; später neu erfasste Aufträge werden nicht automatisch zurückübertragen. Erst nach erfolgreichem Test alte App und Transferdatei nach eigenem Ermessen aufräumen. Transferdatei samt Schlüssel ist vertraulich, niemals auf GitHub ablegen.

## Windows

itzStats 0.4.0: Einstellungen → Datenquelle ändern → Home Assistant / NAS. In der App-Konfiguration von Home Assistant Port 8766/tcp auf 8766 stellen, speichern, neu starten. Private IP und itz1-Verbindungsschlüssel aus Einstellungen → Windows verbinden eingeben. Kein Router-Portforwarding. Windows bleibt im Server-Modus lesend.

## Updates

Bei einer neuen Version in diesem Repository erscheint ein Update in Home Assistant. Updates derselben Repository-Installation behalten den privaten Datenbereich. Vor Beta-Updates Backups erstellen.

## Bekannte Grenzen

Der Collector muss zur Erfassung laufen. Keine automatische Rekonstruktion verpasster Drucke. Unterstützte Verbrauchsdaten hängen von Druckermodell, Firmware und Dateispeicher ab. Die Beta wurde lokal automatisiert getestet, tatsächliche Installation des GitHub-Pakets auf Home Assistant OS steht aus. 
