# itzStats Hub: lokale Nur-Lese-API (0.4.0)

Für einen eigenen Anzeige-Client, zum Beispiel auf Steam Deck. Die Hub-Installation
(NAS oder Home Assistant) erfasst weiterhin die Daten. Unter Einstellungen >
Windows verbinden den Verbindungsschlüssel anzeigen. Port 8766 muss aktiviert sein.
Nur im privaten Netzwerk, keine Portweiterleitung.

## Verbindungsschlüssel

Format: `itz1.<cert_sha256_hex>.<token_hex>`. Beide Teile nach itz1 sind je 64
Hex-Zeichen (32 Bytes). Der erste Teil ist der SHA-256-Fingerabdruck des
DER-kodierten Server-Zertifikats, nicht des öffentlichen Schlüssels. Der zweite
Teil ist ein geheimer Bearer-Token. Nur lokal sicher speichern, nicht loggen,
nicht in URLs oder Issues schreiben.

Das Zertifikat ist selbstsigniert: TLS 1.2 oder neuer verwenden und bei jeder
neuen TLS-Verbindung **vor Übertragung des Tokens** den SHA-256-Fingerabdruck
und Gültigkeitszeitraum des tatsächlich präsentierten Blattzertifikats prüfen.
Bei Abweichung Verbindung abbrechen. Nicht blind Zertifikatsprüfung deaktivieren.
Keine HTTP-Weiterleitungen folgen. Nur private IPv4-Adressen zulassen.

## Anfrage

```http
POST /v1/read HTTP/1.1
Host: <private-hub-ip>:8766
Content-Type: application/json
Authorization: Bearer <token_hex>

{"Op":"status"}
```

HTTPS ist zwingend. Maximal 1024 Bytes Anfragekörper. Genau ein JSON-Objekt.
Erlaubte Werte für Op: status, achievements, notificationLog, reminderPrefs.
Antwort bei Erfolg: HTTP 200 mit JSON. Status liefert die Felder devices, jobs,
cur, best und seriesStatus. Beispiel einer leeren Installation (schematisch):

```json
{"devices":[],"jobs":[],"cur":0,"best":0,"seriesStatus":"lost"}
```

seriesStatus: done (heute abgeschlossen), pending (Serie aktiv, heute noch nicht abgeschlossen), lost (keine aktive Serie).

Geräteobjekte: Name, IP, SN, Online, Printing, Progress, Link, Files, Issue.
Druckaufträge: ID, SN, Name, State, Task, File, Plate, Nozzle, Note, Start,
Last, Seconds, Progress, Partial, MD5, CacheNote, CachePlan, Remaining,
RemainingAt, Parts. Start und Last sind Unix-Sekunden. Parts enthält Type,
Color, Grams, Meters, ID. Materialwerte sind Schätzungen aus Druckdateien.
Nicht vorhandene Werte nicht als bestätigten Nullverbrauch behandeln.
Keine Schreiboperationen; bei falschem Token HTTP 401, nicht erlaubter
Operation HTTP 403. Verbindungsschlüssel kann am Hub erneuert werden.
Antworten können mit der Druckhistorie wachsen. Keine persönlichen Daten
öffentlich posten. Änderungen der API in zukünftigen Betas möglich.
