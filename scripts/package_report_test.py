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
        if path.name in data:
            shutil.copyfile(path, target / path.name)

    def check(raw, good=False):
        (target / "sizes.json").write_text(raw)
        proc = subprocess.run([sys.executable, "scripts/package-report.py", tmp, "--base-only"], capture_output=True)
        if (proc.returncode == 0) != good or not good and proc.stdout:
            raise ValueError("unexpected verifier result")

    check(json.dumps(data), True)
    first = next(iter(data))
    for key, value in (("payload", 50_000_001), ("package", 10), ("target", "other"), ("sha256", "0" * 64)):
        check(json.dumps({**data, first: {**data[first], key: value}}))
    check(json.dumps(data)[:-1] + ',"' + first + '":{}}')
    check(json.dumps({k: v for k, v in data.items() if k != first}))
    (target / first).unlink()
    (target / first).symlink_to((build / first).absolute())
    check(json.dumps(data))
    print("PASS expected inputs, size, target, digest, duplicate, missing and symlink cases")
