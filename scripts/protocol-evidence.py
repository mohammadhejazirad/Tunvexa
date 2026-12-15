"""Produce a credential-free matrix from named Go subtest completion events."""
import json
import os
from pathlib import Path
import platform
import subprocess
import sys
import hashlib

out = Path(sys.argv[1]).absolute()
cases = {
    "TestDataPlane": {
        "shadowsocks": "Shadowsocks AES-256-GCM",
        "ss2022": "SS2022 BLAKE3 AES-128-GCM",
        "socks4": "SOCKS4",
        "socks4a": "SOCKS4a",
        "socks5": "SOCKS5 with authentication",
        "http": "HTTP CONNECT with authentication",
        "vmess": "VMess TCP",
        "vmess-ws": "VMess WebSocket",
        "vmess-grpc": "VMess gRPC",
        "vmess-httpupgrade": "VMess HTTPUpgrade",
        "vless": "VLESS TCP",
        "vless-ws": "VLESS WebSocket",
        "vless-grpc": "VLESS gRPC",
        "vless-httpupgrade": "VLESS HTTPUpgrade",
    },
    "TestTLSLab": {
        "vless-tls": "VLESS TLS",
        "vless-tls-ws": "VLESS TLS WebSocket",
        "vless-tls-grpc": "VLESS TLS gRPC",
        "vless-tls-httpupgrade": "VLESS TLS HTTPUpgrade",
        "vmess-tls": "VMess TLS",
        "vmess-tls-ws": "VMess TLS WebSocket",
        "vmess-tls-grpc": "VMess TLS gRPC",
        "vmess-tls-httpupgrade": "VMess TLS HTTPUpgrade",
        "vless-vision": "VLESS TLS with XTLS Vision",
        "vless-reality": "VLESS REALITY",
        "vless-reality-vision": "VLESS REALITY with XTLS Vision",
        "trojan": "Trojan TLS",
        "trojan-ws": "Trojan TLS WebSocket",
        "trojan-grpc": "Trojan TLS gRPC",
        "trojan-httpupgrade": "Trojan TLS HTTPUpgrade",
        "anytls": "AnyTLS",
        "https": "HTTPS CONNECT with authentication",
        "hysteria2": "Hysteria2",
        "tuic": "TUIC",
    }
}
prohibitions = {"TestTLSLab/" + code for code in ("wrong-password", "wrong-host", "vless-wrong-key", "vless-wrong-user", "vmess-wrong-user")}
env = dict(os.environ, TUNVEXA_TEST_CORE=str(out / "tunvexa-core"), TUNVEXA_TEST_SERVER=str(out / "lab-server"))
proc = subprocess.run(["go", "test", "-json", "-count=1", "-race", "-run", "^(TestDataPlane|TestTLSLab)$",
                       "./internal/engine"], env=env, capture_output=True, text=True)
results = {}
for line in proc.stdout.splitlines():
    event = json.loads(line)
    if "Test" in event and event["Action"] in ("pass", "fail", "skip"):
        results[event["Test"]] = {"pass": "PASS", "fail": "FAIL", "skip": "NOT RUN"}[event["Action"]]
expected = set(prohibitions)
rows = []
for suite, entries in cases.items():
    expected.add(suite)
    for code, label in entries.items():
        name = f"{suite}/{code}"
        expected.update((name, name + "/duplex", name + "/reconnect"))
        if code != "socks4":
            expected.add(name + "/remote-name")
        if code not in {"socks4", "socks4a"}:
            expected.add(name + "/ipv6-origin")
            if code not in {"http", "https"}:
                expected.update((name + "/udp4", name + "/udp6"))
        states = [results.get(name + tail, "NOT RUN") for tail in
                  ("", "/udp4", "/udp6", "/ipv6-origin", "/remote-name", "/duplex", "/reconnect")]
        rows.append(f"| {label} | `{name}` | " + " | ".join(states) + " |")

digest = hashlib.sha256((out / "tunvexa-core").read_bytes()).hexdigest()
report = [
    "# Local protocol results",
    "",
    f"Host {platform.system()} {platform.release()} {platform.machine()}. Worker SHA-256 `{digest}`.",
    "",
    "Peer SHA-256 `" + hashlib.sha256((out / "lab-server").read_bytes()).hexdigest() + "`.",
    "Unmodified sing-box 1.14.9 peer." if env.get("TVX_STOCK_PEER") == "1" else
    "The default lab peer includes a [Trojan stream-read fix](provenance.md#trojan-lab-peer). Stock 1.14.9 HTTPUpgrade was intermittent.",
    "",
    "Generated from Go test events by `make matrix`. For scope and limitations see [the protocol notes](protocol-matrix.md).",
    "",
    "Only the peer maps the reserved test hostname. Both local listeners must reach the HTTPS origin with the correct TLS server name. All upstream connections use IPv4.",
    "",
    "| Outbound | Subtest | HTTPS to IPv4 | UDP to IPv4 | UDP to IPv6 | HTTPS to IPv6 | Peer resolves name | 32 KiB echo on both paths | Relaunch and repeat |",
    "|---|---|---|---|---|---|---|---|---|",
    *rows, "",
    "## Rejection tests", "",
    *[f"- `{test}` {results.get(test, 'NOT RUN')}" for test in sorted(prohibitions)],
]
(out / "protocol-results.md").write_text("\n".join(report) + "\n")
if proc.returncode or expected != set(results) or any(v != "PASS" for v in results.values()):
    sys.exit("Incomplete or failed protocol cases. Inspect protocol-results.md and rerun make integration.")
print(f"Verified {len(rows)} IPv4, {sum(k.endswith('/udp4') for k in results)} UDP to IPv4, "
      f"{sum(k.endswith('/udp6') for k in results)} UDP to IPv6, {sum(k.endswith('/remote-name') for k in results)} remote names, "
      f"{sum(k.endswith('/ipv6-origin') for k in results)} IPv6 origin, {len(rows)} duplex, {len(rows)} reconnect and {len(prohibitions)} rejection cases")
