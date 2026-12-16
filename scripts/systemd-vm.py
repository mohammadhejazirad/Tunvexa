"""Boot an isolated systemd guest twice to exercise the installed user unit."""
import base64
import gzip
import hashlib
import json
import uuid
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess as sp
import sys
import tempfile

from guest_modules import populate_modules

# Only combinations with an explicit network-service carrier rule.
EXTRA = ("vless-vision", "vless-ws", "vless-grpc", "vless-httpupgrade",
         "vmess-ws", "vmess-grpc", "vmess-httpupgrade", "trojan", "trojan-ws",
         "trojan-grpc", "trojan-httpupgrade", "anytls", "hysteria2", "tuic", "shadowsocks", "ss2022")

KERNEL = "f913bd9c704ac8a5fc7f06603d8edc5f93714e9ebadade2a846c4cb0beb410a3"

# A local lab account gets a real user manager and delegated cgroup. The test
# deliberately omits PAM and logind. This tests manager startup, not lingering.
USER = """[Unit]
Description=Isolated user manager
DefaultDependencies=no
[Service]
Type=notify-reload
User=lab
Group=lab
Environment=XDG_RUNTIME_DIR=/run/user/1000 HOME=/home/lab
RuntimeDirectory=user/1000
RuntimeDirectoryMode=0700
Delegate=yes
DelegateSubgroup=init.scope
ExecStart=/usr/lib/systemd/systemd --user
StandardOutput=tty
StandardError=tty
TTYPath=/dev/console
"""
TEST = """[Unit]
Description=Test installed daemon
DefaultDependencies=no
Wants=user@1000.service
After=user@1000.service
[Service]
Type=oneshot
TimeoutStartSec=290
ExecStart=/bin/sh /lab/verify
StandardOutput=tty
StandardError=tty
TTYPath=/dev/console
"""
INIT = r"""#!/bin/sh
set -eu
export PATH=/usr/bin:/usr/sbin:/bin
/bin/busybox --install -s /bin
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev
grep -qw tvxlab=systemd /proc/cmdline
mount -t ext4 /dev/vda /home
mkdir -p /home/lab /dev/pts
mount -t devpts devpts /dev/pts
chmod 666 /dev/ptmx
chown 1000:1000 /home/lab /lab/tunvexa /lab/tunvexa-core
chmod 700 /home/lab
chmod 755 /
chmod 1777 /tmp
exec /usr/lib/systemd/systemd --system --unit=guest.service --log-target=console --log-level=warning --show-status=no
"""
VERIFY = r"""#!/bin/sh
set -eu
export PATH=/usr/bin:/usr/sbin:/bin HOME=/home/lab XDG_RUNTIME_DIR=/run/user/1000
grep -qw tvxlab=systemd /proc/cmdline
test "$(cat /proc/1/comm)" = systemd
trap 'echo TVX_SYSTEMD_FAIL; poweroff -f' EXIT
user() { /usr/bin/setpriv --reuid=1000 --regid=1000 --init-groups --no-new-privs "$@"; }
manager() { user /usr/bin/systemctl --user --no-pager "$@"; }
app="$HOME/.local/lib/tunvexa/tunvexa"
unit=tunvexad.service
change() { user "$app" service "$1" --user --yes --json; }
reject() {
    want=$1
    shift
    code=0
    "$@" >/dev/null 2>&1 || code=$?
    test "$code" = "$want"
}
wait_idle() {
    i=0
    while [ "$i" -lt 100 ]; do
        current=$(manager show -p MainPID --value "$unit")
        if [ "$current" -gt 1 ] && [ "$current" != "$1" ] &&
           user "$app" service status --json | grep -q '"running":true' &&
           user "$app" status --json | grep -q '"state":"Disconnected"'; then
            test "$(readlink /proc/"$current"/exe)" = "$app"
            grep -q '^NoNewPrivs:[[:space:]]*1$' /proc/"$current"/status
            grep -q '^CapEff:[[:space:]]*0000000000000000$' /proc/"$current"/status
            grep -q '^Uid:[[:space:]]*1000[[:space:]]' /proc/"$current"/status
            grep -Eq '^Max core file size +0 +0 +bytes' /proc/"$current"/limits
            grep -q 'tunvexad.service' /proc/"$current"/cgroup
            return
        fi
        i=$((i+1))
        sleep .1
    done
    echo "No verified idle user daemon"
    exit 1
}
memory() {
    awk -v point="$1" '/^MemTotal:/ {total=$2} /^MemAvailable:/ {available=$2}
        END {print "TVX_SYSTEMD_KIB", point, total, available}' /proc/meminfo
}
boot=$(cat /proc/sys/kernel/random/boot_id)
systemctl --version | head -1
recovery() {
    socket=/run/tunvexa/network.sock
    state=/var/lib/tunvexa-network
    provision=/lab/tunvexa-provision
    helper=/usr/libexec/tunvexa-helper
    service=/etc/systemd/system/tunvexa-network@.service
    listener=/etc/systemd/system/tunvexa-network.socket
    accounts=/lab/tunvexa-sysusers.conf
    reject 1 "$provision" install --yes
    systemd-sysusers --dry-run "$accounts"
    ! grep -q '^tunvexa-' /etc/passwd || exit 1
    ! grep -q '^tunvexa-' /etc/group || exit 1
    systemd-sysusers "$accounts"
    grep -q '^tunvexa-net:!' /etc/shadow
    grep -Eq '^tunvexa-control:x:[0-9]+:$' /etc/group
    netuid=$(id -u tunvexa-net)
    netgid=$(id -g tunvexa-net)
    controlgid=$(awk -F: '$1=="tunvexa-control"{print $3}' /etc/group)
    export netuid netgid controlgid
    test "$netuid" -gt 0 && test "$netgid" -gt 0 && test "$controlgid" -gt 0 || exit 1
    test "$controlgid" != "$netgid"
    before=$(sha256sum /etc/passwd /etc/group /etc/shadow)
    systemd-sysusers "$accounts"
    test "$before" = "$(sha256sum /etc/passwd /etc/group /etc/shadow)"
    cp /etc/group /run/saved-group
    echo "foreign:x:$netgid:" >>/etc/group
    reject 1 "$provision" install --yes
    cp /run/saved-group /etc/group
    echo "foreign:x:12341:tunvexa-net" >>/etc/group
    reject 1 "$provision" install --yes
    cp /run/saved-group /etc/group
    test ! -e "$helper"
    systemd-sysusers --inline 'm lab tunvexa-control'
    echo "PASS dynamic service identities, locked login, empty access group, repeat and conflict checks"
    reject 1 user "$provision" install --yes
    reject 1 "$provision" install
    "$provision" install --dry-run
    test ! -e "$helper"
    printf outside >"$listener"
    reject 1 "$provision" install --yes
    test "$(cat "$listener")" = outside
    rm "$listener"
    ln -s /dev/null "$helper"
    reject 1 "$provision" install --yes
    test -L "$helper"
    rm "$helper"
    cp /lab/tunvexa-helper /lab/saved
    echo modified >>/lab/tunvexa-helper
    reject 1 "$provision" install --yes
    mv /lab/saved /lab/tunvexa-helper
    "$provision" install --yes
    "$provision" install --yes
    test "$(stat -c %u:%g:%a "$helper")" = "0:0:755"
    cmp /lab/tunvexa-helper "$helper"
    cmp /lab/tunvexa-network.socket "$listener"
    cmp /lab/tunvexa-network@.service "$service"
    systemctl daemon-reload
    test ! -e "$socket"
    reject 4 user /lab/tunvexa recover
    reject 3 user /lab/tunvexa recover --yes
    mkdir -p "$state"
    chmod 700 "$state"
    chown "$netuid:$netgid" "$state"
    policy=/etc/tunvexa-network/policy.json
    mkdir /etc/tunvexa-network
    chown "0:$netgid" /etc/tunvexa-network
    chmod 750 /etc/tunvexa-network
    printf %s '{"Version":1,"UID":1000,"SSH":"192.0.2.2 34219 192.0.2.1 43210","Policy":{"Endpoint":"192.0.2.2:14443","MTU":1400,"Include":null,"Confirmation":0}}' >"$policy"
    chmod 640 "$policy"
    chown "0:$netgid" "$policy"
    systemctl start tunvexa-network.socket
    test -S "$socket"
    reject 1 "$provision" uninstall --yes
    test "$(stat -c %u:%g:%a "$socket")" = "0:$controlgid:660"
    reject 4 /usr/bin/setpriv --reuid=1001 --regid=1001 --clear-groups --no-new-privs /lab/tunvexa recover --yes
    reject 4 /usr/bin/setpriv --reuid=1001 --regid=1001 --groups="$controlgid" --no-new-privs /lab/tunvexa recover --yes
    user /lab/tunvexa recover --yes --json | grep -q 'No network recovery journal'
    reject 1 user cat "$policy"
    reject 1 /usr/bin/setpriv --reuid="$netuid" --regid="$netgid" --clear-groups --no-new-privs test -w "$policy"
    cp "$policy" "$state/policy.json"
    chown "$netuid:$netgid" "$state/policy.json"
    chmod 600 "$state/policy.json"
    chmod 660 "$policy"
    reject 4 user /lab/tunvexa recover --yes
    chmod 640 "$policy"
    chown "$netuid:$netgid" "$policy"
    reject 4 user /lab/tunvexa recover --yes
    chown "0:$netgid" "$policy"
    mv "$policy" "$policy.saved"
    reject 4 user /lab/tunvexa recover --yes
    ln -s "$policy.saved" "$policy"
    reject 4 user /lab/tunvexa recover --yes
    rm "$policy"
    ln "$policy.saved" "$policy"
    reject 4 user /lab/tunvexa recover --yes
    rm "$policy.saved" "$state/policy.json"
    user /lab/tunvexa recover --yes --json | grep -q 'No network recovery journal'
    echo "PASS administrator policy, helper write refusal, insecure mode, ownership, missing file and link rejection"
    /bin/sh /lab/recovery-guest.sh
    printf corrupted >"$state/network.json"
    chmod 600 "$state/network.json"
    chown "$netuid:$netgid" "$state/network.json"
    reject 7 user /lab/tunvexa recover --yes
    test "$(cat "$state/network.json")" = corrupted
    systemctl stop tunvexa-network.socket
    test ! -e "$socket"
    reject 1 "$provision" uninstall --yes
    test "$(cat "$state/network.json")" = corrupted
    rm "$state/network.json"
    cp "$service" /run/saved-unit
    echo changed >>"$service"
    reject 1 "$provision" uninstall --yes
    test -x "$helper"
    cp /run/saved-unit "$service"
    "$provision" uninstall --dry-run
    test -f "$listener"
    "$provision" uninstall --yes
    "$provision" uninstall --yes
    test ! -e "$listener" && test ! -e "$service" && test ! -e "$helper" || exit 1
    test -s "$policy"
    systemctl daemon-reload
    test "$(systemctl show -p LoadState --value tunvexa-network.socket)" = not-found
    echo "PASS verified inactive recovery helper install, conflicts, guarded removal and policy retention"
    echo "PASS systemd recovery socket, independent service UID, no journal, foreign UID and corruption refusal"
}
if [ ! -f /home/first ]; then
    memory cold
    recovery
    memory exercised
    user /lab/tunvexa install --user --yes
    user "$app" engines verify
    reject 4 user "$app" service start --user --json
    reject 7 user /lab/tunvexa service start --user --yes
    reject 7 user env XDG_DATA_HOME=/tmp "$app" service start --user --yes
    reject 3 user env XDG_RUNTIME_DIR=/tmp "$app" service start --user --yes
    units="$HOME/.config/systemd/user"
    user mkdir "$units/$unit.d"
    user sh -c 'printf "[Service]\nEnvironment=TVX_TEST=1\n" >"$1"' lab "$units/$unit.d/override.conf"
    reject 7 change start
    user rm "$units/$unit.d/override.conf"
    user mkdir "$units/default.target.wants"
    link="$units/default.target.wants/$unit"
    user ln -s /dev/null "$link"
    reject 7 change enable
    test "$(readlink "$link")" = /dev/null
    user rm "$link"
    echo "PASS refusal of unconfirmed, uninstalled, overridden and foreign service operations"
    change enable
    change enable
    manager is-enabled "$unit"
    test "$(manager show -p ActiveState --value "$unit")" = inactive
    change start
    wait_idle 0
    old="$current"
    change start
    wait_idle 0
    test "$old" = "$current"
    echo "$boot" >/home/first
    sync
    echo TVX_SYSTEMD_INSTALLED
    trap - EXIT
    reboot -f
else
    test "$(cat /home/first)" != "$boot"
    manager is-enabled "$unit"
    wait_idle 0
    memory restarted
    echo "PASS auto-start after reboot in a fresh systemd user manager"
    old="$current"
    manager kill --signal=KILL --kill-whom=main "$unit"
    wait_idle "$old"
    test "$(manager show -p NRestarts --value "$unit")" -ge 1
    echo "PASS automatic restart after SIGKILL with new PID and checked IPC"
    change restart
    wait_idle "$current"
    change stop
    change stop
    test ! -e "$HOME/.local/share/tunvexa/foreground.sock"
    change start
    wait_idle 0
    old="$current"
    change disable
    change disable
    wait_idle 0
    test "$old" = "$current"
    test "$(manager show -p UnitFileState --value "$unit")" = disabled
    change stop
    user /lab/tunvexa uninstall --user --yes
    manager daemon-reload
    test ! -e "$app"
    test ! -e "$HOME/.config/systemd/user/$unit"
    test "$(manager show -p LoadState --value "$unit")" = not-found
    echo "PASS manual restart, stop, start, disable and uninstall"
    echo TVX_SYSTEMD_PASS
    trap - EXIT
    poweroff -f
fi
"""


def extra_peers(root, listeners, remote, tls):
    # Build the server and client independently. Use only disposable test
    # credentials and keep every share URI inside the private guest image.
    cases = []
    for port, label in enumerate(EXTRA, 14500):
        proto, _, kind = label.partition("-")
        carrier = "udp" if proto in ("tuic", "hysteria2") else "tcp"
        policy = dict(Protocol=proto, SNI="peer.test", IPv4="198.18.1.10:18443", IPv6="[2001:db8:1::10]:18443")
        user = {}
        if proto in ("vless", "vmess", "tuic"):
            user["uuid"] = str(uuid.uuid4())
        if proto not in ("vless", "vmess"):
            user["password"] = secrets.token_hex(20)
        inbound = dict(type=proto, listen=remote, listen_port=port, users=[user], tls=tls)
        query = "sni=peer.test&security=tls"
        path = ""
        if kind == "vision":
            user["flow"] = policy["Flow"] = "xtls-rprx-vision"
            query += "&flow=xtls-rprx-vision"
        elif kind:
            policy["Transport"] = kind
            query += "&type=" + kind
            if kind == "grpc":
                path = "lab"
                inbound["transport"] = dict(type=kind, service_name=path)
                query += "&serviceName=lab"
            else:
                path = "/lab"
                inbound["transport"] = dict(type=kind, path=path)
                query += "&path=%2Flab"
        if label in ("shadowsocks", "ss2022"):
            carrier = "tcp+udp"
            method = "aes-256-gcm" if label == "shadowsocks" else "2022-blake3-aes-128-gcm"
            secret = secrets.token_hex(20) if label == "shadowsocks" else base64.b64encode(secrets.token_bytes(16)).decode()
            policy.update(Protocol="shadowsocks", SNI="", Method=method)
            inbound = dict(type="shadowsocks", listen=remote, listen_port=port, method=method, password=secret)
            token = base64.urlsafe_b64encode(f"{method}:{secret}".encode()).decode().rstrip("=")
            uri = f"ss://{token}@{remote}:{port}"
        elif proto == "vmess":
            fields = dict(v=2, add=remote, port=port, id=user["uuid"], aid=0, net=kind,
                          type="gun" if kind == "grpc" else "none", path=path, tls="tls", sni="peer.test")
            uri = "vmess://" + base64.b64encode(json.dumps(fields).encode()).decode()
        else:
            auth = ":".join(user[k] for k in ("uuid", "password") if k in user)
            uri = f"{proto}://{auth}@{remote}:{port}?{query}"
        (root / "root" / label).write_text(uri)
        listeners.append(inbound)
        cases.append(f"{label} {port} {carrier} " + json.dumps(policy, separators=(",", ":")))
    (root / "root/cases").write_text("\n".join(cases) + "\n")


def populate(root, out):
    for directory in ("bin", "usr/bin", "usr/lib/systemd/user", "etc/systemd/system", "lab",
                      "proc", "dev", "sys", "run", "tmp", "home", "var", "root"):
        (root / directory).mkdir(parents=True, exist_ok=True)

    def put(src):
        dst = root / src.relative_to("/")
        dst.parent.mkdir(parents=True, exist_ok=True)
        if not dst.exists():
            shutil.copyfile(src, dst)

    put(Path("/etc/protocols"))
    populate_modules(root)
    for name in ("/usr/bin/systemd-sysusers", "/usr/sbin/nologin", "/usr/bin/getconf", "/usr/bin/ip", "/usr/bin/ss", "/usr/sbin/nft", "/usr/bin/ssh", "/usr/bin/ssh-keygen",
                 "/usr/bin/unshare", "/usr/bin/nsenter", "/usr/lib/x86_64-linux-gnu/libseccomp.so.2", "/usr/lib/x86_64-linux-gnu/libmount.so.1", "/usr/lib/x86_64-linux-gnu/libkmod.so.2",
                 "/usr/lib/x86_64-linux-gnu/libcap.so.2", "/usr/bin/systemctl", "/usr/bin/setpriv", "/usr/lib/systemd/systemd",
                 "/usr/lib/systemd/systemd-executor", "/usr/lib/systemd/systemd-shutdown"):
        put(Path(name))
        listing = sp.check_output(["ldd", name], env={"LANG": "C", "PATH": "/usr/bin"}, text=True)
        if "not found" in listing:
            raise RuntimeError("Missing VM dependency")
        for library in re.findall(r"(/\S+) \(0x[0-9a-f]+\)", listing):
            put(Path(library))
    for unit in ("sysinit.target", "basic.target", "sockets.target", "paths.target", "timers.target", "slices.target"):
        put(Path("/usr/lib/systemd/system") / unit)
    for unit in ("default.target", "basic.target", "sockets.target", "timers.target",
                 "paths.target", "shutdown.target", "exit.target", "systemd-exit.service", "app.slice", "session.slice"):
        put(Path("/usr/lib/systemd/user") / unit)
    shutil.copyfile(Path("scripts/recovery-guest.sh"), root / "lab/recovery-guest.sh")
    shutil.copyfile(Path("scripts/tunnel-guest.sh"), root / "lab/tunnel-guest.sh")
    for name in ("tunvexa", "tunvexa-core", "network.test", "lab-server-systemd"):
        shutil.copyfile(out / name, root / "lab" / name)
    (root / "usr/libexec").mkdir(exist_ok=True)
    for name in ("tunvexa-sysusers.conf", "tunvexa-network.socket", "tunvexa-network@.service", "tunvexa-helper", "tunvexa-provision"):
        shutil.copyfile(out / name, root / "lab" / name)
    shutil.copyfile("/usr/bin/busybox", root / "bin/busybox")
    (root / "bin/sh").symlink_to("busybox")
    for name, value in {
        "etc/passwd": "root:x:0:0:root:/root:/bin/sh\nlab:x:1000:1000:lab:/home/lab:/bin/sh\n",
        "etc/group": "root:x:0:\nlab:x:1000:\n",
        "etc/nsswitch.conf": "passwd: files\ngroup: files\nhosts: files\n",
        "etc/os-release": 'NAME="Tunvexa systemd lab"\nID=tvxlab\n',
        "etc/machine-id": secrets.token_hex(16) + "\n",
        "etc/systemd/system/user@1000.service": USER,
        "etc/systemd/system/guest.service": TEST,
        "init": INIT,
        "lab/verify": VERIFY,
    }.items():
        (root / name).write_text(value)
    for item in root.rglob("*"):
        if not item.is_symlink():
            item.chmod(0o755 if item.is_dir() or item.parent.name in ("bin", "sbin", "lab", "systemd", "lib64", "libexec")
                       or item.name == "init" or item.name.endswith(".so") or ".so." in item.name else 0o644)


    for name in ("tunvexa-sysusers.conf", "tunvexa-network.socket", "tunvexa-network@.service"):
        (root / "lab" / name).chmod(0o644)

    # Ephemeral TLS and profile material exists only in this guest image.
    cert = root / "etc/ssl/certs/ca-certificates.crt"
    cert.parent.mkdir(parents=True, exist_ok=True, mode=0o755)
    for directory in (cert.parent, cert.parent.parent):
        directory.chmod(0o755)
    sp.run(["openssl", "req", "-x509", "-nodes", "-newkey", "rsa:2048",
            "-subj", "/CN=peer.test", "-addext",
            "subjectAltName=IP:198.18.1.10,IP:2001:db8:1::10,DNS:peer.test",
            "-days", "1", "-keyout", root / "root/peer-key", "-out", cert],
           check=True, stderr=sp.DEVNULL)
    cert.chmod(0o644)
    ident = str(uuid.uuid4())
    remote = "192.0.2.2"
    tls = dict(enabled=True, certificate_path="/etc/ssl/certs/ca-certificates.crt",
               key_path="/run/peer-key")
    listeners = [dict(type=name, listen=remote, listen_port=port, users=[dict(uuid=ident)], tls=tls)
                 for name, port in (("vless", 14443), ("vmess", 14444))]
    extra_peers(root, listeners, remote, tls)
    (root / "root/peer.json").write_text(json.dumps(dict(inbounds=listeners, outbounds=[dict(type="direct")])))
    (root / "root/vless").write_text(f"vless://{ident}@{remote}:14443?security=tls&sni=peer.test")
    (root / "root/rotated").write_text(f"vless://{uuid.uuid4()}@{remote}:14443?security=tls&sni=peer.test")
    vmess = dict(v="2", ps="split", add=remote, port="14444", id=ident, aid="0", net="tcp",
                 type="none", tls="tls", sni="peer.test", scy="auto")
    (root / "root/vmess").write_bytes(b"vmess://" + base64.b64encode(json.dumps(vmess).encode()))
    (root / "root/unlock").write_text(secrets.token_hex(32))


def main(out, kernel):
    ram = os.getenv("TVX_GUEST_MIB", "1536")
    if ram not in {"512", "1024", "1536"}:
        sys.exit("TVX_GUEST_MIB must be 512, 1024 or 1536")
    if (not __debug__ or not os.geteuid()
            or hashlib.sha256(kernel.read_bytes()).hexdigest() != KERNEL):
        sys.exit("Run unprivileged with assertions and the verified lab kernel")
    os.umask(0o077)
    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        root = work / "root"
        populate(root, out)
        files = b"".join(os.fsencode(str(x.relative_to(root))) + b"\0" for x in root.rglob("*"))
        image = work / "lab.cpio"
        with image.open("wb") as stream:
            sp.run(["cpio", "--null", "--quiet", "-o", "-H", "newc", "--owner=0:0"],
                   input=files, stdout=stream, cwd=root, check=True)
        # Reduce transient memory pressure before PID 1 starts on both boots.
        if ram in {"512", "1024"}:
            compressed = work / "lab.cpio.gz"
            with image.open("rb") as src, gzip.open(compressed, "wb", compresslevel=1) as dst:
                shutil.copyfileobj(src, dst)
            image = compressed
        with (work / "home.ext4").open("xb") as file:
            file.truncate(128 << 20)
        sp.run(["/usr/sbin/mke2fs", "-t", "ext4", "-q", work / "home.ext4"], check=True)
        args = ["qemu-system-x86_64", "-nodefaults", "-enable-kvm", "-cpu", "host", "-smp", "2",
                "-m", ram, "-nic", "none", "-drive", "if=virtio,format=raw,file=home.ext4",
                "-display", "none", "-serial", "stdio", "-kernel", kernel, "-initrd", image,
                "-append", "console=ttyS0 quiet tvxlab=systemd"]
        with (work / "serial").open("w+b") as serial:
            try:
                sp.run(args, cwd=work, stdin=sp.DEVNULL, stdout=serial, stderr=sp.STDOUT,
                       timeout=305, check=True)
            finally:
                serial.seek(0)
                data = serial.read().decode(errors="replace").replace("\r", "")
                # Keep terminal control sequences and transient machine identifiers
                # from systemd's serial console out of test output.
                for line in data.splitlines():
                    if "terminal_linux_test.go:" in line or line.startswith(('{"schema_version"', "systemd ", "TVX_SYSTEMD_", "PASS ", "Verified sing-box")):
                        print(ascii(line)[1:-1])
        samples = re.findall(r"^TVX_SYSTEMD_KIB (\w+) (\d+) (\d+)$", data, re.MULTILINE)
        if ([stage for stage, _, _ in samples] != ["cold", "exercised", "restarted"]
                or any(not (0 < int(avail) <= int(total) <= int(ram) * 1024
                            and int(total) > int(ram) * 768) for _, total, avail in samples)
                or re.search(r"Out of memory:|oom-kill:|invoked oom-killer|Kernel panic|Killed process \d+", data)):
            sys.exit("Missing or invalid systemd guest memory sample or kernel OOM")
        if (data.count("PASS dynamic service identities") != 1
                or data.count("PASS verified inactive recovery helper") != 1
                or data.count("PASS administrator policy") != 1 or "TVX_SYSTEMD_FAIL" in data or "PASS managed tunnel rollback" not in data
                or "PASS installed user unit supervised split tunnel" not in data
                or any(data.splitlines().count("PASS approved tunnel " + label) != 1 for label in EXTRA)
                or data.count("PASS installed terminal review") != 1
                or data.count("PASS lost primary SSH") != 1
                or data.count("PASS daemon and guard SIGKILL") != 1
                or data.count("PASS owner-only peer access") != 2
                or "PASS rejected credential rotation" not in data
                or data.count("PASS measured tunnel") != 6 or data.count("TVX_SYSTEMD_INSTALLED") != 1
                or data.count("TVX_SYSTEMD_PASS") != 1):
            sys.exit("User manager lab did not pass")


if __name__ == "__main__":
    main(*(Path(x).absolute() for x in sys.argv[1:]))
