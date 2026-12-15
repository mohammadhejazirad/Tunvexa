"""Build unsigned internal payloads. Validate contents without installing on the host."""
import gzip
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tarfile
import tempfile
import zipfile

out = Path(sys.argv[1]).absolute()
packages = out / "packages"
packages.mkdir(mode=0o700, exist_ok=True)
os.umask(0o077)
limit = 50_000_000
report = {}
env = dict(os.environ, SOURCE_DATE_EPOCH="1767225600", TZ="UTC", LC_ALL="C")


def record(path, target, extracted):
    if max(extracted, path.stat().st_size) > limit:
        raise ValueError(f"{target} payload exceeds the decimal size limit")
    report[path.name] = dict(target=target, package=path.stat().st_size, payload=extracted,
                             sha256=hashlib.sha256(path.read_bytes()).hexdigest())


def portable(target, files):
    name = "internal-" + target
    if target.startswith("windows-"):
        dest = packages / (name + ".zip")
        with zipfile.ZipFile(dest, "w") as archive:
            for key, path in files.items():
                entry = zipfile.ZipInfo(key)
                archive.writestr(entry, path.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
        with zipfile.ZipFile(dest) as archive:
            assert archive.namelist() == list(files)
            for key, path in files.items():
                assert archive.read(key) == path.read_bytes()
    else:
        dest = packages / (name + ".tar.gz")
        with dest.open("wb") as stream:
            with gzip.GzipFile(filename="", mode="wb", fileobj=stream, mtime=0) as compressed:
                with tarfile.open(fileobj=compressed, mode="w") as archive:
                    for key, path in files.items():
                        info = tarfile.TarInfo(key)
                        info.size = path.stat().st_size
                        info.mode = 0o700 if key.startswith("tunvexa") else 0o600
                        with path.open("rb") as src:
                            archive.addfile(info, src)
        with tarfile.open(dest) as archive:
            assert archive.getnames() == list(files)
            for key, path in files.items():
                assert archive.extractfile(key).read() == path.read_bytes()
    record(dest, target, sum(p.stat().st_size for p in files.values()))


def native(stage, arch, rev, kind, dest):
    variables = dict(env, TVX_STAGE=str(stage), TVX_ARCH=arch, TVX_REV=str(rev))
    sp.run([out / "nfpm", "package", "--config", "packaging/linux/nfpm.yaml", "--packager",
            kind, "--target", dest], env=variables, check=True)


def dpkg(package, stage):
    # Use an empty disposable root and database. These builds contain no
    # maintainer scripts. Do not let dpkg use the host database or triggers.
    with tempfile.TemporaryDirectory() as work:
        root = Path(work)
        database = root / "var/lib/dpkg"
        (database / "updates").mkdir(parents=True)
        (database / "status").touch()
        command = ["dpkg", "--force-not-root", "--no-triggers", "--root=" + work,
                   "--admindir=" + str(database), "--log=" + str(root / "dpkg.log")]
        older = root / "earlier.deb"
        native(stage, "amd64", 1, "deb", older)
        sentinel = root / "home/test/vault"
        sentinel.parent.mkdir(parents=True)
        sentinel.write_bytes(os.urandom(64))
        original = sentinel.read_bytes()
        for candidate in (older, package, package):
            sp.run([*command, "--install", candidate], check=True)
            binary = root / "usr/bin/tunvexa"
            assert binary.resolve() == root / "usr/lib/tunvexa/tunvexa"
            sp.run([binary, "engines", "verify"], check=True)
            assert (root / "usr/lib/systemd/user/tunvexad.service").is_file()
            assert (root / "usr/share/doc/tunvexa-internal/NOTICE").is_file()
        sp.run([*command, "--purge", "tunvexa-internal"], check=True)
        assert not binary.is_symlink() and not (root / "usr/lib/tunvexa").exists()
        assert sentinel.read_bytes() == original
        print("PASS isolated dpkg install, revision upgrade, reinstall, verification and purge")


def linux(target, arch, files):
    with tempfile.TemporaryDirectory() as work:
        stage = Path(work)
        docs = stage / "docs"
        docs.mkdir(mode=0o755)
        docs.chmod(0o755)
        for key, path in files.items():
            dest = (stage if key.startswith("tunvexa") else docs) / key
            shutil.copyfile(path, dest)
            dest.chmod(0o755 if key.startswith("tunvexa") else 0o644)
        unit = Path("packaging/linux/systemd/tunvexad.service").read_text()
        (stage / "tunvexad.service").write_text(unit.replace("%h/.local/lib", "/usr/lib"))
        (stage / "tunvexad.service").chmod(0o644)
        for entry in [*stage.rglob("*"), docs]:
            os.utime(entry, (1767225600, 1767225600))
        size = sum(p.stat().st_size for p in stage.rglob("*") if p.is_file())
        cpu = {"amd64": "x86_64", "arm64": "aarch64"}[arch]
        for kind, suffix in (("deb", arch + ".deb"), ("rpm", cpu + ".rpm"),
                             ("apk", cpu + ".apk"), ("archlinux", cpu + ".pkg.tar.zst")):
            path = packages / ("tunvexa-internal-0.0.0-2-" + suffix)
            native(stage, arch, 2, kind, path)
            sp.run([sys.executable, "scripts/package-verify.py", path, stage], check=True)
            extra = Path("packaging/linux/openrc/tunvexad").stat().st_size if kind == "apk" else 0
            record(path, target, size + extra)
            if kind == "deb":
                assert sp.check_output(["dpkg-deb", "-f", path, "Architecture"]).decode().strip() == arch
                if arch == "amd64":
                    dpkg(path, stage)
            if kind == "archlinux":
                sp.run(["zstd", "-qt", path], check=True)
            if kind == "apk":
                with gzip.open(path) as stream:
                    assert b".PKGINFO" in stream.read(1024)
            if kind == "rpm":
                assert path.read_bytes()[:4] == bytes.fromhex("edabeedb")


for system in ["linux", "windows", "darwin"]:
    for arch in ["amd64", "arm64"]:
        target = system + "-" + arch
        folder = out / "cross" / target
        sp.run([sys.executable, "scripts/inventory.py", folder, target], check=True)
        suffix = ".exe" if system == "windows" else ""
        files = {f + suffix: folder / (f + suffix) for f in ["tunvexa", "tunvexa-core"]}
        files.update({f: folder / f for f in ["THIRD_PARTY_NOTICES.md", "sbom.cdx.json"]})
        files.update({f: Path(f) for f in ["LICENSE", "NOTICE", "README.md", "README.fa.md"]})
        files["GPL-3.0.txt"] = Path("docs/licenses/GPL-3.0.txt")
        portable(target, files)
        if system == "linux":
            linux(target, arch, files)
(packages / "sizes.json").write_text(json.dumps(report, indent=2) + "\n")
(packages / "SHA256SUMS").write_text("".join(f"{r['sha256']}  {name}\n" for name, r in sorted(report.items())))
