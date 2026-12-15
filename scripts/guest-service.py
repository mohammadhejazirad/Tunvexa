"""Private lab guest only. Verify Linux user IPC isolation and a real reboot."""
import hashlib
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess as sp
import time

if (not __debug__ or os.geteuid() != 0 or "tvxlab=network" not in Path("/proc/cmdline").read_text()
        or not os.path.ismount("/home")):
    raise SystemExit("Requires the dedicated KVM test guest")

home = Path("/home/lab")
boot = Path("/proc/sys/kernel/random/boot_id").read_text()
installed = home / ".local/lib/tunvexa/tunvexa"
lab = "/lab/tunvexa"
directory = home / ".local/share/tunvexa"
channel = directory / "foreground.sock"
vault = directory / "profiles.vault"
previous = home / "prior"
first = not previous.exists()


def run(binary, *args, data=b""):
    result = sp.run([binary, *args, "--json"], user=1000, group=1000, extra_groups=[],
                    input=data, capture_output=True, timeout=8)
    assert result.returncode == 0 and not result.stderr, (args[0], result.returncode)
    frame = json.loads(result.stdout)
    assert frame["ok"]
    return frame["data"]


def other_user(expect_denied):
    pid = os.fork()
    if pid == 0:
        os.setgroups([])
        os.setgid(1001)
        os.setuid(1001)
        with socket.socket(socket.AF_UNIX) as peer:
            peer.settimeout(3)
            try:
                peer.connect(str(channel))
            except PermissionError:
                os._exit(0 if expect_denied else 1)
            if expect_denied:
                os._exit(1)
            try:
                peer.sendall(bytes([1, 1]))
                peer.shutdown(socket.SHUT_WR)
                reply = peer.recv(4096)
            except (BrokenPipeError, ConnectionResetError):
                reply = b""
            os._exit(int(bool(reply)))
    assert os.waitpid(pid, 0)[1] == 0


if first:
    run(lab, "install", "--user", "--yes")
    credential = home / "test-unlock"
    credential.write_text(secrets.token_hex(24))
    credential.chmod(0o600)
    os.chown(credential, 1000, 1000)
    run(installed, "profiles", "import", "--passphrase-file", credential, "--stdin",
        data=b"http://127.0.0.1:10809")
    credential.unlink()
    previous.write_text(boot + hashlib.sha256(vault.read_bytes()).hexdigest())
else:
    old_boot, digest = previous.read_text().splitlines()
    assert boot.strip() != old_boot and channel.is_socket()
    assert hashlib.sha256(vault.read_bytes()).hexdigest() == digest
    run(installed, "engines", "verify")

child = sp.Popen([installed, "daemon", "run"], user=1000, group=1000, extra_groups=[],
                 stdin=sp.DEVNULL, stdout=sp.DEVNULL, stderr=sp.DEVNULL)
for _ in range(100):
    if child.poll() is not None:
        raise RuntimeError("Daemon failed to start")
    if channel.is_socket():
        try:
            if run(installed, "service", "status")["running"]:
                break
        except AssertionError:
            pass
    time.sleep(.05)
else:
    raise RuntimeError("Daemon readiness timeout")
assert run(installed, "status")["state"] == "Disconnected"
if first:
    other_user(True)
    # Force access to the socket in this disposable guest to exercise
    # SO_PEERCRED independently of the directory and socket modes.
    paths = [home, home / ".local", home / ".local/share", directory, channel]
    saved = [p.stat().st_mode & 0o777 for p in paths]
    try:
        for p in paths:
            p.chmod(0o622 if p == channel else 0o711)
        other_user(False)
    finally:
        for p, mode in zip(paths, saved):
            p.chmod(mode)
    assert run(installed, "service", "status")["running"]
    print("PASS cross-account directory permissions and independent daemon peer rejection")
    os.sync()
else:
    child.terminate()
    assert child.wait(timeout=6) == 0
    run(lab, "uninstall", "--user", "--yes")
    assert hashlib.sha256(vault.read_bytes()).hexdigest() == digest
    print("PASS new guest boot, preserved vault, stale socket replacement, idle service and uninstall")
