# Profiles and subscriptions

Use only authorized profiles. Feed the original data through standard input or an owned 0600 regular file. Never pass a subscription URL or credentials as command arguments. Names, groups, labels and tags are public metadata. Keep credentials out of these fields.

## Add and refresh

Unlock the dashboard, open Subscriptions and press **a** for direct HTTPS or **p** for a verified local proxy already active in the same workspace. Enter a name, optional group, format, interval and timeout. Blank format, interval and timeout fields use auto, 24h and 15s. The last field masks the HTTPS URL. Press **v** to preview a refresh or **r** to commit using the saved route.

The headless commands below assume a previously chosen private workspace and passphrase file. Keep the passphrase separate. The URL file contains one HTTPS URL.

```sh
tunvexa subs add --name Office --group Team --stdin --direct --interval 24h --timeout 15s --format auto --passphrase-file "$passfile" < "$urlfile"
tunvexa subs list --json --passphrase-file "$passfile"
tunvexa subs refresh "$source_id" --direct --dry-run --passphrase-file "$passfile"
tunvexa subs refresh "$source_id" --direct --passphrase-file "$passfile"
tunvexa subs watch "$source_id" --direct --json --passphrase-file "$passfile"
```

- Choose exactly one of `--direct` and `--via-proxy`. A manual CLI refresh selects its own route for that request. A watch requires the route saved at creation. Direct mode ignores proxy environment variables. Proxy mode checks the workspace's owner-authenticated control socket and recent session verification before using its SOCKS5 listener. Failure stops the fetch. There is no direct fallback.
- Both routes use local DNS for address validation. The resolver can observe the subscription hostname. All answers must be eligible public IPs, including at a redirect. The dialer connects to the validated literal and TLS verifies the requested hostname. At most three same-origin redirects are accepted per attempt. Userinfo, cross-origin requests, link-local, metadata, private, loopback and special ranges are blocked by default.
- An explicit exception for a private server you control is available on CLI creation with `--direct --allow-private --yes`. The URL must use a private or loopback IP literal. The exception pins that address in this encrypted source record. Hostname exceptions, relaying private targets through an upstream proxy and disabled certificate verification are unavailable. The certificate must cover the IP and chain to a trusted root.
- Set an interval of 15m to 720h and a timeout of 1s to 2m in whole seconds. A successful fetch records the next check with ±5% jitter. The deadline covers the entire HTTP attempt sequence. There are at most two retries on 408, 429, 500, 502, 503 or 504. Random delays grow from 200–400 ms to 400–800 ms. A Retry-After header stops automatic retries. TLS errors, blocked destinations and parse failures do not retry.
- A watch runs in the foreground for one source. It emits the initial schedule, then each committed diff as a separate JSON envelope in JSON mode. It rereads the schedule at the deadline or after five minutes, whichever comes first. A failed operation exits with an error after its retry budget. Ctrl+C cancels the watch. No background scheduler runs when the command is closed. The schedule shown in the UI is the next due time.
- Both compressed and decoded input are limited to 5,000,000 bytes. Only identity and gzip encodings are supported. A subscription has at most 10,000 records.

## Replace a URL or token

Open Subscriptions, select the source, press **e**, review the name and route, type **CHANGE**, then submit the new HTTPS URL in the masked field. Esc cancels. For headless use, keep the replacement out of command history. Supply it on standard input and use the previously saved route.

```sh
tunvexa subs rotate "$source_id" --stdin --direct --dry-run --passphrase-file "$passfile" < "$urlfile"
tunvexa subs rotate "$source_id" --stdin --direct --yes --passphrase-file "$passfile" < "$urlfile"
```

For a source saved through a proxy, substitute `--via-proxy` for `--direct`. Preview performs an actual fetch without writing the vault. Approval fetches a fresh response and requires a complete valid snapshot. The previous ETag and Last-Modified never accompany this request. A private source must retain its approved IP and port. The source ID, group, interval and matching profile IDs remain stable. A new snapshot replaces the previous quota. A failed validation, disabled source, duplicate URL or concurrent change prevents replacement.

## Accepted formats

| Format | Current scope |
|---|---|
| auto | Detect one of the following formats. Allow at most one outer Base64 layer. |
| uri | Raw lines, each at most 16,384 bytes. Tested forms appear in the [parser tests](../internal/profiles/parse_test.go). |
| base64 | Standard or URL-safe Base64 lists of URIs, with or without padding |
| clash | Block-style YAML with proxies and optional manual select groups of unique, known member names |
| sing-box | A restricted outbounds object using typed fields, without inbound listeners, executable options, routing or DNS rules |
| xray | A single target per outbound for HTTP, SOCKS, VLESS, VMess, Trojan and Shadowsocks, with selected TLS and stream fields. See the [schema cases](../internal/profiles/xray_test.go). VLESS packet-up XHTTP selects the optional Xray adapter. Other accepted profiles use the primary worker. |

VLESS TLS and REALITY profiles can use xtls-rprx-vision on TCP. The current REALITY subset requires explicit SNI, the tested chrome fingerprint, a 32-byte unpadded URL-safe public key and 1–8 bytes of hex short ID. Unknown options, advanced routes and TLS verification overrides are rejected. Xray-specific protocols or settings outside the reviewed adapter require a separate engine.

Auto-detected YAML starts with `proxies:`. The block-style subset has a 1 MB limit and rejects aliases, flow syntax, nested groups, direct members, automatic failover, providers and scripts. Groups are exposed for manual filtering and connection. JSON uses depth and token limits and rejects duplicate keys. Native WireGuard, OpenVPN and AnyConnect imports use separate [local formats](cli.md#local-wireguard-files). Mihomo execution, arbitrary native configuration preservation, additional clipboard backends and advanced providers remain outstanding.

## Consistency

Each successful refresh reconciles normalized outbound fields using HMAC-SHA256 with a private per-vault key. IDs are random. Credential changes create new records. A successful response retains manual renames, tags and favorites on unchanged identities. Missing records become stale, preserving an existing foreground session. A stale record cannot start another connection. Conditional requests use ETag and Last-Modified. A valid 304 updates the check time and any newly supplied quota fields while retaining entries and other metadata. Invalid data aborts replacement. A preview performs the fetch without committing changes.

Quota values are bytes. A positive Unix expiry timestamp in the past blocks new sessions from that source. An absent value or zero gives no expiration deadline. Existing connections are left alone. Local copies and exported profiles are independent of later subscription changes. Do not copy credentials beyond the provider's authorization.

VMess v2 accepts the version as the number 2 or the string "2". For gRPC, the JSON path holds the service name. The importer accepts the single-stream form and rejects nonempty authority, multi-stream mode, certificate overrides and insecure verification. Use an explicit, reviewed TLS server name. See the [format review](provenance.md#vmess-v2-format-review).
