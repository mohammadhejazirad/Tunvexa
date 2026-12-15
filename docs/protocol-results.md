# Local protocol results

Host Linux 7.0.0-48-generic x86_64. Worker SHA-256 `373810e409f1edbd0630b6abd9c9d861a82791c29b3d3a00e799c207b65a0e5f`.

Peer SHA-256 `916428eb40cb11f5eec2b04ae8e0922c8286a80fb8f6dc3590750e3f1073dc03`.
The default lab peer includes a [Trojan stream-read fix](provenance.md#trojan-lab-peer). Stock 1.14.9 HTTPUpgrade was intermittent.

Generated from Go test events by `make matrix`. For scope and limitations see [the protocol notes](protocol-matrix.md).

Only the peer maps the reserved test hostname. Both local listeners must reach the HTTPS origin with the correct TLS server name. All upstream connections use IPv4.

| Outbound | Subtest | HTTPS to IPv4 | UDP to IPv4 | UDP to IPv6 | HTTPS to IPv6 | Peer resolves name | 32 KiB echo on both paths | Relaunch and repeat |
|---|---|---|---|---|---|---|---|---|
| Shadowsocks AES-256-GCM | `TestDataPlane/shadowsocks` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| SS2022 BLAKE3 AES-128-GCM | `TestDataPlane/ss2022` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| SOCKS4 | `TestDataPlane/socks4` | PASS | NOT RUN | NOT RUN | NOT RUN | NOT RUN | PASS | PASS |
| SOCKS4a | `TestDataPlane/socks4a` | PASS | NOT RUN | NOT RUN | NOT RUN | PASS | PASS | PASS |
| SOCKS5 with authentication | `TestDataPlane/socks5` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| HTTP CONNECT with authentication | `TestDataPlane/http` | PASS | NOT RUN | NOT RUN | PASS | PASS | PASS | PASS |
| VMess TCP | `TestDataPlane/vmess` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VMess WebSocket | `TestDataPlane/vmess-ws` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VMess gRPC | `TestDataPlane/vmess-grpc` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VMess HTTPUpgrade | `TestDataPlane/vmess-httpupgrade` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS TCP | `TestDataPlane/vless` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS WebSocket | `TestDataPlane/vless-ws` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS gRPC | `TestDataPlane/vless-grpc` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS HTTPUpgrade | `TestDataPlane/vless-httpupgrade` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS TLS | `TestTLSLab/vless-tls` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS TLS WebSocket | `TestTLSLab/vless-tls-ws` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS TLS gRPC | `TestTLSLab/vless-tls-grpc` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS TLS HTTPUpgrade | `TestTLSLab/vless-tls-httpupgrade` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VMess TLS | `TestTLSLab/vmess-tls` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VMess TLS WebSocket | `TestTLSLab/vmess-tls-ws` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VMess TLS gRPC | `TestTLSLab/vmess-tls-grpc` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VMess TLS HTTPUpgrade | `TestTLSLab/vmess-tls-httpupgrade` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS TLS with XTLS Vision | `TestTLSLab/vless-vision` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS REALITY | `TestTLSLab/vless-reality` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| VLESS REALITY with XTLS Vision | `TestTLSLab/vless-reality-vision` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| Trojan TLS | `TestTLSLab/trojan` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| Trojan TLS WebSocket | `TestTLSLab/trojan-ws` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| Trojan TLS gRPC | `TestTLSLab/trojan-grpc` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| Trojan TLS HTTPUpgrade | `TestTLSLab/trojan-httpupgrade` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| AnyTLS | `TestTLSLab/anytls` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| HTTPS CONNECT with authentication | `TestTLSLab/https` | PASS | NOT RUN | NOT RUN | PASS | PASS | PASS | PASS |
| Hysteria2 | `TestTLSLab/hysteria2` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| TUIC | `TestTLSLab/tuic` | PASS | PASS | PASS | PASS | PASS | PASS | PASS |

## Rejection tests

- `TestTLSLab/vless-wrong-key` PASS
- `TestTLSLab/vless-wrong-user` PASS
- `TestTLSLab/vmess-wrong-user` PASS
- `TestTLSLab/wrong-host` PASS
- `TestTLSLab/wrong-password` PASS
