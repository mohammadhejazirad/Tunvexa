"""Assemble internal Linux AppImages from a pinned, signed Type 2 runtime."""
from hashlib import sha256
import json
import os
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tarfile
import tempfile

os.umask(0o077)
out = Path(sys.argv[1]).absolute()
inputs = Path(sys.argv[2]).absolute()
dest = out / "appimage"
dest.mkdir(exist_ok=True, mode=0o700)
pins = {
    "signing-pubkey.asc": "db8b615eb5bbf5e8418d52906b4a492960926370e2c5041ad6acaccda56ef0c6",
    "repo-LICENSE": "aa154fc9070614bbe7921f89db11efd1dba7a1f3a41685958110e2230f9c0ca1",
    "runtime-x86_64": "2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d",
    "runtime-aarch64": "00cbdfcf917cc6c0ff6d3347d59e0ca1f7f45a6df1a428a0d6d8a78664d87444",
}
for name, digest in pins.items():
    if sha256((inputs / name).read_bytes()).hexdigest() != digest:
        raise ValueError(f"Untrusted {name}")
report = {}
with tempfile.TemporaryDirectory() as work:
    root = Path(work)
    keyring = root / "trusted.gpg"
    sp.run(["gpg", "--homedir", root, "--batch", "--dearmor", "-o", keyring,
            inputs / "signing-pubkey.asc"], check=True)
    for arch, runtime in [("amd64", "runtime-x86_64"), ("arm64", "runtime-aarch64")]:
        binary = inputs / runtime
        sp.run(["gpgv", "--homedir", root, "--keyring", keyring, inputs / (runtime + ".sig"), binary], check=True)
        data = binary.read_bytes()
        assert sha256(data).hexdigest() == pins[runtime]
        app = root / arch
        app.mkdir()
        target = "internal-linux-" + arch
        with tarfile.open(out / "packages" / (target + ".tar.gz")) as archive:
            for entry in archive:
                if not entry.isreg() or Path(entry.name).name != entry.name or entry.size > 50_000_000:
                    raise ValueError("Invalid generated base archive")
            archive.extractall(app, filter="data")
        for file in ("tunvexa", "tunvexa-core"):
            assert (app / file).read_bytes() == (out / "cross" / ("linux-" + arch) / file).read_bytes()
        (app / "AppRun").symlink_to("tunvexa")
        (app / "tunvexa.desktop").write_text(
            "[Desktop Entry]\nType=Application\nName=Tunvexa Internal\nTerminal=true\n"
            "Exec=tunvexa\nIcon=tunvexa\nCategories=Network;\n")
        shutil.copyfile("assets/icon.png", app / "tunvexa.png")
        shutil.copyfile(inputs / "repo-LICENSE", app / "AppImage-LICENSE")
        squash = root / (arch + ".squashfs")
        sp.run(["mksquashfs", app, squash, "-all-root", "-noappend", "-no-xattrs", "-no-progress",
                "-processors", "2", "-comp", "zstd", "-mkfs-time", "1767225600", "-all-time", "1767225600"],
               check=True, stdout=sp.DEVNULL)
        package = dest / (target + ".AppImage")
        package.write_bytes(data + squash.read_bytes())
        package.chmod(0o700)
        extracted = root / ("check-" + arch)
        sp.run(["unsquashfs", "-processors", "2", "-quiet", "-no-progress", "-offset", str(len(data)),
                "-dest", extracted, package], check=True)
        assert sorted(p.name for p in app.iterdir()) == sorted(p.name for p in extracted.iterdir())
        assert os.readlink(extracted / "AppRun") == "tunvexa"
        for file in app.iterdir():
            assert file.read_bytes() == (extracted / file.name).read_bytes()
        if arch == "amd64":
            env = dict(HOME=work, TMPDIR=work, PATH="/usr/bin:/bin", LANG="C")
            sp.run([package, "--appimage-extract-and-run", "engines", "verify"], cwd=root,
                   env=env, timeout=15, check=True)
        size = sum(p.stat().st_size for p in extracted.iterdir() if not p.is_symlink())
        total = size + len(data)
        assert max(total, package.stat().st_size) <= 50_000_000
        report[package.name] = dict(package=package.stat().st_size, payload=size,
                                    runtime=len(data), sha256=sha256(package.read_bytes()).hexdigest())
(dest / "sizes.json").write_text(json.dumps(report, indent=2) + "\n")
(dest / "SHA256SUMS").write_text("".join(f"{r['sha256']}  {name}\n" for name, r in sorted(report.items())))
print(report)
