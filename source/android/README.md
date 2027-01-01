# itzStats Android Hub

Eigenständiger Tracker ab Android 8 für Bambu Lab, Prusa und Creality: lokal gespeicherte Statistik, Vordergrunddienst, optionaler Autostart. Windows, macOS und Linux können ihn als Datenquelle verwenden.

1. Die App aus dem [aktuellen Release](../../README.md#android-hub-beta) installieren, starten und Drucker einrichten. Ältere Betas vorher stoppen, damit nicht zwei Tracker gleichzeitig laufen.
2. In der Desktop-App: Einstellungen → Datenquelle ändern → itzStats Android Hub. Dort erscheint ein QR-Code.
3. In Android „PC koppeln“ tippen, den Code scannen und die Berechtigung wählen. Am PC bestätigen und itzStats neu starten.
4. Fragt Windows nach Firewallzugriff, nur private Netzwerke zulassen. Ist die Kopplung blockiert, geht es auch von Hand mit „Schlüssel kopieren“.

Der QR-Code für den PC enthält nur einen kurzlebigen Einmalcode, PC-Adressen und den Fingerabdruck des Zertifikats. Der eigentliche Schlüssel wird verschlüsselt an den PC übertragen.

Der Schalter „Auf anderen Geräten im WLAN öffnen“ ist ab Werk aus. Diese Ansicht (Port 8767) ist nur zum Ansehen und nicht verschlüsselt, also nur im eigenen WLAN nutzen. Keine Portweiterleitung einrichten.

Die App ist seit 0.7.0 mit einem dauerhaften Schlüssel signiert, Updates lassen sich darüber installieren. Der Dauerbetrieb mit ausgeschaltetem Display hängt vom Gerät und seinen Akkusparfunktionen ab.
