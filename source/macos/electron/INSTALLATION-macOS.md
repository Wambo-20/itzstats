### Installation auf dem Mac

1. Lade die passende Datei oben herunter. Im Apple-Menü unter **Über diesen Mac** siehst du, ob dein Mac einen Apple Chip oder einen Intel Prozessor hat.
2. Öffne die Datei per Doppelklick und zieh das itzStats-Symbol im Fenster auf den Ordner **Programme**. Hast du schon eine ältere Version, beende sie vorher und wähle **Ersetzen**. Bis Version 0.7.1 ist es ein ZIP: entpacken und **itzStats.app** im Finder in **Programme** ziehen.
3. Starte itzStats aus **Programme**. Falls macOS eine Sicherheitsmeldung zeigt, schließe sie und prüfe unter **Systemeinstellungen → Datenschutz & Sicherheit**, ob **Dennoch öffnen** für itzStats angeboten wird.

### Wenn macOS „itzStats ist beschädigt“ meldet

Die Beta ist nicht von Apple notarisiert. Bei einem früheren ZIP war außerdem die Signatur des Electron-Pakets fehlerhaft. Verwende den folgenden Weg nur für den Download aus dem [offiziellen itzStats-Release](https://github.com/Wambo-20/itzstats/releases/tag/macos-v0.0.0-beta.1). Vergleiche vorher die SHA256-Prüfsumme der Datei mit der Datei `SHA256-macOS.txt` im Release. Tippe dazu `shasum -a 256` mit einem Leerzeichen dahinter ins Terminal, zieh die Datei ins Fenster und drücke Enter.

Wenn die Prüfsumme stimmt und die App in **Programme** liegt, kopiere den ganzen Block ins Terminal. Er signiert die App und ihre Komponenten lokal neu, prüft die Signatur und entfernt erst danach die Download-Quarantäne für diese Kopie. Er benötigt kein `sudo`.

```bash
(
  set -e
  app="/Applications/itzStats.app"
  if [ ! -d "$app" ]; then
    echo "Bitte itzStats.app zuerst in den Ordner Programme ziehen."
    exit 1
  fi

  for helper in "Electron Helper.app" "Electron Helper (Plugin).app" \
    "Electron Helper (Renderer).app" "Electron Helper (GPU).app"; do
    codesign --force --sign - --preserve-metadata=entitlements \
      "$app/Contents/Frameworks/$helper"
  done

  for framework in "Electron Framework" ReactiveObjC Mantle Squirrel; do
    codesign --force --sign - --preserve-metadata=entitlements \
      "$app/Contents/Frameworks/$framework.framework/Versions/Current"
  done

  codesign --force --sign - --preserve-metadata=entitlements "$app"
  codesign --verify --deep --strict --verbose=2 "$app"
  if xattr -p com.apple.quarantine "$app" >/dev/null 2>&1; then
    xattr -dr com.apple.quarantine "$app"
  fi
  open "$app"
)
```

Bricht der Block mit einem Fehler ab, teile die letzten Zeilen im [itzStats-Repository](https://github.com/Wambo-20/itzstats/issues). Wenn itzStats startet, kannst du die App künftig direkt aus **Programme** öffnen oder im Dock behalten. Nach einem Austausch der App kann die Freigabe für die neue Kopie erneut nötig sein.

Unter Einstellungen → Nach Updates suchen prüft itzStats die nächste veröffentlichte Version und lädt das passende, SHA256-geprüfte Paket. Die App nach laufenden Drucken beenden und die vorhandene App in Programme durch die neue ersetzen. Die lokale Statistik liegt separat im Benutzerordner.

Zeigt der Mac danach noch das alte Spulensymbol, zieh itzStats aus dem Dock, starte den Mac neu und zieh die App aus **Programme** wieder ins Dock. macOS merkt sich App-Symbole manchmal über ein Update hinaus.
