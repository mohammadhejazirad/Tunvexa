"""Build a lab-only sing-box peer with full reads of the Trojan auth header."""
from hashlib import sha256
import os
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tempfile

module = "github.com/sagernet/sing-box"
version = "v1.14.9"
source = Path(sp.check_output(["go", "list", "-m", "-f", "{{.Dir}}", module], text=True).strip())
if source.name != "sing-box@" + version:
    sys.exit("Unexpected peer module")
sp.run(["go", "mod", "verify"], check=True)
with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    peer = root / "peer"
    # Copy files rather than editing the shared module cache or the worker.
    shutil.copytree(source, peer, copy_function=shutil.copyfile)
    service = peer / "transport/trojan/service.go"
    raw = service.read_bytes()
    if sha256(raw).hexdigest() != "6ffe5d2408d4b391b2e625de0777debecbd02c1a01c1b079f46c18fcac114edf":
        sys.exit("Unexpected Trojan peer source")
    service.write_bytes(raw.replace(b'"encoding/binary"', b'"encoding/binary"\n\t"io"', 1)
                       .replace(b'conn.Read(key[:])', b'io.ReadFull(conn, key[:])', 1))
    env = dict(os.environ, GOWORK=str(root / "go.work"))
    core = Path.cwd()
    project = core.parent.parent
    shutil.copyfile(project / "go.work.sum", root / "go.work.sum")
    sp.run(["go", "work", "init", project, core], cwd=root, env=env, check=True)
    sp.run(["go", "work", "edit", "-replace=" + module + "@" + version + "=./peer"],
           cwd=root, env=env, check=True)
    sp.run(["go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-tags", "with_quic,with_utls",
            "-ldflags", "-s -w -X " + module + "/constant.Version=1.14.9-lab",
            "-o", sys.argv[1], module + "/cmd/sing-box"], env=env, check=True)
