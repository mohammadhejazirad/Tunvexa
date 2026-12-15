"""Stage trusted local Darwin builds. Use Apple's tools only on the native architecture."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import plistlib
import shutil
import stat
import struct
import subprocess as sp
import tempfile
import xml.etree.ElementTree as ET

CPUS = {"amd64": (0x01000007, "x86_64"), "arm64": (0x0100000C, "arm64")}
BINS = ("tunvexa", "tunvexa-core")
DOCS = ("THIRD_PARTY_NOTICES.md", "sbom.cdx.json", "LICENSE", "NOTICE", "README.md",
        "README.fa.md", "GPL-3.0.txt")
LIMIT = 50_000_000
LOCATION = "/usr/local/lib/tunvexa-internal"
IDENTIFIER = "io.github.mohammadhejazirad.tunvexa.internal"
VERSION = "0.0.0.2"


def digest(file):
    return hashlib.sha256(file.read_bytes()).hexdigest()


def validate(folder, arch):
    files = list(folder.iterdir())
    if {p.name for p in files} != set(BINS + DOCS):
        raise ValueError("Unexpected package contents")
    sizes = 0
    for p in files:
        info = p.lstat()
        mode = 0o755 if p.name in BINS else 0o644
        if not stat.S_ISREG(info.st_mode) or stat.S_IMODE(info.st_mode) != mode or not info.st_size:
            raise ValueError("Invalid payload type, mode or size")
        sizes += info.st_size
    if sizes > LIMIT:
        raise ValueError("macOS installed payload exceeds the hard limit")
    inventory = json.loads((folder / "sbom.cdx.json").read_bytes())
    for name in BINS:
        with (folder / name).open("rb") as f:
            magic, cpu, _, kind = struct.unpack("<4I", f.read(16))
        if (magic, cpu, kind) != (0xfeedfacf, CPUS[arch][0], 2):
            raise ValueError("Expected a single-architecture Mach-O executable")
        record, = (c for c in inventory["components"] if c["bom-ref"] == name)
        expected = [{"alg": "SHA-256", "content": digest(folder / name)}]
        if record["type"] != "application" or record["hashes"] != expected:
            raise ValueError("Inventory digest mismatch")
    return sizes


def stage(folder, build, arch):
    folder.mkdir(mode=0o755)
    folder.chmod(0o755)
    for name in BINS + DOCS:
        src = build / name if name in BINS + DOCS[:2] else Path(name)
        if name == "GPL-3.0.txt":
            src = Path("docs/licenses") / name
        if not stat.S_ISREG(src.lstat().st_mode):
            raise ValueError("Expected regular build inputs")
        dest = folder / name
        shutil.copyfile(src, dest)
        dest.chmod(0o755 if name in BINS else 0o644)
    return validate(folder, arch)


def check_controller(folder, arch):
    output = sp.check_output([folder / "tunvexa", "version", "--json"], timeout=8)
    data = json.loads(output)
    if not data["ok"] or data["data"]["os"] != "darwin" or data["data"]["arch"] != arch:
        raise ValueError("Controller version check failed")


def check_payload(folder, root, arch, size):
    if not stat.S_ISDIR(folder.lstat().st_mode) or validate(folder, arch) != size:
        raise ValueError("Invalid package directory")
    if any(digest(folder / p.name) != digest(p) for p in root.iterdir()):
        raise ValueError("Package differs from the staged files")


def trial(package, root, arch, size):
    if (platform.system() != "Darwin" or platform.machine() != CPUS[arch][1]
            or os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted"
            or os.environ.get("GITHUB_ACTIONS") != "true" or os.geteuid() == 0):
        raise RuntimeError("Installation requires a matching disposable hosted Apple runner")
    target = Path(LOCATION)
    pkgutil = "/usr/sbin/pkgutil"
    sudo = ["/usr/bin/sudo", "-n"]

    def require_clean():
        receipts = sp.check_output([pkgutil, "--pkgs"], timeout=30, text=True).splitlines()
        if os.path.lexists(target) or IDENTIFIER in receipts or target.resolve() != target:
            raise RuntimeError("Unexpected installation path or existing receipt")

    require_clean()
    expected = digest(package)
    for action in ("install", "repair"):
        if digest(package) != expected:
            raise ValueError("Package changed during trial")
        sp.run(sudo + ["/usr/sbin/installer", "-pkg", package, "-target", "/"],
               check=True, timeout=120)
        receipt = plistlib.loads(sp.check_output([pkgutil, "--pkg-info-plist", IDENTIFIER], timeout=15))
        if (receipt.get("pkgid") != IDENTIFIER or receipt.get("pkg-version") != VERSION
                or receipt.get("install-location", "").strip("/") != LOCATION.strip("/")):
            raise ValueError("Installed receipt mismatch")
        check_payload(target, root, arch, size)
        for path in [target, *target.iterdir()]:
            info = path.lstat()
            if info.st_uid != 0 or info.st_mode & 0o022:
                raise ValueError("Unsafe installed ownership or permissions")
        check_controller(target, arch)
        print("PASS native Apple", arch, action)
        if action == "install":
            sp.run(sudo + ["/bin/rm", target / "tunvexa-core"], check=True, timeout=10)
            if os.path.lexists(target / "tunvexa-core"):
                raise ValueError("Repair precondition failed")
    # pkgutil --forget alone leaves the files behind. Remove only verified paths.
    sp.run(sudo + ["/bin/rm", *(target / p for p in BINS + DOCS)], check=True, timeout=10)
    sp.run(sudo + ["/bin/rmdir", target], check=True, timeout=10)
    sp.run(sudo + [pkgutil, "--forget", IDENTIFIER], check=True, timeout=30)
    require_clean()
    print("PASS native Apple", arch, "file and receipt removal")


def build_pkg(root, out, arch, size, install=False):
    if platform.system() != "Darwin" or platform.machine() != CPUS[arch][1]:
        raise RuntimeError("The package requires an Apple runner matching its target")
    name = f"internal-darwin-{arch}.pkg"
    package = root.parent / name
    sp.run(["/usr/bin/pkgbuild", "--root", root, "--identifier", IDENTIFIER, "--version", VERSION,
            "--install-location", LOCATION, "--ownership", "recommended", package], check=True)
    if not 0 < package.stat().st_size <= LIMIT:
        raise ValueError("Invalid package size")
    expanded = root.parent / "expanded"
    sp.run(["/usr/sbin/pkgutil", "--expand-full", package, expanded], check=True)
    info = ET.parse(expanded / "PackageInfo").getroot()
    for key, value in (("identifier", IDENTIFIER), ("version", VERSION), ("install-location", LOCATION)):
        if info.get(key) != value:
            raise ValueError("Package metadata mismatch")
    if info.find("scripts") is not None or (expanded / "Scripts").exists():
        raise ValueError("Installation scripts are forbidden")
    payload = expanded / "Payload"
    check_payload(payload, root, arch, size)
    check_controller(payload, arch)
    if install:
        trial(package, root, arch, size)
    out.mkdir(mode=0o700, exist_ok=True)
    result = dict(package=package.stat().st_size, payload=size, sha256=digest(package), target="darwin-" + arch)
    shutil.copyfile(package, out / name)
    (out / "sizes.json").write_text(json.dumps({name: result}, indent=2) + "\n")
    (out / "SHA256SUMS").write_text(f"{result['sha256']}  {name}\n")
    print("Validated unsigned internal package", name, result)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("out", type=Path)
    parser.add_argument("arch", choices=CPUS)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--stage-only", action="store_true")
    mode.add_argument("--hosted-install-test", action="store_true")
    args = parser.parse_args()
    os.umask(0o077)
    build = args.out / "cross" / ("darwin-" + args.arch)
    with tempfile.TemporaryDirectory() as work:
        payload = Path(work) / "root"
        total = stage(payload, build, args.arch)
        if args.stage_only:
            print("Validated Mach-O staging only", args.arch, total)
        else:
            build_pkg(payload, args.out / ("pkg-" + args.arch), args.arch, total, args.hosted_install_test)
