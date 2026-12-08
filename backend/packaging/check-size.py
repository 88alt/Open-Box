#!/usr/bin/env python3
"""发布前体积门禁(M6 第四节)。

按字节比较,不看 du 占盘:同一批文件在 ext4 / ubifs / squashfs 上占盘不同,CI 和本机会得出
不一样的数。口径说明见 size-baseline.json 的 _note。
"""

import hashlib
import json
import os
import sys
import tarfile

MIB = 1048576


def mib(n):
    return f"{n / MIB:.2f} MiB"


def main():
    if len(sys.argv) != 4:
        print("用法: check-size.py <amd64|arm64> <包.tar.gz> <size-baseline.json>", file=sys.stderr)
        return 2
    arch, pkg, base_path = sys.argv[1:4]
    with open(base_path, encoding="utf-8") as fh:
        base = json.load(fh)[arch]

    limit = base["limit"]
    current = base["current"]

    # 包内路径两种形态都认:有顶层目录(openbox-<版本>-linux-<架构>/bin/x)和没有(bin/x,
    # 上游 500 的包就是这样)。按 basename 认,同名取层级最浅的那个(openwrt/bin/ 下也有包装脚本)。
    wanted = {"sing-box", "mihomo", "openbox-panel", "openbox-core"}
    bins = {}  # name -> (size, 路径段数, 完整路径)
    info_files = {}
    geodata = 0
    total = 0
    with tarfile.open(pkg) as tar:
        for m in tar.getmembers():
            if not m.isfile():
                continue
            total += m.size
            parts = m.name.split("/")
            if len(parts) >= 2 and parts[-2] == "bin" and parts[-1] in wanted:
                prev = bins.get(parts[-1])
                if prev is None or len(parts) < prev[1]:
                    bins[parts[-1]] = (m.size, len(parts), m.name)
            if m.name.endswith(".srs"):
                geodata += m.size
            if m.name.endswith(".BUILD-INFO.json"):
                info_files[os.path.basename(m.name)[: -len(".BUILD-INFO.json")]] = m

    fails = []
    notes = []

    caps = {
        "sing-box": ("sing_box", "内核"),
        "mihomo": ("mihomo", "内核"),
        "openbox-panel": ("panel", "面板"),
    }
    for name, (key, _label) in caps.items():
        entry = bins.get(name)
        if entry is None:
            fails.append(f"包里没有 bin/{name}(打包漏了?)")
            continue
        size = entry[0]
        cap = limit[key]
        notes.append(f"  {name:<14}{size:>12}  {mib(size):>10}  上限 {mib(cap)}")
        if size > cap:
            fails.append(f"bin/{name} 是 {size} 字节({mib(size)}),超过上限 {cap} 字节({mib(cap)})")
        prev = current.get(key)
        if prev and size > prev * 1.05:
            fails.append(
                f"bin/{name} 比上一版({prev} 字节)增大 {(size / prev - 1) * 100:.1f}%,超过 5%,须写明原因"
            )

    # openbox-core 是自研,上游没有对应基准:只报数,不设上限(首次实编后另记基线)
    core = bins["openbox-core"][0] if "openbox-core" in bins else None
    if core is not None:
        notes.append(f"  {'openbox-core':<14}{core:>12}  {mib(core):>10}  自研,无上游基准")

    notes.append(f"  {'geodata(.srs)':<14}{geodata:>12}  {mib(geodata):>10}  上限 {mib(limit['geodata_content'])}")
    if geodata == 0:
        # 真机踩过:包能造出来但 geodata/ 是空的,装完国内直连等分流不生效
        fails.append("包里没有 .srs 规则库(INCLUDE_GEODATA=1 时必须随包)")
    elif geodata > limit["geodata_content"]:
        fails.append(
            f"规则库内容 {geodata} 字节({mib(geodata)})超过上限 {limit['geodata_content']} 字节"
        )
    prev_geo = current.get("geodata_content")
    if prev_geo and geodata > prev_geo * 1.05:
        fails.append("规则库内容比上一版增大超过 5%,须人工确认分类清单")

    notes.append(f"  {'total':<14}{total:>12}  {mib(total):>10}  上限 {mib(limit['total_bytes'])}")
    if total > limit["total_bytes"]:
        fails.append(f"解压后总计 {total} 字节({mib(total)})超过上限 {mib(limit['total_bytes'])}")

    tarball = os.path.getsize(pkg)
    notes.append(f"  {'tarball':<14}{tarball:>12}  {mib(tarball):>10}  上限 {mib(limit['tarball'])}")
    if tarball > limit["tarball"]:
        fails.append(f"压缩包 {tarball} 字节({mib(tarball)})超过上限 {mib(limit['tarball'])}")

    # BUILD-INFO 自洽:打包流程不得再动二进制,否则里面的 binary_sha256 就是假凭证
    with tarfile.open(pkg) as tar:
        for name in ("sing-box", "mihomo"):
            m = info_files.get(name)
            if m is None:
                fails.append(f"包里没有 bin/{name}.BUILD-INFO.json(构建信息缺失)")
                continue
            with tar.extractfile(m) as fh:
                meta = json.load(fh)
            got = hashlib.sha256()
            with tar.extractfile(bins[name][2]) as fh:
                for chunk in iter(lambda: fh.read(1 << 20), b""):
                    got.update(chunk)
            if meta.get("binary_sha256") != got.hexdigest():
                fails.append(f"bin/{name} 的 sha256 与 BUILD-INFO.json 不一致:打包之后二进制被改过")
            # 上游的 BUILD-INFO 没有 binary_size 字段,没有就不比,别把「没写」当成「不一致」
            if meta.get("binary_size") is not None and meta["binary_size"] != bins[name][0]:
                fails.append(f"bin/{name} 的大小与 BUILD-INFO.json 不一致")

    print(f"[check-size] {arch} 体积(字节 / MiB):")
    print("\n".join(notes))
    if fails:
        for f in fails:
            print(f"[check-size] 失败: {f}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
