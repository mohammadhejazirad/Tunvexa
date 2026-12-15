# Performance results for a26788b

See the [size and timing tables](size-report.md) for exact bytes, process-level samples and reproduction. These measurements used the [identified Linux amd64 binaries](release-evidence.md) on 2026-12-15.

| Test | Ubuntu desktop | Isolated KVM, two vCPUs and 1 GiB | Interpretation |
|---|---:|---:|---|
| First PTY text | 42.40 ms | 38.99 ms | Below 500 ms in these runs. Cold disk startup remains unmeasured. |
| Page change p95 | 24.62 ms | 23.91 ms | Below 100 ms for 40 changes on a 100×28 PTY. |
| Idle CPU and RSS | 0.2%, 15.77 MB | 0.4%, 16.91 MB | Within the 1% and 40 MB targets over ten seconds. |
| Managed daemon plus worker RSS | 43.33 MB | 37.47 MB | Below 100 MB at the 35 s and 30 s samples respectively. Peak and shared-page accounting differ. |
| Managed HTTPS versus matched relay | 13.31% higher | 0.97% higher | Twelve local samples per path. The large host variation warrants a repeat on idle hardware. |

Another sample at the start of the newer loopback soak measured 154.14 MB/s for the relay and 145.24 MB/s for the managed path, 5.77% lower. The direction of the difference varies with load.

The host run completed 100 four-profile batches with authenticated probes. A separate stress process completed 100 VLESS cycles. Each 25-cycle observation matched the warm-up count of seven open descriptors and two goroutines. The proxy controller no longer derives a new Argon2id vault key during every restore authorization check. Unlock still uses Argon2id.

The [two continuous tests](network-recovery.md#long-duration-checks) have separate start times, workloads and stop conditions. Neither has a completed 24-hour result in this record. The 512 MB guest, profile-count UI scaling, tunnel RSS, sustained saturation and long-term growth remain open.

## TUN renewal samples

These samples use the same worker and recovery executable as a26788b. Commit dbd6a05 adds the unprivileged Go supervisor and test entry. The coordinator verifies two HTTPS families and challenges the guard ten seconds apart. The worker must keep its PID and report positive upload and download counters. The workload includes independent traffic through the new connection.

| Environment | Policy | Seconds | Supervisor test RSS / CPU | Helper RSS / CPU | Worker RSS / CPU |
|---|---|---:|---:|---:|---:|
| Ubuntu namespace | Full VLESS | 10.12 | 15,720,448 / 0.099% | 10,637,312 / 1.087% | 23,429,120 / 0.198% |
| Ubuntu namespace | Split VMess | 10.13 | 15,970,304 / 0.198% | 10,465,280 / 1.580% | 23,777,280 / 0.198% |
| KVM | Full VLESS | 10.08 | 12,034,048 / 0.099% | 9,428,992 / 0.793% | 21,766,144 / 0.000% |
| KVM | Split VMess | 10.08 | 12,242,944 / 0.000% | 9,490,432 / 0.596% | 22,204,416 / 0.000% |

RSS is the last VmRSS observation in bytes. CPU is percentage of one core from user and system ticks including waited-for children. Helper figures include network read-back commands. Zero means no observed ticks. The supervisor runs in a test executable. The measurements exclude the external coordinator, SSH client, origin and peer and cannot establish installed tunnel cost, sustained transfer performance or long-term growth. Reproduce with the [renewal trials](network-recovery.md#supervised-worker-restart).
