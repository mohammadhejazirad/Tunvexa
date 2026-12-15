"""Validate the signed first release. Only the protected Actions job may publish."""
import argparse
import hashlib
import http.client
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

from release_catalog import targets, table

REPO = "mohammadhejazirad/Tunvexa"
VERSION = "1.0.0"
TAG = "v" + VERSION
GATES = {f"G{i}" for i in range(10)}
EXTRAS = {"release.json", "COMPATIBILITY.md", "LICENSE", "THIRD_PARTY_NOTICES.md",
          "provenance.intoto.jsonl", "tunvexa_1.0.0_source.tar.gz", "RELEASE_NOTES.md"}
INVENTORIES = {f"sbom-{system}-{arch}.cdx.json"
               for system in ("linux", "windows", "darwin") for arch in ("amd64", "arm64")}
SUMS = {"SHA256SUMS", "SHA256SUMS.asc"}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(path):
    require(not path.is_symlink() and path.is_file() and 0 < path.stat().st_size < 2**31,
            "Missing, linked or oversized release file")
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def gates():
    text = Path("docs/test-plan.md").read_text()
    sections = re.split(r"^## (G[0-9]) .*?$", text, flags=re.M)
    require(len(sections) == 21 and set(sections[1::2]) == GATES, "Incomplete acceptance register")
    for group, body in zip(sections[1::2], sections[2::2]):
        items = re.findall(r"^\s*[-*] \[(.)\]", body, re.M)
        require(items and all(i.lower() == "x" for i in items), f"Open acceptance criteria in {group}")
    require(Path("VERSION").read_text().strip() == VERSION, "Unapproved version")
    license_text = Path("LICENSE").read_text().lower()
    require(license_text.strip() and "pending owner" not in license_text
            and "not yet approved" not in license_text, "License approval missing")


def verify_sums(root, hashes, keyring, pin):
    require(re.fullmatch("[a-f0-9]{64}", pin) and digest(keyring) == pin, "Untrusted signing keyring")
    expected = "".join(f"{hashes[name]}  {name}\n" for name in sorted(hashes)).encode()
    sums = root / "SHA256SUMS"
    require(sums.stat().st_size == len(expected) and sums.read_bytes() == expected,
            "Signed file list differs from staging")
    with tempfile.TemporaryDirectory() as home:
        subprocess.run(["gpgv", "--homedir", home, "--keyring", keyring.resolve(),
                        root / "SHA256SUMS.asc", sums], check=True, timeout=30,
                       env={"PATH": os.defpath, "LANG": "C"})


def unique(pairs):
    data = dict(pairs)
    require(len(pairs) == len(data), "Duplicate manifest key")
    return data


def verify(root, sha, keyring, pin):
    packages = targets(VERSION)
    names = set(packages) | INVENTORIES | EXTRAS | SUMS
    require(not root.is_symlink() and root.is_dir(), "Invalid bundle directory")
    actual = {p.name for p in root.iterdir()}
    addons = {n for n in actual if re.fullmatch(
        r"tunvexa-(?:xray|openvpn|openconnect|wireguard|mihomo)_[0-9]+(?:[.][0-9]+){1,3}_"
        r"(?:linux|darwin|windows)_(?:amd64|arm64)[.](?:tar[.]gz|zip)", n)}
    names.update(addons)
    require(actual == names,
            "Require the complete signed distribution and exactly 20 base packages")
    hashes = {name: digest(root / name) for name in names}
    verify_sums(root, {n: h for n, h in hashes.items() if n not in SUMS}, keyring, pin)
    require(digest(Path("LICENSE")) == hashes["LICENSE"], "License differs from approved source")
    require((root / "release.json").stat().st_size <= 1 << 20, "Excessive metadata")
    data = json.loads((root / "release.json").read_bytes(), object_pairs_hook=unique)
    require(data["repository"] == REPO and data["version"] == VERSION and data["commit"] == sha
            and re.fullmatch("[0-9a-f]{40}", sha), "Wrong release identity")
    require(data["gates"] == dict.fromkeys(GATES, "PASS"), "Signed acceptance evidence missing")
    require(data["owner_approval"] is True and data["license_approval"] is True,
            "Signed approvals missing")
    require(set(data["optional_engines"]) == addons and
            any(n.startswith("tunvexa-xray_") and n.endswith("_linux_amd64.tar.gz") for n in addons),
            "Optional engine inventory missing or inconsistent")
    for name in addons:
        row = data["optional_engines"][name]
        require(row["sha256"] == hashes[name] and row["native_runtime"] == "PASS"
                and row["package"] == (root / name).stat().st_size
                and type(row["payload"]) is int and row["payload"] > 0, "Invalid optional bundle")
    files = data["packages"]
    require(set(files) == set(packages), "Incomplete signed inventory")
    for name, row in files.items():
        require(row["sha256"] == hashes[name] and row["package"] == (root / name).stat().st_size
                and type(row["payload"]) is int and 0 < row["payload"] <= 50_000_000,
                "Invalid package size or digest")
        require(row["native_install"] == "PASS" and row["native_runtime"] == "PASS"
                and row["signature"] == "PASS", "Unsigned or untested package")
        if name.endswith(".pkg"):
            require(row["notarization"] == "PASS", "Missing Apple notarization evidence")
    url = f"https://github.com/{REPO}/releases/download/{TAG}"
    notes = table(files, True, VERSION, url)
    notes += "\n### Optional engines\n\n"
    for name in sorted(addons):
        row = data["optional_engines"][name]
        notes += f"- [{name}]({url}/{name}) ({row['package']/1e6:.2f} MB, {row['payload']/1e6:.2f} MB unpacked)\n"
    notes += "\n### Verification and source\n\n"
    for name in sorted(names - set(packages) - addons):
        notes += f"- [{name}]({url}/{name})\n"
    require((root / "RELEASE_NOTES.md").stat().st_size <= 64000, "Excessive release notes")
    notes += "\n" + (root / "RELEASE_NOTES.md").read_text()
    return hashes, notes


def api(method, endpoint, data=None, upload=None):
    host = "uploads.github.com" if upload else "api.github.com"
    headers = {"Authorization": "Bearer " + os.environ["GH_TOKEN"], "User-Agent": "Tunvexa-release",
               "Content-Type": "application/octet-stream" if upload else "application/json"}
    conn = http.client.HTTPSConnection(host, timeout=300)
    body = upload.open("rb") if upload else json.dumps(data).encode() if data else None
    if upload:
        headers["Content-Length"] = str(upload.stat().st_size)
    try:
        conn.request(method, f"/repos/{REPO}/{endpoint}", body, headers)
        reply = conn.getresponse()
        raw = reply.read()
        require(200 <= reply.status < 300, f"GitHub {method} failed with HTTP {reply.status}")
        return json.loads(raw) if raw else None
    finally:
        if upload:
            body.close()
        conn.close()


def match_assets(release, hashes):
    actual = {asset["name"]: asset["digest"] for asset in release["assets"] if asset["state"] == "uploaded"}
    require(len(release["assets"]) == len(hashes) and actual == {k: "sha256:" + v for k, v in hashes.items()},
            "Remote asset inventory differs from the signed bundle")


def publish(root, sha, hashes, notes):
    require(os.environ.get("GITHUB_ACTIONS") == "true" and os.environ["GITHUB_REPOSITORY"] == REPO
            and os.environ["GITHUB_REF"] == "refs/heads/main" and os.environ["GITHUB_REF_PROTECTED"] == "true"
            and os.environ["GITHUB_SHA"] == sha, "Protected main required")

    def preflight():
        branch = api("GET", "branches/main")
        require(branch["protected"] and branch["commit"]["sha"] == sha, "Main changed or unprotected")
        require(not api("GET", f"git/matching-refs/tags/{TAG}"), "Existing tag, refusing replacement")

    releases = api("GET", "releases?per_page=100")
    if releases:
        require(len(releases) == 1, "Review existing releases")
        prior = releases[0]
        require(prior["tag_name"] == TAG and not prior["draft"] and not prior["prerelease"]
                and api("GET", f"commits/{TAG}")["sha"] == sha, "Release conflict")
        match_assets(prior, hashes)
        print("Identical release already published")
        return
    preflight()
    created = api("POST", "releases", {"tag_name": TAG, "target_commitish": sha, "draft": True,
                                       "name": f"Tunvexa {TAG}", "body": notes, "prerelease": False})
    resource = f"releases/{created['id']}"
    try:
        for name in sorted(hashes):
            api("POST", f"{resource}/assets?name={name}", upload=root / name)
        draft = api("GET", resource)
        require(draft["draft"] and draft["target_commitish"] == sha and draft["tag_name"] == TAG
                and not draft["prerelease"] and draft["body"].replace("\r\n", "\n") == notes, "Draft metadata changed")
        match_assets(draft, hashes)
        preflight()
        result = api("PATCH", resource, {"draft": False, "make_latest": "true"})
        require(not result["draft"] and api("GET", f"commits/{TAG}")["sha"] == sha, "Verify published tag")
        match_assets(result, hashes)
    except Exception:
        # Never delete an existing tag or an already published release.
        if api("GET", resource)["draft"]:
            api("DELETE", resource)
        raise


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bundle", type=Path)
    parser.add_argument("--publish", action="store_true")
    args = parser.parse_args()
    try:
        gates()
    except (OSError, ValueError) as error:
        raise SystemExit(f"Release blocked. {error}") from None
    if args.bundle:
        commit = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
        checked, body = verify(args.bundle, commit, Path("packaging/release-keyring.gpg"),
                               os.environ["RELEASE_KEYRING_SHA256"])
        if args.publish:
            publish(args.bundle, commit, checked, body)
        else:
            print(body)
    elif args.publish:
        parser.error("--publish requires an approved bundle")
