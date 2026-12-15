# TUI design

Bubble Tea owns the dashboard. go-tui owns the doctor and install wizard, and it runs only after Bubble Tea restores the terminal. The two are not active together.

The menu is Dashboard, Profiles, Subscriptions, Diagnostics, Help, Routing & DNS, Engine Manager, Settings, Logs, and Import. Keys 1–9 open the first nine. Tab reaches Import. Ctrl+P opens the command list, including Import from Clipboard and Delete all profiles.

Colors follow the existing Midnight, Light, and Terminal Native themes. `--ascii` and `--no-color` stay available. Status text is printed as well as colored. The wide layout is a sidebar plus a panel. Below 100×28 the menu collapses to three tabs. Below 60×16 the screen asks for a larger terminal or `tunvexa --help`.

Import explains clipboard, manual paste, TXT, OpenVPN, WireGuard, AnyConnect, and v2rayN JSON. It does not invent QR decoding. The dashboard shows the saved public-IP summary only after a check. Until then a connected session says the address is not tested.

`q` on a daemon connection asks whether to keep it. The golden ASCII dashboard used by `go test ./internal/ui/ -run TestLayouts` is `internal/ui/testdata/dashboard.txt`. The checked-in PNG under `docs/dashboard.png` is from an earlier capture and does not show the Import row.

## Review a tunnel

This operation requires the separately provisioned [Linux service](network-recovery.md#daemon-controlled-tunnel) in the isolated guest. Start the dashboard with `--daemon`, unlock the vault and select an eligible profile under **Profiles** with the daemon disconnected. Press **m** to request a read-only review. A missing service, stale record or mismatched policy cannot activate a lease.

Check the interface, SSH port, routes, peer exception, DNS, firewall, health checks, deadline and retry policy. Move between pages with **Down** and **Up**. **Esc** cancels. **y** is accepted only on the last page. Keep the original SSH connection active and open a fresh login from the same management address while verifying. Check for Connected before using the tunnel. Leaving the dashboard does not renew the SSH connection for you.
