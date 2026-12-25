# itzStats

Deine 3D-Druckstatistik. Lokal. Rund um die Uhr.

itzStats erfasst Druckzeit, Druckverlauf sowie den verfügbaren geschätzten Materialverbrauch deiner Bambu Lab Drucker. Medaillen und Druckserien machen aus den Zahlen eine persönliche Sammlung. Die App läuft auf Home Assistant OS auch bei ausgeschaltetem PC.

**Beta:** keine offizielle Bambu Lab oder Home Assistant App. Getestet wurden X1C, H3C und P3C in der bisherigen lokalen Installation. Weitere Drucker sind nicht garantiert kompatibel.

## Installieren

Home Assistant OS: **Einstellungen → Apps → App installieren → Menü (⋮) → Repositories**. Füge dort `https://github.com/Wambo-20/itzStats` hinzu und installiere **itzStats**. Seitenleiste aktivieren und App starten.

Unterstützt: aarch64 (z. B. Green) und amd64. Die App wird aus einem vorgebauten Programm ohne externen Basisimage-Download lokal als Container erstellt. Keine Cloud, kein Konto. Die Drucker müssen im lokalen Netz erreichbar sein.

Bestehende lokale itzStats-Installationen: **Nicht deinstallieren!** Siehe Dokumentation zum Datenumzug. Die Repository-Installation hat einen eigenen Datenbereich.

## Datenschutz

Druckhistorie und Druckerzugänge bleiben lokal. Optionaler verschlüsselter Nur-Lesezugang für die Windows-App im Heimnetz. Port 8766 niemals ins Internet weiterleiten. Zugangscodes, Verbindungsschlüssel, Transferdateien und Drucker-IP-Adressen nicht in Issues veröffentlichen.

## Lizenz

Die installierbaren itzStats-Programme werden hier als Beta zur Nutzung bereitgestellt. Dieses Repository veröffentlicht vorerst nicht den eigenen Quellcode. Drittanbieter-Lizenzen und Quellen: [LICENSES.txt](itzstats/LICENSES.txt), [THIRD-PARTY.md](itzstats/THIRD-PARTY.md).

Feedback und Fehler bitte als GitHub Issue melden.
