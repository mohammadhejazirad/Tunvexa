# Security model for the development build

The user account, toolchain, source checkout and private build directory must be trusted. A compromised account, elevated user, malicious compiler, process memory access or hostile filesystem can defeat these controls. Do not use shared or world-writable checkouts for trusted builds. No administrative network helper is installed.

## Storage

An owned 0700 directory contains two advisory locks and an encrypted, schema-versioned vault. AES-256-GCM authenticates the payload and header. Argon2id derives a fresh key per write with a random 16-byte salt, 64 MiB, three passes and four lanes. A random 12-byte nonce protects each snapshot. Credentials, subscription URLs, validators, metadata and the random HMAC key remain inside the ciphertext. No decryption key is written by the app. User preferences are supplied separately as options. Updates create a private temporary file, fsync, rename within the directory and sync the directory. Unsupported versions fail closed. There is no migration or rollback-resistant counter yet.

Passphrase files are an explicit automation input and expose their contents to anyone with read access. Store them separately from the vault. Prefer a credential mount or a private terminal. No OS keychain integration yet. Byte slices are cleared on selected paths. Copies in Go strings, stacks, the garbage collector, swap and crash dumps can persist. Lost passphrases cannot be recovered.

Local files, vault and locks reject shared permissions, symbolic links at the file and multiple hard links. The workspace path must resolve without symlinks. Parent paths and filesystem semantics must still be trusted. Windows storage refuses access pending ACL implementation. Encrypted snapshots are susceptible to deletion and replay by an attacker with write access.

## Network and process boundaries

Subscriptions are untrusted HTTPS data. See [subscription policy](subscriptions.md). Hosts and labels are input, and aliases may contain operator-supplied sensitive information. Keep labels non-sensitive. Automatic outbound selection and silent fallback are absent. Review the provider before connecting. A malicious proxy can observe destinations and unencrypted application contents. The upstream hostname can require local DNS bootstrap. Subscription resolution is local even through SOCKS to validate each destination before handing a literal to the proxy. The optional private HTTPS exception applies to one exact private IP in one direct source. A source may introduce new credentials or endpoints, so review refreshed profiles before use.

## Execution and local control

Linux amd64 checks owner, type, mode, size and compiled SHA-256 pin before starting a worker via its open descriptor under /proc. The command line and environment are fixed. Typed input goes over stdin. The primary worker validates it again, creates the inbounds and outbound itself and reports fixed-length counter frames. Counters include probes. The separate Xray adapter regenerates a restricted configuration and checks it before use. Its counters are unknown. Engine diagnostics are discarded to avoid exposing credentials. Kernel parent-death signaling complements normal cancellation. A stale service socket may survive abrupt termination.

The server and client check SO_PEERCRED against the effective UID. The socket resides in the private workspace with mode 0600. The workspace lock spans retries. Version 1 accepts two-byte status and stop operations. Version 2 adds reconnect and a single canonical start frame limited to 65,536 payload bytes. Both endpoints enforce deadlines and bound reads. Paths, vault keys and arbitrary commands are absent from this schema. A managed start supplies the profile ID, one outbound, local listener settings, optional credentials, retry preference and the HTTPS probe. Processes sharing the user's UID are trusted. A [guest check](../scripts/guest-service.py) exercises independent permission and peer checks with a second UID.

The daemon keeps the active outbound in memory. It starts idle after a crash or reboot. Unlocking and authorizing a connection are client operations. A service start never needs a plaintext passphrase file. Systemd user settings disable privilege escalation and core dumps. Direct foreground execution lacks equivalent crash-dump controls. Use the same private workspace for a single active session. There is no system-wide lock across arbitrary workspaces.

The proxy binds to 127.0.0.1 by default or ::1 by explicit choice. Any local user may reach an unauthenticated listener. Use authentication on shared systems. Loopback authentication and private control sockets protect different interfaces. The child environment cannot force applications to honor proxy settings. Local DNS can still occur and proxy mode offers no whole-host kill switch. Normal portable use leaves system routes, resolver configuration, firewall and autostart untouched.

## Installation and supply chain

The [user installer](installation.md) stages a verified worker alongside the running controller, checks an ownership marker, refuses unexpected entries, and acquires an exclusive lock against installed sessions before exchanging directories. It writes an inactive user unit. Repair and removal retain the vault. The installer trusts the running controller. The package and user unit changes span separate filesystem operations. Power loss during a multi-file change and replay of older versions need additional protection.

The optional Xray import accepts an exact binary from a private file. The pinned upstream archive trial produced vulnerability findings and was excluded. See [provenance](provenance.md). Build scripts inspect locally generated archives. They do not authenticate incoming archives. No updater accepts general untrusted packages. Require independent signatures, bounded extraction, path and link validation, protected staging, authenticated versions, downgrade resistance and recoverable rollback before enabling a public updater. A matching unsigned digest alone cannot authenticate a publisher.

### Offline Go advisory checks

`make osv` builds OSV-Scanner v2.7.1 with the Go module checksum database, cross-builds all six pairs and downloads the public Go advisory archive over HTTPS. Only build tooling needs that access. The [scanner wrapper](../scripts/osv-inventory.py) limits the database archive, reads the records without extracting paths and prints the database SHA-256. It prepares a private list of linked modules and the Go standard library from each CycloneDX inventory. The scanner uses its offline mode. It must detect GO-2023-2102 on a separate test inventory and report the full expected name and version set on every target. Advisory matches block the check. The security workflow compares the optional Xray inventory against its separate rebuild. No profile, credential or application inventory needs to be sent to a scanner service.

Archive identity depends on HTTPS and the data publisher. A passing result says nothing about unpublished advisories, distribution libraries, drivers, AppImage runtimes or native VPN engines. Review those separately and rerun checks before distribution.

## Isolated network operations

The [Linux watchdog](network-recovery.md) uses fixed tool paths, typed operations and an inherited private socket. It verifies the management tuple, creates a nonpersistent TUN, passes a descriptor and checks dedicated routes and nftables state. The journal includes private network metadata and is scoped to the effective UID, network namespace and boot. HMAC-SHA256 authenticates the canonical record using a per-workspace key. Access to that key still relies on private directory and file permissions. Conflicts preserve the journal for review. Only the harness exercises these changes in isolated namespaces. The CLI exposes read-only planning and rejects live tunnel requests.

A matching SSH tuple alone cannot authorize a privileged operation. No installed privileged service is present. Production needs independently authenticated requests and caller authorization, exclusive global route ownership, durable crash and boot recovery, tighter endpoint isolation, platform DNS integration, and tests for management paths, other users and forwarded traffic. The current firewall permits any local process to the exact selected peer port and protocol. It does not cover every network namespace or application-layer DNS method.

The native VPN adapters accept reviewed fields only. WireGuard rejects shell hooks. OpenVPN rejects imported management directives, plugins, scripts and certificate paths, and builds its own strict client configuration. OpenConnect receives credentials via a private descriptor and stdin, requires valid certificates and uses a fixed no-op routing hook in the test guest. The harness owns routing there. No MFA or policy bypass is provided. Unattended validation covers the lab authentication methods only. Operating-system libraries, drivers, distribution patches and corporate gateway policies need independent review.

## Remaining release controls

Require a trustworthy source checkout, independent security and dependency review, keychain and service credential tests, crash and diagnostic redaction, signed artifacts, protected release credentials, private disclosure arrangements and the [acceptance register](test-plan.md). The working mount used for development presents shared write permissions. Outputs and lab credentials use private directories outside that mount. Release builds need a separately trusted checkout.
