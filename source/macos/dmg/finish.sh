#!/usr/bin/env bash
# Signiert die fertige App lokal (ohne Apple-Konto) und packt ZIP und Installationsfenster.
# Läuft nur auf macOS: finish.sh APP-ZIP ZIELORDNER NAME
set -euo pipefail
source_zip="$1"
out="$2"
name="$3"
here="$(cd -- "$(dirname -- "$0")" && pwd)"
work="$(mktemp -d)"
mkdir -p "$out"
ditto -x -k "$source_zip" "$work/app"
app="$work/app/itzStats.app"

# Von innen nach außen, sonst meldet macOS die App als beschädigt.
# Die Intel-Fassung von Electron kommt ganz ohne Signaturen, daher zuerst jede einzelne Programmdatei.
# Tiefste zuerst: Eine Framework-Datei lässt sich erst signieren, wenn ihre Hilfsprogramme signiert sind.
find "$app/Contents/Frameworks" -type f | awk -F/ '{print NF "\t" $0}' | sort -rn | cut -f2- | while IFS= read -r binary; do
  case "$(file -b "$binary")" in *Mach-O*) codesign --force --sign - "$binary" ;; esac
done
for framework in "Electron Framework" ReactiveObjC Mantle Squirrel; do
  codesign --force --sign - "$app/Contents/Frameworks/$framework.framework/Versions/Current"
done
for helper in "$app/Contents/Frameworks/"*.app; do codesign --force --sign - "$helper"; done
codesign --force --sign - "$app"
codesign --verify --deep --strict --verbose=2 "$app"

# Das ZIP brauchen vorhandene Installationen für ihre Updates.
ditto -c -k --norsrc "$work/app" "$out/$name.zip"

python3 -m venv "$work/venv"
"$work/venv/bin/pip" install --quiet dmgbuild==1.6.7
"$work/venv/bin/dmgbuild" -s "$here/settings.py" -D app="$app" -D assets="$here" itzStats "$out/$name.dmg"
hdiutil verify "$out/$name.dmg"

# Kontrolle: Inhalt so prüfen, wie ihn Benutzer erhalten.
mount="$work/mount"
hdiutil attach "$out/$name.dmg" -nobrowse -readonly -mountpoint "$mount"
test "$(readlink "$mount/Programme")" = /Applications
codesign --verify --deep --strict "$mount/itzStats.app"
cmp "$mount/itzStats.app/Contents/Resources/itzStats.icns" "$here/../../branding/itzStats.icns"
hdiutil detach "$mount" || { sleep 5; hdiutil detach -force "$mount"; }
