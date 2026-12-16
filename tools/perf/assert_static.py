#!/usr/bin/env python3
"""Static CI assertions for the performance-audit delivery mechanism.

This script performs no network or device access. It checks that the repository keeps
the precompression pipeline, the side-by-side delivery template and the release checklist.
"""

from __future__ import annotations

import json
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
errors: list[str] = []


def require(path: str, marker: str | None = None) -> None:
    p = ROOT / path
    if not p.exists():
        errors.append(f"missing: {path}")
        return
    if marker is not None and marker not in p.read_text(encoding="utf-8"):
        errors.append(f"{path} does not contain required marker: {marker}")


require("panel/scripts/precompress-dist.mjs", ".gz")
require("backend/internal/server/static.go", "Accept-Encoding")
require("tools/perf/alignment-template.tsv", "对账状态")
require("tools/perf/release-side-by-side.md", ".5")
require("tools/perf/window_guard.py", "snapshot")

pkg_path = ROOT / "panel/package.json"
if pkg_path.exists():
    try:
        pkg = json.loads(pkg_path.read_text(encoding="utf-8"))
        build = pkg.get("scripts", {}).get("build", "")
        if "precompress-dist.mjs" not in build:
            errors.append("panel/package.json build must run scripts/precompress-dist.mjs")
    except json.JSONDecodeError as exc:
        errors.append(f"panel/package.json invalid JSON: {exc}")
else:
    errors.append("missing: panel/package.json")

dist = ROOT / "panel/dist"
if dist.exists():
    for path in dist.rglob("*"):
        if path.suffix not in {".js", ".css"} or path.stat().st_size < 1024:
            continue
        if not path.with_name(path.name + ".gz").exists():
            errors.append(f"missing gzip sibling: {path.relative_to(ROOT)}")

if errors:
    print("performance assertions failed:")
    for item in errors:
        print(f"- {item}")
    sys.exit(1)

print("performance assertions passed")
