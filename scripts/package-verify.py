"""Check the exact native Linux payload before running package transactions."""
import ctypes as c
import ctypes.util
from hashlib import file_digest, sha256
from pathlib import Path, PurePosixPath
import stat
import subprocess
import sys
import tempfile

LIMIT = 50_000_000
METADATA_LIMIT = 1 << 20
LAUNCHER = "usr/bin/tunvexa"
lib = c.CDLL(ctypes.util.find_library("archive") or "libarchive.so.13")


def api(function, result, *args):
    method = getattr(lib, "archive_" + function)
    method.argtypes = args
    method.restype = result
    return method


ptr, string, number = c.c_void_p, c.c_char_p, c.c_int
create = api("read_new", ptr)
open_file = api("read_open_filename", number, ptr, string, c.c_size_t)
next_entry = api("read_next_header", number, ptr, c.POINTER(ptr))
read = api("read_data", c.c_ssize_t, ptr, ptr, c.c_size_t)
pathname = api("entry_pathname", string, ptr)
link = api("entry_symlink", string, ptr)
hardlink = api("entry_hardlink", string, ptr)
uid = api("entry_uid", c.c_int64, ptr)
gid = api("entry_gid", c.c_int64, ptr)
size = api("entry_size", c.c_int64, ptr)
mode = api("entry_mode", c.c_uint, ptr)
xattrs = api("entry_xattr_count", number, ptr)
acls = api("entry_acl_types", number, ptr)
release = api("read_free", number, ptr)
options = api("read_set_options", number, ptr, string)


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def check_content(archive, buf, source, length):
    require(source.stat().st_size == length, "unexpected file size")
    digest = sha256()
    remaining = length
    while remaining:
        n = read(archive, buf, min(len(buf), remaining))
        require(0 < n <= remaining, "truncated archive member")
        digest.update(buf.raw[:n])
        remaining -= n
    require(read(archive, buf, 1) == 0, "excess data")
    with source.open("rb") as stream:
        require(digest.digest() == file_digest(stream, "sha256").digest(), "payload mismatch")


def inspect(path, kind, expected, metadata, launcher=True):
    """Stream regular files only. Never materialize paths supplied by the archive."""
    required = set(expected) | metadata
    if launcher:
        required.add(LAUNCHER)
    directories = {str(parent) for item in required for parent in PurePosixPath(item).parents
                   if parent != PurePosixPath(".")}
    archive = create()
    require(archive, "archive allocation failed")
    try:
        # Only enable the codecs used in these locally generated packages.
        for feature in {"rpm": ("format_cpio", "filter_rpm", "filter_gzip"),
                        "apk": ("format_tar", "filter_gzip"),
                        "zst": ("format_tar", "filter_zstd"),
                        "tar": ("format_tar",)}[kind]:
            require(api("read_support_" + feature, number, ptr)(archive) == 0, "missing archive codec")
        if kind != "rpm":
            require(options(archive, b"tar:read_concatenated_archives") == 0, "missing tar support")
        require(open_file(archive, bytes(path), 65536) == 0, "cannot open archive")
        entry = ptr()
        buf = c.create_string_buffer(65536)
        seen = set()
        total = 0
        while True:
            status = next_entry(archive, c.byref(entry))
            if status == 1:
                break
            require(status == 0 and pathname(entry), "invalid archive header")
            name = pathname(entry).decode().removeprefix("./")
            bits = mode(entry)
            if stat.S_ISDIR(bits):
                name = name.removesuffix("/")
            require(name in required or name in directories, "unexpected package path")
            require(name not in seen, "duplicate package entry")
            seen.add(name)
            require(uid(entry) == gid(entry) == 0 and not hardlink(entry)
                    and not xattrs(entry) and not acls(entry), "unsafe ownership, link or attributes")
            length = size(entry)
            total += length
            require(length >= 0 and total <= LIMIT, "invalid or excessive payload size")
            if name == LAUNCHER:
                require(stat.S_ISLNK(bits) and link(entry) == b"../lib/tunvexa/tunvexa",
                        "invalid launcher link")
            elif name in directories:
                require(bits == stat.S_IFDIR | 0o755 and length == 0, "unsafe directory")
            elif name in metadata:
                require(bits in (stat.S_IFREG | 0o600, stat.S_IFREG | 0o644)
                        and 0 < length <= METADATA_LIMIT, "unsafe metadata")
            else:
                source = expected[name]
                permissions = 0o755 if name == "etc/user/init.d/tunvexad" else stat.S_IMODE(source.stat().st_mode)
                require(permissions in (0o644, 0o755) and bits == stat.S_IFREG | permissions,
                        "unexpected file permissions or type")
                check_content(archive, buf, source, length)
        require(required <= seen, "incomplete archive")
    finally:
        release(archive)


def deb_section(package, flag, limit, expected, metadata, launcher):
    # dpkg-deb emits an uncompressed tar. Bound its output before parsing.
    with tempfile.NamedTemporaryFile() as temp:
        with subprocess.Popen(["dpkg-deb", flag, package], stdout=subprocess.PIPE) as proc:
            try:
                while chunk := proc.stdout.read(65536):
                    require(temp.tell() + len(chunk) <= limit, "oversized Debian section")
                    temp.write(chunk)
            except BaseException:
                proc.kill()
                raise
            require(proc.wait() == 0, "invalid Debian package")
        temp.flush()
        inspect(Path(temp.name), "tar", expected, metadata, launcher)


def verify(package, stage):
    require(package.is_file() and not package.is_symlink() and 0 < package.stat().st_size <= LIMIT,
            "invalid package file or size")
    expected = {"usr/lib/tunvexa/" + key: stage / key for key in ["tunvexa", "tunvexa-core"]}
    expected["usr/lib/systemd/user/tunvexad.service"] = stage / "tunvexad.service"
    for f in (stage / "docs").iterdir():
        expected["usr/share/doc/tunvexa-internal/" + f.name] = f
    if package.suffix == ".deb":
        deb_section(package, "--ctrl-tarfile", METADATA_LIMIT, {}, {"control", "md5sums"}, False)
        deb_section(package, "--fsys-tarfile", LIMIT + METADATA_LIMIT, expected, set(), True)
        return
    if package.suffix == ".apk":
        expected["etc/user/init.d/tunvexad"] = Path("packaging/linux/openrc/tunvexad")
    metadata = {".apk": {".PKGINFO"}, ".zst": {".PKGINFO", ".MTREE"}, ".rpm": set()}
    require(package.suffix in metadata, "unknown package type")
    inspect(package, package.suffix[1:], expected, metadata[package.suffix])


if __name__ == "__main__":
    try:
        verify(Path(sys.argv[1]), Path(sys.argv[2]))
    except (OSError, ValueError) as error:
        sys.exit(f"Package verification failed. {error}")
