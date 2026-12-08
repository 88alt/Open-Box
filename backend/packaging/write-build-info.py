#!/usr/bin/env python3
"""写包根 BUILD-INFO.json(规范第三章最后一条、第七节第 2 条)。

这个包由哪些层拼的:两个内核的上游提交号(内核还钉在补丁源码包上时记源码 sha256)、
补丁集 sha256、构建标签、Go 版本、架构,加上这次实际用的规则库提交号。

每份内核旁边已经有 <名字>.BUILD-INFO.json,记「这个二进制怎么来的」;这份记整包。
两者都不参与内核的完整性校验链(check-size.py 只校验 bin/ 里那份和二进制本身),
所以打包之后再写也不会把假凭证写进去。

版本号字符串不变、内容随上游变(规范第二节第 3 条),定位问题靠这里记的提交号。
"""

import argparse
import json
import os
import sys


def read_json(path):
    try:
        with open(path, encoding="utf-8") as fh:
            return json.load(fh)
    except FileNotFoundError:
        return None


def read_counts(path):
    """build-geodata.sh 写的两行「geosite N / geoip M」。"""
    if not path or not os.path.isfile(path):
        return None
    out = {}
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            parts = line.split()
            if len(parts) == 2 and parts[1].isdigit():
                out[parts[0]] = int(parts[1])
    return out or None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--stage", required=True)
    ap.add_argument("--version", required=True)
    ap.add_argument("--arch", required=True)
    ap.add_argument("--built-at", required=True)
    ap.add_argument("--upstream", default="")
    ap.add_argument("--geodata-ref", default="")
    ap.add_argument("--geodata-counts", default="")
    ap.add_argument("--geodata-repo", default="MetaCubeX/meta-rules-dat")
    ap.add_argument("--track-singbox", default="0")
    ap.add_argument("--track-mihomo", default="0")
    args = ap.parse_args()

    kernels = {}
    for name in ("sing-box", "mihomo"):
        kernels[name] = read_json(os.path.join(args.stage, "bin", f"{name}.BUILD-INFO.json"))

    counts = read_counts(args.geodata_counts)
    geodata = None
    if args.geodata_ref:
        geodata = {
            "repo": args.geodata_repo,
            "ref": args.geodata_ref,
            "branch": "sing",
        }
        if counts:
            geodata.update(counts)

    doc = {
        "schema": 1,
        "package_version": args.version,
        "target": f"linux-{args.arch}",
        "arch": args.arch,
        "built_at": args.built_at,
        # 与上游 v0.1.<N> 对齐的那个 N,和 manifest 里的 upstream 一致
        "upstream_alignment": f"v0.1.{args.upstream}" if args.upstream else "",
        # 内核是否跟随上游最新提交(0 = 钉在补丁源码包上,内容靠 kernels[].source_sha256 区分)
        "kernel_tracking": {
            "sing-box": args.track_singbox == "1",
            "mihomo": args.track_mihomo == "1",
        },
        "kernels": kernels,
        "geodata": geodata,
    }

    path = os.path.join(args.stage, "BUILD-INFO.json")
    with open(path, "w", encoding="utf-8") as fh:
        json.dump(doc, fh, ensure_ascii=False, indent=2)
        fh.write("\n")

    missing = [k for k, v in kernels.items() if v is None]
    if missing:
        print(f"[build-info] 警告:{','.join(missing)} 没有 BUILD-INFO(用 --skip-kernels 本地冒烟?)",
              file=sys.stderr)
    print(f"[build-info] {path}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    sys.exit(main())
