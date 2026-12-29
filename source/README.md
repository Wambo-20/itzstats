# itzStats source code

All platforms are built from one shared core (see [the published version history](../CHANGELOG.md)):
- `core/`: canonical tracker, statistics, medals and web interface, based on the Home Assistant variant
- `overlays/`: small, context-checked differences for NAS and Windows
- `platforms/`: files that exist for one platform only
- `manifest.json`: which files each platform receives; `stage.py` assembles them and stops if a difference no longer fits
- `macos/`, `linux/`: desktop shells on top of the assembled Windows variant
- `android/`: Android shell; Android and the Raspberry Pi Hub (`../hub/`) use the NAS variant

`reference-lock.json` holds the checksums of version 0.6.20 from before the move. `python3 source/stage.py DIR --version 0.6.20 --verify` lists every file that differs from it. It is a historical baseline: once the core changes on purpose, differences are expected.

This first public source baseline has no private developer maintenance utilities. Those utilities were unreachable in the distributed application. Local test paths and personal notes were omitted or anonymized. The existing prebuilt beta packages remain unchanged; new builds from this source are functionally intended to be equivalent, not byte-identical to past downloads. No user databases, printer access codes or connection keys are included.

## Build

Requires Python 3.9, Go 1.26.12 and network access for the pinned modules. The Windows application requires Microsoft Edge WebView2 Runtime when run.

```sh
python3 source/check.py              # tests and cross-builds every Go variant
python3 source/stage.py ../build     # complete source trees with the version from release/version.txt
```

The staged folder contains `source/homeassistant`, `source/nas` and `source/windows` as ordinary Go modules, for example:

```sh
cd ../build/source/homeassistant
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w -X main.serverVersion=0.7.0-ha-beta1" -o itzstats-amd64 .
```

`go.mod` deliberately stays at `go 1.23.6` while a newer toolchain builds it. Go ties compatibility defaults such as TLS behaviour to that line, and printers with old firmware depend on them. Raise it only together with tests on real printers.

Change shared behaviour in `core/`, never in a staged folder. Version numbers in the sources are the placeholder `0.0.0`; staging fills them in.

Existing 3MF and JPG assets are included as build inputs. The optional `medals.py` generator uses trimesh, shapely, matplotlib, mapbox-earcut and manifold3d; no Python dependencies are required for normal Go builds.

Local builds are unsigned.

## Release

One version, one run, all platforms:

1. Raise `release/version.txt` and add a matching section to `CHANGELOG.md`.
2. Merge. This only builds and tests; it publishes nothing.
3. Start the workflow "Release all platforms" manually on `main`.

The run stops before publishing anything if a test, a build or a package is missing. Installed apps are offered the update once the final commit with the update manifests is on `main`.

Android needs a permanent signing key (PKCS12 with exactly one key) in the repository secrets `ANDROID_KEYSTORE_BASE64` and `ANDROID_KEYSTORE_PASSWORD`. On Windows, `android/schluessel-erstellen.cmd` creates one and guides through storing it. Never commit the key, and keep a backup: without it, installed Android apps cannot be updated again.

## License

The project's original app code and bundled original app assets are distributed under GPL-3.0-only (see the repository's LICENSE); third-party dependencies retain their respective licenses. The itzStats / itzdruckt names and logos identify the original project: no endorsement or trademark license is granted by the software license. Redistribution of the original artwork as included in the program remains permitted under the software license. The pinned dependencies' notices are in THIRD-PARTY-LICENSES.txt. The Paho MQTT library is dual-licensed; its permissive Eclipse Distribution License/BSD option is used for GPL compatibility. HashiCorp MPL-2.0 dependencies remain under their original license. The Go modules are unmodified and available via their upstream repositories and Go module proxy.

## Privacy and contributing

itzStats stores print history locally. Windows update checks read a public manifest on GitHub. Optional server synchronization reads from a user-configured local hub. Do not share real printer IPs, serials, API keys, transfer archives, database files or logs containing credentials in issues. Test contributions with sample or mocked data. Synchronization with the separate itzStats Online service is optional and off by default; see ../PRIVACY.md. The online server is not part of this repository.
