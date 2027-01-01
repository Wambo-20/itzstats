# Drucker mit itzStats verbinden

Hier findest du alles, was du für die erste Verbindung brauchst. Du musst kein IT-Profi sein.

## 1. Vor dem Start

Ab Version 0.9.0 zeigt itzStats beim Hinzufügen für jede Marke eine Checkliste zum Abhaken. Unter **Drucker** kommst du mit **Checkliste** jederzeit zurück, solange der Filamentverbrauch noch nicht eingerichtet ist.

- Schalte den Drucker ein und verbinde ihn mit deinem Heimnetz.
- itzStats muss im selben erreichbaren Netzwerk laufen. Bei Windows im lokalen Modus ist das dein PC. Bei Home Assistant oder NAS ist es der Server. Ein Handy im gleichen WLAN allein reicht nicht aus, wenn der Server den Drucker nicht erreichen kann.
- Ein Gast-WLAN oder eine WLAN-Client-Isolierung kann die Verbindung verhindern.
- Wenn du den Windows-Client an Home Assistant oder NAS gekoppelt hast, richte Drucker am einfachsten **direkt auf dem Server** ein. Aus Windows geht es auch, wenn du den Client mit einem Verwaltungsschlüssel verbunden hast. Die Statistik übernimmt der Windows-Client automatisch.

## 2. Bambu Lab (A1, P1S, X1C, P3C, H3C und weitere)

Für Bambu brauchst du drei Informationen: **IP-Adresse**, **Seriennummer** und **achtstelligen Zugangscode**. Du findest sie am Display des Druckers. Der Zugangscode ist *nicht* dein Bambu-Konto-Passwort, WLAN-Passwort, QR-Code oder ein Prusa-API-Schlüssel.

### Wo finde ich den Zugangscode?

| Drucker | Am Display öffnen |
| --- | --- |
| A1 / A1 mini / A2L | Einstellungen (Zahnrad) → zur Seite **Nur-LAN-Modus / LAN Only Mode** blättern; bei anderer Firmware unter Netzwerk |
| P1P / P1S | Einstellungen (Zahnrad) → WLAN / Netzwerk |
| X1 / X1 Carbon / X1E | Einstellungen → Netzwerk; je nach Firmware auch unter Allgemein oder Nur-LAN |
| P2S / P3C / X2D / H2-Serie / H3C | Einstellungen → Nur-LAN / LAN-Modus, alternativ Netzwerk |

Suche dort nach **Zugangscode / Access Code**. Die genaue Position und Beschriftung können mit der Firmware variieren. Du musst nicht in den LAN-Only-Modus wechseln, solange der Drucker den für itzStats benötigten lokalen Zugriff bereits erlaubt. Lass den Modus zunächst aus, damit Bambu Handy und die Cloud-Verbindung weiterhin funktionieren. Wenn ein Code fehlt oder die Firmware lokalen Zugriff einschränkt, siehe die Herstellerinformationen; den Modus nicht blind umstellen.

Die IP-Adresse steht gewöhnlich im WLAN- oder Netzwerkmenü (beispielsweise `192.168.178.42`). Die Seriennummer / SN findest du in den Geräteinformationen (bei manchen Modellen auf derselben Seite oder auf dem Typenschild). Notiere die **vollständige** Seriennummer. Verwechsle sie nicht mit der Seriennummer des AMS.

### Drucker in itzStats hinzufügen

1. Starte itzStats.
2. Klicke oben rechts auf **Drucker +** bzw. **Drucker (…/…) +**.
3. Klicke auf **Bambu Lab im Netzwerk suchen**.
4. Wähle deinen Drucker aus. IP und Seriennummer werden aus der gefundenen Geräteantwort übernommen; vergleiche sie zur Sicherheit mit dem Display.
5. Trage den Zugangscode ein und klicke **Verbindung testen und speichern**.

**Nichts gefunden?** Kein Problem. Klicke **Manuell hinzufügen**, dann **Bambu Lab**. Gib die Informationen direkt ein:

| Feld in itzStats | Was du einträgst |
| --- | --- |
| Name | Frei wählbar, z. B. „Mein P1S“ |
| Lokale IP-Adresse | Die IPv4 des Druckers, z. B. `192.168.178.42`, ohne `http://` oder Port |
| Seriennummer | Vollständige Drucker-SN aus den Geräteinformationen |
| Zugangscode am Drucker | Genau die angezeigten acht Zeichen, Groß- und Kleinschreibung beachten |

Der Drucker sollte anschließend in der Liste erscheinen. Ein grüner Status bedeutet, dass er erreichbar ist. Wenn er druckt, wird auch der Fortschritt angezeigt.

### Der Drucker druckt, aber Gramm und Meter fehlen

Der Druckstatus und der Dateizugriff sind zwei verschiedene Dinge. itzStats kann die Druckzeit erfassen, auch wenn die geslicte Datei nicht erreichbar ist.

- Auf unterstützten Bambu-Modellen die Option **Gesendete Dateien auf externem Speicher speichern** (sinngemäß „Save sent files to external storage“) im Druckermenü suchen und aktivieren, wenn sie verfügbar ist.
- Bei Modellen mit microSD oder USB-Massenspeicher ein geeignetes, vom Drucker erkanntes Medium einsetzen. Manche Modelle stellen Dateien auch aus ihrem eigenen Cache bereit.
- Die Änderung wirkt vor allem für nachfolgende Drucke. Einen kleinen neuen Druck starten und vollständig beenden.
- Im Druckverlauf bei älteren Aufträgen **Datei erneut prüfen** verwenden. Die eindeutige Originaldatei muss noch verfügbar sein. Findet itzStats sie nicht, hilft **Datei selbst auswählen**: Dort stehen frühere Drucke mit ähnlicher Dauer und die Dateien auf dem Drucker. Nur zuordnen, was wirklich gedruckt wurde.

Wenn die aktuelle Firmware Dateizugriffe verhindert, kann itzStats keine zuverlässigen Verbrauchswerte aus dem Nichts ableiten. Die App kennzeichnet fehlende Daten, statt sie zu erfinden.

## 3. PrusaLink (Beta)

Für Prusa XL und CORE ONE, experimentell auf allen Plattformen.

1. Am Drucker **Einstellungen → Netzwerk** öffnen und die lokale IPv4 notieren.
2. **Netzwerk → PrusaLink** öffnen. Dort den aktuellen **API-Schlüssel** bzw. das PrusaLink-Passwort notieren. Es ist nicht dein Prusa-Connect-Passwort.
3. In itzStats **Drucker + → Manuell hinzufügen → Prusa (Beta)** auswählen.
4. Einen Namen, die lokale IPv4 und den API-Schlüssel eintragen.
5. **Verbindung testen und speichern** drücken. Die Seriennummer liest itzStats selbst aus.

Die Druckdaten kommen aus der lokalen PrusaLink-API. Materialwerte werden, soweit zugänglich, aus G-Code oder BGCODE gelesen. Dateizugriff und Verbrauchserfassung hängen von Firmware und Originaldatei ab. Lokaler HTTP-Zugriff ist nicht verschlüsselt; nur im vertrauenswürdigen Heimnetz nutzen.

## 4. Moonraker / Klipper (Beta)

Für Drucker mit **wirklich erreichbarer Moonraker-API und aktiver Druckhistorie**. Diese Option gibt es derzeit unter Windows, macOS, Linux und Home Assistant, nicht auf NAS, Raspberry Pi und Android. Sie bedeutet nicht, dass jeder Drucker mit einer angepassten Klipper-Firmware unterstützt wird.

1. IP des Druckers ermitteln.
2. Im Browser im selben Heimnetz `http://<drucker-ip>:7125/server/info` aufrufen. Wenn der Drucker eine Authentifizierung verlangt, den für Moonraker vorgesehenen API-Schlüssel bereithalten. Port 7125 ist nur der Standard; bei deinem Modell kann er abweichen.
3. In itzStats **Drucker + → Manuell hinzufügen → Moonraker / Klipper (Beta)** wählen.
4. Name, IP, Port und nur falls erforderlich den Moonraker-API-Schlüssel eintragen.
5. **Verbindung testen und speichern**. itzStats prüft dabei auch, ob die Druckhistorie zugänglich ist.

Keine API-Schlüssel anderer Hersteller ausprobieren. Ist die Moonraker-Historie nicht erreichbar, kann die aktuelle Beta den Drucker auf diesem Weg nicht einbinden.

## 5. Creality (Beta)

Drucker mit der Originalsoftware von Creality (Creality OS) lassen sich ab 0.7.4 direkt in itzStats einrichten, auf allen Plattformen.

- **Getestet:** K2 Combo
- **Experimentell:** K1, Hi, Ender-3 V3, V3 KE, V3 Plus und weitere K2-Modelle. Hier fehlt noch ein Test am echten Drucker.
- **Nicht möglich:** Ender-3 V3 SE ohne Netzwerk-Erweiterung, weil er im Heimnetz nicht erreichbar ist.

1. Gib dem Drucker im Router eine feste IP-Adresse und notiere sie. Ändert sie sich später, musst du den Drucker neu hinzufügen.
2. In itzStats **Drucker + → Manuell hinzufügen → Creality (Beta)** wählen.
3. Namen und IP-Adresse eintragen und **Verbindung testen und speichern** drücken. Ein Zugangscode oder Cloudkonto ist nicht nötig, Root auch nicht.

itzStats fragt nur den Status im Heimnetz ab (Port 9999) und steuert den Drucker nicht. Erfasst werden Fortschritt, Druckzeit und die gemeldete Filamentlänge. Im Praxistest wich der Verbrauch minimal ab. **Gewicht, Material, Farbe und Slicerzeit** übernimmt itzStats aus den Angaben zur Druckdatei, wenn der Drucker sie herausgibt (experimentell, mit einem echten Drucker noch nicht geprüft). Fehlt eine Angabe, bleibt sie leer. Drucke, die laufen, während itzStats aus ist, fehlen; ältere Drucke werden nicht importiert. Keine Portfreigabe ins Internet einrichten.

## 6. Anycubic Kobra S1 und andere Anycubic-Drucker

itzStats unterstützt keine Anycubic-Drucker, auch nicht den Kobra S1. Technisch hatten wir einen Weg geprüft und Anycubic im Dezember 2026 um Erlaubnis gefragt. Die Antwort war eine Absage:

- Es gibt dort keine offizielle Schnittstelle und kein Entwicklerprogramm für Apps von Drittanbietern.
- Nach Auskunft von Anycubic darf itzStats die Druckdaten weder aus der Anycubic Cloud noch über den lokalen LAN-Modus auslesen.
- Anycubic kann nicht ausschließen, dass ein solcher Zugriff Folgen für Konto oder Drucker hat.

Ohne diese Erlaubnis bauen wir keine Anbindung, denn das Risiko läge bei euch und euren Druckern. Falls Anycubic später eine offizielle Schnittstelle anbietet, prüfen wir das Thema neu.

## 7. Wenn etwas nicht funktioniert

| Problem | Prüfen |
| --- | --- |
| Drucker wird nicht gefunden | Ist er eingeschaltet? Gleicher Netzwerkbereich? Gast-WLAN? Manuell hinzufügen. |
| „Der Drucker antwortet nicht“ | IP-Adresse am Display vergleichen. Sind itzStats und Drucker im selben WLAN oder Netzwerk? VPN testweise ausschalten, Firewall prüfen. |
| „Der Zugangscode stimmt nicht“ | Code neu am Display ablesen. Er kann sich ändern, zum Beispiel wenn du ihn am Drucker neu erzeugst. |
| „Der Drucker hat einen anderen Geräteschlüssel“ | Erst die IP-Adresse vergleichen. Stimmt sie, den Drucker in itzStats entfernen und neu hinzufügen. Die Drucke bleiben erhalten. |
| Zugriff wird verweigert | Richtiger Hersteller gewählt? Aktueller Code vom Drucker? IP und Seriennummer genau geprüft? |
| Drucker war verbunden und ist jetzt offline | IP kann sich geändert haben. Im Router ggf. eine feste DHCP-Zuordnung für den Drucker einrichten. |
| Druckzeit da, Filament fehlt | Geslicte Originaldatei bzw. Speicheroptionen prüfen. Fehlender Verbrauch ist kein Beweis für einen fehlgeschlagenen Druck. |
| Windows kann Drucker nicht verwalten | Im Servermodus den Drucker auf Home Assistant oder NAS verwalten oder Windows mit einem Verwaltungsschlüssel verbinden. |
| Drucke fehlen nach Standby | Die Windows-App kann im echten Standby oder bei ausgeschaltetem PC nicht live erfassen. Für 24/7 den Serverbetrieb nutzen. |

Wenn du weiterhin Probleme hast, nutze ab Version 0.8.0 **Einstellungen → Problem melden**: itzStats legt die nötigen Angaben selbst dazu. Oder [melde dich auf GitHub](https://github.com/Wambo-20/itzstats/issues). Nenne Druckermodell, Firmware, itzStats-Version, Betriebsart (Windows lokal, NAS oder Home Assistant) und die genaue Fehlermeldung. Screenshots bitte ohne IP, Seriennummer, Zugangscode, API-Schlüssel oder Verbindungsschlüssel.

## Weitere Informationen

- [Bambu: Fundort des Zugangscodes nach Modellen (Bambu Bar)](https://bambubar.app/de/guides/bambu-lab-access-code)
- [Bambu: bebilderte Menüanleitung (Polar Cloud)](https://polar3d.exceedlms.com/student/activity/2195356-find-your-bambu-lab-printer-s-ip-address)
- [Bambu Lab: Netzwerkports (Hersteller)](https://wiki.bambulab.com/en/general/printer-network-ports)
- [Prusa: PrusaLink und Prusa Connect (Hersteller)](https://help.prusa3d.com/category/prusa-connect-prusalink_1636)
- [Moonraker: API-Dokumentation](https://moonraker.readthedocs.io/en/latest/web_api/)
