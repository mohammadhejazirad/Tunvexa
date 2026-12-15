# Profile management

Profiles live in the encrypted workspace vault. The public list contains the stable ID, label, protocol, transport, groups, tags, favorite flag, stale flag, and the last stored test status. The server address is available to the profile screen and to `profiles copy-address`. Passwords, UUIDs, and share URIs are not included in `profiles list`.

```sh
tunvexa profiles list --search edge --sort latency
tunvexa profiles add --file "$profile" --group Office
tunvexa profiles rename "$id" --name "Office edge"
tunvexa profiles clone "$id" --name "Office copy"
tunvexa profiles delete "$id" --yes
tunvexa profiles delete-all --yes --file "$redacted"
tunvexa profiles copy-address "$id"
tunvexa profiles copy-share "$id" --yes
```

`delete-all` writes the redacted backup first and removes profiles only after that file is created. Subscription records stay. Copying a share link requires `--yes` and a clipboard tool. If the tool is missing, the link is not printed.

In the Profiles screen, Space selects the current row, Ctrl+A selects the visible rows, and Delete asks for `DELETE` before removing the selection. A connected profile is refused until it is disconnected. `o` toggles the wider row, which adds transport, `host:port`, and latency when a test result exists. Country and throughput are omitted until a real measurement is stored.

Renaming a subscription profile stores an override. A later refresh keeps that label. The profile ID does not change.
