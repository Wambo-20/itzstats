#!/bin/bash
set -euo pipefail
umask 077
[[ $EUID -eq 0 ]] || { echo 'Bitte mit sudo bash install.sh starten.' >&2; exit 1; }
here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
cd "$here"
sha256sum -c SHA256.txt
case "$(uname -m):$(getconf LONG_BIT)" in
 aarch64:64) binary=itzstats-arm64 ;;
 armv6l:32|armv7l:32|armv8l:32|aarch64:32) binary=itzstats-armv6 ;;
 *) echo 'Nicht unterstützte Hardware. Raspberry Pi OS 32 oder 64 Bit verwenden.' >&2; exit 1 ;;
esac
[[ -d /boot/firmware && -d /etc/systemd/system ]] || { echo 'Raspberry Pi OS Bookworm/Trixie erforderlich.' >&2; exit 1; }
if [[ ! -s /etc/itzstats/hub-password ]]; then
 export LC_ALL=C
 read -r -s -p 'Neues itzStats Hub Passwort (mind. 14 Zeichen, keine Leerzeichen): ' password
 echo
 [[ "$password" =~ ^[!-~]{14,128}$ && "$password" != BitteAendern1234 ]] || { echo 'Ungültiges Passwort.' >&2; exit 1; }
 install -d -m 0700 /etc/itzstats
 tmp=$(mktemp /etc/itzstats/password.XXXXXX)
 trap 'rm -f -- "$tmp"' EXIT
 printf '%s\n' "$password" > "$tmp"
 mv -T "$tmp" /etc/itzstats/hub-password
 sync -f /etc/itzstats
fi
install -d -m 0755 /usr/local/lib/itzstats /usr/local/share/doc/itzstats-hub
install -m 0755 "$binary" /usr/local/lib/itzstats/itzstats
install -m 0755 hub-init.sh /usr/local/lib/itzstats/hub-init
install -m 0755 hub-start.sh /usr/local/lib/itzstats/hub-start
install -m 0644 itzstats-hub*.service /etc/systemd/system/
install -m 0644 LICENSE.txt Lizenzen.txt README.md /usr/local/share/doc/itzstats-hub/
systemctl daemon-reload
systemctl enable itzstats-hub.service
systemctl restart itzstats-hub-init.service
systemctl restart itzstats-hub.service
echo "itzStats Hub: https://$(hostname).local:8765"
echo 'Status: systemctl status itzstats-hub --no-pager'
