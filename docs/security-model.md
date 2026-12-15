# Security model for the development build

The user account, toolchain, source checkout and private build directory must be trusted. A compromised account, elevated user, malicious compiler, process memory access or hostile filesystem can defeat these controls. Do not use shared or world-writable checkouts for trusted builds. No administrative network helper is installed.

## Storage

An owned 0700 directory contains two advisory locks and an encrypted, schema-versioned vault. AES-256-GCM authenticates the payload and header. Argon2id derives a fresh key per write with a random 16-byte salt, 64 MiB, three passes and four lanes. A random 12-byte nonce protects each snapshot. Credentials, subscription URLs, validators, metadata and the random HMAC key remain inside the ciphertext. No decryption key is written by the app. User preferences are supplied separately as options. Updates create a private temporary file, fsync, rename within the directory and sync the directory. Unsupported versions fail closed. There is no migration or rollback-resistant counter yet.

Passphrase files are an explicit automation input and expose their contents to anyone with read access. Store them separately from the vault. Prefer a credential mount or a private terminal. No OS keychain integration yet. Byte slices are cleared on selected paths. Copies in Go strings, stacks, the garbage collector, swap and crash dumps can persist. Lost passphrases cannot be recovered.

Local files, vault and locks reject shared permissions, symbolic links at the file and multiple hard links. The workspace path must resolve without symlinks. Parent paths and filesystem semantics must still be trusted. Windows storage refuses access pending ACL implementation. Encrypted snapshots are susceptible to deletion and replay by an attacker with write access.

## Network and process boundaries

Subscriptions are untrusted HTTPS data. See [subscription policy](subscriptions.md). Hosts and labels are input, and aliases may contain operator-supplied sensitive information. Keep labels non-sensitive. Automatic outbound selection and silent fallback are absent. Review the provider before connecting. A malicious proxy can observe destinations and unencrypted application contents. The upstream hostname can require local DNS bootstrap. Subscription resolution is local even through SOCKS to validate each destination before handing a literal to the proxy. The optional private HTTPS exception applies to one exact private IP in one direct source. A source may introduce new credentials or endpoints, so review refreshed profiles before use.

The Linux supervisor checks a regular file, ownership, permissions, size and compiled SHA-256 pin. It executes the verified open file through /proc, passes structured input through stdin, restricts the environment and discards untrusted diagnostics. The isolated worker has no public control endpoint. Its fixed-length counter stream includes probes. Cancellation terminates the child. Linux parent death signaling is a fallback. Test kernel crash and orphan recovery independently.

Loopback listeners are available to local processes, including other accounts on a shared host. Use a single-user lab. No system proxy, route, DNS, firewall or autostart changes occur. A proxy cannot enforce an application kill switch. The client can resolve DNS locally or ignore proxy environment variables. Any saved shell or daemon settings remain the operator's responsibility.

The foreground control socket is local to the private workspace. Both peers verify Linux SO_PEERCRED against the effective UID. Version 1 accepts only status and stop operations. The socket supplies observed state and counters. A request requires exactly two bytes followed by a write-side close. Clients verify socket ownership and restricted permissions before dialing and reject oversized, noncanonical or malformed state replies. A disconnected report applies to this workspace only. An unreachable socket reports an error. Cross-account tests, durable audit and a privileged recovery journal are outstanding.

## Release blockers

The project needs trusted signing identities and a pinned verification chain, safe archive staging with traversal and size checks, provenance and source audits, private vulnerability reporting, native driver validation and signed update rollback protection. Helpers, remote route changes and SSH watchdog recovery require isolated VM tests with console access. No public install or update entry point exists.

## User service boundary

The Linux supervisor has the same UID as the vault owner. The workspace lock spans retries, including backoff. Both sides check SO_PEERCRED. The control socket is mode 0600 under the private directory. Version 1 accepts only status and stop. Version 2 accepts reconnect or a single canonical start frame limited to 65,536 payload bytes. The daemon validates the outbound again. Executables, arguments, file paths and vault keys are outside the request schema. Other processes under this UID are in the trust boundary.

The daemon keeps the active outbound in memory. It never needs a plaintext passphrase file at boot and starts disconnected after a daemon crash or reboot. The caller must authorize a new session. Go strings and garbage-collected copies cannot be reliably scrubbed. The systemd user unit disables core dumps and privilege escalation. No machine-wide service is enabled by the build.
