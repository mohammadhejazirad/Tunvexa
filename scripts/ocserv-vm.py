"""Ubuntu amd64 AnyConnect-compatible lab. No guest NIC, shared disks or persistent credentials."""
from hashlib import sha256
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess as sp
import sys
import tempfile

artifacts = Path(sys.argv[2]).absolute()
oc = artifacts / "oc/usr"
kernel = artifacts / "kernel/boot/vmlinuz-7.0.0-48-generic"
account_binary = oc / "bin/ocpasswd"
pins = {
    kernel: "f913bd9c704ac8a5fc7f06603d8edc5f93714e9ebadade2a846c4cb0beb410a3",
    account_binary: "9ea5be4fb6842c8efc295bfd7fd175316c08a014d268e583922da6cb080d49ec",
    oc / "sbin/ocserv": "ce92ee26abd1914d8c5e84b1c6513a45e624357b3890bd16f13badd230e72f74",
    oc / "sbin/ocserv-worker": "47db28b81ecf754ffdb07025afb3861318cf90ba49a3f711a1339101d70e76c8",
    Path("/usr/sbin/openconnect"): "bbb9f251b871b641a27f5138bd1a63fff379dac802f3a0c54c1eb810adc0463d",
}
for path, digest in pins.items():
    if sha256(path.read_bytes()).hexdigest() != digest:
        raise ValueError("Unexpected lab binary")
os.umask(0o077)
with tempfile.TemporaryDirectory() as work:
    root = Path(work) / "root"
    for folder in ["etc", "bin", "usr/sbin", "usr/bin", "dev", "proc", "sys", "run", "tmp",
                   "var/log", "var/lib", "users", "lib64", "usr/lib/x86_64-linux-gnu"]:
        (root / folder).mkdir(parents=True, exist_ok=True)
    env = dict(PATH="/usr/bin:/usr/sbin", LANG="C", LD_LIBRARY_PATH=str(oc / "lib/x86_64-linux-gnu"))
    for source in [oc / "sbin/ocserv", oc / "sbin/ocserv-worker", Path("/usr/sbin/openconnect"), Path("/usr/bin/ip")]:
        shutil.copy(source, root / "usr" / source.parent.name / source.name)
        text = sp.check_output(["ldd", source], env=env, text=True)
        assert "not found" not in text
        for library in re.findall(r"(/\S+) \(0x[0-9a-f]+\)", text):
            path = Path(library)
            if path.is_relative_to(oc):
                dest = root / "usr/lib/x86_64-linux-gnu" / path.name
            else:
                dest = root / path.relative_to("/")
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(path, dest)
            dest.chmod(0o755)
    shutil.copy("/usr/bin/busybox", root / "bin/busybox")
    (root / "bin/sh").symlink_to("busybox")
    (root / "usr/bin/true").symlink_to("/bin/busybox")
    shutil.copy(sys.argv[1], root / "oc.test")
    (root / "etc/passwd").write_text("root:x:0:0:root:/:/bin/sh\nworker:x:101:101:worker:/:/bin/sh\n")
    (root / "etc/group").write_text("root:x:0:\nworker:x:101:\n")
    (root / "etc/hosts").write_text("127.0.0.1 localhost\n")
    (root / "etc/nsswitch.conf").write_text("hosts: files\npasswd: files\ngroup: files\n")
    (root / "veth.ko").write_bytes(sp.check_output(["zstd", "-dc", "/lib/modules/7.0.0-48-generic/kernel/drivers/net/veth.ko.zst"]))
    password = secrets.token_hex(18)
    (root / "credential").write_text(password)
    sp.run([account_binary, "-c", root / "pass", "-g", "Lab", "tester"],
           input=(password + "\n" + password + "\n").encode(), env=env, check=True)
    sp.run(["openssl", "req", "-x509", "-nodes", "-newkey", "rsa:2048", "-subj", "/CN=lab",
            "-addext", "subjectAltName=IP:192.0.2.2", "-days", "1", "-keyout", "key", "-out", "cert"],
           cwd=root, check=True, stderr=sp.DEVNULL)
    (root / "users/tester").write_text("explicit-ipv4 = 10.77.0.20\n")
    (root / "oc.conf").write_text("""auth = "plain[passwd=/pass]"
tcp-port = 14443
sec-mod-scale = 1
run-as-user = worker
run-as-group = worker
socket-file = /run/sec
server-cert = /cert
server-key = /key
ca-cert = /cert
device = vpns
ipv4-network = 10.77.0.0
ipv4-netmask = 255.255.255.0
config-per-user = /users/
ping-leases = false
use-occtl = false
pid-file = /run/ocserv.pid
select-group = Lab
cisco-client-compat = true
""")
    (root / "init").write_text("""#!/bin/sh
set -eu
export PATH=/bin:/usr/bin:/usr/sbin
/bin/busybox --install -s /bin
chmod 755 /run /bin /usr /usr/bin /usr/sbin /etc /var /var/log
ulimit -n 16384
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev
mkdir -p /dev/net
test -c /dev/net/tun || mknod /dev/net/tun c 10 200
ln -s /proc/self/fd /dev/fd
insmod /veth.ko
/usr/bin/ip link set lo up
unshare -n sleep 80 &
server=$!
sleep .2
/usr/bin/ip link add client type veth peer name gateway
/usr/bin/ip link set gateway netns "$server"
/usr/bin/ip addr add 192.0.2.1/24 dev client
/usr/bin/ip link set client up
nsenter -t "$server" -n /usr/bin/ip addr add 192.0.2.2/24 dev gateway
nsenter -t "$server" -n /usr/bin/ip link set gateway up
nsenter -t "$server" -n /usr/bin/ip link set lo up
nsenter -t "$server" -n nc -ll -p 19876 -e /bin/cat &
nsenter -t "$server" -n /usr/sbin/ocserv -f --log-stderr -c /oc.conf >/run/oc.log 2>&1 &
sleep .6
if TVX_OC_VM=1 /oc.test -test.run=^TestOCGateway$ -test.v; then
 echo TVX_VM_PASS
else
 grep -Ei 'error|failed|cannot|initialized|listening|invalid|permission' /run/oc.log | head -15
 echo TVX_VM_FAIL
fi
poweroff -f
""")
    (root / "init").chmod(0o700)
    image = Path(work) / "lab.cpio"
    files = b"".join(os.fsencode(str(x.relative_to(root))) + b"\0" for x in root.rglob("*"))
    with image.open("wb") as stream:
        sp.run(["cpio", "--null", "--quiet", "-o", "-H", "newc", "--owner=0:0"],
               input=files, stdout=stream, cwd=root, check=True)
    result = sp.run(["qemu-system-x86_64", "-nodefaults", "-no-reboot", "-display", "none",
                     "-enable-kvm", "-cpu", "host", "-smp", "2", "-m", "1024", "-nic", "none",
                     "-serial", "stdio", "-kernel", kernel, "-initrd", image,
                     "-append", "console=ttyS0 quiet panic=1 tvxlab=ocserv"],
                    stdin=sp.DEVNULL, capture_output=True, timeout=70)
    output = (result.stdout + result.stderr).decode(errors="replace").replace(password, "[redacted]")
    print(output[-1800:])
    if "TVX_VM_PASS" not in output or result.returncode:
        sys.exit("OpenConnect VM did not pass")
