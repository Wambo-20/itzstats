# Plattformübergreifende Updates (nächste Beta)

Ziel: Jede Plattform zeigt eine installierte Version, einen verständlichen
Update-Status und den passenden, sicheren Aktualisierungsweg an. Der Updatecheck
darf keinen Druckverlauf, keine Druckerdaten und keine Zugangsdaten übertragen.
Updateinformationen müssen von veröffentlichten Paketen stammen, nicht nur von
einer erhöhten Quellcode-Versionsnummer. Keine Installation mitten in einem
laufenden lokalen Druck ohne ausdrückliche Bestätigung; Datenordner bleiben
erhalten. Keine globalen Sicherheitsfunktionen deaktivieren.

| Plattform | Implementierungsstand / nächster Schritt |
| --- | --- |
| Windows | Vorhandenen In-App-Installer, frische Manifestabfrage und SHA256-Verifikation erhalten; Installer- und portable Variante prüfen. |
| macOS Intel/Apple Silicon | Gemeinsamer Desktop-Kern: GitHub-Releaseprüfung alle zwölf Stunden, manuelle Prüfung, Versionsbanner und architekturgerechter, SHA256-geprüfter Download. Die Beta ohne Developer-ID/Notarisierung wird zunächst bewusst über Finder aktualisiert; direktes Ersetzen der laufenden App und Neustart separat testen. |
| Linux amd64/arm64 | Dieselbe Updateprüfung; das passende DEB wird geprüft in Downloads abgelegt. Installation über vorhandene Paketverwaltung ohne privilegierten Hintergrundprozess. |
| Home Assistant | Versionsstatus in Einstellungen mit Prüfung der veröffentlichten HA-Version; Hinweis auf den App-Shop. Nur Supervisor darf die App aktualisieren. Kein eigener Installer im Container. |
| NAS/Docker | Prüfung der veröffentlichten Container-Version und Bestätigung des GHCR-Image-Manifests; Update im Container-Manager oder per Pull/Recreate mit unverändertem Datenvolume. Keine Docker-Socket-Freigabe an die App. |
| Android Hub | Versionsprüfung und SHA256-geprüfter APK-Download, danach Android-Systeminstaller. Vergleich der APK-Signatur bei gleicher Paket-ID; die Beta 6 hat für den Übergang eine eigene Paket-ID. Für künftige In-Place-Updates ist ein dauerhaft kontrollierter Signaturschlüssel erforderlich. Beta 5 und frühere Testsignaturen können nicht zwingend direkt aktualisiert werden: Transfer/Import mit beibehaltenen Originaldaten testen und dokumentieren; keine Neuinstallation als stilles Update. |
| Raspberry Pi Hub | Eigenes versioniertes Hub-Updatepaket mit SHA256, root-eigenem Sicherungsverzeichnis, atomarem Austausch, Dienstneustart und Rollback bei erkanntem Startfehler. Verfügbarkeitsprüfung in der Oberfläche. Update-Skript ist manuell zu bestätigen. Keine neue SD-Karte für reguläre Updates. Separater Hub-Zweig und reale Zero-W-Hardware testen. |

## Freigabekriterien

- Aktualisierung und Installation funktionieren auf jeder tatsächlich veröffentlichten Architektur, einschließlich Rückkehr bei fehlerhafter Installation.
- Update-Status berücksichtigt ausschließlich tatsächlich verfügbare, geprüfte Artefakte.
- Laufende Drucke, Druckerverbindungen, Statistiken, Einstellungen, Medaillen und
  Server-/Hub-Kopplungen bleiben erhalten.
- Fehler (kein Internet, falsche Prüfsumme, fehlende Berechtigung, nicht
  kompatible Android-Signatur) werden sichtbar und führen nicht zu Teilinstallation.
- Downloads, Versionshinweise und Versionsmanifest erst nach erfolgreichem Build
  und Test veröffentlichen. Keine Vergabe neuer Versionsnummern als Platzhalter
  für fehlende Builds.

Vollständige Paketbuilds und praktische Tests auf den jeweiligen Zielgeräten bleiben vor der Freigabe erforderlich. Die plattformgerechten Installationswege sind absichtlich nicht als unbeaufsichtigte Updates ausgeführt.
