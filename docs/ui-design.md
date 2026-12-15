# Keyboard guide

The [dashboard capture](dashboard.png) shows an empty, locked 110×30 terminal workspace. The supplied concept in assets informed the palette and layout. The controller displays only operations implemented in this development build.

| Where | Keys | Action |
|---|---|---|
| Dashboard | Enter or c | Open Profiles and select a connection |
| Pages | Tab, Shift+Tab, left, right, 1–9 | Switch pages |
| Workspace | u | Unlock the vault or clear the current unlock and cached lists |
| Workspace | i | Read a private local file |
| Workspace | t | Cycle Midnight, Light and Terminal Native for this run |
| Lists | j, k, up, down | Move the selection, paging as needed |
| Profiles | Enter or c | Start the selected profile after an HTTPS probe is specified |
| Profiles | v | Open the listeners briefly for a two-path HTTPS test |
| Profiles | a, n, y | Add a masked URI, rename or clone to an independent local record |
| Profiles | f, *, s | Toggle a favorite, show only favorites or cycle the sort order |
| Profiles in daemon mode | m | Review a [service-approved tunnel](tui-design.md#review-a-tunnel) for an eligible profile while disconnected |
| Profiles | /, b, g | Search metadata, toggle a tag or replace the local profile's group |
| Subscriptions | a, p | Add using direct HTTPS or an existing verified local proxy |
| Subscriptions | v, r | Preview changes or commit a refresh using the saved route |
| Profiles or Subscriptions | x | Review the removal summary and type DELETE to confirm |
| Foreground connection | c | Stop the session launched from this dashboard |
| Diagnostics | d | Exit Bubble Tea, enter the go-tui wizard, then return after terminal restoration |
| All pages | Ctrl+P | Filter page names and actions, then press Enter to choose the first match |
| Routing & DNS | 6, r | Read local preflight and blockers, then recheck |
| Engine Manager | 7, r | Verify installed binary pins and repeat verification |
| Settings | 8, t, a, r | Select theme, toggle ASCII and reduce graph motion |
| Settings | m, p | Enable mouse navigation or set one mixed port or two separate ports |
| Managed settings | b | Opt into retrying the same profile for the next managed connection |
| Logs | 9, x | Review recent state transitions and error codes, or clear them |
| Linux amd64 wizard | i, y | Review and confirm the user proxy installation |
| Wizard | Enter, Tab, Esc | Advance or confirm, change page or return |
| Text fields | Enter, Esc | Submit a field or cancel input |
| Dashboard and lists | ?, Esc, q | Help, back or quit |

A session launched here owns its foreground task. Stop it before changing settings. Quitting stops that task. A separate terminal running a proxy in the same workspace continues when this dashboard exits. Use the CLI for subscription checks while a dashboard connection is active.

The layout switches to a side menu at 100×28. Smaller terminals use tabs down to 60×16. A smaller window shows a size warning. Use `--theme light` or `--theme native` to select an initial palette, `--ascii` for simple borders, and `--no-color` or NO_COLOR to suppress dashboard colors. Terminal Native uses terminal defaults for text and background. The wizard uses its own terminal renderer. A dumb terminal receives command help.

To regenerate the capture, use `python3 scripts/capture-dashboard.py "$HOME/.cache/tunvexa-dev/tunvexa" docs/dashboard.png` after building. The optional documentation script uses a separate tmux socket, a fresh data directory, Pillow and DejaVu Sans Mono. It rasterizes the pane's actual text and RGB colors. It reads no saved user profiles. The [ASCII golden file](../internal/ui/testdata/dashboard.txt) is checked separately.

Mouse handling starts disabled. Enable it on Settings for sidebar clicks on wide layouts and wheel selection in lists. Preferences last for this dashboard. History holds up to 64 observed events in memory. Engine verification runs asynchronously and covers the configured local paths. A verified VPN binary does not enable host tunneling. The file importer selects the strict native parser for .conf, .ovpn and .anyconnect files. Use the CLI for explicit formats and offline engine installation.
