# Provenance

Original controller, worker adapter, tests, scripts, documentation and GSX templates were authored in this workspace. The six assets and AGENTS.md were supplied by the owner. No source was transplanted from comparison clients. [Research](research.md) links the exact source trees inspected. The existing [origin](https://github.com/mohammadhejazirad/Tunvexa) supplied baseline fefc53d on main. Development was performed on the local development/linux-supervision branch. No release tag was created.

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

## Optional Xray engine

The [v26.11.9 source](https://github.com/XTLS/Xray-core/tree/676eaf66f8f05d4d558ee7a74b4736623d3feeb9) has an MPL-2.0 LICENSE. The resolved Go version is v1.260327.1-0.20261109052709-676eaf66f8f0. The stable release commit is the input, without upstream file edits. The isolated module in tools/xray selects Go 1.27.5, x/net v0.65.0, x/crypto v0.61.0, pion/dtls/v3 v3.1.14, klauspost/compress v1.20.5 and grpc v1.85.0. Linux amd64 executable SHA-256 is `c5e23c36992691134dc26681527b92ee31f16fc11d0e19522e30c32ab95c389e` at 32,333,984 bytes. A repeated readonly build matched. Use `make xray-scan` for the optional build, inventory, transport tests and vulnerability checks. Keep the 48-component inventory and module notices in optional-xray separate from the base. Source distribution, nested licenses and dependency compatibility still require release review.

The stock Linux x86_64 ZIP matched the release metadata SHA-256 `b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82`. The unexecuted 35,434,620-byte binary with digest `e87bce586acdb9136aa5b1f1d9c8db9f1ea1d145b6d86368c7f6f662f9f6a66d` produced 15 govulncheck v1.11.0 binary findings across three modules and the Go standard library. That binary is excluded. The scan does not establish exploitability of any specific profile.

## Internal packaging tools

AppImage [type2-runtime 20251108](https://github.com/AppImage/type2-runtime/tree/dd6cebedcbddde9c82f89b011e8e1d40b6e43868) supplied the official x86_64 and aarch64 binaries. Checked release digests and both detached Ed25519 signatures with the release key matching the commit's signing-pubkey.asc. Fingerprint `570C77ACEA40C0F1B758902CBF96CCA56490F695` has no independent owner certification in this environment. See the [pins](../scripts/appimage.py). The MIT LICENSE also names statically linked musl, libfuse, squashfuse, zstd and zlib. Audit their terms, source and current security patches before distribution. The runtime signature covers the runtime only. The project icon is the supplied assets/icon.png.

The package checks used nFPM v2.49.2 through Go module checksums and squashfs-tools 4.7.5. RPM 6.0.1-1build1 and msitools 0.106+repack-2 were extracted to private temporary directories from Ubuntu resolute packages. Package bytes were compared with local apt SHA-256 metadata before extraction. No project code or installer includes these build tools. Their use in the tests confers no distribution approval.

## Alpine and pacman labs

The [Alpine v3.25 release directory](https://dl-cdn.alpinelinux.org/alpine/v3.25/releases/x86_64/) supplied alpine-minirootfs-3.25.0-x86_64.tar.gz and its .asc file. Save them as base.tgz and base.asc alongside [ncopa.asc](https://alpinelinux.org/keys/ncopa.asc) in the private lab input directory. The [test script](../scripts/linux-package-test.py) verifies the archive SHA-256 `2ca566adec81d9e0002c2a50366c3a139236bfc9b5763165fd02809613bab568`, the pinned key file and detached signature. The observed RSA fingerprint is `0482D84022F52DF1C4E7CD43293ACD0907D9495A`. No Alpine system file ships with the product.

Ubuntu resolute packages pacman-package-manager 7.1.0-1build1 and libalpm16 16.0.0-1build1 matched local apt metadata SHA-256 `dea524f9b36abc62fd93c3b797d722fe43e4b170572168bb911c2df6832d96b6` and `73610d620c18d4b2dc8e07c925b43ac2d580a9f2246321d6f0bd5e03a518dd51`. They were extracted to a private directory for package checks only. Test signatures are temporary and do not authenticate any public release.

## Alpine virtual kernel

The [Alpine v3.25 x86_64 main repository](https://dl-cdn.alpinelinux.org/alpine/v3.25/main/x86_64/) supplied linux-virt-7.3.9-r0.apk on 2026-12-16, build commit `2d07ba48bf5c9436a4dec53ea5cd9b8cbab4c859`, GPL-2.0-only. APKINDEX.tar.gz had SHA-256 `334a982cd7ecb18cf53021f63256ac129bbd99bc509fb69d178867ab628fc902`. The index and APK control signatures verified with OpenSSL using Alpine's RSA key ending in 6165ee59 from the authenticated minirootfs. The index control checksum, package size and signed SHA-256 data hash matched. The complete APK was 44,328,298 bytes with SHA-256 `e773b4a1143447d6df88c716e9e4cc54c96edba3c7eb622849bdb5d88dcc8310`.

The [guest builder](../scripts/linux-package-test.py) checks this digest before reading any archive entries. It selects boot/vmlinuz-virt (SHA-256 `e0d2b6564c86a6979191387635e362b980ae948046dc0e4c85112064245adea2`) and the five matching virtio_blk, crc16, mbcache, jbd2 and ext4 modules required by the temporary package cache disk. Only the disposable guest loads the modules. None of these inputs is part of the Tunvexa distribution.

## OpenRC user services

On 2026-12-15 the [Alpine v3.25 main x86_64 repository](https://dl-cdn.alpinelinux.org/alpine/v3.25/main/x86_64/) supplied the packages below. The signed APKINDEX.tar.gz had SHA-256 `427f1acceff22371354c28f4363dc16cec93415e1e05a6af568846f6143d2522`. OpenSSL verified the Alpine RSA signatures on the index and each APK control member with the public key in the previously authenticated minirootfs. The guest's apk-tools verified the four installed inputs and ran entirely offline. [The test](../scripts/linux-package-test.py) pins each input by SHA-256. These packages stay outside the Tunvexa artifacts.

| File | SHA-256 |
|---|---|
| busybox-ifupdown-1.38.0-r9.apk | `8f3ebd609af5fe68e5f46fc41e1656a5b1e0ba84a845638d2b6127fb199d4e87` |
| libcap2-2.78-r1.apk | `8631839ce731173f4071578c685abfe175d71045a2aa48b359905b5f08e63192` |
| openrc-0.64.3-r1.apk | `329fe8d18b442311839e68da1759561908cface8f45a6f61edbe409321bda867` |
| openrc-user-0.64.3-r1.apk | `66307a4b3f0a9057b9e8c25e406a8e4fb07922a7e09fa98cd05cce306f1641ef` |

The signed openrc-doc-0.64.3-r1.apk, SHA-256 `6da91ddb07398dca85e2a149531c6ff537e1e55977f1a4aa3d9d2240cd28a9b6`, supplied the OpenRC user guide for review. The APK index declares BSD-2-Clause and aports commit `d67735c2209c102fc1c6b0695f6f35b3646a6fbf` for the OpenRC packages. The Tunvexa script uses the documented user service interface. No upstream shell implementation is bundled.

## Trojan lab peer

The proxy interoperability test against the unmodified [sing-box 1.14.9 Trojan service](https://github.com/SagerNet/sing-box/blob/45705f2fd5aaece9b64ee55802b5ec04e658c6a0/transport/trojan/service.go#L63-L70) produced 349 passes and one failed reconnect in 350 full trials. The failed transfer returned EOF and the server emitted its short-header diagnostic in that same trial. A single stream read can return fewer bytes than requested. The exact point of fragmentation was not captured.

For controlled comparison, [lab-peer.py](../tools/core/lab-peer.py) verifies the Go modules and pins the exact source SHA-256 `6ffe5d2408d4b391b2e625de0777debecbd02c1a01c1b079f46c18fcac114edf`. It copies the GPL-3.0-or-later module into a temporary build workspace, imports io and changes the single header read in transport/trojan/service.go to io.ReadFull. This still requires all 56 bytes and the original authentication checks. Only the disposable reference peer carries this change. Its version is 1.14.9-lab and its SHA-256 is `916428eb40cb11f5eec2b04ae8e0922c8286a80fb8f6dc3590750e3f1073dc03`. The lab has no fallback server. This change is unsuitable for general inbound deployment without a separate review of timeouts and fallback behavior.

Use `make trojan-stock` to repeat the test with the original peer (`3ff581e904df6c36f2fa55669fb0fe48a8c8f19f3e88e926081bd6e944f8fa8e`) and `make trojan-repeat TROJAN_RUNS=500` to exercise the corrected peer. Both commands return failure on any missed transfer. Neither peer is distributed. The local worker and module cache are unchanged.

The expanded 33-variant suite now includes remote name and dual-stack UDP checks. The [reservation helper](../internal/engine/ports_test.go) holds distinct TCP and UDP sockets until handing the ports to each child. Separate loopback namespaces were used for the final 350 stock and 500 patched trials. See [all outcomes](release-evidence.md#failed-trials-and-limits). A brief race between closing a reservation and a child binding the port remains possible.

## VMess v2 format review

Inspected [VmessFmt.cs](https://github.com/2dust/v2rayN/blob/1883178b5f1e222b6c6db2782e7a3d989b7cc18f/v2rayN/ServiceLib/Handler/Fmt/VmessFmt.cs) at v2rayN commit 1883178b5f1e222b6c6db2782e7a3d989b7cc18f, GPL-3.0, file SHA-256 `58db7545ae2f6402f2ed9d83d2998b3a3b389de9d8a207af6bc0d3d0051618ad`. The [Go parser](../internal/profiles/parse.go) and round-trip tests were written independently. No upstream source was copied. Changing the shared parser required a clean worker rebuild, repeat comparison and explicit pin refresh.

## HTTPUpgrade client handoff and Linux pin review

At sing-box 1.14.9, the HTTPUpgrade server flushes the 101 response before hijacking the HTTP connection. A background HTTP read can consume a byte before ownership changes. The single Trojan key read can then see a short prefix. This is a plausible timing mechanism for the observed short headers. TCP provides no complete-header guarantee. The independent [outbound wrapper](../tools/core/upgrade.go) defers delivery of the lazy Trojan connection by 8 ms only after HTTPUpgrade transport setup, including packet mode. Cancellation closes the connection. It never retries a payload, changes TLS checks or treats elapsed time as proof of readiness. A server-side complete read remains necessary for deterministic handling of fragmentation.

For a proposed dependency update, inspect the upstream source, license, checksum and changes to both module graphs on an isolated branch. Run `python3 scripts/engine-pins.py` with Go 1.27.5. It verifies modules, builds two outputs per Linux target and peer, prints measurements and fails on pin drift. It does not update the trusted source, execute candidates or modify the module cache contents in place. Both builds can share Go's cache. Compare independently on a clean runner before accepting a new pin. Review sizes and digests in process_linux.go and lab_linux_test.go and the two Python lab checks. Regenerate linked inventories and notices with `make inventory helper-inventory`. Require CI, OSV, binary scans, tamper tests, native proxy and repeated peer trials. Restart affected stability runs. A matching digest alone does not grant distribution rights.
