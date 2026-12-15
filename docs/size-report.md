# Development size and performance, 2026-12-16

All sizes are decimal bytes for 2c5038d. The local build used Go 1.27.5, CGO disabled, trimpath, buildvcs disabled and stripped binaries. The worker uses with_quic and with_utls. Only the Linux amd64 worker is enabled by the runtime pin. See [build identities and reproduction](release-evidence.md).

| Target | Controller | Worker | Executables combined | Decimal MB |
|---|---:|---:|---:|---:|
| Linux amd64 | 11,333,792 | 24,039,584 | 35,373,376 | 35.373 |
| Linux arm64 | 10,354,848 | 22,151,328 | 32,506,176 | 32.506 |
| Windows amd64 | 11,399,168 | 23,575,040 | 34,974,208 | 34.974 |
| Windows arm64 | 10,314,752 | 21,112,320 | 31,427,072 | 31.427 |
| macOS amd64 | 11,269,600 | 22,950,992 | 34,220,592 | 34.221 |
| macOS arm64 | 10,403,314 | 21,300,514 | 31,703,828 | 31.704 |

Every measured compressed base is below the 30 MB goal. All six executable pairs exceed that goal. The measured packages and current required files each fit within 50 MB. New mandatory components including helpers and drivers require a fresh size gate. [ADR 4](architecture.md) records the separate worker decision after a full upstream command and controller exceeded 50 MB. There is no UPX packing or mandatory runtime download for the Linux amd64 proxy.

## Internal archives and installers

The [machine-readable manifest](package-sizes.json) lists the exact filenames, hashes and AppImage runtime sizes. Payload means the logical bytes of the extracted regular files. Installer database, filesystem overhead and peak staging space depend on the target. For AppImage, the runtime is part of the outer file. See [packaging tests](packaging.md).

| Package | amd64 compressed | amd64 payload | arm64 compressed | arm64 payload |
|---|---:|---:|---:|---:|
| Linux .tar.gz | 13,769,255 | 35,592,405 | 12,339,947 | 32,725,205 |
| Linux .deb | 14,020,942 | 35,592,649 | 12,622,026 | 32,725,449 |
| Linux .rpm | 14,416,659 | 35,592,649 | 12,941,404 | 32,725,449 |
| Linux .apk | 14,531,821 | 35,593,103 | 13,049,695 | 32,725,903 |
| Linux .pkg.tar.zst | 13,911,300 | 35,592,649 | 12,448,926 | 32,725,449 |
| Linux .AppImage | 13,621,752 | 35,609,038 | 12,208,648 | 32,741,838 |
| Windows .zip | 13,671,409 | 35,184,187 | 12,011,157 | 31,637,051 |
| Windows .msi | 14,367,744 | 35,184,187 | 12,660,736 | 31,637,051 |
| macOS .tar.gz | 13,257,728 | 34,427,953 | 12,188,468 | 31,911,189 |

The Linux amd64 portable archive plus extracted files totaled 49,361,660 logical bytes. Allocated space for the archive and extracted payload was 49,389,568 bytes using st_blocks during direct extraction. This excludes directory metadata, cache, build tools and unrelated activity. The separate Linux amd64 user installer wrote 35,373,660 logical bytes for both executables, marker and inactive unit. Full system installs on native targets, including signed macOS packages, remain unmeasured.

| Separate Linux amd64 component | Bytes | Scope |
|---|---:|---|
| Recovery helper | 3,891,360 | Standalone isolated Linux build, excluded from all user packages |
| Controller, worker and recovery helper | 39,264,736 | Executables only, excludes native tools and libraries |
| Optional Xray archive | 12,213,324 | Includes notices, SBOM, build files and module lock |
| Extracted Xray archive | 32,547,497 | All regular files |
| Xray executable | 32,333,984 | Separate custom build |
| Controller, base worker and Xray | 67,707,360 | Executables only |
| wg | 97,648 | External tool, excludes libraries and kernel |
| OpenVPN | 998,240 | External tool, excludes libraries |
| OpenConnect | 71,984 | External tool, excludes libraries |
| Patched lab peer | 40,849,568 | Test infrastructure only |

The complete installation with every optional engine, driver and library is unmeasured. No single all-engine bundle is offered.

## Observed performance

The [PTY measurement](../scripts/terminal_metrics.py) records time to the first TUNVEXA text, idle RSS and CPU over ten seconds, and the 95th percentile of 40 alternating key-to-body-label transitions on a 100×28 PTY. The VM runs the first controller process after boot on an in-memory root. This omits storage cold-cache delay.

| Measurement | Ubuntu amd64 workstation | KVM, 2 vCPUs and 1 GiB |
|---|---:|---:|
| First frame | 43.29 ms | 40.56 ms |
| Page switch p95 | 24.18 ms | 24.03 ms |
| Idle RSS | 15,347,712 B | 16,879,616 B |
| Idle CPU, one core | 0.1% | 0.3% |
| Active foreground controller / worker RSS after 32 KiB | 16,531,456 / 23,699,456 B | 15,777,792 / 21,336,064 B |
| Managed connect including unlock and status polling | 277.34 ms | 306.96 ms |
| Managed daemon / worker RSS at 35 s / 30 s | 17,084,416 / 25,767,936 B | 14,061,568 / 23,728,128 B |
| Managed daemon / worker CPU, one core | 0.000% / 0.057% | 0.000% / 0.033% |
| Managed daemon / worker file descriptors | 12 / 11 | 11 / 9 |
| Single HTTP upstream | 258.65 MB/s | 382.44 MB/s |
| Standalone upstream core plus HTTP upstream | 245.09 MB/s | 335.68 MB/s |
| Tunvexa plus HTTP upstream | 248.61 MB/s | 320.02 MB/s |
| Difference from matched standalone path | 1.43% higher | 4.67% lower |

Both paths ran with the same worker build. These samples do not establish a consistent speed difference. See the [measurement scope](performance-results.md).

Run `make measure` and `TVX_BATCH_ROUNDS=100 TVX_SAMPLE_SECONDS=35 python3 -u scripts/cli-test.py "$HOME/.cache/tunvexa-dev/tunvexa"` after `make integration`. The [benchmark](../scripts/cli-test.py) rotates three paths, takes twelve samples per path, and verifies eight 1 MiB HTTPS downloads per sample. The matched paths both have two loopback relays. Earlier one-hop comparisons include the extra relay and cannot isolate controller overhead. The 35-second host and 30-second guest CPU and RSS window follows the throughput workload and downloads a payload about every ten seconds. These are local samples with scheduler noise. A zero CPU reading means no measured process ticks in that interval. See also [unlocked vault measurements](performance-results.md#encrypted-profile-lists). Internet throughput, sustained saturation, physical display delay and cold-disk startup need separate measurements.

The [stress test](../internal/engine/stress_linux_test.go) completed 100 VLESS cycles after warm-up. It observed 7 descriptors and 2 goroutines at warm-up and after each 25 runs in the test process. Two independent 24-hour runs were started, covering a loopback proxy and VLESS with repeated network link changes. No final memory growth or long-duration success is recorded here.
