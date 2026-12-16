"""Check report failure handling with an existing internal package build."""
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

build = Path(sys.argv[1]) / "packages"
with tempfile.TemporaryDirectory() as tmp:
    target = Path(tmp) / "packages"
    target.mkdir()
    data = json.loads((build / "sizes.json").read_text())
    for path in build.iterdir():
        if path.name in data or path.name == "SHA256SUMS":
            shutil.copyfile(path, target / path.name)

    def check(raw, good=False):
        (target / "sizes.json").write_text(raw)
        proc = subprocess.run([sys.executable, "scripts/package-report.py", tmp, "--base-only"], capture_output=True)
        if (proc.returncode == 0) != good or not good and proc.stdout:
            raise ValueError("unexpected verifier result")

    check(json.dumps(data), True)
    combined = Path(tmp) / "combined"
    command = [sys.executable, "scripts/package-report.py", tmp, "--base-only", "--checksum-list", combined]
    subprocess.run(command, check=True, stdout=subprocess.DEVNULL)
    expected = "".join(f"{data[n]['sha256']}  packages/{n}\n" for n in sorted(data)).encode()
    if combined.read_bytes() != expected or subprocess.run(command, capture_output=True).returncode == 0:
        raise ValueError("invalid combined checksums or overwrite")
    subprocess.run(["sha256sum", "--check", "--strict", combined], cwd=tmp, check=True,
                   stdout=subprocess.DEVNULL)
    combined.unlink()
    unexpected = target / "unexpected.txt"
    unexpected.write_text("extra")
    check(json.dumps(data))
    if subprocess.run(command, capture_output=True).returncode == 0 or combined.exists():
        raise ValueError("combined checksums written for invalid inventory")
    unexpected.unlink()
    sums = target / "SHA256SUMS"
    original = sums.read_bytes()
    sums.write_bytes(original[::-1])
    check(json.dumps(data))
    sums.write_bytes(original)
    first = next(iter(data))
    for key, value in (("payload", 50_000_001), ("package", 10), ("target", "other"), ("sha256", "0" * 64)):
        check(json.dumps({**data, first: {**data[first], key: value}}))
    check(json.dumps({**data, first: {k: v for k, v in data[first].items() if k != "target"}}))
    check(json.dumps({**data, first: {**data[first], "extra": 1}}))
    check(json.dumps(data)[:-1] + ',"' + first + '":{}}')
    check(json.dumps({k: v for k, v in data.items() if k != first}))
    (target / first).unlink()
    (target / first).symlink_to((build / first).absolute())
    check(json.dumps(data))
    manifest = target / "sizes.json"
    manifest.unlink()
    manifest.symlink_to((build / "sizes.json").absolute())
    proc = subprocess.run([sys.executable, "scripts/package-report.py", tmp, "--base-only"], capture_output=True)
    if proc.returncode == 0 or b"inventory file" not in proc.stderr or proc.stdout:
        raise ValueError("unexpected linked inventory result")
    print("PASS expected inputs, size, target, fields, digest, duplicate, missing and symlink cases")
