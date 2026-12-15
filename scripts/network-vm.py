"""Run Tunvexa in an ephemeral 2-vCPU KVM guest, isolated from the host network."""
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import socket
import subprocess as sp
import sys
import tempfile
import time

from guest_modules import populate_modules

KERNEL = "f913bd9c704ac8a5fc7f06603d8edc5f93714e9ebadade2a846c4cb0beb410a3"


def populate(root, out):
    for folder in ("etc", "bin", "usr/sbin", "usr/bin", "dev", "proc", "sys", "run", "tmp",
                   "home", "lab", "lib64", "usr/lib/x86_64-linux-gnu", "var/empty", "mods"):
        (root / folder).mkdir(parents=True, exist_ok=True)

    def put(src):
        dst = root / src.relative_to("/")
        dst.parent.mkdir(parents=True, exist_ok=True)
        if not dst.exists():
            shutil.copyfile(src, dst)

    def libs(src):
        text = sp.check_output(["ldd", src], env={"LANG": "C", "PATH": "/usr/bin"}, text=True)
        if "not found" in text:
            raise RuntimeError("Missing VM dependency")
        for library in re.findall(r"(/\S+) \(0x[0-9a-f]+\)", text):
            put(Path(library))

    for name in ("ip", "ss", "unshare", "setpriv", "nsenter", "mount", "ssh", "ssh-keygen",
                 "openssl", "python3", "../sbin/nft"):
        tool = Path(os.path.normpath("/usr/bin/" + name))
        put(tool)
        libs(tool)
    put(Path("/etc/protocols"))
    stdlib = Path("/usr/lib/python3.14")
    for item in stdlib.rglob("*"):
        if item.suffix in (".py", ".so") and item.is_file() and not item.is_symlink():
            put(item)
            if item.suffix == ".so":
                libs(item)
    shutil.copyfile("/usr/bin/busybox", root / "bin/busybox")
    (root / "bin/sh").symlink_to("busybox")
    for name in ("tunvexa", "tunvexa-core", "tunvexa-helper", "lab-server", "network.test", "engine.test"):
        shutil.copyfile(out / name, root / "lab" / name)
    for name in ("cli-test.py", "network-test.py", "terminal_metrics.py", "guest-service.py"):
        shutil.copyfile(Path("scripts") / name, root / "lab" / name)
    (root / "etc/passwd").write_text("root:x:0:0:root:/:/bin/sh\nlab:x:1000:1000:lab:/home/lab:/bin/sh\n")
    (root / "etc/group").write_text("root:x:0:\nlab:x:1000:\n")
    (root / "etc/hosts").write_text("127.0.0.1 localhost\n")
    (root / "etc/resolv.conf").write_text("")
    (root / "etc/nsswitch.conf").write_text("hosts: files dns\npasswd: files\ngroup: files\n")
    (root / "etc/lab.cnf").write_text("[req]\ndistinguished_name = dn\n[dn]\n")
    populate_modules(root)
    for folder in root.rglob("*"):
        if not folder.is_symlink():
            folder.chmod(0o755 if folder.is_dir() or folder.parent.name in ("bin", "sbin", "lab", "lib64")
                         or ".so" in folder.name else 0o644)
    (root / "init").write_text(r"""#!/bin/sh
set -eu
export PATH=/usr/bin:/usr/sbin:/bin HOME=/home/lab LANG=C OPENSSL_CONF=/etc/lab.cnf
export PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 PYTHON_COLORS=0
/bin/busybox --install -s /bin
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev
grep -qw tvxlab=network /proc/cmdline
mount -t ext4 /dev/vda /home
mkdir -p /dev/net /dev/pts /home/lab /run/tvx
mount -t devpts devpts /dev/pts
test -c /dev/net/tun || mknod /dev/net/tun c 10 200
chmod 666 /dev/net/tun /dev/ptmx
ln -s /proc/self/fd /dev/fd
chmod 755 /
chmod 1777 /tmp
chown 1000:1000 /home/lab /run/tvx /lab/tunvexa /lab/tunvexa-core
chmod 700 /home/lab /run/tvx
for f in /mods/*.ko; do insmod "$f"; done
ip link set lo up
ulimit -n 16384
memory() {
    awk -v point="$1" '/^MemTotal:/ {total=$2} /^MemAvailable:/ {available=$2}
      END {print "TVX_MEMORY_KIB", point, total, available}' /proc/meminfo
}
user() { /usr/bin/setpriv --reuid=1000 --regid=1000 --clear-groups --no-new-privs "$@"; }
if [ -f /home/lab/prior ]; then
    if python3 /lab/guest-service.py &&
       TVX_BOOT_CASE=recover user python3 /lab/network-test.py /lab; then
        memory restored
        echo TVX_REBOOT_PASS
    fi
    poweroff -f
fi
(
  for suffix in "" -expire; do
    while [ ! -f "/run/tvx/suspend$suffix" ]; do sleep .1; done
    echo deep > /sys/power/mem_sleep
    echo mem > /sys/power/state
    touch "/run/tvx/resumed$suffix"
  done
) &
cd /lab
memory cold
if user python3 terminal_metrics.py /lab/tunvexa &&
   TVX_LINK_LOSS=1 TVX_VM_SLEEP=1 user python3 network-test.py /lab &&
   TVX_SAMPLE_SECONDS=30 user python3 cli-test.py /lab/tunvexa &&
   python3 guest-service.py; then
    memory exercised
    echo TVX_NETWORK_VM_PASS
    (
      while [ ! -f /run/tvx/reboot ]; do sleep .05; done
      reboot -f
    ) &
    TVX_BOOT_CASE=interrupt user python3 network-test.py /lab || echo TVX_INTERRUPT_FAILED
else
    echo TVX_NETWORK_VM_FAIL
fi
poweroff -f
""")
    (root / "init").chmod(0o700)


def run_guest(work, kernel, image, ram):
    # QMP wakeup and serial capture are entirely independent of guest networking.
    qmp = str(work / "monitor.sock")
    disk = work / "home.ext4"
    with disk.open("xb") as file:
        file.truncate(128 << 20)
    sp.run(["/usr/sbin/mke2fs", "-t", "ext4", "-q", disk], check=True)
    args = ["qemu-system-x86_64", "-nodefaults", "-drive", "if=virtio,format=raw,file=home.ext4", "-display", "none", "-enable-kvm",
            "-cpu", "host", "-smp", "2", "-m", ram, "-nic", "none", "-serial", "stdio",
            "-qmp", "unix:" + qmp + ",server=on,wait=off", "-kernel", kernel, "-initrd", image,
            "-append", "console=ttyS0 quiet panic=1 tvxlab=network"]
    with (work / "serial").open("w+b") as serial:
        proc = sp.Popen(args, cwd=work, stdin=sp.DEVNULL, stdout=serial, stderr=sp.STDOUT)
        slept = resumed = 0
        resets = 0
        try:
            with socket.socket(socket.AF_UNIX) as control:
                for _ in range(100):
                    if Path(qmp).exists() or proc.poll() is not None:
                        break
                    time.sleep(.05)
                control.connect(qmp)
                control.settimeout(180)
                with control.makefile("rb") as events:
                    if "QMP" not in json.loads(events.readline()):
                        raise RuntimeError("Invalid QMP greeting")
                    control.sendall(b'{"execute":"qmp_capabilities"}\n')
                    for line in events:
                        msg = json.loads(line)
                        if "error" in msg:
                            raise RuntimeError("QMP rejected operation")
                        if msg.get("event") == "RESET":
                            resets += 1
                            if resets > 2:
                                raise RuntimeError("Unexpected boot loop")
                        if msg.get("event") == "SUSPEND":
                            slept += 1
                            time.sleep(2 if slept == 1 else 4)
                            control.sendall(b'{"execute":"system_wakeup"}\n')
                        if msg.get("event") == "WAKEUP":
                            resumed += 1
            proc.wait(timeout=5)
        finally:
            if proc.poll() is None:
                proc.kill()
                proc.wait()
            serial.seek(0)
            output = serial.read().decode(errors="replace").replace("\r", "")
            print(output[-12000:])
        snapshots = re.findall(r"^TVX_MEMORY_KIB (\w+) (\d+) (\d+)$", output, re.MULTILINE)
        if ([stage for stage, _, _ in snapshots] != ["cold", "exercised", "restored"]
                or any(not (0 < int(avail) <= int(total) <= int(ram) * 1024
                            and int(total) > int(ram) * 768) for _, total, avail in snapshots)
                or re.search(r"Out of memory:|oom-kill:|Killed process \d+", output)):
            sys.exit("Missing or invalid guest memory sample or kernel OOM")
        if (slept != 2 or resumed != 2 or not resets or "TVX_NETWORK_VM_PASS" not in output
                or "TVX_ACTIVE_TUN_CONFIRMED" not in output or "TVX_INTERRUPT_FAILED" in output
                or "TVX_REBOOT_PASS" not in output or proc.returncode):
            sys.exit("Network VM did not pass")
        print(f"PASS two QMP SUSPEND and WAKEUP pairs plus RESET at {ram} MiB")


if __name__ == "__main__":
    out, kernel = [Path(arg).absolute() for arg in sys.argv[1:]]
    ram = os.getenv("TVX_GUEST_MIB", "1024")
    if ram not in {"512", "1024"}:
        sys.exit("TVX_GUEST_MIB must be 512 or 1024")
    if not __debug__ or not os.geteuid() or hashlib.sha256(kernel.read_bytes()).hexdigest() != KERNEL:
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
        if ram == "512":
            # Limit peak early boot memory while the kernel unpacks the root.
            compressed = work / "lab.cpio.gz"
            with image.open("rb") as src, gzip.open(compressed, "wb", compresslevel=1) as dst:
                shutil.copyfileobj(src, dst)
            image = compressed
        run_guest(work, kernel, image, ram)
