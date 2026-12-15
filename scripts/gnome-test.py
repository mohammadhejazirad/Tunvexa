"""Private dconf and session bus only. The caller supplies its disposable daemon."""
from pathlib import Path
import http.client
import ssl
import os
import subprocess as sp
import sys
import tempfile
import time


def exercise(binary, workspace, port, socks, origin, cert):
    assert os.environ["HOME"] == os.environ["XDG_RUNTIME_DIR"]
    assert os.environ["DBUS_SESSION_BUS_ADDRESS"].startswith("unix:")
    args = [binary, "--data-dir", workspace, "--json", "proxy"]

    def dconf(action, name="", *rest):
        return sp.check_output(["/usr/bin/dconf", action, "/system/proxy/" + name, *rest],
                               timeout=4, text=True).strip()

    def check(code, *words):
        res = sp.run([*args, *words], timeout=15, capture_output=True)
        assert res.returncode == code, res

    assert not dconf("dump")
    check(4, "gnome")
    check(2, "gnome", "--yes", "--portable")
    dconf("write", "http/use-authentication", "true")
    check(7, "gnome", "--yes")
    dconf("reset", "http/use-authentication")
    dconf("write", "ignore-hosts", "['localhost', 'example.invalid']")
    for trial in ("interrupt", "kill", "conflict"):
        if trial == "kill":
            dconf("write", "mode", "'none'")
        before = dconf("dump")
        with sp.Popen([*args, "gnome", "--yes"], stdout=sp.PIPE, stderr=sp.PIPE) as runner:
            try:
                for _ in range(100):
                    if runner.poll() is not None:
                        raise RuntimeError(runner.communicate())
                    if dconf("read", "mode") == "'manual'":
                        break
                    time.sleep(.05)
                else:
                    raise TimeoutError("Missing GNOME proxy")
                for proto in ("http", "https", "socks"):
                    assert dconf("read", proto+"/host") == "'127.0.0.1'"
                    assert dconf("read", proto+"/port") == (socks if proto == "socks" else port)
                # Use the read-back proxy and a certificate valid only for the private origin.
                endpoint = dconf("read", "https/host").strip("'")
                client = http.client.HTTPSConnection(endpoint, int(dconf("read", "https/port")),
                                                     timeout=4, context=ssl.create_default_context(cafile=cert))
                try:
                    client.set_tunnel("origin.invalid", int(origin))
                    client.request("HEAD", "/ready")
                    assert client.getresponse().status == 204
                finally:
                    client.close()
                if trial == "conflict":
                    dconf("write", "http/host", "'other.invalid'")
                if trial == "kill":
                    runner.kill()
                else:
                    runner.terminate()
                out, err = runner.communicate(timeout=18)
                assert not err, err
                if trial == "kill":
                    assert runner.returncode == -9
                    check(0, "gnome-restore", "--yes")
                elif trial == "conflict":
                    assert runner.returncode == 7
                    assert dconf("read", "http/host") == "'other.invalid'"
                    dconf("reset", "http/host")
                    check(0, "gnome-restore", "--yes")
                else:
                    assert runner.returncode == 0, out
                assert dconf("dump") == before
            finally:
                if runner.poll() is None:
                    runner.kill()
        print("PASS isolated GNOME proxy", trial)


if __name__ == "__main__":
    if not __debug__ or not os.getuid():
        sys.exit("Run unprivileged with assertions enabled")
    if len(sys.argv) == 7:
        with tempfile.TemporaryDirectory() as home:
            sp.run(["/usr/bin/dbus-run-session", "--", sys.executable, Path(__file__).absolute(),
                    "--private", *sys.argv[1:]], check=True, timeout=100,
                   env=dict(PATH="/usr/bin:/bin", HOME=home, XDG_RUNTIME_DIR=home,
                            XDG_CURRENT_DESKTOP="GNOME", LANG="C"))
    elif len(sys.argv) == 8 and sys.argv[1] == "--private":
        exercise(*sys.argv[2:])
    else:
        sys.exit("Run through scripts/cli-test.py with TVX_GNOME_TEST=1")
