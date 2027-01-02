# Datenschutz und Datenflüsse

**Kurz gesagt:** itzStats läuft bei dir zu Hause. Deine Druckdaten liegen auf deinem Gerät, wir können sie nicht sehen. Zu uns gelangt nur etwas, wenn du itzStats Online verbindest oder „Problem melden“ benutzt.

**Verantwortlich:** Für das, was an `app.itzstats.de` geht, ist der Betreiber im [Impressum](https://app.itzstats.de/rechtstexte) verantwortlich. Dort steht auch die Datenschutzerklärung mit Rechtsgrundlagen, Speicherdauer und deinen Rechten. Sie gilt für alles, was dort ankommt. Fragen gern an kontakt@itzstats.de oder über das [Kontaktformular](https://app.itzstats.de/kontakt). Diese Seite beschreibt, was die Programme selbst tun.

itzStats erfasst lokal Druckerstatus, Auftragsnamen, Druckzeit, verfügbare Materialinformationen und daraus abgeleitete Statistiken. Druckerzugangsdaten werden für die Einrichtung benötigt und lokal gespeichert. Die Erfassung funktioniert vollständig ohne itzStats-Konto und ohne Cloud. An einen zentralen Dienst werden Druckdaten nur übertragen, wenn du die Synchronisierung mit itzStats Online selbst einschaltest (siehe unten).

- Lokale Drucker: Die App kommuniziert mit vom Nutzer ausgewählten Druckern im Heimnetz. Sie fragt Status und Verbrauch ab und lädt dafür, wo es der Drucker zulässt, die Druckdatei herunter. Die Drucker-API kann je nach Hersteller unverschlüsselt sein. Keine Ports ins Internet weiterleiten.
- Optionaler lokaler Server: Die Desktop-Apps lesen Daten vom ausdrücklich eingerichteten Home-Assistant-, NAS-, Raspberry-Pi- oder Android-Hub. Verwalten können sie ihn nur mit deiner zusätzlichen Freigabe. Die Verbindung ist verschlüsselt.
- Android im WLAN zeigen (ab 0.9.0, ab Werk aus): Wer den QR-Code hat, sieht im selben WLAN deine Statistik mit Drucker- und Dateinamen, aber ohne IP-Adressen und Seriennummern. Diese Verbindung ist nicht verschlüsselt. Ausschalten sperrt alle Geräte. Verbindungsschlüssel, Backup- und Transferdateien sind vertraulich.
- Backup-Dateien entstehen nur auf Knopfdruck und bleiben auf deinem Gerät. Sie enthalten auch Druckerzugänge und sind mit deinem Passwort verschlüsselt. itzStats speichert oder überträgt dieses Passwort nicht an uns und kann es nicht zurücksetzen.
- Updateprüfung auf macOS, Linux, Home Assistant, NAS, Raspberry Pi Hub und Android Hub: Auch diese Varianten fragen öffentliche Versionsangaben bei GitHub ab, die NAS-Variante bei einem verfügbaren Update zusätzlich bei der GitHub Container Registry. Dabei fallen die üblichen Verbindungsdaten an, etwa die IP-Adresse. Druckdaten werden nicht übertragen.
- Windows-Updateprüfung: Die App fragt beim Start und alle zwölf Stunden eine öffentliche Versionsdatei bei GitHub ab. Dabei erhält GitHub die üblichen Verbindungsdaten (z. B. IP-Adresse). Druckstatistik, Druckerzugänge und persönliche Auftragsinformationen werden bei dieser Anfrage nicht übertragen. Bei einer ausdrücklich bestätigten Installation lädt die App das versionierte Programmpaket ebenfalls von GitHub, prüft dessen SHA256-Prüfsumme und ersetzt nur die EXE. Die Statistik bleibt am bisherigen Speicherort. Es gilt die [GitHub Privacy Statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement).
- Andere Benutzer in Home Assistant können die Statistik ansehen, wenn sie die App öffnen dürfen. Einzelheiten stehen in der [Dokumentation](itzstats/DOCS.md#zugriff-für-andere-benutzer).
- Home Assistant: Ein optional eingerichteter Webhook kann Meldungen über Home Assistant weitergeben. Die Zustellung hängt von dessen Benachrichtigungseinstellungen ab.
- Problem melden: Nur wenn du unter Einstellungen → Problem melden auf „Senden“ tippst, überträgt itzStats deine Beschreibung, den angezeigten Text (Druckermodell, Version, Plattform, Verbindungsstatus, Ergebnis und Druckzeit des letzten Drucks, Anzahl der Drucker und, falls itzStats Online verbunden ist, Zeitpunkt des letzten Abgleichs und letzter Fehler dabei) und deinen freiwilligen Kontakt verschlüsselt an `app.itzstats.de`. Ist itzStats Online verbunden, wird die Meldung deinem Konto zugeordnet. Gelöscht wird sie, sobald sie erledigt ist, spätestens nach 90 Tagen. Der Server sieht dabei wie immer die IP-Adresse deines Anschlusses. Beim Kopieren wird nichts übertragen.
- Story-Export: Der freiwillige Benutzername wird auf dem jeweiligen PC oder Server separat gespeichert. Ein PNG wird ausschließlich lokal aus der ausgewählten freigeschalteten Medaille, dem Benutzernamen, dem Spruch und dem Freischaltdatum erstellt. Der Jahresrückblick entsteht ebenso lokal aus deinen Druckzahlen, den verdienten Medaillen und dem Benutzernamen. Keine automatische Veröffentlichung oder Social-Media-Anmeldung.
- Benutzerkonten gehören nicht zur lokalen App. Sie gibt es nur beim getrennten, optionalen Dienst itzStats Online.

## Optional: Synchronisierung mit itzStats Online

itzStats Online ist ein eigener Dienst mit eigenen [Nutzungsbedingungen und eigener Datenschutzerklärung](https://app.itzstats.de/rechtstexte). Mitmachen kann man dort ab 18 Jahren, zurzeit nur mit Einladung. itzStats zu Hause braucht es nicht.

Die Synchronisierung ist ausgeschaltet, bis du unter Einstellungen → itzStats Online einen Schlüssel einträgst und zustimmst. Danach überträgt die Instanz, die deine Drucker erfasst, beendete Aufträge verschlüsselt (HTTPS) an `app.itzstats.de`. Das umfasst auch die **bereits vorhandene Druckhistorie**, nicht nur neue Aufträge.

Übertragen werden je Auftrag:

- Beginn, Ende, Druckdauer, Ergebnis (abgeschlossen, fehlgeschlagen oder Ende unklar) und Fortschritt
- Material, Farbe, Gramm und Meter, ab Version 0.9.3 auch der geschätzte Verbrauch abgebrochener Drucke
- Angaben zur Auswertung: unvollständige Erfassung, Import, abgelehnte Datei, manuell ergänztes Material, geplante Zeit und Menge, eigene Kennzeichnung (zum Beispiel Testdruck) und ob es ein Prusa-Drucker ist
- Kennungen für Auftrag, Drucker, Modell und Druckaufgabe. Sie werden mit deinem Schlüssel verfremdet (pseudonymisiert). Dadurch sind sie nicht anonym: Alle Aufträge bleiben deinem Konto zugeordnet.
- Bei MakerWorld-Modellen die öffentliche Modell-ID und die ID der Person, die das Modell entworfen hat, im Klartext. Der Server macht daraus beim Empfang eine verfremdete Kennung und speichert nur diese. Nur ob ein Modell von itzdruckt stammt, bleibt für eine Medaille erkennbar.

Nur mit zusätzlicher Freigabe (ab Version 0.7.0, standardmäßig aus): Hersteller und Filamentprofile. Selbst vergebene Profilnamen können persönliche Angaben enthalten.

Nur mit zusätzlicher Freigabe (ab Version 0.8.0, standardmäßig aus): **laufende Drucke live melden.** itzStats meldet dann, wenn ein Druck beginnt, pausiert oder weiterläuft, und sonst alle fünf Minuten, dass er noch läuft. Übertragen werden die verfremdeten Kennungen von Auftrag und Drucker, der Beginn, der Zustand (druckt, pausiert, bereitet vor, meldet sich nicht) und die bisherige Druckzeit. Der Server erfährt damit, wann bei dir gedruckt wird. Er nutzt das, um dir die Druckzeit live anzuzeigen und den Druck in Ranglisten als belegt zu werten. Live sehen kannst das nur du in deinem Konto. Schaltest du es aus, löscht der Server die laufenden Drucke sofort. Ist er dabei nicht erreichbar, verschwinden sie dort nach spätestens fünf Tagen von selbst.

Fertige Drucke werden wenige Sekunden nach dem Ende übertragen. Gibt es nichts Neues, meldet sich itzStats etwa alle fünf Minuten beim Server (ab Version 0.8.0, davor alle 30 Sekunden).

Einige geheime Medaillen rechnet itzStats nur zu Hause aus, weil die Angaben dafür dein Gerät nicht verlassen. An itzStats Online meldet es dann nur, **welche dieser Medaillen du erhalten hast und wann** (ab Version 0.9.7): eine Nummer und einen Zeitpunkt. Welcher Druck dazu geführt hat, steht nicht dabei. Am Zeitpunkt ließe es sich erkennen, das wertet itzStats Online nicht aus.

Damit „Jetzt synchronisieren“ in itzStats Online auch zu Hause ankommt, fragt itzStats zusätzlich beim Server nach, ob du darauf getippt hast (ab Version 0.9.6). Wie oft, gibt der Server vor: frühestens alle 15 Sekunden, spätestens alle fünf Minuten. Druckdaten gehen dabei nicht mit, nur dein Schlüssel, die Versionsnummer und der Echtheitsnachweis. Der Server erkennt daran, dass dein itzStats gerade läuft.

Mit jeder Übertragung wird außerdem die Versionsnummer von itzStats gesendet (ab Version 0.8.0), damit der Server sehr alte Versionen erkennen kann. Ab Version 0.9.2 kommt ein Echtheitsnachweis dazu: Offizielle Pakete unterschreiben jede Übertragung mit einem Schlüssel, der im Paket steckt. Er ist bei allen gleich, die dasselbe Paket benutzen, und sagt nichts über dich aus.

Als Antwort schickt der Server zurück, was er angenommen hat, und ab Version 0.9.1 deine Etappenmedaillen der gemeinsamen Reise, falls du daran teilnimmst.

Nicht übertragen werden Druckerzugänge, Seriennummern im Klartext, IP-Adressen der Drucker, Auftrags- und Dateinamen im Klartext, Druckdateien und Kamerabilder. Wie bei jeder Internetverbindung sieht der Server die IP-Adresse deines Anschlusses.

Du kannst die Synchronisierung jederzeit unter Einstellungen → itzStats Online stoppen. **Bereits übertragene Daten bleiben dabei online gespeichert**, bis du dein Konto dort löschst. In itzStats Online kannst du die Verbindung ebenfalls trennen, dann gilt der Schlüssel nicht mehr. Deine Daten zu Hause bleiben von beidem unberührt.

## Beenden und Entfernen

Die Windows-App lässt sich über Einstellungen → itzStats beenden vollständig schließen. Damit endet auch die Hintergrundprüfung. Unter Einstellungen kann der Windows-Autostart deaktiviert werden. Zum Entfernen der portablen App anschließend die Programmdatei löschen. Der lokale Statistikordner bleibt als Datensicherung erhalten; nur bewusst entfernen. Auf NAS und Home Assistant die App stoppen, sichern und bei Bedarf über die jeweilige Plattform deinstallieren. Ein lokales Datenvolume oder eine Sicherung nicht unbeabsichtigt löschen.

Bitte keine echten Zugangsdaten, Datenbanken, Backup- oder Transferdateien oder identifizierenden Diagnosedaten in GitHub-Issues veröffentlichen.
