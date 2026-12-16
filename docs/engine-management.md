# Engine management

This internal client authorizes exact Linux amd64 and arm64 primary workers. Optional engine pins remain amd64 only. Review [input origins and digests](provenance.md) before using any binary. Run `tunvexa engines list --json` or press **7** in the dashboard. Verified describes a binary pin. A kernel interface, driver, supported gateway or installed network service requires a separate check.

| Component | Pin used in the lab | Available operation |
|---|---|---|
| tunvexa-core | sing-box 1.14.9 | Base loopback proxy. An external TUN descriptor is used only in the isolated lab. |
| tunvexa-xray | Xray-core 26.11.9, custom module graph | Optional VLESS packet-up XHTTP over TLS and HTTP/2. TCP destinations only. |
| wg | wireguard-tools 1.0.20250521-1ubuntu1 | Check /usr/bin/wg or verify a specified absolute file. Native kernel lab only. |
| openvpn | Ubuntu 2.7.0-1ubuntu1.4 | Check /usr/sbin/openvpn. Inline client and protected Unix management lab only. |
| openconnect | Ubuntu 9.12-3.3 | Check /usr/sbin/openconnect. TLS against ocserv 1.3.0-3 in KVM only. |

## Base

`make build` creates the controller and worker. Keep the two together. Use `engines verify` for the default worker or specify an absolute path via `--core`. The client checks file type, owner, mode, size and digest and executes an open descriptor. It refuses to run an unrecognized worker. The stock upstream CLI has a different interface and dependency graph.

## Optional Xray

Run the following on a trusted Linux amd64 build machine. The optional target performs live local transport checks and uses Go vulnerability data. It requires the same lab prerequisites as the base build. The separate ZIP supplied upstream is excluded by the current pin.

```sh
make offline-xray
bin="$HOME/.cache/tunvexa-dev/tunvexa"
addon="$HOME/.cache/tunvexa-dev/tunvexa-xray"
"$bin" engines verify --engine xray --file "$addon"
```

For a portable workspace the client discovers a verified tunvexa-xray beside tunvexa-core. For a [user installation](installation.md), stop the installed daemon and dashboard, then import the file. On an offline machine use a verified copy of the binary from the same internal build under an absolute private path. Keep execute permission for the owner. Never install an untrusted archive or treat an accompanying unsigned checksum as proof of origin.

```sh
"$bin" engines import --user --engine xray --file "$addon" --dry-run
"$bin" engines import --user --engine xray --file "$addon" --yes
"$HOME/.local/lib/tunvexa/tunvexa" engines verify --engine xray
"$bin" engines remove --user --engine xray --dry-run
```

Use `--yes` in place of `--dry-run` to remove the optional engine. The client never forwards arbitrary JSON or external engine arguments. VLESS XHTTP needs explicit mode packet-up, host, slash-prefixed path, TLS and SNI. ALPN may be omitted or set to h2. Other modes, REALITY on this path and unsupported fields fail validation. A missing engine stops the operation. Byte counters are unavailable on this path.

## Upgrade policy

Use `repair --user` from the trusted build to restage the managed pair and any verified add-on. An incorrect new engine fails before the directory exchange. This is a fixed-pin repair mechanism. There is no signed update channel, version rollback store, automatic native VPN deployment or in-app download. New versions require code review, compatibility and license checks, repeatable builds, matching evidence and explicit approval. Never edit a digest to accept an unknown executable.
