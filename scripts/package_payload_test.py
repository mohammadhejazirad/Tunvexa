"""Negative tests for build-time archive handling. No installation or privileged calls."""
import gzip
import io
import os
from pathlib import Path
import runpy
import subprocess
import sys
import tarfile
import tempfile
import unittest
import warnings
import zipfile

from package_payload import LIMIT, verify_archive

SCRIPTS = Path(__file__).parent
native = runpy.run_path(str(SCRIPTS / "package-verify.py"))
DATA = b"internal build test"


def member(name, mode=0o644, kind=tarfile.REGTYPE, target="", owner=0):
    entry = tarfile.TarInfo(name)
    entry.type = kind
    entry.mode = mode
    entry.linkname = target
    entry.size = len(DATA) if kind == tarfile.REGTYPE else 0
    entry.uid = owner
    return entry


def make_tar(path, entries, compressed=False):
    with tarfile.open(path, "w:gz" if compressed else "w") as archive:
        for entry in entries:
            archive.addfile(entry, io.BytesIO(DATA))


class PackageChecks(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name)
        self.source = self.root / "source"
        self.source.write_bytes(DATA)
        self.source.chmod(0o644)
        self.files = {"NOTICE": self.source}

    def test_native_payload(self):
        path = self.root / "test.tar"
        good = member("usr/lib/tunvexa/NOTICE")
        launcher = member("usr/bin/tunvexa", 0o777, tarfile.SYMTYPE, "../lib/tunvexa/tunvexa")

        def check(entries):
            make_tar(path, entries)
            native["inspect"](path, "tar", {good.name: self.source}, set())

        check([good, launcher, member("usr/lib", 0o755, tarfile.DIRTYPE)])
        for bad in ([good], [good, launcher, good], [good, launcher, member("etc/other", 0o755, tarfile.DIRTYPE)],
                    [good, launcher, member("usr", 0o777, tarfile.DIRTYPE)],
                    [good, member(launcher.name, 0o777, tarfile.SYMTYPE, "/tmp/test")],
                    [member(good.name, owner=42), launcher], [member(good.name, 0o4644), launcher],
                    [member(good.name, kind=tarfile.FIFOTYPE), launcher],
                    [member(good.name, kind=tarfile.LNKTYPE, target="other"), launcher],
                    [member("usr/../NOTICE"), launcher], [member("/" + good.name), launcher]):
            with self.subTest(entries=[e.name for e in bad]), self.assertRaises(ValueError):
                check(bad)
        attributed = member(good.name)
        attributed.pax_headers = {"SCHILY.xattr.user.test": "unexpected"}
        with self.assertRaisesRegex(ValueError, "attributes"):
            check([attributed, launcher])
        self.source.write_bytes(b"X" * len(DATA))
        with self.assertRaisesRegex(ValueError, "payload mismatch"):
            check([good, launcher])

    def test_debian_control(self):
        path = self.root / "control.tar"
        for extra in ([], [member("./postinst", 0o755)]):
            make_tar(path, [member("./control"), member("./md5sums"), *extra])
            args = (path, "tar", {}, {"control", "md5sums"}, False)
            if extra:
                with self.assertRaises(ValueError):
                    native["inspect"](*args)
            else:
                native["inspect"](*args)

    def test_portable_tar(self):
        path = self.root / "payload.tar.gz"
        good = member("NOTICE", 0o600)
        make_tar(path, [good], True)
        verify_archive(path, self.files)
        with gzip.open(path, "ab") as stream:
            stream.write(b"\0" * (2 << 20))
        with self.assertRaises(ValueError):
            verify_archive(path, self.files)
        for entries in ([member("../escape", 0o600)], [member("NOTICE", 0o666)], [good, good],
                        [member("NOTICE", kind=tarfile.SYMTYPE, target="outside")]):
            make_tar(path, entries, True)
            with self.assertRaises(ValueError):
                verify_archive(path, self.files)
        make_tar(path, [good], True)
        with self.source.open("r+b") as f:
            f.truncate(LIMIT + 1)
        with self.assertRaisesRegex(ValueError, "payload size"):
            verify_archive(path, self.files)

    def test_portable_zip(self):
        path = self.root / "payload.zip"
        for names, mode, content in ((["NOTICE"], 0o600, DATA), (["NOTICE", "NOTICE"], 0o600, DATA),
                                     (["../escape"], 0o600, DATA), (["NOTICE"], 0o120777, DATA),
                                     (["NOTICE"], 0o600, DATA + b"x"), (["NOTICE"], 0o600, DATA.upper())):
            with warnings.catch_warnings(), zipfile.ZipFile(path, "w") as archive:
                warnings.filterwarnings("ignore", "Duplicate name")
                for name in names:
                    info = zipfile.ZipInfo(name)
                    info.external_attr = mode << 16
                    archive.writestr(info, content, compress_type=zipfile.ZIP_DEFLATED)
            if names == ["NOTICE"] and mode == 0o600 and content == DATA:
                verify_archive(path, self.files)
            else:
                with self.assertRaises(ValueError):
                    verify_archive(path, self.files)

    def test_staging_refuses_existing_links(self):
        path = self.root / "payload.tar.gz"
        make_tar(path, [member("NOTICE", 0o600)], True)
        outside = self.root / "unrelated"
        outside.write_bytes(b"preserve")
        (self.root / "NOTICE").symlink_to(outside)
        with self.assertRaises(FileExistsError):
            verify_archive(path, self.files, self.root)
        self.assertEqual(outside.read_bytes(), b"preserve")

    def test_no_optimized_packaging(self):
        for name in ("package", "msi", "appimage", "optional-xray", "rpm-test"):
            proc = subprocess.run([sys.executable, "-O", SCRIPTS / (name + ".py")], capture_output=True)
            self.assertNotEqual(proc.returncode, 0)
            self.assertIn(b"requires Python assertions", proc.stderr)


if __name__ == "__main__":
    os.umask(0o077)
    unittest.main()
