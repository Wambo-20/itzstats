# itzStats NAS (Linux amd64)

Beta für Docker auf x86-64 NAS, z. B. Ugreen NASync DXP2800. Unterstützt Bambu Lab und experimentell PrusaLink (Text-G-Code / BGCODE und USB-Dateizugriff) sowie Creality (K2 Combo getestet, andere Modelle experimentell). Die aktuelle Version und Neuerungen stehen in der [Versionshistorie](../CHANGELOG.md). Moonraker gibt es auf dem NAS noch nicht.

## Einmaliger Wechsel vom lokalen TAR-Image

Erst ein Backup des Datenvolumes erstellen (oder ab 0.7.0 unter Einstellungen → Backup eine Backup-Datei speichern). Laufende Version nicht deinstallieren
und das Volume niemals löschen. Im bisherigen Compose-Projekt nur die Image-Zeile auf
`ghcr.io/wambo-20/itzstats-nas:beta` ändern und `pull_policy: never` entfernen.
Passwort, sonstige Einstellungen und Volume `itzstats_data:/data` beibehalten.
Image herunterladen und Container neu bereitstellen. Die Daten bleiben im Volume.

## Weitere Updates

Die Versionen 0.6.18 und 0.6.19 können nicht prüfen, ob es ein Update gibt, und noch
ältere haben keine Updateanzeige. Von dort das neue Image einmal von Hand laden wie
unten beschrieben. Ab 0.6.20 zeigt itzStats neue Versionen selbst an.

Im selben Compose-Verzeichnis:

```sh
docker compose pull itzstats
docker compose up -d itzstats
```

Alternativ im NAS-GUI neues Image herunterladen und Projekt erneut bereitstellen.
Kein automatisches Ersetzen laufender Container. Keine Portweiterleitung ins Internet.

## Neuinstallation

Die Compose-Datei verwenden und ITZSTATS_PASSWORD individuell setzen (mindestens
14 Zeichen). Weboberfläche: http://NAS-IP:8765. Dort erscheint die Anmeldeseite von
itzStats. Der Benutzername ist itzstats, solange du keinen eigenen festlegst.

**Eigener Benutzername (ab 0.9.0):** ITZSTATS_USER setzen, in der Compose-Datei oder in
der .env daneben, und den Container neu bereitstellen. In einer älteren Compose-Datei
die Zeile `ITZSTATS_USER: "deinname"` unter `environment:` ergänzen. Höchstens 64 Zeichen,
kein Doppelpunkt. Danach gilt itzstats nicht mehr.

„Angemeldet bleiben“ merkt sich dieses Gerät 60 Tage und verlängert sich beim Benutzen.
Ein neuer Benutzername oder ein neues Passwort meldet alle Geräte ab. Abmelden geht unter
Einstellungen. Skripte können sich weiter mit Basic Auth anmelden.

Nach drei verschiedenen falschen Passwörtern ist das Gerät, von dem sie kamen, eine
Minute gesperrt, nach dem nächsten falschen fünf Minuten, danach jeweils eine Stunde.
Eine Stunde ohne weiteren Fehler setzt das zurück, ein Neustart des Containers auch.
Port 8766 ist für den verschlüsselten Zugang der Desktop-App im Heimnetz: mit dem
Leseschlüssel nur zum Ansehen, mit einem eigenen Verwaltungsschlüssel auch zum Verwalten.
Das Docker-Image wird jeweils mit Versions-Tag und dem beweglichen Tag beta
veröffentlicht. Linux amd64 auf weiteren Geräten (z. B. Steam Deck) ist noch
nicht praktisch getestet. Voraussetzung ist eine passende Linux-Container-Laufzeit.
