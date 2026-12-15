# Performance results

No new RSS, CPU, or 24-hour measurement was taken for this change. The previous controller and package figures remain in `docs/size-report.md` and `docs/release-evidence.md`. They describe the binaries identified there, not a claim that this unreleased tree has the same hashes.

What was run on this machine (Linux amd64, Go 1.27.5) after the import and vault work:

| Command | Result |
|---|---|
| `go test ./internal/ingest/ ./internal/ipdetect/ ./internal/migrate/ ./internal/app/ ./internal/ui/ ./internal/cli/ ./internal/profiles/ ./internal/storage/` | Pass |

Not run for this change: 512 MB and 1 GB host trials, 100 / 1,000 / 10,000 profile UI timing, `pprof`, proxy-mode RSS, tunnel-mode RSS, and the 24-hour soak. The soak already recorded in `docs/release-evidence.md` belongs to the earlier binaries and was still in progress when that file was written.
