"""Scan linked Go modules offline and require coverage of every inventory version."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tempfile
import zipfile


def module(name, version):
    # The scanner reports Go versions without the leading v.
    return name, version.removeprefix("v")


def scan(scanner, work, inventory=None):
    if inventory is None:
        # Positive control only. No dependency is downloaded, built or executed.
        expected = {("golang.org/x/net", "0.16.0")}
    else:
        expected = set()
        for component in json.loads(inventory.read_bytes())["components"]:
            if component["type"] == "application":
                continue
            if component["name"] == "Go standard library":
                version = component["version"]
                if not version.startswith("go1.") or version != component["bom-ref"]:
                    raise ValueError("Invalid standard library version")
                expected.add(("stdlib", version.removeprefix("go")))
                continue
            if component.get("purl") != "pkg:golang/" + component["name"] + "@" + component["version"]:
                raise ValueError("Missing or unsupported Go package URL")
            expected.add(module(component["name"], component["version"]))
        if len(expected) < 2 or sum(name == "stdlib" for name, _ in expected) != 1:
            raise ValueError("Missing Go modules or standard library")
    local = work / "sbom.cdx.json"
    components = [dict(type="library", name=name, version="v"+version,
                       purl="pkg:golang/"+name+"@v"+version) for name, version in sorted(expected)]
    local.write_text(json.dumps(dict(bomFormat="CycloneDX", specVersion="1.5",
                                     version=1, components=components)))
    result = sp.run([scanner, "scan", "source", "--offline", "--all-packages", "--format=json",
                     "-L", local], cwd=work, stdout=sp.PIPE, timeout=180,
                    env=dict(os.environ, OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY=str(work)))
    if result.returncode not in (0, 1):
        raise RuntimeError(f"OSV scan failed with code {result.returncode}")
    seen = set()
    findings = set()
    for group in json.loads(result.stdout)["results"]:
        for item in group["packages"]:
            record = item["package"]
            if record["ecosystem"] != "Go":
                raise ValueError("Unexpected ecosystem for the Go inventory")
            key = module(record["name"], record["version"])
            seen.add(key)
            for advisory in item.get("vulnerabilities", []):
                findings.add((*key, advisory["id"]))
    if seen != expected:
        print("Missing", sorted(expected - seen))
        print("Unexpected", sorted(seen - expected))
        raise ValueError("OSV scan coverage does not match the Go module inventory")
    if inventory is None:
        if result.returncode != 1 or ("golang.org/x/net", "0.16.0", "GO-2023-2102") not in findings:
            raise ValueError("OSV scanner failed its known-advisory control")
        print("OSV positive control detected GO-2023-2102 on a separate test inventory")
        return
    for finding in sorted(findings):
        print("OSV finding", *finding)
    print(inventory.parent.name, inventory.name, "Go modules", len(seen)-1,
          "plus stdlib, advisory matches", len(findings))
    return not findings and result.returncode == 0


def main(scanner, database, inventories):
    if not inventories or not 0 < database.stat().st_size <= 64 << 20:
        raise ValueError("Missing inventory or invalid Go database size")
    with zipfile.ZipFile(database) as archive:
        items = archive.infolist()
        if (not 0 < len(items) <= 100_000 or sum(i.file_size for i in items) > 256 << 20
                or len(set(archive.namelist())) != len(items)
                or any(not item.filename.endswith(".json") or "/" in item.filename
                       or "\\" in item.filename or item.file_size > 4 << 20 for item in items)
                or any(json.loads(archive.read(i)).get("id") != i.filename[:-5] for i in items)):
            raise ValueError("Invalid OSV Go database archive")
    print("OSV Go database SHA-256", hashlib.sha256(database.read_bytes()).hexdigest())
    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        local = work / "osv-scalibr/Go/all.zip"
        local.parent.mkdir(parents=True)
        shutil.copyfile(database, local)
        scan(scanner, work)
        results = [scan(scanner, work, inventory) for inventory in inventories]
        if not all(results):
            sys.exit("Review all OSV findings before using these builds")


if __name__ == "__main__":
    os.umask(0o077)
    binary, db, *inputs = [Path(p).absolute() for p in sys.argv[1:]]
    main(binary, db, inputs)
