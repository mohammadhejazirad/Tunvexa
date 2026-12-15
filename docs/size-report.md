# Development size and performance, 2026-12-15

All sizes are decimal bytes. The local build used Go 1.27.5, CGO disabled, trimpath, buildvcs disabled and stripped binaries. The worker uses with_quic and with_utls. Only the Linux amd64 worker is enabled by the runtime pin. See [build identities and reproduction](release-evidence.md).

| Target | Controller | Worker | Executables combined | Decimal MB |
|---|---:|---:|---:|---:|
| Linux amd64 | 11,210,912 | 24,039,584 | 35,250,496 | 35.250 |
| Linux arm64 | 10,223,776 | 22,151,328 | 32,375,104 | 32.375 |
| Windows amd64 | 11,371,008 | 23,575,040 | 34,946,048 | 34.946 |
| Windows arm64 | 10,290,176 | 21,112,320 | 31,402,496 | 31.402 |
| macOS amd64 | 11,244,656 | 22,950,992 | 34,195,648 | 34.196 |
| macOS arm64 | 10,369,922 | 21,300,514 | 31,670,436 | 31.670 |

Every measured compressed base is below the 30 MB goal. All six executable pairs exceed that goal. The measured packages and current required files each fit within 50 MB. New mandatory components including helpers and drivers require a fresh size gate. [ADR 4](architecture.md) records the separate worker decision after a full upstream command and controller exceeded 50 MB. There is no UPX packing or mandatory runtime download for the Linux amd64 proxy.

## Internal archives and installers

The [machine-readable manifest](package-sizes.json) lists the exact filenames, hashes and AppImage runtime sizes. Payload means the logical bytes of the extracted regular files. Installer database, filesystem overhead and peak staging space depend on the target. For AppImage, the runtime is part of the outer file. See [packaging tests](packaging.md).

| Package | amd64 compressed | amd64 payload | arm64 compressed | arm64 payload |
|---|---:|---:|---:|---:|
| Linux .tar.gz | 13,723,582 | 35,468,651 | 12,313,496 | 32,593,259 |
| Linux .deb | 13,976,854 | 35,468,895 | 12,591,540 | 32,593,503 |
| Linux .rpm | 14,346,894 | 35,468,895 | 12,925,692 | 32,593,503 |
| Linux .apk | 14,496,082 | 35,469,349 | 13,038,273 | 32,593,957 |
| Linux .pkg.tar.zst | 13,838,906 | 35,468,895 | 12,400,967 | 32,593,503 |
| Linux .AppImage | 13,580,792 | 35,485,284 | 12,184,072 | 32,609,892 |
| Windows .zip | 13,660,667 | 35,155,153 | 12,001,499 | 31,611,601 |
| Windows .msi | 14,342,144 | 35,155,153 | 12,648,448 | 31,611,601 |
| macOS .tar.gz | 13,249,915 | 34,402,135 | 12,179,023 | 31,876,923 |

The Linux amd64 portable archive plus extracted files totaled 49,192,233 logical bytes. Allocated space for the archive and extracted payload was 49,221,632 bytes using st_blocks during direct extraction. This excludes directory metadata, cache, build tools and unrelated activity. The separate Linux amd64 user installer wrote 35,250,780 logical bytes for both executables, marker and inactive unit. Full system installs on native targets, including signed macOS packages, remain unmeasured.

| Separate Linux amd64 component | Bytes | Scope |
|---|---:|---|
| Optional Xray archive | 12,213,324 | Includes notices, SBOM, build files and module lock |
| Extracted Xray archive | 32,547,497 | All regular files |
| Xray executable | 32,333,984 | Separate custom build |
| Controller, base worker and Xray | 67,584,480 | Executables only |
| wg | 97,648 | External tool, excludes libraries and kernel |
| OpenVPN | 998,240 | External tool, excludes libraries |
| OpenConnect | 71,984 | External tool, excludes libraries |
| Patched lab peer | 40,849,568 | Test infrastructure only |

The complete installation with every optional engine, driver and library is unmeasured. No single all-engine bundle is offered.

## Observed performance

The [PTY measurement](../scripts/terminal_metrics.py) records time to the first TUNVEXA text, idle RSS and CPU over ten seconds, and the 95th percentile of 40 alternating key-to-body-label transitions on a 100×28 PTY. The VM runs the first controller process after boot on an in-memory root. This omits storage cold-cache delay.

| Measurement | Ubuntu amd64 workstation | KVM, 2 vCPUs and 1 GiB |
|---|---:|---:|
| First frame | 44.88 ms | 40.12 ms |
| Page switch p95 | 23.95 ms | 23.97 ms |
| Idle RSS | 15,720,448 B | 16,764,928 B |
| Idle CPU, one core | 0.2% | 0.1% |
| Active foreground controller / worker RSS after 32 KiB | 16,699,392 / 23,138,304 B | 13,258,752 / 21,086,208 B |
| Managed connect including unlock and status polling | 274.42 ms | 307.60 ms |
| Managed daemon / worker RSS at 35 s / 30 s | 16,973,824 / 25,931,776 B | 13,807,616 / 23,465,984 B |
| Managed daemon / worker CPU, one core | 0.057% / 0.057% | 0.000% / 0.033% |
| Managed daemon / worker file descriptors | 12 / 11 | 11 / 9 |
| Single HTTP upstream | 164.92 MB/s | 443.32 MB/s |
| Standalone upstream core plus HTTP upstream | 148.90 MB/s | 384.23 MB/s |
| Tunvexa plus HTTP upstream | 148.09 MB/s | 388.14 MB/s |
| Difference from matched standalone path | 0.55% lower | 1.02% higher |

Both paths ran with the same worker build. These samples do not establish a consistent speed difference. See the [measurement scope](performance-results.md).

Run `make measure` and `TVX_BATCH_ROUNDS=100 TVX_SAMPLE_SECONDS=35 python3 -u scripts/cli-test.py "$HOME/.cache/tunvexa-dev/tunvexa"` after `make integration`. The [benchmark](../scripts/cli-test.py) rotates three paths, takes twelve samples per path, and verifies eight 1 MiB HTTPS downloads per sample. The matched paths both have two loopback relays. Earlier one-hop comparisons include the extra relay and cannot isolate controller overhead. The 35-second host and 30-second guest CPU and RSS window follows the throughput workload and downloads a payload about every ten seconds. These are local samples with scheduler noise. A zero CPU reading means no measured process ticks in that interval. Peak Argon2id memory, internet throughput, sustained saturation, physical display delay and cold-disk startup need separate measurements.

The [stress test](../internal/engine/stress_linux_test.go) completed 100 VLESS cycles after warm-up. It observed 7 descriptors and 2 goroutines at warm-up and after each 25 runs in the test process. Two independent 24-hour runs were started, covering a loopback proxy and VLESS with repeated network link changes. No final memory growth or long-duration success is recorded here.
