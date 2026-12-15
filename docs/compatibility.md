# Compatibility register

As of 2026-12-15 there are no supported production targets. [Research](research.md) records the source identities. [Evidence](release-evidence.md) records the exact checks. Each listed pair uses separate native acceptance tests.

| Target | Native runtime | Kernel and installed service |
|---|---|---|
| Ubuntu 26.04.1 amd64, kernel 7.0.0-48-generic | Local development checks only | NOT RUN |
| Other Linux amd64 and all Linux arm64 | NOT RUN | NOT RUN |
| Windows amd64 and arm64 | NOT RUN | NOT RUN |
| macOS amd64 and arm64 | NOT RUN | NOT RUN |

Portable mode is the development path. Lack of a trusted core or private storage must stop dependent operations. Cross compilation checks Go interfaces only. Native drivers, signatures, privilege transitions, system changes and the OS versions in AGENTS.md section 7 need separate evidence.

[The protocol matrix](protocol-matrix.md) records the positive and negative loopback cases by transport and authentication. [The size report](size-report.md) lists all six cross builds. Native verification of Ubuntu 22.04 and 24.04, Debian current and previous stable, Fedora, RHEL-compatible 9 and 10, Arch, openSUSE, Alpine, Windows 11 and Server, and supported Intel and Apple Silicon macOS releases is outstanding. No minimum OS version has been established.
