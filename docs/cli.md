# CLI contract

Run `tunvexa --help` for current commands. Running without a command on a TTY opens the dashboard. Redirected streams, TERM=dumb, --non-interactive and --json suppress the dashboard. Structured output has schema_version 1, ok, data, error and warnings. Errors have a numeric code and an English message. `status --watch --json`, `subs watch ID --direct --json` and foreground state changes use one JSON object per line. Ordinary diagnostics go to stderr. `exec` inherits child streams and rejects JSON mode.

| Exit | Meaning |
|---|---|
| 0 | Completed successfully |
| 2 | Invalid input |
| 3 | Missing dependency |
| 4 | Permission, passphrase or confirmation required |
| 5 | Connection or child launch failed |
| 6 | Timeout |
| 7 | Policy, integrity or transaction failure |
| 8 | Unsupported configuration or platform |

A launched child can return its own nonzero code. The flag separator is mandatory for `exec -- COMMAND [ARG...]`. There is no shell expansion by Tunvexa. See [server guidance](server.md) for environment scope.

## Storage

Linux defaults to XDG_DATA_HOME/tunvexa, falling back to ~/.local/share/tunvexa. `--portable` requires `--data-dir`. Use a short absolute private path for the workspace because Unix socket path lengths are limited. Keep credentials outside the workspace. A terminal can supply a hidden passphrase. JSON, stdin import and unattended commands require an explicitly supplied private passphrase file for vault operations. For security, use a unique high-entropy passphrase. Vault creation happens at the first successful write.

```sh
tunvexa profiles list
tunvexa profiles show "$id"
tunvexa profiles rename "$id" --name Office
tunvexa profiles favorite "$id"
tunvexa profiles test "$id"
tunvexa profiles test "$id" --probe "$probe"
tunvexa config validate
tunvexa config backup --file "$metadata"
tunvexa config backup --file "$encrypted" --encrypted --yes
tunvexa config restore --file "$encrypted" --data-dir "$new_workspace" --yes
```

The default backup is a redacted inventory. It cannot restore credentials. The confirmed encrypted backup uses fresh salt and nonce with the current vault passphrase. Restore requires the same passphrase and an empty workspace. Existing backup files and existing vaults are preserved. No migration from another schema has been tested. Private files must be owned by the account with no group or other permissions. Deleting a profile or removing a subscription requires `--yes`. Removing a subscription also removes its saved entries. An already-running foreground process retains its in-memory configuration until stopped.

## Profile management

```sh
tunvexa profiles add --file "$profilefile" --group Office --format uri
tunvexa profiles tag "$id" --name Lab
tunvexa profiles list --search edge --group Office --tag Lab --favorites --sort updated
tunvexa profiles clone "$id" --name "Test copy"
tunvexa profiles edit "$local_id" --file "$replacement" --yes
tunvexa profiles export "$id" --file "$metadata"
tunvexa profiles export "$id" --file "$encrypted" --encrypted --yes
```

The add command accepts one profile. Use import for multiple entries. Rename changes the display label. Tag toggles one tag. Group replaces the groups on a local entry. Favorites, tags and local renames persist across refresh on the same identity. A subscription manages its own endpoint and groups. Clone creates an independent local copy with a new ID. Edit replaces a local endpoint from one validated record, retaining the ID and metadata. Active sessions keep their original settings. See [subscription policy](subscriptions.md).

Profile export defaults to public metadata only. An encrypted single-profile export creates a new, independent vault snapshot with the selected credentials. It omits subscription links and all other profiles. Use config restore in an empty workspace. The original vault passphrase is required.

## Connections

- `profiles test ID` and `connect ID --mode proxy --dry-run` validate the profile and construct the core without starting listeners. They provide no latency result.
- `profiles test ID --probe HTTPS_URL` acquires the session lock, starts both ports, measures the two HTTPS HEAD operations together, stops the worker and returns a measurement in milliseconds. Use a URL without credentials, query, fragment or private path tokens. The result includes TLS and server time. Separate timings for the SOCKS5 and HTTP CONNECT paths are in microseconds. The listener TCP sample measures only the local TCP connection. TLS measures the origin handshake. Time to first byte starts when the HTTPS request has been written. The total includes proxy negotiation. These measurements do not isolate the remote proxy's TCP latency.
- `run --profile ID --mode proxy --probe HTTPS_URL` and `connect ID --mode proxy --probe HTTPS_URL` keep the worker in the foreground. In a separate terminal, use `status`, `status --watch` or `disconnect`. Scope is the same user and data directory. No installed daemon is involved.
- Separate listener ports must be different and fall between 1024 and 65535. `proxy env --shell bash|zsh|fish|powershell` prints assignments for the supplied ports. Pass matching port overrides if they differ from the defaults.
- The controller checks the sibling worker or the absolute `--core` path. `engines verify` rejects a different binary. `doctor --json` reports local observations only. Foreground tunnel requests exit with code 8 before changing the system. A separate daemon operation requires the [restricted service](network-recovery.md#daemon-controlled-tunnel). The dry run unlocks the selected profile, checks capability and reports the read-only plan and blockers.


## Diagnostics

`doctor --json` inspects local state without sending a network request. Linux reports distribution identifiers, init detection, effective CAP_NET_ADMIN of the current process, and the expected character device identity and access check for /dev/net/tun. An accessible device alone does not establish tunnel readiness. The inspector does not create an interface or change host networking.

`doctor --check-network --probe "$probe" --json` explicitly measures both paths of an existing verified session. The deadline is ten seconds. The command fails if the session is missing, changes during the test, or fails verification. Probe URLs must be HTTPS endpoints controlled by the operator. They must not carry sensitive path components, user information, query parameters or fragments.

## Linux user daemon

Start `tunvexa daemon run` under the account owning the private workspace. This foreground service can be managed by a user service manager. It starts idle and never opens the vault. From a separate terminal in the same workspace use the following commands.

```sh
tunvexa service status --json
tunvexa connect --daemon --profile "$id" --probe "$probe" --auto-reconnect
tunvexa status --watch --json
tunvexa reconnect
tunvexa disconnect
```

The client unlocks the vault and submits one outbound via a private socket. A successful start request returns Validating. Wait for Connected before using the proxy. The supervisor uses its own pinned worker. Explicit reconnect restarts the same profile. Automatic retry is opt-in and limited to five retries with delays of 1, 2, 4, 8 and 16 seconds following connection failures or timeouts. A run lasting two minutes resets the retry budget. Disconnect cancels retries. A service restart requires a fresh unlock and connection request.

Run the dashboard with `--daemon` to submit connections to this service. Quitting the dashboard leaves managed connections running. Press c on an unlocked dashboard to disconnect a connected managed session. A foreground run and a daemon cannot own the same workspace simultaneously.

### Installed systemd operations

Run the [installed user binary](installation.md#user-installation) with `service start --user --yes`, `service stop --user --yes` or `service restart --user --yes`. Stop and restart interrupt current connections. Start and restart require the systemd MainPID to answer a local authenticated request. The unit always starts idle. Use `service enable --user --yes` or `service disable --user --yes` for future user manager startups. These commands do not change the running state. Custom workspaces, service names, overrides and credential arguments are rejected. The separate `service status` command works with any workspace and reports the daemon reached there.

## Loopback listeners

Use `--listen ::1` for IPv6 loopback or keep IPv4 loopback. `--mixed-port 10808` serves SOCKS5 and HTTP on the same socket and excludes the separate port options. For local authentication use `--auth-file` with an owned 0600 file containing a username on line one and a password of 12 to 255 bytes on line two. Use LF separators. The password stays out of argv and status. Configure each application separately. Child execution, active doctor probes and proxy-based subscription downloads refuse authenticated sessions because they have no local credentials. The connection's own probes authenticate on both paths.

## Local WireGuard files

`profiles import --format wireguard --file "$config"` accepts a private local file with one interface and up to 64 peers. Use numeric endpoints, unique canonical AllowedIPs, address prefixes, optional preshared keys, MTU, DNS IPs and PersistentKeepalive. Scripts, duplicate fields and unknown directives are rejected. The vault encrypts the settings. Use `profiles edit ID --format wireguard --file "$config" --yes` for replacement. Subscription import cannot select this format. WireGuard entries cannot be used as proxy outbounds. Native connectivity currently requires the isolated test harness.

`engines list` checks the bundled worker and the system wg path against pinned files. The list distinguishes checks from supported operations. To check a separately acquired lab tool use `engines verify --engine wireguard --file "$wg"` with an absolute path.

## Local OpenVPN files

`profiles import --format openvpn --file "$config"` requires an inline client profile. The reviewed subset accepts client, dev tun, proto udp or tcp-client, a numeric remote and port, remote-cert-tls server, verify-x509-name with an exact name, optional nobind and inline ca, cert, key and optional auth-user-pass blocks. External file paths, scripts, plugins and imported management directives are refused. Credentials are encrypted in the vault. The Linux client adapter has only been exercised inside the network lab.

## AnyConnect TLS profiles

Use `profiles import --format anyconnect --file "$config"` with a private JSON object. The allowlist is `server` (HTTPS with an explicit numeric address and port), `username`, `password` and optional `authgroup`. Do not put credentials in the command line. The adapter is restricted to the isolated TLS lab with OpenConnect. DTLS, MFA, SSO, posture assessment and vendor-specific gateways have no acceptance result.

## Batch measurements

`profiles batch --group "$group" --probe "$probe"` tests a group of up to 64 profiles, four at a time. Each attempt starts its own authenticated ephemeral mixed listener. A batch probe holds its temporary port through validation and allows up to three allocation attempts within 18 seconds when a local bind conflicts. An explicit listener port never changes automatically. A result contains either timings and a verification timestamp or a redacted error. Inspect each entry even when the batch command succeeds. No alternative profile is selected.

## Installation, engine checks and planning

See [user installation](installation.md) for install, repair and uninstall and [engine management](engine-management.md) for the optional Xray import, verification and removal commands. Each mutating installer command requires --user and --yes. Use --dry-run to inspect first. `routing show --json` inspects management and platform conditions. `connect --profile "$id" --mode tunnel --dry-run` also checks the selected profile. Neither command starts an engine or changes host networking.

### Approved tunnel in the detached Linux guest

The packaged user installation alone cannot apply network policy. In the [systemd guest](network-recovery.md#daemon-controlled-tunnel) the separately configured service can offer one approved endpoint, carrier and protocol from the tested matrix. The CLI checks the live SSH tuple. Use the service dry run to inspect scope, MTU, confirmation time and the plan identifier. A new dry run is required if the selected profile, credentials, policy, network snapshot or SSH socket changes.

```sh
tunvexa connect "$id" --mode tunnel --daemon --dry-run --json
tunvexa connect "$id" --mode tunnel --daemon --plan "$plan_id" --yes --auto-reconnect
tunvexa status --json --watch
tunvexa disconnect
```

Use the returned plan_id only after reviewing the policy and ensuring access to the guest console. Keep the original SSH stream active and open an additional login from the same management address during Verifying. The default confirmation time is 60 seconds. Missing confirmation or stalled management traffic triggers rollback. The CLI reports Validating on acceptance. Check for Connected with tunnel_interface set to tvx0. Byte counters include probes. A new sample does not imply a new health check.

Omit --auto-reconnect to stop on worker loss. Manual reconnect, proxy-based egress checks, subscription fetching through a local listener and exec are unavailable for a tunnel session. After disconnect, wait for Disconnected. Failed after a lost guard response can mean restoration is unconfirmed. Inspect the service before requesting [emergency recovery](network-recovery.md#recovery-service). The user daemon does not restore a tunnel at startup.

## Import, migration, settings and IP

`subscriptions` is an alias of `subs`. `backup` and `restore` are aliases of `config backup` and `config restore`.

```sh
tunvexa import --file "$links" [--dry-run] [--group NAME]
tunvexa import --stdin
tunvexa import --clipboard
tunvexa migrate --file "$guiNConfig" [--dry-run]
tunvexa profiles delete-all --yes --file "$redacted"
tunvexa profiles copy-address "$id"
tunvexa profiles copy-share "$id" --yes
tunvexa subs remove "$id" --yes --keep-profiles
tunvexa subs disable "$id"
tunvexa settings show
tunvexa settings set --name auto-connect --value on
tunvexa ip [--refresh]
```

`import` stores valid profiles and does not fetch bare HTTPS URLs. `ip` sends a request only through a connected loopback SOCKS port. `profiles list --sort` accepts `label`, `protocol`, `updated` and `latency`. Details are in [import and export](import-export.md), [migration](migration-from-v2rayn.md) and [IP detection](ip-detection.md).

## Emergency network recovery on Linux

`tunvexa recover --yes` requests rollback of an abandoned lease through the [systemd recovery socket](network-recovery.md#recovery-service). It accepts no workspace, profile, passphrase, executable or routing arguments. It cannot start a connection. The portable build and ordinary user installer provide no recovery service. A missing service returns code 3. Without explicit confirmation or authorization the request fails with code 4.

Success distinguishes an absent journal from completed rollback. An active lease, surviving TUN interface, invalid signature, unexpected boot or namespace, concurrent modification or unknown result requires inspection. Preserve the journal and key. Do not delete policy rules, reset the firewall or change default routes to force a retry.

## Temporary GNOME proxy

With a verified daemon proxy already connected on IPv4 loopback, run
`tunvexa proxy gnome --yes` in a separate local terminal. Keep it open
while desktop apps use the proxy. The command changes the current user's
GNOME settings for HTTP, HTTPS and SOCKS. It keeps existing exclusions.
Applications may ignore these settings. This does not enforce DNS, IPv6
or firewall policy. Avoid shared hosts where other users can reach the listeners.

Ctrl+C, loss of the daemon session or a changed connection triggers restoration.
This does not stop the daemon. A forced exit can leave settings pointing to
unused ports. In the same desktop account, run
`tunvexa proxy gnome-restore --yes` before using those ports again.
The private recovery record is in `~/.local/state/tunvexa/gnome/lease.json`.
Inspect conflicting edits in Settings before recovery. The command refuses
to overwrite unrelated values. The desktop backend has no atomic comparison
against another settings writer, so avoid simultaneous edits.

This opt-in path requires a local GNOME session with dconf, gsettings and
the default profile. It refuses portable mode, SSH, authenticated listeners,
a preconfigured proxy endpoint, active modes and managed keys. It accepts
only an initially disabled proxy with unset endpoint keys and preserves
the difference between unset mode and explicit 'none'. Use `proxy env`
for shell clients and other desktops.
