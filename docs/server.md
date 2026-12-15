# Operating over SSH

Use the unprivileged proxy on VPS systems. Keep a foreground terminal open, use a multiplexer you control or start the [user daemon](installation.md#user-installation) with an authorized service manager. A second terminal can use `tunvexa status --json`, `tunvexa exec -- COMMAND` and `tunvexa disconnect` with the same workspace path. A stop request acknowledges cancellation. Wait for the foreground process to exit before restarting.

HTTP CONNECT and SOCKS5 listen on IPv4 loopback by default and optionally on ::1. The upstream may see the target hostname. Use socks5h in clients that support proxy DNS resolution. Ordinary socks5 clients may resolve locally. Proxy mode offers no whole-host coverage. Other local users may reach unauthenticated loopback ports.

| Client | Process-scoped use |
|---|---|
| curl | Use `tunvexa exec -- curl https://your-authorized-host/` or an explicit proxy setting. Keep TLS verification enabled. |
| Git | HTTP(S) transports can use the environment. SSH remotes need their own policy. |
| npm and Composer | Run each tool as a child. Client-specific configuration can override environment settings. |
| APT | For an authorized update with the default HTTP port, use `sudo apt-get -o Acquire::http::Proxy="http://127.0.0.1:10809/" -o Acquire::https::Proxy="http://127.0.0.1:10809/" update`. sudo may drop environment settings. Verify the listener and trust the local account before use. |
| Docker | A client environment does not necessarily affect daemon pulls or containers. Daemon changes require separate administrative review. |

The launcher overrides upper- and lowercase HTTP_PROXY, HTTPS_PROXY, ALL_PROXY and NO_PROXY for just the child. NO_PROXY covers localhost, 127.0.0.1 and ::1. Other variables are inherited. `proxy env` prints assignments for configured ports. It does not check connectivity or edit shell files. Do not run the UI as root, change global package manager files or disable certificate checks.

Host tunnel activation is unavailable. Use `routing show` and `connect ID --mode tunnel --dry-run` for read-only planning. See [the SSH safety tests](network-recovery.md) for the current boundaries. A missing TUN device must be addressed by the authorized administrator or provider. Never change remote default routes without verified management reachability and a recovery console.
