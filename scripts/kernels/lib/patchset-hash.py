#!/usr/bin/env python3
"""Deterministic patch-set hash for kernel sources.

Algorithm (must stay identical on Windows and Linux):
- Select build inputs by fixed relative paths:
  * sing-box: every regular file under scripts/kernels/sing-box except
    README.md and verify-replay.sh;
  * mihomo: every regular file under scripts/kernels/mihomo/{overlay,patches,deps}.
- Paths are POSIX relative to the repository root and sorted lexicographically.
- Text files (no NUL byte) have CRLF/CR normalized to LF before hashing.
- For every file feed: path + NUL + 8-byte big-endian content length + content.
- File timestamps and permission bits are intentionally excluded.

CLI:
  patchset-hash.py sing-box|mihomo             print 64-char sha256
  patchset-hash.py --check-lock [LOCK_PATH]    verify both values in lock
"""

import argparse
import hashlib
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
DEFAULT_LOCK = ROOT / "scripts/kernels/kernels.lock.json"
SPECS = {
    "sing-box": (
        ["scripts/kernels/sing-box"],
        {"scripts/kernels/sing-box/README.md", "scripts/kernels/sing-box/verify-replay.sh"},
    ),
    "mihomo": (
        [
            "scripts/kernels/mihomo/overlay",
            "scripts/kernels/mihomo/patches",
            "scripts/kernels/mihomo/deps",
        ],
        set(),
    ),
}


def selected_files(kernel):
    roots, excluded = SPECS[kernel]
    files = []
    for root in roots:
        base = ROOT / root
        if not base.is_dir():
            raise SystemExit(f"patchset directory missing: {root}")
        for p in base.rglob("*"):
            if not p.is_file():
                continue
            rel = p.relative_to(ROOT).as_posix()
            if rel in excluded:
                continue
            files.append((rel, p))
    files.sort(key=lambda item: item[0])
    if not files:
        raise SystemExit(f"no patchset files found for {kernel}")
    return files


def patchset_hash(kernel):
    h = hashlib.sha256()
    for rel, path in selected_files(kernel):
        data = path.read_bytes()
        if b"\x00" not in data:
            data = data.replace(b"\r\n", b"\n").replace(b"\r", b"\n")
        h.update(rel.encode("utf-8"))
        h.update(b"\x00")
        h.update(len(data).to_bytes(8, "big"))
        h.update(data)
    return h.hexdigest()


def check_lock(lock_path):
    doc = json.loads(Path(lock_path).read_text(encoding="utf-8"))
    ok = True
    for kernel in SPECS:
        actual = patchset_hash(kernel)
        expected = (((doc.get("kernels") or {}).get(kernel) or {}).get("patchset_sha256") or "")
        status = "ok" if actual == expected else "MISMATCH"
        print(f"{kernel}: actual={actual} lock={expected or '<missing>'} [{status}]")
        if actual != expected:
            ok = False
    return 0 if ok else 1


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("kernel", nargs="?", choices=sorted(SPECS))
    ap.add_argument("--check-lock", nargs="?", const=str(DEFAULT_LOCK), default=None)
    args = ap.parse_args()
    if args.check_lock is not None:
        return check_lock(args.check_lock)
    if not args.kernel:
        ap.error("kernel is required unless --check-lock is used")
    print(patchset_hash(args.kernel))
    return 0


if __name__ == "__main__":
    sys.exit(main())
