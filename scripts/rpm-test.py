"""Install a known, script-free build in a detached root with a dedicated RPM database."""
import os
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tempfile

if not __debug__ or os.environ.get("PYTHONOPTIMIZE"):
    sys.exit("Packaging requires Python assertions for the transaction checks.")

out = Path(sys.argv[1]).absolute()
package = out / "packages/tunvexa-internal-0.0.0-2-x86_64.rpm"
if os.geteuid() == 0:
    raise RuntimeError("Run as a regular account")
with tempfile.TemporaryDirectory() as work:
    home = Path(work)
    root = home / "root"
    root.mkdir()
    env = dict(os.environ, HOME=work, LC_ALL="C")
    db = ["--dbpath", str(home / "query")]
    sp.run(["rpmkeys", *db, "--checksig", package], env=env, check=True)
    for query in ("--scripts", "--triggers"):
        if sp.check_output(["rpm", *db, "-qp", query, package], env=env):
            raise ValueError("Unexpected install scripts")
    command = ["unshare", "--map-root-user", "--mount", "--propagation", "private", "--net",
               "rpm", "--root", root, "--dbpath", "/var/lib/rpm"]
    sentinel = root / "home/test/vault"
    sentinel.parent.mkdir(parents=True)
    original = os.urandom(64)
    sentinel.write_bytes(original)
    stage = home / "stage"
    docs = stage / "docs"
    docs.mkdir(parents=True)
    for name in ("tunvexa", "tunvexa-core"):
        shutil.copyfile(out / "cross/linux-amd64" / name, stage / name)
        (stage / name).chmod(0o755)
    unit = Path("packaging/linux/systemd/tunvexad.service").read_text()
    (stage / "tunvexad.service").write_text(unit.replace("%h/.local/lib", "/usr/lib"))
    (docs / "NOTICE").write_bytes(Path("NOTICE").read_bytes())
    prior = home / "revision-1.rpm"
    sp.run([out / "nfpm", "package", "--config", "packaging/linux/nfpm.yaml",
            "--packager", "rpm", "--target", prior], check=True,
           env=dict(env, TVX_ARCH="amd64", TVX_STAGE=str(stage), TVX_REV="1"))
    for action, candidate in [("-i", prior), ("-U", package), ("--reinstall", package)]:
        sp.run([*command, action, candidate], check=True, env=env)
        sp.run([root / "usr/bin/tunvexa", "engines", "verify"], check=True, env=env)
        assert sentinel.read_bytes() == original
    sp.run([*command, "-e", "tunvexa-internal"], check=True, env=env)
    assert not (root / "usr/bin/tunvexa").is_symlink() and not (root / "usr/lib/tunvexa").exists()
    assert not (root / "usr/lib/systemd/user/tunvexad.service").exists()
    assert not (root / "usr/share/doc/tunvexa-internal").exists()
    assert sentinel.read_bytes() == original
    print("PASS isolated RPM install, revision upgrade, reinstall, verification and removal")
