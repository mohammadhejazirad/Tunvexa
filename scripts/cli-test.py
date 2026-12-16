"""Loopback-only CLI test with a real upstream proxy and TLS origin."""
import base64
import hashlib
import http.client
import http.server
import json
import os
from pathlib import Path
import pty
import secrets
import select
import signal
import socket
import ssl
import subprocess
import sys
import tempfile
import termios
import threading
import time

EXPECTED = "916428eb40cb11f5eec2b04ae8e0922c8286a80fb8f6dc3590750e3f1073dc03"
HOST = "127.0.0.1"
body = secrets.token_bytes(32768)
large = secrets.token_bytes(2 ** 20)


class Handler(http.server.BaseHTTPRequestHandler):
    def do_HEAD(self):
        self.send_response(204)
        self.end_headers()

    def do_GET(self):
        if self.path.startswith("/rotated?"):
            if self.headers.get("If-None-Match") == "rotated":
                self.send_response(304)
                self.end_headers()
                return
            if self.headers.get("If-None-Match") or self.headers.get("If-Modified-Since"):
                self.send_error(400)
                return
            self.send_response(200)
            self.send_header("ETag", "rotated")
            self.send_header("Subscription-Userinfo", "total=200")
            self.end_headers()
            self.wfile.write(self.server.feed)
            return
        if self.path.startswith("/subscription?"):
            if self.headers.get("If-None-Match") == "first":
                self.send_response(304)
                self.send_header("Subscription-Userinfo", "download=47")
                self.end_headers()
                return
            self.send_response(200)
            self.send_header("ETag", "first")
            self.send_header("Last-Modified", "Tue, 01 Dec 2026 12:00:00 GMT")
            self.send_header("Subscription-Userinfo", "total=100; upload=0")
            self.end_headers()
            self.wfile.write(self.server.feed)
            return
        self.send_response(200)
        payload = large if self.path == "/bulk" else body
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, *args):
        pass


def free_ports():
    sockets = [socket.socket() for _ in range(3)]
    try:
        for sock in sockets:
            sock.bind((HOST, 0))
        return [s.getsockname()[1] for s in sockets]
    finally:
        for sock in sockets:
            sock.close()


def run(binary, directory):
    server = binary.with_name("lab-server")
    assert hashlib.sha256(server.read_bytes()).hexdigest() == EXPECTED
    cert, key = directory / "cert.pem", directory / "key.pem"
    subprocess.run(["openssl", "req", "-x509", "-nodes", "-newkey", "rsa:2048",
                    "-subj", "/CN=localhost", "-addext", "subjectAltName=IP:127.0.0.1,DNS:origin.invalid",
                    "-days", "3", "-keyout", key, "-out", cert],
                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=True)
    env = dict(os.environ, SSL_CERT_FILE=str(cert))
    origin = http.server.ThreadingHTTPServer((HOST, 0), Handler)
    tls = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    tls.load_cert_chain(cert, key)
    origin.socket = tls.wrap_socket(origin.socket, server_side=True)
    threading.Thread(target=origin.serve_forever, daemon=True).start()
    remote_port, socks, http_port = free_ports()
    password = secrets.token_urlsafe(24)
    remote = {"inbounds": [{"type": "http", "listen": HOST, "listen_port": remote_port,
                            "users": [{"username": "lab", "password": password}]}],
              "dns": {"servers": [{"type": "hosts", "tag": "lab-hosts",
                                  "predefined": {"origin.invalid": HOST}}]},
              "outbounds": [{"type": "direct", "domain_resolver": "lab-hosts"}]}
    peer = subprocess.Popen([server, "run", "-c", "stdin"], cwd=directory, stdin=subprocess.PIPE,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    peer.stdin.write(json.dumps(remote).encode())
    peer.stdin.close()
    process = None
    try:
        passfile = directory / "passphrase"
        passfile.write_text(secrets.token_hex(24))
        passfile.chmod(0o600)
        args = [binary, "--non-interactive", "--data-dir", directory / "storage",
                "--portable", "--passphrase-file", passfile]

        def call(*words, data=b""):
            result = subprocess.run([*args, "--json", *words], input=data, capture_output=True,
                                    timeout=10, env=env)
            assert result.returncode == 0, (words[0], result.returncode)
            assert not result.stderr and password.encode() not in result.stdout
            response = json.loads(result.stdout)
            assert response["ok"] and response["schema_version"] == 1
            return response["data"]

        uri = f"http://lab:{password}@{HOST}:{remote_port}#Lab".encode()
        assert call("profiles", "import", "--stdin", data=uri)["added"] == 1
        identifier = call("profiles", "list")[0]["id"]
        url = f"https://origin.invalid:{origin.server_port}/ready"
        origin.feed = f"""proxies:
  - name: Local
    type: http
    server: {HOST}
    port: {remote_port}
    username: lab
    password: "{password}"
proxy-groups:
  - name: Team
    type: select
    proxies:
      - Local
""".encode()
        feed = f"https://127.0.0.1:{origin.server_port}/subscription?token={password}".encode()
        diff = call("subs", "add", "--name", "Office", "--stdin", "--direct", "--allow-private",
                    "--yes", "--format", "clash", "--group", "Office", "--interval", "6h", "--timeout", "8s", data=feed)
        sid = diff["source_id"]
        assert diff["added"] == 1
        meta = call("subs", "show", sid)
        assert meta["private_source"] and meta["interval_seconds"] == 21600 and meta["timeout_seconds"] == 8
        assert meta["quota"] == {"total": 100, "upload": 0}
        assert call("subs", "refresh", sid, "--direct", "--dry-run")["unchanged"]
        assert call("subs", "show", sid) == meta
        assert call("subs", "refresh", sid, "--direct")["unchanged"]
        assert call("subs", "show", sid)["quota"] == {"total": 100, "upload": 0, "download": 47}
        previous = call("profiles", "list", "--group", "Team")[0]["id"]
        vault = directory / "storage/profiles.vault"
        snapshot = vault.read_bytes()
        new_url = feed.replace(b"/subscription?", b"/rotated?") + b"-new"
        rotate = ("subs", "rotate", sid, "--stdin", "--direct")
        for candidate in (feed, feed.replace(b"127.0.0.1", b"127.0.0.2"),
                          feed.replace(b"/subscription?", b"/bad?")):
            failure = subprocess.run([*args, "--json", *rotate, "--yes"], input=candidate,
                                     capture_output=True, timeout=10, env=env)
            assert failure.returncode and not failure.stderr and password.encode() not in failure.stdout
            assert not json.loads(failure.stdout)["ok"] and vault.read_bytes() == snapshot
        assert call(*rotate, "--dry-run", data=new_url)["dry_run"]
        assert vault.read_bytes() == snapshot
        assert call(*rotate, "--yes", data=new_url)["source_id"] == sid
        assert call("subs", "show", sid)["quota"] == {"total": 200}
        assert call("subs", "refresh", sid, "--direct")["unchanged"]
        assert password.encode() not in vault.read_bytes()
        members = call("profiles", "list", "--group", "Team")
        assert members[0]["id"] == previous
        print("PASS HTTPS URL rotation, validator isolation, rollback, private address pin and stable IDs")
        # Rotate back from the actual terminal. Retain no terminal contents on failure.
        master, slave = pty.openpty()
        try:
            termios.tcsetwinsize(slave, (30, 110))
            dashboard = subprocess.Popen([binary, "--ascii", "--no-color", "--portable",
                                          "--data-dir", directory / "storage", "--passphrase-file", passfile],
                                         stdin=slave, stdout=slave, stderr=slave, start_new_session=True,
                                         env=dict(env, TERM="xterm-256color"))
            try:
                for prompt, keys in [(b"Open Profiles to select", b"3"), (b"Change URL", b"e"),
                                     (b"Type CHANGE", b"CHANGE\r"), (b"New HTTPS URL", feed + b"\r"),
                                     (b"URL updated", b"q")]:
                    captured = bytearray()
                    deadline = time.monotonic() + 8
                    while prompt not in captured:
                        if dashboard.poll() is not None or time.monotonic() > deadline or len(captured) > 1 << 20:
                            raise RuntimeError("Missing subscription prompt " + prompt.decode())
                        if select.select([master], [], [], .1)[0]:
                            captured.extend(os.read(master, 16384))
                        assert password.encode() not in captured and b"/subscription?" not in captured
                    os.write(master, keys)
                assert dashboard.wait(timeout=5) == 0
            finally:
                if dashboard.poll() is None:
                    dashboard.kill()
                dashboard.wait(timeout=5)
        finally:
            os.close(slave)
            os.close(master)
        assert call("subs", "show", sid)["quota"] == {"total": 100, "upload": 0}
        assert call("profiles", "list", "--group", "Team")[0]["id"] == previous
        print("PASS terminal confirmation, masked URL replacement and persisted source")

        assert len(members) == 1 and members[0]["groups"] == ["Office", "Team"]
        assert call("profiles", "test", members[0]["id"], "--probe", url, "--http-port",
                    str(http_port), "--socks-port", str(socks))["state"] == "Disconnected"
        ids = [members[0]["id"]]
        for i in range(3):
            local = call("profiles", "clone", identifier, "--name", f"Batch local {i}")["id"]
            call("profiles", "group", local, "--name", "Team")
            ids.append(local)
        rounds = int(os.environ.get("TVX_BATCH_ROUNDS", "10"))
        assert 10 <= rounds <= 250
        for _ in range(rounds):
            samples = call("profiles", "batch", "--group", "Team", "--probe", url)
            assert [s["profile_id"] for s in samples] == ids
            for sample in samples:
                if "error" in sample:
                    raise RuntimeError("Batch probe failed", sample["error"])
                assert sample["verified_at"]
                for name in ("socks5", "http_connect"):
                    assert sample["timings"][name]["tls_us"] > 0
        for local in ids[1:]:
            call("profiles", "delete", local, "--yes")
        print(f"PASS {rounds} four-profile batches with authenticated SOCKS5 and HTTP probes")
        call("subs", "remove", sid, "--yes")
        assert call("subs", "list") == []
        assert len(call("profiles", "list")) == 1
        print("PASS CLI trusted private HTTPS, ETag, schedule, dry run, quota, redaction and removal")
        call("connect", identifier, "--mode", "proxy", "--dry-run")
        xray = {"outbounds": [{"protocol": "http", "settings": {"servers": [
            {"address": HOST, "port": remote_port, "users": [{"user": "lab", "pass": password}]}
        ]}}]}
        native = {"outbounds": [{"type": "http", "server": HOST, "server_port": remote_port,
                                 "username": "lab", "password": password}]}
        for fmt, data in [("base64", base64.urlsafe_b64encode(uri).rstrip(b"=")),
                          ("xray", json.dumps(xray).encode()), ("sing-box", json.dumps(native).encode())]:
            call("profiles", "edit", identifier, "--stdin", "--format", fmt, "--yes", data=data)
            assert call("profiles", "test", identifier, "--probe", url, "--http-port",
                        str(http_port), "--socks-port", str(socks))["state"] == "Disconnected"
        print("PASS HTTPS Clash select group, Base64, Xray JSON and sing-box JSON to live HTTP upstream")
        trial = call("profiles", "test", identifier, "--probe", url, "--http-port", str(http_port),
                     "--socks-port", str(socks))
        assert trial["state"] == "Disconnected" and trial["dual_https_probe_ms"] >= 0
        process = subprocess.Popen([*args, "--json", "run", "--profile", identifier, "--probe", url,
                                    "--http-port", str(http_port), "--socks-port", str(socks)],
                                   env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        for _ in range(60):
            if process.poll() is not None:
                raise RuntimeError("Proxy stopped before verification")
            if call("status")["state"] == "Connected":
                break
            time.sleep(0.1)
        else:
            raise TimeoutError("Proxy never reached Connected")
        report = call("doctor", "--check-network", "--probe", url)
        for timings in (trial["timings"], report["network_check"]):
            for path in ("socks5", "http_connect"):
                sample = timings[path]
                assert sample["listener_tcp_us"] >= 0 and sample["tls_us"] > 0
                assert sample["request_to_first_byte_us"] >= 0
                assert sample["total_us"] >= sum(v for k, v in sample.items() if k != "total_us")
        assert "connected_at" in call("status")
        print("PASS dual listener TCP, TLS and request timings via profiles test and doctor")
        client = """
import http.client, os, sys, urllib.parse
proxy = urllib.parse.urlsplit(os.environ['HTTPS_PROXY'])
assert os.environ['ALL_PROXY'].startswith('socks5h://127.0.0.1:')
assert sys.argv[2] == 'literal; argument'
conn = http.client.HTTPSConnection(proxy.hostname, proxy.port, timeout=4)
conn.set_tunnel("127.0.0.1", int(sys.argv[1]))
conn.request("GET", "/payload")
sys.stdout.buffer.write(conn.getresponse().read())
"""
        response = subprocess.run([*args, "exec", "--", sys.executable, "-c", client,
                                   str(origin.server_port), "literal; argument"],
                                  capture_output=True, timeout=8, env=env, check=True)
        assert response.stdout == body

        def rss(pid):
            return int(Path(f"/proc/{pid}/statm").read_text().split()[1]) * os.sysconf("SC_PAGE_SIZE")

        children = {int(pid) for source in Path(f"/proc/{process.pid}/task").glob("*/children")
                    for pid in source.read_text().split()}
        assert len(children) == 1
        print(f"Active sample bytes / controller {rss(process.pid)} / worker {rss(children.pop())}")
        assert call("disconnect")["state"] == "Disconnecting"
        output, diagnostics = process.communicate(timeout=6)
        assert process.returncode == 0 and not diagnostics and password.encode() not in output
        assert json.loads(output.splitlines()[-1])["data"]["state"] == "Disconnected"
        assert call("status")["state"] == "Disconnected"
        print("PASS CLI import, dry run, remote hostname, foreground, exec, 32768-byte payload and disconnect")

        auth = directory / "auth"
        secret = secrets.token_urlsafe(27)
        auth.write_text("testuser\n" + secret + "\n")
        auth.chmod(0o600)
        for host in ("127.0.0.1", "::1"):
            process = subprocess.Popen([*args, "--json", "run", "--profile", identifier,
                                        "--probe", url, "--listen", host, "--mixed-port", str(socks),
                                        "--auth-file", auth], env=env, stdout=subprocess.PIPE,
                                       stderr=subprocess.PIPE)
            for _ in range(60):
                if process.poll() is not None:
                    raise RuntimeError("Mixed listener failed")
                st = call("status")
                if st["state"] == "Connected":
                    assert st["ports"]["mixed"] and st["ports"]["authenticated"]
                    break
                time.sleep(.1)
            else:
                raise TimeoutError("Mixed listener verification")
            with socket.create_connection((host, socks), timeout=3) as c:
                c.sendall(b"\x05\x01\x00")
                assert c.recv(2) == b"\x05\xff"
            with socket.create_connection((host, socks), timeout=3) as c:
                c.sendall(b"CONNECT origin.invalid:443 HTTP/1.1\r\nHost: origin.invalid\r\n\r\n")
                assert b" 407 " in c.recv(128)
            call("disconnect")
            out, err = process.communicate(timeout=6)
            assert process.returncode == 0 and not err and secret.encode() not in out
        print("PASS authenticated mixed IPv4 and IPv6 loopback, anonymous SOCKS and HTTP refused")
        daemon_args = [binary, "--data-dir", directory / "storage", "daemon", "run"]
        control = directory / "storage/foreground.sock"

        def start_idle(prior=None):
            nonlocal process
            process = subprocess.Popen(daemon_args, env=env, stdout=subprocess.PIPE,
                                       stderr=subprocess.PIPE, start_new_session=True)
            for _ in range(50):
                if process.poll() is not None:
                    raise RuntimeError("Daemon exited during startup")
                try:
                    meta = control.lstat()
                except FileNotFoundError:
                    time.sleep(.05)
                    continue
                if (meta.st_mode & 0o777 == 0o600 and meta.st_ctime_ns != prior
                        and call("service", "status")["running"]):
                    idle = call("status")
                    assert idle["daemon"] and idle["state"] == "Disconnected"
                    assert not idle["profile_id"] and "connected_at" not in idle
                    return
                time.sleep(.1)
            raise TimeoutError("Daemon failed to start")

        def request():
            assert call("connect", "--profile", identifier, "--mode", "proxy", "--daemon",
                        "--auto-reconnect", "--probe", url, "--http-port", str(http_port),
                        "--socks-port", str(socks))["state"] == "Validating"

        start_idle()
        # The daemon accepts a request before it knows whether upstream
        # authentication and the two HTTPS probes will succeed.
        bad = f"http://lab:{secrets.token_urlsafe(18)}@{HOST}:{remote_port}#Rejected".encode()
        assert call("profiles", "import", "--stdin", data=bad)["added"] == 1
        bad_id = call("profiles", "list", "--search", "Rejected")[0]["id"]
        assert call("connect", "--daemon", "--profile", bad_id, "--probe", url,
                    "--http-port", str(http_port), "--socks-port", str(socks))["state"] == "Validating"
        for _ in range(160):
            if call("status")["state"] == "Failed":
                break
            time.sleep(.1)
        else:
            raise TimeoutError("Bad upstream credentials did not fail")
        prefs = call("settings", "show")
        assert prefs["connection_intent"] == "stop" and prefs.get("last_success") != bad_id
        print("PASS rejected upstream credentials never authorize automatic restore")
        requested = time.monotonic()
        request()

        def connected(previous=None):
            for _ in range(100):
                session = call("status")
                if session["state"] == "Connected" and session["connected_at"] != previous:
                    assert session["daemon"] and session["profile_id"] == identifier
                    return session["connected_at"]
                time.sleep(.1)
            raise TimeoutError("Daemon did not reverify both listeners")

        first = connected()
        print(f"Managed connection with vault unlock and polling: {(time.monotonic()-requested)*1000:.2f} ms")
        prefs = call("settings", "show")
        assert prefs["connection_intent"] == "allow" and prefs["last_success"] == identifier
        assert call("reconnect")["state"] == "Reconnecting"
        second = connected(first)

        def worker():
            ids = {int(pid) for source in Path(f"/proc/{process.pid}/task").glob("*/children")
                   for pid in source.read_text().split()}
            assert len(ids) == 1
            return ids.pop()

        def verify_paths(timestamp):
            check = call("doctor", "--check-network", "--probe", url)["network_check"]
            for name in ("socks5", "http_connect"):
                assert check[name]["tls_us"] > 0
            status = call("status")
            assert status["daemon"] and status["state"] == "Connected"
            assert status["connected_at"] == timestamp and status["profile_id"] == identifier

        os.kill(worker(), signal.SIGKILL)
        latest = connected(second)
        duration = int(os.environ.get("TVX_SAMPLE_SECONDS", "0"))
        if duration:
            from statistics import median

            def cpu(pid):
                values = Path(f"/proc/{pid}/stat").read_text().split()
                return sum(int(x) for x in values[13:15]) / os.sysconf("SC_CLK_TCK")

            trust = ssl.create_default_context(cafile=str(cert))

            def transfer(port, username=None):
                client = http.client.HTTPSConnection(HOST, port, context=trust, timeout=6)
                headers = {}
                if username:
                    token = base64.b64encode((username + ":" + password).encode()).decode()
                    headers["Proxy-Authorization"] = "Basic " + token
                client.set_tunnel("origin.invalid", origin.server_port, headers=headers)
                try:
                    client.request("GET", "/bulk")
                    response = client.getresponse()
                    assert response.status == 200 and response.read() == large
                finally:
                    client.close()

            def speed(port, user=None):
                start = time.monotonic()
                for _ in range(8):
                    transfer(port, user)
                return 8 * len(large) / (time.monotonic() - start) / 1e6

            # Compare identical two-hop paths. The original one-hop upstream
            # sample is still useful to quantify the cost of the extra proxy.
            baseline_port = free_ports()[0]
            standard = {"inbounds": [{"type": "http", "listen": HOST, "listen_port": baseline_port}],
                        "outbounds": [{"type": "http", "server": HOST, "server_port": remote_port,
                                       "username": "lab", "password": password}]}
            baseline = subprocess.Popen([server, "run", "-c", "stdin"], cwd=directory,
                                        stdin=subprocess.PIPE, stdout=subprocess.DEVNULL,
                                        stderr=subprocess.DEVNULL)
            try:
                baseline.stdin.write(json.dumps(standard).encode())
                baseline.stdin.close()
                for _ in range(50):
                    if baseline.poll() is not None:
                        raise RuntimeError("Reference server stopped")
                    try:
                        with socket.create_connection((HOST, baseline_port), timeout=.5):
                            break
                    except ConnectionRefusedError:
                        time.sleep(.05)
                else:
                    raise TimeoutError("Reference server did not start")
                paths = [(remote_port, "lab"), (baseline_port, None), (http_port, None)]
                rates = [[], [], []]
                for port, user in paths:
                    transfer(port, user)
                for i in range(12):
                    # Rotate path order to distribute scheduling and warm cache effects.
                    for k in range(3):
                        j = (i+k) % 3
                        rates[j].append(speed(*paths[j]))
                single, stock, managed = map(median, rates)
                print(f"Median HTTPS MB/s one-hop={single:.2f} upstream-core={stock:.2f} "
                      f"managed={managed:.2f} overhead={100*(1-managed/stock):.2f}%", flush=True)
                print("HTTPS MB/s samples", [[round(num, 2) for num in path] for path in rates], flush=True)
            finally:
                baseline.terminate()
                try:
                    baseline.wait(timeout=4)
                except subprocess.TimeoutExpired:
                    baseline.kill()
                    baseline.wait()
            started = time.monotonic()
            deadline = started + duration
            restart_at = started + 1800
            attempts = 0
            while time.monotonic() < deadline:
                w = worker()
                cpus = [cpu(pid) for pid in [process.pid, w]]
                baseline = time.monotonic()
                for _ in range(30):
                    transfer(http_port)
                    assert call("status")["state"] == "Connected"
                    time.sleep(max(0, min(10, deadline-time.monotonic())))
                    if time.monotonic() >= min(deadline, restart_at):
                        break
                elapsed = time.monotonic() - baseline
                for index, pid in enumerate([process.pid, w]):
                    load = (cpu(pid)-cpus[index])*100/elapsed
                    fds = len(list(Path(f"/proc/{pid}/fd").iterdir()))
                    print(f"elapsed={time.monotonic()-started:.1f} process={index} rss={rss(pid)} "
                          f"fds={fds} cpu={load:.3f}%", flush=True)
                if time.monotonic() >= restart_at:
                    if attempts % 2:
                        os.kill(w, signal.SIGKILL)
                    else:
                        call("reconnect")
                    attempts += 1
                    latest = connected(latest)
                    restart_at += 1800
            assert time.monotonic() >= deadline
            print(f"PASS measured {duration} seconds with {attempts} scheduled restarts", flush=True)
        verify_paths(latest)
        if os.getenv("TVX_GNOME_TEST") == "1":
            subprocess.run([sys.executable, Path(__file__).with_name("gnome-test.py"),
                            binary, directory / "storage", str(http_port), str(socks), str(origin.server_port), cert], check=True)
            verify_paths(latest)
        current_worker = worker()
        # The dashboard has no passphrase or connection ownership.
        for graceful in (True, False):
            master, slave = pty.openpty()
            try:
                termios.tcsetwinsize(slave, (30, 110))
                dashboard = subprocess.Popen([binary, "--daemon", "--ascii", "--no-color",
                                              "--data-dir", directory / "storage"],
                                             stdin=slave, stdout=slave, stderr=slave,
                                             start_new_session=True, env=dict(env, TERM="xterm-256color"))
                try:
                    captured = bytearray()
                    deadline = time.monotonic() + 8
                    while b"Proxy connected - apps must use proxy" not in captured or b"DAEMON" not in captured:
                        if dashboard.poll() is not None or time.monotonic() > deadline or len(captured) > 1 << 20:
                            raise RuntimeError("Managed dashboard did not display a verified connection")
                        if select.select([master], [], [], .1)[0]:
                            captured.extend(os.read(master, 16384))
                    assert password.encode() not in captured
                    if graceful:
                        os.write(master, b"q")
                        deadline = time.monotonic() + 5
                        while b"keep the background connection" not in captured:
                            if time.monotonic() > deadline:
                                raise TimeoutError("Missing daemon exit choice")
                            if select.select([master], [], [], .1)[0]:
                                captured.extend(os.read(master, 16384))
                        os.write(master, b"\r")
                        assert dashboard.wait(timeout=5) == 0
                finally:
                    if dashboard.poll() is None:
                        dashboard.kill()
                    dashboard.wait(timeout=5)
                assert dashboard.returncode == (0 if graceful else -signal.SIGKILL)
            finally:
                os.close(slave)
                os.close(master)
            verify_paths(latest)
            assert current_worker == worker()
            print("PASS managed proxy and both HTTPS paths survived dashboard", "exit" if graceful else "SIGKILL")

        # A pidfd distinguishes the original worker from any later PID reuse.
        fd = os.pidfd_open(current_worker)
        try:
            process.kill()
            output, errors = process.communicate(timeout=6)
            assert process.returncode == -signal.SIGKILL and not output and not errors
            assert select.select([fd], [], [], 5)[0], "Worker survived daemon death"
        finally:
            os.close(fd)
        for port in (socks, http_port):
            with socket.socket() as sock:
                sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
                sock.bind((HOST, port))
                sock.listen(1)
        prior = control.lstat().st_ctime_ns
        stale = subprocess.run([*args, "--json", "service", "status"], capture_output=True,
                               timeout=4, env=env)
        assert stale.returncode == 7 and not stale.stderr and not json.loads(stale.stdout)["ok"]
        start_idle(prior)
        request()
        verify_paths(connected(latest))
        print("PASS active daemon SIGKILL, worker exit, port release, idle restart and explicit reconnection")
        assert call("disconnect")["state"] == "Disconnecting"
        for _ in range(50):
            if call("status")["state"] == "Disconnected":
                break
            time.sleep(.1)
        else:
            raise TimeoutError("Daemon did not return to idle")
        prefs = call("settings", "show")
        assert prefs["connection_intent"] == "stop" and prefs["last_success"] == identifier
        assert process.poll() is None
        process.terminate()
        out, err = process.communicate(timeout=6)
        assert process.returncode == 0 and not out and not err
        print("PASS idle daemon, owner IPC, managed connect, manual restart, worker SIGKILL recovery and disconnect")
    finally:
        for child in (peer, process):
            if child is not None and child.poll() is None:
                child.send_signal(signal.SIGTERM)
                try:
                    child.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    child.kill()
                    child.wait()
        origin.shutdown()
        origin.server_close()


if __name__ == "__main__":
    if not __debug__ or not os.geteuid():
        sys.exit("Run unprivileged with assertions enabled")
    with tempfile.TemporaryDirectory() as tmp:
        run(Path(sys.argv[1]).absolute(), Path(tmp))
