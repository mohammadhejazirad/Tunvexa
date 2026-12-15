"""Install locally produced packages in a temporary pacman root or Alpine KVM guest."""
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tarfile
import tempfile
import zlib


def digest(file):
    return hashlib.sha256(file.read_bytes()).hexdigest()


def previous(work, out, kind, suffix):
    stage = work / "stage"
    docs = stage / "docs"
    docs.mkdir(parents=True)
    docs.chmod(0o755)
    for name in ("tunvexa", "tunvexa-core"):
        shutil.copyfile(out / "cross/linux-amd64" / name, stage / name)
        (stage / name).chmod(0o755)
    unit = Path("packaging/linux/systemd/tunvexad.service").read_text()
    (stage / "tunvexad.service").write_text(unit.replace("%h/.local/lib", "/usr/lib"))
    (docs / "NOTICE").write_bytes(Path("NOTICE").read_bytes())
    (docs / "NOTICE").chmod(0o644)
    (stage / "tunvexad.service").chmod(0o644)
    prior = work / ("revision-1." + suffix)
    sp.run([out / "nfpm", "package", "--config", "packaging/linux/nfpm.yaml",
            "--packager", kind, "--target", prior], check=True,
           env=dict(os.environ, TVX_ARCH="amd64", TVX_STAGE=str(stage), TVX_REV="1"))
    return prior


def pacman(work, out, package):
    root, db, cache, hooks = [work / name for name in ("root", "db", "cache", "hooks")]
    for folder in (root, db, cache, hooks):
        folder.mkdir()
    config = work / "pacman.conf"
    config.write_text("[options]\nArchitecture = x86_64\n")
    env = dict(os.environ, HOME=str(work), LC_ALL="C", GNUPGHOME=str(work / "keyring"))
    keys = work / "keyring"
    keys.mkdir(mode=0o700)
    command = ["unshare", "--map-root-user", "--mount", "--propagation", "private", "--net",
               "pacman", "--config", config, "--root", root, "--dbpath", db,
               "--cachedir", cache, "--gpgdir", keys, "--hookdir", hooks, "--logfile", work / "pacman.log", "--noconfirm"]
    vault = root / "home/test/vault"
    vault.parent.mkdir(parents=True)
    saved = os.urandom(64)
    vault.write_bytes(saved)
    prior = previous(work, out, "archlinux", "pkg.tar.zst")
    unsigned = sp.run([*command, "-U", prior], env=env, capture_output=True)
    assert unsigned.returncode != 0 and b"missing required signature" in unsigned.stderr
    print("PASS pacman rejected unsigned package")
    assert not (root / "usr/bin/tunvexa").exists()
    local = work / package.name
    shutil.copyfile(package, local)
    package = local
    try:
        gpg = ["gpg", "--homedir", keys, "--batch", "--pinentry-mode", "loopback", "--passphrase", ""]
        sp.run([*gpg, "--quick-generate-key", "Tunvexa ephemeral package test", "ed25519", "sign", "1d"],
               env=env, check=True)
        for file in (prior, package):
            sp.run([*gpg, "--detach-sign", file], env=env, check=True)
            sp.run([*gpg, "--verify", str(file)+".sig", file], env=env, check=True)
        wrong = work / "wrong.pkg.tar.zst"
        shutil.copyfile(package, wrong)
        shutil.copyfile(str(prior)+".sig", str(wrong)+".sig")
        rejected = sp.run([*command, "-U", wrong], input=b"n\n", env=env, capture_output=True)
        assert rejected.returncode and not (root / "usr/bin/tunvexa").exists()
        print("PASS pacman rejected incorrect signature")
    finally:
        sp.run(["gpgconf", "--homedir", keys, "--kill", "gpg-agent"], env=env, check=True)
    for candidate, version in ((prior, "0.0.0-1"), (package, "0.0.0-2"), (package, "0.0.0-2")):
        sp.run([*command, "-U", candidate], env=env, check=True)
        assert sp.check_output([*command, "-Q", "tunvexa-internal"], env=env).decode().split()[-1] == version
        docs = root / "usr/share/doc/tunvexa-internal"
        assert docs.stat().st_mode & 0o777 == 0o755
        assert (docs / "NOTICE").stat().st_mode & 0o777 == 0o644
        assert (root / "usr/bin/tunvexa").resolve() == root / "usr/lib/tunvexa/tunvexa"
        sp.run([root / "usr/bin/tunvexa", "engines", "verify"], check=True, env=env)
        assert vault.read_bytes() == saved
    sp.run([*command, "-R", "tunvexa-internal"], env=env, check=True)
    assert not (root / "usr/bin/tunvexa").is_symlink()
    assert not (root / "usr/lib/tunvexa").exists()
    assert not (root / "usr/lib/systemd/user/tunvexad.service").exists()
    assert not (root / "usr/share/doc/tunvexa-internal").exists()
    assert vault.read_bytes() == saved
    print("PASS isolated pacman install, revision upgrade, reinstall, verification and removal")


def sign_for_guest(package, private):
    # APK v2 signature member over the compressed control section. Signatures
    # exist only in this guest, using a fresh disposable test key.
    raw = package.read_bytes()
    split = zlib.decompressobj(31)
    split.decompress(raw, 65536)
    assert split.eof and split.unused_data.startswith(b"\x1f\x8b")
    control = raw[:-len(split.unused_data)]
    signed = sp.check_output(["openssl", "dgst", "-sha256", "-sign", private], input=control)
    header = tarfile.TarInfo(".SIGN.RSA256.tunvexa-lab.rsa.pub")
    header.size = len(signed)
    return gzip.compress(header.tobuf() + signed.ljust((len(signed)+511)//512*512, b"\0")) + raw


OPENRC = {
    "busybox-ifupdown-1.38.0-r9.apk": "8f3ebd609af5fe68e5f46fc41e1656a5b1e0ba84a845638d2b6127fb199d4e87",
    "libcap2-2.78-r1.apk": "8631839ce731173f4071578c685abfe175d71045a2aa48b359905b5f08e63192",
    "openrc-0.64.3-r1.apk": "329fe8d18b442311839e68da1759561908cface8f45a6f61edbe409321bda867",
    "openrc-user-0.64.3-r1.apk": "66307a4b3f0a9057b9e8c25e406a8e4fb07922a7e09fa98cd05cce306f1641ef",
}


def guest_kernel(work, root, source):
    if digest(source) == "f913bd9c704ac8a5fc7f06603d8edc5f93714e9ebadade2a846c4cb0beb410a3":
        return source, "7.0.0-48-generic"
    # Only read the independently verified linux-virt APK. Never install
    # a kernel on the builder or extract archive-selected filesystem paths.
    raw = source.read_bytes()
    if hashlib.sha256(raw).hexdigest() != "e773b4a1143447d6df88c716e9e4cc54c96edba3c7eb622849bdb5d88dcc8310":
        raise ValueError("Unexpected lab kernel")
    version = "7.3.9-0-virt"
    image = work / "vmlinuz-virt"
    drivers = root / "lab-modules"
    drivers.mkdir()
    modules = ("drivers/block/virtio_blk", "lib/crc/crc16", "fs/mbcache", "fs/jbd2/jbd2", "fs/ext4/ext4")
    with tarfile.open(fileobj=io.BytesIO(raw), mode="r:gz", ignore_zeros=True) as package:
        def member(name):
            entry = package.getmember(name)
            if not entry.isreg() or entry.size > 32 << 20:
                raise ValueError("Invalid Alpine kernel member")
            return package.extractfile(entry).read()

        image.write_bytes(member("boot/vmlinuz-virt"))
        for i, name in enumerate(modules):
            payload = member(f"lib/modules/{version}/kernel/{name}.ko.gz")
            (drivers / f"{i}.ko").write_bytes(gzip.decompress(payload))
    if digest(image) != "e0d2b6564c86a6979191387635e362b980ae948046dc0e4c85112064245adea2":
        raise ValueError("Kernel image digest mismatch")
    return image, version


def alpine(work, out, package, inputs, kernel):
    base = inputs / "base.tgz"
    public = inputs / "ncopa.asc"
    if (digest(base) != "2ca566adec81d9e0002c2a50366c3a139236bfc9b5763165fd02809613bab568"
            or digest(public) != "75a9a7e0cc35bfa946ce40c26133b3ed29a204fbd98a3b33331b659d927b3027"):
        raise ValueError("Unexpected Alpine lab input")
    keyring = work / "keyring.gpg"
    sp.run(["gpg", "--homedir", work, "--dearmor", "-o", keyring, public], check=True)
    sp.run(["gpgv", "--keyring", keyring, inputs / "base.asc", base], check=True)
    root = work / "guest"
    root.mkdir()
    sp.run(["tar", "--extract", "--gzip", "--no-same-owner", "--same-permissions",
            "--file", base, "--directory", root], check=True)
    kernel, expected_kernel = guest_kernel(work, root, kernel)
    if os.environ.get("TVX_OPENRC_LAB"):
        packages = root / "rc-packages"
        packages.mkdir()
        for name, expected in OPENRC.items():
            src = Path(os.environ["TVX_OPENRC_LAB"]) / name
            if digest(src) != expected:
                sys.exit("Unexpected OpenRC lab input")
            shutil.copyfile(src, packages / name)
        shutil.copyfile("scripts/openrc-guest.sh", root / "openrc-guest.sh")
        (root / "openrc-guest.sh").chmod(0o755)
    private = work / "lab-key"
    sp.run(["openssl", "genrsa", "-out", private, "3072"], check=True)
    sp.run(["openssl", "rsa", "-in", private, "-pubout", "-out", root / "etc/apk/keys/tunvexa-lab.rsa.pub"],
           check=True)
    (root / "one.apk").write_bytes(sign_for_guest(previous(work, out, "apk", "apk"), private))
    (root / "two.apk").write_bytes(sign_for_guest(package, private))
    (root / "unsigned.apk").write_bytes(package.read_bytes())
    wrong = bytearray((root / "two.apk").read_bytes())
    wrong[-200] ^= 0x40
    (root / "tampered.apk").write_bytes(wrong)
    for file in ("engine.test", "lab-server"):
        src = "alpine-engine.test" if file == "engine.test" else file
        shutil.copyfile(out / src, root / file)
        (root / file).chmod(0o755)
    (root / "init").write_text(r"""#!/bin/sh
set -eu
report_failure() {
    if [ -f /results ]; then
        grep -E 'FAIL|SKIP|_test.go:[0-9]+:' /results | tail -25
    fi
    echo TVX_APK_FAIL
    poweroff -f
}
trap report_failure EXIT
export PATH=/bin:/sbin:/usr/bin:/usr/sbin
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev
echo "TVX_APK_KERNEL $(uname -r) $(uname -m)"
if [ -d /lab-modules ]; then
    for driver in /lab-modules/*.ko; do insmod "$driver"; done
fi
chmod 755 /
mkdir -p /media/apk
mount -t ext4 /dev/vda /media/apk
ln -s /media/apk /etc/apk/cache
: > /etc/apk/repositories
cat /etc/alpine-release
apk --version
adduser -D lab
if apk --no-network verify /unsigned.apk; then exit 1; fi
echo 'PASS untrusted APK rejected'
if apk --no-network verify /tampered.apk; then exit 1; fi
echo 'PASS altered APK rejected'
ip link set lo up
vault=/home/lab/.local/share/tunvexa/profiles.vault
check_vault() {
    cmp "$vault" /saved-vault
    su lab -c 'tunvexa --passphrase-file /home/lab/unlock profiles list --json' | grep -q Retention
}
for x in one two; do
    apk --no-network --no-progress verify /$x.apk
    apk --no-network --no-progress add /$x.apk
    case "$x" in
      one) apk info -v | grep -Fx tunvexa-internal-0.0.0-r1 ;;
      two) apk info -v | grep -Fx tunvexa-internal-0.0.0-r2 ;;
    esac
    su lab -c 'tunvexa engines verify'
    if [ "$x" = one ]; then
        su lab -c 'umask 077; head -c 32 /dev/urandom | base64 > /home/lab/unlock'
        echo 'socks5://127.0.0.1:10999#Retention' | su lab -c 'tunvexa --passphrase-file /home/lab/unlock profiles import --stdin' >/dev/null
        test "$(stat -c %a "$vault")" = 600
        cp "$vault" /saved-vault
    fi
    check_vault
    test -f /usr/lib/systemd/user/tunvexad.service
    test -x /etc/user/init.d/tunvexad
done
apk --no-network --no-progress fix --reinstall tunvexa-internal
check_vault
su lab -c 'tunvexa engines verify'
su lab -c 'TUNVEXA_TEST_SERVER=/lab-server TUNVEXA_TEST_CORE=/usr/lib/tunvexa/tunvexa-core /engine.test -test.run="^(TestDataPlane|TestTLSLab)$" -test.v -test.timeout=90s' >/results 2>&1
if grep -E 'SKIP|FAIL' /results; then exit 1; fi
test "$(grep -c '/reconnect (' /results)" = 33
test "$(grep -c '/duplex (' /results)" = 33
test "$(grep -c '/udp4 (' /results)" = 29
test "$(grep -c '/udp6 (' /results)" = 29
test "$(grep -c '/remote-name (' /results)" = 32
test "$(grep -c '/ipv6-origin (' /results)" = 31
test "$(grep -cE 'TestTLSLab/.*(wrong-host|wrong-password|wrong-key|wrong-user).*[(]' /results)" = 5
echo 'PASS Alpine 33 duplex, 33 reconnect, 29 UDP per family, 32 remote name and 31 IPv6 origin cases'
if [ -d /rc-packages ]; then
    apk --no-network verify /rc-packages/*.apk
    apk --no-network --no-progress add /rc-packages/*.apk
    openrc --version
    mkdir -p /run/lab
    chown lab:lab /run/lab
    chmod 700 /run/lab
    su lab -c /openrc-guest.sh
fi
apk --no-network --no-progress del tunvexa-internal
test ! -e /etc/user/init.d/tunvexad
test ! -L /usr/bin/tunvexa
test ! -e /usr/lib/tunvexa
test ! -f /usr/lib/systemd/user/tunvexad.service
test ! -d /usr/share/doc/tunvexa-internal
cmp "$vault" /saved-vault
echo 'PASS encrypted profile retained across APK upgrade, reinstall and removal'
echo TVX_APK_PASS
trap - EXIT
poweroff -f
""")
    (root / "init").chmod(0o700)
    image = work / "guest.cpio"
    files = b"".join(os.fsencode(str(x.relative_to(root))) + b"\0" for x in root.rglob("*"))
    with image.open("wb") as stream:
        sp.run(["cpio", "--null", "--quiet", "-o", "-H", "newc", "--owner=0:0"],
               input=files, stdout=stream, cwd=root, check=True)
    cache = work / "cache.ext4"
    with cache.open("xb") as file:
        file.truncate(128 << 20)
    sp.run(["/usr/sbin/mke2fs", "-t", "ext4", "-q", cache], check=True)
    proc = sp.run(["qemu-system-x86_64", "-drive", "if=virtio,format=raw,file=cache.ext4", "-nodefaults", "-no-reboot", "-display", "none",
                   "-enable-kvm", "-cpu", "host", "-smp", "2", "-m", "1536", "-nic", "none",
                   "-serial", "stdio", "-kernel", kernel, "-initrd", image,
                   "-append", "console=ttyS0 quiet panic=1 tvxlab=apk"],
                  cwd=work, stdin=sp.DEVNULL, capture_output=True, timeout=110)
    output = (proc.stdout + proc.stderr).decode(errors="replace").replace("\r", "")
    print(output[-4000:])
    if (proc.returncode or "TVX_APK_PASS" not in output or "TVX_APK_FAIL" in output
            or f"TVX_APK_KERNEL {expected_kernel} x86_64" not in output.splitlines()
            or "PASS encrypted profile retained" not in output):
        sys.exit("Alpine guest failed")
    if os.environ.get("TVX_OPENRC_LAB") and "PASS OpenRC manual restart, stop and disable" not in output:
        sys.exit("OpenRC service checks missing")


if __name__ == "__main__":
    if not os.geteuid() or not __debug__:
        sys.exit("Run unprivileged with Python assertions enabled")
    out, target = Path(sys.argv[1]).absolute(), sys.argv[2]
    suffix = {"pacman": "pkg.tar.zst", "alpine": "apk"}[target]
    package = out / "packages" / ("tunvexa-internal-0.0.0-2-x86_64." + suffix)
    manifest = json.loads((out / "packages/sizes.json").read_text())
    if digest(package) != manifest[package.name]["sha256"]:
        sys.exit("Package build digest mismatch")
    os.umask(0o077)
    with tempfile.TemporaryDirectory() as work:
        if target == "alpine":
            alpine(Path(work), out, package, Path(sys.argv[3]).absolute(), Path(sys.argv[4]).absolute())
        else:
            pacman(Path(work), out, package)
