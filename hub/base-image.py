#!/usr/bin/env python3
"""Find the official currently advertised Raspberry Pi OS Lite 32-bit image.
Keep the exact metadata so the build can be reproduced and checked later."""
import json
import re
import sys
import urllib.parse
import urllib.request
from pathlib import Path

CATALOG = "https://downloads.raspberrypi.com/os_list_imagingutility_v4.json"
out = Path(sys.argv[1])
out.mkdir(parents=True, exist_ok=True)

def allowed(url):
    u = urllib.parse.urlparse(url)
    return u.scheme == "https" and u.hostname == "downloads.raspberrypi.com" and not u.username and not u.password

def fetch(url):
    if not allowed(url):
        raise ValueError(f"Untrusted catalog URL: {url}")
    with urllib.request.urlopen(url, timeout=60) as response:
        if not allowed(response.url):
            raise ValueError("Unexpected catalog redirect")
        return json.load(response)

catalog = fetch(CATALOG)
visited = {CATALOG}
def entries(items):
    for entry in items:
        yield entry
        yield from entries(entry.get("subitems", []))
        link = entry.get("subitems_url")
        if link and link not in visited:
            url = urllib.parse.urljoin(CATALOG, link)
            if allowed(url) and url not in visited:
                visited.add(url)
                yield from entries(fetch(url).get("os_list", []))

base = next((e for e in entries(catalog["os_list"])
    if allowed(e.get("url", "")) and "/raspios_lite_armhf/images/" in e["url"]
    and e["url"].endswith(".img.xz")
    and e.get("init_format") in ("cloudinit-rpi", "systemd")), None)
if base is None:
    raise SystemExit("Official compatible 32-bit Lite image not found.")
assert re.fullmatch(r"[a-fA-F0-9]{64}", base["extract_sha256"])
assert 0 < int(base["extract_size"]) < 12 * 1024**3
assert 0 < int(base["image_download_size"]) < 2 * 1024**3
(out / "base-image.json").write_text(json.dumps(base, ensure_ascii=False, indent=2) + "\n")
(out / "catalog.json").write_text(json.dumps({k:v for k,v in catalog.items() if k != "os_list"}, ensure_ascii=False, indent=2) + "\n")
print(base["url"])
