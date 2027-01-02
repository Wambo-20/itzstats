## 0.9.8-ha-beta1

- **Alle fehlenden prüfen:** Oben im Druckverlauf gibt es jetzt einen Knopf, der die Druckdateien aller Drucke ohne Verbrauch noch einmal liest. Das läuft im Hintergrund, einen Druck nach dem anderen und immer dann, wenn der jeweilige Drucker frei ist. Am Ende steht dort, wie viele Drucke ergänzt wurden und warum es bei den übrigen nicht ging. Drucke mit Verbrauch bleiben unverändert. Gefunden wird nur, was noch auf dem Drucker oder als Slicer-Datei auf dem Computer liegt. Das gilt für Bambu Lab und Prusa. Creality und Klipper liefern nachträglich nichts.
- **itzStats Online:** Ergänzte Werte gehen automatisch auch an itzStats Online, wenn du es verbunden hast. In den Monats-Ranglisten zählen dabei Drucke, die im laufenden Monat begonnen haben.
- Mit echten Druckern ist das noch nicht geprüft. Rückmeldungen sind willkommen.

## 0.9.7-ha-beta1

- **Filament schon während des Drucks:** Beim laufenden Druck steht jetzt, wie viel Filament laut Druckdatei geplant ist und dass itzStats die Datei erkannt hat. Du siehst es beim Drucker und im Druckverlauf. Findet itzStats die Datei noch nicht, steht kurz dabei, warum. Gezählt wird weiterhin erst nach dem Druckende.
- **Filamentverbrauch bei Bambu Lab leichter einrichten:** Beim Hinzufügen stehen jetzt zwei deutlich markierte Punkte, ohne die kein Filament zählt: Im Drucker steckt ein USB-Stick oder eine microSD-Karte, und „Gesendete Dateien auf externem Speicher speichern“ ist am Drucker eingeschaltet. Dabei steht, welches Modell welchen Speicher nutzt. Fehlt der Verbrauch, weist itzStats beim Drucker auf genau diese beiden Punkte hin.
- **Neue geheime Medaillen:** 30 neue geheime Medaillen warten darauf, entdeckt zu werden. Es zählen Drucke ab diesem Update. Ist itzStats Online verbunden, meldet itzStats dort nur, welche davon du erhalten hast und wann.
- Mit echten Druckern ist das noch nicht geprüft. Rückmeldungen sind willkommen.

## 0.9.6-ha-beta1

- **Kurze Aussetzer stören die Zeitmessung nicht mehr:** Bei Prusa reichte bisher eine einzige Abfrage ohne Antwort, und der Druck galt als „Zeitmessung unvollständig“. Jetzt gilt für alle Druckermarken: Ist die Verbindung nicht länger als zweieinhalb Minuten weg, zählt die Zeit weiter.
- **Längere Aussetzer bei Prusa und Creality:** War itzStats länger weg, zum Beispiel bei einem Neustart, übernimmt es die Laufzeit, die der Drucker selbst meldet. Das geht nur, wenn sicher noch derselbe Druck läuft. Bambu Lab meldet keine eigene Laufzeit, dort bleibt nach längeren Aussetzern der Hinweis. Klipper war nicht betroffen.
- **Schon gemachte Drucke:** Steht dort „Zeitmessung unvollständig“, obwohl höchstens zweieinhalb Minuten fehlen und die Zeit zur Druckdatei passt, nimmt itzStats den Hinweis nach dem Update zurück. Der Druck zählt dann normal, auch in itzStats Online. Verpasst itzStats das Ende eines Drucks, zählt er weiterhin nicht als vollständig.
- **Sehr lange Projektnamen bei Bambu Lab:** Bambu Studio kürzt Namen über 100 Zeichen und hängt drei Punkte an. Solche Dateien fand itzStats nicht, der Verbrauch fehlte. Das klappt jetzt. Für Drucke der letzten 31 Tage liest itzStats den Verbrauch nach, wenn die Datei noch auf dem Drucker liegt.
- **Abgleich auf Zuruf:** Tippst du in itzStats Online auf „Jetzt synchronisieren“, überträgt itzStats zu Hause kurz darauf, was noch fehlt. Dafür fragt es regelmäßig beim Server nach, ohne Druckdaten mitzuschicken. Ohne Online-Verbindung ändert sich nichts.
- **Update-Hinweis:** itzStats sucht jetzt alle 6 statt alle 12 Stunden nach einer neuen Version und erinnert bis zu viermal am Tag daran, bis sie installiert ist.
- **Buddy an besonderen Tagen:** Buddy erzählt an Feiertagen und besonderen Tagen, was dahintersteckt. Damit du alle Texte des Tages siehst, verteilt er sie über den Tag, abwechselnd mit normalen Sprüchen. Abschaltbar in den Buddy-Einstellungen unter Festtage.
- **Neue geheime Medaillen:** Es gibt neue geheime Medaillen zu entdecken. Es zählen Drucke ab dem 2. Januar 2027.
- **Meldungen nur einmal:** Ist itzStats in mehreren Fenstern oder auf mehreren Geräten offen, erscheint eine Meldung nur dort, wo du gerade bist. Einmal weggeklickt oder gelesen, ist sie überall weg. Das gilt für alle, die auf dieselbe itzStats-Installation zugreifen und sie auch verwalten dürfen.
- **Buddy wiederholt sich nicht mehr:** Derselbe Spruch kommt frühestens nach einer Woche wieder. Zuerst nimmt Buddy Sprüche, die du noch nicht gehört hast.
- **Viele neue Buddy-Sprüche:** Aus 140 Sprüchen sind 922 geworden. 100 davon passen immer, der Rest richtet sich nach Uhrzeit, Wochentag, Fortschritt, Material und Ergebnis.
- Mit echten Druckern ist das noch nicht geprüft. Rückmeldungen sind willkommen.

## 0.9.5-ha-beta1

- **Hilfe:** Unter Einstellungen → Hilfe öffnet sich jetzt eine Seite mit Antworten auf häufige Fragen, zum Beispiel zum Verbinden oder wenn der Filamentverbrauch fehlt. Sie öffnet sich in deinem Browser und braucht kein Konto.
- **Links in den Apps:** Auf Mac, Linux und Android ließ sich der Link zu itzStats Online in der Anleitung nicht antippen. Jetzt öffnet er sich im Browser.
- **Bambu Lab verbinden:** Klappt es nicht, sagt itzStats jetzt, woran es liegt: Der Drucker antwortet nicht, der Zugangscode stimmt nicht oder der Drucker hat einen neuen Geräteschlüssel. Derselbe Grund steht auch beim Drucker und in „Problem melden“.

## 0.9.4-ha-beta1

- **Mit itzStats Online verbinden:** Unter Einstellungen → itzStats Online steht jetzt Schritt für Schritt, wie es geht, mit dem richtigen Weg und einem Vorschlag für den Gerätenamen. Bisher stand dort ein Weg, den es in itzStats Online nicht mehr gibt.
- **Verständliche Meldungen:** Passt der Schlüssel nicht, steht dort jetzt, was zu tun ist, statt nur „HTTP 401“.
- Die Knöpfe heißen jetzt „Verbinden“ und „Verbindung trennen“, genau wie in itzStats Online.

## 0.9.3-ha-beta1

- **Teilen am PC und Mac:** „Story teilen“ blieb in den Apps für Windows, macOS und Linux bei „Deine Medaille wird vorbereitet“ stehen, und der Jahresrückblick öffnete sich nicht. Beides funktioniert wieder.
- **Fehlender Verbrauch bei Bambu Lab:** Findet itzStats die Druckdatei nicht von selbst, gibt es im Druckverlauf jetzt „Datei selbst auswählen“. Oben stehen frühere Drucke desselben Druckers mit ähnlicher Dauer, darunter die Dateien auf dem Drucker. Vor dem Zuordnen siehst du den Verbrauch. Solche Drucke zählen nicht für Ranglisten.
- **Abgebrochene Drucke zählen beim Verbrauch mit:** Bei Bambu Lab und Prusa rechnet itzStats den geplanten Verbrauch bis zum Abbruch in die Statistik ein. Das ist eine Schätzung, für Medaillen zählt sie nicht. Bei älteren Abbrüchen auf einem Bambu-Drucker holst du den Wert im Druckverlauf mit „Datei erneut prüfen“ nach. Creality- und Klipper-Abbrüche zeigen weiter keinen Verbrauch.
- **Projekte mit mehreren Platten (Bambu Lab):** itzStats merkt sich die gedruckte Platte jetzt zuverlässiger. Bisher konnte ein anderer Steuerbefehl die Nummer überschreiben, dann fehlte der Verbrauch.
- **App mit einem Server verbunden:** Damit „Datei selbst auswählen“ dort funktioniert, braucht auch der Server (Home Assistant, NAS oder Hub) diese Version.
- Mit echten Druckern ist das alles noch nicht geprüft. Rückmeldungen sind willkommen.

## 0.9.2-ha-beta1

- **Marathondruck im Lebenswerk:** Jede Stufe will jetzt einzeln verdient werden. Ein Druck zählt nur noch für die höchste Stufe, die er erreicht: Ein Druck von 120 Stunden bringt die 120er-Medaille, aber nicht mehr alle kleineren dazu. Das gilt für Drucke ab dem 15. Januar 2027, schon verdiente Medaillen bleiben. In der Jahreskollektion bleibt alles wie bisher.
- **Alle Medaillen auf einen Blick:** Wie viele Medaillen du insgesamt gesammelt hast, steht jetzt neben der Druckserie auf der Übersicht und groß über deiner Sammlung. Am Handy steht die Zahl beim Medaillensymbol in der Leiste.
- **Filamentverbrauch bei Bambu Lab:** Enthält der Name eines Drucks Zeichen wie „/“, „:“ oder „&“, findet itzStats die passende Druckdatei jetzt zuverlässiger. Das betrifft vor allem Drucke vom Handy, bei denen der Verbrauch fehlte. Mit einem echten Drucker ist das noch nicht geprüft.
- **itzStats Online (optional):** Offizielle Pakete weisen sich beim Abgleich jetzt als solche aus. Der Server kann damit Programme ablehnen, die jemand verändert hat. Das ist eine Hürde und kein sicherer Schutz. Zu Hause ändert sich nichts, auch selbst gebaute Fassungen zeichnen weiter alles auf.
- **Texte:** Anleitungen, Datenschutz und Sicherheitshinweise auf GitHub sind durchgesehen, Veraltetes und Widersprüchliches ist berichtigt.

## 0.9.1-ha-beta1

- **Medaillen der gemeinsamen Reise:** Wer in itzStats Online an der gemeinsamen Reise teilnimmt und eine Etappe schafft, bekommt die Medaille jetzt auch hier, mit Meldung, Platz in der Vitrine und Story-Bild. Vorher ist davon nichts zu sehen. Dafür muss itzStats mit itzStats Online verbunden sein. Übertragen wird dadurch nichts Zusätzliches.
- **Medaillen ohne festen Lichtstreifen:** Der feste Streifen ist aus allen Medaillen verschwunden. Am PC wandert dafür ein feiner Glanzstreifen mit der Maus. Im Story-Bild ist er fest eingezeichnet.

## 0.9.0-ha-beta1

**Drucker einrichten**

- Beim Hinzufügen eines Druckers gibt es jetzt für jede Marke eine Checkliste zum Abhaken. Bei Bambu Lab und Prusa führt sie auch zum Filamentverbrauch. Was itzStats selbst erkennt, hakt es selbst ab.
- Fehlt der Verbrauch noch, steht am Drucker „Filamentverbrauch noch nicht eingerichtet“. Von dort und aus dem Druckverlauf geht es direkt zurück zur Checkliste.
- **Creality (experimentell):** itzStats fragt den Drucker jetzt nach den Angaben zur Druckdatei. Gibt er sie heraus, erscheinen bei neuen Drucken auch Slicerzeit, Gewicht, Material und Farbe. Mit einem echten Drucker ist das noch nicht geprüft. Fehlt eine Angabe, bleibt alles wie bisher.

**Druckverlauf und Medaillen**

- Zeiten stehen jetzt so da, wie man sie liest: „1 Std. 12 Min.“ statt „72,9 min“. Angefangene Minuten werden abgerundet.
- Marathondruck: Statt eines Balkens steht dort dein längster Druck. Es zählt ja nur ein Druck am Stück.
- Geheime Medaille „Schnapszahl“: Es zählt jetzt die Slicerzeit, weil die erfasste Zeit dafür nicht genau genug ist. Für Drucke bis zum 14. Januar 2027 gilt die erfasste Zeit zusätzlich, damit niemand seine Medaille verliert.

**Buddy**

- 98 neue Sprüche. Buddy achtet jetzt auf Uhrzeit, Wochentag, Fortschritt, Restzeit, Material und Ergebnis: Ins Bett schickt er dich nur noch, wenn abends wirklich ein langer Druck läuft.
- Ein Spruch kommt erst wieder, wenn alle anderen passenden dran waren.

**NAS / Docker und Hub**

- Eigene Anmeldeseite statt des Browserfensters, mit „Angemeldet bleiben“ und „Abmelden“ in den Einstellungen. Die Sperre nach falschen Passwörtern gilt dort genauso. Die bisherige Anmeldung per Basic Auth geht für Skripte weiter.
- NAS / Docker: Der Benutzername ist mit `ITZSTATS_USER` frei wählbar. Ohne Einstellung bleibt es bei `itzstats`.

**Android**

- Storybilder und Bilder aus dem Jahresrückblick lassen sich wieder speichern. Sie landen in der Galerie im Album itzStats. Bisher meldete die App einen Download, der nie ankam.
- Neu: Bilder direkt teilen, zum Beispiel mit Instagram oder WhatsApp. Den Knopf gibt es auch im Browser, wenn er das Teilen von Bildern unterstützt.
- Neu und ausgeschaltet, bis du es einschaltest: „Auf anderen Geräten im WLAN öffnen“. Per QR-Code sehen andere Geräte im selben WLAN deine Statistik. Sie können nichts ändern und sehen keine IP-Adressen und Seriennummern. Ausschalten sperrt sie wieder. Die Verbindung ist nicht verschlüsselt, also nur im eigenen WLAN nutzen und keinen Port ins Internet freigeben.

## 0.8.0-ha-beta1

**Medaillen und Jahresrückblick**

- **Jahresrückblick als Bilderfolge:** Dein Druckjahr zum Durchtippen, mit Druckzeit, Filament, stärkstem Monat, Drucktagen, Farben, Medaillen und einer Zusammenfassung auf einem Bild. Einzeln oder alle auf einmal speichern, bunt gemischt oder in einem Farbverlauf deiner Wahl.
- Medaillen teilen: Das Story-Bild ist neu gestaltet, mit zehn Farbverläufen zur Auswahl. Der erste passt sich der Farbe der Medaille an, itzStats merkt sich die Auswahl.
- Medaillen teilen: Dein Name steht jetzt groß auf dem Bild, itzStats etwas kleiner darunter.
- Das Logo im Story-Bild ist einfarbig und auf jedem Hintergrund gut zu sehen. Alles sitzt mittig und in dem Bereich, den Instagram nicht mit eigenen Knöpfen verdeckt.

**Home Assistant**

- itzStats lässt sich jetzt von allen Benutzern deines Home Assistant öffnen. Administratoren verwalten alles wie bisher, alle anderen können nur ansehen. IP-Adressen und Seriennummern sehen sie nicht.
- Dafür ist der Home Assistant Supervisor ab 2026.12.0 nötig. Ist er älter, können vorübergehend alle nur ansehen, auch Administratoren. Die Aufzeichnung der Drucke läuft dabei weiter. Bitte vor dem Update nachsehen: in Home Assistant unter Einstellungen → Info.

**itzStats Online (optional)**

- Fertige Drucke kommen wenige Sekunden nach dem Ende an. Gibt es nichts Neues, meldet sich itzStats nur noch etwa alle fünf Minuten statt alle 30 Sekunden.
- Drucke mit unklarem Ende oder Lücke werden jetzt auch übertragen. Sie zählen zu Hause schon immer bei Anzahl und Druckzeit, online fehlten sie.
- Reißt die Verbindung unbemerkt ab, baut itzStats beim nächsten Versuch eine neue auf, statt an der alten hängen zu bleiben.
- In den Online-Einstellungen gibt es jetzt „Jetzt synchronisieren“, einen Hinweis bei lange ausgebliebenem Abgleich und den letzten Fehler mit Uhrzeit.
- Neu und ausgeschaltet, bis du es einschaltest: „Laufende Drucke live melden“. Dann zählt die Druckzeit online schon während des Drucks mit. Was dabei übertragen wird, steht in der Datenschutzerklärung.
- Mit jeder Übertragung wird die Versionsnummer von itzStats gesendet.

**Drucker, Sicherheit und Hilfe**

- Creality: Die Verbindung bleibt bestehen, auch wenn der Drucker gerade nichts zu tun hat. Vorher konnte itzStats im Leerlauf immer wieder kurz „offline“ anzeigen. Kurze Unterbrechungen werden still überbrückt.
- Creality: Weil der Drucker kein Gewicht meldet, zeigen Verbrauchsdiagramm, Druckverlauf und Details jetzt Meter statt leerer Werte.
- Moonraker / Klipper (Mainsail, Fluidd): Die Druckzeit läuft jetzt schon während des Drucks mit und nicht erst nach dem Ende.
- **NAS und Hub:** Die Passwortsperre ist strenger. Nach drei verschiedenen falschen Passwörtern ist die Anmeldung von diesem Gerät eine Minute gesperrt, nach dem nächsten falschen fünf Minuten, danach jeweils eine Stunde. Die Seite zeigt, wie lange es noch dauert. Andere Geräte und die Aufzeichnung der Drucke sind nicht betroffen.
- Neu unter Einstellungen: „Problem melden“. itzStats stellt Druckermodell, Version, Plattform und Verbindungsstatus zusammen, bei verbundenem Online auch den letzten Abgleich, ohne IP-Adressen, Seriennummern, Zugangscodes, Druckernamen und Dateinamen. Die Meldung lässt sich direkt senden, auch ohne Online-Konto, oder als Text kopieren.

## 0.7.4-ha-beta1

**Sicherheitsupdate: Bitte alle Geräte aktualisieren, vor allem NAS, Raspberry Pi Hub und Android.**

- **NAS und Hub:** Falsche Passwörter werden jetzt gebremst. Nach zehn verschiedenen falschen Passwörtern in einer Minute muss das Gerät, von dem sie kamen, eine Minute warten. So lässt sich ein Passwort nicht mehr durch schnelles Ausprobieren erraten.
- **Android:** Die App wird jetzt als fertige Version statt als Entwicklerversion gebaut. Gespeicherte Zugänge lassen sich dadurch nicht mehr so einfach per Kabel von einem entsperrten Handy auslesen. Das Update geht wie gewohnt über die vorhandene App, Daten und Drucker bleiben erhalten.
- **Alle Plattformen:** Die Netzwerk-Bausteine sind auf aktuellem Stand. Für ältere Drucker-Firmware bleiben die Verbindungsregeln gleich. Bitte nach dem Update kurz prüfen, ob alle Drucker verbunden sind.
- **Herstellung:** Die automatische Erstellung der Downloads auf GitHub ist besser gegen fremde Änderungen abgesichert.

**Neu**

- Creality-Drucker lassen sich jetzt direkt in itzStats einrichten, auf allen Plattformen: Drucker → Manuell hinzufügen → Creality (Beta). Nötig ist nur die IP-Adresse, kein Zugangscode und kein Cloudkonto.
- Getestet ist der Creality K2 Combo. K1, Hi, Ender-3 V3, V3 KE, V3 Plus und weitere K2-Modelle sind noch experimentell.
- Erfasst werden Druckzeit, Fortschritt und Filamentlänge. Gewicht, Material und Farbe meldet Creality nicht.
- Die getrennte Creality-Test-App für Windows entfällt. Drucke aus der Test-App werden nicht automatisch übernommen, der Drucker wird in itzStats neu hinzugefügt.
- Buddy wechselt seine Sprüche ab: Er merkt sich auch nach einem Neustart, was er zuletzt gesagt hat, und beginnt nicht mehr mit demselben Spruch.

## 0.7.3-ha-beta1

- Alle Medaillen sind neu gestaltet: polierte Emaille mit Metallrand in einem einheitlichen Stil und mit eigener Form je Kategorie. Die ersten vier Stufen sind silbern, alle höheren golden. Motive, Freischaltregeln und bereits erreichte Medaillen bleiben gleich.
- In die Medaillen der Jahreskollektion ist jetzt das Jahr eingelassen, in die Monatsherausforderungen Monat und Jahr. So lassen sich die Sammlungen verschiedener Jahre unterscheiden.
- Beim Freischalten und Öffnen einer Medaille huscht einmal Licht darüber, am PC folgt ein schwacher Schein der Maus. „Bewegung reduzieren“ im Betriebssystem schaltet das Lichthuschen ab.

## 0.7.2-ha-beta1

- Wartung: Jedes Bauteil hat jetzt seinen eigenen Abstand, zum Beispiel Lüfter jede Woche, Spindeln alle drei Monate und das Filamentmesser nach verbrauchtem Filament. Für Drucker von Bambu Lab gelten die Angaben des Herstellers für das jeweilige Modell; itzStats erkennt das Modell selbst.
- Wartung: neue, kompakte Ansicht. Fälliges steht oben, jede Zeile zeigt, wie viel noch bleibt, und Hinweise öffnen sich beim Antippen. „Ab heute zählen“ richtet alle Aufgaben eines Druckers auf einmal ein.
- Bereits bestätigte Wartungen bleiben erhalten, soweit es die Aufgabe beim eigenen Modell noch gibt.
- macOS: Nach einem Update soll das aktuelle itzStats-Logo als App-Symbol erscheinen und nicht mehr das alte Spulensymbol aus dem Zwischenspeicher des Macs. Beim Start setzt itzStats sein Symbol im Dock zusätzlich selbst.
- macOS: Der Download öffnet jetzt das übliche Installationsfenster. itzStats-Symbol auf „Programme“ ziehen, fertig.
- macOS: Das App-Symbol wird auch in sehr kleiner Darstellung richtig angezeigt.

## 0.7.1-ha-beta1

- Buddy bewegt sich: Er blinzelt, schaut dem Mauszeiger nach, reagiert auf Antippen und zeigt, ob gerade gedruckt wird, ein Druck fertig oder fehlgeschlagen ist, eine Medaille dazukam oder die Druckserie wackelt. „Bewegung reduzieren“ im Betriebssystem wird beachtet.
- Auf der Startseite ist Buddy größer und zeigt neue Meldungen kurz in einer Sprechblase aus Glas; ungelesene bleiben im Meldungsverlauf. In der Windows-App gilt das, solange das Fenster im Vordergrund ist; sonst meldet er sich wie bisher auf dem Desktop.
- Ab und zu macht Buddy eine trockene Bemerkung. Im Menü „Buddy“ abschaltbar.
- Die Auswahl „Ton der Meldungen“ entfällt: Buddy spricht überall denselben leicht sarkastischen Ton, auch wenn vorher „Sachlich“ oder „Ab 18“ gewählt war.
- Neues Menü „Buddy“ in den Einstellungen: Sprechblase in der Oberfläche und Buddy unten in der Ecke getrennt abschalten, Meldungen zu Medaillen, Druckserie, Monatsherausforderung und Wartung einzeln ein- und ausschalten, dazu Sprüche, Bewegung und je eine eigene Anzeigedauer für Oberfläche und Ecke.
- Die Filamentspule ist neu gezeichnet, schärfer, und ihr loses Ende führt zum Filamentverbrauch.
- Solange ein Drucker arbeitet, dreht sich die Filamentspule ruhig mit und ihr loses Ende schwingt sanft. „Bewegung reduzieren“ im Betriebssystem schaltet das ab.
- Schlägt die automatische Updateprüfung auf NAS, Raspberry Pi oder Home Assistant fehl, versucht itzStats es nach zehn Minuten erneut statt erst nach zwölf Stunden.
- Bei der Erfolgsquote auf der Startseite steht kein Zusatz „nicht gewertet“ mehr. Die Berechnung bleibt gleich.

## 0.7.0-ha-beta1

- Alle Plattformen werden aus einem gemeinsamen Core gebaut und tragen ab jetzt dieselbe Versionsnummer: Windows, macOS, Linux, Home Assistant, NAS, Raspberry Pi Hub und Android Hub.
- Vorhandene Statistiken, Einstellungen, Pin-IDs und Druckerverbindungen bleiben erhalten. Vorhandene Installationen finden das Update über den bisherigen Weg.
- Optionale Synchronisierung mit itzStats Online: Hersteller und Druckprofil lassen sich zusätzlich freigeben. Die Freigabe ist ausgeschaltet, bis sie bewusst aktiviert wird.
- Die Monatsansicht der Übersicht zeigt einen Balken für jeden Tag statt Abschnitte von sieben Tagen.
- Auf schmalen Bildschirmen verdeckt die Filamentspule den Pfeil zum nächsten Zeitraum nicht mehr.
- Medaillenvitrine: getrennt nach Jahreskollektion, Herausforderungen, Lebenswerk und geheimen Pins, jeweils mit Überschrift.
- Pausen bei P1- und A1-Druckern gelten nicht mehr als Lücke in der Zeitmessung, solange der Drucker erreichbar ist.
- Druckstarts bei P1- und A1-Druckern werden auch dann vollständig erkannt, wenn der Drucker den Fortschritt 0 nicht mitsendet.
- Meldet ein Bambu-Drucker während eines Drucks länger als eine Minute nichts, fragt itzStats den Status selbst neu an, höchstens alle fünf Minuten.
- Neuer Menüpunkt „Backup“, auf allen Plattformen gleich: Eine passwortgeschützte Datei sichert Druckhistorie, Medaillen, Wartung, Einstellungen und Drucker und stellt sie auf jedem itzStats wieder her. Vor dem Ersetzen entsteht automatisch eine Sicherheitskopie.
- „Backup“ ersetzt „Daten übernehmen“, „Daten sichern / Umzug“ sowie „Statistik übernehmen“ und „Statistik übertragen“. Ältere Transfer- und Statistikdateien lassen sich weiterhin einlesen.
- Android Hub: Backup und CSV-Export lassen sich jetzt auf dem Gerät speichern.
- Android Hub: dauerhafter Signaturschlüssel. Beim Wechsel auf diese Version muss die Druckhistorie einmalig von Hand übernommen werden; spätere Versionen lassen sich direkt darüber installieren.
- Buttons, Reiter, Auswahlfelder und Schalter haben überall dieselbe abgerundete Glasform. Umschalten, Öffnen und Zurückgehen laufen mit kurzen, weichen Übergängen; „Bewegung reduzieren“ im Betriebssystem schaltet sie ab.
- Aktualisierte Go-Laufzeit mit den Sicherheitskorrekturen der letzten Monate.
- Datenschutzhinweise ergänzt: Sie beschreiben jetzt, was die optionale Synchronisierung mit itzStats Online überträgt.
- Neuer weicher Hintergrund, hell und dunkel. Er scheint durch Buttons, Karten und Fenster und bleibt beim Scrollen stehen.

## 0.6.17-ha-beta1

- Korrigierte Veröffentlichung der Programmdateien und Versionsnummer in einem gemeinsamen Schritt. Behebt vorzeitig installierte 0.6.16-Pakete.
- Alle Funktionen aus 0.6.16 bleiben erhalten.

## 0.6.16-ha-beta1

- 30 geheime Medaillen und neue Monatsherausforderungen 2027: 12 Monats-Pins. Bestehende Pin-IDs bleiben erhalten.
- Monatliche Aufgaben und Fortschritt getrennt von Jahreskollektion und Lebenswerk. Buddy meldet neue Herausforderungen einmal pro Monat.
- MakerWorld-Designer und Modell-IDs aus eindeutig zugeordneten 3MF-Druckdateien; Profil-Ersteller bleiben separat. Testdrucke können auch bei erfolgreichen Aufträgen gekennzeichnet werden.
- Filamentlänge maximal zwei Nachkommastellen; Verbrauchsdaten bleiben unverändert. Unbekannte Materialwerte werden nicht ergänzt oder erfunden.
- Statistiktransfer aus Windows und Import ohne Überschreiben bereits erfasster Drucke. Druckerzugänge werden nicht exportiert.

## 0.6.15-ha-beta1

- PrusaLink: Unterstützung zusätzlicher JSON-Slicer-Metadaten in BGCODE. Vorhandene INI-Verbrauchswerte bleiben maßgeblich.
- Dateizugriff auf echten Druckern noch im Praxistest zu bestätigen.

## 0.6.10-ha-beta1

- PrusaLink: USB-Verzeichnis und kurzen Dateinamen korrekt zusammenführen. Auch ältere Aufträge mit reinem Verzeichnispfad können geprüft werden.
- Automatische Ergänzung fehlender Filamentprofile aus eindeutig zugeordneten Dateien. Vorhandene Verbrauchswerte bleiben unverändert; nicht zuordenbare Profile bleiben unbekannt.
- Manuelle Profilprüfung im Druckverlauf; automatische Nachprüfung fehlender Prusa-Verbräuche bei sicherer Zuordnung.
- Automatisierte Tests erfolgreich; Praxistests stehen aus.

## 0.6.9-ha-beta1

- Materialstatistik unterscheidet Slicerprofile, Hersteller (wenn vorhanden), Materialtypen und Farben. Vorhandene Aufträge ohne Profil bleiben unverändert als unbekannt sichtbar.
- Die laufende Serverversion wird angezeigt und an den verbundenen Windows-Client gemeldet.
- Buddy-Anzeigedauer individuell einstellen: 10, 20, 60 Sekunden, dauerhaft oder deaktiviert. Automatisch ausgeblendete Meldungen bleiben ungelesen.
- Automatisierte Tests erfolgreich; Praxistests neuer Metadatenwege stehen aus.

## 0.6.8-ha-beta1

- PrusaLink: kurze USB-Dateinamen, lange Anzeigenamen und direkte USB-Downloadpfade werden berücksichtigt; Verzeichnisauflistungen mit und ohne abschließenden Schrägstrich.
- Aktualisierte asymmetrische Toleranz beim Vergleich von gemessener Dauer und Slicerzeit; Dateiidentität und Plausibilität werden getrennt bewertet.
- Separat gemeldete Vorbereitungszeit erscheint im Druckverlauf. Keine erfundenen Zeitwerte.
- Automatisierte Tests erfolgreich; neue Prusa-USB-Dateiwege benötigen noch weitere Praxistests.

## 0.6.7-ha-beta1

- Nachweisbare doppelte 100-%-Statuseinträge bei Bambu-Wiederholungsdrucken vom Gerätespeicher werden nicht gewertet.
- PrusaLink: USB-Dateisuche sowie nachträgliche Verbrauchsprüfung bei eindeutiger Zuordnung der ursprünglichen Datei.
- NAS unterstützt nun ebenfalls PrusaLink und BGCODE.

## 0.6.6-ha-beta1

- Fehler bzw. Abbrüche für die persönliche Quote als Testdruck oder bewusst abgebrochen kennzeichnen; Kennzeichnung jederzeit änderbar.
- Druckstatus und gemessene Zeit bleiben unverändert.
- Buddy-Kommentare mit frechen Sprüchen, 20 Sekunden sichtbar und schließbar.

## 0.6.5-ha-beta1

- Graphitfarbener Buddy, abgerundete Glasoptik und schließbare Hinweise in der App.

## 0.6.4-ha-beta1

- 21 geheime Lebenswerk-Pins, 11 neue Motive und 44 neue Story-Sprüche. Untot entfällt; vorhandene Pin-IDs bleiben erhalten.
- Düsenerkennung: mehrere gemeldete Durchmesser, Dateimetadaten und sichtbare Abweichungen; ohne Angaben bleibt die Düse unbekannt.
- Windows: dauerhafter, abschaltbarer Desktop-Buddy mit gesammelten Meldungen.
- Hardwaretests für die neuen Düsenerkennungswege stehen aus.

## 0.6.3-ha-beta1

- Aus der Drucker-Einzelwartung führt der Zurück-Pfeil in die Übersicht aller Drucker.

## 0.6.2-ha-beta1

- Eigene Wartungsseite mit Druckerübersicht und Einzelansicht, Aufgaben, Fortschritt, Status und Wartungsverlauf.
- Automatische Modellzuordnung und getrennte allgemeine FDM-Prüfaufgaben.

## 0.6.1-ha-beta1

- Plausibilitätsprüfung und Filter für auffällige Drucke; eindeutige Doppelaufzeichnungen aus der Wertung nehmen.
- Verbrauchsdateien anhand von Prüfsumme bzw. eindeutigen Dateiangaben, Druckplatte und Zeitvergleich zuordnen.
- Anpassung der Weboberfläche an die Bildschirmgröße.

## 0.6.0-ha-beta1

- Dunkelmodus, einklappbare Navigation, Medaillenvitrine und verständliche Freischaltregeln.
- Elf geheime Lebenswerk-Pins, 44 neue Story-Sprüche und antippbare Buddy-Meldungen.
- Jahresrückblick und tägliche Datenbank-Sicherungen (sieben Stände).
- Wartungserinnerungen und Wartungsübersicht; Hinweise je nach Druckermodell bzw. allgemeine Empfehlungen. Praxistest steht aus.
- Bestehende Drucker, Zugangsschlüssel und Druckdaten bleiben im bisherigen Speicher. Windows im Servermodus ist weiterhin lesend angebunden.

## 0.5.4-ha-beta1

- Binären Prusa-G-Code (BGCODE) auswerten, inklusive unterstützter komprimierter Metadaten.

## 0.5.3-ha-beta1

- Marathon-Medaillen nachträglich aus beobachteten Druckdaten berücksichtigen; Medaillen-Navigation und Buddy verbessert.

## 0.5.2-ha-beta1

- Personalisierte Story-Exporte mit Benutzernamen und mehreren Sprüchen.

## 0.5.1-ha-beta1

- Moonraker / Klipper als weiterer Druckertyp (Beta).
- Historie ab Einrichtung, Status, Druckzeit, Filamentlänge und vorhandenes Slicer-Gewicht.
- Keine Vermischung von Bambu-Cache und Prusa-/Moonraker-Aufträgen.
- Bestehende Datenbank und Server-Lesezugriff bleiben unverändert.

## 0.5.0-ha-beta1
- PrusaLink-Lesezugriff für XL und CORE ONE (experimentell; Hardwaretest ausstehend).
- Druckerwahl Bambu Lab oder Prusa; manuelle Eingabe von IPv4 und API-Schlüssel.
- Druckstatus, Fortschritt, erfasste Druckzeit und Verbrauchsschätzungen aus eindeutig zugeordnetem Text-G-Code.
- BGCODE und nachträgliche Prusa-Dateizuordnung noch nicht unterstützt.
- Bestehende Datenbank, App-Slug und Windows-Lesezugriff bleiben unverändert.

## 0.4.0-ha-beta1

- Erste Repository-Beta für aarch64 und amd64.
- Verschlüsselter Export von Druckhistorie und Druckerzugängen für den Installationsumzug.
- Einheitliche Transferansicht für Windows und Home Assistant.
- Weiterhin kompatibel mit der gemeinsamen itzStats Windows-App 0.4.0.
- Statistiken, Medaillen und Buddy bleiben lokal.
