"""Validate and combine the three development package inventories after building."""
import argparse
from hashlib import file_digest
import json
from pathlib import Path
import sys

LIMIT = 50_000_000


def matrix(apple=False):
    # Generate the exact expected filenames independently from the manifests.
    for arch, machine in (("amd64", "x86_64"), ("arm64", "aarch64")):
        for target, suffix in (("linux", "tar.gz"), ("darwin", "tar.gz"), ("windows", "zip")):
            yield "packages", f"internal-{target}-{arch}.{suffix}", f"{target}-{arch}"
        for suffix in ("rpm", "apk", "pkg.tar.zst", "deb"):
            cpu = arch if suffix == "deb" else machine
            yield "packages", f"tunvexa-internal-0.0.0-2-{cpu}.{suffix}", f"linux-{arch}"
        if apple:
            yield f"pkg-{arch}", f"internal-darwin-{arch}.pkg", f"darwin-{arch}"
        yield "msi", f"internal-windows-{arch}.msi", f"windows-{arch}"
        yield "appimage", f"internal-linux-{arch}.AppImage", f"linux-{arch}"


def unique(pairs):
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("duplicate inventory key")
    return result


def verify(root, base_only, apple=False):
    report = {}
    folders = ["packages"] if base_only else ["packages", "msi", "appimage"]
    if apple:
        folders.extend(["pkg-amd64", "pkg-arm64"])
    for folder in folders:
        manifest = root / folder / "sizes.json"
        if (manifest.parent.is_symlink() or manifest.is_symlink() or not manifest.is_file()
                or not 0 < manifest.stat().st_size <= 1 << 20):
            raise ValueError(f"invalid {folder} inventory file")
        entries = json.loads(manifest.read_bytes(), object_pairs_hook=unique)
        expected = {name: target for f, name, target in matrix(apple) if folder == f}
        contents = {p.name for p in manifest.parent.iterdir()}
        if set(entries) != set(expected) or contents != set(expected) | {"sizes.json", "SHA256SUMS"}:
            raise ValueError(f"incomplete or unexpected {folder} inventory")
        fields = {"package", "payload", "sha256"}
        if folder == "packages" or folder.startswith("pkg-"):
            fields.add("target")
        if folder == "appimage":
            fields.add("runtime")
        for name, target in expected.items():
            entry = entries[name]
            if set(entry) != fields:
                raise ValueError(f"unexpected fields for {name}")
            if entry.setdefault("target", target) != target:
                raise ValueError(f"wrong target for {name}")
            path = root / folder / name
            if path.is_symlink() or not path.is_file() or path.stat().st_size != entry["package"]:
                raise ValueError(f"invalid artifact for {name}")
            for key in ("package", "payload"):
                if type(entry[key]) is not int or not 0 < entry[key] <= LIMIT:
                    raise ValueError(f"{name} exceeds budget or has invalid {key} size")
            if folder == "appimage":
                runtime = entry["runtime"]
                if (type(runtime) is not int or not 0 < runtime < entry["package"]
                        or runtime + entry["payload"] > LIMIT):
                    raise ValueError(f"invalid runtime size or combined footprint for {name}")
            with path.open("rb") as stream:
                if file_digest(stream, "sha256").hexdigest() != entry["sha256"]:
                    raise ValueError(f"incorrect digest for {name}")
            report[name] = entry
        sums = manifest.parent / "SHA256SUMS"
        data = "".join(f"{entries[name]['sha256']}  {name}\n" for name in sorted(expected)).encode()
        if (sums.is_symlink() or not sums.is_file() or sums.stat().st_size != len(data)
                or sums.read_bytes() != data):
            raise ValueError(f"invalid {folder} checksum list")
    return report


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("--checksum-list", type=Path, help="create a combined SHA256SUMS after successful verification")
    scope = parser.add_mutually_exclusive_group()
    scope.add_argument("--include-pkg", action="store_true", help="require both native Apple packages too")
    scope.add_argument("--base-only", action="store_true", help="check only the 14 make package outputs")
    args = parser.parse_args()
    try:
        report = verify(args.root, args.base_only, args.include_pkg)
        if args.checksum_list:
            # Paths come exclusively from the closed build matrix.
            rows = {f"{folder}/{name}": report[name]["sha256"]
                    for folder, name, _ in matrix(args.include_pkg) if name in report}
            if len(rows) != len(report):
                raise ValueError("checksum inventory mismatch")
            with args.checksum_list.open("x", encoding="ascii", newline="\n") as dest:
                dest.writelines(f"{rows[name]}  {name}\n" for name in sorted(rows))
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as error:
        sys.exit(f"Package report rejected. {error}")
    print(json.dumps(report, indent=2))
