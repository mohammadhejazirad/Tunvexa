# Background service

`tunvexa` is the TUI and CLI. `tunvexa daemon run` is the foreground process a user service supervises. The daemon does not receive the vault passphrase. The client unlocks the vault and sends one checked outbound over the private socket.

```sh
tunvexa daemon run
tunvexa connect --daemon --profile "$id" --probe "$probe"
tunvexa status --json
tunvexa disconnect
```

Closing the TUI with `q` while a daemon session is connected opens a choice. Enter leaves the daemon running. `2` disconnects and then exits. Esc cancels. A session started inside the TUI without `--daemon` is a foreground worker. That worker stops when its process stops. The screen says to install the background service if the connection must outlive the terminal. Ctrl+C still cancels the current foreground operation.

`disconnect` writes an intent file, `intent`, in the workspace. The value `stop` means the user disconnected. The next TUI launch will not restore that session. A later explicit connect writes `allow`. Restore also requires `settings set --name auto-connect --value on` or `restore-last`, a `--probe` value, and an unlocked vault. The daemon itself does not select a profile after a reboot. Start it, then connect again, or open the TUI with those settings.

Earlier lab evidence for the daemon across an SSH logout is in `docs/release-evidence.md`. That scenario was not repeated for this change.
