# Performance budget

These are engineering targets, not measured guarantees.

| State | Target |
|---|---|
| Idle daemon without an engine | 20 MB RSS |
| TUI with no connection | 25 MB RSS |
| Light proxy mode, controller plus engine | 60 MB RSS |
| Light tunnel mode | 100 MB RSS |
| Idle daemon CPU | under 0.5% of one core |
| Idle TUI CPU | under 1% of one core |
| Startup | under 1 second |

The vault unlock uses Argon2id (3 passes, 64 MiB, 4 lanes) and is not part of the idle daemon. The daemon never derives that key. IP checks and subscription refresh run only when asked. The TUI polls session state once a second while it is open and does not keep a renderer after exit.

Subscription files are capped at 5 MB and 10,000 records. Profile tests and imports do not start every engine at process start.

If a target cannot be met, record the profiler output in `docs/performance-results.md` instead of lowering the target silently.
