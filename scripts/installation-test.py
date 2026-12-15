"""Exercise the actual CLI and installed service with a disposable HOME."""
import json
import os
from pathlib import Path
import subprocess as sp
import sys
import tempfile
import time

binary = Path(sys.argv[1]).absolute()
with tempfile.TemporaryDirectory() as work:
    home = Path(work)
    env = dict(HOME=work, PATH="/usr/bin:/bin", LANG="C")
    app = home / ".local/lib/tunvexa"
    installed = app / "tunvexa"
    unit = home / ".config/systemd/user/tunvexad.service"
    vault = home / ".local/share/tunvexa/keep"
    worker = app / "tunvexa-core"

    def run(*args, exe=binary, code=0):
        proc = sp.run([exe, *args, "--json"], env=env, capture_output=True, timeout=8)
        assert proc.returncode == code and not proc.stderr, (args, proc)
        data = json.loads(proc.stdout)
        assert data["ok"] == (code == 0)
        return data["data"]

    run("install", "--user", code=4)
    run("install", "--user", "--yes", "--dry-run", code=2)
    run("install", "--user", "--dry-run")
    assert not list(home.iterdir())
    (home / ".local").symlink_to(home)
    run("install", "--user", "--yes", code=7)
    (home / ".local").unlink()
    # Reproduce a common group-writable ~/.local/lib without changing the
    # developer's home or implicitly repairing application-independent paths.
    shared = home / ".local/lib"
    shared.parent.mkdir(mode=0o700)
    shared.mkdir(mode=0o700)
    shared.chmod(0o775)
    for flag in ("--dry-run", "--yes"):
        run("install", "--user", flag, code=7)
        assert shared.stat().st_mode & 0o777 == 0o775
        assert not list(shared.iterdir()) and not (home / ".config").exists()
    shared.chmod(0o755)
    run("install", "--user", "--dry-run")
    assert not list(shared.iterdir()) and not (home / ".config").exists()
    print("PASS shared install parent refused without modifying existing permissions")
    run("install", "--user", "--yes")
    run("install", "--user", "--yes", code=7)
    assert unit.read_bytes() == Path("packaging/linux/systemd/tunvexad.service").read_bytes()
    assert installed.read_bytes() == binary.read_bytes()
    run("engines", "verify", exe=installed)
    vault.parent.mkdir(mode=0o700, parents=True)
    sentinel = os.urandom(64)
    vault.write_bytes(sentinel)
    run("service", "start", "--user", "--yes", exe=installed, code=3)
    unit.write_bytes(b"[Unit]\nDescription=Modified\n")
    run("service", "start", "--user", "--yes", exe=installed, code=7)
    unit.unlink()
    worker.write_bytes(b"damaged")
    run("engines", "verify", exe=installed, code=7)
    run("repair", "--user", "--yes")
    run("engines", "verify", exe=installed)
    assert unit.is_file()
    unrelated = app / "personal-file"
    unrelated.write_bytes(sentinel)
    run("uninstall", "--user", "--yes", code=7)
    assert unrelated.read_bytes() == sentinel
    unrelated.unlink()
    optional = binary.with_name("tunvexa-xray")
    if len(sys.argv) > 2 and sys.argv[2] == "--xray":
        run("engines", "import", "--user", "--engine", "xray", "--file", optional, "--yes")
        run("engines", "verify", "--engine", "xray", exe=installed)
        run("engines", "import", "--user", "--engine", "xray", "--file", binary, "--yes", code=7)
        run("engines", "verify", "--engine", "xray", exe=installed)
        run("repair", "--user", "--yes")
        run("engines", "verify", "--engine", "xray", exe=installed)
        run("engines", "remove", "--user", "--engine", "xray", "--yes", exe=installed)
        run("engines", "verify", "--engine", "xray", exe=installed, code=3)
        print("PASS offline Xray import, verification, rejected replacement, repair and removal")

    for i in range(2):
        daemon = sp.Popen([installed, "daemon", "run"], env=env, stdout=sp.PIPE, stderr=sp.PIPE)
        try:
            for _ in range(100):
                f = vault.parent / "foreground.sock"
                if f.is_socket() and daemon.poll() is None and (i == 0 or f.stat().st_ctime_ns > prior):
                    break
                time.sleep(.05)
            else:
                raise TimeoutError("Installed daemon unavailable")
            assert run("service", "status", exe=installed)["running"]
            run("uninstall", "--user", "--yes", code=7)
            prior = f.stat().st_ctime_ns
        finally:
            if i == 0:
                daemon.kill()
            else:
                daemon.terminate()
            assert daemon.communicate(timeout=6) == (b"", b"")
            assert daemon.returncode == (-9 if i == 0 else 0)
    assert not f.exists()
    enabled = unit.parent / "default.target.wants" / unit.name
    enabled.parent.mkdir()
    enabled.symlink_to(unit)
    run("uninstall", "--user", "--yes", code=7)
    enabled.unlink()
    run("uninstall", "--user", "--dry-run")
    assert installed.exists()
    print("Installed user files", sum(p.stat().st_size for p in app.iterdir()) + unit.stat().st_size)
    run("uninstall", "--user", "--yes", exe=installed)
    run("uninstall", "--user", "--yes")
    assert not unit.exists() and not app.exists() and vault.read_bytes() == sentinel
    print("PASS disposable user install, conflicts, repair, daemon SIGKILL and restart, uninstall and profile retention")
