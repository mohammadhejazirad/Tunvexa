# Local protocol results

Host Linux 7.0.0-48-generic x86_64. Worker SHA-256 `d90c43a6ad315784d26d56286da43813809295d669b9e584cbea853763ebcb29`.

Generated from Go test events by `make matrix`. For scope and limitations see [the protocol notes](protocol-matrix.md).

| Outbound | Subtest | HTTPS to IPv4 | UDP over IPv4 | HTTPS to IPv6 | 32 KiB echo on both paths | Relaunch and repeat |
|---|---|---|---|---|---|---|
| Shadowsocks AES-256-GCM | `TestDataPlane/shadowsocks` | PASS | PASS | PASS | PASS | PASS |
| SS2022 BLAKE3 AES-128-GCM | `TestDataPlane/ss2022` | PASS | PASS | PASS | PASS | PASS |
| SOCKS4 | `TestDataPlane/socks4` | PASS | NOT RUN | NOT RUN | PASS | PASS |
| SOCKS4a | `TestDataPlane/socks4a` | PASS | NOT RUN | NOT RUN | PASS | PASS |
| SOCKS5 with authentication | `TestDataPlane/socks5` | PASS | PASS | PASS | PASS | PASS |
| HTTP CONNECT with authentication | `TestDataPlane/http` | PASS | NOT RUN | PASS | PASS | PASS |
| VMess TCP | `TestDataPlane/vmess` | PASS | PASS | PASS | PASS | PASS |
| VMess WebSocket | `TestDataPlane/vmess-ws` | PASS | PASS | PASS | PASS | PASS |
| VMess gRPC | `TestDataPlane/vmess-grpc` | PASS | PASS | PASS | PASS | PASS |
| VMess HTTPUpgrade | `TestDataPlane/vmess-httpupgrade` | PASS | PASS | PASS | PASS | PASS |
| VLESS TCP | `TestDataPlane/vless` | PASS | PASS | PASS | PASS | PASS |
| VLESS WebSocket | `TestDataPlane/vless-ws` | PASS | PASS | PASS | PASS | PASS |
| VLESS gRPC | `TestDataPlane/vless-grpc` | PASS | PASS | PASS | PASS | PASS |
| VLESS HTTPUpgrade | `TestDataPlane/vless-httpupgrade` | PASS | PASS | PASS | PASS | PASS |
| VLESS TLS | `TestTLSLab/vless-tls` | PASS | PASS | PASS | PASS | PASS |
| VLESS TLS with XTLS Vision | `TestTLSLab/vless-vision` | PASS | PASS | PASS | PASS | PASS |
| VLESS REALITY | `TestTLSLab/vless-reality` | PASS | PASS | PASS | PASS | PASS |
| VLESS REALITY with XTLS Vision | `TestTLSLab/vless-reality-vision` | PASS | PASS | PASS | PASS | PASS |
| Trojan TLS | `TestTLSLab/trojan` | PASS | PASS | PASS | PASS | PASS |
| Trojan TLS WebSocket | `TestTLSLab/trojan-ws` | PASS | PASS | PASS | PASS | PASS |
| Trojan TLS gRPC | `TestTLSLab/trojan-grpc` | PASS | PASS | PASS | PASS | PASS |
| Trojan TLS HTTPUpgrade | `TestTLSLab/trojan-httpupgrade` | PASS | PASS | PASS | PASS | PASS |
| AnyTLS | `TestTLSLab/anytls` | PASS | PASS | PASS | PASS | PASS |
| HTTPS CONNECT with authentication | `TestTLSLab/https` | PASS | NOT RUN | PASS | PASS | PASS |
| Hysteria2 | `TestTLSLab/hysteria2` | PASS | PASS | PASS | PASS | PASS |
| TUIC | `TestTLSLab/tuic` | PASS | PASS | PASS | PASS | PASS |

## Rejection tests

- `TestTLSLab/vless-wrong-key` PASS
- `TestTLSLab/wrong-host` PASS
- `TestTLSLab/wrong-password` PASS
