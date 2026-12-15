# IP detection

Public address checks run only through the SOCKS port of a connected Tunvexa session. The HTTP client does not use `HTTP_PROXY` or a direct dial. If the proxy dial fails, the result is `Public IP: Verification unavailable` and the session stays up.

```sh
tunvexa ip
tunvexa ip --refresh --json
```

`ip` returns the last saved summary until `--refresh`. The dashboard key `g` refreshes while the session is connected. An authenticated local proxy is refused, because this command will not put the proxy password into the check.

Providers:

| Provider | URL | What it returns |
|---|---|---|
| ipify | `https://api.ipify.org?format=json` | IPv4 JSON `ip` |
| ipify | `https://api6.ipify.org?format=json` | IPv6 JSON `ip` when the proxy path has IPv6 |
| MyIP.com | `https://api.myip.com/` | JSON `ip`, `country`, and ISO `cc` |

The MyIP.com API notes were read at <https://www.myip.com/api-docs/>. ipify is documented at <https://www.ipify.org/>. `ip.me` and `https://chabokan.net/ip/` were not used because this client does not scrape HTML. No account token is sent. The request body is empty.

Country text is an approximate label from the provider. The dashboard uses the ISO code when ASCII or `--no-color` mode is on, and a regional-indicator pair otherwise. IPv4 and IPv6 are separate requests. A missing family is `Not Available`, not a copy of the VPN server address.

These checks were exercised with a local HTTP fixture and with a closed loopback port (`go test ./internal/ipdetect/`). A live proxy egress lookup was not run.
