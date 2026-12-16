"""Run stock HTTPUpgrade trials in a private Linux namespace with real TCP segmentation."""
import argparse
import json
import os
from pathlib import Path
import platform
import socket
import subprocess as sp
import sys


def output(*args):
    return sp.check_output(args, text=True)


def trial(count, parent_ns):
    # The only entry point to this function is the child of unshare below.
    if os.stat("/proc/self/ns/net").st_ino == parent_ns:
        raise RuntimeError("Network namespace did not change")
    if socket.if_nameindex() != [(1, "lo")]:
        raise RuntimeError("Unexpected network interface")
    sp.run(["ip", "link", "set", "lo", "up", "mtu", "1280"], check=True)
    sp.run(["ethtool", "-K", "lo", "tso", "off", "gso", "off", "gro", "off"], check=True)
    features = output("ethtool", "-k", "lo").splitlines()
    for feature in ("tcp-segmentation-offload", "generic-segmentation-offload", "generic-receive-offload"):
        if feature + ": off" not in features:
            raise RuntimeError("Unexpected offload settings")
    sp.run(["tc", "qdisc", "add", "dev", "lo", "root", "netem", "delay", "3ms", "1ms"], check=True)
    link, = json.loads(output("ip", "-j", "link", "show", "lo"))
    if link["mtu"] != 1280 or "UP" not in link["flags"]:
        raise RuntimeError("Private interface setup failed")
    args = ["setpriv", "--ambient-caps=-all", "--inh-caps=-all", "--no-new-privs",
            sys.executable, str(Path(__file__).with_name("trojan-trials.py")), "stock", str(count)]
    result = sp.run(args, cwd=Path(__file__).resolve().parents[1], stdout=sp.PIPE, text=True)
    if result.returncode:
        sys.stdout.write(result.stdout)
        raise SystemExit(result.returncode)
    stats, = json.loads(output("tc", "-s", "-json", "qdisc", "show", "dev", "lo"))
    if stats["kind"] != "netem" or stats["packets"] <= count or stats["bytes"] < 65536 * count:
        raise RuntimeError("Insufficient traffic through netem")
    report = json.loads(result.stdout)
    report["network"] = dict(kernel=platform.release(), arch=platform.machine(), mtu=link["mtu"],
                             offloads_disabled=["tso", "gso", "gro"], delay_ms=3, jitter_ms=1,
                             packets=stats["packets"], bytes=stats["bytes"], drops=stats["drops"])
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("count", type=int)
    args = parser.parse_args()
    if not 1 <= args.count <= 200 or os.geteuid() == 0:
        parser.error("Use an ordinary account and 1 to 200 trials")
    # Keep network setup inside a new user and network namespace. A failed
    # unshare must never fall back to configuring the invoking host.
    parent_ns = os.stat("/proc/self/ns/net").st_ino
    code = "import sys, trojan_network; trojan_network.trial(int(sys.argv[1]), int(sys.argv[2]))"
    result = sp.run(["unshare", "--map-current-user", "--keep-caps", "--net",
                     sys.executable, "-c", code, str(args.count), str(parent_ns)],
                    cwd=Path(__file__).resolve().parent)
    sys.exit(result.returncode)
