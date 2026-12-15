"""Produce a local, unsigned Xray bundle only after the controlled live tests."""
import gzip
from hashlib import sha256
from pathlib import Path
import os
import subprocess as sp
import sys
import tarfile
import tempfile

from package_payload import verify_archive

if not __debug__ or os.environ.get("PYTHONOPTIMIZE"):
    sys.exit("Packaging requires Python assertions for the transaction checks.")

os.umask(0o077)
out = Path(sys.argv[1]).absolute()
inventory = out / "optional-xray"
members = {
    "tunvexa-xray": out / "tunvexa-xray",
    "THIRD_PARTY_NOTICES.md": inventory / "THIRD_PARTY_NOTICES.md",
    "sbom.cdx.json": inventory / "sbom.cdx.json",
    "build.sh": Path("tools/xray/build.sh"),
    "go.mod": Path("tools/xray/go.mod"),
    "go.sum": Path("tools/xray/go.sum"),
    "NOTICE": Path("NOTICE"),
    "LICENSE": Path("LICENSE"),
}
bundle = inventory / "internal-xray-linux-amd64.tar.gz"
with bundle.open("wb") as stream:
    with gzip.GzipFile(filename="", mode="wb", fileobj=stream, mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w") as archive:
            for name, path in members.items():
                entry = tarfile.TarInfo(name)
                entry.size = path.stat().st_size
                entry.mode = 0o700 if name == "tunvexa-xray" else 0o600
                with path.open("rb") as data:
                    archive.addfile(entry, data)

with tempfile.TemporaryDirectory() as work:
    verify_archive(bundle, members, Path(work))
    executable = Path(work) / "tunvexa-xray"
    sp.run([out / "tunvexa", "engines", "verify", "--engine", "xray", "--file", executable], check=True)

digest = sha256(bundle.read_bytes()).hexdigest()
(inventory / "SHA256SUMS").write_text(f"{digest}  {bundle.name}\n")
print("Optional Xray bundle bytes", bundle.stat().st_size, "payload", sum(p.stat().st_size for p in members.values()))
