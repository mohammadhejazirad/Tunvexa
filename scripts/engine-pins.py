"""Reproduce Linux pins. Print candidates and fail on drift without trusting new binaries."""
from hashlib import sha256
import os
from pathlib import Path
import subprocess as sp
import tempfile

ROOT = Path(__file__).resolve().parents[1]
ENGINE = ROOT / "internal/engine"


def build(work, kind, arch, env):
    path = work / (kind + "-" + arch)
    script = "build" if kind == "worker" else "lab"
    sp.run(["sh", f"tools/core/{script}.sh", path], check=True, cwd=ROOT,
           env=dict(env, GOARCH=arch, TVX_STOCK_PEER=str(int(kind == "stock"))))
    with path.open("rb") as f:
        digest = sha256()
        for block in iter(lambda: f.read(1 << 20), b""):
            digest.update(block)
    return path.stat().st_size, digest.hexdigest()


def main():
    env = dict(os.environ, GOOS="linux", GOTOOLCHAIN="go1.27.5", GOWORK=str(ROOT / "go.work"),
               GOFLAGS="", GOAMD64="v1", GOARM64="v8.0", GOSUMDB="sum.golang.org")
    for folder in (ROOT, ROOT / "tools/core"):
        sp.run(["go", "mod", "verify"], cwd=folder, env=env, check=True)
    bad = []
    with tempfile.TemporaryDirectory() as tmp:
        for arch in ("amd64", "arm64"):
            for kind in ("worker", "stock", "lab"):
                if kind == "lab" and arch != "amd64":
                    continue
                copies = []
                for i in range(2):
                    work = Path(tmp) / str(i)
                    work.mkdir(exist_ok=True)
                    copies.append(build(work, kind, arch, env))
                if copies[0] != copies[1]:
                    raise SystemExit(f"Non-repeatable {arch} {kind}")
                size, digest = copies[0]
                print(arch, kind, size, digest, flush=True)
                name = "process_linux.go" if kind == "worker" else "lab_linux_test.go"
                source = (ENGINE / name).read_text()
                if f'File(path, {size}, "{digest}")' not in source:
                    bad.append(f"{arch} {kind} in {name}")
                if kind == "lab":
                    for script in ("cli-test.py", "network-test.py"):
                        if digest not in (ROOT / "scripts" / script).read_text():
                            bad.append(script)
    if bad:
        raise SystemExit("Pin review required for " + ", ".join(bad))


if __name__ == "__main__":
    main()
