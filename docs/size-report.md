# Development size and performance, 2026-12-15

All sizes are decimal bytes for c68d979. The local build used Go 1.27.5, CGO disabled, trimpath, buildvcs disabled and stripped binaries. The worker uses with_quic and with_utls. Only the Linux amd64 worker is enabled by the runtime pin. See [build identities and reproduction](release-evidence.md).

| Target | Controller | Worker | Executables combined | Decimal MB |
|---|---:|---:|---:|---:|
| Linux amd64 | 11,309,216 | 24,039,584 | 35,348,800 | 35.349 |
| Linux arm64 | 10,354,848 | 22,151,328 | 32,506,176 | 32.506 |
| Windows amd64 | 11,381,760 | 23,575,040 | 34,956,800 | 34.957 |
| Windows arm64 | 10,299,904 | 21,112,320 | 31,412,224 | 31.412 |
| macOS amd64 | 11,252,944 | 22,950,992 | 34,203,936 | 34.204 |
| macOS arm64 | 10,386,530 | 21,300,514 | 31,687,044 | 31.687 |

Every measured compressed base is below the 30 MB goal. All six executable pairs exceed that goal. The measured packages and current required files each fit within 50 MB. New mandatory components including helpers and drivers require a fresh size gate. [ADR 4](architecture.md) records the separate worker decision after a full upstream command and controller exceeded 50 MB. There is no UPX packing or mandatory runtime download for the Linux amd64 proxy.

## Internal archives and installers

The [machine-readable manifest](package-sizes.json) lists the exact filenames, hashes and AppImage runtime sizes. Payload means the logical bytes of the extracted regular files. Installer database, filesystem overhead and peak staging space depend on the target. For AppImage, the runtime is part of the outer file. See [packaging tests](packaging.md).

| Package | amd64 compressed | amd64 payload | arm64 compressed | arm64 payload |
|---|---:|---:|---:|---:|
| Linux .tar.gz | 13,762,632 | 35,567,347 | 12,331,027 | 32,724,723 |
| Linux .deb | 14,013,374 | 35,567,591 | 12,612,446 | 32,724,967 |
| Linux .rpm | 14,385,511 | 35,567,591 | 12,933,705 | 32,724,967 |
| Linux .apk | 14,525,518 | 35,568,045 | 13,043,672 | 32,725,421 |
| Linux .pkg.tar.zst | 13,914,193 | 35,567,591 | 12,425,920 | 32,724,967 |
| Linux .AppImage | 13,613,560 | 35,583,980 | 12,200,456 | 32,741,356 |
| Windows .zip | 13,663,517 | 35,166,297 | 12,005,553 | 31,621,721 |
| Windows .msi | 14,331,904 | 35,166,297 | 12,627,968 | 31,621,721 |
| macOS .tar.gz | 13,250,723 | 34,410,815 | 12,180,545 | 31,893,923 |

The Linux amd64 portable archive plus extracted files totaled 49,329,979 logical bytes. Allocated space for the archive and extracted payload was 49,360,896 bytes using st_blocks during direct extraction. This excludes directory metadata, cache, build tools and unrelated activity. The separate Linux amd64 user installer wrote 35,349,084 logical bytes for both executables, marker and inactive unit. Full system installs on native targets, including signed macOS packages, remain unmeasured.

| Separate Linux amd64 component | Bytes | Scope |
|---|---:|---|
| Recovery helper | 3,883,168 | Standalone isolated Linux build, excluded from all user packages |
| Controller, worker and recovery helper | 39,231,968 | Executables only, excludes native tools and libraries |
| Optional Xray archive | 12,213,324 | Includes notices, SBOM, build files and module lock |
| Extracted Xray archive | 32,547,497 | All regular files |
| Xray executable | 32,333,984 | Separate custom build |
| Controller, base worker and Xray | 67,682,784 | Executables only |
| wg | 97,648 | External tool, excludes libraries and kernel |
| OpenVPN | 998,240 | External tool, excludes libraries |
| OpenConnect | 71,984 | External tool, excludes libraries |
| Patched lab peer | 40,849,568 | Test infrastructure only |

The complete installation with every optional engine, driver and library is unmeasured. No single all-engine bundle is offered.

## Observed performance

The [PTY measurement](../scripts/terminal_metrics.py) records time to the first TUNVEXA text, idle RSS and CPU over ten seconds, and the 95th percentile of 40 alternating key-to-body-label transitions on a 100×28 PTY. The VM runs the first controller process after boot on an in-memory root. This omits storage cold-cache delay.

| Measurement | Ubuntu amd64 workstation | KVM, 2 vCPUs and 1 GiB |
|---|---:|---:|
| First frame | 42.79 ms | 37.71 ms |
| Page switch p95 | 23.65 ms | 24.08 ms |
| Idle RSS | 16,044,032 B | 16,924,672 B |
| Idle CPU, one core | 0.1% | 0.1% |
| Active foreground controller / worker RSS after 32 KiB | 16,805,888 / 23,248,896 B | 13,529,088 / 21,430,272 B |
| Managed connect including unlock and status polling | 279.75 ms | 306.78 ms |
| Managed daemon / worker RSS at 35 s / 30 s | 16,965,632 / 25,579,520 B | 13,918,208 / 23,531,520 B |
| Managed daemon / worker CPU, one core | 0.029% / 0.114% | 0.067% / 0.067% |
| Managed daemon / worker file descriptors | 12 / 11 | 11 / 9 |
| Single HTTP upstream | 148.39 MB/s | 451.33 MB/s |
| Standalone upstream core plus HTTP upstream | 142.65 MB/s | 390.96 MB/s |
| Tunvexa plus HTTP upstream | 173.63 MB/s | 386.41 MB/s |
| Difference from matched standalone path | 21.72% higher | 1.16% lower |

Both paths ran with the same worker build. These samples do not establish a consistent speed difference. See the [measurement scope](performance-results.md).

Run `make measure` and `TVX_BATCH_ROUNDS=100 TVX_SAMPLE_SECONDS=35 python3 -u scripts/cli-test.py "$HOME/.cache/tunvexa-dev/tunvexa"` after `make integration`. The [benchmark](../scripts/cli-test.py) rotates three paths, takes twelve samples per path, and verifies eight 1 MiB HTTPS downloads per sample. The matched paths both have two loopback relays. Earlier one-hop comparisons include the extra relay and cannot isolate controller overhead. The 35-second host and 30-second guest CPU and RSS window follows the throughput workload and downloads a payload about every ten seconds. These are local samples with scheduler noise. A zero CPU reading means no measured process ticks in that interval. Peak Argon2id memory, internet throughput, sustained saturation, physical display delay and cold-disk startup need separate measurements.

The [stress test](../internal/engine/stress_linux_test.go) completed 100 VLESS cycles after warm-up. It observed 7 descriptors and 2 goroutines at warm-up and after each 25 runs in the test process. Two independent 24-hour runs were started, covering a loopback proxy and VLESS with repeated network link changes. No final memory growth or long-duration success is recorded here.
