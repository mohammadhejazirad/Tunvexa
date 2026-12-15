# Troubleshooting

Start with `tunvexa doctor --json`, `tunvexa engines list --json` and `tunvexa status --json`. Use the same user and data directory on each invocation. Never attach credentials, subscription URLs, unredacted profiles or private network metadata to a public report.

| Symptom | Check and action |
|---|---|
| Dashboard does not open | Use a real TTY with a supported TERM and at least 60×16 cells. Use --ascii and --no-color over limited SSH terminals. Redirected streams select CLI help. |
| Private storage check fails | Use an owned 0700 directory on a trusted filesystem and 0600 regular files without symlinks or extra hard links. Check the actual mount permissions. Keep a backup before moving an existing vault. |
| Vault cannot be opened | Confirm the workspace, passphrase and version. Do not overwrite an unreadable vault. Restore a verified encrypted backup into an empty workspace. The passphrase cannot be recovered. |
| Unverified worker | Verify ownership and execute permission. Rebuild using the locked toolchain. Consult [engine management](engine-management.md) if a digest differs. |
| Listener unavailable | Inspect conflicting local services. Choose distinct ports above 1023 or an explicit mixed port. Use the same settings in the client. |
| Validating or Failed | A managed request is asynchronous. Check status and the failure code. Confirm the selected transport, credentials, clock, CA chain and a user-controlled HTTPS probe that returns 2xx to HEAD. Keep certificate verification enabled. |
| Daemon unavailable | Check that the selected user service is running in this workspace. After a crash start it again under the same UID and unlock from the client. The daemon starts disconnected. |
| Subscription refresh fails | Check the selected fetch route, destination policy, certificate, response limits and format. Retry with --dry-run. Rejected updates preserve the prior snapshot. |
| Tunnel service unavailable | Host activation is blocked. Use [SSH safety guidance](network-recovery.md) and ask the provider about lawful device availability. Never reset a host firewall or replace remote routes to work around a failed check. |
| User installation conflict | Stop installed sessions first. Review the unit, managed files, enabled state and parent permissions. Preserve any unknown files. Use the trusted portable build for repair. |

Use [the CLI reference](cli.md) for exit codes, [the security policy](../SECURITY.md) for responsible disclosure and [the acceptance register](test-plan.md) for known gaps.
