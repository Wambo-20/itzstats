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
| Home Assistant | Versionsanzeige und Hinweis auf den App-Shop; nur Supervisor darf die App aktualisieren. Kein eigener Installer im Container. |
| NAS/Docker | Veröffentlichte Container-Version prüfen; Update im Container-Manager oder per Pull/Recreate mit unverändertem Datenvolume. Keine Docker-Socket-Freigabe an die App. |
| Android Hub | Versionsprüfung und SHA256-Prüfung für die veröffentlichte APK, danach Android-Systeminstaller. Dafür vorab stabile Signatur und Paket-ID sicherstellen. Beta 5 und frühere Testsignaturen können nicht zwingend direkt aktualisiert werden: Transfer/Import mit beibehaltenen Originaldaten testen und dokumentieren; keine Neuinstallation als stilles Update. |
| Raspberry Pi Hub | Eigenes versioniertes Hub-Updatepaket und begrenzter Update-Dienst; SHA256, Sicherung, atomarer Austausch, Dienstneustart und Rollback. Keine neue SD-Karte für reguläre Updates. Separater Hub-Zweig und reale Zero-W-Hardware testen. |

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

Desktop-Implementierung in diesem Zweig: geprüftes Herunterladen und
Versionsprüfung. Automatisches Ersetzen, Android/NAS/Pi-Integration und
vollständige plattformspezifische Veröffentlichung sind noch nicht abgeschlossen.
