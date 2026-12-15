# Internal packaging

All outputs are unsigned development artifacts. See [byte counts and SHA-256 values](package-sizes.json), [performance](size-report.md) and [installation](installation.md). No MSI, package database, keyring, unit or network driver was installed on the developer host.

## Verify the build inventory

After building the archives, MSI and AppImage into the same private output directory, run `python3 scripts/package-report.py "$out"`. The [checker](../scripts/package-report.py) requires the exact set of 18 names and targets in the manifests, rejects duplicate keys and symbolic links, rechecks file sizes and SHA-256 and enforces the 50,000,000-byte limit on packages and recorded payloads. The format-specific build tests measure the extracted files. Run with `--base-only` after `make package` for the 14 outputs built there. Run `python3 scripts/package_report_test.py "$out"` for negative cases. This checks local build consistency. Publisher authentication remains a separate release requirement.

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
| macOS | Two portable archives built. The [Apple package job](../.github/workflows/package.yml) stages and inspects a file-only .pkg on an architecture-matched runner. Only the Mach-O staging checks ran locally. Native pkgbuild, installation, launchd, Developer ID application and installer signing, notarization and stapling are NOT RUN. |
| Optional Xray | Run `make offline-xray`. The output contains the Linux amd64 engine, module pins, build script, license status, notices, SBOM and separate checksum file. See [engine management](engine-management.md). |

All base packages must remain under 50,000,000 bytes compressed and installed, including mandatory runtimes. Signed installer, driver, privileged helper, source distribution and optional dependency sizes must be remeasured before release. Windows requires a trusted code-signing identity and verified, redistributable drivers matching each architecture. No proprietary Cisco software ships with these artifacts.

## Additional Linux transactions

[The isolated package script](../scripts/linux-package-test.py) signs only private copies for use inside a test environment and discards the keys and copies. The stored development packages remain unsigned. Never import lab keys into a system keyring.

- `make pacman-test` requires pacman, GnuPG and user, mount and network namespaces on a trusted Linux amd64 builder. The test uses a private pacman database, cache, configuration and keyring. It requires the unsigned package and an incorrect detached signature to fail. It signs two local revisions using a temporary Ed25519 key, installs the first, upgrades, reinstalls and removes the second while preserving unrelated data. pacman 7.1.0 and libalpm 16.0.0 ran on Ubuntu. Arch Linux itself remains untested.
- `make alpine-test ALPINE_LAB="$inputs" LAB_KERNEL="$kernel"` requires the [verified Alpine inputs](provenance.md#alpine-and-pacman-labs), a pinned kernel as described below, KVM, QEMU, cpio, OpenSSL, GnuPG and mke2fs. This uses the Alpine 3.25.0 amd64 minirootfs with either the [Alpine kernel APK](provenance.md#alpine-virtual-kernel) as LAB_KERNEL or the extracted Ubuntu 7.0.0-48-generic kernel image. The script checks the booted architecture and kernel release over the serial console. The guest has 1,536 MiB RAM. Its dedicated alpine-engine.test executable is built with CGO disabled. The temporary ext4 disk stores the guest package cache. No external interface or shared filesystem is present. The guest verifies refusal of the unsigned APK and altered payload. An ephemeral RSA-3072 test key signs the compressed APK control section using SHA-256. apk-tools 3.0.11-r0 verifies the copies, installs revision 1, upgrades to revision 2, reinstalls from the local cache, then removes the package. The unprivileged user verifies the installed worker and runs the 33-variant loopback suite before removal. This test exercises musl userspace with CGO-disabled Go binaries. Both kernel runs checked that a profile encrypted during the first installation was readable after upgrade and reinstall. The vault remained byte-identical after package removal.

### OpenRC user manager

The APK includes an inactive [user service](../packaging/linux/openrc/tunvexad) under /etc/user/init.d for the packaged binary at /usr/lib/tunvexa/tunvexa. The [OpenRC 0.64.3 guest test](../scripts/openrc-guest.sh) runs with a private XDG_RUNTIME_DIR, a non-root account and a manually entered user runlevel. Set `TVX_OPENRC_LAB` to a directory of [pinned signed inputs](provenance.md#openrc-user-services) when invoking the Alpine test. The guest verifies and installs the packages offline. It checks user runlevel activation, UID, capabilities, core limit, NoNewPrivs and authenticated local status. It requires a different daemon PID and working IPC after SIGKILL and after a manual restart. It stops and disables the user service before removing the APK. No PAM session, automatic user login, host boot policy or network privilege is configured.

## Apple staging

On Linux, `python3 scripts/macos-test.py "$HOME/.cache/tunvexa-dev"` after `make package` checks both Darwin Mach-O CPU types, native executable headers, expected files, modes and SHA-256 values from the local inventory. It also checks refusal of the wrong architecture, extra files, symlinks, writable executables and altered content.

On a matching Apple host with a trusted build directory, `python3 scripts/macos.py "$out" "$arch"` uses pkgbuild for a script-free internal component in /usr/local/lib/tunvexa-internal. It uses pkgutil to expand the result into temporary storage and checks the metadata, files, lengths, permissions, hashes and controller version. It emits an internal checksum file. It does not install a system package, enroll a driver or request privileges. The job deliberately omits signing and distribution. The staging test cannot validate these native tools. No .pkg is included in the measured outputs.
