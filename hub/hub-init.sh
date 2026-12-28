#!/bin/bash
set -euo pipefail
umask 077
boot=${1:-/boot/firmware}
config=${2:-/etc/itzstats}
password_file="$boot/itzstats-password.txt"
stored="$config/hub-password"
# Do not replace an already configured password on later boots.
if [[ -s "$stored" ]]; then
  exit 0
fi
if [[ ! -f "$password_file" || -L "$password_file" ]]; then
  echo 'itzStats Hub: itzstats-password.txt auf der bootfs-Partition fehlt.' >&2
  exit 1
fi
[[ $(wc -c < "$password_file") -le 256 ]] || { echo 'itzStats Hub: ungültige Passwortdatei.' >&2; exit 1; }
mapfile -t lines < "$password_file"
[[ ${#lines[@]} -eq 1 ]] || { echo 'itzStats Hub: genau eine Passwortzeile erforderlich.' >&2; exit 1; }
password=${lines[0]%$'\r'}
password=${password#$'\xef\xbb\xbf'}
export LC_ALL=C
if [[ ! "$password" =~ ^[!-~]{14,128}$ || "$password" == BitteAendern1234 ]]; then
  echo 'itzStats Hub: individuelles Passwort mit 14 bis 128 druckbaren ASCII-Zeichen, ohne Leerzeichen, erforderlich.' >&2
  exit 1
fi
mkdir -p -m 0700 "$config"
chmod 0700 "$config"
tmp=$(mktemp "$config/password.XXXXXX")
trap 'rm -f -- "$tmp"' EXIT
printf '%s\n' "$password" > "$tmp"
chmod 0600 "$tmp"
sync -f "$tmp"
mv -T "$tmp" "$stored"
sync -f "$config"
rm -f -- "$password_file"
sync -f "$boot"
echo 'itzStats Hub: Passwort eingerichtet.'
