"""Measure an internal Linux build. No distribution or signing."""
from hashlib import sha256
from pathlib import Path
import gzip
import json
import subprocess
import sys
import tarfile
import tempfile

from terminal_metrics import measure

out = Path(sys.argv[1]).absolute()
files = {
    "tunvexa": out / "tunvexa",
    "tunvexa-core": out / "tunvexa-core",
    "THIRD_PARTY_NOTICES.md": out / "THIRD_PARTY_NOTICES.md",
    "sbom.cdx.json": out / "sbom.cdx.json",
    "LICENSE": Path("LICENSE"),
    "NOTICE": Path("NOTICE"),
    "README.md": Path("README.md"),
    "README.fa.md": Path("README.fa.md"),
    "GPL-3.0.txt": Path("docs/licenses/GPL-3.0.txt"),
}
sizes = {name: path.stat().st_size for name, path in files.items()}
base = sum(sizes.values())
package = out / "internal-linux-amd64.tar.gz"
with package.open("wb") as stream:
    with gzip.GzipFile(filename="", mode="wb", fileobj=stream, mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w") as archive:
            for name, path in files.items():
                entry = tarfile.TarInfo(name)
                entry.size = sizes[name]
                entry.mode = 0o700 if name.startswith("tunvexa") else 0o600
                with path.open("rb") as source:
                    archive.addfile(entry, source)
size = package.stat().st_size
report = {"files": sizes, "base": base, "archive": size,
          "archive_sha256": sha256(package.read_bytes()).hexdigest(),
          "archive_plus_extracted": size + base}
with tempfile.TemporaryDirectory() as tmp:
    with tarfile.open(package) as archive:
        archive.extractall(path=tmp, filter="data")
    # Extraction writes these final files directly without staging copies.
    # st_blocks is expressed in 512-byte units even on a 4-KiB filesystem.
    report["extracted_allocated_bytes"] = sum((Path(tmp) / name).stat().st_blocks * 512 for name in files)
    report["archive_allocated_bytes"] = package.stat().st_blocks * 512
    report["peak_payload_allocated_bytes"] = report["archive_allocated_bytes"] + report["extracted_allocated_bytes"]
    binary = Path(tmp) / "tunvexa"
    result = subprocess.run([binary, "engines", "verify", "--json"], capture_output=True, check=True)
    assert json.loads(result.stdout)["ok"]
    report.update(measure(binary, Path(tmp) / "workspace"))
print(json.dumps(report, indent=2))
if max(base, size) > 50_000_000:
    sys.exit("Base size limit exceeded")
