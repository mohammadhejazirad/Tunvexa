# Repository and delivery review

The read-only GitHub review covers [mohammadhejazirad/Tunvexa](https://github.com/mohammadhejazirad/Tunvexa) at the refs below. Remote counts describe the snapshot before the local workflow work in c7249a3. Recheck them before merging.

## Protected main at f3475ee

[PR 15](https://github.com/mohammadhejazirad/Tunvexa/pull/15) merged after [required verification](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49737688845). Its [push build](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49738751971) runs separately. The preceding [bfd24c3 push](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49736947024) passed. Downloading and validating the 20 packages reproduced both catalog files exactly. The packages totalled 263,854,611 bytes with a maximum unpacked payload of 35,642,404 bytes. The [release workflow](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49737983804) skipped publication.

At this snapshot the six remote feature heads for GNOME proxy, managed HTTPUpgrade, native packages, system policy, helper provisioning and subscription rotation were all ancestors of main. The local stock-network-trials branch was also integrated. The only commit unique to development/linux-supervision was the merge 4f04d93. Merging it with f3475ee produced the identical main tree. The service-identities branch includes that merge history. No history was rewritten.

The two Actions proposals passed on bfd24c3 at [dbc2844](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49737254367) and [ad56627](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49737239237). On f3475ee all eight proposal snapshots merged textually in isolated trees. The six Go candidates were each rebuilt twice for the two Linux architectures. Brotli and Compress changed worker and peer hashes. Both gRPC candidates changed peer hashes. All six failed the existing [pin verifier](../scripts/engine-pins.py). No dependency or trusted digest changed.

Main requires an up-to-date PR and the GitHub Actions check Tunvexa required verification, including for administrators. Branch deletion and force pushes are disabled. The release gates remain open. See [current coverage](compatibility.md), [residual work](test-plan.md) and [the planning estimate](#planning-estimate).

## Historical baseline before integration

The public repository had ten remote branches, two corresponding local branches, eight open pull requests, no tags, no releases, no protected branches, no repository rulesets returned and no configured deployment environments. The Actions default token was read-only. The sole retained artifact was an internal evidence archive of 27,031 bytes.

| Remote branch or PR | Revision | Observation |
|---|---|---|
| [main](https://github.com/mohammadhejazirad/Tunvexa/tree/fefc53d) | fefc53d | Default branch. [Push CI](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500340128) passed. Two repository workflows. |
| [development/linux-supervision](https://github.com/mohammadhejazirad/Tunvexa/tree/504457c) | 504457c | 82 commits ahead, zero behind, 224 changed files, 19,017 insertions, 575 deletions. Eleven workflows. Zero check runs on this remote head. |
| [#1 actions/checkout 7.0.1](https://github.com/mohammadhejazirad/Tunvexa/pull/1) | 606b620 | [Passed](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500465714) against main. Conflicts in ci.yml and upstream-updates.yml against development. |
| [#2 actions/setup-go 7.1.0](https://github.com/mohammadhejazirad/Tunvexa/pull/2) | ff20810 | [Failed](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500479384) at Trojan HTTPUpgrade. One of two expected HTTPS requests arrived. The log does not establish a setup-go regression. Conflicts in ci.yml against development. |
| [#3 compress 1.20.5, root](https://github.com/mohammadhejazirad/Tunvexa/pull/3) | 04a9a75 | [Worker refused](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500505587). |
| [#4 grpc 1.86.0, root](https://github.com/mohammadhejazirad/Tunvexa/pull/4) | e1a32df | [Lab peer refused](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500526020). |
| [#5 brotli 1.3.0, root](https://github.com/mohammadhejazirad/Tunvexa/pull/5) | 74594d7 | [Worker refused](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500536861). |
| [#6 brotli 1.3.0, core](https://github.com/mohammadhejazirad/Tunvexa/pull/6) | 9766731 | [Worker refused](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500545529). |
| [#7 compress 1.20.5, core](https://github.com/mohammadhejazirad/Tunvexa/pull/7) | c3bdb8b | [Worker refused](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500557255). |
| [#8 grpc 1.86.0, core](https://github.com/mohammadhejazirad/Tunvexa/pull/8) | ac6c663 | [Lab peer refused](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49500560467). |

Each Dependabot branch was one commit ahead of main. The six Go proposals merged textually in separate git merge-tree checks against 504457c. Their dependency graphs overlap. The three root proposals also modify tools/core. None was merged. Rebase or recreate the proposals after consolidating the application branch. Review dependencies, security advisories, changed pins and build inventories before accepting a new worker or peer. Keep binary verification enabled.

Read-only sources included git ls-remote, gh api, gh pr list, workflow jobs and seven failed job logs. Rebuilt the main worker and all six proposed Go workers from separate full Git archives using tools/core/build.sh. A partial archive initially omitted internal/profiles, so the failed partial builds were discarded. Rebuilt the main and two gRPC lab peers using the respective tools/core/lab.sh files. These are abbreviated SHA-256 values for diagnosis only.

| Build | Bytes | SHA-256 prefix |
|---|---:|---|
| main worker and both gRPC workers | 22,626,464 | 331760873b72bd0b |
| Both Brotli workers | 22,626,464 | 3cc7484fc2cd1369 |
| Both Compress workers | 22,646,944 | 9729cf2344b24d5d |
| main lab peer | 40,845,472 | 3ff581e904df6c36 |
| Both gRPC lab peers | 40,841,376 | fa70102b9a097786 |

## Historical delivery risks at 504457c

- The [Linux process adapter](../internal/engine/process_linux.go) checks the architecture, identity and digest. Only Linux amd64 passes the architecture test. [Other platforms](../internal/engine/process_other.go) reject the engine and daemon. Their [installer](../internal/installation/install_other.go) and [network adapter](../internal/network/plan_other.go) also return unsupported. Building a ZIP, MSI or Mach-O file cannot activate these paths.
- The [network plan](../internal/network/plan_linux.go) requires an installed service. The [controlled activation tests](network-recovery.md) provision their own policy in KVM. Ordinary user installation does not supply that policy. The corporate VPN adapters still need installed policy integration.
- The [CLI](../internal/cli/cli.go) reports development. The [Linux package](../packaging/linux/nfpm.yaml) is tunvexa-internal version 0.0.0 revision 2. MSI and Apple staging use internal identities too. Final package metadata, executable versioning, migration, signing and testing must happen before the signed release handoff. Renaming a development file would leave this metadata unchanged.
- Stock Trojan HTTPUpgrade failed five of 350 trials in the latest [recorded trial](trojan-trials.json). The regular local matrix uses a corrected lab peer. Both 24-hour workloads were incomplete at review. New runtime hashes require new long-running evidence.
- The public default branch still runs the older CI. A green run there cannot qualify 504457c. Use a reviewed development-to-main PR, protect main, require the relevant checks and establish production approval rules before enabling the [release process](release-process.md). Public repository Actions artifacts may be accessible to readers. Exclude credentials, privileged lab inputs and any files lacking distribution rights.

## Local rerun at 504457c

The fresh 504457c source archive passed `make check integration matrix stress` on Linux amd64. The controller and worker SHA-256 values matched the [development evidence](release-evidence.md). The generated protocol report matched byte for byte. The 100-cycle test ended with seven descriptors and two goroutines. The package check rebuilt the 14 archive and Linux outputs, both MSI packages and both AppImages, verified downloaded runtime inputs, and ran the two Darwin staging checks. Required Apple installer inputs were absent and the full inventory check correctly failed. No native Windows or Apple trial or hosted run of the new workflow is claimed.

## Planning estimate

This is a remaining-effort estimate based on the [open acceptance register](test-plan.md), without a calibrated team velocity. Workstreams overlap in calendar time. External wait time is excluded.

| Remaining work | Engineer-weeks |
|---|---:|
| Linux privileged installation, network recovery and protocol reliability | 4–6 |
| Corporate VPN integration, subscriptions, engine management and UI | 3–5 |
| Windows runtime, secure service, driver, native networking and testing | 6–10 |
| macOS runtime, helper, networking, signing integration and testing | 6–10 |
| Remaining distribution and architecture labs, installer lifecycle and regression | 4–7 |
| Versioning, signing, release automation, provenance and supply chain | 3–5 |
| Final performance, security findings, stability reruns and release rehearsal | 2–4 |
| Total | 28–47 |

A team with three experienced engineers covering the three platforms in parallel could plan around 12–20 calendar weeks given immediate access to the labs, credentials and reviewers. One full-time engineer would need roughly 7–11 months. Re-estimate after the first native Windows and macOS data transfers and independently verified Linux service installation. Driver redistribution, Apple entitlements, authorized MFA testing, independent audit, licensing, branding and signing approvals can extend the critical path. There is no committed release date.

## Stabilization update

The original snapshot above predates [PR 9](https://github.com/mohammadhejazirad/Tunvexa/pull/9). Protection now requires a PR, a current base and the GitHub Actions check named Tunvexa required verification on main, including for administrators. Force pushes and deletions are disabled. The technical merge policy sets zero mandatory human reviews. Production approval remains separate.

The eight Dependabot proposals were checked again against 9974c78 with separate merge trees. Both Actions proposals conflict with workflow restructuring. All six Go proposals merged textually in isolated archives. The repeat-build verifier refused every candidate. Both Brotli changes produced amd64 and arm64 worker prefixes 6e13e1df and 339e0687. Both compress changes produced cb34f4b0 and 53463de2. The two gRPC changes left workers unchanged but changed the stock peer to fa70102b and af32184d, and the amd64 diagnostic peer to bee3f761. These prefixes are for diagnosis only. Keep the existing pins until review of the affected dependencies, rebuilt inventories, scans and native tests on the merged base.

[PR 9](https://github.com/mohammadhejazirad/Tunvexa/pull/9) merged as 521fbcd on protected main after the [required check](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49658892775/job/152968604469) passed. The Apple Silicon runner was unavailable during the first attempt. Its native job passed on retry. Post-merge checks of the eight original proposal heads reconfirmed two conflicting and six textually clean but outdated branches. The first [main build](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49663774578) is separate from the PR checks.

## Protected integration and native packages

The [521fbcd push](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49663774578) succeeded. The downloaded internal catalog contained 12 Linux, four Windows and four macOS packages across amd64 and arm64. The associated protected release workflow skipped publication. The labels describe target package formats. See the [compatibility register](compatibility.md) for actual native coverage.

[PR 10](https://github.com/mohammadhejazirad/Tunvexa/pull/10) merged into development/linux-supervision at 4f04d93 after the hosted Apple capacity failure was retried. Its changes are included in [PR 11](https://github.com/mohammadhejazirad/Tunvexa/pull/11), merged into main at 9511042 following [successful checks](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49664156858). The two feature heads were d224e4b and 7531d45. The [installer PR](https://github.com/mohammadhejazirad/Tunvexa/pull/12) passed native Intel and Apple Silicon installation at e948978. It was brought up to date at 5a01e57 and retargeted to main. The stock-network-trials commit 6de0613 is included in feature/system-policy alongside the administrator policy change 3273671.

After the first main integration, the two revised Actions proposals passed at 7af6a0d and 8da95e6. Dependabot rebased them again on 9511042 to 2f3ad69 and d8a6fc6. The six Go heads in the original table were 95 commits behind at this comparison. All eight isolated merge trees succeeded. The prior pin failures still require explicit review. No dependency or trusted digest was accepted on the strength of a textual merge.

### Second protected main build

The [9511042 push](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49733723769) passed, including both native MSI trials. All 20 package files and both catalog files were downloaded again. The package checker verified file sets, SHA-256 and size budgets. Regenerating the [JSON inventory](catalog-9511042.json) and Markdown tables reproduced both hosted files byte for byte. Compressed packages totalled 263,854,541 bytes. The largest single recorded payload was 35,642,404 bytes. These measurements belong to this unsigned build. The [publication job](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49735172149) was skipped. The [checkout](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49734010549) and [setup-go](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49734018637) proposal runs passed on this base.

[PR 12](https://github.com/mohammadhejazirad/Tunvexa/pull/12) and [PR 13](https://github.com/mohammadhejazirad/Tunvexa/pull/13) were integrated through [PR 14](https://github.com/mohammadhejazirad/Tunvexa/pull/14) as bfd24c3 on protected main. [Required checks](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49735862431) passed for 636efdb, including native helper digest checks for Linux amd64 and arm64. The dedicated administrator installation and managed tunnel trials were run in KVM on amd64 only. The [main push](https://github.com/mohammadhejazirad/Tunvexa/actions/runs/49736947024) runs separately.
