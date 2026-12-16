#!/usr/bin/env python3
"""Optional/manual performance assertions that need a real kernel or device.

The three assertions are:
  1. penetration decompile child-process count and latency budget
  2. idle 60s: number of new TCP connections to 127.0.0.1:9095 is near zero
  3. pure-TUN generated configuration contains route.default_mark

The first and third are executable from GitHub Actions/Linux using Go tests:
  go test ./internal/penetration -run TestPerfPenetrationDecompileBudget -count=1 -v
  go test ./internal/config -run TestBuildTunOutputMark -count=1 -v

The second needs a real kernel/device with a running Clash API on 9095. This script reads
/proc/net/tcp(6) over SSH before and after a 60-second idle interval and counts remote/local
endpoint port 9095 transitions into ESTABLISHED/SYN_SENT, excluding the script's own SSH.

Usage:
  python tools/perf/assert_perf.py --host 192.168.2.6 [--seconds 60] [--max-new 2]
  python tools/perf/assert_perf.py --fixture path/to/9095-listen-sample.json
  python tools/perf/assert_perf.py --help

The script is read-only on devices. It never changes router settings and never restarts panels.
"""

from __future__ import annotations

import argparse
import collections
import json
import pathlib
import subprocess
import sys
import time


def _proc_tcp(host: str | None, fixture: str | None) -> dict[str, int]:
    if fixture:
        doc = json.loads(pathlib.Path(fixture).read_text(encoding="utf-8"))
        rows = doc.get("rows", doc if isinstance(doc, list) else [])
    else:
        assert host is not None
        cmd = "cat /proc/net/tcp /proc/net/tcp6 2>/dev/null"
        out = subprocess.run(
            ["ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=5", "root@" + host, cmd],
            check=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            timeout=20,
        ).stdout
        rows = []
        for line in out.splitlines()[1:]:
            p = line.split()
            if len(p) < 10:
                continue
            rows.append({"local": p[1], "remote": p[2], "state": p[3]})
    counts: dict[str, int] = collections.Counter()
    for row in rows:
        local = str(row.get("local", row.get("l", "")))
        remote = str(row.get("remote", row.get("r", "")))
        state = str(row.get("state", row.get("st", ""))).upper()
        # /proc states are hex: 01 ESTABLISHED, 02 SYN_SENT, 03 SYN_RECV, 04 FIN_WAIT1...
        if state in {"01", "02", "03", "ESTABLISHED", "SYN_SENT", "SYN_RECV"}:
            for key in (local, remote):
                try:
                    port = int(key.rsplit(":", 1)[1], 16)
                except Exception:
                    continue
                if port == 9095:
                    counts[key] += 1
                    break
    return dict(counts)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--host", help="device SSH host (root@host)")
    ap.add_argument("--fixture", help="JSON rows for local/offline validation")
    ap.add_argument("--seconds", type=int, default=60)
    ap.add_argument("--max-new", type=int, default=2)
    args = ap.parse_args()
    if not args.host and not args.fixture:
        ap.error("one of --host or --fixture is required")

    before = _proc_tcp(args.host, args.fixture)
    if args.fixture:
        print(json.dumps({"fixture": args.fixture, "before": before}, ensure_ascii=False))
        # fixture mode: compare an optional after snapshot in the same JSON file
        doc = json.loads(pathlib.Path(args.fixture).read_text(encoding="utf-8"))
        if "after_rows" in doc:
            after_rows = doc["after_rows"]
            after = collections.Counter()
            for row in after_rows:
                for key in (row.get("local", ""), row.get("remote", "")):
                    try:
                        if int(key.rsplit(":", 1)[1], 16) == 9095:
                            after[key] += 1
                            break
                    except Exception:
                        pass
            new_count = sum(max(0, after[k] - before.get(k, 0)) for k in after)
            print(json.dumps({"new_9095_endpoints": new_count, "max_new": args.max_new}, ensure_ascii=False))
            if new_count > args.max_new:
                print(f"FAIL: 9095 new endpoints {new_count} > {args.max_new}", file=sys.stderr)
                return 1
            print("PASS fixture 9095 idle assertion")
            return 0
        print("NOTE fixture without after_rows; only printed before counts")
        return 0

    time.sleep(args.seconds)
    after = _proc_tcp(args.host, None)
    all_keys = set(before) | set(after)
    new_count = sum(max(0, after.get(k, 0) - before.get(k, 0)) for k in all_keys)
    result = {
        "host": args.host,
        "seconds": args.seconds,
        "before_9095_endpoints": before,
        "after_9095_endpoints": after,
        "new_9095_endpoints": new_count,
        "max_new": args.max_new,
    }
    print(json.dumps(result, ensure_ascii=False, indent=1))
    if new_count > args.max_new:
        print(
            f"FAIL: idle {args.seconds}s 内 9095 新建端点 {new_count} 超过上限 {args.max_new}",
            file=sys.stderr,
        )
        return 1
    print(f"PASS idle {args.seconds}s 9095 新建端点 {new_count} <= {args.max_new}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
