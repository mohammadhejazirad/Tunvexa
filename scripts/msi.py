"""Generate and inspect unsigned, per-user MSI databases. No Windows execution."""
from hashlib import sha256
import json
import os
from pathlib import Path
import struct
import subprocess as sp
import sys
import tempfile
import uuid
import zipfile

os.umask(0o077)
out = Path(sys.argv[1]).absolute()
dest = out / "msi"
dest.mkdir(mode=0o700, exist_ok=True)
report = {}
for arch, machine, template in [("amd64", 0x8664, "x64"), ("arm64", 0xaa64, "Arm64")]:
    with tempfile.TemporaryDirectory() as work:
        root = Path(work)

        def guid(key):
            return str(uuid.uuid5(uuid.NAMESPACE_URL, f"urn:tunvexa:internal:{arch}:{key}")).upper()

        items = []
        refs = []
        target = "internal-windows-" + arch
        with zipfile.ZipFile(out / "packages" / (target + ".zip")) as archive:
            for index, info in enumerate(archive.infolist()):
                name = info.filename
                if Path(name).name != name or not all(c.isalnum() or c in ".-_" for c in name):
                    raise ValueError("Invalid generated filename")
                data = archive.read(name)
                if name.endswith(".exe"):
                    pe, = struct.unpack_from("<I", data, 60)
                    assert data[pe:pe+4] == b"PE\0\0" and struct.unpack_from("<H", data, pe+4)[0] == machine
                    assert data == (out / "cross" / ("windows-" + arch) / name).read_bytes()
                (root / name).write_bytes(data)
                items.append(f'<Component Id="C{index}" Guid="{guid(name)}" Win64="yes">'
                             f'<File Id="F{index}" Name="{name}" Source="{name}" KeyPath="yes"/></Component>')
                refs.append(f'<ComponentRef Id="C{index}"/>')
        # The components contain only files, without launchers or custom actions.
        # wixl 0.106 emits 64-bit components. Set the MSI architecture separately.
        wix = f"""<Wix xmlns="http://schemas.microsoft.com/wix/2006/wi">
  <Product Id="*" Name="Tunvexa Internal {arch}" Language="1033" Version="0.0.0"
           Manufacturer="Tunvexa" UpgradeCode="{guid('upgrade')}">
    <Package InstallerVersion="500" Compressed="yes" InstallScope="perUser"/>
    <Media Id="1" Cabinet="tunvexa.cab" EmbedCab="yes"/>
    <Directory Id="TARGETDIR" Name="SourceDir">
      <Directory Id="LocalAppDataFolder">
        <Directory Id="INSTALLDIR" Name="Tunvexa-Internal-{arch}">
          {''.join(items)}
        </Directory>
      </Directory>
    </Directory>
    <Feature Id="Client" Title="Tunvexa Internal" Level="1">{''.join(refs)}</Feature>
  </Product>
</Wix>"""
        (root / "client.wxs").write_text(wix)
        msi = dest / (target + ".msi")
        tmp = root / "internal.msi"
        sp.run(["wixl", "--arch", "x64", "-o", tmp, "client.wxs"], cwd=root, check=True)
        sp.run(["msibuild", tmp, "-s", "Tunvexa Internal " + arch, "Tunvexa", template + ";1033",
                "{" + str(uuid.uuid4()).upper() + "}"], cwd=root, check=True)
        summary = sp.check_output(["msiinfo", "suminfo", tmp], text=True)
        print(summary)
        assert template + ";1033" in summary and "500" in summary
        def table(name):
            return sp.check_output(["msiinfo", "export", tmp, name], text=True).splitlines()[3:]
        components = table("Component")
        assert len(components) == len(items) and all(int(row.split("\t")[3]) & 256 for row in components)
        assert not any(line.startswith("ALLUSERS\t") for line in table("Property"))
        assert not table("CustomAction")
        extracted = root / "extracted"
        extracted.mkdir()
        sp.run(["msiextract", "-C", extracted, tmp], check=True, stdout=sp.DEVNULL)
        payload = [p for p in extracted.rglob("*") if p.is_file()]
        assert len(payload) == len(items)
        for p in payload:
            assert p.read_bytes() == (root / p.name).read_bytes()
        size = sum(p.stat().st_size for p in payload)
        assert max(size, tmp.stat().st_size) <= 50_000_000
        msi.write_bytes(tmp.read_bytes())
        report[msi.name] = dict(package=msi.stat().st_size, payload=size,
                                sha256=sha256(msi.read_bytes()).hexdigest())

(dest / "sizes.json").write_text(json.dumps(report, indent=2) + "\n")
(dest / "SHA256SUMS").write_text("".join(f"{r['sha256']}  {name}\n" for name, r in sorted(report.items())))
print(report)
