# Installation and removal

These instructions cover the Linux amd64 and arm64 internal development builds. Keep the checkout and Go module cache under trusted control. Use a private local filesystem with Unix permissions, /proc, Unix sockets and renameat2 support. The client must run as an ordinary account.

## Build and run without installation

Use Go 1.27.5, GNU Make and a POSIX shell. Obtain the locked modules and toolchain through Go's authenticated module mechanism. A previously populated trusted cache also supports offline builds with GOPROXY=off. No runtime download is required for the base proxy.

```sh
make build
bin="$HOME/.cache/tunvexa-dev/tunvexa"
"$bin" engines verify
"$bin" doctor --json
"$bin"
```

Keep tunvexa-core next to tunvexa. For a self-contained data directory pass `--portable --data-dir "$workspace"` on every invocation. Use an owned 0700 directory. Keep an encrypted backup and its passphrase separately. Read the [quick start](../README.md#first-connection) before connecting.

## User installation

Review the paths before confirming. The wizard provides the same operation on Linux amd64 and arm64 using **d**, **i**, then **y**. Esc cancels the review.

```sh
"$bin" install --user --dry-run
"$bin" install --user --yes
app="$HOME/.local/lib/tunvexa/tunvexa"
"$app" engines verify
"$app" daemon run
```

This stages the running controller, the verified worker and an ownership marker under ~/.local/lib/tunvexa. It also writes ~/.config/systemd/user/tunvexad.service. No system service, PATH, shell startup, driver, DNS, firewall or autostart change is made. The unit assumes a conventional home and default user unit search path. Existing symlinks, unknown payload files, a modified unit and shared write permissions can block setup. The current installer supports no privileged tunnel helper.

If a dry run reports an installation conflict, inspect the ownership and write bits on the home directory, ~/.local, ~/.local/lib, ~/.config, ~/.config/systemd and ~/.config/systemd/user. For example, an existing ~/.local/lib with mode 0775 permits group writes and is refused even if the group currently contains only one account. The installer never adjusts existing permissions. Use portable mode in an owned private directory if these shared permissions are intentional. Consult the administrator before changing any shared path.

The last command runs the service in the foreground. In a separate terminal, use `"$app" service status` and the [managed connection commands](cli.md#linux-user-daemon). To use systemd instead, first stop that foreground service. On an authorized machine with a running user manager, the following commands opt into automatic startup.

```sh
"$app" service enable --user --yes
"$app" service start --user --yes
"$app" service status --json
```

The installed CLI controls only tunvexad.service through the local systemd user manager. Enable and disable change the default.target link. Start and stop affect the running service. Restart interrupts active connections. Each operation reloads the user manager and checks the selected unit. The commands require default XDG configuration and data paths and the account's private runtime directory under /run/user. Unexpected unit overrides and foreign links block the operation. Check systemctl --user status tunvexad.service if a verification step fails.

This service starts idle. Its lifetime after the last SSH logout depends on the system administrator's user-manager policy. The [systemd guest](../scripts/systemd-vm.py) exercised activation, reboot, automatic restart and removal under an explicitly started user manager. The ordinary installer test starts the daemon directly. Neither experiment covers logind, lingering, PAM or session-specific distribution defaults.

## Alpine OpenRC user service

The [internal Alpine package](packaging.md#openrc-user-manager) supplies a separate OpenRC service for its packaged executable. An administrator must provide a working OpenRC user session and private XDG_RUNTIME_DIR. With OpenRC 0.64.3 and the verified package installed, run the following under your ordinary account.

```sh
rc-service --user tunvexad start
tunvexa service status --json
rc-service --user tunvexad status
```

Use `rc-update --user add tunvexad default` only if you want the service in the user's default runlevel. Before uninstalling, run `rc-service --user tunvexad stop` and, if enabled, `rc-update --user del tunvexad default`. The user service has a bounded restart policy. A restart returns the daemon to idle. The current APK is unsigned and reserved for isolated testing.

## Repair or uninstall

Disconnect sessions and close installed dashboards. If you use the systemd user service, run `"$app" service stop --user --yes` and `"$app" service disable --user --yes` before uninstalling. Stop any manually started daemon. To repair, use the original trusted portable build. Replacement exchanges the staged directory and installed directory atomically. It retains a verified optional Xray. Stop on unexpected files and investigate before retrying.

```sh
"$bin" repair --user --dry-run
"$bin" repair --user --yes
```

To remove the managed binaries, optional Xray, marker and unmodified user unit, run the commands below. Reload your systemd user manager afterwards if it loaded this unit.

```sh
"$bin" uninstall --user --dry-run
"$bin" uninstall --user --yes
```

The installer retains profiles, passphrase files, backups and shared parent directories. The build cache remains separate. Purge, crash recovery across the unit and directory writes, signed upgrades and version rollback remain open. The [package tests](packaging.md) use a separate isolated installation prefix.
