# IP detection

Public address checks run only through the SOCKS port of a connected Tunvexa session. The HTTP client does not use `HTTP_PROXY` or a direct dial. If the proxy dial fails, the command returns a connection error and the session stays up.

```sh
tunvexa ip
tunvexa ip --refresh --json
```

`ip` reuses an encrypted result for up to five minutes only for the same verified profile, connection start and listener settings. A failed refresh invalidates the previous result. Redirects, oversized replies and nonpublic addresses are refused. A country label requires a matching address. The dashboard key `g` refreshes when attached to a running session. A foreground connection started inside the dashboard can be checked from a second terminal. An authenticated local proxy is refused, because this command will not put the proxy password into the check.

Providers:

| Provider | URL | What it returns |
|---|---|---|
| ipify | `https://api.ipify.org?format=json` | IPv4 JSON `ip` |
| ipify | `https://api6.ipify.org?format=json` | IPv6 JSON `ip` when the proxy path has IPv6 |
| MyIP.com | `https://api.myip.com/` | JSON `ip`, `country`, and ISO `cc` |

The MyIP.com API notes were read at <https://www.myip.com/api-docs/>. ipify is documented at <https://www.ipify.org/>. `ip.me` and `https://chabokan.net/ip/` were not used because this client does not scrape HTML. No account token is sent. The request body is empty.

Country text is an approximate label from the provider. The dashboard uses the ISO code when ASCII or `--no-color` mode is on, and a regional-indicator pair otherwise. IPv4 and IPv6 are separate requests. A missing family is `Not Available`, not a copy of the VPN server address.

These checks were exercised with local HTTPS fixtures and with a closed loopback port (`go test ./internal/ipdetect/`). The isolated `make network` lab also exercised the CLI against TLS fixtures through a real VLESS proxy while the provider address was inaccessible directly. The test verifies a cache hit, provider loss, invalidation and same-profile reconnection. It measures no real public egress and contacts no public provider.
