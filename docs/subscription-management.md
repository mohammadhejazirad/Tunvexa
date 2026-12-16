# Subscription management

`subs` and `subscriptions` are the same commands. A subscription stores its URL only inside the vault. `subs list` shows the name, route, interval, next check, quota when the provider sent `subscription-userinfo`, and profile counts derived at read time.

```sh
tunvexa subs add --name Office --stdin --direct --interval 24h
tunvexa subs refresh "$id" --direct
tunvexa subs refresh "$id" --via-proxy
tunvexa subs disable "$id"
tunvexa subs enable "$id"
tunvexa subs remove "$id" --yes
tunvexa subs remove "$id" --yes --keep-profiles
tunvexa subs watch "$id" --direct
```

`--direct` and `--via-proxy` must be chosen explicitly. A failed refresh leaves the previous profiles in place. `--keep-profiles` removes the source and keeps each profile as a local copy with the same ID, label, and favorite flag. `KEEP` does the same from the subscription screen. `DELETE` removes the profiles as well.

Use [URL rotation](subscriptions.md#replace-a-url-or-token) to update an encrypted token or source URL without recreating matching profiles.

`disable` blocks refresh and `subs watch` for that source. Enabling it does not fetch by itself.

`subs watch` is a foreground schedule. Closing the TUI does not start a hidden refresh loop. Run `subs watch` under the same user if unattended refresh is required. The idle daemon does not unlock the vault and therefore does not refresh subscriptions.
