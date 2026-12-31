#!/usr/bin/env python3
"""Testet und baut alle Go-Varianten aus dem Core. Veröffentlicht nichts."""
import os, subprocess, sys, tempfile
from pathlib import Path
from stage import SOURCE, stage

def run(args, cwd, **env):
    print("+", " ".join(map(str, args)), " ".join(f"{k}={v}" for k, v in env.items()), flush=True)
    subprocess.run([str(a) for a in args], cwd=cwd, env={**os.environ, **env}, check=True)

def build(cwd, out, goos, arch):
    env = {"CGO_ENABLED": "0", "GOOS": goos, "GOARCH": arch}
    if arch == "arm":
        env["GOARM"] = "6"
    run(["go", "build", "-buildvcs=false", "-trimpath", "-o", out, "."], cwd, **env)

def main():
    run([sys.executable, "-m", "unittest", "test_stage"], SOURCE)
    with tempfile.TemporaryDirectory() as d:
        temp = Path(d)
        src = stage(temp / "build") / "source"
        # Nacheinander: ein Bambu-Test belegt fest Port 8883.
        for platform in ("homeassistant", "nas"):
            run(["go", "test", "./..."], src / platform)
            for arch in ("amd64", "arm64", "arm"):
                build(src / platform, temp / f"{platform}-{arch}", "linux", arch)
        run(["go", "test", "-c", "-o", temp / "windows-test.exe", "."], src / "windows", GOOS="windows", GOARCH="amd64", CGO_ENABLED="0")
        build(src / "windows", temp / "windows.exe", "windows", "amd64")
        for platform, goos in (("macos", "darwin"), ("linux", "linux")):
            out = temp / platform
            run([sys.executable, src / platform / "prepare.py", out], temp)
            if platform == "linux":
                run(["go", "test", "./..."], out)
            else:
                run(["go", "test", "-c", "-o", temp / "macos-test", "."], out, GOOS="darwin", GOARCH="arm64", CGO_ENABLED="0")
            for arch in ("amd64", "arm64"):
                build(out, temp / f"{platform}-{arch}", goos, arch)
        run(["node", src / "diagnostic-ui-test.mjs"], temp)
        run(["node", src / "buddy-quips-test.mjs"], temp)

if __name__ == "__main__":
    main()
