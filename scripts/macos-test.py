"""Test the staging validator with real Darwin binaries on the Linux builder."""
import os
from pathlib import Path
import sys
import tempfile

import macos


def rejected(folder, arch):
    try:
        macos.validate(folder, arch)
    except ValueError:
        return
    raise AssertionError("Invalid Apple package staging was accepted")


if not __debug__:
    sys.exit("Run the staging tests with assertions enabled")
os.umask(0o077)
out = Path(sys.argv[1])
for arch in macos.CPUS:
    with tempfile.TemporaryDirectory() as work:
        data = Path(work) / "stage"
        total = macos.stage(data, out / "cross" / ("darwin-" + arch), arch)
        rejected(data, "arm64" if arch == "amd64" else "amd64")
        unexpected = data / "postinstall"
        unexpected.write_bytes(b"unexpected")
        rejected(data, arch)
        unexpected.unlink()
        doc = data / "LICENSE"
        doc.rename(Path(work) / "real")
        doc.symlink_to("../real")
        rejected(data, arch)
        doc.unlink()
        (Path(work) / "real").rename(doc)
        binary = data / "tunvexa"
        binary.chmod(0o777)
        rejected(data, arch)
        binary.chmod(0o755)
        assert macos.validate(data, arch) == total
        with binary.open("ab") as stream:
            stream.write(b"altered")
        rejected(data, arch)
        print("PASS Darwin payload and negative staging cases", arch, total)
