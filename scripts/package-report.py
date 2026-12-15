"""Validate and combine the three development package inventories after building."""
import argparse
from hashlib import file_digest
import json
from pathlib import Path
import sys

LIMIT = 50_000_000


def matrix():
    # Generate the exact expected filenames independently from the manifests.
    for arch, machine in (("amd64", "x86_64"), ("arm64", "aarch64")):
        for target, suffix in (("linux", "tar.gz"), ("darwin", "tar.gz"), ("windows", "zip")):
            yield "packages", f"internal-{target}-{arch}.{suffix}", f"{target}-{arch}"
        for suffix in ("rpm", "apk", "pkg.tar.zst", "deb"):
            cpu = arch if suffix == "deb" else machine
            yield "packages", f"tunvexa-internal-0.0.0-2-{cpu}.{suffix}", f"linux-{arch}"
        yield "msi", f"internal-windows-{arch}.msi", f"windows-{arch}"
        yield "appimage", f"internal-linux-{arch}.AppImage", f"linux-{arch}"


def unique(pairs):
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("duplicate inventory key")
    return result


def verify(root, base_only):
    report = {}
    for folder in ("packages",) if base_only else ("packages", "msi", "appimage"):
        entries = json.loads((root / folder / "sizes.json").read_bytes(), object_pairs_hook=unique)
        expected = {name: target for f, name, target in matrix() if folder == f}
        if set(entries) != set(expected):
            raise ValueError(f"incomplete or unexpected {folder} inventory")
        for name, target in expected.items():
            entry = entries[name]
            if entry.setdefault("target", target) != target:
                raise ValueError(f"wrong target for {name}")
            path = root / folder / name
            if path.is_symlink() or not path.is_file() or path.stat().st_size != entry["package"]:
                raise ValueError(f"invalid artifact for {name}")
            for key in ("package", "payload"):
                if type(entry[key]) is not int or not 0 < entry[key] <= LIMIT:
                    raise ValueError(f"{name} exceeds budget or has invalid {key} size")
            with path.open("rb") as stream:
                if file_digest(stream, "sha256").hexdigest() != entry["sha256"]:
                    raise ValueError(f"incorrect digest for {name}")
            report[name] = entry
    return report


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("--base-only", action="store_true", help="check only the 14 make package outputs")
    args = parser.parse_args()
    try:
        report = verify(args.root, args.base_only)
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as error:
        sys.exit(f"Package report rejected. {error}")
    print(json.dumps(report, indent=2))
