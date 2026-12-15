# Development size report, 2026-12-15

Decimal bytes. Go 1.27.5, CGO disabled, trimpath, buildvcs disabled and stripped binaries. `make cross` builds both programs for six targets. The worker uses with_quic and with_utls. Only the Linux amd64 worker is enabled by the runtime pin.

| Target | Controller | Worker | Executables combined | Decimal MB |
|---|---:|---:|---:|---:|
| Linux amd64 | 10,506,400 | 22,626,464 | 33,132,864 | 33.133 |
| Linux arm64 | 9,633,952 | 20,840,608 | 30,474,560 | 30.475 |
| Windows amd64 | 10,730,496 | 22,168,576 | 32,899,072 | 32.899 |
| Windows arm64 | 9,705,984 | 19,984,384 | 29,690,368 | 29.690 |
| macOS amd64 | 10,599,664 | 22,129,824 | 32,729,488 | 32.729 |
| macOS arm64 | 9,781,794 | 20,530,594 | 30,312,388 | 30.312 |

The initial standalone engine spike measured 45,314,208 bytes including gVisor and WireGuard and 40,652,960 bytes with the two proxy tags. The first complete controller and updated standalone command totaled 51,036,480 bytes. That combination failed the hard limit. [ADR 4](architecture.md) describes the smaller isolated library host. No UPX or remote runtime download is involved.

## Linux amd64 internal archive

`make measure` builds and verifies the worker, generates notices and inventory, archives the two executables with those documents, the license status, GPL text and README, extracts the archive into a new temporary directory and runs verification and the dashboard there.

| Item | Bytes | Decimal MB |
|---|---:|---:|
| Internal tar.gz | 12,961,197 | 12.961 |
| Extracted files | 33,343,692 | 33.344 |
| Archive plus extracted files | 46,304,889 | 46.305 |
| Allocated payload at extraction completion | 46,329,856 | 46.330 |
| Separate upstream test server, lab only | 40,845,472 | 40.845 |

The third line sums logical file sizes. The fourth uses st_blocks for the archive and extracted payload files, which are written directly without staging copies. It excludes directory metadata, cache and unrelated filesystem activity. The archive is an unsigned development measurement and excludes unimplemented services, drivers, installers and optional engines. Final base, peak unpack and full optional installation sizes are NOT RUN for all platforms. The measured extracted pair exceeds the 30 MB goal and stays below the 50 MB cap. Repeat the size gate with every mandatory dependency and signed package.

## Local performance samples

- `make measure` on a 100×28 local PTY observed 43.76 ms to the first TUNVEXA text, 14,659,584 bytes idle RSS and 0.2% of one CPU during ten seconds. The 95th percentile over 40 alternating dashboard and help keystrokes was 24.92 ms to the first distinct body label on the PTY stream.
- `make integration` sampled RSS after a 32,768-byte transfer through the CLI. The controller used 15,654,912 bytes and the worker used 21,946,368 bytes, totaling 37,601,280 bytes. RSS can include shared pages. This observation excludes the independent lab server, test client and peak vault unlock memory.
- A previous run measured 82,345,984 controller bytes and 22,421,504 worker bytes, above the 100 MB goal. Reclaiming the temporary Argon2id arena once before a long-lived proxy session reduced retained memory. Argon2id still requires 64 MiB per derivation. No KDF parameter was lowered.
- The [stress test](../internal/engine/stress_linux_test.go) covers 100 more sessions after warm-up. These observations concern a warm developer host. Cold startup on a 2-vCPU reference VM, active UI memory, sustained throughput, E2E input-to-display latency, long-run trend and comparative overhead are NOT RUN.
