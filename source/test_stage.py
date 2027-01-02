import importlib.util, json, re, shutil, subprocess, tempfile, unittest
from pathlib import Path
import stage as s

REPO = s.REPO

class StageTests(unittest.TestCase):
    def test_all_platforms_share_core_and_version(self):
        with tempfile.TemporaryDirectory() as d:
            out = s.stage(Path(d) / "build", "1.2.3")
            for p in s.PLATFORMS:
                for f in ("stats.go", "core_snapshot.go", "index.html", "achievements.go"):
                    self.assertTrue((out / "source" / p / f).is_file())
            self.assertIn('desktopVersion = "1.2.3"', (out / "source/windows/release_check.go").read_text())
            self.assertIn('desktopVersion = "1.2.3"', (out / "source/macos/main.go").read_text())
            self.assertIn("1.2.3.0".encode("utf-16le"), (out / "source/windows/icon_windows_amd64.syso").read_bytes())
            self.assertIn("Version: 1.2.3~beta1", (out / "source/linux/package.sh").read_text())

    def test_core_change_reaches_platform_or_conflicts(self):
        base = b"line 1\nanchor\nplatform\nline 4\n"
        hunk = [{"old": ["anchor\n", "platform\n"], "new": ["anchor\n", "specific\n"]}]
        self.assertEqual(s.apply_overlay(base + b"update\n", hunk, "t"), b"line 1\nanchor\nspecific\nline 4\nupdate\n")
        for changed in (base.replace(b"platform", b"new"), base + base):
            with self.assertRaises(ValueError):
                s.apply_overlay(changed, hunk, "t")

    def test_overlays_keep_called_functions(self):
        """Ersetzt ein Overlay Core-Code, darf keine weiter aufgerufene Funktion fehlen."""
        declared = lambda page: set(re.findall(r"\bfunction ([\w$]+)\(", page))
        core = declared((s.SOURCE / "core/index.html").read_text(encoding="utf-8"))
        for p, files in s.load_json("manifest.json")["platforms"].items():
            page = next(data for path, data, _ in s.platform_files(p, files) if path == "index.html").decode("utf-8")
            missing = {n for n in core - declared(page) if re.search(r"(?<![\w$.])" + re.escape(n) + r"\(", page)}
            # Steht nur im Ansichtsmodus des Browsers, den es im Desktop-Fenster nicht gibt.
            self.assertEqual(missing - {"browserBuddySettings"}, set(), p)

    def test_choosing_a_file_works_in_every_app(self):
        """Der Knopf, die Aktion und die Freigabe für verbundene Apps gehören zusammen."""
        ops = '"usageChoices", "usagePreview", "usageAssign"'
        for p, files in s.load_json("manifest.json")["platforms"].items():
            page = next(data for path, data, _ in s.platform_files(p, files) if path == "index.html").decode("utf-8")
            self.assertIn('onclick="chooseUsage(', page, p)
            self.assertIn('id="recheckBox"', page, p)
        for path in ("core/server.go", "platforms/windows/main_windows.go", "macos/main.go"):
            self.assertIn('case "recheckAll":', (s.SOURCE / path).read_text(encoding="utf-8"), path)
            self.assertIn(f"case {ops}:", (s.SOURCE / path).read_text(encoding="utf-8"), path)
        for path in ("platforms/windows/main_windows.go", "macos/main.go"):
            self.assertIn(f'"retry", "recheckAll", {ops}', (s.SOURCE / path).read_text(encoding="utf-8"), path)
        for path in ("core/sync.go", "platforms/windows/hub_admin_windows.go"):
            self.assertIn('"retry","recheckAll",' + ops.replace(" ", ""), (s.SOURCE / path).read_text(encoding="utf-8"), path)

    def test_help_opens_in_every_app(self):
        for p, files in s.load_json("manifest.json")["platforms"].items():
            page = next(data for path, data, _ in s.platform_files(p, files) if path == "index.html").decode("utf-8")
            for part in ("function openOnline(", "Hilfe</button>", "onlineLink('hilfe#verbinden'", "onlineLink('hilfe#verbrauch'"):
                self.assertIn(part, page, p)
        for path in ("platforms/windows/main_windows.go", "macos/main.go"):
            self.assertIn('case "openOnline":', (s.SOURCE / path).read_text(encoding="utf-8"), path)

    def test_every_source_file_is_assigned(self):
        """Eine neue Datei darf nicht unbemerkt aus allen Paketen fehlen."""
        used = {"core": set(), "platforms": set(), "overlays": set()}
        for p, files in s.load_json("manifest.json")["platforms"].items():
            for path, item in files.items():
                if item["kind"] == "adapter":
                    used["platforms"].add(f"{p}/{path}")
                else:
                    used["core"].add(path)
                if item["kind"] == "overlay":
                    used["overlays"].add(item["overlay"].removeprefix("overlays/"))
        for folder, names in used.items():
            base = s.SOURCE / folder
            self.assertEqual({f.relative_to(base).as_posix() for f in base.rglob("*") if f.is_file()}, names, folder)

    def test_award_rules_exist_once(self):
        for p, files in s.load_json("manifest.json")["platforms"].items():
            for path in ("achievements.go", "secret_achievements.go", "challenge_2027.go", "plausibility.go", "online_sync.go"):
                self.assertEqual(files[path]["kind"], "core", f"{p}/{path}")

    def test_android_code_increases(self):
        codes = [s.android_code(v) for v in ("0.7.0", "0.7.1", "0.8.0", "1.0.0")]
        self.assertEqual(codes, sorted(set(codes)))
        self.assertGreater(codes[0], 8)
        with self.assertRaises(ValueError):
            s.stage("/nonexistent/x", "0.7.0-beta1")

    def test_consecutive_releases_update_every_link(self):
        spec = importlib.util.spec_from_file_location("publish", REPO / "release/publish.py")
        publish = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(publish)
        with tempfile.TemporaryDirectory() as d:
            root = Path(d) / "repo"
            files = subprocess.run(["git", "ls-files", "README.md", "CHANGELOG.md", "release", "updates", "itzstats", "nas",
                                    "downloads/SHA256.txt", ".github/workflows/build.yml"], cwd=REPO, capture_output=True, text=True, check=True).stdout.split("\n")
            for name in filter(None, files):
                (root / name).parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(REPO / name, root / name)
            for version in ("99.0.0", "99.0.1"):
                (root / "release/version.txt").write_text(version + "\n")
                log = root / "CHANGELOG.md"
                log.write_text(f"## {version}\n\n- Test\n\n" + log.read_text(encoding="utf-8"), encoding="utf-8")
                dist = Path(d) / version
                for kind, names in publish.names(version).items():
                    (dist / kind).mkdir(parents=True)
                    for name in names:
                        (dist / kind / name).write_text(name)
                for i, name in enumerate(publish.SEALS):
                    (dist / f"seal/seal-{name}").mkdir(parents=True)
                    (dist / f"seal/seal-{name}/online-key.txt").write_text(version[-1] + str(i) + "k" * 41 + "\n")
                publish.apply(root, dist)
            keys = json.loads((root / "updates/online-keys.json").read_text())["keys"]
            self.assertEqual([k["version"] for k in keys][-14:], ["99.0.0"] * 7 + ["99.0.1"] * 7)
            # Die Baujobs müssen genau die Namen hochladen, auf die das Release wartet.
            build = (REPO / ".github/workflows/build.yml").read_text(encoding="utf-8")
            names = re.findall(r'name: "?seal-(.+?)"?, path', build)
            found = {n.replace("${{ matrix.arch }}", a) for n in names for a in ("amd64", "arm64")}
            self.assertEqual(found, set(publish.SEALS))
            readme = (root / "README.md").read_text(encoding="utf-8")
            self.assertEqual(readme.count("99.0.0"), 2)  # nur noch der Archivlink
            for arch in ("AppleSilicon", "Intel"):
                self.assertIn(f"/macos-v99.0.1-beta.1/itzStats-99.0.1-macOS-{arch}.dmg", readme)
            self.assertIn("/hub-v99.0.1-beta.1/itzStats-Hub-99.0.1-", readme)
            self.assertIn("/android-hub-v99.0.1-beta1/itzStats-Hub-99.0.1-beta1.apk", readme)

if __name__ == "__main__":
    unittest.main()
