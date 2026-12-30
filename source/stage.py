#!/usr/bin/env python3
"""Baut aus Core, Plattformadaptern und Overlays den vollständigen Build-Ordner.

Der erzeugte Ordner ist ein Wegwerfprodukt. Änderungen gehören nach core/,
platforms/ oder overlays/, nie in den erzeugten Ordner.
"""
import argparse, hashlib, json, re, shutil, subprocess, sys
from pathlib import Path

SOURCE = Path(__file__).resolve().parent
REPO = SOURCE.parent
PLATFORMS = ("homeassistant", "nas", "windows")
PLACEHOLDER = "0.0.0"
VERSION = re.compile(r"(0|[1-9]\d{0,2})\.(0|[1-9]\d?)\.(0|[1-9]\d?)")
# Dateien mit Versionsplatzhalter und erwartete Anzahl. Eine Abweichung bricht ab,
# damit kein Paket mit falscher Versionsnummer entsteht.
STAMPED = {
    "source/windows/release_check.go": 1,
    "source/macos/main.go": 1,
    "source/macos/smoke.py": 1,
    "source/macos/Info.plist": 1,
    "source/macos/electron/package.py": 2,
    "source/macos/electron/package.json": 1,
    "source/macos/electron/INSTALLATION-macOS.md": 1,
    "source/linux/main.js": 1,
    "source/linux/package.sh": 2,
    "source/linux/INSTALLATION.md": 2,
}

def digest(data):
    return hashlib.sha256(data).hexdigest()

def load_json(name):
    return json.loads((SOURCE / name).read_text(encoding="utf-8"))

def read_version():
    return (REPO / "release/version.txt").read_text(encoding="utf-8").strip()

def android_code(version):
    """Fortlaufende Android-Versionsnummer, z. B. 0.7.0 -> 700."""
    major, minor, patch = map(int, version.split("."))
    return major * 10000 + minor * 100 + patch

def apply_overlay(data, hunks, label):
    """Plattformabweichung kontextgenau anwenden; bei Konflikt mit dem Core abbrechen."""
    lines = data.decode("utf-8").splitlines(keepends=True)
    start = 0
    for h in hunks:
        old, new = h["old"], h["new"]
        matches = [i for i in range(start, len(lines) - len(old) + 1) if lines[i:i + len(old)] == old]
        if len(matches) != 1:
            raise ValueError(f"{label}: Overlay passt an {len(matches)} Stellen; mit dem Core abgleichen")
        i = matches[0]
        lines[i:i + len(old)] = new
        start = i + len(new)
    return "".join(lines).encode("utf-8")

def platform_files(platform, spec):
    """Liefert (Pfad, Inhalt, Dateimodus) für eine Plattform."""
    for path, item in spec.items():
        kind = item["kind"]
        if kind == "core":
            data = (SOURCE / "core" / path).read_bytes()
        elif kind == "overlay":
            data = apply_overlay((SOURCE / "core" / path).read_bytes(), load_json(item["overlay"]), f"{platform}/{path}")
        elif kind == "adapter":
            data = (SOURCE / "platforms" / platform / path).read_bytes()
        else:
            raise ValueError(f"Unbekannte Dateiart: {kind}")
        yield path, data, item["mode"]

def stamp(dest, version):
    pattern = re.compile(r"(?<![\d.])" + re.escape(PLACEHOLDER) + r"(?![\d.]|-\d)")
    for name, count in STAMPED.items():
        p = dest / name
        text, n = pattern.subn(version, p.read_text(encoding="utf-8"))
        if n != count:
            raise ValueError(f"{name}: {n} statt {count} Versionsplatzhalter")
        p.write_text(text, encoding="utf-8")

def stage(dest, version=None):
    version = version or read_version()
    if not VERSION.fullmatch(version):
        raise ValueError(f"Ungültige Versionsnummer: {version}")
    dest = Path(dest).resolve()
    if dest.exists():
        raise FileExistsError(f"Zielordner darf nicht existieren: {dest}")
    if dest == SOURCE or SOURCE in dest.parents:
        raise ValueError("Zielordner muss außerhalb von source/ liegen")
    manifest = load_json("manifest.json")
    try:
        (dest / "source").mkdir(parents=True)
        for name in ("hub", "itzstats", "nas", "release"):
            shutil.copytree(REPO / name, dest / name)
        shutil.copyfile(REPO / "LICENSE", dest / "LICENSE")
        for item in SOURCE.iterdir():
            if item.name in ("core", "platforms", "overlays", "__pycache__"):
                continue
            target = dest / "source" / item.name
            shutil.copytree(item, target) if item.is_dir() else shutil.copy(item, target)
        for platform in PLATFORMS:
            for path, data, mode in platform_files(platform, manifest["platforms"][platform]):
                output = dest / "source" / platform / path
                output.parent.mkdir(parents=True, exist_ok=True)
                output.write_bytes(data)
                output.chmod(mode)
        stamp(dest, version)
        (dest / "release/version.txt").write_text(version + "\n")
        # Symbol und Versionsangabe der Windows-EXE gehören immer zur gebauten Version.
        subprocess.run([sys.executable, str(dest / "source/windows/version_resource.py")], check=True)
        return dest
    except Exception:
        shutil.rmtree(dest, ignore_errors=True)
        raise

def verify(dest):
    """Vergleicht mit dem abgeglichenen Ausgangsstand 0.6.20 (reference-lock.json)."""
    prefixes = tuple(f"source/{p}/" for p in PLATFORMS)
    expected = {k: v for k, v in load_json("reference-lock.json")["files"].items() if k.startswith(prefixes)}
    actual = {f.relative_to(dest).as_posix(): digest(f.read_bytes())
              for p in PLATFORMS for f in (dest / "source" / p).rglob("*") if f.is_file()}
    # Wird bei jedem Build erzeugt; die eingecheckte alte Fassung trug eine ältere Versionsnummer.
    for files in (expected, actual):
        files.pop("source/windows/icon_windows_amd64.syso", None)
    return sorted(k for k in set(expected) | set(actual) if expected.get(k) != actual.get(k))

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("destination", type=Path)
    parser.add_argument("--version", help="statt release/version.txt")
    parser.add_argument("--verify", action="store_true", help="mit dem Ausgangsstand 0.6.20 vergleichen")
    args = parser.parse_args()
    dest = stage(args.destination, args.version)
    if args.verify and (changed := verify(dest)):
        sys.exit("Abweichend vom Ausgangsstand:\n" + "\n".join(changed))
    print(dest)

if __name__ == "__main__":
    main()
