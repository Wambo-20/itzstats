#!/bin/bash
set -euo pipefail
here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
mkdir "$tmp/boot"
init() { bash "$here/hub-init.sh" "$tmp/boot" "$tmp/config"; }
if init; then echo 'Missing credential accepted' >&2; exit 1; fi
printf 'short\n' > "$tmp/boot/itzstats-password.txt"
if init; then echo 'Weak credential accepted' >&2; exit 1; fi
printf 'operator-example-password\nextra\n' > "$tmp/boot/itzstats-password.txt"
if init; then echo 'Multiline credential accepted' >&2; exit 1; fi
[[ ! -e "$tmp/config/hub-password" ]]
printf '\xef\xbb\xbf%s\r\n' 'random-test-password-12345' > "$tmp/boot/itzstats-password.txt"
init
[[ $(cat "$tmp/config/hub-password") == random-test-password-12345 ]]
[[ $(stat -c '%a' "$tmp/config/hub-password") == 600 ]]
[[ ! -e "$tmp/boot/itzstats-password.txt" ]]
init
[[ $(cat "$tmp/config/hub-password") == random-test-password-12345 ]]
echo 'First-boot password setup OK'
