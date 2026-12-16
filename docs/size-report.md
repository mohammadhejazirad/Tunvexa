# Development size and performance, 2026-12-16

All sizes are decimal bytes for the internal 76b5df7 build in the tables below. The local build used Go 1.27.5, CGO disabled, trimpath, buildvcs disabled and stripped binaries. The worker uses with_quic and with_utls. Linux amd64 and arm64 workers have runtime pins. See [build identities and reproduction](release-evidence.md).

| Target | Controller | Worker | Executables combined | Decimal MB |
|---|---:|---:|---:|---:|
| Linux amd64 | 11,362,464 | 24,047,776 | 35,410,240 | 35.410 |
| Linux arm64 | 10,485,920 | 22,151,328 | 32,637,248 | 32.637 |
| Windows amd64 | 11,408,896 | 23,583,744 | 34,992,640 | 34.993 |
| Windows arm64 | 10,323,456 | 21,120,512 | 31,443,968 | 31.444 |
| macOS amd64 | 11,277,856 | 22,963,392 | 34,241,248 | 34.241 |
| macOS arm64 | 10,403,378 | 21,300,674 | 31,704,052 | 31.704 |

Every measured compressed base is below the 30 MB goal. All six executable pairs exceed that goal. The measured packages and current required files each fit within 50 MB. New mandatory components including helpers and drivers require a fresh size gate. [ADR 4](architecture.md) records the separate worker decision after a full upstream command and controller exceeded 50 MB. There is no UPX packing or mandatory runtime download for the Linux amd64 proxy.

## Internal archives and installers

The RPM entries use a fixed build host in a repack of the same binaries. Two local builds produced identical RPM bytes and omitted the developer hostname. The [machine-readable manifest](package-sizes.json) lists the exact filenames, hashes and AppImage runtime sizes. Payload means the logical bytes of the extracted regular files. Installer database, filesystem overhead and peak staging space depend on the target. For AppImage, the runtime is part of the outer file. See [packaging tests](packaging.md).

| Package | amd64 compressed | amd64 payload | arm64 compressed | arm64 payload |
|---|---:|---:|---:|---:|
| Linux .tar.gz | 13,786,020 | 35,629,867 | 12,385,173 | 32,856,875 |
| Linux .deb | 14,033,798 | 35,630,111 | 12,667,660 | 32,857,119 |
| Linux .rpm | 14,414,822 | 35,630,111 | 12,987,666 | 32,857,119 |
| Linux .apk | 14,563,487 | 35,630,565 | 13,097,012 | 32,857,573 |
| Linux .pkg.tar.zst | 13,887,297 | 35,630,111 | 12,471,119 | 32,857,119 |
| Linux .AppImage | 13,638,136 | 35,646,500 | 12,245,512 | 32,873,508 |
| Windows .zip | 13,680,301 | 35,203,217 | 12,015,782 | 31,654,545 |
| Windows .msi | 14,346,240 | 35,203,217 | 12,642,816 | 31,654,545 |
| macOS .tar.gz | 13,265,690 | 34,449,207 | 12,196,570 | 31,912,011 |

The Linux amd64 portable archive plus extracted files totaled 49,415,887 logical bytes. Allocated space for the archive and extracted payload was 49,442,816 bytes using st_blocks during direct extraction. This excludes directory metadata, cache, build tools and unrelated activity. The separate Linux amd64 user installer wrote 35,410,524 logical bytes for both executables, marker and inactive unit. Full system installs on native targets, including signed macOS packages, remain unmeasured.

| Separate Linux amd64 component | Bytes | Scope |
|---|---:|---|
| Recovery helper | 3,895,456 | Standalone isolated Linux build, excluded from all user packages |
| Controller, worker and recovery helper | 39,305,696 | Executables only, excludes native tools and libraries |
| Optional Xray archive | 12,213,324 | Includes notices, SBOM, build files and module lock |
| Extracted Xray archive | 32,547,497 | All regular files |
| Xray executable | 32,333,984 | Separate custom build |
| Controller, base worker and Xray | 67,744,224 | Executables only |
| wg | 97,648 | External tool, excludes libraries and kernel |
| OpenVPN | 998,240 | External tool, excludes libraries |
| OpenConnect | 71,984 | External tool, excludes libraries |
| Patched lab peer | 40,849,568 | Test infrastructure only |

The complete installation with every optional engine, driver and library is unmeasured. No single all-engine bundle is offered.

## Observed performance

The 76b5df7 workstation run measured 41.01 ms to the first frame, 24.18 ms p95 over 40 page changes, 16,293,888 idle RSS bytes and 0.1% idle CPU. A managed connection took 277.85 ms including unlock and status polling. The foreground transfer sample recorded 17,010,688 controller and 23,592,960 worker RSS bytes. These are short local measurements.

### Historical comparison from 2c5038d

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
