# Tunvexa

**Connect. Route. Protect.** · [فارسی](README.fa.md)

Tunvexa is an internal Go development build for an unprivileged foreground or daemon-managed proxy. The controller and a separate worker run without a desktop, container or system service. The proxy lab covers **Linux amd64 and arm64**. Native tunnel tests are limited to Linux amd64. The user installer is internal. Public release and production support remain blocked. The intended first public version is v1.0.0.

[Compatibility](docs/compatibility.md) · [Test evidence](docs/release-evidence.md) · [Security](docs/security-model.md) · [Size measurements](docs/size-report.md)

![Disconnected Tunvexa dashboard captured in a fresh terminal workspace](docs/dashboard.png)

[Keyboard guide](docs/ui-design.md) · [Subscription settings](docs/subscriptions.md) · [Operating over SSH](docs/server.md)

Import, migration, the background service, and public-IP checks are documented in [feature parity](docs/v2rayn-feature-parity.md), [import](docs/import-export.md), [v2rayN migration](docs/migration-from-v2rayn.md), [background service](docs/background-service.md), and [IP detection](docs/ip-detection.md). Those commands are part of this development tree. They do not make the build a production release.

## Build from a trusted checkout

Use a private working environment, a current Go toolchain with Go 1.27.5 available, GNU Make and a POSIX shell. Building from source needs access to pinned modules or a populated trusted module cache. The compiled development pair does not download components at startup. No administrator access is required.

```sh
make build
bin="$HOME/.cache/tunvexa-dev/tunvexa"
"$bin" doctor --json
"$bin"
```

The build verifies its sibling `tunvexa-core`. Keep both files together on a filesystem that supports Unix permissions. An unrecognized binary is rejected. The configured [repository](https://github.com/mohammadhejazirad/Tunvexa) supplies the project identity. No official download link is available.

## First connection

1. Open the dashboard and press **d** for diagnostics. The second page prepares a private data directory if you choose it. No network service is installed.
2. Press **u** and enter a unique passphrase of at least 12 bytes. The encrypted vault is created on the first write. Keep the passphrase safe.
3. Press **i** to import an owned, private profile file, press **a** on **Profiles** to enter a masked URI, or open **Subscriptions** and press **a** to add a direct HTTPS source. Review [formats and limits](docs/subscriptions.md).
4. Select a profile with **j/k** and press **Enter**. Supply an HTTPS endpoint you control that accepts HEAD and returns a 2xx response. Use no tokens in the URL. The client checks both proxy paths, then repeats the checks about every 30 seconds. Failure stops the session.
5. Configure participating applications for SOCKS5 on 127.0.0.1:10808 or HTTP CONNECT on 127.0.0.1:10809. Press **c** to stop a session started in the dashboard. Quitting the dashboard ends its own foreground session.

GNOME users with an unconfigured desktop proxy can opt in to [temporary desktop settings](docs/cli.md#temporary-gnome-proxy) while a daemon session runs. Only applications using the proxy are covered. Loopback listeners can be reached by other local users. Use a trusted single-user environment. There is no system-wide DNS, IPv6 or traffic protection. Some profiles use unencrypted upstream transports.

## Headless use

Use a private 0700 directory on a trusted filesystem. The environment variables below contain paths, an ID and a non-secret probe URL only. Prepare `passfile` as a separate 0600 credential file and `profilefile` as an authorized 0600 profile source. Do not put credentials in the command line.

```sh
"$bin" profiles import --stdin --passphrase-file "$passfile" < "$profilefile"
"$bin" profiles list --passphrase-file "$passfile" --json
"$bin" connect "$id" --mode proxy --dry-run --passphrase-file "$passfile"
"$bin" run --profile "$id" --mode proxy --probe "$probe" --passphrase-file "$passfile"
```

Keep that process running. From a second terminal under the same account, use the same binary and workspace.

```sh
"$bin" status --json
"$bin" proxy env --shell bash
"$bin" exec -- curl --head "$probe"
"$bin" disconnect
```

For a portable workspace add `--portable --data-dir "$workspace"` to every command before the child command delimiter. See [server guidance](docs/server.md) and [the CLI contract](docs/cli.md).

## Managed connections

Start `tunvexa daemon run` under a user service manager. Use `tunvexa --daemon` for the dashboard or `tunvexa connect --daemon --profile "$id" --probe "$probe" --auto-reconnect` in another terminal. Check `status` for the verified state. A managed connection survives closing the dashboard. The service starts idle after a restart. [Installation and removal](docs/installation.md) describes the user unit and internal packages.

Local listeners also accept `--mixed-port`, `--listen ::1` and `--auth-file`. Read the [credential requirements](docs/cli.md) before operating on a shared system. Linux TUN, WireGuard, OpenVPN and OpenConnect adapters run in isolated network tests. The [optional Xray build](docs/engine-management.md) handles a restricted VLESS XHTTP profile. The installed daemon ran [18 tunnel configurations](docs/protocol-matrix.md) in a detached systemd VM, including full VLESS and split VMess over TLS. With an approved service and a live SSH session, launch the dashboard with `--daemon`, select a profile and press **m** to review the network changes. Activation requires a separately provisioned, restricted network service. User packages do not install it. [SSH safety and recovery](docs/network-recovery.md) covers the test boundary.

## Verification

Run `make check`, `make integration`, `make stress`, `make audit`, `make scan`, `make measure` and `make cross`. The integration job uses Linux, Python 3, OpenSSL, a C compiler for Go race detection, and a [pinned test server built from source](docs/provenance.md#trojan-lab-peer). The [Trojan trials](docs/trojan-trials.json) include both the original sing-box 1.14.9 server and a diagnostic peer with a corrected stream read. It contacts only loopback endpoints during the connection tests. Cross builds do not validate native runtime support.

The supplied assets are design references. The [terminal golden file](internal/ui/testdata/dashboard.txt) is generated from the actual ASCII renderer. The [test plan](docs/test-plan.md) lists outstanding gates, including installed tunnels, native platforms, recovery, signing and long-running tests. See [license review](docs/licenses.md) before considering distribution.
