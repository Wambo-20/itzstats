# Datenschutz und Datenflüsse

itzStats erfasst lokal Druckerstatus, Auftragsnamen, Druckzeit, verfügbare Materialinformationen und daraus abgeleitete Statistiken. Printer-Zugangsdaten werden für die Einrichtung benötigt und lokal gespeichert. Die derzeitige Beta übermittelt diese Druckstatistik nicht an einen zentralen itzStats-Dienst.

- Lokale Drucker: Die App kommuniziert mit vom Nutzer ausgewählten Druckern im Heimnetz. Die Drucker-API kann je nach Hersteller unverschlüsselt sein. Keine Ports ins Internet weiterleiten.
- Optionaler lokaler Server: Windows liest Daten vom ausdrücklich eingerichteten Home-Assistant- oder NAS-Server. Verbindungsschlüssel und Transferdateien sind vertraulich.
- Windows-Updateprüfung: Die App fragt beim Start und alle zwölf Stunden eine öffentliche Versionsdatei bei GitHub ab. Dabei erhält GitHub die üblichen Verbindungsdaten (z. B. IP-Adresse). Druckstatistik, Druckerzugänge und persönliche Auftragsinformationen werden bei dieser Anfrage nicht übertragen. Bei einer ausdrücklich bestätigten Installation lädt die App das versionierte Programmpaket ebenfalls von GitHub, prüft dessen SHA256-Prüfsumme und ersetzt nur die EXE. Die Statistik bleibt am bisherigen Speicherort. Es gilt die [GitHub Privacy Statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement).
- Home Assistant: Ein optional eingerichteter Webhook kann Meldungen über Home Assistant weitergeben. Die Zustellung hängt von dessen Benachrichtigungseinstellungen ab.
- Story-Export: Der freiwillige Benutzername wird auf dem jeweiligen PC oder Server separat gespeichert. Ein PNG wird ausschließlich lokal aus der ausgewählten freigeschalteten Medaille, dem Benutzernamen, dem Spruch und dem Freischaltdatum erstellt. Keine automatische Veröffentlichung oder Social-Media-Anmeldung.
- Die öffentliche Rangliste und Benutzerkonten sind nicht Bestandteil dieser Beta.

Die Windows-App lässt sich über Einstellungen → itzStats beenden vollständig schließen. Damit endet auch die Hintergrundprüfung. Unter Einstellungen kann der Windows-Autostart deaktiviert werden. Zum Entfernen der portablen App anschließend die Programmdatei löschen. Der lokale Statistikordner bleibt als Datensicherung erhalten; nur bewusst entfernen. Auf NAS und Home Assistant die App stoppen, sichern und bei Bedarf über die jeweilige Plattform deinstallieren. Ein lokales Datenvolume oder eine Sicherung nicht unbeabsichtigt löschen.

Bitte keine echten Zugangsdaten, Datenbanken, Transferdateien oder identifizierenden Diagnosedaten in GitHub-Issues veröffentlichen.
