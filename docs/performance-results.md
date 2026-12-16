# Performance results for 2c5038d

See the [size and timing tables](size-report.md) for exact bytes, process-level samples and reproduction. These measurements used the [identified Linux amd64 binaries](release-evidence.md) on 2026-12-16.

| Test | Ubuntu desktop | Isolated KVM, two vCPUs and 1 GiB | Interpretation |
|---|---:|---:|---|
| First PTY text | 43.29 ms | 40.56 ms | Below 500 ms in these runs. Cold disk startup remains unmeasured. |
| Page change p95 | 24.18 ms | 24.03 ms | Below 100 ms for 40 changes on a 100×28 PTY. |
| Idle CPU and RSS | 0.1%, 15.35 MB | 0.3%, 16.88 MB | Within the 1% and 40 MB targets over ten seconds. |
| Managed daemon plus worker RSS | 42.85 MB | 37.79 MB | Below 100 MB at the 35 s and 30 s samples respectively. Peak and shared-page accounting differ. |
| Managed HTTPS versus matched relay | 1.43% higher | 4.67% lower | Twelve local samples per path. The large host variation warrants a repeat on idle hardware. |

Another sample at the start of the newer loopback soak measured 197.16 MB/s for the relay and 188.37 MB/s for the managed path, 4.46% lower. Several lab jobs ran concurrently. These measurements do not establish sustained speed or a performance improvement.

The host run completed 100 four-profile batches with authenticated probes. A separate stress process completed 100 VLESS cycles. Each 25-cycle observation matched the warm-up count of seven open descriptors and two goroutines. The proxy controller no longer derives a new Argon2id vault key during every restore authorization check. Unlock still uses Argon2id.

The [two continuous tests](network-recovery.md#long-duration-checks) have independent clocks, workloads and stop conditions. Neither has a completed 24-hour result in this record. Peak tunnel RSS, sustained saturation and long-term growth remain open.

## Encrypted profile lists

Run `python3 scripts/profile-metrics.py "$HOME/.cache/tunvexa-dev/tunvexa"` on Linux. The [test](../scripts/profile-metrics.py) imports distinct loopback records over stdin into a private encrypted vault. A new process unlocks it on a 100×28 PTY. No connection is requested. The test waits for the profile count, idles ten seconds, then opens the list, searches for the final record and clears the search twenty times. Each measurement waits for body text, including the untyped part of the target label. Terminal restoration is required.

| Profiles | Import ms | Startup through unlock ms | List p95 ms | Filter p95 ms | Reset p95 ms | Idle RSS bytes | Peak RSS bytes |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 100 | 74.16 | 71.21 | 35.80 | 34.10 | 52.80 | 14,594,048 | 80,498,688 |
| 10,000 | 132.95 | 95.56 | 34.93 | 33.93 | 52.21 | 18,010,112 | 122,048,512 |

With the earlier e3ef4ae binary, ten-second idle RSS reached 82,128,896 and 124,174,336 bytes respectively. The UI now releases unused heap pages when a vault command completes. Key derivation still uses 64 MiB, three passes and four lanes. The change reduces retained memory. Peak memory during unlock and decoding remains significant and exceeded 100 MB with the large list. Returning pages to the OS does not guarantee erasure of all secret copies.

## Guest memory limits

Both two-vCPU KVM guests completed the [network suite](network-recovery.md#guest-sleep-restart-and-cross-account-checks), including two deep sleeps, a reboot with an active lease, SSH revalidation, resolver checks, automatic proxy recovery and verified payloads. These are isolated Ubuntu-based RAM filesystems without a production distribution's background services. The kernel reports available memory for the whole guest, including cache estimates. The values below come from /proc/meminfo at the three checkpoints.

| Configured MiB | Initial MemTotal KiB | Initial MemAvailable KiB | After workload KiB | After reboot and recovery KiB | Verified again after carrier restoration |
|---:|---:|---:|---:|---:|---:|
| 512 | 463,516 | 234,824 | 213,660 | 239,664 | 1.27 s |
| 1,024 | 978,852 | 666,480 | 608,536 | 628,308 | 1.29 s |

The 512 MiB guest recorded a 39.27 ms first frame, 23.99 ms page-change p95, 16,621,568 idle bytes and 0.4% of one CPU. Managed connection took 305.16 ms. Daemon and worker RSS at 30 seconds totaled 37,457,920 bytes. Median local throughput was 373.31 MB/s with Tunvexa and 372.68 MB/s with the matched relay. The 1,024 MiB measurements are in the [size report](size-report.md).

## TUN renewal samples

These samples use the same worker and recovery executable as 2c5038d. Commit dbd6a05 introduced the unprivileged Go supervisor and test entry. The coordinator verifies two HTTPS families and challenges the guard ten seconds apart. The worker must keep its PID and report positive upload and download counters. The workload includes independent traffic through the new connection.

| Environment | Policy | Seconds | Supervisor test RSS / CPU | Helper RSS / CPU | Worker RSS / CPU |
|---|---|---:|---:|---:|---:|
| Ubuntu namespace | Full VLESS | 10.10 | 16,130,048 / 0.000% | 10,260,480 / 0.990% | 23,248,896 / 0.099% |
| Ubuntu namespace | Split VMess | 10.10 | 16,420,864 / 0.000% | 10,338,304 / 1.387% | 24,145,920 / 0.099% |
| KVM | Full VLESS | 10.09 | 12,414,976 / 0.000% | 9,744,384 / 0.496% | 21,618,688 / 0.099% |
| KVM | Split VMess | 10.09 | 12,230,656 / 0.099% | 9,883,648 / 0.397% | 22,323,200 / 0.000% |

RSS is the last VmRSS observation in bytes. CPU is percentage of one core from user and system ticks including waited-for children. Helper figures include network read-back commands. Zero means no observed ticks. The supervisor runs in a test executable. The measurements exclude the external coordinator, SSH client, origin and peer and cannot establish installed tunnel cost, sustained transfer performance or long-term growth. Reproduce with the [renewal trials](network-recovery.md#supervised-worker-restart).

## Installed tunnel processes

Three separate runs of the [systemd VM](network-recovery.md#daemon-controlled-tunnel) used the 2c5038d executables. After a worker restart and real transfers, the guest measured each PID over 11.00 seconds. Each run required a newer verification timestamp, a stable worker PID and a Connected session. Values are ranges across the three trials. The guest had two vCPUs and 1,536 MiB of RAM.

| TLS session | Process | RSS in bytes | CPU, percent of one core |
|---|---|---:|---:|
| VLESS full | Manually started daemon | 14,909,440–15,015,936 | 0.000–0.091 |
| VLESS full | Network helper | 8,695,808–8,929,280 | 0.545–2.182 |
| VLESS full | Worker | 23,658,496–23,781,376 | 0.000–0.091 |
| VMess split | User unit daemon | 13,336,576–13,361,152 | 0.000–0.091 |
| VMess split | Network helper | 8,785,920–8,929,280 | 0.364–0.636 |
| VMess split | Worker | 24,010,752–24,272,896 | 0.000 |

The test reads VmRSS at the end and uses the change in process and waited-for child CPU ticks divided by CLK_TCK and elapsed boot time. It includes a lease renewal. Each process has its own address space and some pages may be shared. These short observations cannot predict a full day under load.

## Rotation build under constrained memory

The controller, worker and helper in both network guests matched the [76b5df7 build](release-evidence.md#https-subscription-rotation) byte for byte. Run `make network-vm` with the pinned kernel and one private output directory per TVX_GUEST_MIB value. Both guests completed two deep sleeps, a reboot with an active lease, verified SSH continuity and fresh logins, and restoration. Available memory describes the whole VM at each checkpoint. CPU is per process as a percentage of one vCPU. The 30-second connection sample followed the transfer tests.

| Network trial | 512 MiB | 1,024 MiB |
|---|---:|---:|
| Cold / exercised / restored available KiB | 238,728 / 219,576 / 226,440 | 656,444 / 621,352 / 635,000 |
| First frame / page-change p95, ms | 39.76 / 24.43 | 39.33 / 23.99 |
| Idle dashboard RSS bytes / CPU | 17,043,456 / 0.4% | 17,174,528 / 0.2% |
| Managed connect including unlock and polling, ms | 305.79 | 296.53 |
| Daemon / worker RSS bytes | 14,000,128 / 23,531,520 | 14,036,992 / 23,191,552 |
| Daemon / worker CPU | 0.033% / 0.033% | 0.033% / 0.033% |
| Daemon / worker file descriptors | 11 / 9 | 11 / 9 |
| Matched relay / managed local HTTPS, median MB/s | 350.65 / 356.70 | 358.82 / 352.33 |
| Carrier outage / recovery, seconds | 33.13 / 1.30 | 33.25 / 1.17 |

These figures describe traffic inside a lab. The direction of the throughput difference varied between trials.

### Installed service trials

Use `TVX_GUEST_MIB=512 make systemd-vm LAB_KERNEL="$kernel"` and repeat with 1024. The default remains 1536. The systemd guest is separate from the network guest above. It boots a private initramfs twice with a persistent test home and measures available KiB before provisioning, after recovery and after the user service restarts on a new boot. Each run also samples daemon, helper and worker RSS during 11 seconds of managed traffic. A sum of RSS counts shared pages more than once.

| systemd trial | 512 MiB | 1,024 MiB |
|---|---:|---:|
| Cold / exercised / restarted available KiB | 290,164 / 277,920 / 264,892 | 786,772 / 772,788 / 785,392 |
| Full VLESS daemon / helper / worker RSS bytes | 14,229,504 / 8,478,720 / 23,764,992 | 15,187,968 / 8,839,168 / 23,642,112 |
| Full VLESS daemon / helper / worker CPU | 0.000% / 0.455% / 0.091% | 0.000% / 0.364% / 0.091% |
| Split VMess daemon / helper / worker RSS bytes | 13,295,616 / 8,867,840 / 24,231,936 | 13,377,536 / 8,765,440 / 24,076,288 |
| Split VMess daemon / helper / worker CPU | 0.000% / 0.636% / 0.091% | 0.000% / 0.545% / 0.000% |

The first 1,024 MiB run with an uncompressed initramfs failed on reboot. Kernel 7.0.0-48-generic reported a memory deadlock during BTF initialization before userspace. Its memory dump simultaneously reported 204,288 free CMA pages and zero pages reserved for CMA. The cause remains unresolved. The launcher now compresses the image at both restricted memory sizes and rejects kernel panic, OOM or missing memory checkpoints. The figures above come from successful complete runs with compressed images. This change only affects the KVM lab.
