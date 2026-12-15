# Provenance

Original controller, worker adapter, tests, scripts, documentation and GSX templates were authored in this workspace. The six assets and AGENTS.md were supplied by the owner. No source was transplanted from comparison clients. [Research](research.md) links the exact source trees inspected. The main working directory lacks Git metadata, so no project commit, author URL or release tag is asserted.

| Component | Origin | Use |
|---|---|---|
| sing-box | [45705f2](https://github.com/SagerNet/sing-box/tree/45705f2fd5aaece9b64ee55802b5ec04e658c6a0), GPL-3.0-or-later with naming restriction | Public registries, box.Context, box.New, Router.AppendTracker and lifecycle in tools/core/main.go. No upstream files edited. |
| go-tui | [e8e00c2](https://github.com/grindlemire/go-tui/tree/e8e00c2deebc167579757bb0b682b2e43554c1ed), MIT | Runtime and pinned compiler. internal/ui/wizard/doctor_gsx.go is generated from doctor.gsx by go tool tui. |
| Bubble Tea | [919993b](https://github.com/charmbracelet/bubbletea/tree/919993bda91e21f29e28b646d98bfac722ff72c4), MIT | Model and event loop in internal/ui. |
| Bubbles | [0c1a491](https://github.com/charmbracelet/bubbles/tree/0c1a4915f40343be6d6a3bb3f998db8f069d8b03), MIT | Text input, masked fields and keyboard editing. |
| Lip Gloss | [a79c946](https://github.com/charmbracelet/lipgloss/tree/a79c946156da0e2998027c6c208d0828e9661f8e), MIT | Color and display styling. |

The locked toolchain is Go 1.27.5. The workspace includes the controller and worker modules. go.sum, tools/core/go.sum and go.work.sum authenticate module contents through Go's checksum system. The Linux worker hash is pinned independently in the controller. A change to the toolchain, shared code, selected modules, tags or compiler options can change the digest. Investigate discrepancies, reproduce the build in a clean environment and repeat the lab and security checks before reviewing a pin update.

The [GPL text](licenses/GPL-3.0.txt) came from the host's common-licenses GPL-3 file. Other upstream license texts are generated from the module cache without source edits.

## Kernel WireGuard lab

The optional tool used on Ubuntu resolute amd64 came from the [Ubuntu archive](https://archive.ubuntu.com/ubuntu/pool/main/w/wireguard/wireguard-tools_1.0.20250521-1ubuntu1_amd64.deb). The local apt index supplied package SHA-256 `e948f176ea0324252b7f07327becd1d5df14290ef4fafa392a9d41e96b0459c8`. The extracted wg binary is 97,648 bytes with SHA-256 `8f29ae52cfbd6b394de57a867286cbf19fa4fdae1dbccbf683420511a95efcd4`. Its version output is wireguard-tools v1.0.20250521. Package copyright identifies GPL-2 and file-specific exceptions. No code, kernel module or binary was copied into the project or bundled for distribution.

## OpenVPN lab

Used the Ubuntu resolute amd64 OpenVPN package 2.7.0-1ubuntu1.4 with OpenSSL 3.5.5. The installed /usr/sbin/openvpn measured 998,240 bytes and SHA-256 `06d101129eec1816fe2f79910c292a33da2779e06e073dbc4de295ad6dc93ff6`. The client used a byte-identical private copy inside an isolated UID namespace. This local distribution build differs from the upstream 2.7.10 research baseline. Library provenance and distribution security backports require separate review. No copy is distributed.

## OpenConnect TLS lab

Ubuntu resolute OpenConnect 9.12-3.3, 71,984 bytes, SHA-256 `bbb9f251b871b641a27f5138bd1a63fff379dac802f3a0c54c1eb810adc0463d`, used GnuTLS 3.8.12. The lab paired it with ocserv 1.3.0-3 inside an ephemeral KVM guest. Verified each package against the local Ubuntu apt index before extracting it. Additional libraries came from the local distribution. The VM used the matching veth module and a kernel obtained from the Ubuntu archive. Its root image and ephemeral credentials are discarded. No third-party lab binaries ship with Tunvexa.

| Ubuntu amd64 package | SHA-256 |
|---|---|
| linux-image-7.0.0-48-generic 7.0.0-48.48 | `2dbea377706d1344c0bd9e98d094356e9698311bdc4d7b0aa457b42417e7d109` |
| ocserv 1.3.0-3 | `092406e020a43aa4df3bffedac48f88cc9908055521301229f52bbbd3bb7b861` |
| libev4t64 4.33-2.1build2 | `b69dd50df7ac1dfc5c67f44e825944e2aa76eaacbc270a996d2790f188fe8568` |
| libradcli4 1.2.11-1build4 | `944ec0d047d8b8828adffbb6d11e81389cc2a603b4d32cabfd6c4a822bb929c1` |
| liboath0t64 2.6.14-1 | `02068926afc4964d342970d578d18395be4a5b95eb5329fedd55a407377a27a3` |
| libprotobuf-c1 1.5.1-1ubuntu2 | `7770083b0a5a7524c04327acbe8101498228df713f7e4f7532bce55f92287095` |
