# Development evidence — release blocked

**2026-12-15 · Ubuntu 26.04.1 LTS · Linux amd64 · kernel 7.0.0-48-generic · Go 1.27.5**

This is a local working directory without a Git commit or configured remote. No tag or release exists. The following results refer to the tested internal build only. A PASS in a row applies to the specific check in that row. All ten release gates have remaining work in the [acceptance register](test-plan.md).

## Build identity

| File | SHA-256 |
|---|---|
| tunvexa | `a193b524d72246726d8117181a1b269588047e8d4e9a6ff5f013b3b68e6d7e8a` |
| tunvexa-core | `331760873b72bd0ba3a571056e978f6de30de934ef6a245eb5b8869e3396d272` |
| Upstream lab server | `3ff581e904df6c36f2fa55669fb0fe48a8c8f19f3e88e926081bd6e944f8fa8e` |
| Internal Linux archive | `ee6b9273b44c954d623101e99321bb260b4a38780528b56d7055850d70452532` |

Both networking processes used [sing-box v1.14.9](https://github.com/SagerNet/sing-box/tree/45705f2fd5aaece9b64ee55802b5ec04e658c6a0) with local module dependency overrides. [Provenance](provenance.md), [discovery](research.md) and [the inventory](sbom.cdx.json) record the inputs. The lab server is excluded from the runtime package.

## Reproduction and results

| Scope | Command or source | Result |
|---|---|---|
| Toolchain and generated UI | `make generate`, compare doctor_gsx.go before and after, `make check` | PASS. GSX regenerates byte-for-byte, both modules verify, gofmt and go vet pass. |
| Parser, state and storage | `make integration` | PASS. Race detection and unit tests, including wrong passphrase, symlink, lock, duplicate, refresh conflict and encrypted restore cases. Statement coverage was 100% domain, 88.8% profiles, 91.0% subscription fetch, 84.4% storage, 72.4% application, 74.3% engine, 58.0% CLI and 66.4% dashboard. |
| Parser and control fuzz smoke | `make check` | PASS. Six seconds per target. FuzzParse recorded 13,919 executions, FuzzControl recorded 20,110. Counts vary by machine and corpus. |
| Protocol lab | `make integration`, `make matrix` | PASS for [the 26 IPv4 variants](protocol-results.md). Untrusted cert, password mismatch, hostname mismatch and wrong REALITY key rejected. |
| Subscription HTTPS policy | [Transport tests](../internal/subscriptions/transport_test.go), [schedule tests](../internal/app/subscription_test.go) | PASS. Private direct TLS with temporary test CA, 304, expiry, retry limits, cancellation, due schedule and rejection of an untrusted cert. A SOCKS fixture verified destination literals and TLS identity. A changed DNS answer on redirect was blocked. Live authoritative DNS and a provider through a running proxy are NOT RUN. |
| CLI process and payload | [cli-test.py](../scripts/cli-test.py) | PASS. Imported and tested HTTP profiles from four structured or encoded sources plus a raw URI. Both listeners passed opt-in doctor timing checks. A child received proxy settings and fetched an exact random 32,768-byte payload. Disconnect used owner-checked IPC. |
| Session repetition | `make stress` | PASS. After warm-up, 100 VLESS runs verified connections, payloads, disconnect and port release. The test process had 7 open descriptors and 2 goroutines at warm-up and after each 25 runs. This sample excludes long-term trends and system-wide leak profiling. |
| UI and terminal | [view tests](../internal/ui/view_test.go) and [pty-test.py](../scripts/pty-test.py) | PASS. 60x16, 80x24, 100x28 and 120x32. Real wizard, local setup, resize, Ctrl+C and restored terminal state. Separate [model tests](../internal/ui/forms_test.go) covered themes, input masking, lock, search, tags, clone and confirmed deletion. |
| Dependency scan | `make scan` | PASS. govulncheck v1.11.0 reported no vulnerabilities for the controller source, tagged worker source and worker binary. Initial vulnerable trials are excluded. |
| Cross builds | `make cross` and cmp of both Linux amd64 binaries across output directories | PASS. Six pairs compiled, repeated local Linux amd64 output matched. No other native runtime result. |
| Size and packaging experiment | `make measure` | PASS for internal Linux amd64 archive integrity and 50 MB limit. Extracted size exceeds the 30 MB goal. [Detailed measurements](size-report.md). |
| UDP and IPv6 | [Payload test](../internal/engine/payload_test.go) | PASS. Exact 1,024-byte UDP echo in 22 variants. HTTPS to an IPv6 loopback destination in 24 variants. See [scope](protocol-matrix.md). |
| Source audit | `make audit` | PASS. Staticcheck v0.8.2 for both modules and Gitleaks v8.30.1 for the working tree. No Git history available for review. |
| Upstream identity checks | `python3 scripts/upstream-check.py` | PASS. Five release tags and commit IDs matched the discovery baselines. No automatic updates. |
| Hosted pipeline | [ci.yml](../.github/workflows/ci.yml) | NOT RUN. Local actionlint validation only. No repository connection. |

The [dashboard capture](dashboard.png) was rendered from an isolated tmux pane without user data. The local doctor observed Ubuntu 26.04, systemd, the expected TUN character device and no effective CAP_NET_ADMIN in the controller. No interface was created. Native tunnel readiness is unverified.

Tests used controlled loopback listeners, temporary TLS trust and synthetic credentials. Build and research fetched public metadata, modules and vulnerability records. No default route, DNS, firewall, system proxy, startup, package manager or service changes were requested by the program. Disconnect closes the worker and socket. There is no network transaction to roll back in the current mode.

## Outstanding conditions

- G0, G1, G2, G3, G6 and G8 are partial. G4, G5 and native installation tests are NOT RUN. G9 has compilation and internal size evidence only.
- Installed services, network helper, real tunnel, secure SSH recovery, system proxy transactions, WireGuard, OpenVPN, AnyConnect, Xray compatibility, complete subscriptions and platform adapters remain engineering work.
- Authorized native machines and gateways, recovery consoles, all package formats, native signing and notarization, supply-chain and legal review, long-running tests and protected CI remain unavailable or unverified. No release approval can be inferred from these local checks.
