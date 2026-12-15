# Performance results for 7225ba6

See the [size and timing tables](size-report.md) for exact bytes, process-level samples and reproduction. These measurements used the [identified Linux amd64 binaries](release-evidence.md) on 2026-12-15.

| Test | Ubuntu desktop | Isolated KVM, two vCPUs and 1 GiB | Interpretation |
|---|---:|---:|---|
| First PTY text | 44.88 ms | 40.12 ms | Below 500 ms in these runs. Cold disk startup remains unmeasured. |
| Page change p95 | 23.95 ms | 23.97 ms | Below 100 ms for 40 changes on a 100×28 PTY. |
| Idle CPU and RSS | 0.2%, 15.72 MB | 0.1%, 16.76 MB | Within the 1% and 40 MB targets over ten seconds. |
| Managed daemon plus worker RSS | 42.91 MB | 37.27 MB | Below 100 MB at the 35 s and 30 s samples respectively. Peak and shared-page accounting differ. |
| Managed HTTPS versus matched relay | 0.55% lower | 1.02% higher | Twelve local samples per path. No WAN inference. |

The host run completed 100 four-profile batches with authenticated probes. A separate stress process completed 100 VLESS cycles. Each 25-cycle observation matched the warm-up count of seven open descriptors and two goroutines. The proxy controller no longer derives a new Argon2id vault key during every restore authorization check. Unlock still uses Argon2id.

The [two continuous tests](network-recovery.md#long-duration-checks) have separate start times, workloads and stop conditions. Neither has a completed 24-hour result in this record. The 512 MB guest, profile-count UI scaling, tunnel RSS, sustained saturation and long-term growth remain open.
