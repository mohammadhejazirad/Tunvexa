"""Linux terminal handoff test. Uses only Python's standard library."""
import fcntl
import os
import pty
import select
import struct
import subprocess
import sys
import tempfile
import termios
import time

def run(binary, data, rows, cols):
    home = data + "-home"
    os.mkdir(home, 0o700)
    master, slave = pty.openpty()
    def resize(y, x):
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", y, x, 0, 0))
    resize(rows, cols)
    before = termios.tcgetattr(slave)
    child = subprocess.Popen([binary, "--ascii", "--no-color", "--portable", "--data-dir", data],
                             stdin=slave, stdout=slave, stderr=slave,
                             env=dict(os.environ, HOME=home, TERM="xterm-256color"), start_new_session=True)
    def expect(pattern, key):
        captured = b""
        until = time.monotonic() + 6
        while pattern not in captured:
            if time.monotonic() >= until or child.poll() is not None:
                raise RuntimeError(f"Missing {pattern!r} in {captured[-400:]!r}")
            if select.select([master], [], [], 0.1)[0]:
                captured += os.read(master, 16384)
        if key:
            os.write(master, key)
    try:
        expect(b"TUNVEXA", b"d")
        expect(b"Doctor and portable setup", b"\r")
        expect(b"Prepare this portable workspace", b"\r")
        expect(b"TUNVEXA", b"")
        resize(28, 100)
        child.send_signal(__import__("signal").SIGWINCH)
        time.sleep(0.15)
        os.write(master, b"d")
        expect(b"Doctor and portable setup", b"\x03")
        expect(b"TUNVEXA", b"d")
        expect(b"Doctor and portable setup", b"i")
        expect(b"Install user proxy files", b"y")
        expect(b"TUNVEXA", b"q")
        installed = os.path.join(home, ".local/lib/tunvexa/tunvexa")
        subprocess.run([installed, "engines", "verify"], check=True, env=dict(HOME=home))
        assert child.wait(timeout=5) == 0
        assert before == termios.tcgetattr(slave), "termios leaked"
        assert os.path.isfile(os.path.join(data,"vault.lock")), "setup failed"
        print(f"PASS {cols}x{rows} setup, resize, Ctrl+C, confirmed installation and terminal restore")
    finally:
        if child.poll() is None:
            child.kill()
            child.wait()
        os.close(slave)
        os.close(master)

if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as directory:
        for cols, rows in [(60,16), (80,24), (100,28), (120,32)]:
            run(sys.argv[1], os.path.join(directory, str(cols)), rows, cols)
