#!/usr/bin/env python3
"""Adapt the original OS manifest, preserving Imager's hardware and init metadata."""
import datetime
import json
import sys
from pathlib import Path
base_path, catalog_path, output, sha, size = sys.argv[1:]
out = Path(output)
base = json.loads(Path(base_path).read_text())
catalog = json.loads(Path(catalog_path).read_text())
entry = {
    "name": "itzStats Hub 0.1.0 Beta (32 Bit)",
    "description": "Lokaler 24/7-Statistikserver für Raspberry Pi Zero W und Zero 2 W",
    "url": "LOCAL_IMAGE_URI",
    "icon": base.get("icon", ""),
    "release_date": datetime.date.today().isoformat(),
    "website": "https://github.com/Wambo-20/itzstats",
    "extract_sha256": sha,
    "extract_size": int(size),
    "image_download_size": (out / "itzStats-Hub.img.xz").stat().st_size,
    "devices": base["devices"],
    "init_format": base["init_format"],
}
for key in ("architecture", "capabilities", "matching_type"):
    if key in base:
        entry[key] = base[key]
# The published catalog controls valid Pi device IDs, and the original
# customization format is necessary with Raspberry Pi Imager 2.x.
catalog["os_list"] = [entry]
(out / "imager-template.json").write_text(json.dumps(catalog, indent=2, ensure_ascii=False)+"\n")
