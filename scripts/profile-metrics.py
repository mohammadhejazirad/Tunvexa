"""Time profile navigation and search in a real Linux PTY with an encrypted vault."""
import fcntl
import json
import os
from pathlib import Path
import pty
import secrets
import select
import struct
import subprocess
import sys
import tempfile
import termios
import time


def measure(binary, home, count):
    env = dict(os.environ, HOME=str(home), TERM="xterm-256color")
    password = home / "unlock"
    password.write_text(secrets.token_hex(24))
    password.chmod(0o600)
    data = home / "storage"
    args = [binary, "--portable", "--data-dir", data, "--passphrase-file", password]
    labels = [f"Entry{i:05d}" for i in range(count-1)] + ["UniqueDestination"]
    # Reserved local fixtures. This test never requests a network connection.
    payload = "\n".join(f"socks5://127.0.0.1:{11000+i}#{name}" for i, name in enumerate(labels))
    start = time.monotonic()
    result = subprocess.run([*args, "--non-interactive", "--json", "profiles", "import", "--stdin"],
                            input=payload.encode(), env=env, capture_output=True, timeout=60, check=True)
    import_ms = (time.monotonic()-start)*1000
    if json.loads(result.stdout)["data"]["added"] != count:
        raise ValueError("Unexpected import count")
    master, slave = pty.openpty()
    before = termios.tcgetattr(slave)
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 28, 100, 0, 0))
    start = time.monotonic()
    p = subprocess.Popen([*args, "--ascii", "--no-color"], env=env, stdin=slave, stdout=slave,
                         stderr=slave, start_new_session=True)

    def expect(pattern, key=b""):
        since = time.monotonic()
        if key:
            os.write(master, key)
        buf = b""
        while pattern not in buf:
            if p.poll() is not None or time.monotonic()-since > 10:
                raise RuntimeError(f"Missing terminal marker {pattern!r}")
            if select.select([master], [], [], .1)[0]:
                buf = buf[-256:] + os.read(master, 16384)
        return 1000*(time.monotonic()-since)

    try:
        ready = f"{count} profiles".encode()
        expect(ready)
        unlocked_ms = (time.monotonic()-start)*1000
        def rss():
            stat = Path(f"/proc/{p.pid}/statm").read_text().split()
            return int(stat[1])*os.sysconf("SC_PAGE_SIZE")

        just_unlocked = rss()
        time.sleep(10)
        idle = rss()
        timings = {"open_list": [], "filter": [], "clear": []}
        for _ in range(20):
            timings["open_list"].append(expect(f"{count} entries".encode(), b"2"))
            expect(b"Find labels", b"/")
            expect(b"Unique", b"Unique")
            # The marker contains the untyped suffix of the last profile.
            timings["filter"].append(expect(b"UniqueDestination", b"\r"))
            timings["clear"].append(expect(ready, b"\x1b"))
        usage = {}
        for row in Path(f"/proc/{p.pid}/status").read_text().splitlines():
            if row.startswith(("VmRSS:", "VmHWM:")):
                key, value, unit = row.split()
                if unit != "kB":
                    raise ValueError("Unknown RSS unit")
                usage[key[:-1]] = int(value)*1024
        if len(usage) != 2:
            raise RuntimeError("Missing process measurements")
        os.write(master, b"q")
        if p.wait(timeout=5) or termios.tcgetattr(slave) != before:
            raise RuntimeError("Terminal restoration failed")
        return dict(profiles=count, import_ms=round(import_ms, 2), unlocked_ms=round(unlocked_ms, 2),
                    samples=20, p95_ms={k: round(sorted(v)[18], 2) for k, v in timings.items()},
                    rss_bytes=usage, just_unlocked_bytes=just_unlocked, idle_10s_bytes=idle,
                    vault_bytes=(data/"profiles.vault").stat().st_size)
    finally:
        if p.poll() is None:
            p.kill()
            p.wait()
        os.close(slave)
        os.close(master)


if __name__ == "__main__":
    if not os.geteuid():
        sys.exit("Use an unprivileged account")
    os.umask(0o077)
    for count in (100, 10000):
        with tempfile.TemporaryDirectory() as tmp:
            print(json.dumps(measure(Path(sys.argv[1]).absolute(), Path(tmp), count)))
