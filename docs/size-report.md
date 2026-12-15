# Development size and performance, 2026-12-15

All sizes are decimal bytes for a26788b. The local build used Go 1.27.5, CGO disabled, trimpath, buildvcs disabled and stripped binaries. The worker uses with_quic and with_utls. Only the Linux amd64 worker is enabled by the runtime pin. See [build identities and reproduction](release-evidence.md).

| Target | Controller | Worker | Executables combined | Decimal MB |
|---|---:|---:|---:|---:|
| Linux amd64 | 11,227,296 | 24,039,584 | 35,266,880 | 35.267 |
| Linux arm64 | 10,354,848 | 22,151,328 | 32,506,176 | 32.506 |
| Windows amd64 | 11,372,032 | 23,575,040 | 34,947,072 | 34.947 |
| Windows arm64 | 10,291,712 | 21,112,320 | 31,404,032 | 31.404 |
| macOS amd64 | 11,244,672 | 22,950,992 | 34,195,664 | 34.196 |
| macOS arm64 | 10,369,938 | 21,300,514 | 31,670,452 | 31.670 |

Every measured compressed base is below the 30 MB goal. All six executable pairs exceed that goal. The measured packages and current required files each fit within 50 MB. New mandatory components including helpers and drivers require a fresh size gate. [ADR 4](architecture.md) records the separate worker decision after a full upstream command and controller exceeded 50 MB. There is no UPX packing or mandatory runtime download for the Linux amd64 proxy.

## Internal archives and installers

The [machine-readable manifest](package-sizes.json) lists the exact filenames, hashes and AppImage runtime sizes. Payload means the logical bytes of the extracted regular files. Installer database, filesystem overhead and peak staging space depend on the target. For AppImage, the runtime is part of the outer file. See [packaging tests](packaging.md).

| Package | amd64 compressed | amd64 payload | arm64 compressed | arm64 payload |
|---|---:|---:|---:|---:|
| Linux .tar.gz | 13,727,787 | 35,485,035 | 12,317,958 | 32,724,331 |
| Linux .deb | 13,978,596 | 35,485,279 | 12,597,698 | 32,724,575 |
| Linux .rpm | 14,354,138 | 35,485,279 | 12,916,466 | 32,724,575 |
| Linux .apk | 14,493,375 | 35,485,733 | 13,027,320 | 32,725,029 |
| Linux .pkg.tar.zst | 13,835,824 | 35,485,279 | 12,411,059 | 32,724,575 |
| Linux .AppImage | 13,597,176 | 35,501,668 | 12,188,168 | 32,740,964 |
| Windows .zip | 13,661,129 | 35,156,177 | 12,002,371 | 31,613,137 |
| Windows .msi | 14,339,584 | 35,156,177 | 12,636,160 | 31,613,137 |
| macOS .tar.gz | 13,249,945 | 34,402,151 | 12,179,792 | 31,876,939 |

The Linux amd64 portable archive plus extracted files totaled 49,212,822 logical bytes. Allocated space for the archive and extracted payload was 49,242,112 bytes using st_blocks during direct extraction. This excludes directory metadata, cache, build tools and unrelated activity. The separate Linux amd64 user installer wrote 35,267,164 logical bytes for both executables, marker and inactive unit. Full system installs on native targets, including signed macOS packages, remain unmeasured.

| Separate Linux amd64 component | Bytes | Scope |
|---|---:|---|
| Recovery helper | 3,870,880 | Standalone isolated Linux build, excluded from all user packages |
| Controller, worker and recovery helper | 39,137,760 | Executables only, excludes native tools and libraries |
| Optional Xray archive | 12,213,324 | Includes notices, SBOM, build files and module lock |
| Extracted Xray archive | 32,547,497 | All regular files |
| Xray executable | 32,333,984 | Separate custom build |
| Controller, base worker and Xray | 67,600,864 | Executables only |
| wg | 97,648 | External tool, excludes libraries and kernel |
| OpenVPN | 998,240 | External tool, excludes libraries |
| OpenConnect | 71,984 | External tool, excludes libraries |
| Patched lab peer | 40,849,568 | Test infrastructure only |

The complete installation with every optional engine, driver and library is unmeasured. No single all-engine bundle is offered.

## Observed performance

The [PTY measurement](../scripts/terminal_metrics.py) records time to the first TUNVEXA text, idle RSS and CPU over ten seconds, and the 95th percentile of 40 alternating key-to-body-label transitions on a 100×28 PTY. The VM runs the first controller process after boot on an in-memory root. This omits storage cold-cache delay.

| Measurement | Ubuntu amd64 workstation | KVM, 2 vCPUs and 1 GiB |
|---|---:|---:|
| First frame | 42.40 ms | 38.99 ms |
| Page switch p95 | 24.62 ms | 23.91 ms |
| Idle RSS | 15,769,600 B | 16,908,288 B |
| Idle CPU, one core | 0.2% | 0.4% |
| Active foreground controller / worker RSS after 32 KiB | 16,556,032 / 23,359,488 B | 13,373,440 / 21,209,088 B |
| Managed connect including unlock and status polling | 278.60 ms | 303.53 ms |
| Managed daemon / worker RSS at 35 s / 30 s | 17,354,752 / 25,972,736 B | 13,967,360 / 23,506,944 B |
| Managed daemon / worker CPU, one core | 0.029% / 0.114% | 0.000% / 0.033% |
| Managed daemon / worker file descriptors | 12 / 11 | 11 / 9 |
| Single HTTP upstream | 136.57 MB/s | 443.07 MB/s |
| Standalone upstream core plus HTTP upstream | 132.12 MB/s | 383.77 MB/s |
| Tunvexa plus HTTP upstream | 149.70 MB/s | 387.48 MB/s |
| Difference from matched standalone path | 13.31% higher | 0.97% higher |

Both paths ran with the same worker build. These samples do not establish a consistent speed difference. See the [measurement scope](performance-results.md).

Run `make measure` and `TVX_BATCH_ROUNDS=100 TVX_SAMPLE_SECONDS=35 python3 -u scripts/cli-test.py "$HOME/.cache/tunvexa-dev/tunvexa"` after `make integration`. The [benchmark](../scripts/cli-test.py) rotates three paths, takes twelve samples per path, and verifies eight 1 MiB HTTPS downloads per sample. The matched paths both have two loopback relays. Earlier one-hop comparisons include the extra relay and cannot isolate controller overhead. The 35-second host and 30-second guest CPU and RSS window follows the throughput workload and downloads a payload about every ten seconds. These are local samples with scheduler noise. A zero CPU reading means no measured process ticks in that interval. Peak Argon2id memory, internet throughput, sustained saturation, physical display delay and cold-disk startup need separate measurements.

The [stress test](../internal/engine/stress_linux_test.go) completed 100 VLESS cycles after warm-up. It observed 7 descriptors and 2 goroutines at warm-up and after each 25 runs in the test process. Two independent 24-hour runs were started, covering a loopback proxy and VLESS with repeated network link changes. No final memory growth or long-duration success is recorded here.
