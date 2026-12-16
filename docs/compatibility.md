# Compatibility register

Reviewed 2026-12-16. All targets remain blocked for production. A PASS applies only to the named test and build. [Protocol evidence](protocol-matrix.md) lists the exact engines and modes. [Reproduction and hashes](release-evidence.md) and [package checks](packaging.md) describe the method and limitations. No minimum OS version has been established.

| Target | amd64 native | arm64 native | Evidence and limitations |
|---|---|---|---|
| Ubuntu 26.04.1 LTS, Linux 7.0.0-48-generic | PASS, limited lab | NOT RUN | glibc, foreground and user daemon proxy, local installer, CLI and PTY. TUN, nftables, native VPN and recovery in [isolated tests](network-recovery.md). |
| Ubuntu 22.04 LTS | NOT RUN | NOT RUN | Native tests pending. |
| Ubuntu 24.04 LTS | PASS, limited CI | PASS, limited CI | [Linux ARM64](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49658892775/job/152951785674) ran all 33 proxy cases against stock sing-box, 100 cycles, user install, daemon restart and four terminal sizes at 424f8ab. No ARM64 tunnel assertion. |
| Debian stable and previous stable | NOT RUN | NOT RUN | A disposable dpkg root on Ubuntu tested DEB operations. |
| Fedora stable | NOT RUN | NOT RUN | RPM tools on Ubuntu tested a disposable root. |
| Rocky Linux 9 and 10 | NOT RUN | NOT RUN | RPM payload only. |
| AlmaLinux 9 and 10 | NOT RUN | NOT RUN | RPM payload only. |
| RHEL and other compatible 9 and 10 | NOT RUN | NOT RUN | SELinux and service behavior unverified. |
| openSUSE | NOT RUN | NOT RUN | RPM integration unverified. |
| Arch Linux rolling | NOT RUN | NOT RUN | A temporary root on Ubuntu tested pacman operations. |
| Manjaro | NOT RUN | NOT RUN | Native repository and system integration unverified. |
| Alpine Linux 3.25.0 minirootfs | PASS, limited guest | NOT RUN | APK install, upgrade, reinstall and purge, 33 loopback proxy cases on musl userspace in KVM with Alpine 7.3.9-0-virt and Ubuntu 7.0.0-48-generic kernels. The encrypted vault survived removal. OpenRC 0.64.3 user runlevel and supervised restart passed. Full distribution boot and installed tunnel untested. |
| Linux Mint | NOT RUN | NOT RUN | Desktop settings and network manager unverified. |
| NixOS | NOT RUN | NOT RUN | Fixed executable paths and service integration need adaptation. |
| Windows 11 | NOT RUN | PASS, parser and per-user MSI | ZIP built. [MSI installation, repair and removal](packaging.md) passed. Requires native ACLs, named pipe, service, network APIs and signed drivers. |
| Windows Server 2025 | PASS, parser and per-user MSI | NOT RUN | [MSI installation, repair and removal](packaging.md) passed. Service and headless checks remain open. |
| macOS 26 | PASS, native PKG lifecycle | PASS, native PKG lifecycle | Both [native installer trials](packaging.md) used disposable hosts. Native utun, helper, launchd, signing and notarization outstanding. |

The developer host ran the ordinary account builds. The [KVM launcher](../scripts/network-vm.py) used a minimal Ubuntu kernel and userspace in an isolated guest with a serial console. A dedicated [ocserv guest](../scripts/ocserv-vm.py) tested OpenConnect. Guest tests used no desktop or external NIC. No host routing, DNS, firewall or autostart change was made.

Cross-compilation passed for all [six pairs](size-report.md). The base worker is authorized on Linux amd64 and arm64. Windows and Apple parser jobs do not validate networking. A separate [systemd guest](network-recovery.md#user-service-manager) verified the installed user unit at startup and after SIGKILL. OpenRC boot integration, iptables, NetworkManager, systemd-resolved, resolvconf, full desktop integration and host tunnel activation remain unverified or unavailable. The lab routes existing non-stub resolver addresses through the tunnel.
