import tempfile, unittest
from pathlib import Path
import stage as s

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

if __name__ == "__main__":
    unittest.main()
