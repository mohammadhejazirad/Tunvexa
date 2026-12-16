# Protocol and engine evidence

2026-12-15 to 2026-12-16 · Ubuntu 26.04.1 amd64 · Linux 7.0.0-48-generic. Results are limited to controlled local servers. Tunnel PASS means the adapter and packet path worked in an isolated lab. The [installed CLI and daemon test](network-recovery.md#daemon-controlled-tunnel) covers 18 configurations with a separately provisioned system service in KVM. Other tunnel results concern adapter tests. Host deployment remains blocked.

Before the [client handoff change](provenance.md#httpupgrade-client-handoff-and-linux-pin-review), stock sing-box 1.14.9 passed 345 of 350 trials and reported five short headers. The new worker passed [500 full trials on each peer](trojan-trials.json), including the unmodified server. The linked [proxy matrix](protocol-results.md) uses the stock server. The controlled managed tunnel test also passed with the unmodified server. A further 100 of 100 stock trials passed using `make trojan-network TROJAN_RUNS=100` on Linux amd64. A fresh network namespace used MTU 1280, disabled TSO, GSO and GRO, and applied 3 ms delay with 1 ms jitter to loopback traffic. Linux netem reported 236,107 packets and zero drops. This exercises delayed and segmented traffic without proving how an arbitrary remote peer splits the first application read. The handoff remains a timing mitigation.

## Linux amd64

| Protocol | Engine | Proxy | Tunnel lab | Scope |
|---|---|---|---|---|
| VLESS | sing-box 1.14.9 | PASS | PASS | Proxy TCP, WebSocket, gRPC, HTTPUpgrade, TLS and REALITY with and without Vision. Managed full TUN over TCP/TLS with or without Vision, plus TLS over WebSocket, gRPC and HTTPUpgrade in KVM. Full TUN over TCP, TLS and REALITY with and without Vision, plus verified TLS with WebSocket, gRPC and HTTPUpgrade. REALITY uses Chrome uTLS and a separate local TLS handshake endpoint. |
| VLESS XHTTP | Xray-core 26.11.9, custom graph | PASS | NOT RUN | TLS, HTTP/2, packet-up and TCP targets only. |
| VMess | sing-box 1.14.9 | PASS | PASS | Proxy TCP, WebSocket, gRPC and HTTPUpgrade with and without TLS. Split TUN over TCP, including a managed TLS session under the installed user unit in KVM. Full TUN with TLS over TCP, WebSocket, gRPC and HTTPUpgrade. The latter three also passed as managed full sessions. |
| Trojan | sing-box 1.14.9 | PASS including stock HTTPUpgrade in this lab | PASS in adapter lab | Proxy TLS with plain TCP, WebSocket, gRPC or HTTPUpgrade. Full TUN with TLS over the same four transports in the adapter lab. Managed activation requires a matching service policy, TLS identity and TCP carrier, including HTTPUpgrade. |
| Shadowsocks | sing-box 1.14.9 | PASS | PASS | AES-256-GCM, full TUN with TCP and UDP peer traffic. |
| Shadowsocks 2022 | sing-box 1.14.9 | PASS | PASS | BLAKE3 AES-128-GCM, full TUN with TCP and UDP peer traffic. |
| SOCKS4 | sing-box 1.14.9 | PASS | NOT RUN | Unauthenticated TCP and IPv4. |
| SOCKS4a | sing-box 1.14.9 | PASS | NOT RUN | Unauthenticated TCP and IPv4. The peer resolved the private test name for both listeners. |
| SOCKS5 | sing-box 1.14.9 | PASS | NOT RUN | User and password, TCP and UDP. Dynamic UDP relay endpoints need separate policy. |
| HTTP CONNECT | sing-box 1.14.9 | PASS | NOT RUN | User and password, TCP targets. |
| HTTPS CONNECT | sing-box 1.14.9 | PASS | NOT RUN | User and password, verified TLS, TCP targets. |
| Hysteria2 | sing-box 1.14.9 | PASS | PASS | Password, TLS and QUIC, full TUN. |
| TUIC | sing-box 1.14.9 | PASS | PASS | UUID, password, TLS and QUIC, full TUN. |
| AnyTLS | sing-box 1.14.9 | PASS | PASS | Password, TLS, full TUN. |
| WireGuard | Linux kernel and wireguard-tools 1.0.20250521-1ubuntu1 | NOT RUN | PASS | Kernel peers, preshared key, counters, two sessions and dual-stack payloads. |
| OpenVPN | Ubuntu 2.7.0-1ubuntu1.4 | Unavailable | PASS | TCP and UDP, mutual TLS, password, private management, two sessions per transport and wrong password. IPv4 only. |
| AnyConnect compatible | OpenConnect 9.12-3.3 | Unavailable | PASS | TLS, authgroup and password against ocserv 1.3.0-3. Two IPv4 transfers, wrong password and untrusted CA rejection. |

The installed worker in the [Alpine 3.25.0 guest](packaging.md#additional-linux-transactions) on kernels 7.3.9-0-virt and 7.0.0-48-generic passed the same 33 sing-box variants, 33 duplex, 33 reconnect, 29 UDP per address family, 32 remote hostname, 31 IPv6 destination and five negative checks on Linux amd64. Other engines and tunnel modes are NOT RUN in that guest.

## Other OS and architecture combinations

This table applies to **each protocol and engine above**. Unavailable proxy modes stay unavailable. Only the named workloads have native evidence.

| OS | Architecture | Proxy | Tunnel | Reason |
|---|---|---|---|---|
| Linux | arm64 | PASS for 33 sing-box variants | NOT RUN | [Native Ubuntu 24.04 job](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49658892775/job/152951785674) with a pinned worker and stock peer. Xray and corporate adapters remain untested. |
| Windows | amd64 | NOT RUN | NOT RUN | Native IPC, services, drivers and lab pending. |
| Windows | arm64 | NOT RUN | NOT RUN | Native IPC, services, drivers and arm64 engines pending. |
| macOS | amd64 | NOT RUN | NOT RUN | Native components and Intel lab pending. |
| macOS | arm64 | NOT RUN | NOT RUN | Native components and Apple Silicon lab pending. |

See the [distribution and version register](compatibility.md) for all Linux targets and the [pinned components](provenance.md) for exact identities.

## Test method and boundaries

- `make matrix` generates [33 variant results](protocol-results.md) using the [event checker](../scripts/protocol-evidence.py). Missing, extra, skipped or failed tests fail the command. The worker and independent lab command both link the locked sing-box version. Each successful case probes HTTPS on both local listeners, posts and compares random 32,768-byte bodies on each path, closes the worker, reuses both ports and repeats with a fresh worker. The [14 supervisor cases](../internal/engine/engine_test.go) also test loss of the server. The [19 positive TLS cases](../internal/engine/tls_test.go) use imported URIs and private test trust. The five rejection cases cover wrong VLESS and VMess UUIDs, a wrong REALITY public key, a wrong Trojan password and an incorrect server name.
- The [payload checks](../internal/engine/payload_test.go) include 29 exact 1,024-byte UDP echoes per IP family over SOCKS5 and 31 IPv6 HTTPS destinations through an IPv4 upstream. In 32 cases the peer alone maps a reserved .invalid hostname. Both listeners must carry a verified TLS request with the expected server name. This checks remote resolution for these requests. It does not establish host-wide DNS protection. A separate [process test](../scripts/cli-test.py) covers IPv6 loopback listeners and authenticated HTTP upstream hostname resolution. No public IPv6 upstream was tested.
- `make offline-xray` exercises [five separate XHTTP cases](../internal/engine/xray_linux_test.go). Separate and authenticated mixed listeners, binary verification, transfer, reconnection, wrong UUID and untrusted CA checks are outside the 33 cases.
- [Linux network tests](network-recovery.md) use an independent watchdog and two fresh namespaces. Each of the 22 TUN configurations verifies dual-stack HTTPS and UDP, DNS, SSH on port 43210, worker relaunch, blocked direct probes after removing tunnel routes and restoration. The separate [native VPN tests](../scripts/network-test.py) and [OpenConnect VM](../scripts/ocserv-vm.py) configure addresses and routes through a harness. They have no installed policy integration.
- The separately provisioned managed tests use the stock server. In addition to VLESS, VMess and Trojan above, both Shadowsocks methods, Hysteria2, TUIC and AnyTLS passed full routing with worker restart. See the [policy and lease checks](network-recovery.md#daemon-controlled-tunnel).
- uTLS coverage is limited to the reviewed REALITY fingerprint. Arbitrary multiplexing, other XHTTP modes, Mihomo execution, full DNS leak capture, long outages, full failover, representative Cisco gateways, interactive MFA, DTLS, SSO and posture checks remain open. No result validates Internet performance or general vendor interoperability.
