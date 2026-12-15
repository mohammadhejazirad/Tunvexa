"""Measure a dashboard PTY from process launch through clean shutdown."""
import fcntl
import os
from pathlib import Path
import pty
import select
import struct
import subprocess
import sys
import tempfile
import termios
import time


def measure(binary, workspace):
    report = {}
    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 28, 100, 0, 0))
    start = time.monotonic()
    p = subprocess.Popen([binary, "--data-dir", workspace],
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
    return report


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as work:
        print(measure(sys.argv[1], Path(work) / "workspace"))
