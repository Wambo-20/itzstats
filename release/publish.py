#!/usr/bin/env python3
"""Trägt ein fertig gebautes gemeinsames Release ins Repository ein.

Aufruf im Release-Lauf: publish.py check | publish.py apply DIST
Lädt selbst nichts hoch. Bestehende Installationen lesen ihre Updates aus
updates/, itzstats/config.yaml, nas/VERSION und den GitHub-Releases.
"""
import hashlib, json, re, shutil, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

def names(v):
    return {
        "windows": [f"itzStats-{v}-Windows-x64.zip", f"itzStats-{v}-Setup-x64.exe"],
        "macos": [f"itzStats-{v}-macOS-AppleSilicon.zip", f"itzStats-{v}-macOS-Intel.zip",
                  f"itzStats-{v}-macOS-AppleSilicon.dmg", f"itzStats-{v}-macOS-Intel.dmg"],
        "linux": [f"itzStats-{v}-Linux-amd64.deb", f"itzStats-{v}-Linux-arm64.deb"],
        "hub": [f"itzStats-Hub-{v}-Native.zip"],
        "android": [f"itzStats-Hub-{v}-beta1.apk"],
        "ha": ["itzstats-amd64", "itzstats-arm64"],
        "nas": ["itzstats-amd64"],
    }

# Jeder dieser Baujobs legt den öffentlichen Teil seines Echtheitsnachweises bei (source/core/online_seal.go).
SEALS = ("android", "linux-amd64", "linux-arm64", "macos-amd64", "macos-arm64", "servers", "windows")

def seals(root, dist, v):
    """Ergänzt die Liste, an der itzStats Online offizielle Pakete erkennt. Ältere Einträge bleiben gültig."""
    p = root / "updates/online-keys.json"
    data = json.loads(p.read_text()) if p.exists() else {"format": 1, "keys": []}
    for name in SEALS:
        f = dist / f"seal/seal-{name}/online-key.txt"
        key = f.read_text().strip() if f.is_file() else ""
        if not re.fullmatch(r"[A-Za-z0-9_-]{43}", key):
            sys.exit(f"Echtheitsnachweis fehlt: {name}")
        if key not in [k["key"] for k in data["keys"]]:
            data["keys"].append({"key": key, "version": v, "package": name})
    return p, json.dumps(data, indent=1) + "\n"

def parts(v):
    m = re.fullmatch(r"(\d+)\.(\d+)\.(\d+)", v)
    if not m:
        sys.exit(f"Ungültige Versionsnummer: {v}")
    return tuple(map(int, m.groups()))

def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def current(root):
    read = lambda n: json.loads((root / "updates" / n).read_text())["version"]
    return {"desktop": read("windows.json"), "hub": read("hub.json").split("-")[0], "android": read("android.json")}

def check(root):
    version = (root / "release/version.txt").read_text().strip()
    old = current(root)
    for v in (old["desktop"], old["hub"], old["android"].split("-")[0]):
        if parts(version) <= parts(v):
            sys.exit(f"{version} ist nicht neuer als {v}. release/version.txt erhöhen.")
    if not re.search(rf"^## {re.escape(version)}\b", (root / "CHANGELOG.md").read_text(encoding="utf-8"), re.M):
        sys.exit(f"CHANGELOG.md hat keinen Abschnitt '## {version}'.")
    return version

def replace_once(path, pattern, new):
    text, n = re.subn(pattern, new, path.read_text(encoding="utf-8"), flags=re.M)
    if n != 1:
        sys.exit(f"{path.name}: {n} statt 1 Versionsangabe")
    path.write_text(text, encoding="utf-8")

def update_notes(root, v):
    """Schließt den Changelog-Abschnitt ab und übernimmt ihn für den Add-on-Shop."""
    p = root / "CHANGELOG.md"
    text = re.sub(rf"^## {re.escape(v)}\b.*$", f"## {v}", p.read_text(encoding="utf-8"), count=1, flags=re.M)
    p.write_text(text, encoding="utf-8")
    section = re.search(rf"^## {re.escape(v)}\n(.*?)(?=^## |\Z)", text, re.M | re.S).group(1).strip()
    addon = root / "itzstats/CHANGELOG.md"
    addon.write_text(f"## {v}-ha-beta1\n\n{section}\n\n" + addon.read_text(encoding="utf-8"), encoding="utf-8")
    go = re.search(r"GO_VERSION: '([\d.]+)'", (root / ".github/workflows/build.yml").read_text()).group(1)
    for folder in ("itzstats", "nas"):
        replace_once(root / folder / "THIRD-PARTY.md", r"^- Go [\d.]+: .*$", f"- Go {go}: https://github.com/golang/go/tree/go{go}")

def update_readme(root, v, old):
    """Ersetzt nur Downloadlinks und die Angabe der aktuellen Version."""
    swaps = [
        (f"-v{old['desktop']}-beta.1", f"-v{v}-beta.1"), (f"itzStats-{old['desktop']}-", f"itzStats-{v}-"),
        (f"hub-v{old['hub']}-beta.1", f"hub-v{v}-beta.1"), (f"itzStats-Hub-{old['hub']}-", f"itzStats-Hub-{v}-"),
        (f"android-hub-v{old['android']}/", f"android-hub-v{v}-beta1/"), (f"itzStats-Hub-{old['android']}.apk", f"itzStats-Hub-{v}-beta1.apk"),
        (f"**Aktuelle Beta: {old['desktop']}**", f"**Aktuelle Beta: {v}**"),
    ]
    p = root / "README.md"
    text = original = p.read_text(encoding="utf-8")
    for a, b in swaps:
        # Seit der gemeinsamen Versionsnummer trifft eine frühere Ersetzung schon andere Links mit.
        if a not in original:
            sys.exit(f"README.md: '{a}' nicht gefunden")
        text = text.replace(a, b)
    # Das ZIP bleibt für Updates vorhandener Installationen; zum Herunterladen gibt es das DMG.
    for arch in ("AppleSilicon", "Intel"):
        text = text.replace(f"-{v}-macOS-{arch}.zip", f"-{v}-macOS-{arch}.dmg")
    # Bisherige Windows-Version in das Archiv übernehmen.
    marker = "[Vorherige Version 0.4.1]"
    if marker not in text:
        sys.exit("README.md: Archivzeile nicht gefunden")
    text = text.replace(marker, f"[Version {old['desktop']}](downloads/itzStats-{old['desktop']}-Windows-x64.zip?raw=true) · {marker}", 1)
    p.write_text(text, encoding="utf-8")

def apply(root, dist):
    v = check(root)
    old = current(root)
    files = {k: [dist / k / n for n in ns] for k, ns in names(v).items()}
    missing = [str(f) for fs in files.values() for f in fs if not f.is_file() or not f.stat().st_size]
    if missing:
        sys.exit("Es fehlen Pakete, nichts veröffentlicht:\n" + "\n".join(missing))
    keys, text = seals(root, dist, v)
    keys.write_text(text)
    for f in files["ha"]:
        shutil.copy(f, root / "itzstats" / f.name)
    shutil.copy(files["nas"][0], root / "nas")
    for folder, fs in (("itzstats", files["ha"]), ("nas", files["nas"])):
        (root / folder / "SHA256.txt").write_text("".join(f"{sha(f)}  {f.name}\n" for f in fs))
    replace_once(root / "itzstats/config.yaml", r"^version: .*$", f'version: "{v}-ha-beta1"')
    # Für alle Home-Assistant-Benutzer öffnen: nur zusammen mit einem Programm, das selbst
    # zwischen Admin und Nur-Ansehen unterscheidet. Home Assistant liest diese Datei direkt aus main.
    replace_once(root / "itzstats/config.yaml", r"^panel_admin: .*$", "panel_admin: false")
    for n in ("Dockerfile", "Dockerfile.aarch64", "Dockerfile.amd64"):
        replace_once(root / "itzstats" / n, r'io\.hass\.version="[^"]+"', f'io.hass.version="{v}-ha-beta1"')
    (root / "nas/VERSION").write_text(f"{v}-beta1\n")
    replace_once(root / "nas/Dockerfile", r'image\.version="[^"]+"', f'image.version="{v}-beta1"')
    with (root / "downloads/SHA256.txt").open("a") as sums:
        for f in files["windows"]:
            shutil.copy(f, root / "downloads")
            sums.write(f"\n{sha(f)}  {f.name}\n")
    write = lambda n, d: (root / "updates" / n).write_text(json.dumps(d) + "\n")
    write("windows.json", {"version": v, "sha256": sha(files["windows"][0])})
    write("hub.json", {"version": f"{v}-hub-beta1"})
    apk = files["android"][0]
    write("android.json", {"version": f"{v}-beta1", "artifact": apk.name, "tag": f"android-hub-v{v}-beta1", "sha256": sha(apk)})
    update_readme(root, v, old)
    update_notes(root, v)
    # Prüfsummendateien unter den Namen, die vorhandene Apps erwarten.
    for kind, name in (("macos", "SHA256-macOS.txt"), ("linux", "SHA256-Linux.txt"), ("hub", "SHA256.txt"), ("android", "SHA256SUMS.txt")):
        (dist / kind / name).write_text("".join(f"{sha(f)}  {f.name}\n" for f in files[kind]))

if __name__ == "__main__":
    if sys.argv[1:] == ["check"]:
        print(check(ROOT))
    elif len(sys.argv) == 3 and sys.argv[1] == "apply":
        apply(ROOT, Path(sys.argv[2]).resolve())
    else:
        sys.exit(__doc__)
