"""Stage trusted local Darwin builds. Use Apple's tools only on the native architecture."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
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


def build_pkg(root, out, arch, size):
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
    if validate(payload, arch) != size or any(digest(payload / p.name) != digest(p) for p in root.iterdir()):
        raise ValueError("Extracted package differs from the staged files")
    output = sp.check_output([payload / "tunvexa", "version", "--json"], timeout=8)
    data = json.loads(output)
    if not data["ok"] or data["data"]["os"] != "darwin" or data["data"]["arch"] != arch:
        raise ValueError("Controller version check failed")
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
    parser.add_argument("--stage-only", action="store_true")
    args = parser.parse_args()
    os.umask(0o077)
    build = args.out / "cross" / ("darwin-" + args.arch)
    with tempfile.TemporaryDirectory() as work:
        payload = Path(work) / "root"
        total = stage(payload, build, args.arch)
        if args.stage_only:
            print("Validated Mach-O staging only", args.arch, total)
        else:
            build_pkg(payload, args.out / ("pkg-" + args.arch), args.arch, total)
