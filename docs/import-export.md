# Import and export

`import` accepts one of `--file`, `--stdin`, or `--clipboard`. It classifies the text before writing.

Accepted profile schemes are `vless`, `vmess`, `trojan`, `ss`, `socks`, `socks4`, `socks4a`, `socks5`, `hysteria2`, `hy2`, `tuic`, `anytls`, `http`, and `https` when the HTTPS URL contains user info. A bare `https://` URL is counted as a subscription and is not fetched. Lines that fail parsing are skipped. A `#` fragment on a URI is the profile label, not a comment. A line that begins with `#` is a comment. UTF-8, a leading BOM, CR LF, and LF are accepted. The hard input limit remains 5 MB and 10,000 records.

```sh
tunvexa import --file /home/user/vpn-links.txt --dry-run
tunvexa import --file /home/user/vpn-links.txt
tunvexa import --stdin
tunvexa import --clipboard
```

The default group for this command is `Imported Servers`. Native `.ovpn`, `.conf`, and `.anyconnect` files still use `profiles import --format`. JSON and YAML documents are parsed by the existing profile importers. Import does not change routes or open a connection.

```sh
tunvexa profiles export "$id" --file "$meta"
tunvexa profiles export "$id" --file "$vault" --encrypted --yes
tunvexa config backup --file "$meta"
tunvexa config backup --file "$vault" --encrypted --yes
tunvexa backup --file "$meta"
tunvexa restore --file "$vault" --yes
```

The default export and backup are redacted. `backup` and `restore` are aliases of `config backup` and `config restore`. Restore still requires an empty workspace.

The clipboard has a separate 1 MiB limit. On Linux Tunvexa uses fixed utilities under /usr/bin for Wayland or X11, with a three-second deadline. Clipboard failures return an error without printing the address or share link. Copying a secret requires `profiles copy-share ID --yes`. The generated URI must round-trip with identical outbound fields. Clipboard managers may retain copied credentials.

The Linux X11 regression check uses `sh scripts/clipboard-test.sh "$out/tunvexa" "$tools"`. Supply an absolute directory containing trusted Xvfb and xclip binaries outside /tmp. The test uses a private home, display, mount and network namespace. It does not read the desktop clipboard. Wayland, macOS and Windows clipboard tests remain open.
