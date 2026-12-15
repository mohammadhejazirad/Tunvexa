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
        other = Path(work) / "other"
        macos.stage(other, out / "cross" / ("darwin-" + arch), arch)
        macos.check_payload(data, other, arch, total)
        notice = other / "NOTICE"
        notice.write_bytes(b"X" * notice.stat().st_size)
        try:
            macos.check_payload(data, other, arch, total)
        except ValueError:
            pass
        else:
            raise AssertionError("Changed documentation accepted")
        link = Path(work) / "link"
        link.symlink_to(data)
        try:
            macos.check_payload(link, data, arch, total)
        except ValueError:
            pass
        else:
            raise AssertionError("Linked payload directory accepted")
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
