# Internal packaging

All outputs are unsigned development artifacts. See [byte counts and SHA-256 values](package-sizes.json), [performance](size-report.md) and [installation](installation.md). No MSI, package database, keyring, unit or network driver was installed on the developer host.

## Base artifacts

Run `make package` on Linux amd64 with Go 1.27.5, Make, Python 3.12 or newer, libarchive, dpkg and zstd. Leave Python assertions enabled. nFPM v2.49.2 comes through the Go module checksum mechanism. The command builds all six target pairs and writes the following under the private output directory.

- Each cross directory has the two binaries, platform-specific CycloneDX inventory and third-party notices.
- The packages directory contains 14 base archives and packages, sizes.json and SHA256SUMS. The names use internal and 0.0.0-2 to avoid claiming a public version. Archives include the English and Persian README, license status and notices.
- Linux packages use /usr/lib/tunvexa, a relative /usr/bin/tunvexa symlink, an inactive user unit and /usr/share/doc/tunvexa-internal. No maintainer scripts install services. Use a disposable OS for native evaluation. Avoid mixing a home installation and a system package.

The validator reads generated archives using tarfile, zipfile or libarchive and compares files against build outputs. It checks paths, symlink destinations, permissions, executable bytes, size limits and checksums. Only locally produced trusted build directories are accepted as input to these scripts. These are build checks. Do not feed untrusted downloads to the scripts.

The amd64 DEB test uses a disposable dpkg root, database and log. It installs revision 1, upgrades to revision 2, reinstalls, executes worker verification and purges the package. Run `make rpm-test` with rpm, rpmkeys and util-linux to exercise the parallel amd64 RPM transactions. The RPM test uses a detached root, user, mount and network namespaces and an isolated RPM database. Both preserve unrelated data. Neither test establishes distribution compatibility.

## Additional internal packages

| Target | Build inputs and validation |
|---|---|
| Linux AppImage | Run `make appimage APPIMAGE_RUNTIME="$inputs"` with squashfs-tools, gpg and gpgv. Supply the two runtime binaries, corresponding .sig files and signing-pubkey.asc from [20251108](https://github.com/AppImage/type2-runtime/releases/tag/20251108). Supply the [source license](https://github.com/AppImage/type2-runtime/blob/dd6cebedcbddde9c82f89b011e8e1d40b6e43868/LICENSE) as repo-LICENSE. Digests and runtime signatures are checked. The script compares both extracted filesystems and runs the amd64 worker verifier using --appimage-extract-and-run. Normal FUSE mounting is untested. |
| Windows MSI | Run `make msi` with wixl, msibuild, msiextract and msiinfo from msitools 0.106. These are per-user file-only databases under LocalAppDataFolder with no custom actions. Linux checks PE machine identity, component bitness, summary, table content and extracted bytes. wixl lacks native arm64 targeting. The script emits 64-bit file components, uses actual arm64 binaries and sets the Arm64 template with msibuild. Windows Installer behavior, component rules, upgrades, ACLs and code signing require validation on real Windows targets. Package identities and timestamps are generated per run. |
| macOS | Portable archives only. Native pkgbuild, package installation, launchd, Developer ID application and installer certificates, signing, notarization and stapling require authorized Apple environments. |
| Optional Xray | Run `make offline-xray`. The output contains the Linux amd64 engine, module pins, build script, license status, notices, SBOM and separate checksum file. See [engine management](engine-management.md). |

All base packages must remain under 50,000,000 bytes compressed and installed, including mandatory runtimes. Signed installer, driver, privileged helper, source distribution and optional dependency sizes must be remeasured before release. Windows requires a trusted code-signing identity and verified, redistributable drivers matching each architecture. No proprietary Cisco software ships with these artifacts.
