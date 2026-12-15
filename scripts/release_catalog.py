"""Generate distribution tables from a verified build or an approved release."""
import argparse
import json
from pathlib import Path
import re

ARCHES = ("amd64", "arm64")
TARGETS = (
    ("Linux", "Debian, Ubuntu, Mint", "deb"),
    ("Linux", "Fedora, RHEL, Rocky, AlmaLinux, openSUSE", "rpm"),
    ("Linux", "Arch, Manjaro", "pkg.tar.zst"),
    ("Linux", "Alpine", "apk"),
    ("Linux", "AppImage", "AppImage"),
    ("Linux", "Portable archive", "tar.gz"),
    ("Windows", "Installer", "msi"),
    ("Windows", "Portable archive", "zip"),
    ("macOS", "Installer", "pkg"),
    ("macOS", "Portable archive", "tar.gz"),
)


def filename(system, arch, ext, version=None):
    osname = {"macOS": "darwin", "Linux": "linux", "Windows": "windows"}[system]
    cpu = "x86_64" if arch == "amd64" else "aarch64"
    if version is None:
        if ext in ("deb", "rpm", "apk", "pkg.tar.zst"):
            return f"tunvexa-internal-0.0.0-2-{arch if ext == 'deb' else cpu}.{ext}"
        return f"internal-{osname}-{arch}.{ext}"
    if not re.fullmatch(r"[1-9][0-9]*\.[0-9]+\.[0-9]+", version):
        raise ValueError("Invalid stable version")
    if ext == "deb":
        return f"tunvexa_{version}-1_{arch}.deb"
    if ext == "rpm":
        return f"tunvexa-{version}-1.{cpu}.rpm"
    if ext == "apk":
        return f"tunvexa-{version}-r0-{cpu}.apk"
    if ext == "pkg.tar.zst":
        return f"tunvexa-{version}-1-{cpu}.pkg.tar.zst"
    return f"tunvexa_{version}_{osname}_{arch}.{ext}"


def targets(version=None):
    return {filename(system, arch, ext, version): (system, arch, ext)
            for system, _, ext in TARGETS for arch in ARCHES}


def table(files, complete, version=None, url=None):
    matrix = targets(version)
    expected = set(matrix)
    if not complete:
        expected = {name for name in matrix if not name.endswith(".pkg")}
    if set(files) != expected or version and (not complete or not url):
        raise ValueError("Unexpected, incomplete or duplicated package set")
    lines = ["## Downloads" if version else "## Internal build inventory", ""]
    if not version:
        lines += ["Unsigned development packages. Names describe intended platforms. "
                  "See the compatibility register for actual test coverage.", ""]
    section = None
    for system, label, ext in TARGETS:
        if system != section:
            lines += [f"### {system}", "", "| Distribution or format | AMD64 | ARM64 |",
                      "|---|---|---|"]
            section = system
        cells = [f"{label} (.{ext})"]
        for arch in ARCHES:
            name = filename(system, arch, ext, version)
            if name not in files:
                cells.append("Requires Apple runner")
                continue
            entry = files[name]
            target = {"macOS": "darwin", "Windows": "windows", "Linux": "linux"}[system] + "-" + arch
            if entry["target"] != target or type(entry["package"]) is not int or not 0 < entry["package"] <= 50_000_000:
                raise ValueError("Invalid target or size")
            size = f"{entry['package']/1e6:.2f} MB"
            cells.append(f"[{size}]({url}/{name})" if version else f"`{name}` ({size})")
        lines.append("| " + " | ".join(cells) + " |")
        if ext in ("tar.gz", "zip"):
            lines.append("")
    return "\n".join(lines)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("manifest", type=Path)
    parser.add_argument("--complete", action="store_true")
    args = parser.parse_args()
    print(table(json.loads(args.manifest.read_bytes()), args.complete))
