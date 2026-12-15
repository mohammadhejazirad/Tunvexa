"""Run and validate two separate Linux 24-hour workloads in private directories."""
import argparse
from datetime import datetime
import hashlib
import json
import os
from pathlib import Path
import re
import signal
import stat
import subprocess
import sys
import time

TARGETS = ("soak", "network-soak")
BINARIES = ("tunvexa", "tunvexa-core", "lab-server")
SAMPLE = re.compile(r"elapsed=(\d+\.\d) process=(0|1|daemon|worker) rss=(\d+) fds=(\d+)(?: cpu=(\d+\.\d+)%)?")
OUTAGE = re.compile(r"PASS managed VLESS, SSH reconnection, carrier loss for (\d+\.\d+)s, "
                    r"child refusal and automatic dual HTTPS recovery in (\d+\.\d+)s")
DURATION = 86400


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def digest(path):
    require(path.is_file() and not path.is_symlink(), "missing or aliased build output")
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def build_id(directory):
    return {name: digest(directory / name) for name in BINARIES}


def uptime_samples(lines, network, complete):
    first, second = ("daemon", "worker") if network else ("0", "1")
    series = {role: [] for role in (first, second)}
    pending = False
    outages = []
    for line in lines:
        if line.startswith("PASS managed VLESS,"):
            match = OUTAGE.fullmatch(line)
            require(network and match and not pending, "invalid outage observation")
            require(series[first], "outage without baseline")
            previous = series[first][-1][0]
            require(abs(previous - 3600 * len(outages)) <= 120, "outage outside scheduled window")
            outages.append([float(val) for val in match.groups()])
            continue
        if not line.startswith("elapsed="):
            continue
        m = SAMPLE.fullmatch(line)
        require(m and m[2] == (second if pending else first) and (m[5] is None) == network,
                "malformed or unpaired process sample")
        elapsed, role, rss, fds = float(m[1]), m[2], int(m[3]), int(m[4])
        require(rss > 0 and fds > 0, "missing process metrics")
        if pending:
            require(0 <= elapsed - series[first][-1][0] <= 2, "mismatched pair timestamps")
        if series[role]:
            gap = elapsed - series[role][-1][0]
            require(0 <= gap <= (120 if network else 360), "interrupted sampling")
        else:
            require(elapsed <= (1 if network else 360), "missing initial samples")
        series[role].append((elapsed, rss, fds))
        pending = not pending
    if complete:
        require(not pending and all(s and s[-1][0] >= DURATION for s in series.values()),
                "24-hour paired samples incomplete")
        if network:
            require(len(outages) == 24 and lines.count(
                "PASS 86400 seconds of managed VLESS with 24 carrier outages") == 1,
                "missing hourly outages or final teardown")
        else:
            required = ("PASS measured 86400 seconds with 48 scheduled restarts",
                        "PASS managed proxy and both HTTPS paths survived dashboard SIGKILL",
                        "PASS active daemon SIGKILL, worker exit, port release, idle restart and explicit reconnection",
                        "PASS idle daemon, owner IPC, managed connect, manual restart, worker SIGKILL recovery and disconnect")
            require(all(lines.count(marker) == 1 for marker in required), "incomplete restart or teardown checks")
    summary = {}
    for role, rows in series.items():
        if rows:
            summary[role] = dict(samples=len(rows), elapsed=rows[-1][0], rss_initial=rows[0][1],
                                 rss_last=rows[-1][1], rss_max=max(r[1] for r in rows),
                                 fds_initial=rows[0][2], fds_last=rows[-1][2], fds_max=max(r[2] for r in rows))
    if network:
        summary["carrier_outages"] = len(outages)
        if outages:
            summary["max_recovery_seconds"] = max(x[1] for x in outages)
    return summary


def read_trial(root, target, expected):
    log = root / "evidence" / (target + ".log")
    done = log.with_suffix(".exit")
    if done.exists():
        require(done.read_bytes() == b"0\n", "workload exited unsuccessfully")
    else:
        done = None
    require(log.stat().st_size <= 4 << 20, "unexpected log size")
    data = log.read_bytes()
    if not done:
        data = data[:data.rfind(b"\n")+1]
    lines = data.decode("utf-8").splitlines()
    require(lines, "empty log")
    start = datetime.fromisoformat(lines[0])
    require(start.tzinfo is not None, "timezone absent")
    if done:
        end = datetime.fromisoformat(lines[-1])
        require(end.tzinfo is not None and (end-start).total_seconds() >= DURATION,
                "insufficient elapsed wall time")
    records = uptime_samples(lines, target == "network-soak", bool(done))
    if records or done:
        require(build_id(root / target) == expected, "workload build differs from reference")
    return dict(complete=bool(done), log_sha256=hashlib.sha256(data).hexdigest(),
                started=lines[0], observations=records)


def verify(root, reference):
    expected = build_id(reference)
    report = {name: read_trial(root, name, expected) for name in TARGETS}
    complete = all(result["complete"] for result in report.values())
    return dict(status="complete" if complete else "incomplete", binaries=expected, trials=report)


def launch(root):
    require(os.geteuid() != 0 and __debug__ and not os.environ.get("PYTHONOPTIMIZE"),
            "use a regular account with assertions enabled")
    require(not root.exists(), "use a new directory for each pair")
    require(re.fullmatch(r"/[A-Za-z0-9_./-]+", str(root)), "use a simple absolute build path without shell metacharacters")
    root.mkdir(mode=0o700, parents=True)
    evidence = root / "evidence"
    evidence.mkdir(mode=0o700)
    processes = {}
    try:
        for label in TARGETS:
            path = evidence / (label + ".log")
            with path.open("xb") as stream:
                stream.write((datetime.now().astimezone().isoformat() + "\n").encode())
                stream.flush()
                proc = subprocess.Popen(["make", label, "OUT=" + str(root / label)],
                                        stdout=stream, stderr=subprocess.STDOUT, stdin=subprocess.DEVNULL,
                                        start_new_session=True)
            processes[label] = proc
        while processes:
            for label, process in list(processes.items()):
                code = process.poll()
                if code is None:
                    continue
                path = evidence / (label + ".log")
                with path.open("ab") as stream:
                    stream.write((datetime.now().astimezone().isoformat() + "\n").encode())
                path.with_suffix(".exit").write_text(f"{code}\n")
                del processes[label]
            if processes:
                time.sleep(5)
    finally:
        for process in processes.values():
            if process.poll() is None:
                os.killpg(process.pid, signal.SIGTERM)
                process.wait(timeout=30)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--reference", type=Path, required=True)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--run", action="store_true")
    mode.add_argument("--wait", action="store_true")
    args = parser.parse_args()
    root = args.directory.absolute()
    os.umask(0o077)
    if args.run:
        build_id(args.reference)
        launch(root)
    st = root.lstat()
    require(stat.S_ISDIR(st.st_mode) and st.st_uid == os.geteuid() and not st.st_mode & 0o077,
            "expected private directory")
    result = verify(root, args.reference)
    while args.wait and result["status"] != "complete":
        for target, trial in result["trials"].items():
            if not trial["complete"]:
                modified = (root / "evidence" / (target + ".log")).stat().st_mtime
                require(time.time() - modified < 900, "stale workload log")
        time.sleep(60)
        result = verify(root, args.reference)
    print(json.dumps(result, indent=2))
    return 0 if result["status"] == "complete" else 3


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, ValueError) as err:
        print(f"Stability evidence rejected. {err}", file=sys.stderr)
        sys.exit(1)
