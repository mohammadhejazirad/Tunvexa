# Migration from v2rayN

The tested input is a JSON export that uses the v2rayN 7.25.6 profile field names (`profileItems` or `vmess`, plus `subItem`). The file is opened read-only. Tunvexa does not rename, delete, or rewrite it.

```sh
tunvexa migrate --file /path/to/guiNConfig.json --dry-run
tunvexa migrate --file /path/to/guiNConfig.json
```

Supported simple profiles are converted to the URI shapes Tunvexa already parses: VMess, VLESS, Shadowsocks, SOCKS, Trojan, Hysteria2, TUIC, HTTP, and Anytls. Profiles that disable certificate verification are skipped. Custom core files, WireGuard entries, policy groups, proxy chains, MASQUE, Naive, and raw outbounds are counted as skipped. Subscription URLs are counted and not fetched. Add each one afterward with `subs add` so the fetch route is explicit.

`guiNDB.db` is refused. Export JSON from v2rayN, or import individual links and `.conf` / `.ovpn` files. A report contains counts and reasons only. It does not contain passwords or subscription URLs.

This path was tested with a synthetic JSON fixture (`go test ./internal/migrate/`). A copy of a real v2rayN database was not available in this run.

The reader limits input to 5,000,000 bytes, 10,000 total entries, 16 levels and 300,000 JSON values. Ambiguous duplicate keys and trailing JSON invalidate the document. Nonempty unsupported profile options, fractional port numbers and unknown security modes cause that profile to be skipped. Review the dry-run counts before importing. An HTTPS candidate is classified locally without resolving the hostname.
