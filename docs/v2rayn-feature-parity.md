# v2rayN feature parity

Reviewed on 15 December 2026. The stable baseline is [v2rayN 7.25.6](https://github.com/2dust/v2rayN/releases/tag/7.25.6), published 2026-10-11, commit `1883178`. Pre-release 8.0.5 (`c564ea0`, 2026-12-13) was not used as the baseline. Its Web UI is not a 7.25.6 feature. This is a behavior comparison from the 7.25.6 release notes, wiki subscription description, and public `Global.cs` / `EConfigType` names. It is not a copy of the C# interface and not a line-by-line audit of every file.

Tunvexa status below is the behavior in this tree after the import, vault, and dashboard changes. "Partial" means a real command or screen exists and a named part does not.

| v2rayN capability | Tunvexa | Status | OS notes | Implementation | Test | Gap |
|---|---|---|---|---|---|---|
| Server list with remarks, protocol, address, port, latency | Profiles page and `profiles list` | Partial | Same data on Linux, Windows, macOS. Wide columns are a TUI toggle (`o`) | Encrypted vault plus public metadata | `go test ./internal/app/ -run TestWorkspaceRoundTrip` | Country and speed columns have no measurement source, so they are not shown as real values |
| Add / edit / rename / clone / delete one profile | `profiles add`, `edit`, `rename`, `clone`, `delete` and the Profiles keys | Implemented | Edit of a subscription profile is refused; clone first | Existing vault transaction | Existing app and CLI tests |  |
| Delete selected / delete all | Space, Ctrl+A, Delete, and `profiles delete-all --yes --file` | Implemented | Delete-all writes a redacted backup before removal | `DeleteIDs`, `DeleteProfiles` | App test covers delete-all. Multi-select is covered by the UI layout test only | Active profile must be disconnected before deletion |
| Groups, favorites, search, sort | `profiles group`, `favorite`, `list --search --sort` | Partial | Subscription refresh keeps a manual rename | Vault fields | `TestReconciliation`, latency sort in `TestWorkspaceRoundTrip` | Sort keys are label, protocol, updated, latency |
| Subscriptions: add, rename via a new name, refresh, remove | `subs` and `subscriptions` | Partial | Fetch route is explicit: `--direct` or `--via-proxy` | Existing fetcher. Disabled sources refuse refresh | Existing subscription tests plus enable/disable code | No custom User-Agent. Auto-refresh runs only while `subs watch` is running, not inside the idle daemon |
| Keep profiles when deleting a subscription | `subs remove ID --yes --keep-profiles` or type `KEEP` | Implemented | Profiles become local copies and keep their IDs | `ReleaseSubscription` | Not a separate automated case |  |
| Quota and expiry | Shown when `subscription-userinfo` parses | Implemented | Absence is not displayed as zero | Existing parser | Existing fetch test |  |
| Clipboard import | `import --clipboard` and Import page `v` | Partial | Linux: `wl-paste`, `xclip`, `xsel`. Windows: PowerShell. macOS: `pbpaste`. SSH: `--stdin` or `--file` | `internal/clipboard` | Tool absence returns a typed error. No live desktop clipboard was attached in this run | OSC 52 is not used |
| Paste and TXT import with preview counts | `import --file` / `--stdin`, Profiles `i` | Implemented | Invalid lines do not reject valid ones. Subscription URLs are counted and not fetched | `internal/ingest` | `go test ./internal/ingest/` |  |
| QR image import |  | Not implemented |  |  | NOT RUN | No image decoder is bundled |
| Share-link copy | `profiles copy-share ID --yes` | Partial | Requires a clipboard tool. The link is not printed | Round-trip through the existing URI parser | Not run against a live clipboard | Native OpenVPN, WireGuard, and AnyConnect use encrypted export instead |
| Copy server address | `profiles copy-address ID` | Implemented | Prints `host:port` when no clipboard tool exists | Public endpoint only | `TestWorkspaceRoundTrip` |  |
| v2rayN `guiNConfig.json` migration | `migrate --file` | Partial | Read-only. `.db` is refused | `internal/migrate` for tested JSON fields | `go test ./internal/migrate/` | SQLite `guiNDB.db`, custom core files, policy groups, chains, MASQUE, and Naive are skipped |
| Protocol forms | Masked URI entry plus native file import | Partial | One URI field, not a per-protocol wizard | Existing parsers | Profile parser tests | Dedicated Basic/Advanced forms for every protocol are not in this increment |
| OpenVPN / WireGuard / AnyConnect | File import and native adapters | Partial | Live adapters are Linux lab paths already recorded in release evidence | Existing packages | NOT RE-RUN in this change |  |
| TCP/TLS probe | `profiles test ID --probe` | Implemented | Uses both local listeners and stops them | Existing engine test | Result is now stored on the profile when the command is used | ICMP ping, download speed, and a separate DNS probe are not separate commands |
| Batch test | `profiles batch --group` | Implemented | Does not replace the active profile | Existing batch runner | Prior lab evidence. Not re-run here |  |
| System proxy on/off/restore |  | Not implemented | GNOME, KDE, Windows, and macOS backends are not called |  | NOT RUN | Proxy mode still means local listeners only |
| TUN / kill switch / split tunnel | `connect --mode tunnel --dry-run` and `routing show` | Partial | Live tunnel remains blocked in the user command until the validated service path is selected | Existing Linux lab, unchanged by this increment | Prior evidence in `docs/release-evidence.md`. Not re-run here |  |
| Routing and DNS screens | Read-only preflight | Partial | No editable rule lists | `network.Preview` | UI inspection test |  |
| Core inventory | Engine Manager and `engines` | Partial | Xray is an offline verified import | Existing inventory | UI test checks an unverified core is not marked trusted |  |
| Traffic counters | Dashboard when the session reports them | Partial | Shown only while that session is connected | Existing engine counters | UI meter test | Totals are not a long-term accounting ledger |
| Logs | In-memory session events and `logs` where the engine writes them | Partial | Secrets are not copied into the UI event line | Existing redaction | UI history test |  |
| Backup / restore | `config backup`, `config restore`, aliases `backup` and `restore` | Implemented | Redacted export omits credentials. Encrypted backup needs `--yes` | Existing vault | Existing backup test and delete-all backup |  |
| Settings | `settings show` and `settings set` | Partial | Theme, columns, auto-connect, and restore-last | Vault `workspace` object | App test | Auto-connect runs only when the TUI is opened with a passphrase, `--probe`, the preference, and intent `allow` |
| Hotkeys | Dashboard keys, Ctrl+P palette | Partial | Context stays out of text fields | Bubble Tea | `TestKeys`, `TestNavigationInspection` | Not a global OS hotkey while the TUI is closed |
| Exit while connected | `q` on a daemon session | Implemented | Default is leave the daemon up. Foreground sessions cannot survive the process | Exit panel | Layout test does not drive a live daemon |  |
| Public IP and country | `ip`, `ip --refresh`, dashboard `g` | Partial | Request goes through the connected loopback SOCKS port only | ipify JSON and `https://api.myip.com/` | `go test ./internal/ipdetect/` | `ip.me` and the Chabokan page were not used. No live egress check was run |
| Startup auto-connect | Preference plus `intent` file | Partial | A deliberate `disconnect` writes `stop` and blocks the next restore | `storage.WriteIntent` | `go test ./internal/storage/ -run TestIntent` | The daemon does not unlock the vault, so it cannot choose a profile by itself |

MASQUE, added in v2rayN 7.25.6, is unsupported. Tunvexa reports that instead of downgrading the profile.
