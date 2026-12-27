# itzStats Hub für Android

Experimentelle Android-Hub-Beta, basierend auf dem NAS-Tracker. Android 8 oder neuer (ARM64, ARMv7, x86_64). Der Tracker läuft als eigener Prozess in einem Vordergrunddienst mit sichtbarer Benachrichtigung, lokalen Daten und optionalem Autostart nach dem Entsperren nach einem Neustart.

1. APK installieren, App öffnen und Starten wählen.
2. Drucker im eingebetteten Dashboard hinzufügen. Handy und Drucker müssen im selben WLAN sein.
3. Für Windows im Dashboard den gesicherten Lesezugang einrichten und auf dem PC die NAS/Docker-Datenquelle mit der angezeigten WLAN-IP wählen.
4. Tracker bei ausgeschaltetem Display testen. Gegebenenfalls die Akkuoptimierung für die App in den Android-Einstellungen deaktivieren.

Weboberfläche: nur localhost:8765. Der optionale Windows-Lesezugang nutzt den bestehenden authentifizierten TLS-Dienst auf Port 8766. Keine Portweiterleitung ins Internet.

Erste Beta: Bambu und Prusa aus dem NAS-Kern; keine Anycubic-Integration. CSV-Downloads in der eingebetteten WebView, tatsächlicher Dauerbetrieb, OEM-Akkuverhalten und Druckerverbindungen müssen noch auf echten Geräten geprüft werden. Der CI-Testbuild wird mit einem Debug-Schlüssel signiert; vor einem regulären Updatekanal ist ein dauerhafter Signaturschlüssel erforderlich.
