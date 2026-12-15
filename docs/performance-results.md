# Performance results for c68d979

See the [size and timing tables](size-report.md) for exact bytes, process-level samples and reproduction. These measurements used the [identified Linux amd64 binaries](release-evidence.md) on 2026-12-15.

| Test | Ubuntu desktop | Isolated KVM, two vCPUs and 1 GiB | Interpretation |
|---|---:|---:|---|
| First PTY text | 42.79 ms | 37.71 ms | Below 500 ms in these runs. Cold disk startup remains unmeasured. |
| Page change p95 | 23.65 ms | 24.08 ms | Below 100 ms for 40 changes on a 100×28 PTY. |
| Idle CPU and RSS | 0.1%, 16.04 MB | 0.1%, 16.92 MB | Within the 1% and 40 MB targets over ten seconds. |
| Managed daemon plus worker RSS | 42.55 MB | 37.45 MB | Below 100 MB at the 35 s and 30 s samples respectively. Peak and shared-page accounting differ. |
| Managed HTTPS versus matched relay | 21.72% higher | 1.16% lower | Twelve local samples per path. The large host variation warrants a repeat on idle hardware. |

Another sample at the start of the newer loopback soak measured 136.05 MB/s for the relay and 143.72 MB/s for the managed path, 5.64% higher. The direction of the difference varies with load.

The host run completed 100 four-profile batches with authenticated probes. A separate stress process completed 100 VLESS cycles. Each 25-cycle observation matched the warm-up count of seven open descriptors and two goroutines. The proxy controller no longer derives a new Argon2id vault key during every restore authorization check. Unlock still uses Argon2id.

The [two continuous tests](network-recovery.md#long-duration-checks) have independent clocks, workloads and stop conditions. Neither has a completed 24-hour result in this record. The 512 MB guest, profile-count UI scaling, tunnel RSS, sustained saturation and long-term growth remain open.

## TUN renewal samples

These samples use the same worker and recovery executable as c68d979. Commit dbd6a05 introduced the unprivileged Go supervisor and test entry. The coordinator verifies two HTTPS families and challenges the guard ten seconds apart. The worker must keep its PID and report positive upload and download counters. The workload includes independent traffic through the new connection.

| Environment | Policy | Seconds | Supervisor test RSS / CPU | Helper RSS / CPU | Worker RSS / CPU |
|---|---|---:|---:|---:|---:|
| Ubuntu namespace | Full VLESS | 10.13 | 18,030,592 / 0.099% | 10,559,488 / 1.678% | 23,232,512 / 0.099% |
| Ubuntu namespace | Split VMess | 10.14 | 18,206,720 / 0.099% | 10,186,752 / 1.578% | 24,195,072 / 0.197% |
| KVM | Full VLESS | 10.09 | 12,369,920 / 0.099% | 9,596,928 / 0.694% | 21,618,688 / 0.000% |
| KVM | Split VMess | 10.08 | 12,312,576 / 0.099% | 9,695,232 / 0.595% | 22,708,224 / 0.000% |

RSS is the last VmRSS observation in bytes. CPU is percentage of one core from user and system ticks including waited-for children. Helper figures include network read-back commands. Zero means no observed ticks. The supervisor runs in a test executable. The measurements exclude the external coordinator, SSH client, origin and peer and cannot establish installed tunnel cost, sustained transfer performance or long-term growth. Reproduce with the [renewal trials](network-recovery.md#supervised-worker-restart).

## Installed tunnel processes

Three separate runs of the [systemd VM](network-recovery.md#daemon-controlled-tunnel) on e1cdcc1 used the same c68d979 executables. After a worker restart and real transfers, the guest measured each PID over 11.00 to 11.01 seconds. Each run required a newer verification timestamp, a stable worker PID and a Connected session. Values are ranges across the three trials. The guest had two vCPUs and 1,536 MiB of RAM.

| TLS session | Process | RSS in bytes | CPU, percent of one core |
|---|---|---:|---:|
| VLESS full | Manually started daemon | 15,011,840–15,069,184 | 0.000–0.091 |
| VLESS full | Network helper | 8,425,472–8,499,200 | 0.727 |
| VLESS full | Worker | 23,449,600–23,773,184 | 0.000–0.182 |
| VMess split | User unit daemon | 13,340,672–13,414,400 | 0.000–0.091 |
| VMess split | Network helper | 8,429,568–8,491,008 | 0.545–0.727 |
| VMess split | Worker | 24,158,208–24,297,472 | 0.000–0.091 |

The test reads VmRSS at the end and uses the change in process and waited-for child CPU ticks divided by CLK_TCK and elapsed boot time. It includes a lease renewal. Each process has its own address space and some pages may be shared. These short observations cannot predict a full day under load.
