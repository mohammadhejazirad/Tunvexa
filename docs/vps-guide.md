# VPS guide

On a server without a desktop, import from a file or from standard input. Clipboard tools and OSC 52 are optional and are not required.

```sh
tunvexa import --file /home/user/vpn-links.txt
tunvexa connect --daemon --profile "$id" --mode proxy --probe "$probe"
tunvexa proxy env --shell bash
tunvexa exec -- curl --silent --output /dev/null https://example.com
```

Proxy mode does not change the host route, resolver, or package-manager configuration. `exec` sets proxy variables for that child only. `apt`, `dnf`, `apk`, Docker, and systemd services do not inherit those variables unless the operator configures them. Tunvexa does not edit apt, Docker, Git, or shell startup files.

Leave the daemon connected by exiting the TUI with Enter on the exit panel, or by never starting the worker inside the TUI. `status` from a new SSH session reads the same workspace socket. `disconnect` is the explicit stop.

Tunnel mode on a remote host still uses the dry-run preflight and the SSH-safe lab path described in `docs/server.md` and `docs/network-recovery.md`. Do not point a full tunnel at a host whose management path has not been checked.

The package-manager and Docker cases listed in the product brief were not re-executed in this change.
