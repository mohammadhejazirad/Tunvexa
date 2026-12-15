# Linux network recovery and SSH safety

## Scope

The CLI provides read-only `routing show` and `connect ID --mode tunnel --dry-run`. Their output omits remote, resolver and gateway addresses. An SSH environment with an invalid or absent live TCP tuple stops planning. A matching tuple alone cannot prove user identity or reconnectability. A host installation and authenticated privileged service are still required before enabling live CLI tunnel activation.

The network adapter currently runs in a disposable Linux integration environment. The test starts separate SSH, watchdog, worker, remote core and origin processes. Do not grant the dashboard network capabilities. No host routing command or global firewall reset is part of this procedure.

## Reproduction

Run `make network` as a regular user on Linux amd64 with unprivileged user, network and mount namespaces, TUN, iproute2, nftables, OpenSSH client, OpenSSL, util-linux and Python 3. The harness requires an initially empty network namespace and a different private mount namespace. It mounts a test resolver file inside that namespace. The two sides of a veth pair belong to separate namespaces. No Internet gateway is used in the test.

1. The supervisor checks a live SSH tuple, its return interface and gateway, the upstream path, reserved prefixes, existing rules, table ownership and DNS servers. The test additionally authenticates with an ephemeral key and a pinned SSH host key on port 43210.
2. Before changing networking the watchdog snapshots routes, policy rules, resolver bytes and nftables. A private journal contains sensitive network metadata. It is bound to the network namespace. The TUN is exclusive, nonpersistent and configured with MTU 1400 in the lab. Its descriptor passes over a private Unix socket. The worker has no effective capabilities.
3. Dedicated policy rules preserve replies to the exact management peer from the SSH service port and TCP to the selected upstream address and port. The main table remains intact. Table 50721 carries either both defaults or included prefixes plus resolver routes. Direct external DNS on 53 and 853 is blocked outside split prefixes. The adapter rejects local resolver stubs. It does not configure systemd-resolved or NetworkManager.
4. An atomic, uniquely named nftables output chain guards the transition. Full routing permits loopback, TUN, the TCP endpoint and management replies. The split policy permits excluded traffic. No claim is made for forwarded containers, DNS over HTTPS or always-on protection.
5. The lab verifies TLS payloads, UDP, DNS, IPv6, the existing SSH stream and another authenticated login. An explicit confirmation must arrive within 60 seconds by default. Subsequent acknowledgments require fresh route, policy, management, firewall, device and resolver checks.
6. On disconnect, control-channel loss or confirmation timeout the watchdog removes matching policy rules in reverse order and then the unchanged firewall table. TUN-bound routes expire with the last open descriptor. After a watchdog crash, recovery reads the private journal under an exclusive lock. A changed chain or ambiguous ownership retains the journal and fails closed. Never delete unrelated rules to resolve a conflict.

## Limits

The integration harness supplies the control channel, runs the checks and starts the worker. There is no installed host helper or end-user emergency recovery command yet. A network namespace cannot establish reboot persistence, suspend recovery, survival of SSH daemon loss or safety on a remote VPS. An out-of-band VM console, privileged service authorization, additional failure injection during individual journal writes, endpoint changes and platform DNS backends remain release requirements.
