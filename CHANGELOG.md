# itzStats Versionshistorie

## 0.9.9

- **Problem melden:** Beim Kontaktfeld steht jetzt, dass wir ohne E-Mail-Adresse oder verbundenes Online-Konto nicht antworten können. Nach dem Senden steht es noch einmal da, wenn beides gefehlt hat. Die Angabe bleibt freiwillig.
- **Doppelte Drucke bei Bambu Lab:** Manche Drucker melden zu Beginn eines neuen Drucks noch kurz die 100 % des vorigen. Dann stand derselbe Druck zweimal im Verlauf, einmal „Fertig“ und einmal „Lücke · 100 %“. Jetzt bleibt es bei einem Eintrag. Schon vorhandene doppelte Einträge werden als „Nicht gewertet“ markiert und zählen in deiner Statistik zu Hause nicht mehr mit.

## 0.9.8

- **Alle fehlenden prüfen:** Oben im Druckverlauf gibt es jetzt einen Knopf, der die Druckdateien aller Drucke ohne Verbrauch noch einmal liest. Das läuft im Hintergrund, einen Druck nach dem anderen und immer dann, wenn der jeweilige Drucker frei ist. Am Ende steht dort, wie viele Drucke ergänzt wurden und warum es bei den übrigen nicht ging. Drucke mit Verbrauch bleiben unverändert. Gefunden wird nur, was noch auf dem Drucker oder als Slicer-Datei auf dem Computer liegt. Das gilt für Bambu Lab und Prusa. Creality und Klipper liefern nachträglich nichts.
- **itzStats Online:** Ergänzte Werte gehen automatisch auch an itzStats Online, wenn du es verbunden hast. In den Monats-Ranglisten zählen dabei Drucke, die im laufenden Monat begonnen haben.
- Mit echten Druckern ist das noch nicht geprüft. Rückmeldungen sind willkommen.

## 0.9.7

- **Filament schon während des Drucks:** Beim laufenden Druck steht jetzt, wie viel Filament laut Druckdatei geplant ist und dass itzStats die Datei erkannt hat. Du siehst es beim Drucker und im Druckverlauf. Findet itzStats die Datei noch nicht, steht kurz dabei, warum. Gezählt wird weiterhin erst nach dem Druckende.
- **Filamentverbrauch bei Bambu Lab leichter einrichten:** Beim Hinzufügen stehen jetzt zwei deutlich markierte Punkte, ohne die kein Filament zählt: Im Drucker steckt ein USB-Stick oder eine microSD-Karte, und „Gesendete Dateien auf externem Speicher speichern“ ist am Drucker eingeschaltet. Dabei steht, welches Modell welchen Speicher nutzt. Fehlt der Verbrauch, weist itzStats beim Drucker auf genau diese beiden Punkte hin.
- **Neue geheime Medaillen:** 30 neue geheime Medaillen warten darauf, entdeckt zu werden. Es zählen Drucke ab diesem Update. Ist itzStats Online verbunden, meldet itzStats dort nur, welche davon du erhalten hast und wann.
- Mit echten Druckern ist das noch nicht geprüft. Rückmeldungen sind willkommen.

## 0.9.6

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

## 0.9.5

- **Hilfe:** Unter Einstellungen → Hilfe öffnet sich jetzt eine Seite mit Antworten auf häufige Fragen, zum Beispiel zum Verbinden oder wenn der Filamentverbrauch fehlt. Sie öffnet sich in deinem Browser und braucht kein Konto.
- **Links in den Apps:** Auf Mac, Linux und Android ließ sich der Link zu itzStats Online in der Anleitung nicht antippen. Jetzt öffnet er sich im Browser.
- **Bambu Lab verbinden:** Klappt es nicht, sagt itzStats jetzt, woran es liegt: Der Drucker antwortet nicht, der Zugangscode stimmt nicht oder der Drucker hat einen neuen Geräteschlüssel. Derselbe Grund steht auch beim Drucker und in „Problem melden“.

## 0.9.4

- **Mit itzStats Online verbinden:** Unter Einstellungen → itzStats Online steht jetzt Schritt für Schritt, wie es geht, mit dem richtigen Weg und einem Vorschlag für den Gerätenamen. Bisher stand dort ein Weg, den es in itzStats Online nicht mehr gibt.
- **Verständliche Meldungen:** Passt der Schlüssel nicht, steht dort jetzt, was zu tun ist, statt nur „HTTP 401“.
- Die Knöpfe heißen jetzt „Verbinden“ und „Verbindung trennen“, genau wie in itzStats Online.

## 0.9.3

- **Teilen am PC und Mac:** „Story teilen“ blieb in den Apps für Windows, macOS und Linux bei „Deine Medaille wird vorbereitet“ stehen, und der Jahresrückblick öffnete sich nicht. Beides funktioniert wieder.
- **Fehlender Verbrauch bei Bambu Lab:** Findet itzStats die Druckdatei nicht von selbst, gibt es im Druckverlauf jetzt „Datei selbst auswählen“. Oben stehen frühere Drucke desselben Druckers mit ähnlicher Dauer, darunter die Dateien auf dem Drucker. Vor dem Zuordnen siehst du den Verbrauch. Solche Drucke zählen nicht für Ranglisten.
- **Abgebrochene Drucke zählen beim Verbrauch mit:** Bei Bambu Lab und Prusa rechnet itzStats den geplanten Verbrauch bis zum Abbruch in die Statistik ein. Das ist eine Schätzung, für Medaillen zählt sie nicht. Bei älteren Abbrüchen auf einem Bambu-Drucker holst du den Wert im Druckverlauf mit „Datei erneut prüfen“ nach. Creality- und Klipper-Abbrüche zeigen weiter keinen Verbrauch.
- **Projekte mit mehreren Platten (Bambu Lab):** itzStats merkt sich die gedruckte Platte jetzt zuverlässiger. Bisher konnte ein anderer Steuerbefehl die Nummer überschreiben, dann fehlte der Verbrauch.
- **App mit einem Server verbunden:** Damit „Datei selbst auswählen“ dort funktioniert, braucht auch der Server (Home Assistant, NAS oder Hub) diese Version.
- Mit echten Druckern ist das alles noch nicht geprüft. Rückmeldungen sind willkommen.

## 0.9.2

- **Marathondruck im Lebenswerk:** Jede Stufe will jetzt einzeln verdient werden. Ein Druck zählt nur noch für die höchste Stufe, die er erreicht: Ein Druck von 120 Stunden bringt die 120er-Medaille, aber nicht mehr alle kleineren dazu. Das gilt für Drucke ab dem 15. Januar 2027, schon verdiente Medaillen bleiben. In der Jahreskollektion bleibt alles wie bisher.
- **Alle Medaillen auf einen Blick:** Wie viele Medaillen du insgesamt gesammelt hast, steht jetzt neben der Druckserie auf der Übersicht und groß über deiner Sammlung. Am Handy steht die Zahl beim Medaillensymbol in der Leiste.
- **Filamentverbrauch bei Bambu Lab:** Enthält der Name eines Drucks Zeichen wie „/“, „:“ oder „&“, findet itzStats die passende Druckdatei jetzt zuverlässiger. Das betrifft vor allem Drucke vom Handy, bei denen der Verbrauch fehlte. Mit einem echten Drucker ist das noch nicht geprüft.
- **itzStats Online (optional):** Offizielle Pakete weisen sich beim Abgleich jetzt als solche aus. Der Server kann damit Programme ablehnen, die jemand verändert hat. Das ist eine Hürde und kein sicherer Schutz. Zu Hause ändert sich nichts, auch selbst gebaute Fassungen zeichnen weiter alles auf.
- **Texte:** Anleitungen, Datenschutz und Sicherheitshinweise auf GitHub sind durchgesehen, Veraltetes und Widersprüchliches ist berichtigt.

## 0.9.1

- **Medaillen der gemeinsamen Reise:** Wer in itzStats Online an der gemeinsamen Reise teilnimmt und eine Etappe schafft, bekommt die Medaille jetzt auch hier, mit Meldung, Platz in der Vitrine und Story-Bild. Vorher ist davon nichts zu sehen. Dafür muss itzStats mit itzStats Online verbunden sein. Übertragen wird dadurch nichts Zusätzliches.
- **Medaillen ohne festen Lichtstreifen:** Der feste Streifen ist aus allen Medaillen verschwunden. Am PC wandert dafür ein feiner Glanzstreifen mit der Maus. Im Story-Bild ist er fest eingezeichnet.

## 0.9.0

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

## 0.8.0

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

## 0.7.4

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

## 0.7.3

- Alle Medaillen sind neu gestaltet: polierte Emaille mit Metallrand in einem einheitlichen Stil und mit eigener Form je Kategorie. Die ersten vier Stufen sind silbern, alle höheren golden. Motive, Freischaltregeln und bereits erreichte Medaillen bleiben gleich.
- In die Medaillen der Jahreskollektion ist jetzt das Jahr eingelassen, in die Monatsherausforderungen Monat und Jahr. So lassen sich die Sammlungen verschiedener Jahre unterscheiden.
- Beim Freischalten und Öffnen einer Medaille huscht einmal Licht darüber, am PC folgt ein schwacher Schein der Maus. „Bewegung reduzieren“ im Betriebssystem schaltet das Lichthuschen ab.

## 0.7.2

- Wartung: Jedes Bauteil hat jetzt seinen eigenen Abstand, zum Beispiel Lüfter jede Woche, Spindeln alle drei Monate und das Filamentmesser nach verbrauchtem Filament. Für Drucker von Bambu Lab gelten die Angaben des Herstellers für das jeweilige Modell; itzStats erkennt das Modell selbst.
- Wartung: neue, kompakte Ansicht. Fälliges steht oben, jede Zeile zeigt, wie viel noch bleibt, und Hinweise öffnen sich beim Antippen. „Ab heute zählen“ richtet alle Aufgaben eines Druckers auf einmal ein.
- Bereits bestätigte Wartungen bleiben erhalten, soweit es die Aufgabe beim eigenen Modell noch gibt.
- macOS: Nach einem Update soll das aktuelle itzStats-Logo als App-Symbol erscheinen und nicht mehr das alte Spulensymbol aus dem Zwischenspeicher des Macs. Beim Start setzt itzStats sein Symbol im Dock zusätzlich selbst.
- macOS: Der Download öffnet jetzt das übliche Installationsfenster. itzStats-Symbol auf „Programme“ ziehen, fertig.
- macOS: Das App-Symbol wird auch in sehr kleiner Darstellung richtig angezeigt.

## 0.7.1

- Buddy bewegt sich: Er blinzelt, schaut dem Mauszeiger nach, reagiert auf Antippen und zeigt, ob gerade gedruckt wird, ein Druck fertig oder fehlgeschlagen ist, eine Medaille dazukam oder die Druckserie wackelt. „Bewegung reduzieren“ im Betriebssystem wird beachtet.
- Auf der Startseite ist Buddy größer und zeigt neue Meldungen kurz in einer Sprechblase aus Glas; ungelesene bleiben im Meldungsverlauf. In der Windows-App gilt das, solange das Fenster im Vordergrund ist; sonst meldet er sich wie bisher auf dem Desktop.
- Ab und zu macht Buddy eine trockene Bemerkung. Im Menü „Buddy“ abschaltbar.
- Die Auswahl „Ton der Meldungen“ entfällt: Buddy spricht überall denselben leicht sarkastischen Ton, auch wenn vorher „Sachlich“ oder „Ab 18“ gewählt war.
- Neues Menü „Buddy“ in den Einstellungen: Sprechblase in der Oberfläche und Buddy unten in der Ecke getrennt abschalten, Meldungen zu Medaillen, Druckserie, Monatsherausforderung und Wartung einzeln ein- und ausschalten, dazu Sprüche, Bewegung und je eine eigene Anzeigedauer für Oberfläche und Ecke.
- Die Filamentspule ist neu gezeichnet, schärfer, und ihr loses Ende führt zum Filamentverbrauch.
- Solange ein Drucker arbeitet, dreht sich die Filamentspule ruhig mit und ihr loses Ende schwingt sanft. „Bewegung reduzieren“ im Betriebssystem schaltet das ab.
- Schlägt die automatische Updateprüfung auf NAS, Raspberry Pi oder Home Assistant fehl, versucht itzStats es nach zehn Minuten erneut statt erst nach zwölf Stunden.
- Bei der Erfolgsquote auf der Startseite steht kein Zusatz „nicht gewertet“ mehr. Die Berechnung bleibt gleich.

## 0.7.0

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

## 0.6.19

- Rechteckige Schatten- und Blur-Fläche hinter den Medaillen-Reitern entfernt; abgerundete Darstellung und aktive Auswahl bleiben erhalten.
- Interne technische Prüfhinweise bei Vitamin Itz, Bankrott und Die Antwort auf alles entfernt, auch bei älteren Serverdaten in einem aktualisierten Desktop-Client.
- Freischaltlogik, Pin-IDs und vorhandene Druckstatistiken unverändert.
- Veröffentlicht für Windows, macOS, Linux, Home Assistant und NAS sowie Android Hub 0.2.4 Beta 7 und Raspberry Pi Hub 0.1.2 Beta 1.
- Android Beta 7 muss wegen der Testsignatur parallel installiert werden; Statistiktransfer vor dem Wechsel. Automatisierte Tests erfolgreich; echte iPhone-Prüfung steht aus.

## 0.6.18

- Einheitliches itzStats-Monogramm in App, Symbolen und Weboberflächen; Medaillen-Reiter überarbeitet und allgemeine redundante Hinweise entfernt.
- Windows-Updateweg bleibt erhalten. macOS und Linux prüfen auf neue Versionen und laden passende, SHA256-geprüfte Installationspakete herunter.
- Home Assistant und NAS erhalten Updateanzeigen mit dem jeweiligen Installationsweg.
- Raspberry Pi Hub 0.1.1 Beta 1: native Aktualisierung ohne erneutes Flashen; Datenbank, Personalisierung und Kopplung bleiben erhalten. Programm-Rollback bei Startfehler.
- Android Hub 0.2.4 Beta 6: integrierte Versionsprüfung und SHA256-geprüfter APK-Download mit Bestätigung durch den Android-Systeminstaller. Wechsel von Beta 5 per Statistiktransfer; ein dauerhaft verwendeter Signaturschlüssel ist für spätere In-Place-Updates erforderlich.
- Automatisierte Builds und Tests für alle Plattformen erfolgreich. Geräte- und Drucker-Dauertests stehen weiterhin aus.

## 0.6.17

- Korrektur der Veröffentlichung: Home Assistant erhält die neue Versionsnummer zusammen mit den aktualisierten Programmdateien. Ein erneutes Update behebt vorzeitig installierte 0.6.16-Pakete.
- Windows-Updateprüfung fragt den Versionsstand ohne zwischengespeicherte Antwort ab; unveränderte SHA256-Prüfung beim Installieren.
- Neue Funktionen aus 0.6.16 bleiben unverändert erhalten.

## 0.6.16 

- 30 geheime Medaillen und neue Monatsherausforderungen 2027: 12 Monats-Pins. Bestehende Pin-IDs bleiben erhalten.
- Monatliche Aufgaben und Fortschritt getrennt von Jahreskollektion und Lebenswerk. Buddy meldet neue Herausforderungen einmal pro Monat.
- MakerWorld-Designer und Modell-IDs aus eindeutig zugeordneten 3MF-Druckdateien; Profil-Ersteller bleiben separat. Testdrucke können auch bei erfolgreichen Aufträgen gekennzeichnet werden.
- Filamentlänge maximal zwei Nachkommastellen; Verbrauchsdaten bleiben unverändert. Unbekannte Materialwerte werden nicht ergänzt oder erfunden.
- Statistiktransfer als JSON aus Windows (lokale oder verbundene Datenquelle) mit Import in Android Hub, NAS und Home Assistant. Bestehende Jobs bleiben erhalten; Druckerzugänge werden nicht exportiert.
- Android Hub 0.2.3 Beta 5 wird parallel zur vorherigen App installiert; alte Daten bleiben geschützt. Der separate Creality-Test bleibt experimentell. Praxisprüfungen auf realen Druckern stehen aus.

## 0.6.15

- PrusaLink: BGCODE-Dateien mit zusätzlichem JSON-Slicer-Metadatenblock werden unterstützt. Die geprüften INI-Verbrauchswerte bleiben maßgeblich; beschädigte oder widersprüchliche Blöcke werden weiterhin abgelehnt.
- Windows-Installer, Home Assistant, NAS und Android Hub erhalten denselben Parser. Der Dateizugriff auf echten Druckern muss weiterhin im Praxistest bestätigt werden.

## 0.6.14

- Windows-Installer und Android Hub mit QR-Kopplung; Desktop Buddy in den Benachrichtigungseinstellungen.

## 0.6.13

- Windows: Verwaltungszugriff klar beschriftet und direkt erreichbar. Wartung bleibt in der Hauptnavigation, Desktop Buddy ist unter Benachrichtigungen zu finden.
- Bambu: Bei der Dateizuordnung hat der gemeldete Dateipfad Vorrang vor der Auftragsbezeichnung. Mehrdeutige Dateien werden weiterhin nicht automatisch übernommen.
- PrusaLink: Fehlende Materialdaten nach erfolgreichem Druckende bis zu 15 Minuten erneut prüfen, auch wenn die Job-ID im Abschlussstatus fehlt. Historische Zuordnung weiterhin mit Datei- und Zeitprüfung.
- Diagnoseexport pro abgeschlossenem Druck als JSON mit technischen Auftragsdaten und letzter manueller und automatischer Dateiprüfung. Zugangsdaten, IP-Adressen und Seriennummern werden nicht als Felder exportiert; Dateinamen vor dem Teilen prüfen.

## 0.6.12

- Gemeinsamer Windows-Client für lokale Erfassung, Home Assistant, NAS und Raspberry Pi Hub.
- Separat erteilbarer und widerrufbarer Verwaltungszugriff auf HA/NAS über TLS mit Zertifikat-Pinning. Leseschlüssel bleiben ohne Schreibrechte.
- Verwaltung von Druckern, Wartung, Testdruck-Kennzeichnung, Dateiprüfung und Erinnerungen direkt in Windows. Hub 0.1.0 bleibt kompatibel.
- HA/NAS müssen für Schreibzugriff ebenfalls auf 0.6.12 aktualisiert werden. Keine Datenmigration beim Quellenwechsel.


Aktuelle Veröffentlichungen: [Downloads und Installation](README.md#downloads). Die Plattformen Windows, Home Assistant und NAS verwenden seit 0.5.2 einen gemeinsamen Beta-Releaseprozess, mit einzelnen plattformabhängigen Funktionen.

## 0.6.10 · 27.12.2026

- PrusaLink: Pfad aus USB-Verzeichnis und von der API gemeldetem kurzem FAT-Dateinamen zusammensetzen. Historische Datensätze mit reinem Verzeichnispfad können über den eindeutigen Anzeigenamen erneut geprüft werden.
- Automatischer, begrenzter Hintergrundabgleich fehlender Filamentprofile anhand passender Originaldateien; bestehende Verbräuche, Farben, Druckzeiten und Auftrags-IDs bleiben unverändert. Eine eindeutige Zuordnung der Materialpositionen ist erforderlich. Unbekannte Profile bleiben bei fehlender oder nicht eindeutig passender Datei unbekannt.
- Manuelle erneute Profilprüfung im Druckverlauf. Fehlende Prusa-Verbräuche werden bei sicherer Datei- und Zeitzuordnung auch automatisch ergänzt. Dateiabrufe im Hintergrund nur bei online und nicht beschäftigt gemeldeten Druckern.
- Moonraker liefert derzeit keine entsprechenden Profilmetadaten. Keine nachträgliche Zuordnung von manuell erfassten oder ausgeschlossenen Aufträgen.
- Automatisierte Builds und Tests erfolgreich; reale PrusaLink-Dateiabrufe und die Profilnachprüfung müssen noch im Betrieb bestätigt werden.

## 0.6.9 · 27.12.2026

- Materialgruppen unterscheiden Hersteller, Slicerprofil, Materialtyp und Farbe. Metadaten aus Bambu-3MF/G-Code und Prusa-G-Code/BGCODE werden übernommen, soweit eindeutig zuordenbar. Ältere Daten ohne Profil bleiben erhalten und als unbekannt gekennzeichnet; keine erfundene Hersteller- oder Spulenzuordnung.
- Einstellungen zeigen die tatsächliche Client- und gegebenenfalls gemeldete Serverversion; Server ohne Versionsangabe bleiben unbekannt.
- Buddy-Anzeigedauer: 10, 20 oder 60 Sekunden, alternativ dauerhaft bis zur Interaktion (Standard) oder deaktiviert. Automatisches Ausblenden verändert den ungelesenen Meldungsstatus nicht. Kurze persönliche Kommentare bleiben separat.
- Automatisierte Go-Tests und Builds für Windows, Home Assistant und NAS sowie der Browsertest waren erfolgreich. Praxistests mit realen Druckern und Windows-Desktop-Buddy stehen aus.

## 0.6.8 · 27.12.2026

- PrusaLink: direkte USB-Dateipfade, einschließlich kurzer FAT-Dateinamen, sowie Verzeichnisauflistungen mit und ohne abschließenden Schrägstrich werden unterstützt. Die Zuordnung nutzt eindeutige Namen und Dateipfade; keine geratenen Dateinamen.
- Nachträgliche Prusa-Dateiprüfung bleibt auf eindeutig identifizierbare, zum ursprünglichen Auftrag passende Dateien beschränkt.
- Zeitvergleich: längere erfasste Dauer mit 25 % oder mindestens 15 Minuten Toleranz, kürzere Dauer mit 15 % oder mindestens 5 Minuten (maximal die Hälfte der Slicerzeit).
- Eindeutige Übereinstimmung des Datei-Hashes erhält die Dateiidentität auch bei Zeitabweichungen. Auffällige Aufträge werden nicht als plausible Kandidaten für spätere Rankings eingestuft.
- Separat gemeldete Vorbereitungszeit wird aufgezeichnet und im Druckverlauf angezeigt. Keine Rekonstruktion aus fehlenden Zustandsmeldungen.
- Automatisierte Tests, Windows- und Server-Builds sowie NAS-Smoke-Test erfolgreich; weitere praktische Prusa-Hardwaretests stehen aus.

## 0.6.7

- Bambu: wiederholte Drucke vom Druckerspeicher besser erkennen. Nachweisbare zusätzliche, nahezu zeitlose 100-%-Statuseinträge neben dem eigentlichen Abschluss werden als Doppelaufzeichnung ausgeschlossen, ohne echte Wiederholungsdrucke zu löschen.
- PrusaLink-Dateisuche auf USB, einschließlich BGCODE-Kurzdateinamen.
- PrusaLink und BGCODE-Erfassung auch im NAS-Container.
- Abgeschlossene Prusa-Aufträge ohne Verbrauchsdaten können erneut geprüft werden. Ursprüngliche Datei, Identität, Zeitstempel und Slicerzeit müssen zur Zuordnung passen.
- Druckverlauf zeigt ausgeschlossene Datensätze getrennt als nicht gewertet.

## 0.6.6

- Fehler und bewusst abgebrochene Aufträge können als Testdruck bzw. bewusster Abbruch gekennzeichnet werden, auch später und jederzeit rückgängig.
- Persönliche Erfolgsquote und Detailstatistik unterscheiden Testdrucke und bewusste Abbrüche; der originale vom Drucker gemeldete Status und die erfasste Zeit bleiben erhalten.
- Freche Buddy-Kommentare zur Kennzeichnung; schließbare Kommentare bleiben bis zu 20 Sekunden sichtbar.
- Verbesserte Anzeige des Buddy und seiner Benachrichtigungen im Fenster bzw. auf dem Windows-Desktop.

## 0.6.5

- Neuer graphitfarbener Buddy.
- Abgerundete Benachrichtigungen in dezenter Glasoptik für den hellen und dunklen Modus.
- Schließbare Benachrichtigungen und Buddy-Porträt in der App.

## 0.6.4

- 21 geheime Lebenswerk-Pins, 11 neue Motive und 44 neue Story-Sprüche. Ein redundanter Pin wurde entfernt; vorhandene IDs bleiben erhalten. Die App zeigt die Freischaltbedingungen erst nach dem Erreichen an.
- Düsenerkennung über Druckermeldungen und Dateimetadaten erweitert; mehrere gemeldete Durchmesser bei Toolchanger-Druckern, Abweichungen zwischen Slicer und Drucker sichtbar, fehlende Angaben bleiben unbekannt.
- Windows-Desktop-Buddy mit dauerhaften Meldungen, die bis zum Anklicken oder Schließen angezeigt werden; Hinweise lassen sich deaktivieren. Der Meldungsverlauf bleibt erhalten.
- Neue geheime Pins können vorhandene geeignete Druckdaten berücksichtigen; fehlende historische Messwerte werden nicht erfunden.

## 0.6.3

- Wartungsnavigation: Zurück von der Einzelwartung führt zuerst zur Übersicht aller Drucker, erst danach zur Statistik.

## 0.6.2

- Wartung ist eine eigene responsive Ansicht, kein Dialog über der Statistik.
- Übersicht aller eingerichteten Drucker, Status, fällige Aufgaben und nächste Wartung; Einzelansicht mit Fortschrittsanzeige, Hinweisen, letzter Wartung und Wartungsverlauf.
- Automatische Modellzuordnung, soweit möglich; allgemeine Sicht- und Funktionsprüfungen für andere FDM-Drucker. Herstellerhinweise haben Vorrang.

## 0.6.1

- Plausibilitätsprüfung für abgeschlossene Drucke; auffällige Werte, ungültige Daten und eindeutig doppelte Aufträge werden erkannt.
- Verbrauchsdateien müssen durch Prüfsumme oder passende Dateiangaben, Druckplatte und Slicerzeit zugeordnet werden. Fehlende Verbrauchsdaten bleiben unbekannt.
- Filter für auffällige Drucke und responsive Anpassung der Übersicht.
- Keine öffentliche Rangliste: Die Plausibilitätsprüfung ist eine Grundlage für mögliche spätere Rankings, kein manipulationssicherer Nachweis.

## 0.6.0

- Heller und dunkler Modus, einklappbare Seitennavigation, responsive Darstellung.
- Medaillenvitrine, Erläuterungen zu Freischaltregeln, freigestellte Pins und elf geheime Lebenswerk-Pins.
- Jahresrückblick und tägliche lokale Datenbanksicherung mit sieben Ständen.
- Wartungsempfehlungen, Wartungsverlauf und Erinnerungen nach bestätigtem Wartungsstand.
- Meldungen lesen, anklicken und verwalten; Windows im Servermodus verwendet die Daten des verbundenen Servers.

## 0.5.4

- Prusa BGCODE: Filament-Metadaten aus binärem G-Code mit unkomprimierten, Deflate- und Heatshrink-Blöcken auslesen.

## 0.5.3

- Nachträgliche Berücksichtigung beobachteter Marathon-Drucke.
- Medaillen-Navigation, Buddy-Meldungen und Story-Bilder verbessert.

## 0.5.2

- Personalisierte Story-Exporte (1080 × 1920 PNG), Benutzername und vier mögliche Sprüche pro regulärem Meilenstein.
- Gemeinsamer Veröffentlichungsprozess für Windows, Home Assistant und NAS.

## 0.5.1

- Updates direkt in der Windows-App herunterladen und nach SHA256-Prüfung installieren; Windows-Autostart standardmäßig bei Neuinstallationen.
- Automatische Updateprüfung beim Start und alle zwölf Stunden; manuelle Prüfung unter Einstellungen.
- Moonraker / Klipper als weiterer experimenteller Erfassungsweg für Home Assistant und Windows.

## 0.5.0

- PrusaLink als weiterer experimenteller Erfassungsweg für Prusa XL und CORE ONE; Text-G-Code, lokale API ohne Cloudkonto.
- Öffentlich zugänglicher Quellcode für Windows, Home Assistant und NAS unter GPLv3.

## 0.4.0

- Repository-Installation für Home Assistant OS (amd64, aarch64), lokale Windows-App und optionaler verschlüsselter Server-Lesezugang.
- Verschlüsselter Datentransfer für bestehende lokale Installationen. Keine automatische Zusammenführung vorhandener Datenbanken.
