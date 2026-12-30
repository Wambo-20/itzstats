# itzStats Android Hub 0.2.2 Beta 4

Eigenständiger Tracker ab Android 8. Bambu, Prusa und Creality, lokal gespeicherte Statistik, Vordergrunddienst, optionaler Autostart. Neue Windows-Datenquelle „itzStats Android Hub“.

1. Alle früheren Beta-Tracker stoppen (die Daten bleiben erhalten). Beta 4 ist parallel installiert, da der bisherige CI-Debugschlüssel nicht wiederverwendbar ist.
2. Beta 4 starten und Drucker einrichten.
3. Windows 0.6.15 installieren. Einstellungen → Datenquelle ändern → itzStats Android Hub.
4. QR-Code in Windows anzeigen, in Android „PC koppeln“ tippen, scannen und Berechtigung wählen. Am PC bestätigen und itzStats neu starten.
5. Wenn Windows nach Firewallzugriff fragt: nur private Netzwerke zulassen. Bei blockierter Kopplung bleibt die manuelle Verbindung mit Schaltfläche „Schlüssel kopieren“ verfügbar.
6. Dauerbetrieb mit ausgeschaltetem Display, Neustart und Synchronisation auf echten Geräten testen.

Der QR-Code enthält nur einen kurzlebigen Einmalcode, PC-Adressen und Zertifikat-Fingerabdruck. Der eigentliche Schlüssel wird verschlüsselt an den PC übertragen. Die Daten bleiben lokal. Keine Portweiterleitung.
