"""Measure an internal Linux build. No distribution or signing."""
from hashlib import sha256
from pathlib import Path
import gzip
import json
import os
import pty
import select
import subprocess
import sys
import tarfile
import tempfile
import termios
import time
import fcntl
import struct

out = Path(sys.argv[1]).absolute()
files = {
    "tunvexa": out / "tunvexa",
    "tunvexa-core": out / "tunvexa-core",
    "THIRD_PARTY_NOTICES.md": out / "THIRD_PARTY_NOTICES.md",
    "sbom.cdx.json": out / "sbom.cdx.json",
    "LICENSE": Path("LICENSE"),
    "NOTICE": Path("NOTICE"),
    "README.md": Path("README.md"),
    "README.fa.md": Path("README.fa.md"),
    "GPL-3.0.txt": Path("docs/licenses/GPL-3.0.txt"),
}
sizes = {name: path.stat().st_size for name, path in files.items()}
base = sum(sizes.values())
package = out / "internal-linux-amd64.tar.gz"
with package.open("wb") as stream:
    with gzip.GzipFile(filename="", mode="wb", fileobj=stream, mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w") as archive:
            for name, path in files.items():
                entry = tarfile.TarInfo(name)
                entry.size = sizes[name]
                entry.mode = 0o700 if name.startswith("tunvexa") else 0o600
                with path.open("rb") as source:
                    archive.addfile(entry, source)
size = package.stat().st_size
report = {"files": sizes, "base": base, "archive": size,
          "archive_sha256": sha256(package.read_bytes()).hexdigest(),
          "archive_plus_extracted": size + base}
with tempfile.TemporaryDirectory() as tmp:
    with tarfile.open(package) as archive:
        archive.extractall(path=tmp, filter="data")
    # Extraction writes these final files directly without staging copies.
    # st_blocks is expressed in 512-byte units even on a 4-KiB filesystem.
    report["extracted_allocated_bytes"] = sum((Path(tmp) / name).stat().st_blocks * 512 for name in files)
    report["archive_allocated_bytes"] = package.stat().st_blocks * 512
    report["peak_payload_allocated_bytes"] = report["archive_allocated_bytes"] + report["extracted_allocated_bytes"]
    binary = Path(tmp) / "tunvexa"
    result = subprocess.run([binary, "engines", "verify", "--json"], capture_output=True, check=True)
    assert json.loads(result.stdout)["ok"]
    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 28, 100, 0, 0))
    start = time.monotonic()
    p = subprocess.Popen([binary, "--data-dir", Path(tmp) / "workspace"],
                         stdin=slave, stdout=slave, stderr=slave, start_new_session=True,
                         env=dict(os.environ, TERM="xterm-256color"))
    try:
        captured = b""
        while b"TUNVEXA" not in captured:
            if time.monotonic() - start > 5:
                raise TimeoutError("dashboard did not render")
            if select.select([master], [], [], 0.1)[0]:
                captured += os.read(master, 16384)
        report["first_frame_ms"] = round((time.monotonic()-start)*1000, 2)
        time.sleep(1)

        def sample():
            values = Path(f"/proc/{p.pid}/stat").read_text().split()
            cpu = (int(values[13])+int(values[14])) / os.sysconf("SC_CLK_TCK")
            rss = int(values[23])*os.sysconf("SC_PAGE_SIZE")
            return time.monotonic(), cpu, rss

        before = sample()
        time.sleep(10)
        after = sample()
        report["idle_cpu_pct"] = round(100*(after[1]-before[1])/(after[0]-before[0]), 3)
        report["idle_rss_bytes"] = after[2]
        # Time actual keyboard-driven page transitions. Wait for a distinctive
        # body label in the PTY stream, not just keyboard input echo.
        durations = []
        for key, pattern in [(b"?", b"Shift+Tab"), (b"1", b"Welcome")] * 20:
            while select.select([master], [], [], 0.01)[0]:
                os.read(master, 16384)
            start = time.monotonic()
            os.write(master, key)
            captured = b""
            while pattern not in captured:
                if time.monotonic() - start > 2:
                    raise TimeoutError("page transition did not render")
                if select.select([master], [], [], 0.05)[0]:
                    captured += os.read(master, 16384)
            durations.append(time.monotonic() - start)
        report["page_switch_samples"] = len(durations)
        report["page_switch_p95_ms"] = round(1000 * sorted(durations)[37], 2)
        os.write(master, b"q")
        assert p.wait(timeout=5) == 0
    finally:
        if p.poll() is None:
            p.kill()
            p.wait()
        os.close(slave)
        os.close(master)
print(json.dumps(report, indent=2))
if max(base, size) > 50_000_000:
    sys.exit("Base size limit exceeded")
