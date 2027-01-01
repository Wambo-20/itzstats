#!/usr/bin/env bash
set -euo pipefail
arch="$1"
electron="$2"
root="$(cd -- "$(dirname -- "$0")/../.." && pwd)"
stage="$RUNNER_TEMP/linux-core"
python3 "$root/source/linux/prepare.py" "$stage"
# Echtheitsnachweis: neuer Schlüssel je Paket, nur der öffentliche Teil wird weitergegeben.
seal="$(go run "$root/source/seal/main.go" "${GITHUB_WORKSPACE:-$PWD}/online-key.txt")"
test "${#seal}" = 43
echo "::add-mask::$seal"
(cd "$stage" && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -buildvcs=false -trimpath -ldflags="-s -w -X main.onlineSealSeed=$seal" -o "$RUNNER_TEMP/itzstats-core" .)
grep -qFe "$seal" "$RUNNER_TEMP/itzstats-core"
if [ "$arch" = amd64 ]; then
 (cd "$stage" && go test ./...)
 sed 's/Dieser Mac/Dieser PC/' "$root/source/macos/smoke.py" > "$RUNNER_TEMP/smoke.py"
 python3 "$RUNNER_TEMP/smoke.py" "$RUNNER_TEMP/itzstats-core"
fi
cd "$RUNNER_TEMP"
version=v45.8.2
file="electron-$version-linux-$electron.zip"
base="https://github.com/electron/electron/releases/download/$version"
curl -fsSL --retry 3 "$base/SHASUMS256.txt" -o SHASUMS256.txt
curl -fsSL --retry 3 "$base/$file" -o "$file"
awk -v f="$file" '$2==f || $2=="*"f {print $1"  "f; n++} END {if(n!=1)exit 1}' SHASUMS256.txt | sha256sum -c -
pkg="$RUNNER_TEMP/pkg"
app="$pkg/opt/itzstats"
mkdir -p "$app" "$pkg/DEBIAN" "$pkg/usr/bin" "$pkg/usr/share/applications" "$pkg/usr/share/icons/hicolor/256x256/apps" "$pkg/usr/share/doc/itzstats"
unzip -q "$file" -d "$app"
mv "$app/electron" "$app/itzstats"
chmod 4755 "$app/chrome-sandbox"
rm "$app/resources/default_app.asar"
mkdir "$app/resources/app"
cp "$root/source/linux/main.js" "$app/resources/app/"
cp "$root/source/macos/electron/"{preload.js,package.json} "$app/resources/app/"
install -m 755 "$RUNNER_TEMP/itzstats-core" "$app/resources/itzstats-core"
cp "$root/source/windows/buddy.png" "$app/resources/buddy.png"
python3 "$root/source/macos/icon.py" "$root/source/windows/app.ico" "$app/resources/itzstats.png"
cp "$app/resources/itzstats.png" "$pkg/usr/share/icons/hicolor/256x256/apps/itzstats.png"
cp "$root/LICENSE" "$pkg/usr/share/doc/itzstats/copyright"
cp "$root/source/linux/INSTALLATION.md" "$pkg/usr/share/doc/itzstats/"
cat > "$pkg/usr/bin/itzstats" <<'EOF'
#!/bin/sh
exec /opt/itzstats/itzstats "$@"
EOF
chmod 755 "$pkg/usr/bin/itzstats"
cat > "$pkg/usr/share/applications/itzstats.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=itzStats
Comment=Lokale 3D-Druckstatistik
Exec=itzstats
Icon=itzstats
Terminal=false
Categories=Utility;
StartupWMClass=itzStats
EOF
cat > "$pkg/DEBIAN/control" <<EOF
Package: itzstats
Version: 0.0.0~beta1
Architecture: $arch
Maintainer: itzdruckt
Section: utils
Priority: optional
Depends: libgtk-3-0t64 | libgtk-3-0, libnss3, libnspr4, libasound2t64 | libasound2, libatk-bridge2.0-0t64 | libatk-bridge2.0-0, libcups2t64 | libcups2, libdrm2, libgbm1, libx11-6, libxcomposite1, libxdamage1, libxext6, libxfixes3, libxrandr2, libxkbcommon0, libpango-1.0-0, libcairo2, libdbus-1-3, xdg-utils
Description: Lokale 3D-Druckstatistik und Buddy
 Eigenstaendige Desktop-App mit lokalem Tracker und Hub-Verbindung.
EOF
mkdir -p "$RUNNER_TEMP/linux-dist"
deb="$RUNNER_TEMP/linux-dist/itzStats-0.0.0-Linux-$arch.deb"
dpkg-deb --root-owner-group --build "$pkg" "$deb"
dpkg-deb --info "$deb"
if [ "$arch" = amd64 ]; then
 sudo apt-get install -y "$deb" xvfb xauth
 test -u /opt/itzstats/chrome-sandbox
 # Run as ordinary runner user, retaining Chromium's sandbox.
 mkdir -p "$RUNNER_TEMP/gui-config"
 XDG_CONFIG_HOME="$RUNNER_TEMP/gui-config" timeout 60s xvfb-run -a /usr/bin/itzstats --itzstats-smoke
fi
