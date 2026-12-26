# Code signing policy

**Status: application preparation.** itzStats does not yet have a public-trust code signing certificate. A future SignPath Foundation application is planned; no approval or endorsement is assumed.

The official repository is https://github.com/Wambo-20/itzstats. Official builds must come from reviewed source and the public build workflow, not an arbitrary uploaded executable. Only the repository owner (Wambo-20) can approve an official release; external contributions must be reviewed before merging. Before enabling signing, the maintainers will enable MFA on GitHub and the signing service, configure roles, add and enforce the required Windows product/version metadata, and test the signed artifact. Every signing request will require explicit maintainer approval. Signing credentials are never committed. Signing is disabled in this repository until onboarding is complete.

See [Privacy](PRIVACY.md). Local printer connections and the optional local hub require the operator to specify the endpoint. Windows also checks a public GitHub manifest for updates. No cloud account, central print analytics, or public ranking service is included in the currently released version.
