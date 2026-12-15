"""Loopback-only CLI test with a real upstream proxy and TLS origin."""
import base64
import hashlib
import http.server
import json
import os
from pathlib import Path
import secrets
import signal
import socket
import ssl
import subprocess
import sys
import tempfile
import threading
import time

EXPECTED = "3ff581e904df6c36f2fa55669fb0fe48a8c8f19f3e88e926081bd6e944f8fa8e"
HOST = "127.0.0.1"
body = secrets.token_bytes(32768)


class Handler(http.server.BaseHTTPRequestHandler):
    def do_HEAD(self):
        self.send_response(204)
        self.end_headers()

    def do_GET(self):
        if self.path.startswith("/subscription?"):
            if self.headers.get("If-None-Match") == "first":
                self.send_response(304)
                self.send_header("Subscription-Userinfo", "download=47")
                self.end_headers()
                return
            self.send_response(200)
            self.send_header("ETag", "first")
            self.send_header("Subscription-Userinfo", "total=100; upload=0")
            self.end_headers()
            self.wfile.write(self.server.feed)
            return
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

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
                    "-days", "1", "-keyout", key, "-out", cert],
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
        members = call("profiles", "list", "--group", "Team")
        assert len(members) == 1 and members[0]["groups"] == ["Office", "Team"]
        assert call("profiles", "test", members[0]["id"], "--probe", url, "--http-port",
                    str(http_port), "--socks-port", str(socks))["state"] == "Disconnected"
        local = call("profiles", "clone", identifier, "--name", "Batch second")["id"]
        call("profiles", "group", local, "--name", "Team")
        samples = call("profiles", "batch", "--group", "Team", "--probe", url)
        assert [s["profile_id"] for s in samples] == [members[0]["id"], local]
        assert all(s["verified_at"] and s["timings"]["http_connect"]["tls_us"] > 0 for s in samples)
        call("profiles", "delete", local, "--yes")
        print("PASS concurrent authenticated probes of subscription and local profiles")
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
        process = subprocess.Popen(daemon_args, env=env, stdout=subprocess.PIPE,
                                   stderr=subprocess.PIPE, start_new_session=True)
        for _ in range(50):
            if call("service", "status")["running"]:
                break
            time.sleep(.1)
        else:
            raise TimeoutError("Daemon failed to start")
        assert call("connect", "--profile", identifier, "--mode", "proxy", "--daemon",
                    "--auto-reconnect", "--probe", url, "--http-port", str(http_port),
                    "--socks-port", str(socks))["state"] == "Validating"

        def connected(previous=None):
            for _ in range(100):
                session = call("status")
                if session["state"] == "Connected" and session["connected_at"] != previous:
                    assert session["daemon"] and session["profile_id"] == identifier
                    return session["connected_at"]
                time.sleep(.1)
            raise TimeoutError("Daemon did not reverify both listeners")

        first = connected()
        assert call("reconnect")["state"] == "Reconnecting"
        second = connected(first)
        children = {int(pid) for source in Path(f"/proc/{process.pid}/task").glob("*/children")
                    for pid in source.read_text().split()}
        assert len(children) == 1
        os.kill(children.pop(), signal.SIGKILL)
        connected(second)
        assert call("doctor", "--check-network", "--probe", url)["network_check"]
        assert call("disconnect")["state"] == "Disconnecting"
        for _ in range(50):
            if call("status")["state"] == "Disconnected":
                break
            time.sleep(.1)
        else:
            raise TimeoutError("Daemon did not return to idle")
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
    with tempfile.TemporaryDirectory() as tmp:
        run(Path(sys.argv[1]).absolute(), Path(tmp))
