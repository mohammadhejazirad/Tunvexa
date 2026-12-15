"""Load matching networking modules into the isolated KVM images."""
from pathlib import Path
import subprocess as sp

RELEASE = "7.0.0-48-generic"


def populate_modules(root):
    (root / "mods").mkdir(exist_ok=True)
    modules = []
    for module in ("veth", "tcp_diag", "udp_diag", "nft_ct"):
        for line in sp.check_output(["modprobe", "--set-version", RELEASE, "--show-depends", module],
                                    text=True).splitlines():
            if line.startswith("insmod ") and line.split()[1] not in modules:
                modules.append(line.split()[1])
    for index, name in enumerate(modules):
        (root / f"mods/{index:02}.ko").write_bytes(sp.check_output(["zstd", "-dc", name]))
