# Changelog

## Unreleased internal development

- Reduced memory retained by the unlocked dashboard after vault operations. Measured real PTY navigation with 100 and 10,000 encrypted profiles and kept the Argon2id parameters unchanged.
- Added VMess v2 gRPC share import and export with explicit rejection of unsupported settings. Verified 33 loopback variants including peer-only hostname resolution and IPv4 and IPv6 UDP where supported.
- Bound tunnel approval to the selected profile, credential and live network state. Restricted managed peer exceptions to the authorized UID. Added paged tunnel review to the attached dashboard.
- Verified 17 managed configurations in KVM, primary SSH loss with a surviving second login, stale approval rejection and recovery after losing both the daemon and watchdog. The activation policy remains guest-only.
- Checked 18 internal package inventories and booted Alpine 3.25.0 with the distribution kernel. Verified vault retention across APK upgrade, reinstall and removal.
- Added fuzz coverage of daemon start requests, SSH management tuples, subscription URLs and AnyConnect profiles.
- Separated nightly stock and corrected lab peer trials. The stock Trojan HTTPUpgrade failure remains unresolved.
- Added Linux user proxy supervision, private local control, opt-in reconnect, mixed and authenticated listeners and explicit IPv6 loopback.
- Added real group measurements, strict encrypted imports for three native VPN formats and an optional Xray XHTTP process adapter.
- Tested Linux TUN routing and recovery, kernel WireGuard, OpenVPN and OpenConnect in isolated labs. Installed host tunnel activation remains blocked.
- Added private user installation, repair, removal and offline Xray import. Expanded terminal diagnostics, command search, preferences, state history and setup.
- Added mixed imports, bounded clipboard operations, strict v2rayN migration, redacted backup and session-scoped HTTPS egress checks.
- Bound restore permission to the verified profile and authenticated network recovery journals. Tested seven interrupted transactions and isolated service restart on systemd and OpenRC.
- Recorded intermittent stock Trojan HTTPUpgrade failures separately from the corrected lab peer.
- Added a confined Linux watchdog and a systemd recovery-only socket. Verified emergency rollback from the CLI in KVM and tested 22 isolated TUN cases, including VLESS REALITY.
- Added internal package checks, platform inventories, CI configuration and [local evidence](docs/release-evidence.md).

No public version has been released. The intended first public version is v1.0.0.
