# Anycubic Cloud: experimenteller Lesetest

Dieser Test ist **kein fertiger Druckertreiber**. Er verändert den Drucker nicht und schaltet ihn nicht in den LAN-only-Modus. Er ist unabhängig von Home Assistant und läuft mit Python 3 (Windows, Linux, NAS und Raspberry Pi). Getestet werden Cloud-Druckerliste, letzter Druckauftrag, Zeit, Fortschritt, geplante Materialwerte, gemeldete Filamentlänge und ACE-Slots. Fehlende Werte bleiben unbekannt.

## Wichtige Einschränkung

Die Cloud-Schnittstelle ist nicht offiziell dokumentiert. Die untersuchte [Clean-Room-Protokolldokumentation](https://github.com/Nino6689/anycubic-cloud-client/blob/main/docs/PROTOCOL.md) beschreibt eine zusätzliche App-Signatur, für die eine autorisierte App-ID und ein App-Secret notwendig sind. Ein Web-Token (eigene Sitzung) allein genügt nach dieser Dokumentation nicht. Es sind **keine Hersteller-Schlüssel** in itzStats enthalten. Der normale CN-Code ist kein Cloud-Token. Die benötigten Zugangsdaten müssen zunächst auf einem erlaubten, vom Anbieter unterstützten Weg verfügbar sein. Keine Zugangsdaten an itzStats-Entwickler schicken.

Sobald diese Voraussetzungen gegeben sind: `python probe.py` ausführen und die Zugangsdaten lokal eingeben. Es werden nur drei GET-Anfragen an die europäische Cloud gestellt; keine Speicherung oder Weiterleitung von Tokens. Die Ausgabe ist auf die für Statistiken relevanten Daten begrenzt. Sie enthält keine Kontoinformationen, Drucker-Schlüssel, Datei- oder Druckernamen.

Nur REST, kein MQTT, kein Live-Betrieb, keine Statistikänderungen. Die Planwerte sind keine nachgewiesenen realen Verbrauchswerte. Ein Hardware- oder Cloud-Praxistest steht aus.
