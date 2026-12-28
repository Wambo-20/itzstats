#!/bin/bash
set -euo pipefail
umask 077
[[ $EUID -eq 0 ]] || { echo 'Bitte mit sudo bash update.sh starten.' >&2; exit 1; }
here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
cd "$here"
sha256sum -c SHA256.txt
case "$(uname -m):$(getconf LONG_BIT)" in
 aarch64:64) binary=itzstats-arm64 ;;
 armv6l:32|armv7l:32|armv8l:32|aarch64:32) binary=itzstats-armv6 ;;
 *) echo 'Nicht unterstützte Hardware.' >&2; exit 1 ;;
esac
target=/usr/local/lib/itzstats/itzstats
[[ -s $target && -s /etc/itzstats/hub-password ]] || { echo 'Vorhandene Hub-Installation erforderlich. Für Neuinstallation install.sh verwenden.' >&2; exit 1; }
[[ -t 0 ]] || { echo 'Update muss ausdrücklich bestätigt werden.' >&2; exit 1; }
read -r -p 'Alle laufenden Drucke fertig und Datensicherung vorhanden? [ja/NEIN] ' answer
[[ $answer == ja ]] || exit 1
# Staging and rollback are on the same filesystem. Never replace database,
# encryption keys, TLS certificate or password.
dir=$(dirname "$target")
stage=$(mktemp "$dir/.itzstats-update.XXXXXX")
previous=$(mktemp "$dir/.itzstats-previous.XXXXXX")
trap 'rm -f -- "$stage" "$previous"' EXIT
install -m 0755 "$binary" "$stage"
cp --preserve=mode "$target" "$previous"
systemctl stop itzstats-hub.service
backup_dir=$(mktemp -d /var/lib/itzstats-update-backup.XXXXXX)
if ! cp -a --reflink=auto /var/lib/itzstats/. "$backup_dir/"; then
 systemctl start itzstats-hub.service || true
 echo 'Datensicherung fehlgeschlagen; bisherige Version unverändert.' >&2
 exit 1
fi
echo "Datensicherung: $backup_dir"
if ! mv -T "$stage" "$target" || ! systemctl start itzstats-hub.service; then
 install -m 0755 "$previous" "$target"
 systemctl start itzstats-hub.service || true
 echo 'Update abgebrochen, bisherige Programmdatei wiederhergestellt.' >&2
 exit 1
fi
# Check service after its restart interval, not merely systemctl's initial return.
sleep 15
if ! systemctl is-active --quiet itzstats-hub.service; then
 systemctl stop itzstats-hub.service || true
 install -m 0755 "$previous" "$target"
 systemctl start itzstats-hub.service || true
 echo 'Startprüfung fehlgeschlagen, bisherige Programmdatei wiederhergestellt.' >&2
 exit 1
fi
echo 'Hub aktualisiert. Druckdaten und Einstellungen wurden nicht ersetzt.'
