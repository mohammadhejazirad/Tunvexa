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
- [ ] Verify production resolver changes with authoritative lab DNS, end-to-end subscription retrieval through an active proxy, long-lived schedule behavior, URL rotation, advanced formats, provider semantics, file certificates, clipboard and unknown-field preservation.

## G2 — Data plane

- [x] Transfer HTTPS requests through both local listeners and 26 upstream variants in the Linux IPv4 loopback lab. Verify 22 cases of UDP echo and 24 cases with an IPv6 origin. Include VLESS TLS and REALITY with and without Vision. Reject a wrong key, wrong credentials and certificate names. Stop the upstream and check that traffic fails.
- [ ] Test all mandatory combinations with IPv6, UDP, DNS location, certificate chains, additional REALITY and XTLS combinations, transport-specific options, endpoint changes, latency distributions and throughput. Exercise WireGuard egress where claimed and Xray-specific configurations.

## G3 — Portable proxy

- [x] Start as a regular user, refuse port collisions, require both probe paths, record actual traffic counters and verify child-scoped proxy settings, byte integrity and teardown.
- [ ] Verify multi-user isolation, complete no-global-change snapshots, supported desktop system-proxy transactions and restoration on every OS, terminal shells and child programs. Test authenticated service ownership and reconnect after SSH loss.

## G4 — Tunnel

- [ ] Test least-privilege service installation, driver identity, default owner exclusivity, full and split policies, IPv4/IPv6, MTU, endpoint exclusion, management route discovery, DNS, firewall and leak read-back.
- [ ] Confirm an independent rollback watchdog and owner-aware recovery across SSH loss, stale generation, concurrent changes, crash, suspend, reboot, interface change and failed reconnect. Use disposable VMs with out-of-band consoles. Never test route replacement on an unmanaged remote host.

## G5 — Corporate VPN

- [ ] Validate an allowlisted OpenVPN configuration importer and secure management protocol against authorized TCP and UDP servers with certificates, passwords and challenges. Reject unsafe paths, hooks and plugins.
- [ ] Validate OpenConnect AnyConnect against ocserv and an authorized representative gateway where available. Exercise MFA, cancellation, invalid certificates, token protection and headless SSO limitations.

## G6 — UX

- [x] Exercise four terminal sizes, ASCII, no color, masked text fields, search, byte meters, redraw after resize, keyboard cancellation and real renderer handoff with terminal restoration. Test theme switching, oversized masked inputs, search, explicit deletion and relocking in the model.
- [ ] Verify native SSH, macOS and Windows terminals, themes, contrast, long inputs, first-run flow, permission prompts, service operations, diagnostics and recovery. Confirm keyboard usability of every implemented action.

## G7 — Install and upgrade

- [x] Build an internal Linux amd64 archive and verify the worker after extracting it.
- [ ] Exercise signed offline bundles, archive attacks, downgrade and replay controls, native package installation, reinstall, upgrade, rollback, migration, repair, uninstall, purge and preservation of secrets. Include service managers, no-init Linux, FUSE fallback and all six target architectures.

## G8 — Security and durability

- [x] Run Go race tests, parser and local control fuzz smoke, vault tampering, lock conflicts, permission and symlink checks, CLI redaction, worker pin rejection and Go vulnerability scans.
- [ ] Extend fuzzing to remaining parsers and IPC lifecycle, cross-account authentication, privileged operations, crash artifacts, archive processing, dependency provenance, OSV coverage, bounded redacted logging and opt-in support bundles. Measure resource limits and a continuous 24-hour soak with changing networks.

## G9 — Release

- [x] Cross-compile both binaries for six combinations. Compare repeated local Linux builds and generate the Linux amd64 component inventory and notices.
- [ ] Run protected CI, branch checks, native tests, all package formats and final size gates, performance baselines, signing, notarization, attestations, source fulfillment and rollback. Validate release idempotency, failure cleanup and immutable checksums. No public tags or publications before authorization.
