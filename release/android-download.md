### Android Hub (Beta)

**[itzStats Android Hub 0.2.3 Beta 5 herunterladen (APK)](downloads/itzStats-Hub-0.2.3-beta5.apk?raw=true)**

Android 8 oder neuer. Ein altes Android-Handy kann die Druckstatistik von Bambu- und Prusa-Druckern im Heimnetz erfassen, während der PC ausgeschaltet ist. Starten, Drucker hinzufügen und optional den Autostart aktivieren.

Unter Windows „itzStats Android Hub“ als Datenquelle auswählen, auf dem Handy „PC koppeln“ tippen, den QR-Code scannen und die Verbindung bestätigen. Bei einer Firewall-Rückfrage nur private Netzwerke zulassen. Alternativ den vollständigen Schlüssel mit der Kopierfunktion verwenden.

Beta 5 ist eine separate, mit einem Testschlüssel signierte App. Frühere Versionen können installiert bleiben, aber immer nur einen Tracker gleichzeitig starten. Akkusparfunktionen können den Dauerbetrieb je nach Gerätehersteller beeinträchtigen.

**Umzug auf Android Hub Beta 5:**

1. In Windows 0.6.16 die bisherige Datenquelle wählen (dieser PC oder die alte Android-Beta). Unter Einstellungen → Statistik übertragen eine JSON-Transferdatei erstellen.
2. Die Datei aufs Handy kopieren. Laufende Drucke abschließen, den alten Android-Tracker stoppen und dessen Autostart deaktivieren. Die alte App und ihre Daten nicht löschen.
3. Beta 5 parallel installieren und starten. Unter Einstellungen → Statistik übernehmen die Transferdatei auswählen und importieren.
4. Drucker erneut verbinden und Windows per QR-Code mit der neuen Beta koppeln. Die alte Erfassung ausgeschaltet lassen.

Die Transferdatei enthält abgeschlossene Druckaufträge, Materialwerte und Testdruck-Kennzeichnungen, aber keine Drucker-Zugangscodes. Medaillen werden aus dem Verlauf berechnet. Vorhandene Aufträge werden nicht überschrieben; Duplikate werden übersprungen. Die Datei kann private Modellnamen und Druckerkennungen enthalten. Nicht öffentlich hochladen. Laufende Drucke, Kopplungsschlüssel und individuelle Einstellungen werden nicht übertragen.

