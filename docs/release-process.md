# Release policy

The intended first public version is v1.0.0. There are no public prereleases. This directory was supplied without Git metadata or an owner remote. Keep local builds internal. The included CI workflow has read-only repository permissions and no publish job. The current workflow checks builds and retains an evidence artifact on main. Its execution on GitHub remains unverified.

Reproduce the narrow development checks with `make check integration matrix stress scan audit cross measure` on an unprivileged Linux amd64 workstation. Use a trustworthy module cache, isolated output directory and private test data. Review changes to generated GSX, module files, worker digest, notices and SBOM. Resolve any digest discrepancy at its source. Never automatically replace the trusted digest with whatever was downloaded.

Before preparing a release, the owner must establish the canonical project and protected main branch, approve licensing and branding, provide authorized ephemeral native runners, signing identities, driver provenance and network labs, and review [all acceptance items](test-plan.md). Any mandatory failure or missing result blocks publication.

After acceptance, build from the approved immutable commit. Stage every base package, verified optional bundle, corresponding source, toolchain instructions, per-target inventory, notices, provenance and release notes. Measure all required payloads after signing. Check publication identity and signatures, ensure no prior version can be overwritten and verify all staged hashes. A future release job must use a protected environment, minimal permissions, concurrency control, immutable tags, draft validation, failure cleanup and an idempotent retry path. The current build cannot create a tag or upload a release.


The scheduled upstream watch compares the stable tag and commit for five projects to the discovery baselines. A mismatch or failed lookup fails the job. A maintainer must investigate upstream signatures, notices, size and security fixes. Automatic lockfile PR creation with new evidence is still outstanding. Dependabot is configured for Go and Actions dependency proposals.
