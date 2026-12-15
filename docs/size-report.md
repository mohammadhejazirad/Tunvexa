# Development size and performance, 2026-12-15

All sizes are decimal bytes. The local build used Go 1.27.5, CGO disabled, trimpath, buildvcs disabled and stripped binaries. The worker uses with_quic and with_utls. Only the Linux amd64 worker is enabled by the runtime pin. See [build identities and reproduction](release-evidence.md).

| Target | Controller | Worker | Executables combined | Decimal MB |
|---|---:|---:|---:|---:|
| Linux amd64 | 11,022,496 | 24,039,584 | 35,062,080 | 35.062 |
| Linux arm64 | 10,092,704 | 22,151,328 | 32,244,032 | 32.244 |
| Windows amd64 | 11,234,304 | 23,575,040 | 34,809,344 | 34.809 |
| Windows arm64 | 10,167,808 | 21,112,320 | 31,280,128 | 31.280 |
| macOS amd64 | 11,107,760 | 22,950,992 | 34,058,752 | 34.059 |
| macOS arm64 | 10,236,066 | 21,300,514 | 31,536,580 | 31.537 |

Every measured compressed base is below the 30 MB goal. All six executable pairs exceed that goal. The measured packages and current required files each fit within 50 MB. New mandatory components including helpers and drivers require a fresh size gate. [ADR 4](architecture.md) records the separate worker decision after a full upstream command and controller exceeded 50 MB. There is no UPX packing or mandatory runtime download for the Linux amd64 proxy.

## Internal archives and installers

The [machine-readable manifest](package-sizes.json) lists the exact filenames, hashes and AppImage runtime sizes. Payload means the logical bytes of the extracted regular files. Installer database, filesystem overhead and peak staging space depend on the target. For AppImage, the runtime is part of the outer file. See [packaging tests](packaging.md).

| Package | amd64 compressed | amd64 payload | arm64 compressed | arm64 payload |
|---|---:|---:|---:|---:|
| Linux .tar.gz | 13,648,331 | 35,278,844 | 12,252,811 | 32,460,796 |
| Linux .deb | 13,895,768 | 35,279,088 | 12,533,864 | 32,461,040 |
| Linux .rpm | 14,273,066 | 35,279,088 | 12,845,954 | 32,461,040 |
| Linux .apk | 14,411,346 | 35,279,088 | 12,978,824 | 32,461,040 |
| Linux .pkg.tar.zst | 13,792,399 | 35,279,088 | 12,351,340 | 32,461,040 |
| Linux .AppImage | 13,515,256 | 35,295,477 | 12,126,728 | 32,477,429 |
| Windows .zip | 13,606,322 | 35,017,058 | 11,946,369 | 31,487,842 |
| Windows .msi | 14,294,016 | 35,017,058 | 12,572,160 | 31,487,842 |
| macOS .tar.gz | 13,192,832 | 34,263,848 | 12,126,189 | 31,741,676 |

The Linux amd64 portable archive plus extracted files totaled 48,927,175 logical bytes. Allocated space for the archive and extracted payload was 48,959,488 bytes using st_blocks during direct extraction. This excludes directory metadata, cache, build tools and unrelated activity. The separate Linux amd64 user installer wrote 35,062,364 logical bytes for both executables, marker and inactive unit. Full system installs on native targets, including signed macOS packages, remain unmeasured.

| Separate Linux amd64 component | Bytes | Scope |
|---|---:|---|
| Optional Xray archive | 12,213,324 | Includes notices, SBOM, build files and module lock |
| Extracted Xray archive | 32,547,497 | All regular files |
| Xray executable | 32,333,984 | Separate custom build |
| Controller, base worker and Xray | 67,396,064 | Executables only |
| wg | 97,648 | External tool, excludes libraries and kernel |
| OpenVPN | 998,240 | External tool, excludes libraries |
| OpenConnect | 71,984 | External tool, excludes libraries |
| Upstream lab command | 40,845,472 | Test infrastructure only |

The complete installation with every optional engine, driver and library is unmeasured. No single all-engine bundle is offered.

## Observed performance

The [PTY measurement](../scripts/terminal_metrics.py) records time to the first TUNVEXA text, idle RSS and CPU over ten seconds, and the 95th percentile of 40 alternating key-to-body-label transitions on a 100×28 PTY. The VM runs the first controller process after boot on an in-memory root. This omits storage cold-cache delay.

| Measurement | Ubuntu amd64 workstation | KVM, 2 vCPUs and 1 GiB |
|---|---:|---:|
| First frame | 44.00 ms | 38.67 ms |
| Page switch p95 | 24.15 ms | 23.87 ms |
| Idle RSS | 15,360,000 B | 16,498,688 B |
| Idle CPU, one core | 0.2% | 0.1% |
| Active foreground controller / worker RSS after 32 KiB | 16,564,224 / 23,531,520 B | 12,943,360 / 21,409,792 B |
| Managed connect including unlock and status polling | 265.27 ms | 302.97 ms |
| Managed daemon / worker RSS at 30 s | 16,584,704 / 25,452,544 B | 13,008,896 / 23,363,584 B |
| Managed daemon / worker CPU, one core | 0.067% / 0.067% | 0.067% / 0.033% |
| Managed daemon / worker file descriptors | 12 / 11 | 11 / 9 |
| Single HTTP upstream | 268.48 MB/s | 454.84 MB/s |
| Standalone upstream core plus HTTP upstream | 246.34 MB/s | 386.13 MB/s |
| Tunvexa plus HTTP upstream | 252.98 MB/s | 389.73 MB/s |
| Difference from matched standalone path | 2.70% higher | 0.93% higher |

The workstation comparison and KVM link-loss suite above used the same executable hashes. Differences varied across runs. A separate workstation run during other build activity measured 138.54 MB/s for the matched baseline and 134.92 MB/s for the managed route, 2.61% lower. Another guest run measured 377.93 and 375.33 MB/s, 0.69% lower. These observations establish no consistent speed advantage.

Run `make measure` and `TVX_SAMPLE_SECONDS=30 python3 -u scripts/cli-test.py "$HOME/.cache/tunvexa-dev/tunvexa"` after `make integration`. The [benchmark](../scripts/cli-test.py) rotates three paths, takes twelve samples per path, and verifies eight 1 MiB HTTPS downloads per sample. The matched paths both have two loopback relays. Earlier one-hop comparisons include the extra relay and cannot isolate controller overhead. The 30-second CPU and RSS window follows the throughput workload and downloads a payload about every ten seconds. These are local samples with scheduler noise. A zero CPU reading means no measured process ticks in that interval. Peak Argon2id memory, internet throughput, sustained saturation, physical display delay and cold-disk startup need separate measurements.

The [stress test](../internal/engine/stress_linux_test.go) completed 100 VLESS cycles after warm-up. It observed 7 descriptors and 2 goroutines at warm-up and after each 25 runs in the test process. Two independent 24-hour runs were started, covering a loopback proxy and VLESS with repeated network link changes. No final memory growth or long-duration success is recorded here.
