# itzStats source code

Source of the current beta implementations (see [the published version history](../CHANGELOG.md)):
- `windows/`: Windows x64; Bambu, Prusa and Moonraker
- `homeassistant/`: Linux amd64/aarch64; Bambu, Prusa and Moonraker
- `nas/`: Linux amd64; Bambu and Prusa

This first public source baseline has no private developer maintenance utilities. Those utilities were unreachable in the distributed application. Local test paths and personal notes were omitted or anonymized. The existing prebuilt beta packages remain unchanged; new builds from this source are functionally intended to be equivalent, not byte-identical to past downloads. No user databases, printer access codes or connection keys are included.

## Build

Go 1.23.6 (or a compatible later Go release), with network access for the pinned modules in the respective go.mod and go.sum. Build from the repository root. The Windows application requires Microsoft Edge WebView2 Runtime when run.

Linux / macOS shell, for Home Assistant:

```sh
cd source/homeassistant
go mod download
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o ../../itzstats-amd64 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o ../../itzstats-arm64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o ../../itzStats-Windows-Transfer.exe ./exporter
```

The HA container expects Ingress and the Supervisor's network. Use the existing configuration in the root `itzstats/` directory, copying the two Linux executables into it for local image builds.

For NAS:

```sh
cd source/nas
go mod download
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o ../../itzstats-amd64 .
```

The root `nas/` directory contains the Docker instructions. Never reuse sample secrets.

For Windows, in PowerShell:

```powershell
cd source/windows
go mod download
go test ./...
$env:CGO_ENABLED="0"
$env:GOOS="windows"
$env:GOARCH="amd64"
go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o ../../itzStats.exe .
```

The checked-in icon and version resource is derived from `app.ico` and `desktopVersion`. Rebuild it after version changes with `python version_resource.py`. Existing 3MF and JPG assets are included as build inputs. The optional `medals.py` generator uses trimesh, shapely, matplotlib, mapbox-earcut and manifold3d; no Python dependencies are required for normal Go builds.

Local builds are unsigned; there is no code signing service or signing key in this repository. GitHub Actions provides the public build/check workflow. An explicit change to `release/windows-version.txt` triggers the unified beta package workflow, which tests all three source modules, checks PE version metadata, builds the Home Assistant and NAS binaries and publishes versioned artifacts and checksums. The NAS image is published to GHCR.

## License

The project's original app code and bundled original app assets are distributed under GPL-3.0-only (see the repository's LICENSE); third-party dependencies retain their respective licenses. The itzStats / itzdruckt names and logos identify the original project: no endorsement or trademark license is granted by the software license. Redistribution of the original artwork as included in the program remains permitted under the software license. The pinned dependencies' notices are in THIRD-PARTY-LICENSES.txt. The Paho MQTT library is dual-licensed; its permissive Eclipse Distribution License/BSD option is used for GPL compatibility. HashiCorp MPL-2.0 dependencies remain under their original license. The Go modules are unmodified and available via their upstream repositories and Go module proxy.

## Privacy and contributing

itzStats stores print history locally. Windows update checks read a public manifest on GitHub. Optional server synchronization reads from a user-configured local hub. Do not share real printer IPs, serials, API keys, transfer archives, database files or logs containing credentials in issues. Test contributions with sample or mocked data. No community ranking server is included in this repository.
