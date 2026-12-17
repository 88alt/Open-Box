#!/usr/bin/env python3
"""Create a deterministic .tar.gz for a replayed kernel source tree.

Output is reproducible across Windows/Linux: files are sorted by POSIX path,
mtimes/uid/gid are zero, modes are normalized by shebang/.sh (0755) vs 0644,
and gzip has mtime=0 and no stored filename.

CLI: pack-source.py <tree-dir> <top-name> <output.tar.gz>
Prints sha256 and size to stdout.
"""

import gzip
import hashlib
import io
import os
import sys
import tarfile
from pathlib import Path


def die(msg):
    print(f"[pack-source] 错误:{msg}", file=sys.stderr)
    raise SystemExit(1)


def main():
    if len(sys.argv) != 4:
        die("用法: pack-source.py <tree-dir> <top-name> <output.tar.gz>")
    tree = Path(sys.argv[1])
    top = sys.argv[2].strip("/")
    out = Path(sys.argv[3])
    if not tree.is_dir():
        die(f"源码树不存在: {tree}")
    if not top or "/" in top:
        die(f"顶层目录名不合法: {top!r}")

    entries = []
    dirs = {top}
    for p in tree.rglob("*"):
        rel = p.relative_to(tree).as_posix()
        if p.is_dir():
            dirs.add(f"{top}/{rel}")
        elif p.is_file():
            entries.append((rel, p))
            parent = rel.rsplit("/", 1)[0] if "/" in rel else ""
            while parent:
                dirs.add(f"{top}/{parent}")
                parent = parent.rsplit("/", 1)[0] if "/" in parent else ""
    entries.sort(key=lambda x: x[0])
    if not entries:
        die(f"源码树为空: {tree}")

    out.parent.mkdir(parents=True, exist_ok=True)
    digest = hashlib.sha256()
    raw = io.BytesIO()
    with gzip.GzipFile(filename="", mode="wb", compresslevel=9, fileobj=raw, mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w", format=tarfile.GNU_FORMAT) as tf:
            for name in sorted(dirs):
                ti = tarfile.TarInfo(name + "/")
                ti.type = tarfile.DIRTYPE
                ti.mode = 0o755
                ti.mtime = 0
                ti.uid = ti.gid = 0
                ti.uname = ti.gname = ""
                tf.addfile(ti)
            for rel, path in entries:
                data = path.read_bytes()
                executable = rel.endswith(".sh") or data.startswith(b"#!")
                ti = tarfile.TarInfo(f"{top}/{rel}")
                ti.type = tarfile.REGTYPE
                ti.mode = 0o755 if executable else 0o644
                ti.size = len(data)
                ti.mtime = 0
                ti.uid = ti.gid = 0
                ti.uname = ti.gname = ""
                tf.addfile(ti, io.BytesIO(data))
    payload = raw.getvalue()
    digest.update(payload)
    out.write_bytes(payload)
    print(f"{digest.hexdigest()} {len(payload)}")


if __name__ == "__main__":
    main()
