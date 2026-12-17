#!/usr/bin/env python3
"""Compare two extracted source trees by relative path and content.

Shared by all kernel replay checks (sing-box and mihomo). It is intentionally
insensitive to file timestamps and permission bits, ignores generated build
artifacts and .orig leftovers, and normalizes text line endings to LF before
hashing. Rules live in compare-rules.txt next to this file; callers can add
more --exclude patterns (for example deps/** in the mihomo main-module step).

Exit code: 0 when identical after exclusions, 1 when differences exist, 2 on
usage / IO errors.
"""

import argparse
import fnmatch
import hashlib
import os
import sys
from pathlib import Path


def load_rules(path):
    patterns = []
    if not path:
        return patterns
    p = Path(path)
    if not p.exists():
        raise SystemExit(f"rules file not found: {p}")
    for raw in p.read_text(encoding="utf-8").splitlines():
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        patterns.append(line)
    return patterns


def is_excluded(rel, patterns):
    parts = rel.split("/")
    base = parts[-1]
    for pat in patterns:
        if pat.endswith("/**"):
            prefix = pat[:-3]
            if prefix.startswith("**/"):
                if prefix[3:] in parts:
                    return True
            elif rel == prefix or rel.startswith(prefix + "/"):
                return True
            continue
        if pat.startswith("**/"):
            tail = pat[3:]
            if fnmatch.fnmatch(rel, tail) or fnmatch.fnmatch(base, tail):
                return True
            continue
        if "/" not in pat:
            if fnmatch.fnmatch(base, pat) or fnmatch.fnmatch(rel, pat):
                return True
            continue
        if fnmatch.fnmatch(rel, pat):
            return True
    return False


def collect(root, patterns):
    root = Path(root)
    if not root.is_dir():
        raise SystemExit(f"tree directory not found: {root}")
    files = {}
    for dirpath, dirnames, filenames in os.walk(root, followlinks=False):
        dirnames.sort()
        filenames.sort()
        for name in filenames:
            p = Path(dirpath) / name
            rel = p.relative_to(root).as_posix()
            if is_excluded(rel, patterns):
                continue
            if p.is_symlink():
                files[rel] = ("symlink", os.readlink(p))
            else:
                files[rel] = ("file", p)
    return files


def digest(path, normalize_eol=True):
    data = path.read_bytes()
    if normalize_eol and b"\x00" not in data:
        data = data.replace(b"\r\n", b"\n")
    return hashlib.sha256(data).hexdigest()


def kind_digest(entry, normalize_eol):
    kind, value = entry
    if kind == "symlink":
        return "symlink:" + value
    return digest(value, normalize_eol)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--expected", required=True)
    ap.add_argument("--actual", required=True)
    ap.add_argument("--rules", default=str(Path(__file__).with_name("compare-rules.txt")))
    ap.add_argument("--exclude", action="append", default=[])
    ap.add_argument("--no-normalize-eol", action="store_true")
    ap.add_argument("--max-report", type=int, default=50)
    args = ap.parse_args()

    patterns = load_rules(args.rules) + list(args.exclude)
    normalize_eol = not args.no_normalize_eol
    expected = collect(args.expected, patterns)
    actual = collect(args.actual, patterns)

    expected_names = set(expected)
    actual_names = set(actual)
    missing = sorted(expected_names - actual_names)  # in expected tree, absent in actual
    extra = sorted(actual_names - expected_names)    # in actual tree, absent in expected
    changed = []
    for name in sorted(expected_names & actual_names):
        if kind_digest(expected[name], normalize_eol) != kind_digest(actual[name], normalize_eol):
            changed.append(name)

    print(f"expected files: {len(expected)}")
    print(f"actual files:   {len(actual)}")
    print(f"exclude rules:  {len(patterns)}")
    print(f"identical:      {len(expected_names & actual_names) - len(changed)}")
    print(f"missing (in expected, not actual): {len(missing)}")
    print(f"extra (in actual, not expected):   {len(extra)}")
    print(f"changed:                           {len(changed)}")

    for label, rows in (("MISSING", missing), ("EXTRA", extra), ("CHANGED", changed)):
        for name in rows[: args.max_report]:
            print(f"{label}: {name}")
        if len(rows) > args.max_report:
            print(f"{label}: ... {len(rows) - args.max_report} more")

    if missing or extra or changed:
        return 1
    print("trees match after exclusion rules")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, SystemExit) as exc:
        if isinstance(exc, SystemExit):
            raise
        print(f"compare-trees: {exc}", file=sys.stderr)
        sys.exit(2)
