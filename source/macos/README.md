# itzStats macOS beta
Native AppKit / WebKit window with a private Go engine process connected over standard input/output. No local HTTP listener is exposed by the UI. Android QR pairing retains its existing short-lived, certificate-pinned local listener.

The shared Windows engine is staged for Darwin by prepare.py; Windows source and binaries remain unchanged. The port uses the same local tracking and remote Hub protocol, with separate, private macOS data under ~/Library/Application Support/itzStats. Local credential encryption is AES-GCM using a private per-installation key file (not Keychain). Do not share that directory or copy a Windows database over it.

The GitHub Actions workflow `build.yml` cross-builds the Darwin core on Linux (see below). No Apple Developer signature or notarization is provided.

First beta: local source, Android Hub QR, Raspberry Pi Hub, Home Assistant and NAS protocols; app-internal Buddy; manual downloads, no automatic updater or desktop overlay. The app remains active when its window is closed; quit via the menu to stop local recording. No recording while the Mac sleeps or is off.

## Cross-built fallback
When GitHub cannot schedule a macOS runner, the Linux packaging workflow bundles the same Darwin core inside an official Electron application, with the same private stdin/stdout bridge and no HTTP UI port. The `macos-package` job then signs both architectures ad hoc on a macOS runner and builds the ZIP (used by in-app updates) and the drag-to-Applications DMG (`dmg/finish.sh`); the packages are distributed as a separate pre-release. Runtime testing on a real Mac is still required. The smaller Swift/WebKit variant (App.swift) is kept as source but is not packaged.
