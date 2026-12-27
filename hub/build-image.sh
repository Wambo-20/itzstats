#!/bin/bash
set -euo pipefail
here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
binary=$(realpath "$1")
out=$(realpath -m "$2")
root=$(realpath "$here/..")
mkdir -p "$out"
work=$(mktemp -d)
loop=
mounted=false
cleanup(){
 if mountpoint -q "$work/root"; then sudo umount "$work/root"; fi
 if [[ -n "$loop" ]]; then sudo losetup -d "$loop"; fi
 rm -rf -- "$work"
}
trap cleanup EXIT
mkdir "$work/root"
# The upstream catalog explicitly describes its customization format, and
# provides the SHA256 of the UNCOMPRESSED official disk image.
url=$(python3 "$here/base-image.py" "$work")
curl --fail --location --retry 3 --proto '=https' --proto-redir '=https' "$url" -o "$work/base.img.xz"
expected=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["extract_sha256"])' "$work/base-image.json")
xz -d -T2 "$work/base.img.xz"
printf '%s  %s\n' "$expected" "$work/base.img" | sha256sum -c -
expected_size=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["extract_size"])' "$work/base-image.json")
test "$(stat -c '%s' "$work/base.img")" = "$expected_size"
mv "$work/base.img" "$work/itzStats-Hub.img"
# Only attach our newly downloaded image, never a physical drive.
loop=$(sudo losetup --find --show --partscan "$work/itzStats-Hub.img")
sudo udevadm settle
for i in {1..20}; do [[ -b "${loop}p2" ]] && break; sleep 1; done
[[ $(sudo blkid -s TYPE -o value "${loop}p2") == ext4 ]]
[[ $(sudo blkid -s TYPE -o value "${loop}p1") == vfat ]]
sudo mount "${loop}p2" "$work/root"
r="$work/root"
# Refuse an unexpected distribution/partition layout.
sudo test -f "$r/etc/os-release"
sudo grep -Eq '^VERSION_CODENAME=(trixie|bookworm)$' "$r/etc/os-release"
sudo grep -q '/boot/firmware' "$r/etc/fstab"
sudo test ! -e "$r/etc/itzstats/hub-password"
sudo install -d -m 0755 "$r/usr/local/lib/itzstats" "$r/usr/local/share/doc/itzstats-hub" "$r/etc/systemd/system/multi-user.target.wants"
sudo install -m 0755 "$binary" "$r/usr/local/lib/itzstats/itzstats"
sudo install -m 0755 "$here/hub-start.sh" "$r/usr/local/lib/itzstats/hub-start"
sudo install -m 0755 "$here/hub-init.sh" "$r/usr/local/lib/itzstats/hub-init"
sudo install -m 0644 "$here"/itzstats-hub*.service "$r/etc/systemd/system/"
sudo ln -s /etc/systemd/system/itzstats-hub.service "$r/etc/systemd/system/multi-user.target.wants/itzstats-hub.service"
sudo install -m 0644 "$root/LICENSE" "$r/usr/local/share/doc/itzstats-hub/LICENSE.txt"
sudo install -m 0644 "$root/source/THIRD-PARTY-LICENSES.txt" "$r/usr/local/share/doc/itzstats-hub/Lizenzen.txt"
sudo install -m 0644 "$here/README.md" "$r/usr/local/share/doc/itzstats-hub/"
sudo install -m 0644 "$work/base-image.json" "$r/usr/local/share/doc/itzstats-hub/base-image.json"
# Verify the installed files and service wiring without executing ARM programs on x86.
sudo cmp "$binary" "$r/usr/local/lib/itzstats/itzstats"
sudo test -x "$r/usr/local/lib/itzstats/hub-init"
sudo test -L "$r/etc/systemd/system/multi-user.target.wants/itzstats-hub.service"
sudo test ! -e "$r/var/lib/itzstats/statistik.db"
sync
sudo umount "$r"
sudo losetup -d "$loop"
loop=
# Keep the raw image hash for Imager's write verification.
sha=$(sha256sum "$work/itzStats-Hub.img" | cut -d' ' -f1)
size=$(stat -c '%s' "$work/itzStats-Hub.img")
xz -T2 -3 "$work/itzStats-Hub.img"
mv "$work/itzStats-Hub.img.xz" "$out/"
cp "$work/base-image.json" "$out/"
python3 "$here/make-manifest.py" "$work/base-image.json" "$work/catalog.json" "$out" "$sha" "$size"
cp "$here/README.md" "$out/Anleitung.md"
cp "$here/Hub-Passwort.html" "$out/"
cp "$here/itzStats-Hub-Installieren.cmd" "$out/"
cp "$root/LICENSE" "$out/LICENSE.txt"
cp "$root/source/THIRD-PARTY-LICENSES.txt" "$out/Lizenzen.txt"
(cd "$out" && sha256sum itzStats-Hub.img.xz > SHA256.txt)
echo 'Image and Imager manifest verified and packaged.'
