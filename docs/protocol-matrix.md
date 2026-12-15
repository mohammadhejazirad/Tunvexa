# Protocol evidence, 2026-12-15

The [generated per-case results](protocol-results.md) cover Linux amd64, Ubuntu 26.04.1, kernel 7.0.0-48-generic, the development worker linked with sing-box v1.14.9 and a separate local upstream lab server. Both processes used the same pinned upstream library. These results establish interoperability with that lab server only.

Run `make integration` for the whole loopback lab. Use `make matrix` to repeat the two protocol suites with race detection and generate protocol-results.md in the private build directory. The [report generator](../scripts/protocol-evidence.py) requires a test event for each expected variant and payload test. A skip, missing result, failure or unexpected test fails the command.

## What passed

- **26 IPv4 cases.** Each required an HTTPS origin response through both the local SOCKS5 and HTTP CONNECT ports. The fourteen [TestDataPlane](../internal/engine/engine_test.go) cases start and stop the supervisor and exercise the control channel. The twelve positive [TestTLSLab](../internal/engine/tls_test.go) cases run the same verified worker directly with a test-only trust root and the same probe function. They use share URI imports. The TLS origin is separate from authentication and encryption of the proxy leg.
- **22 UDP cases.** The [payload test](../internal/engine/payload_test.go) requires a random 1,024-byte payload, delivery to a loopback UDP server and the exact response through a SOCKS5 UDP association. SOCKS4, SOCKS4a and HTTP(S) CONNECT are excluded. This measurement is independent of the carrier protocol.
- **24 IPv6 destination cases.** Both local IPv4 listeners reached an HTTPS target on ::1 through the IPv4 upstream. SOCKS4 and SOCKS4a were excluded. IPv6 proxy listeners and IPv6 transport to the upstream remain untested.
- **Authentication failures.** The TLS lab rejected a wrong REALITY public key, wrong Trojan password and incorrect server name. The REALITY server used ephemeral X25519 keys and a second local TLS handshake server. The data plane test also checked untrusted origin certificates and loss of the upstream.
- **Remote hostname.** The [CLI process test](../scripts/cli-test.py) used origin.invalid, a test certificate with that hostname, and a predefined hosts mapping on the upstream HTTP proxy. Both probe paths succeeded. The same test connected through HTTP outbounds imported from an HTTPS Clash subscription, Base64 URI, Xray JSON and sing-box JSON.

## Untested scope

| Area | Result | Missing evidence |
|---|---|---|
| WireGuard | NOT RUN | Native and userspace adapters, encrypted gateway traffic and recovery |
| OpenVPN | NOT RUN | Validated adapter, TCP and UDP gateways, certificates and interactive credentials |
| OpenConnect AnyConnect | NOT RUN | Audited adapter, ocserv and authorized representative gateway |
| Xray and Mihomo native engines | NOT RUN | Independent binaries and native configuration tests |
| Tunnel Mode | NOT RUN | Installed helper, protected routing, DNS, IPv6, management continuity and rollback |
| Other platforms and public networks | NOT RUN | Native tests and authorized independent endpoints |

Packet-capture leak analysis, broader remote DNS behavior, XHTTP, additional authentication and transport combinations, failover and vendor interoperability remain open. No result here establishes production suitability.
