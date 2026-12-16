"""Destructive kernel tests confined to two fresh, unprivileged Linux namespaces."""
import array
import base64
import hashlib
import http.client as http_client
import http.server
import json
import os
from pathlib import Path
import secrets
import select
import signal
import socket
import ssl
import subprocess as sp
import sys
import tempfile
import threading
import time
import uuid

HERE = Path(__file__).resolve()
NS = "/proc/self/ns/net"
SOAK = int(os.environ.get("TVX_NETWORK_SECONDS", "0"))
if SOAK and not 60 <= SOAK <= 86400:
    raise ValueError("Network soak duration must be from 60 to 86400 seconds")
CLIENT, PEER = "192.0.2.1", "192.0.2.2"
# The public-address policy must be exercised without Internet access. The
# provider address belongs only to lo inside the detached server namespace.
PROVIDER = "93.184.216.34"
IP_HOSTS = ("api.ipify.org", "api6.ipify.org", "api.myip.com")
A, AAAA, DNS = "198.18.1.10", "2001:db8:1::10", "198.18.0.53"


def check(*args, **kw):
    return sp.check_output(args, timeout=8, **kw)


def until(test):
    for _ in range(120):
        result = test()
        if result:
            return result
        time.sleep(.05)
    raise RuntimeError("Readiness timeout")


def serve(root):
    class Handler(http.server.BaseHTTPRequestHandler):
        def do_HEAD(self):
            self.send_response(204)
            self.end_headers()

        def do_GET(self):
            if self.server.server_address[0] == PROVIDER:
                assert self.client_address[0] == PROVIDER
                if self.server.server_port == 443:
                    host = self.headers["Host"]
                    assert host in IP_HOSTS
                    with (root / "lookups").open("a") as f:
                        f.write(host + "\n")
                    if (root / "provider-down").exists():
                        self.send_error(503)
                        return
                    # Local provider fixtures. No public egress is measured.
                    result = {"ip": "2606:4700:4700::1111" if host == IP_HOSTS[1] else PROVIDER}
                    if host == IP_HOSTS[2]:
                        result.update(country="Germany", cc="DE")
                    self.send_response(200)
                    self.end_headers()
                    self.wfile.write(json.dumps(result).encode())
                    return
                if self.path.startswith("/replacement?"):
                    with (root / "rotations").open("a") as f:
                        f.write("replacement\n")
                self.send_response(200)
                self.end_headers()
                self.wfile.write((root / "subscription").read_bytes())
                return
            self.send_response(200)
            self.end_headers()
            self.wfile.write((root / "body").read_bytes())

        def log_message(self, *args):
            pass

    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    ctx.load_cert_chain(root / "cert", root / "key")
    for address, family in ((A, socket.AF_INET), (AAAA, socket.AF_INET6), (PROVIDER, socket.AF_INET)):
        class TCP(http.server.ThreadingHTTPServer):
            address_family = family
        server = TCP((address, 18443), Handler)
        server.socket = ctx.wrap_socket(server.socket, server_side=True)
        threading.Thread(target=server.serve_forever, daemon=True).start()

    ip_api = http.server.ThreadingHTTPServer((PROVIDER, 443), Handler)
    ip_api.socket = ctx.wrap_socket(ip_api.socket, server_side=True)
    threading.Thread(target=ip_api.serve_forever, daemon=True).start()

    def echo(family, addr, port):
        with socket.socket(family, socket.SOCK_DGRAM) as sock:
            sock.bind((addr, port))
            while True:
                data, peer = sock.recvfrom(2000)
                if port == 53:
                    if data[12:].startswith(b"\x04feed\x04test\0"):
                        name = data[12:27]
                        if name[-4:] == b"\0\x01\0\x01":
                            ip = "127.0.0.1" if (root / "rebind").exists() else PROVIDER
                            answer = data[:2] + bytes.fromhex("85800001000100000000") + name
                            answer += bytes.fromhex("c00c00010001000000000004") + socket.inet_aton(ip)
                        else:
                            answer = data[:2] + bytes.fromhex("85800001000000000000") + name
                        sock.sendto(answer, peer)
                        continue
                    if data[12:] != b"\x05probe\x04test\0\0\x01\0\x01":
                        continue
                    data = data[:2] + bytes.fromhex("81800001000100000000") + data[12:]
                    data += bytes.fromhex("c00c000100010000000a0004") + socket.inet_aton(A)
                sock.sendto(data, peer)
    for args in [(socket.AF_INET, DNS, 53), (socket.AF_INET, A, 13000),
                 (socket.AF_INET6, AAAA, 13000), (socket.AF_INET, PEER, 13000)]:
        threading.Thread(target=echo, args=args, daemon=True).start()
    (root / "ready").touch()
    signal.pause()


def datagram(host, port):
    family = socket.AF_INET6 if ":" in host else socket.AF_INET
    payload = secrets.token_bytes(128)
    if port == 53:
        payload = secrets.token_bytes(2) + bytes.fromhex("01000001000000000000")
        payload += b"\x05probe\x04test\0\0\x01\0\x01"
    with socket.socket(family, socket.SOCK_DGRAM) as sock:
        sock.settimeout(.75)
        sock.sendto(payload, (host, port))
        answer = sock.recv(2048)
        if port == 53:
            assert answer[:2] == payload[:2] and answer[-4:] == socket.inet_aton(A)
        else:
            assert answer == payload


def verify(root):
    ctx = ssl.create_default_context(cafile=str(root / "cert"))
    for host in (A, AAAA):
        with socket.create_connection((host, 18443), timeout=4) as raw:
            with ctx.wrap_socket(raw, server_hostname=host) as stream:
                stream.sendall(b"GET / HTTP/1.0\r\nHost: probe.test\r\n\r\n")
                data = stream.makefile("rb").read()
                assert data.split(b"\r\n\r\n", 1)[1] == (root / "body").read_bytes()
        with socket.socket(socket.AF_INET if host == A else socket.AF_INET6, socket.SOCK_DGRAM) as s:
            s.settimeout(3)
            payload = secrets.token_bytes(1024)
            s.sendto(payload, (host, 13000))
            assert s.recv(2048) == payload
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
        s.settimeout(3)
        query = secrets.token_bytes(2) + bytes.fromhex("01000001000000000000")
        query += b"\x05probe\x04test\0\0\x01\0\x01"
        s.sendto(query, (DNS, 53))
        answer = s.recv(512)
        assert answer[:2] == query[:2] and answer[-4:] == socket.inet_aton(A)


def stop(p):
    if p.poll() is None:
        p.terminate()
        try:
            p.wait(timeout=2)
        except sp.TimeoutExpired:
            p.kill()
            p.wait()


def openvpn(out, ns, root, start):
    tool = Path("/usr/sbin/openvpn")
    assert hashlib.sha256(tool.read_bytes()).hexdigest() == "06d101129eec1816fe2f79910c292a33da2779e06e073dbc4de295ad6dc93ff6"

    (root / "openvpn").write_bytes(tool.read_bytes())
    (root / "openvpn").chmod(0o700)

    def cert(*opts):
        check("openssl", *opts, stderr=sp.DEVNULL)

    cert("req", "-x509", "-nodes", "-newkey", "rsa:2048", "-subj", "/CN=LabCA",
         "-days", "1", "-keyout", "ca.key", "-out", "ca.crt")
    for name in ("server", "client"):
        cert("req", "-nodes", "-newkey", "rsa:2048", "-subj", "/CN=" + name,
             "-keyout", name + ".key", "-out", name + ".csr")
        (root / "extensions").write_text("basicConstraints=CA:FALSE\nkeyUsage=digitalSignature,keyEncipherment\nextendedKeyUsage=" + name + "Auth\n")
        cert("x509", "-req", "-CA", "ca.crt", "-CAkey", "ca.key", "-CAcreateserial", "-in",
             name + ".csr", "-days", "1", "-out", name + ".crt", "-extfile", "extensions")

    for proto in ["udp", "tcp-client"]:
        path = root / "server-control"
        server = start(*ns, tool, "--dev", "ovserver", "--dev-type", "tun", "--disable-dco",
                       "--proto", "udp" if proto == "udp" else "tcp-server", "--port", "15194",
                       "--server", "10.44.0.0", "255.255.255.0", "--topology", "subnet",
                       "--ca", "ca.crt", "--cert", "server.crt", "--key", "server.key", "--dh", "none",
                       "--management", path, "unix", "--management-client-auth", "--management-hold",
                       "--remote-cert-tls", "client", "--script-security", "0", "--verb", "0",
                       stdout=sp.DEVNULL, stderr=sp.DEVNULL)
        until(path.exists)
        password = secrets.token_hex(18)
        raw = f"client\ndev tun\nproto {proto}\nremote {PEER} 15194\nremote-cert-tls server\nverify-x509-name server name\n"
        for name, file in [("ca", "ca.crt"), ("cert", "client.crt"), ("key", "client.key")]:
            raw += "<" + name + ">\n" + (root / file).read_text() + "</" + name + ">\n"
        raw += "<auth-user-pass>\nlab\n" + password + "\n</auth-user-pass>\n"
        cred = root / "openvpn-vault-pass"
        cred.write_text(secrets.token_hex(24))
        args = [out / "tunvexa", "--json", "--data-dir", root / ("ovpn-" + proto), "--passphrase-file", cred]
        for extra in ("up bad", "management bad", "plugin bad", "script-security 2", "ca ../file", "down bad"):
            fail = sp.run([*args, "profiles", "import", "--stdin", "--format", "openvpn"],
                          input=(raw+extra+"\n").encode(), capture_output=True, timeout=5)
            assert fail.returncode == 8 and password.encode() not in fail.stdout + fail.stderr
        imported = check(*args, "profiles", "import", "--stdin", "--format", "openvpn", input=raw.encode())
        assert json.loads(imported)["data"]["added"] == 1
        check(*args, "config", "validate")
        records = check(*args, "profiles", "list")
        assert password.encode() not in records and b"PRIVATE KEY" not in records
        assert json.loads(records)["data"][0]["transport"] == proto
        with socket.socket(socket.AF_UNIX) as management:
            management.connect(str(path))
            management.settimeout(12)
            management.sendall(b"hold release\n")
            stream = management.makefile("rb")
            until(lambda: b"ovserver" in check(*ns, "ip", "link"))
            for reject in (False, False, True):
                client = start(out / "engine.test", "-test.run=^TestNativeOpenVPN$", stdin=sp.PIPE,
                               env=dict(os.environ, TVX_REJECT=str(int(reject))))
                config = raw.replace(password, secrets.token_hex(19)) if reject else raw
                client.stdin.write(config.encode())
                client.stdin.close()
                uid = None
                auth = {}
                while True:
                    line = stream.readline(4096).strip()
                    if not line:
                        raise RuntimeError("Management channel closed")
                    if line.startswith(b">CLIENT:CONNECT,"):
                        uid = line.split(b",")[1:3]
                    elif uid and line == b">CLIENT:ENV,END":
                        break
                    elif uid and line.startswith(b">CLIENT:ENV,"):
                        k, _, v = line.split(b",", 1)[1].partition(b"=")
                        auth[k] = v
                assert len(uid) == 2 and all(x.isdigit() for x in uid)
                valid = auth.get(b"username") == b"lab" and secrets.compare_digest(auth.get(b"password", b""), password.encode())
                assert valid != reject
                if valid:
                    management.sendall(b"client-auth-nt " + b" ".join(uid) + b"\n")
                    until((root / "client-ready").exists)
                    check("ip", "addr", "add", "10.44.0.2/24", "dev", "tvxovpn0")
                    check("ip", "link", "set", "tvxovpn0", "up")
                    for host in (A, DNS):
                        check("ip", "route", "add", host, "dev", "tvxovpn0")
                    datagram(A, 13000)
                    datagram(DNS, 53)
                    with socket.create_connection((A, 18443), timeout=4) as raw_conn:
                        ctx = ssl.create_default_context(cafile=str(root / "cert"))
                        with ctx.wrap_socket(raw_conn, server_hostname=A) as wrapped:
                            wrapped.sendall(b"GET / HTTP/1.0\r\nHost: probe.test\r\n\r\n")
                            assert wrapped.makefile("rb").read().split(b"\r\n\r\n", 1)[1] == (root / "body").read_bytes()
                    (root / "client-stop").touch()
                else:
                    management.sendall(b"client-deny " + b" ".join(uid) + b" rejected\n")
                assert client.wait(timeout=18) == 0
                assert b"tvxovpn0" not in check("ip", "link")
                for flag in ["client-stop", "client-ready"]:
                    (root / flag).unlink(missing_ok=True)
        stop(server)
        path.unlink(missing_ok=True)
        print("PASS OpenVPN", proto, "mutual TLS, password, HTTPS, UDP, DNS, reconnect and authentication rejection", flush=True)


def wireguard(out, ns, root):
    wg = Path(os.environ["TVX_WG"])
    assert wg.is_absolute() and not wg.is_symlink()
    assert hashlib.sha256(wg.read_bytes()).hexdigest() == "8f29ae52cfbd6b394de57a867286cbf19fa4fdae1dbccbf683420511a95efcd4"
    a, b, psk = [check(wg, cmd).strip() for cmd in ["genkey", "genkey", "genpsk"]]
    pa, pb = [check(wg, "pubkey", input=key + b"\n").strip() for key in [a, b]]
    peer = b"[Interface]\nListenPort=51820\nPrivateKey=" + b + b"\n[Peer]\nPublicKey=" + pa
    peer += b"\nPresharedKey=" + psk + b"\nAllowedIPs=10.23.0.1/32,fd22::1/128\n"
    client = b"[Interface]\nAddress=10.23.0.1/24,fd22::1/64\nPrivateKey=" + a
    client += b"\nMTU=1400\nDNS=198.18.0.53\n[Peer]\nPublicKey=" + pb + b"\nPresharedKey=" + psk
    client += b"\nEndpoint=192.0.2.2:51820\nAllowedIPs=198.18.1.10/32,2001:db8:1::10/128,198.18.0.53/32\nPersistentKeepalive=20\n"
    vault = root / "wg-vault"
    cred = root / "auth"
    cred.write_text(secrets.token_hex(24))
    args = [out / "tunvexa", "--json", "--data-dir", vault, "--passphrase-file", cred]
    for i in [1, 0]:
        result = check(*args, "profiles", "import", "--stdin", "--format", "wireguard", input=client)
        assert json.loads(result)["data"]["added"] == i
    result = check(*args, "profiles", "list")
    assert a not in result and psk not in result and json.loads(result)["data"][0]["protocol"] == "wireguard"
    assert a not in (vault / "profiles.vault").read_bytes()
    check(*args, "config", "validate")
    check(*ns, "ip", "link", "add", "labwg", "type", "wireguard")
    check(*ns, wg, "setconf", "labwg", "/dev/stdin", input=peer, stderr=sp.DEVNULL)
    check(*ns, "ip", "link", "set", "labwg", "up")
    for addr in ["10.23.0.2/24", "fd22::2/64"]:
        check(*ns, "ip", "addr", "add", addr, "dev", "labwg", *(["nodad"] if ":" in addr else []))
    for _ in range(2):
        check("ip", "link", "add", "tvxwg0", "type", "wireguard")
        check("ip", "link", "set", "tvxwg0", "mtu", "1400", "up")
        for addr in ["10.23.0.1/24", "fd22::1/64"]:
            check("ip", "addr", "add", addr, "dev", "tvxwg0", *(["nodad"] if ":" in addr else []))
        for host in (A, AAAA, DNS):
            check("ip", "route", "add", host, "dev", "tvxwg0")
        print(check(out / "engine.test", "-test.v", "-test.run=^TestKernelWireGuard$", input=client).decode())
        verify(root)
        check("ip", "link", "del", "tvxwg0")
    check(*ns, "ip", "link", "del", "labwg")
    print("PASS encrypted import and two native WireGuard sessions with PSK, HTTPS, UDP and DNS", flush=True)


def run(out, root, children):
    if (not __debug__ or not os.geteuid() or os.readlink(NS) == os.environ["TVX_OUTSIDE"]
            or os.readlink("/proc/self/ns/mnt") == os.environ["TVX_MOUNT"]
            or socket.if_nameindex() != [(1, "lo")]):
        raise RuntimeError("Run with assertions in a fresh, unprivileged lab namespace")
    os.chdir(root)
    os.umask(0o077)

    def start(*args, **kw):
        child = sp.Popen(args, **kw)
        children.append(child)
        return child

    def ip(*args):
        return check("/usr/bin/ip", *args)

    def nft(*args):
        return check("/usr/sbin/nft", *args)

    (root / "resolv").write_text("nameserver " + DNS + "\n")
    check("mount", "--bind", root / "resolv", "/etc/resolv.conf")
    ip("link", "set", "lo", "up")
    host = start("unshare", "--net", "sleep", str(SOAK + 240))
    until(lambda: os.readlink(f"/proc/{host.pid}/ns/net") != os.readlink(NS))
    ns = ["nsenter", "-t", str(host.pid), "-n"]
    ip("link", "add", "tvxlab", "type", "veth", "peer", "name", "server")
    ip("link", "set", "server", "netns", str(host.pid))
    ip("addr", "add", CLIENT + "/24", "dev", "tvxlab")
    ip("link", "set", "tvxlab", "up")
    ip("route", "add", "default", "via", PEER)
    for dev in ("lo", "server"):
        check(*ns, "ip", "link", "set", dev, "up")
    check(*ns, "ip", "addr", "add", PEER + "/24", "dev", "server")
    for addr in [A + "/32", DNS + "/32", AAAA + "/128", PROVIDER + "/32"]:
        check(*ns, "ip", "addr", "add", addr, "dev", "lo")
    ip("-6", "addr", "add", "2001:db8:2::1/64", "dev", "tvxlab", "nodad")
    check(*ns, "ip", "-6", "addr", "add", "2001:db8:2::2/64", "dev", "server", "nodad")
    ip("-6", "route", "add", "default", "via", "2001:db8:2::2", "dev", "tvxlab")
    nft("add", "table", "inet", "unrelated")
    check("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", root / "identity")
    check("openssl", "req", "-x509", "-nodes", "-newkey", "rsa:2048", "-subj", "/CN=probe.test",
          "-addext", f"subjectAltName=IP:{A},IP:{AAAA},DNS:feed.test" + "".join(",DNS:" + h for h in IP_HOSTS), "-days", "3",
          "-keyout", "key", "-out", "cert", stderr=sp.DEVNULL)
    (root / "body").write_bytes(secrets.token_bytes(32768))
    start(*ns, sys.executable, HERE, "serve", root)
    until(lambda: (root / "ready").exists())
    start(out / "network.test", "-test.run=^TestNamespaceSSH$")
    until(lambda: (root / "known_hosts").exists())

    def heartbeat(c):
        assert c.poll() is None
        msg = secrets.token_hex(8).encode() + b"\n"
        c.stdin.write(msg)
        c.stdin.flush()
        assert select.select([c.stdout], [], [], 4)[0] and c.stdout.readline() == msg

    def ssh():
        proc = start(*ns, "ssh", "-F", "/dev/null", "-T", "-i", root / "identity",
                     "-o", "BatchMode=yes", "-o", "IdentitiesOnly=yes", "-o", "StrictHostKeyChecking=yes",
                     "-o", f"UserKnownHostsFile={root}/known_hosts", "-p", "43210", "lab@" + CLIENT, "verify",
                     stdin=sp.PIPE, stdout=sp.PIPE)
        heartbeat(proc)
        return proc

    session = ssh()

    def record_management():
        conns = check("ss", "-Htn", "state", "established").decode().splitlines()
        remote = next(line.split()[-1] for line in conns if line.split()[-2] == CLIENT + ":43210")
        assert remote.startswith(PEER + ":")
        os.environ["SSH_CONNECTION"] = f"{PEER} {remote.split(':')[1]} {CLIENT} 43210"

    record_management()
    report = json.loads(check(out / "tunvexa", "routing", "show", "--json"))["data"]
    assert report["management_port"] == 43210 and report["management_interface"] == "tvxlab"
    assert CLIENT not in str(report) and PEER not in str(report)
    print("PASS live SSH tuple and route discovery on TCP 43210", flush=True)
    identity = str(uuid.uuid4())
    config = {"inbounds": [{"type": "vless", "listen": PEER, "listen_port": 14443,
                            "users": [{"uuid": identity}]}], "outbounds": [{"type": "direct"}]}
    config["inbounds"].append({"type": "vmess", "listen": PEER, "listen_port": 14444,
                               "users": [{"uuid": identity}]})
    outbounds = {
        "full": dict(type="vless", server=PEER, server_port=14443, uuid=identity),
        "split": dict(type="vmess", server=PEER, server_port=14444, uuid=identity, security="auto"),
    }
    for i, name in enumerate(("vision", "trojan", "anytls", "hysteria2", "tuic", "shadowsocks", "ss2022")):
        port = 14445 + i
        protocol = {"vision": "vless", "ss2022": "shadowsocks"}.get(name, name)
        inbound = dict(type=protocol, listen=PEER, listen_port=port)
        outbound = dict(type=protocol, server=PEER, server_port=port)
        if protocol == "shadowsocks":
            fields = dict(method="aes-256-gcm", password=secrets.token_urlsafe(24))
            if name == "ss2022":
                fields = dict(method="2022-blake3-aes-128-gcm",
                              password=base64.b64encode(secrets.token_bytes(16)).decode())
            inbound.update(fields)
            outbound.update(fields)
        else:
            user = dict(password=secrets.token_urlsafe(24))
            if name == "vision":
                user = dict(uuid=identity, flow="xtls-rprx-vision")
            elif name == "tuic":
                user["uuid"] = identity
            inbound["users"] = [user]
            inbound["tls"] = dict(enabled=True, certificate=(root / "cert").read_text(),
                                  key=(root / "key").read_text())
            outbound.update(user)
            outbound["tls"] = dict(enabled=True, server_name="feed.test")
        config["inbounds"].append(inbound)
        outbounds[name] = outbound
    # Exercise all three stream transports with verified TLS, including
    # UDP and DNS traffic carried inside each stream.
    for i, protocol in enumerate(("vless", "vmess", "trojan")):
        for j, kind in enumerate(("ws", "grpc", "httpupgrade")):
            port = 14452 + 3*i + j
            user = dict(password=secrets.token_urlsafe(24)) if protocol == "trojan" else dict(uuid=identity)
            options = dict(service_name="lab") if kind == "grpc" else dict(path="/lab")
            transport = dict(type=kind, **options)
            inbound = dict(type=protocol, listen=PEER, listen_port=port, transport=transport,
                           users=[user], tls=dict(enabled=True, certificate=(root / "cert").read_text(),
                                                  key=(root / "key").read_text()))
            outbound = dict(type=protocol, server=PEER, server_port=port, transport=transport,
                            tls=dict(enabled=True, server_name="feed.test"), **user)
            if protocol == "vmess":
                outbound["security"] = "auto"
            config["inbounds"].append(inbound)
            outbounds[protocol + "-" + kind] = outbound
    # Use a dedicated TLS handshake target confined to remote loopback.
    # The generated X25519 material is never written to disk or passed in argv.
    start(*ns, "openssl", "s_server", "-quiet", "-accept", "127.0.0.1:14469", "-alpn", "h2",
          "-cert", root / "cert", "-key", root / "key", stdin=sp.DEVNULL,
          stdout=sp.DEVNULL, stderr=sp.DEVNULL)
    until(lambda: b"127.0.0.1:14469" in check(*ns, "ss", "-Hltn"))
    for i, name in enumerate(("vless-tls", "vmess-tls", "vless-reality", "vless-reality-vision")):
        protocol = name.split("-")[0]
        user = dict(uuid=identity)
        if name.endswith("-vision"):
            user["flow"] = "xtls-rprx-vision"
        port = 14461 + i
        inbound = dict(type=protocol, listen=PEER, listen_port=port, users=[user])
        outbound = dict(type=protocol, server=PEER, server_port=port, **user)
        if protocol == "vmess":
            outbound["security"] = "auto"
        outbound["tls"] = dict(enabled=True, server_name="feed.test")
        if "reality" in name:
            private = check("openssl", "genpkey", "-algorithm", "X25519", "-outform", "DER")
            public = check("openssl", "pkey", "-inform", "DER", "-pubout", "-outform", "DER", input=private)
            assert len(private) == 48 and private[:-32] == bytes.fromhex("302e020100300506032b656e04220420")
            assert len(public) == 44 and public[:-32] == bytes.fromhex("302a300506032b656e032100")
            sid = secrets.token_hex(4)
            reality = dict(enabled=True, handshake=dict(server="127.0.0.1", server_port=14469),
                           private_key=base64.urlsafe_b64encode(private[-32:]).rstrip(b"=").decode(), short_id=[sid])
            inbound["tls"] = dict(enabled=True, server_name="feed.test", reality=reality)
            outbound["tls"]["utls"] = dict(enabled=True, fingerprint="chrome")
            outbound["tls"]["reality"] = dict(enabled=True, short_id=sid,
                public_key=base64.urlsafe_b64encode(public[-32:]).rstrip(b"=").decode())
        else:
            inbound["tls"] = dict(enabled=True, certificate=(root / "cert").read_text(),
                                  key=(root / "key").read_text())
        config["inbounds"].append(inbound)
        outbounds[name] = outbound
    config["dns"] = {"servers": [{"type": "hosts", "tag": "local-api",
                                 "predefined": {host: PROVIDER for host in IP_HOSTS}}]}
    config["outbounds"][0]["domain_resolver"] = "local-api"
    peer = start(*ns, out / "lab-server", "run", "-c", "stdin", stdin=sp.PIPE,
                 stdout=sp.DEVNULL, stderr=sp.DEVNULL)
    peer.stdin.write(json.dumps(config).encode())
    peer.stdin.close()
    until(lambda: b":14443" in check(*ns, "ss", "-Hltn"))

    # Exercise a real HTTPS subscription via the verified VLESS worker.
    # Prohibit direct TCP to the provider and ensure both networks have no
    # uplink. Only the server namespace can actually reach the provider.
    assert {name for _, name in socket.if_nameindex()} == {"lo", "tvxlab"}
    assert not check(*ns, "ip", "route", "show", "default")
    ip("route", "add", "prohibit", PROVIDER + "/32")
    workspace = root / "sub-vault"
    password_file = root / "sub-passphrase"
    password_file.write_text(secrets.token_hex(24))
    controller = ["setpriv", "--ambient-caps=-all", "--inh-caps=-all", "--no-new-privs",
                  out / "tunvexa", "--data-dir", workspace]
    client = [*controller, "--passphrase-file", password_file, "--json"]
    env = dict(os.environ, SSL_CERT_FILE=str(root / "cert"), GODEBUG="netdns=go")
    token = secrets.token_hex(24)

    def cli(*words, data=b"", success=True):
        result = sp.run([*client, *words], input=data, capture_output=True, timeout=14, env=env)
        assert not result.stderr and token.encode() not in result.stdout and identity.encode() not in result.stdout
        info = json.loads(result.stdout)
        assert info["ok"] == success and (result.returncode == 0) == success, (words[0], info.get("error"))
        return info["data"]

    uri = f"vless://{identity}@{PEER}:14443".encode()
    cli("profiles", "import", "--stdin", data=uri)
    identifier = cli("profiles", "list")[0]["id"]
    feed = root / "subscription"
    feed.write_bytes(uri + b"#Provider")
    process = start(*client, "run", "--profile", identifier, "--probe", f"https://{A}:18443/",
                    env=env, stdout=sp.DEVNULL, stderr=sp.DEVNULL)
    until(lambda: cli("status")["state"] == "Connected")
    report = cli("ip", "--refresh")
    assert report["ipv4"] == PROVIDER and report["ipv6"] == "2606:4700:4700::1111" and report["country_code"] == "DE"
    assert cli("ip")["cached"] and (root / "lookups").read_text().splitlines() == list(IP_HOSTS)
    (root / "provider-down").touch()
    cli("ip", "--refresh", success=False)
    cli("ip", success=False)
    (root / "provider-down").unlink()
    assert not cli("ip").get("cached")
    print("PASS HTTPS provider fixtures through VLESS, matching addresses, cache, failure and refresh", flush=True)
    url = f"https://feed.test:18443/subscription?token={token}".encode()
    source = cli("subs", "add", "--name", "Isolated", "--via-proxy", "--stdin", data=url)["source_id"]
    assert cli("subs", "show", source)["name"] == "Isolated"
    before = (workspace / "profiles.vault").read_bytes()
    replacement = url.replace(b"/subscription?", b"/replacement?")
    rotate = ("subs", "rotate", source, "--stdin")
    cli(*rotate, "--direct", "--yes", data=replacement, success=False)
    assert not (root / "rotations").exists()
    feed.write_bytes(b"corrupted")
    cli(*rotate, "--via-proxy", "--yes", data=replacement, success=False)
    assert (root / "rotations").read_text().splitlines() == ["replacement"]
    cli("subs", "refresh", source, "--via-proxy", success=False)
    assert (workspace / "profiles.vault").read_bytes() == before
    feed.write_bytes(uri)
    (root / "rebind").touch()
    cli(*rotate, "--via-proxy", "--yes", data=replacement, success=False)
    assert (root / "rotations").read_text().splitlines() == ["replacement"]
    cli("subs", "refresh", source, "--via-proxy", success=False)
    assert (workspace / "profiles.vault").read_bytes() == before
    (root / "rebind").unlink()
    assert cli(*rotate, "--via-proxy", "--dry-run", data=replacement)["dry_run"]
    assert (workspace / "profiles.vault").read_bytes() == before
    assert cli(*rotate, "--via-proxy", "--yes", data=replacement)["source_id"] == source
    cli("subs", "refresh", source, "--via-proxy")
    assert (root / "rotations").read_text().splitlines() == ["replacement"] * 4
    cli("disconnect")
    assert process.wait(timeout=6) == 0
    cli("ip", success=False)
    new_session = start(*client, "run", "--profile", identifier, "--probe", f"https://{A}:18443/",
                        env=env, stdout=sp.DEVNULL, stderr=sp.DEVNULL)
    until(lambda: cli("status")["state"] == "Connected")
    assert not cli("ip").get("cached")
    cli("disconnect")
    assert new_session.wait(timeout=6) == 0
    print("PASS egress cache invalid after process restart with same profile and ports", flush=True)
    cli("subs", "refresh", source, "--via-proxy", success=False)
    saved = (workspace / "profiles.vault").read_bytes()
    cli(*rotate, "--via-proxy", "--yes", data=url, success=False)
    assert saved == (workspace / "profiles.vault").read_bytes()
    print("PASS URL rotation through VLESS, saved route, rebind refusal, rollback and proxy loss", flush=True)
    ip("route", "del", "prohibit", PROVIDER + "/32")
    print("PASS HTTPS subscription via live VLESS, authoritative DNS change, rejected corruption and proxy loss", flush=True)

    # Keep an actual VLESS service running across management disconnect and
    # loss of the peer interface. Only the detached server veth goes down.
    if SOAK or os.environ.get("TVX_LINK_LOSS") == "1":
        daemon = start(*controller, "daemon", "run", stdin=sp.DEVNULL, env=env,
                       stdout=sp.DEVNULL, stderr=sp.DEVNULL, start_new_session=True)
        until(lambda: cli("service", "status")["running"])
        probe = f"https://{A}:18443/"
        cli("connect", "--daemon", "--auto-reconnect", "--profile", identifier, "--probe", probe)
        until(lambda: cli("status")["state"] == "Connected")
        first = cli("status")["connected_at"]
        stop(session)
        session = ssh()
        record_management()
        assert cli("status")["connected_at"] == first
        cli("doctor", "--check-network", "--probe", probe)

        def interrupt_link(first):
            started = time.monotonic()
            check(*ns, "ip", "link", "set", "server", "down")
            try:
                until(lambda: b"NO-CARRIER" in ip("link", "show", "tvxlab"))
                cli("doctor", "--check-network", "--probe", probe, success=False)
                while cli("status")["state"] != "Reconnecting":
                    if time.monotonic() - started > 44:
                        raise RuntimeError("Managed session did not detect carrier loss")
                    time.sleep(.15)
                marker = root / "forbidden-child"
                refusal = sp.run([*controller, "exec", "--", sys.executable, "-c",
                                  "import pathlib, sys; pathlib.Path(sys.argv[1]).touch()", marker],
                                 env=env, capture_output=True, timeout=5)
                assert refusal.returncode == 5 and not marker.exists()
            finally:
                check(*ns, "ip", "link", "set", "server", "up")
                check(*ns, "ip", "-6", "addr", "replace", "2001:db8:2::2/64", "dev", "server", "nodad")
            restored = time.monotonic()
            until(lambda: cli("status")["state"] == "Connected")
            state = cli("status")
            assert state["connected_at"] != first and state["profile_id"] == identifier and state["daemon"]
            timings = cli("doctor", "--check-network", "--probe", probe)["network_check"]
            for path in ("socks5", "http_connect"):
                assert timings[path]["tls_us"] > 0
            heartbeat(session)
            stop(ssh())
            print(f"PASS managed VLESS, SSH reconnection, carrier loss for {restored-started:.2f}s, "
                  f"child refusal and automatic dual HTTPS recovery in {time.monotonic()-restored:.2f}s",
                  flush=True)
            return state["connected_at"]

        def sample(timestamp, elapsed):
            heartbeat(session)
            state = cli("status")
            assert state["state"] == "Connected" and state["connected_at"] == timestamp
            assert state["profile_id"] == identifier and state["daemon"]
            http_port = state["ports"]["http"]
            trust = ssl.create_default_context(cafile=str(root / "cert"))
            conn = http_client.HTTPSConnection("127.0.0.1", http_port, timeout=6, context=trust)
            try:
                conn.set_tunnel(A, 18443)
                conn.request("GET", "/")
                reply = conn.getresponse()
                assert reply.status == 200 and reply.read() == (root / "body").read_bytes()
            finally:
                conn.close()
            tasks = Path(f"/proc/{daemon.pid}/task")
            ids = {int(pid) for source in tasks.glob("*/children") for pid in source.read_text().split()}
            assert len(ids) == 1
            for role, pid in (("daemon", daemon.pid), ("worker", ids.pop())):
                base = Path(f"/proc/{pid}")
                rss = int((base / "statm").read_text().split()[1]) * os.sysconf("SC_PAGE_SIZE")
                fds = len(list((base / "fd").iterdir()))
                assert rss > 0 and fds > 0
                print(f"elapsed={elapsed:.1f} process={role} rss={rss} fds={fds}", flush=True)

        start_time = time.monotonic()
        if SOAK:
            # There is no direct client path to the HTTPS origin.
            ip("route", "add", "prohibit", A + "/32")
            sample(first, 0)
        cycles = 0
        while True:
            first = interrupt_link(first)
            cycles += 1
            if not SOAK:
                break
            due = start_time + min(cycles * 3600, SOAK)
            while True:
                sample(first, time.monotonic() - start_time)
                wait = due - time.monotonic()
                if wait <= 0:
                    break
                time.sleep(min(wait, 60))
            if time.monotonic() - start_time >= SOAK:
                break
        cli("disconnect")
        until(lambda: cli("status")["state"] == "Disconnected")
        stop(daemon)
        assert daemon.returncode == 0
        if SOAK:
            ip("route", "del", "prohibit", A + "/32")
            assert time.monotonic() - start_time >= SOAK and cycles == (SOAK + 3599) // 3600
            print(f"PASS {SOAK} seconds of managed VLESS with {cycles} carrier outages", flush=True)
            return

    def snapshot():
        return (ip("-j", "-4", "rule"), ip("-j", "-6", "rule"), ip("-j", "-4", "route", "show", "table", "main"),
                ip("-j", "-6", "route", "show", "table", "main"),
                nft("-j", "list", "ruleset"), Path("/etc/resolv.conf").read_bytes())

    boot_case = os.environ.get("TVX_BOOT_CASE")
    durable = Path("/home/lab/disrupted")
    if boot_case:
        assert boot_case in ("interrupt", "recover")
        assert "tvxlab=network" in Path("/proc/cmdline").read_text().split()
        assert os.path.ismount("/home") and os.geteuid() == 1000
        if boot_case == "interrupt":
            durable.mkdir(mode=0o700)

    def policy(mode):
        port = outbounds.get(mode, outbounds["full"])["server_port"]
        config = dict(Endpoint=f"{PEER}:{port}")
        if mode in ("hysteria2", "tuic"):
            config["Carrier"] = "udp"
        elif mode in ("shadowsocks", "ss2022"):
            config["Carrier"] = "tcp+udp"
        config.update(MTU=1400, Include=["198.18.1.0/24", "2001:db8:1::/64"] if mode == "split" else None,
                      Confirmation=2_000_000_000 if mode in ("timeout", "sleep-expiry") else 0)
        return dict(Version=1, UID=os.getuid(), SSH=os.environ["SSH_CONNECTION"], Policy=config)

    def launch(folder, channel, *options):
        return start("/usr/bin/setpriv", "--ambient-caps=-all,+net_admin", "--inh-caps=-all,+net_admin",
                     "--bounding-set=-all,+net_admin", "--no-new-privs", out / "tunvexa-helper", *options,
                     stdin=channel, cwd=folder, env={"LANG": "C"}, stderr=sp.PIPE)

    def challenge(client, proc, operation):
        client.settimeout(8)
        hello = client.recv(18)
        if len(hello) != 17 or hello[0] != 1:
            raise RuntimeError(("helper handshake", proc.wait(timeout=8), proc.stderr.read()))
        client.sendall(operation + hello[1:])
        return hello[1:]

    def guard(mode, client=None):
        folder = durable if boot_case else root
        if mode.startswith("checkpoint-"):
            env = dict(os.environ, TVX_TRIAL=mode, TVX_LAB_DIR=str(folder))
            return start(out / "network.test", "-test.run=^TestNamespaceGuard$", env=env)
        (folder / "policy.json").write_text(json.dumps(policy(mode), separators=(",", ":")))
        recovery = mode in ("recover", "reject-journal", "empty")
        if recovery or mode == "blocked-restart":
            left, right = socket.socketpair(socket.AF_UNIX, socket.SOCK_SEQPACKET)
            with left, right:
                proc = launch(folder, right)
                right.close()
                nonce = challenge(left, proc, b"R" if recovery else b"S")
                if recovery:
                    status = b"F" if mode == "reject-journal" else b"K" if mode == "recover" else b"N"
                    assert left.recv(18) == status + nonce
                code = proc.wait(timeout=8)
                assert code == (0 if mode in ("recover", "empty") else 7), (mode, code, proc.stderr.read())
                return
        assert client is not None
        proc = launch(folder, client[1])
        client[1].close()
        challenge(client[0], proc, b"S")
        return proc

    probes = [(A, 13000), (DNS, 53), (AAAA, 13000)]
    for dest in probes:
        datagram(*dest)
    if os.environ.get("TVX_OVPN"):
        openvpn(out, ns, root, start)
    if os.environ.get("TVX_WG"):
        wireguard(out, ns, root)
    before = snapshot()
    if not boot_case:
        # The sender UID alone cannot authorize a transferred endpoint.
        # A different PID must fail even when it has the correct nonce.
        for fault in ("uid", "bad-policy", "readonly", "stale-ssh", "sender", "extra", "truncated", "operation"):
            config = policy("full")
            if fault == "uid":
                config["UID"] += 1
            if fault == "stale-ssh":
                config["SSH"] = f"{PEER} 1 {CLIENT} 43210"
            raw = json.dumps(config, separators=(",", ":"))
            (root / "policy.json").write_text(raw + (" " if fault == "bad-policy" else ""))
            left, right = socket.socketpair(socket.AF_UNIX, socket.SOCK_SEQPACKET)
            with left, right:
                opts = ["--recovery-only"] if fault == "readonly" else []
                proc = launch(root, right, *opts)
                right.close()
                left.settimeout(5)
                hello = left.recv(18)
                if fault in ("uid", "bad-policy"):
                    assert not hello
                else:
                    assert len(hello) == 17 and hello[0] == 1
                    request = b"S" + hello[1:]
                    if fault == "sender":
                        sp.run([sys.executable, "-c",
                                "import os,sys; os.write(int(sys.argv[1]),sys.stdin.buffer.read())",
                                str(left.fileno())], input=request, pass_fds=(left.fileno(),), check=True)
                    elif fault == "extra":
                        left.sendmsg([request], [(socket.SOL_SOCKET, socket.SCM_RIGHTS, array.array("i", [left.fileno()]))])
                    elif fault == "truncated":
                        left.sendall(request + b"x")
                    elif fault == "operation":
                        left.sendall(b"!" + hello[1:])
                    else:
                        left.sendall(request)
                assert proc.wait(timeout=8) == (5 if fault == "stale-ssh" else 4), fault
            assert not (root / "network.json").exists() and snapshot() == before
        print("PASS helper UID, policy, recovery scope, stale SSH, PID, rights, length and opcode rejection", flush=True)
        for checkpoint in range(7):
            assert guard("checkpoint-" + str(checkpoint)).wait(timeout=10) == -signal.SIGKILL
            journal = root / "network.json"
            valid = journal.read_bytes()
            lease_data = json.loads(valid)
            assert bool(lease_data.get("Retiring")) == (checkpoint == 6)
            assert len(lease_data["MAC"]) == 64 and (root / "network.key").stat().st_mode & 0o777 == 0o600
            changed = valid.replace(b'"MTU":1400', b'"MTU":1401')
            assert changed != valid
            live = snapshot()
            journal.write_bytes(changed)
            guard("reject-journal")
            assert snapshot() == live and journal.read_bytes() == changed
            journal.write_bytes(valid)
            guard("recover")
            guard("empty")
            assert snapshot() == before and not journal.exists()
            heartbeat(session)
            stop(ssh())
            print("PASS signed journal, tamper refusal, SSH and repeat recovery after SIGKILL at checkpoint", checkpoint, flush=True)
    if boot_case == "recover":
        journal = durable / "network.json"
        previous = journal.read_bytes()
        prior = json.loads(previous)
        assert hashlib.sha256(previous).hexdigest() == (durable / "digest").read_text()
        assert prior["Boot"] != Path("/proc/sys/kernel/random/boot_id").read_text()
        assert prior["Rules"] and prior["FirewallDigest"]
        assert prior["Generation"].encode() not in before[4]
        assert all(b"50721" not in data for data in before[:2])
        assert b"tvx0" not in ip("-j", "link", "show")
        guard("reject-journal")
        assert journal.read_bytes() == previous and snapshot() == before
        heartbeat(session)
        stop(ssh())
        archive = durable / (prior["Generation"] + ".json")

        def blocked():
            unchanged, state = journal.read_bytes(), snapshot()
            guard("blocked-restart")
            assert snapshot() == state and journal.read_bytes() == unchanged
            heartbeat(session)

        # Preflight and archival must both fail closed. Only the harness
        # removes its own conflicts, within the disposable guest namespace.
        nft("add", "table", "inet", prior["Generation"])
        blocked()
        nft("delete", "table", "inet", prior["Generation"])
        ip("-6", "rule", "add", "priority", "18100", "table", "50721")
        blocked()
        ip("-6", "rule", "del", "priority", "18100", "table", "50721")
        archive.write_bytes(b"reserved")
        blocked()
        assert archive.read_bytes() == b"reserved"
        archive.unlink()
        for modified in [previous[:-1], previous.replace(prior["Boot"].strip().encode(), b"invalid-boot"),
                         previous.replace(prior["FirewallDigest"].encode(), b""),
                         previous.replace(prior["Boot"].strip().encode(),
                                          Path("/proc/sys/kernel/random/boot_id").read_bytes().strip())]:
            assert modified != previous
            journal.write_bytes(modified)
            blocked()
            assert not archive.exists()
        journal.write_bytes(previous)
        assert snapshot() == before
        print("PASS stale rollback, stale firewall, rule, occupied archive and invalid journals refused", flush=True)

    def utilization(pid):
        folder = Path("/proc") / str(pid)
        fields = (folder / "stat").read_text().rsplit(")", 1)[1].split()
        ticks = sum(map(int, fields[11:15]))
        size = next(line for line in (folder / "status").read_text().splitlines() if line.startswith("VmRSS:"))
        return ticks, int(size.split()[1]) * 1024

    def supervised(trial, mode, fd, msg, confirm, lease):
        parent, child = socket.socketpair(socket.AF_UNIX, socket.SOCK_SEQPACKET)
        cert = root / ("absent" if mode == "bad-trust" else "cert")
        env = dict(TVX_OUTSIDE=os.environ["TVX_OUTSIDE"], TVX_TUN_TRIAL=mode,
                   TVX_TUN_CTL=str(child.fileno()), TVX_TUN_FD=str(fd),
                   SSL_CERT_FILE=str(cert), TUNVEXA_TEST_CORE=str(out / "tunvexa-core"))
        with parent, child:
            parent.settimeout(20)
            process = start("/usr/bin/setpriv", "--ambient-caps=-all", "--inh-caps=-all", "--no-new-privs",
                            out / "engine.test", "-test.run=^TestGuardedTunnelRestart$", stdin=sp.PIPE,
                            pass_fds=(child.fileno(), fd), env=env)
            child.close()
            process.stdin.write(json.dumps(dict(MTU=1400, Out=outbounds[trial])).encode())
            process.stdin.close()
            pids, phases, timestamps = [], [], []
            readings = {}
            while True:
                data = parent.recv(2048)
                if not data:
                    break
                event = json.loads(data)
                phase = event["Phase"]
                phases.append(phase)
                ack = b"V"
                if phase == "Confirm":
                    heartbeat(session)
                    stop(ssh())
                    if mode == "refuse" or (mode == "denied-renewal" and pids):
                        ack = b"N"
                    else:
                        msg = confirm(msg)
                if phase == "Connected":
                    assert phases[-2] == "Confirm"
                    assert event["Generation"] == (1 if mode == "renew" else len(pids) + 1)
                    pid = event["WorkerPID"]
                    status = Path(f"/proc/{pid}/status").read_text()
                    assert f"PPid:\t{process.pid}\n" in status and "CapEff:\t0000000000000000" in status
                    assert event["Verified"] not in timestamps
                    if mode == "renew":
                        if not readings:
                            started = time.monotonic()
                            readings = {role: (target, utilization(target)[0]) for role, target in
                                        (("test-supervisor", process.pid), ("helper", lease.pid), ("worker", pid))}
                        else:
                            assert pid == pids[0] and event["Upload"] > 0 and event["Download"] > 0
                            elapsed = time.monotonic() - started
                            assert 10 <= elapsed < 20
                            for role, (target, ticks) in readings.items():
                                end, rss = utilization(target)
                                cpu = 100 * (end - ticks) / (os.sysconf("SC_CLK_TCK") * elapsed)
                                print(f"TUN {trial} {role} elapsed={elapsed:.2f} rss={rss} cpu={cpu:.3f}%", flush=True)
                    else:
                        assert pid not in pids
                    pids.append(pid)
                    timestamps.append(event["Verified"])
                    verify(root)
                    if mode != "renew" and (len(pids) == 1 or mode == "budget"):
                        os.kill(pid, signal.SIGKILL)
                parent.sendall(ack)
            assert process.wait(timeout=6) == 0, (mode, phases)
            expected = {"renew": (2, 0, 2), "restart": (2, 1, 2), "manual": (1, 0, 1), "refuse": (0, 0, 1),
                        "bad-trust": (0, 0, 0), "budget": (4, 3, 4), "denied-renewal": (1, 1, 2)}
            assert (len(pids), phases.count("Reconnecting"), phases.count("Confirm")) == expected[mode]
            assert phases[-1] == "Disconnecting"
            assert ("Failed" in phases) == (mode not in ("renew", "restart"))
            assert all(not Path(f"/proc/{pid}").exists() for pid in pids)
            print("PASS supervised", trial, mode, "verified workers", len(set(pids)), flush=True)
            return msg

    trials = [*outbounds, "timeout", "eof", "gateway", "dns", "link-down", "address", "foreign-rule",
              "ssh-loss", "replay", "terminate", "recover-kill", "conflict"]
    if os.environ.get("TVX_VM_SLEEP") == "1":
        trials.insert(trials.index("timeout"), "sleep-expiry")
    for trial in (["full"] if boot_case else trials):
        ctl, control = socket.socketpair(socket.AF_UNIX, socket.SOCK_SEQPACKET)
        with ctl, control:
            ctl.settimeout(10)
            lease = guard(trial, (ctl, control))
            msg, ancillary, flags, _ = ctl.recvmsg(18, socket.CMSG_SPACE(4))
            if len(msg) != 17 or msg[:1] != b"T" or len(ancillary) != 1 or flags:
                raise RuntimeError((trial, lease.wait(timeout=8), lease.stderr.read()))
            assert ancillary[0][:2] == (socket.SOL_SOCKET, socket.SCM_RIGHTS) and len(ancillary[0][2]) == 4

            def confirm(token):
                ctl.send(b"C" + token[1:])
                ack = ctl.recv(18)
                assert len(ack) == 17 and ack[:1] == b"V" and token[1:] != ack[1:]
                return ack
            if boot_case == "recover":
                assert archive.read_bytes() == previous and archive.stat().st_mode & 0o777 == 0o600
                active = json.loads(journal.read_bytes())
                assert active["Boot"] == Path("/proc/sys/kernel/random/boot_id").read_text()
                assert active["Generation"] != prior["Generation"]
                print("PASS same workspace, previous lease archived intact, fresh boot and generation", flush=True)
            fd = array.array("i", ancillary[0][2])[0]
            assert ip("-j", "route", "get", DNS).find(b"tvx0") >= 0
            assert ip("-j", "-6", "route", "get", AAAA).find(b"tvx0") >= 0
            assert (b"tvx0" in ip("-j", "route", "get", "203.0.113.8")) == (trial != "split")
            heartbeat(session)
            stop(ssh())
            if trial == "full" and not boot_case:
                active = snapshot()
                folder = root / "independent"
                folder.mkdir(mode=0o700)
                (folder / "policy.json").write_bytes((root / "policy.json").read_bytes())
                first, second = socket.socketpair(socket.AF_UNIX, socket.SOCK_SEQPACKET)
                with first, second:
                    contender = launch(folder, second)
                    second.close()
                    challenge(first, contender, b"R")
                    assert contender.wait(timeout=8) == 7 and snapshot() == active
                print("PASS a second workspace could not acquire the live network lease", flush=True)
            if trial == "split":
                datagram(PEER, 13000)
            if trial in outbounds:
                dest = str(outbounds[trial]["server_port"])
                udp_peer = trial in ("hysteria2", "tuic", "shadowsocks", "ss2022")
                tcp_peer = trial not in ("hysteria2", "tuic")
                for proto, direct in (("udp", udp_peer), ("tcp", tcp_peer)):
                    route = ip("-j", "route", "get", PEER, "ipproto", proto, "dport", dest)
                    assert (json.loads(route)[0]["dev"] == "tvxlab") == (direct or trial == "split")
                    if trial != "split":
                        other = ip("-j", "route", "get", PEER, "ipproto", proto, "dport", "13333")
                        assert json.loads(other)[0]["dev"] == "tvx0"
                if trial in ("full", "split") and not boot_case:
                    for mode in ("bad-trust", "refuse", "manual", "restart", "denied-renewal", "budget", "renew"):
                        msg = supervised(trial, mode, fd, msg, confirm, lease)
                # The worker inherits the opened TUN as descriptor 4.
                for attempt in range(2):
                    core = start("setpriv", "--ambient-caps=-all", "--inh-caps=-all", "--no-new-privs",
                                 sys.executable, HERE, "worker", str(fd), out / "tunvexa-core", stdin=sp.PIPE,
                                 stdout=sp.PIPE, pass_fds=(fd,), env=dict(os.environ, SSL_CERT_FILE=str(root / "cert")))
                    request = {"MTU": 1400, "Out": outbounds[trial]}
                    core.stdin.write(json.dumps(request).encode())
                    core.stdin.close()
                    assert select.select([core.stdout], [], [], 5)[0] and len(core.stdout.read(16)) == 16, core.poll()
                    assert "CapEff:\t0000000000000000" in Path(f"/proc/{core.pid}/status").read_text()
                    try:
                        verify(root)
                    except Exception as exc:
                        raise RuntimeError(f"Data path failed for {trial} on attempt {attempt+1}") from exc
                    heartbeat(session)
                    msg = confirm(msg)
                    if boot_case == "interrupt":
                        raw = (durable / "network.json").read_bytes()
                        assert json.loads(raw)["Boot"] == Path("/proc/sys/kernel/random/boot_id").read_text()
                        (durable / "digest").write_text(hashlib.sha256(raw).hexdigest())
                        os.sync()
                        assert core.poll() is None and lease.poll() is None
                        print("TVX_ACTIVE_TUN_CONFIRMED", flush=True)
                        # PID 1 resets this guest while the watchdog, TUN worker
                        # and SSH connection are still alive. No disconnect.
                        Path("/run/tvx/reboot").touch(exist_ok=False)
                        time.sleep(8)
                        raise RuntimeError("The guest did not reboot with the tunnel active")
                    if trial == "full" and attempt == 0 and os.environ.get("TVX_VM_SLEEP") == "1":
                        # Only PID 1 of the detached guest can initiate sleep.
                        # This process has no access to the power controls.
                        assert "tvxlab=network" in Path("/proc/cmdline").read_text()
                        Path("/run/tvx/suspend").touch(exist_ok=False)
                        until(lambda: Path("/run/tvx/resumed").is_file())
                        heartbeat(session)
                        stop(ssh())
                        verify(root)
                        msg = confirm(msg)
                        print("PASS guest resumed, SSH continuity, fresh login, UDP, DNS and HTTPS", flush=True)
                    core.kill()
                    core.wait(timeout=4)
                    assert core.returncode == -signal.SIGKILL
                    heartbeat(session)
                print("PASS", trial, "worker restart on the same guarded TUN and new data probes", flush=True)
                # A direct path to the origin and resolver exists in main.
                # Remove the TUN routes to exercise the firewall independently.
                ip("-4", "route", "flush", "table", "50721", "dev", "tvx0")
                ip("-6", "route", "flush", "table", "50721", "dev", "tvx0")
                for dest in probes:
                    try:
                        datagram(*dest)
                    except (TimeoutError, PermissionError):
                        continue
                    raise AssertionError("direct UDP or DNS leak")
                heartbeat(session)
                ctl.send(b"D" + msg[1:])
            elif trial == "sleep-expiry":
                assert "tvxlab=network" in Path("/proc/cmdline").read_text().split()
                start_mono = time.monotonic()
                start_boot = time.clock_gettime(time.CLOCK_BOOTTIME)
                Path("/run/tvx/suspend-expire").touch(exist_ok=False)
                until(lambda: Path("/run/tvx/resumed-expire").is_file())
                delta = time.clock_gettime(time.CLOCK_BOOTTIME) - start_boot
                elapsed = time.monotonic() - start_mono
                assert elapsed < 2 < delta, (elapsed, delta)
                ctl.send(b"C" + msg[1:])
                assert not ctl.recv(18)
                print(f"PASS expired confirmation refused after {delta:.2f}s boot time, {elapsed:.2f}s awake", flush=True)
            elif trial == "ssh-loss":
                stop(session)
                # Retain the control socket. The watchdog must detect the loss itself.
            elif trial == "dns":
                (root / "resolv").write_text("nameserver 198.18.0.54\n")
                ctl.send(b"C" + msg[1:])
            elif trial == "address":
                ip("address", "add", "198.51.100.1/32", "dev", "tvx0")
                ctl.send(b"C" + msg[1:])
            elif trial == "foreign-rule":
                ip("-6", "rule", "add", "priority", "18001", "to", "2001:db8:5::/64", "table", "main")
                ctl.send(b"C" + msg[1:])
            elif trial == "link-down":
                ip("link", "set", "tvx0", "down")
                ctl.send(b"C" + msg[1:])
            elif trial == "gateway":
                ip("route", "add", PEER + "/32", "dev", "lo")
                ctl.send(b"C" + msg[1:])
            elif trial == "replay":
                old = msg
                msg = confirm(msg)
                ctl.send(b"C" + old[1:])
            elif trial == "terminate":
                lease.terminate()
            elif trial == "eof":
                ctl.close()
            elif trial == "recover-kill":
                lease.kill()
                assert lease.wait(timeout=8) == -signal.SIGKILL
                active = snapshot()
                guard("reject-journal")
                assert snapshot() == active and (root / "network.json").is_file()
                print("PASS recovery refused while a surviving process retained the TUN descriptor", flush=True)
            elif trial == "conflict":
                table = json.loads((root / "network.json").read_text())["Generation"]
                nft("add", "chain", "inet", table, "unrelated")
                ctl.send(b"D" + msg[1:])
            os.close(fd)
            if trial == "recover-kill":
                journal = root / "network.json"
                valid = journal.read_bytes()
                lease_state = json.loads(valid)
                for changed in [valid[:-7], valid.replace(lease_state["Boot"].strip().encode(), b"invalid-boot")]:
                    journal.write_bytes(changed)
                    guard("reject-journal")
                    assert journal.exists() and b"50721" in ip("-j", "-4", "rule")
                journal.write_bytes(valid)
                guard("recover")
                guard("empty")
            else:
                expected = 0 if trial in outbounds else 7 if trial == "conflict" else 5
                code = lease.wait(timeout=10)
                assert code == expected, (trial, code, lease.stderr.read())
            if trial == "ssh-loss":
                session = ssh()
                record_management()
            if trial == "dns":
                assert (root / "resolv").read_text() == "nameserver 198.18.0.54\n"
                (root / "resolv").write_text("nameserver " + DNS + "\n")
            if trial == "foreign-rule":
                assert b"18001" in ip("-j", "-6", "rule")
                ip("-6", "rule", "del", "priority", "18001", "to", "2001:db8:5::/64", "table", "main")
            if trial == "gateway":
                ip("route", "del", PEER + "/32", "dev", "lo")
            if trial == "conflict":
                assert b"unrelated" in nft("list", "chain", "inet", table, "unrelated")
                assert (root / "network.json").exists()
                # This is an intentional conflict. Preserve the journal and
                # assert that the watchdog left the entire policy untouched.
                assert b"50721" in ip("-j", "-4", "rule")
                print("PASS foreign chain detected, journal and policy retained", flush=True)
                break
            else:
                assert not ((durable if boot_case else root) / "network.json").exists()
                if boot_case == "recover":
                    assert archive.read_bytes() == previous
            assert snapshot() == before and b"tvx0" not in ip("-j", "link", "show")
            heartbeat(session)
            for dest in probes:
                datagram(*dest)
            print("PASS", trial, "existing and new SSH sessions, restoration checked", flush=True)


if __name__ == "__main__":
    if sys.argv[1] == "worker":
        os.dup2(int(sys.argv[2]), 4)
        if int(sys.argv[2]) != 4:
            os.close(int(sys.argv[2]))
        os.execv(sys.argv[3], [sys.argv[3], "run", "-c", "stdin"])
    elif sys.argv[1] == "serve":
        serve(Path(sys.argv[2]))
    elif sys.argv[1] == "isolated":
        children = []
        try:
            run(Path(sys.argv[2]), Path(os.environ["TVX_LAB_DIR"]), children)
        finally:
            for proc in reversed(children):
                stop(proc)
    else:
        out = Path(sys.argv[1]).absolute()
        assert os.geteuid() and not os.environ.get("TVX_LAB_DIR")
        assert hashlib.sha256((out / "lab-server").read_bytes()).hexdigest() == "916428eb40cb11f5eec2b04ae8e0922c8286a80fb8f6dc3590750e3f1073dc03"
        check(out / "tunvexa", "engines", "verify")
        with tempfile.TemporaryDirectory() as root:
            env = dict(os.environ, TVX_LAB_DIR=root, TVX_OUTSIDE=os.readlink(NS),
                       TVX_MOUNT=os.readlink("/proc/self/ns/mnt"))
            sp.run(["unshare", "--map-current-user", "--keep-caps", "--net", "--mount",
                    "--propagation", "private", sys.executable, HERE, "isolated", out],
                   env=env, check=True, timeout=SOAK + 180)
