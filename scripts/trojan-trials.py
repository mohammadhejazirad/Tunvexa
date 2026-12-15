"""Run the HTTPUpgrade interoperability trial without publishing raw peer logs."""
import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys

SUITE = "TestTLSLab"
CASE = SUITE + "/trojan-httpupgrade"
STEPS = ("remote-name", "duplex", "udp4", "udp6", "ipv6-origin", "reconnect")
EXPECTED = {SUITE, CASE, *(CASE + "/" + step for step in STEPS)}


def run(peer, count):
    env = dict(os.environ, TVX_STOCK_PEER="1" if peer == "stock" else "0")
    worker = Path(env["TUNVEXA_TEST_CORE"])
    server = Path(env["TUNVEXA_TEST_SERVER"])
    report = dict(peer=peer, requested=count, passed=0, failed=0, incomplete=0,
                  worker_sha256=hashlib.sha256(worker.read_bytes()).hexdigest(),
                  peer_sha256=hashlib.sha256(server.read_bytes()).hexdigest())
    failures = Counter()
    args = ["go", "test", "-json", "-timeout=15m", f"-count={count}", "-run",
            "^TestTLSLab$/^trojan-httpupgrade$", "./internal/engine"]
    proc = subprocess.run(args, env=env, capture_output=True, check=False)
    done = False
    trial = None
    for line in proc.stdout.splitlines():
        event = json.loads(line)
        name, action = event.get("Test"), event["Action"]
        if not name:
            if action == "pass" and event.get("Package") == "tunvexa/internal/engine":
                done = True
            continue
        if name not in EXPECTED:
            sys.exit("Unexpected test in interoperability run")
        if action == "run" and name == SUITE:
            if trial is not None:
                sys.exit("Overlapping interoperability trials")
            trial = {}
        if trial is None:
            sys.exit("Missing trial start")
        if action == "output" and "reference server reported a short protocol header" in event["Output"]:
            failures["short_header"] += 1
        if action not in ("fail", "skip", "pass"):
            continue
        if name in trial:
            sys.exit("Duplicate test completion")
        trial[name] = action
        if action == "fail" and name.startswith(CASE + "/"):
            failures[name.split("/")[-1]] += 1
        if name == SUITE:
            if "fail" in trial.values():
                report["failed"] += 1
            elif set(trial) != EXPECTED or "skip" in trial.values():
                report["incomplete"] += 1
            else:
                report["passed"] += 1
            trial = None
    report.update(diagnostics=dict(failures), exit_code=proc.returncode)
    print(json.dumps(report, indent=2))
    if (proc.returncode or not done or trial is not None or report["passed"] != count
            or report["failed"] or report["incomplete"] or failures):
        sys.exit("Interoperability trials failed or incomplete")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("peer", choices=("stock", "lab"))
    parser.add_argument("count", type=int)
    args = parser.parse_args()
    if not 1 <= args.count <= 5000:
        parser.error("Trial count must be between 1 and 5000")
    run(args.peer, args.count)
