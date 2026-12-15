# Contributing to Tunvexa

Read AGENTS.md, [the architecture](docs/architecture.md) and [the open acceptance items](docs/test-plan.md). The project is in internal development. Licensing is pending owner review. Discuss contribution and redistribution rights with the owner before submitting third-party work.

Use small, reviewable commits. Keep user-visible strings in English. Share application operations between CLI and dashboard. Never pass an imported file through to a shell or a network engine. Document the source commit, license, risk and changed files for each external contribution.

Run `make generate`, `make check`, `make integration`, `make audit` and `make scan` in a trusted Linux amd64 development environment. Check generated diffs, package sizes and inventory. Record actual test commands, platform, failure cases and limitations. A transport change needs a real data path and rejection coverage. A successful cross build is compilation evidence only.

Use synthetic credentials in isolated labs. Keep real profiles, private keys, traces, vaults, build products and signing material out of Git. Follow [network lab precautions](docs/network-recovery.md). Report vulnerabilities through [the security process](SECURITY.md). Do not publish a development build or create a release tag during testing.
