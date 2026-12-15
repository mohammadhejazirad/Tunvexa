"""Read-only release watch. Review changed tags before changing any pins."""
import json
import re
import sys
import subprocess
import urllib.request
from concurrent.futures import ThreadPoolExecutor

BASELINES = {
    "SagerNet/sing-box": ("v1.14.9", "45705f2fd5aaece9b64ee55802b5ec04e658c6a0"),
    "XTLS/Xray-core": ("v26.11.9", "676eaf66f8f05d4d558ee7a74b4736623d3feeb9"),
    "OpenVPN/openvpn": ("v2.7.10", "fa51f369c51806271a75be813169e368dc13885d"),
    "openconnect": ("v9.21", "8b702bf2dbaf11302ed98629214b1df5d50a12aa"),
    "wireguard-go": ("0.0.20250522", "f333402bd9cbe0f3eeb02507bd14e23d7d639280"),
}


def read(url):
    request = urllib.request.Request(url, headers={"User-Agent": "Tunvexa-release-review"})
    with urllib.request.urlopen(request, timeout=30) as response:
        payload = response.read(4_000_001)
        if len(payload) > 4_000_000 or not response.geturl().startswith("https://"):
            raise ValueError("untrusted response")
        return payload.decode()


def current(project):
    if project == "openconnect":
        tags = json.loads(read("https://gitlab.com/api/v4/projects/openconnect%2Fopenconnect/repository/tags"))
        tag = next(t for t in tags if re.fullmatch(r"v\d+\.\d+(?:\.\d+)?", t["name"]))
        return tag["name"], tag["commit"]["id"]
    if project == "wireguard-go":
        refs = subprocess.check_output(
            ["git", "ls-remote", "--tags", "https://git.zx2c4.com/wireguard-go"],
            text=True, timeout=30
        )
        identities = dict(re.findall(r"^([a-f0-9]{40})\s+refs/tags/(0\.0\.\d{8})\^\{\}$", refs, re.M))
        commit = max(identities, key=identities.get)
        return identities[commit], commit
    base = "https://api.github.com/repos/" + project
    release = json.loads(read(base + "/releases/latest"))
    tag = release["tag_name"]
    if release["draft"] or release["prerelease"] or not re.fullmatch(r"v\d+\.\d+\.\d+", tag):
        raise ValueError("stable release not identified")
    return tag, json.loads(read(base + "/commits/" + tag))["sha"]


def check(project):
    try:
        version = current(project)
        if not re.fullmatch("[a-f0-9]{40}", version[1]):
            raise ValueError("missing commit")
    except (subprocess.SubprocessError, OSError, ValueError, KeyError, AttributeError, StopIteration, TypeError):
        print(f"{project} metadata unavailable or invalid", file=sys.stderr)
        return False
    same = BASELINES[project] == version
    print(project, *version, "unchanged" if same else "review required")
    return same


if __name__ == "__main__":
    with ThreadPoolExecutor(max_workers=4) as pool:
        results = list(pool.map(check, BASELINES))
    sys.exit(0 if all(results) else 1)
