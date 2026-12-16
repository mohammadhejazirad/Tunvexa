# Acceptance register for the intended v1.0.0

A checked item represents a narrow development result. Every gate remains open until all mandatory cases have reproducible evidence, peer review and any required owner approval. See [measurements](size-report.md), [protocol matrix](protocol-matrix.md) and [the current results](release-evidence.md).

## G0 — Discovery

- [x] Inventory the existing workspace, source trees, license files and build API. Run a PTY handoff spike, compare primary engine options and record the architecture.
- [ ] Review remaining security advisories, compatibility of nested licenses, owner identity, project license, naming and trademark clearance. Revalidate upstream release identities before packaging.

## G1 — Import and subscription lifecycle

- [x] Exercise valid and malformed URIs, padded and unpadded Base64, selected JSON and YAML, duplicate rejection, escape injection, payload limits, gzip expansion, destination policy, ETag, redaction and snapshot retention.
- [x] Test opaque identities, auth-dependent deduplication, favorites, stale records, dry runs, encrypted backups and restore refusal over existing data.
- [x] Test direct private HTTPS under an explicit per-source policy, server retries, cancellation, TLS failure, redirects, ETag and 304 metadata, expiry, a due watch, jitter and a 10,000-line input. Test a SOCKS endpoint that terminates TLS in the lab with a controlled DNS fixture.
- [x] Import a Clash select group over HTTPS, and Base64, sing-box and Xray records through the CLI. Reach the lab HTTP proxy using the imported settings. Verify filtering, tags, cloning, replacement and isolated encrypted export.
- [x] Fetch through a live VLESS session with a direct route prohibition and authoritative lab DNS. Reject a rebind to loopback, malformed update and stopped proxy. Verify vault bytes survive rejection.
- [x] Exercise the X11 clipboard with xclip and Xvfb, explicit failures for absent display and oversized input, mixed import, v2rayN parser limits and redacted backup.
- [x] Rotate private HTTPS URLs through the actual CLI and masked terminal. Check dry run, exact vault preservation on failure, discarded validators, simultaneous duplicate rejection, source and profile identity and replacement quota.
- [ ] Verify platform resolver changes, long-lived schedule behavior, advanced formats, provider semantics, file certificates, other clipboard backends and unknown-field preservation.

## G2 — Data plane

- [x] Transfer HTTPS requests through both local listeners and 33 upstream variants in the Linux IPv4 loopback lab. Verify 29 UDP echoes per IP family, 32 peer-only hostname resolutions and 31 cases with an IPv6 origin. Include VLESS TLS and REALITY with and without Vision. Reject a wrong key, wrong VLESS and VMess UUIDs, wrong credentials and certificate names. Stop the upstream and check that traffic fails.
- [x] Require exact random 32 KiB HTTPS echoes over both listeners in all 33 cases. Repeat with the same ports on fresh workers. Validate optional Xray XHTTP over TLS and HTTP/2 including rejection and reconnection.
- [x] Verify two native WireGuard sessions with a preshared key, counters, IPv4, IPv6, UDP and DNS.
- [x] Record 500 post-change [trials per peer](trojan-trials.json) and exercise the stock server in a managed tunnel with worker loss and SSH continuity.
- [ ] Qualify the HTTPUpgrade handoff outside the local lab with controlled delay and fragmentation.
- [ ] Test all mandatory combinations with IPv6, UDP, DNS location, certificate chains, additional REALITY and XTLS combinations, transport-specific options, endpoint changes, latency distributions and throughput. Exercise WireGuard egress where claimed and Xray-specific configurations.

## G3 — Portable proxy

- [x] Start as a regular user, refuse port collisions, require both probe paths, record actual traffic counters and verify child-scoped proxy settings, byte integrity and teardown.
- [x] Test authenticated mixed ports on both loopback families, anonymous rejection, daemon control and opt-in restart after worker death. Reject a second UID in a guest even with socket permissions deliberately widened.
- [x] Run 100 four-profile batches, kill an attached dashboard and the active daemon in separate trials, confirm worker and port cleanup, refuse stale IPC and reconnect after a new unlock. Take down a remote veth and reverify after automatic reconnect.
- [ ] Verify multi-user isolation, complete no-global-change snapshots, supported desktop system-proxy transactions and restoration on every OS, terminal shells and child programs. Test authenticated service ownership and reconnect after SSH loss.

## G4 — Tunnel

- [x] Use isolated Linux namespaces for 22 full or split cases, dual-stack traffic and IPv4 DNS routing policy, MTU, main table preservation, leak probes, custom-port SSH continuity and fresh logins. Restart workers and recheck payloads.
- [x] Test watchdog timeout, EOF, management loss, gateway, address, policy, link and resolver drift, corrupt journal, watchdog death, repeated recovery and foreign nftables mutation. Repeat the network suite inside KVM and verify a live full tunnel after a brief deep sleep.
- [x] Reboot an isolated VM during a confirmed TUN lease. Reject stale rollback and conflicting state. Verify unchanged archive bytes, fresh SSH and a new full data path in the original workspace.
- [x] Authenticate journals with a private key. Exercise seven SIGKILL points, tamper refusal and repeated recovery followed by SSH checks.
- [x] Restrict the standalone watchdog to CAP_NET_ADMIN. Test PID, UID, stale confirmation, additional descriptors, competing workspace, retained TUN, SIGTERM, short guest sleep and expiry during longer sleep.
- [x] Use the real CLI and systemd socket to recover an interrupted signed lease in KVM. Verify both SSH logins and idempotence. Deny another UID even with group access.
- [x] Exercise opt-in supervised restart, refusal of failed authorization, retry exhaustion and periodic renewal for full VLESS and split VMess under the isolated coordinator.
- [x] Negotiate an approved policy over the systemd socket in KVM. Use the installed CLI and real daemon for 18 [managed configurations](network-recovery.md#daemon-controlled-tunnel) including split VMess over TLS under the user unit. Reject a changed MTU, resolver or credential and a missing fresh management stream. Block a second UID at the peer during full and split leases. Check real counters, renewal, worker restart, guard death, recovery and daemon death.
- [x] In KVM, kill the primary SSH client while a second login remains live, verify rollback, and refuse the old plan after login replacement. Kill daemon and guard together, check worker death and retained protection, then recover twice.
- [x] In KVM, deny installed recovery when the administrator policy is missing, writable, helper-owned or linked. Test all 18 managed configurations with policy separate from the journal.
- [ ] Test least-privilege service installation, driver identity, default owner exclusivity, full and split policies, IPv4/IPv6, MTU, endpoint exclusion, management route discovery, DNS, firewall and leak read-back.
- [ ] Confirm an independent rollback watchdog and owner-aware recovery across SSH loss, stale generation, concurrent changes, crash, suspend, reboot, interface change and failed reconnect. Use disposable VMs with out-of-band consoles. Never test route replacement on an unmanaged remote host.

## G5 — Corporate VPN

- [x] Validate strict inline OpenVPN, private Unix management, mutual TLS, password and bad authentication over TCP and UDP. Reconnect and verify IPv4 HTTPS, UDP and DNS.
- [x] Use OpenConnect in KVM against ocserv. Check authgroup, certificate rejection, password rejection, reconnect and data integrity.
- [ ] Validate an allowlisted OpenVPN configuration importer and secure management protocol against authorized TCP and UDP servers with certificates, passwords and challenges. Reject unsafe paths, hooks and plugins.
- [ ] Validate OpenConnect AnyConnect against ocserv and an authorized representative gateway where available. Exercise MFA, cancellation, invalid certificates, token protection and headless SSO limitations.

## G6 — UX

- [x] Exercise four terminal sizes, ASCII, no color, masked text fields, search, byte meters, redraw after resize, keyboard cancellation and real renderer handoff with terminal restoration. Test theme switching, oversized masked inputs, search, explicit deletion and relocking in the model.
- [x] Exercise user installation through the real wizard at all four sizes and verify the installed worker. Test command search, preference changes and additional dashboard pages.
- [x] Review and cancel a managed plan in an installed Linux PTY, activate it with fresh SSH proof and verify tunnel traffic after UI SIGKILL.
- [x] Unlock encrypted lists of 100 and 10,000 records. Verify last-record search through the real PTY and measure navigation latency, retained RSS and peak RSS.
- [ ] Verify native SSH, macOS and Windows terminals, themes, contrast, long inputs, first-run flow, permission prompts, service operations, diagnostics and recovery. Confirm keyboard usability of every implemented action.

## G7 — Install and upgrade

- [x] Build an internal Linux amd64 archive and verify the worker after extracting it.
- [x] Install, repair, start and remove a private Linux user deployment. Verify offline Xray import and removal. Boot a guest twice with a private disk, start the installed daemon manually after reboot and check vault retention.
- [x] Exercise amd64 DEB and RPM install, revision upgrade, reinstall and removal using temporary roots. Validate both AppImage and MSI payloads and execute the amd64 AppImage verifier with extraction.
- [x] Verify pacman in a temporary root and apk in an isolated Alpine minirootfs VM with disposable lab signatures. Exercise upgrade, reinstall, removal, rejected unsigned or altered packages and installed Alpine proxy data tests. Verify encrypted vault retention on Alpine 7.3.9-0-virt and Ubuntu 7.0.0-48-generic guest kernels.
- [x] Run the installed user unit in a systemd guest, enable it explicitly, reboot, check permissions, verify automatic and manual restart, stop, disable and remove it.
- [x] Run the APK user service in a real OpenRC user runlevel. Check restart after SIGKILL, explicit restart, shutdown, disable and removal.
- [x] Reject malformed local tar and ZIP payloads, unexpected Linux package paths, ownership, permissions, extended attributes and DEB hooks. Test staging collisions, disabled assertions and altered inventories. Rebuild all 18 packages and validate the separate Xray archive.
- [x] Verify per-user MSI installation, execution, missing worker repair and removal on [both Windows architectures](packaging.md).
- [x] Install, launch, repair by reinstall and clean up unsigned PKGs and receipts on [both macOS architectures](packaging.md).
- [x] Create locked local service identities with systemd-sysusers in KVM, verify repeat execution and an empty control group, and reject missing identities, group ID collisions and extra helper memberships.
- [x] Provision the pinned recovery helper and inactive systemd units in KVM. Reject modified input, an active socket, a journal, symlinks and foreign units. Verify repeated removal and policy retention.
- [ ] Exercise signed offline bundles, archive attacks, downgrade and replay controls, native package installation, reinstall, upgrade, rollback, migration, repair, uninstall, purge and preservation of secrets. Include service managers, no-init Linux, FUSE fallback and all six target architectures.

## G8 — Security and durability

- [x] Run Go race tests, parser and local control fuzz smoke, vault tampering, lock conflicts, permission and symlink checks, CLI redaction, worker pin rejection and Go vulnerability scans.
- [x] Fuzz WireGuard, OpenVPN, AnyConnect, SSH management, managed start requests and subscription URL policy, scan Git history and check Go vulnerabilities in a separately built and verified Xray module and binary.
- [x] Check the Go modules and standard library of all six pairs and separate Xray and helper binaries with offline OSV data. Require a known-advisory control and complete version coverage.
- [ ] Extend fuzzing to remaining parsers and IPC lifecycle, cross-account authentication, privileged operations, crash artifacts, archive processing, dependency provenance, OS and external engine advisories, bounded redacted logging and opt-in support bundles. Measure resource limits and a continuous 24-hour soak with changing networks.

## G9 — Release

- [x] Cross-compile both binaries for six combinations. Compare repeated local Linux builds and generate the Linux amd64 component inventory and notices.
- [x] Match inventory entries against local files, SHA-256 and byte budgets. Reject missing, duplicate and tampered entries. Validate 18 internal packages and the separate Linux amd64 Xray archive. Compare repeat hashes for the 14 archive and Linux package outputs built by make package. Check workflow syntax locally.
- [x] Download the [20 unsigned artifacts](catalog-9511042.json) from a protected main build, recheck every SHA-256 and reproduce both catalog files.
- [ ] Run protected CI, branch checks, native tests, all package formats and final size gates, performance baselines, signing, notarization, attestations, source fulfillment and rollback. Validate release idempotency, failure cleanup and immutable checksums. No public tags or publications before authorization.
