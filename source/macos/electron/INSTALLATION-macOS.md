### Installation auf dem Mac

1. Lade das passende ZIP oben herunter. Unter ** → Über diesen Mac** siehst du, ob dein Mac einen Apple Chip oder einen Intel Prozessor hat.
2. Entpacke das ZIP per Doppelklick. Zieh **itzStats.app** im Finder aus „Downloads“ in **Programme**. Wenn du bereits eine ältere Kopie in „Programme“ hast, beende sie zuerst und wähle beim Kopieren **Ersetzen**.
3. Starte itzStats aus **Programme**. Falls macOS eine Sicherheitsmeldung zeigt, schließe sie und prüfe unter **Systemeinstellungen → Datenschutz & Sicherheit**, ob **Dennoch öffnen** für itzStats angeboten wird.

### Wenn macOS „itzStats ist beschädigt“ meldet

Die Beta ist nicht von Apple notarisiert. Bei einem früheren ZIP war außerdem die Signatur des Electron-Pakets fehlerhaft. Verwende den folgenden Weg nur für das ZIP aus dem [offiziellen itzStats-Release](https://github.com/Wambo-20/itzstats/releases/tag/macos-v0.0.0-beta.1). Vergleiche vorher die SHA256-Prüfsumme des ZIPs mit der Datei `SHA256-macOS.txt` im Release. Tippe dazu `shasum -a 256` mit einem Leerzeichen dahinter ins Terminal, zieh das ZIP ins Fenster und drücke Enter.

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

Unter Einstellungen → Nach Updates suchen prüft itzStats die nächste veröffentlichte Version und lädt das passende, SHA256-geprüfte ZIP. Die App nach laufenden Drucken beenden und die vorhandene App in Programme durch die neue ersetzen. Die lokale Statistik liegt separat im Benutzerordner.

Zeigt der Mac danach noch das alte Spulensymbol, zieh itzStats aus dem Dock, starte den Mac neu und zieh die App aus **Programme** wieder ins Dock. macOS merkt sich App-Symbole manchmal über ein Update hinaus.
