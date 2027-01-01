# Code signing policy

**Status: application preparation.** itzStats does not yet have a public-trust code signing certificate. A future SignPath Foundation application is planned; no approval or endorsement is assumed.

The official repository is https://github.com/Wambo-20/itzstats. Official builds must come from reviewed source and the public build workflow, not an arbitrary uploaded executable. Only the repository owner (Wambo-20) can approve an official release; external contributions must be reviewed before merging. Before enabling signing, the maintainers will enable MFA on GitHub and the signing service, configure roles, enforce the Windows product/version metadata (added in Windows 0.5.1), and test the signed artifact. Every signing request will require explicit maintainer approval. Signing credentials are never committed. Signing is disabled in this repository until onboarding is complete.

Since 0.9.2 the release build embeds a separate key into each package, used only to identify official packages to itzStats Online (`source/core/online_seal.go`). It is not a code signature and no protection against a modified package.

See [Privacy](PRIVACY.md). Local printer connections and the optional local hub require the operator to specify the endpoint. Windows also checks a public GitHub manifest for updates. All other platforms check GitHub for new versions as well. No cloud account is required. Synchronization with the separate itzStats Online service (community statistics and rankings) is optional, off by default, and described in the privacy document.

The beta updater uses a versioned package URL in the official repository and validates its SHA256 hash against the HTTPS manifest. The Android app is signed with a permanent project key. This provides integrity within the GitHub publishing trust boundary, not an independent publisher signature. Users explicitly initiate installation. Future public-trust signed releases will require a signature verification policy; until then the beta remains unsigned.
