# Development evidence for the intended v1.0.0

**Release blocked.** All ten gates in the [acceptance register](test-plan.md) have open items. No production authorization, public version, tag, or release was created.

These checks ran on 2026-12-15 on Ubuntu 26.04.1 LTS, Linux amd64, kernel 7.0.0-48-generic, with Go 1.27.5. The local development/linux-supervision branch starts at fefc53d from the [configured origin](https://github.com/mohammadhejazirad/Tunvexa). The baseline was also rebuilt from a Git archive for comparison. The following identities refer to the development binaries built at f5bcda7, including the controller fix at d440620. Later lab and documentation changes use the same binaries. Cross-compilation only establishes that both programs build. See the [OS register](compatibility.md).

## Build identity

| File | SHA-256 |
|---|---|
| tunvexa | `e7ed0eef2df25d709e846f52f804af1d5c0855323b50b2253b0c5dae9a893bc9` |
| tunvexa-core | `d90c43a6ad315784d26d56286da43813809295d669b9e584cbea853763ebcb29` |
| Optional tunvexa-xray | `c5e23c36992691134dc26681527b92ee31f16fc11d0e19522e30c32ab95c389e` |
| Lab server | `3ff581e904df6c36f2fa55669fb0fe48a8c8f19f3e88e926081bd6e944f8fa8e` |
| Internal Linux amd64 archive | `be00dae3a22f4ee358d97b19d8958afde3d632f4f6003f1182a642b553bc8e03` |
| Optional Xray archive | `d0661bc822cda4229fb328276ca55bffbae6d3ff2d29ce3e9de3ce047d9ddcbd` |

The [discovery record](research.md) and [input provenance](provenance.md) identify sources, versions and upstream restrictions. The [base inventory](sbom.cdx.json) covers 82 components. The [optional inventory](sbom-xray.cdx.json) covers 48. Review [license status](licenses.md), [security assumptions](security-model.md), [package sizes and hashes](package-sizes.json), and [resource measurements](size-report.md). The lab command is excluded from all runtime packages. Unsigned hashes cannot establish publisher identity.

## Local results

Use a private build directory and ordinary account. The networking targets require the isolated environments and verified inputs documented in [network recovery](network-recovery.md), [packaging](packaging.md) and [provenance](provenance.md). A PASS covers the named scenario only.

| Scope | Command or source | Result |
|---|---|---|
| Discovery | `python3 scripts/upstream-check.py` | PASS for five release tag and commit comparisons. Maintenance and license review remains ongoing. |
| Generated UI and modules | `make generate`, compare internal/ui/wizard, `make check` | PASS. GSX output matched, modules verified, tidy diff empty, gofmt, go vet and template checks passed. |
| Integration | `make integration` | PASS. Uncached Go race and coverage run, private installation, CLI, real proxy and PTY processes. See coverage below. |
| Fuzz smoke | `make check` and the [VPN fuzz commands](../.github/workflows/test.yml) | PASS. Four workers, six seconds requested per target. FuzzParse 33,040 executions, FuzzControl 6,170, FuzzWireGuard 482,765, FuzzOpenVPN 17,221. Counts depend on scheduling and the starting corpus. |
| Base proxy | `make matrix` | PASS for [26 generated cases](protocol-results.md), including two-listener random 32 KiB echo and reconnect, 22 UDP echoes, 24 IPv6 destinations and three rejection cases. See [specific protocols and boundaries](protocol-matrix.md). |
| Xray | `make offline-xray` | PASS for five packet-up XHTTP checks, inspection, offline import, repair, rejected replacement and removal. The unexecuted stock upstream binary had 15 vulnerability findings. It is excluded. |
| Subscriptions | `make integration`, `make network` | PASS for direct private HTTPS under explicit policy, ETag, 304, quota, schedule, redaction, invalid data, authoritative DNS change, live VLESS proxy with direct provider access prohibited, loss of proxy and encrypted snapshot preservation. |
| Batch testing | `TVX_BATCH_ROUNDS=100 python3 -u scripts/cli-test.py "$HOME/.cache/tunvexa-dev/tunvexa"` | PASS for 400 ordered authenticated samples with separate SOCKS5 and HTTP TLS timings. Additional four-profile runs passed inside KVM. See the earlier failure below. |
| Foreground and managed proxy | [CLI process test](../scripts/cli-test.py) | PASS. Child-scoped environment and payload, mixed authentication over both loopback families, anonymous rejection, managed restart and recovery after worker SIGKILL. A dashboard SIGKILL left the same worker, timestamp and both HTTPS paths intact. Killing the active daemon caused worker exit and port release. Stale IPC failed closed. Restart required a new connection request. |
| Real carrier loss | `TVX_LINK_LOSS=1 make network` and `make network-vm` | PASS in a detached veth lab. The daemon remained active across SSH session closure. Taking down the remote interface caused a failed probe, Reconnecting and refusal to start a child. After carrier restoration both paths and SSH passed. The host namespace trial measured 33.08 s down and 1.29 s to reverify. |
| Stress | `make stress` | PASS. Warm-up and 100 VLESS cycles. The test process had 7 descriptors and 2 goroutines at warm-up and each 25-cycle interval. |
| TUN and custom-port SSH | `make network`, `make network-vm` | PASS in isolated Linux labs. Nine full or split cases, worker relaunch, read-back, dual-stack TCP and UDP, DNS, MTU, leak probes, established and fresh SSH on port 43210. Independent watchdog timeout, channel loss, SSH loss, route, address, rule, link and resolver drift, repeated recovery after watchdog death and refusal to delete altered firewall state. |
| KVM lifecycle | `make network-vm` | PASS for two vCPUs and 1 GiB RAM, QMP-observed deep sleep and wake during VLESS, SSH and data checks, second-UID rejection, reboot with idle installed daemon, manual restart, stale socket replacement and vault preservation. A separate verified TUN remained active until the same reboot. The second boot refused and retained the old journal and verified a fresh full session in a new workspace. |
| Native VPN engines | `TVX_WG="$wg" make network-openvpn`, `make network-oc OC_LAB="$inputs"` | PASS. Two Linux WireGuard sessions with PSK and counters. OpenVPN mutual TLS and password on TCP and UDP, reconnect and bad authentication. OpenConnect TLS and authgroup against ocserv in a separate guest, two 32 KiB transfers, password and trust failures. These are isolated adapters. No authorized corporate gateway or MFA was tested. |
| Terminal | [PTY tests](../scripts/pty-test.py) and [dashboard capture](dashboard.png) | PASS on Linux at 60×16, 80×24, 100×28 and 120×32. Renderer handoff, setup, install, resize, Ctrl+C and terminal restoration. The screenshot uses a private, empty workspace. |
| Installed user service | `make systemd-vm LAB_KERNEL="$kernel"` | PASS in a separate guest with systemd 259.9-0ubuntu0.1. Install, opt-in enable, new boot, automatic start, UID, effective capabilities, cgroup, core limit, no-new-privileges, automatic restart after SIGKILL, explicit service operations and uninstall. No PAM or logind acceptance. |
| Static and vulnerability checks | `make audit scan offline-xray` | PASS for Staticcheck v0.8.2, Gitleaks v8.30.1 on the tree and Git history with [one excluded historical package digest](../.gitleaksignore), and govulncheck v1.11.0. No govulncheck findings in controller source, tagged worker source, worker binary, optional Xray source or rebuilt Xray binary in this run. OS libraries, drivers and untested paths still require review. |
| Artifacts | `make cross package measure` and [additional packaging checks](packaging.md) | PASS for six compiled pairs, 18 base payload checks, checksums and the hard 50 MB limit. All pairs exceed the 30 MB goal. Repeated 14 archive and Linux package hashes matched. MSI timestamps vary. Separate offline Xray archive verified. Both Darwin payloads passed local [staging tests](../scripts/macos-test.py), including tamper, mode, symlink, extra file and wrong-architecture rejection. Native .pkg production is NOT RUN. |
| Package transactions | `make package rpm-test pacman-test alpine-test` with local prerequisites | PASS for amd64 DEB, RPM and pacman in detached roots, APK in an Alpine 3.25.0 guest with an Ubuntu kernel. Fresh lab keys signed test copies only. Untrusted and altered inputs rejected. The installed Alpine worker passed all 26 proxy cases. AppImage extraction and verification ran on amd64. No native Windows or Apple installer results. |
| Long-running stability | `make soak` | IN PROGRESS. A fresh run started for the current controller at 14:20:05 Tehran time on 2026-12-15. It requires 86,400 seconds, scheduled reconnects and worker kills, verified payloads and successful teardown. Earlier builds do not contribute elapsed time. A second independent 86,400-second run of `make network-soak` started at 14:35:01 with matching hashes. The 65-second preflight passed. Both full runs await completion. |
| Hosted pipeline | [CI](../.github/workflows/ci.yml) and [release audit](../.github/workflows/release.yml) | NOT RUN on GitHub. Local workflow syntax and GoReleaser schema checks only. No signing or publication job is enabled. |

Statement coverage in the uncached race run was 100% domain, 85.9% profiles, 90.6% subscriptions, 84.4% storage, 92.9% AnyConnect, 96.5% OpenVPN, 91.8% WireGuard, 66.0% application, 51.8% CLI, 43.9% engine, 12.3% network and 68.2% UI. The main entry point, installer and generated wizard showed 0% instrumented coverage. Separate external process and VM checks do not raise these figures.

## Failed trials and limits

A previous KVM group run lacked a verification timestamp. The original assertion obscured its error. Redacted checks then reproduced loopback port conflicts both locally and in KVM. The controller had closed the temporary listener before validating the core. It now holds it until worker launch, tracks in-process claims through teardown and bounds retries for port conflicts. The original missing timestamp alone cannot establish its precise cause. The handoff to an external process still has a short bind window. Specified user ports never silently change.

An Alpine test boot failed during initramfs unpacking. The shared test executable also proved dynamically linked on that run. The Alpine target now builds a dedicated static executable and uses a 1,536 MiB guest. Both the direct retest and a fresh make target passed. The original unpacking failure has no isolated single-cause diagnosis.

The [Linux watchdog](network-recovery.md) ran only in controlled guest and namespace environments. No host routing, DNS, firewall, startup or power setting changed. Live tunnel activation is blocked in the user application. Privileged installation and authorization, broader protocol interoperability, protected recovery, MFA, full UI, system proxy, signed updates, native targets, security review, long-term behavior, approval and protected release automation remain open. See [all acceptance items](test-plan.md).

## Later workspace increment

A following local change added mixed import, a read-only v2rayN 7.25.6 JSON reader, loopback-only IP checks, vault preferences, and an exit prompt that can leave a daemon connected. On this Ubuntu host, `go test` passed for `internal/ingest`, `internal/ipdetect`, `internal/migrate`, `internal/app`, `internal/ui`, `internal/cli`, `internal/profiles`, and `internal/storage`. No new package hash, RSS sample, live egress lookup, SSH logout trial, or 24-hour run was recorded for that change. Production remains blocked. The parity table is `docs/v2rayn-feature-parity.md`.
