# License review

The project owner must approve a license before public distribution. GPL-3.0-or-later is proposed. The [GPL text](licenses/GPL-3.0.txt) is included for dependencies. The [notices](../THIRD_PARTY_NOTICES.md) contain module-root license files for the Linux amd64 development build. The [CycloneDX inventory](sbom.cdx.json) covers the linked Go components and the two binaries. Use `make inventory` to regenerate both files in the private build directory.

- Bubble Tea, Bubbles, Lip Gloss and go-tui carry MIT notices. Go and its extended packages carry BSD notices. Keep the included copyright statements.
- The independent Tunvexa worker links the sing-box library and other GPL-covered modules. Upstream restricts derivative naming and implied association. The worker is called `tunvexa-core`. Tunvexa is independent of the upstream projects. No upstream logos are used.
- Before conveying any binaries, review module subdirectories, bundled data, generator terms, license exceptions, transitive compatibility and corresponding source obligations. Include exact sources and build scripts for the covered work, including dependency overrides. Audit each target separately. An SBOM alone cannot satisfy these requirements.
- No Cisco client, proprietary driver, OpenVPN, OpenConnect, Xray or other optional binary is included. Each such package needs an independent redistribution and attribution decision. The upstream command used as a loopback test server stays outside the base.
