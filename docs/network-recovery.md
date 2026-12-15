# Linux network recovery and SSH safety

## Scope

The CLI provides read-only `routing show` and `connect ID --mode tunnel --dry-run`. Their output omits remote, resolver and gateway addresses. An SSH environment with an invalid or absent live TCP tuple stops planning. A matching tuple alone cannot prove user identity or reconnectability. A host installation and authenticated privileged service are still required before enabling live CLI tunnel activation.

The network adapter currently runs in a disposable Linux integration environment. The test starts separate SSH, watchdog, worker, remote core and origin processes. Do not grant the dashboard network capabilities. No host routing command or global firewall reset is part of this procedure.

## Reproduction

Run `make network` as a regular user on Linux amd64 with unprivileged user, network and mount namespaces, TUN, iproute2, nftables, OpenSSH client, OpenSSL, util-linux and Python 3. The harness requires an initially empty network namespace and a different private mount namespace. It mounts a test resolver file inside that namespace. The two sides of a veth pair belong to separate namespaces. No Internet gateway is used in the test.

1. The supervisor checks a live SSH tuple, its return interface and gateway, the upstream path, reserved prefixes, existing rules, table ownership and DNS servers. The test additionally authenticates with an ephemeral key and a pinned SSH host key on port 43210.
2. Before changing networking the watchdog snapshots routes, policy rules, resolver bytes and nftables. A private journal contains sensitive network metadata. It is bound to the network namespace. The TUN is exclusive, nonpersistent and configured with MTU 1400 in the lab. Its descriptor passes over a private Unix socket. The worker has no effective capabilities.
3. Dedicated policy rules preserve replies to the exact management peer from the SSH service port and traffic to the selected upstream address and port over its exact transport. QUIC uses UDP. Shadowsocks uses both TCP and UDP on the same endpoint. The adapter rejects disagreement between peer routes. The main table remains intact. Table 50721 carries either both defaults or included prefixes plus resolver routes. Direct external DNS on 53 and 853 is blocked outside split prefixes. The adapter rejects local resolver stubs. It does not configure systemd-resolved or NetworkManager.
4. An atomic, uniquely named nftables output chain guards the transition. Full routing permits loopback, TUN, the selected endpoint and management replies. The split policy permits excluded traffic. No claim is made for forwarded containers, DNS over HTTPS or always-on protection.
5. The lab verifies TLS payloads, UDP, DNS, IPv6, the existing SSH stream and another authenticated login. An explicit confirmation must arrive within 60 seconds by default. Subsequent acknowledgments require fresh route, policy, management, firewall, device and resolver checks.
6. On disconnect, control-channel loss or confirmation timeout the watchdog removes matching policy rules in reverse order and then the unchanged firewall table. TUN-bound routes expire with the last open descriptor. After a watchdog crash, recovery reads the private journal under an exclusive lock. A changed chain or ambiguous ownership retains the journal and fails closed. Never delete unrelated rules to resolve a conflict.

## Limits

The integration harness supplies the control channel, runs the checks and starts the worker. There is no installed host helper or end-user emergency recovery command yet. A network namespace cannot establish reboot persistence, suspend recovery, survival of an SSH server crash or safety on a remote VPS. An out-of-band VM console, privileged service authorization, additional failure injection during individual journal writes, endpoint changes and platform DNS backends remain release requirements.

## Fault injection on Linux amd64

The watchdog checks drift every three seconds while a control socket is silent, subject to the time taken by the individual read-back commands. The independent confirmation deadline still applies. The harness kills and restarts the unprivileged worker on the same TUN twice per routing policy, verifies the data paths and then removes the lab routes while the firewall is still present. Separate trials close an authenticated SSH session without closing the control socket, modify the resolver file, take the TUN link down, add a TUN address, insert an unrelated IPv6 rule, change a route to the peer, lose the control channel, and expire the initial confirmation. A new SSH login succeeds after management loss. The harness alone restores its deliberate DNS, IPv6 policy rule and peer route changes. The watchdog checks both complete policy lists and TUN address state in addition to the owned rules.

The private recovery journal includes both IP families, boot ID, effective UID and network namespace. The recovery reader checks canonical encoding and live rule ownership before deleting any rule. Tests reject a truncated journal and a different boot ID, then exercise recovery twice with the intact journal. The journal relies on directory protection and has no cryptographic signature. Cross-boot reconciliation, authenticated helper access and recovery from intermediate writes remain open. The harness drives the worker restart. Automated installed tunnel reconnection has no acceptance result.

## Guest sleep, restart and cross-account checks

Run `make network-vm LAB_KERNEL="$kernel"` on a trusted Ubuntu 26.04 amd64 host with access to KVM, QEMU, matching modules for 7.0.0-48-generic, the verified [Ubuntu kernel](provenance.md#openconnect-tls-lab), BusyBox static, zstd, cpio, mke2fs, system Python 3.14 and the namespace tools above. The script runs as an ordinary account. It prepares a private initramfs from installed system tools, creates a temporary 128 MiB ext4 image and boots with two vCPUs and 1 GiB RAM. It exposes no guest NIC, shared directories or physical disks. All power commands are confined to the guest. The directory is discarded on exit.

The [guest launcher](../scripts/network-vm.py) requires QMP SUSPEND, WAKEUP and RESET events. The guest enters ACPI deep sleep during the full tunnel trial. QEMU wakes it after two seconds. The test checks the existing SSH session, a new login and data probes before requesting watchdog read-back. The guest subsequently completes the remainder of the network trials. The traffic stays within the virtual machine.

The [service test](../scripts/guest-service.py) installs under UID 1000, writes an encrypted profile, removes the temporary passphrase file and starts the installed idle daemon. UID 1001 must be denied by filesystem permissions. With temporarily widened access inside the guest, the listener must still reject the other UID. The test restores permissions, syncs and restarts the guest with the service running. The second boot requires a different boot ID, identical vault bytes and a stale socket. It manually starts the installed daemon, checks that the service returns to idle and uninstalls it while retaining the vault.

These cases do not establish service-manager autostart, journal reconciliation across a reboot with an active tunnel, long suspends past the watchdog deadline, or safety with a replaced physical NIC. No host routing or power setting changes are required.
