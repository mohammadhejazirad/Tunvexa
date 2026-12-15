"""Read each internal package with libarchive and compare the payload to the build."""
import ctypes as c
import ctypes.util
from hashlib import sha256
from pathlib import Path, PurePosixPath
import subprocess
import sys

lib = c.CDLL(ctypes.util.find_library("archive") or "libarchive.so.13")


def api(function, result, *args):
    method = getattr(lib, "archive_" + function)
    method.argtypes = args
    method.restype = result
    return method


ptr, string, number = c.c_void_p, c.c_char_p, c.c_int
create = api("read_new", ptr)
filters = api("read_support_filter_all", number, ptr)
formats = api("read_support_format_all", number, ptr)
open_file = api("read_open_filename", number, ptr, string, c.c_size_t)
next_entry = api("read_next_header", number, ptr, c.POINTER(ptr))
read = api("read_data", c.c_ssize_t, ptr, ptr, c.c_size_t)
pathname = api("entry_pathname", string, ptr)
link = api("entry_symlink", string, ptr)
mode = api("entry_mode", c.c_uint, ptr)
release = api("read_free", number, ptr)
options = api("read_set_options", number, ptr, string)


def verify(package, stage):
    expected = {"usr/lib/tunvexa/" + key: stage / key for key in ["tunvexa", "tunvexa-core"]}
    expected["usr/lib/systemd/user/tunvexad.service"] = stage / "tunvexad.service"
    for f in (stage / "docs").iterdir():
        expected["usr/share/doc/tunvexa-internal/" + f.name] = f
    if package.suffix == ".apk":
        expected["etc/user/init.d/tunvexad"] = Path("packaging/linux/openrc/tunvexad")
    symlink = False
    if package.suffix == ".deb":
        data = subprocess.check_output(["dpkg-deb", "--fsys-tarfile", package])
        # Use a private temporary directory, never a shared path.
        package = stage / "data.tar"
        package.write_bytes(data)
    archive = create()
    try:
        assert filters(archive) >= 0 and formats(archive) >= 0
        if package.suffix == ".apk":
            assert options(archive, b"tar:read_concatenated_archives") >= 0
        assert open_file(archive, bytes(package), 65536) == 0
        entry = ptr()
        buf = c.create_string_buffer(65536)
        while True:
            status = next_entry(archive, c.byref(entry))
            if status == 1:
                break
            assert status == 0, (package.name, status)
            path = PurePosixPath(pathname(entry).decode())
            assert not path.is_absolute() and ".." not in path.parts
            name = str(path)
            bits = mode(entry)
            assert not bits & 0o6000
            if name == "usr/bin/tunvexa":
                assert link(entry) == b"../lib/tunvexa/tunvexa" and not symlink
                symlink = True
                continue
            assert not link(entry), name
            if bits & 0o170000 == 0o040000:
                assert bits & 0o005 == 0o005, name
                continue
            if name in (".PKGINFO", ".MTREE", ".BUILDINFO"):
                continue
            assert name in expected and bits & 0o170000 == 0o100000, (name, oct(bits))
            want = 0o755 if name == "etc/user/init.d/tunvexad" else expected[name].stat().st_mode & 0o777
            assert bits & 0o777 == want, name
            digest = sha256()
            size = 0
            while True:
                n = read(archive, buf, len(buf))
                assert n >= 0
                if n == 0:
                    break
                size += n
                assert size <= expected[name].stat().st_size
                digest.update(buf.raw[:n])
            assert digest.digest() == sha256(expected.pop(name).read_bytes()).digest(), name
        assert symlink and not expected, (package.name, symlink, list(expected))
    finally:
        release(archive)
        if package == stage / "data.tar":
            package.unlink()


if __name__ == "__main__":
    verify(Path(sys.argv[1]), Path(sys.argv[2]))
