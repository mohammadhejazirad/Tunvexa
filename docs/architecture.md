# Decisions for the internal build

## ADR 1 — Process boundary

The unprivileged Go controller shares application operations between CLI and UI. Compile only reviewed fields into a fresh sing-box configuration. Pass it by standard input to a locally built, digest-pinned child. Never execute an imported configuration or publish unfiltered engine output. An encrypted record is accessible only after unlocking. Config flags and diagnostics are separate from credentials. Ports belong to the loopback proxy. An explicit probe through both listeners must succeed before reporting connectivity.

## ADR 2 — Terminal ownership

Bubble Tea returns to a dispatcher for navigation. Only after the program exits can go-tui take the terminal. Close the wizard before resuming the dashboard. No interactive event loop on redirected streams. The concept in assets is a layout and color reference. Connection metrics require actual observations.

## ADR 3 — Privilege and recovery boundary

Foreground mode does not modify routes, proxy settings, DNS, firewall or autostart. The [Linux daemon](network-recovery.md#daemon-controlled-tunnel) can establish a restricted service lease in the detached systemd guest. Keep tunnel execution blocked until the installed service authenticates peer credentials on owner-restricted Unix sockets or Windows pipe DACLs, negotiates protocol versions and authorizes typed operations. Permit no arbitrary commands. Require an exclusive lease, management route discovery, snapshot, durable ownership journal, independent watchdog, policy read-back, data and SSH verification and explicit confirmation. Roll back only owned changes if verification fails or confirmation times out after 60 seconds. Stop on concurrent changes. Test in disposable VMs with out-of-band access before enabling this path.

## ADR 4 — Reduce the primary footprint

The full command with the selected proxy build tags and the controller exceeded the 50 MB limit. A separate worker now links the pinned sing-box Go library. It registers HTTP, SOCKS, mixed and pre-opened TUN inbounds, nine outbound families and local DNS. No general upstream CLI, system proxy toggle, external control panel or user-defined command is exposed. The controller serializes typed listener options, optional authentication, an optional lab MTU and a typed outbound. The worker validates these fields again and constructs a fresh configuration. Credentials travel through stdin. Standard output carries two big-endian int64 byte counts per second. The first frame confirms that the listeners started. Two independent verified HTTPS requests must then succeed.

The worker still has a separate address space and build graph. Its public Go APIs are version-sensitive. Record the dependency graph and repeat every schema and lab case for each change. No compatibility guarantee extends to another version. The [reference peers](provenance.md#trojan-lab-peer) are built separately for tests. Neither peer is included in the base. See [license obligations](licenses.md), [measurements](size-report.md) and [the lab matrix](protocol-matrix.md).

## ADR 5 — Service ownership

The CLI and dashboard resolve one encrypted profile. In foreground mode the caller owns the worker and socket. Managed mode submits a canonical request to the same user's persistent daemon. A workspace lock covers start, retries, reconnect and shutdown. An installed session also holds a shared executable lock. The installer refuses exclusive replacement during use. The daemon receives a single endpoint and local credentials in memory, without the vault key. A restart returns to idle. There is no public management API.

## ADR 6 — Capability boundaries

A validated XHTTP endpoint selects a separate [Xray build](engine-management.md). The controller regenerates an allowlisted configuration and runs the engine's checker. Neither process readiness nor the absence of an error establishes connectivity. Both listeners must carry TLS probes. The dashboard omits unknown Xray byte counts. Native VPN records have distinct encrypted payloads. They are refused by the proxy use case. Linux network experiments use a separate lease, pre-opened TUN and peer checks described in [network recovery](network-recovery.md). Production host activation remains unavailable.
