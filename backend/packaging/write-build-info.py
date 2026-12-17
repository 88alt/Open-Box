#!/usr/bin/env python3
"""写包根 BUILD-INFO.json(规范第三章最后一条、第七节第 2 条)。

这个包由哪些层拼的:两个内核分别从哪个 release、哪个源码包编的(sing-box / mihomo
各自的 <名字>.BUILD-INFO.json 里有 sha256 和指纹),加上这次实际用的规则库提交号。
内核源码从本仓库固定 Release 下载官方上游源码,再在构建时重放 Open-Box 补丁集;
每份内核 BUILD-INFO 记录官方源 sha256、upstream_ref、patchset_sha256 与对应官方仓库。

每份内核旁边已经有 <名字>.BUILD-INFO.json,记「这个二进制怎么来的」;这份记整包。
两者都不参与内核的完整性校验链(check-size.py 只校验 bin/ 里那份和二进制本身),
所以打包之后再写也不会把假凭证写进去。

版本号字符串不变、内容随上游变(规范第二节第 3 条),定位问题靠这里记的 release + 源码包。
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
    ap.add_argument("--kernel-repo", default="timeflysoon/Open-Box")
    ap.add_argument("--kernel-upstream-repo", default="SagerNet/sing-box / MetaCubeX/mihomo")
    ap.add_argument("--kernel-release", default="")
    args = ap.parse_args()

    kernels = {}
    refs = {}
    patchsets = {}
    for name in ("sing-box", "mihomo"):
        info = read_json(os.path.join(args.stage, "bin", f"{name}.BUILD-INFO.json"))
        kernels[name] = info
        if info:
            if info.get("upstream_ref"):
                refs[name] = info["upstream_ref"]
            if info.get("patchset_sha256"):
                patchsets[name] = info["patchset_sha256"]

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
        "schema": 2,
        "package_version": args.version,
        "target": f"linux-{args.arch}",
        "arch": args.arch,
        "built_at": args.built_at,
        # 与上游 v0.1.<N> 对齐的那个 N,和 manifest 里的 upstream 一致
        "upstream_alignment": f"v0.1.{args.upstream}" if args.upstream else "",
        # 内核层的唯一来源:官方上游源码(自有固定 Release 镜像)+ Open-Box 补丁集重放。
        # 每个内核实际用了哪个官方资产/sha256、哪个 upstream_ref 与 patchset_sha256,
        # 在 kernels[<名字>] 的 BUILD-INFO 里;这里再汇总一份到 kernel_source。
        # repo 是实际下载处(本仓库固定 Release),upstream_repo 是官方上游仓库。
        "kernel_source": {
            "repo": args.kernel_repo,
            "upstream_repo": args.kernel_upstream_repo,
            "release": args.kernel_release,
            "form": "official-source+patchset-replay",
            "upstream_refs": refs,
            "patchset_sha256": patchsets,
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
