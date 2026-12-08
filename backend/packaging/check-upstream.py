#!/usr/bin/env python3
"""上游比对(规范第二节第 2 条、第七节)。

三个上游各自独立判断:
  sing-box        最新**稳定发布标签**(SagerNet/sing-box 的 vX.Y.Z,排除 alpha/beta/rc)
  mihomo          默认分支最新提交(MetaCubeX/mihomo)
  meta-rules-dat  sing 分支最新提交(geo/ 下的规则库源码)

与 upstream-state.json 里上次**成功发布**记录的比对,把「哪几个变了」交给后面的任务。
只用 git ls-remote:不要 token,也不吃 GitHub API 的 60 次/小时匿名限额 —— 这个工作流每天
都会跑一次,用 API 会在月中就把限额烧光,然后每天红一次。

子命令:
  resolve  --out <file> [--repo-* ...]
           取三个上游的最新号码,写成 JSON(测试可以传别的仓库地址,免得联网)
  compare  --state <file> --observed <file> [--track-kernels 0|1] [--force 0|1]
           比对并按 GitHub Actions 的 GITHUB_OUTPUT 格式打印(key=value),人读的信息走 stderr
"""

import argparse
import json
import re
import subprocess
import sys

RETRIES = 3

# 稳定发布标签才认:v1.14.4 认,v1.11.0-beta.1 / v1.12.0-rc.2 不认(补丁基于稳定版,
# 跟到预发布上等于把一个没发版的内核塞进正式包)。
STABLE_TAG = re.compile(r"^refs/tags/v(\d+)\.(\d+)\.(\d+)$")


def ls_remote(url, *patterns, allow_pseudo=False):
    """git ls-remote → {refname: sha}。--refs 会连 HEAD 一起过滤掉,取分支头时不能带。"""
    cmd = ["git", "ls-remote"]
    if not allow_pseudo:
        cmd.append("--refs")
    cmd += [url, *patterns]
    last = ""
    for _ in range(RETRIES):
        res = subprocess.run(cmd, capture_output=True, text=True)
        if res.returncode == 0:
            rows = {}
            for line in res.stdout.splitlines():
                sha, _, name = line.partition("\t")
                if name:
                    rows[name] = sha
            return rows
        last = (res.stderr or res.stdout).strip()
    raise RuntimeError(f"git ls-remote {url} 失败:{last}")


def resolve(args):
    sb_tags = ls_remote(args.repo_singbox, "refs/tags/v*")
    stable = []
    for name, sha in sb_tags.items():
        m = STABLE_TAG.match(name)
        if m:
            # ref 存 "v1.14.8" 这种人读的样子,不存 refs/tags/... —— 它要进 BUILD-INFO 和发布说明
            stable.append((tuple(int(x) for x in m.groups()), "v" + ".".join(m.groups()), sha))
    if not stable:
        raise RuntimeError(f"{args.repo_singbox} 里没有稳定的 vX.Y.Z 标签")
    stable.sort()
    _, sb_ref, sb_sha = stable[-1]

    mh = ls_remote(args.repo_mihomo, "HEAD", allow_pseudo=True)
    mh_sha = mh.get("HEAD")
    if not mh_sha:
        raise RuntimeError(f"{args.repo_mihomo} 没取到 HEAD")

    geo = ls_remote(args.repo_geodata, f"refs/heads/{args.geodata_branch}")
    geo_sha = geo.get(f"refs/heads/{args.geodata_branch}")
    if not geo_sha:
        raise RuntimeError(f"{args.repo_geodata} 没有 {args.geodata_branch} 分支")

    observed = {
        "sing_box": {"ref": sb_ref, "commit": sb_sha},
        "mihomo": {"ref": "HEAD", "commit": mh_sha},
        "geodata": {"ref": f"{args.geodata_branch}@{geo_sha[:12]}", "commit": geo_sha},
    }
    with open(args.out, "w", encoding="utf-8") as fh:
        json.dump(observed, fh, ensure_ascii=False, indent=2)
        fh.write("\n")
    print(
        f"上游最新:sing-box {sb_ref}({sb_sha[:12]}) / mihomo {mh_sha[:12]} / "
        f"rules {geo_sha[:12]}",
        file=sys.stderr,
    )


def compare(args):
    with open(args.state, encoding="utf-8") as fh:
        state = json.load(fh)
    with open(args.observed, encoding="utf-8") as fh:
        observed = json.load(fh)

    tracked = args.track_kernels == "1"
    force = args.force == "1"

    lines = []

    def note(text):
        lines.append(text)

    # ---- 内核层(两个内核一起判断:它们同属「内核」这一层,谁变了都只重编内核) ----
    # 没有历史提交号(state.commit 是 null)说明这一层还没跟上上游:开了跟踪就当「变了」,
    # 先编一次把提交号记下来;没开跟踪则一律不动 —— 钉住的是源码包,跟上游没关系。
    kernel_reasons = []
    drift_reasons = []
    for key, label in (("sing_box", "sing-box"), ("mihomo", "Mihomo")):
        st = state.get(key) or {}
        obs = observed.get(key) or {}
        prev = st.get("commit")
        cur = obs.get("commit")
        if prev is None:
            if tracked:
                kernel_reasons.append(f"{label} 首次跟随上游")
        elif cur and prev != cur:
            if tracked:
                kernel_reasons.append(f"{label} {prev[:12]}→{cur[:12]}")
            else:
                drift_reasons.append(f"{label} 上游已到 {cur[:12]},本仓库仍钉源码包")
    # sing-box 另外比标签:提交号没记录时,标签变了也是「上游动了」
    st_sb = (state.get("sing_box") or {}).get("ref")
    obs_sb = (observed.get("sing_box") or {}).get("ref")
    if not tracked and st_sb and obs_sb and st_sb != obs_sb:
        drift_reasons.append(f"sing-box 上游稳定版已到 {obs_sb},本仓库仍用 {st_sb} 的补丁源码包")

    kernel_changed = force or bool(kernel_reasons)
    kernel_drift = bool(drift_reasons)

    # ---- 规则库层 ----
    st_geo = (state.get("geodata") or {}).get("commit")
    obs_geo = (observed.get("geodata") or {}).get("commit") or ""
    rules_changed = force or st_geo != obs_geo

    kernel_line = "内核:" + ("重编(" + ",".join(kernel_reasons) + ")" if kernel_reasons else
                             ("跟随上游" if tracked else "钉住源码包"))
    rules_line = "规则库:" + (f"更新到 {obs_geo[:12]}" if rules_changed else "未变,复用")

    print(f"  {kernel_line}", file=sys.stderr)
    for r in drift_reasons:
        print(f"  注意:{r}", file=sys.stderr)
    print(f"  {rules_line}", file=sys.stderr)

    summary = [kernel_line]
    if kernel_drift:
        summary.append("上游有新版但内核未跟随(补丁集就绪后再开 KERNEL_TRACK_UPSTREAM)")
    summary.append(rules_line)

    print(f"kernel_changed={'true' if kernel_changed else 'false'}")
    print(f"kernel_drift={'true' if kernel_drift else 'false'}")
    print(f"rules_changed={'true' if rules_changed else 'false'}")
    print(f"geodata_ref={obs_geo}")
    print(f"singbox_ref={(observed.get('sing_box') or {}).get('ref', '')}")
    print(f"singbox_commit={(observed.get('sing_box') or {}).get('commit', '')}")
    print(f"mihomo_commit={(observed.get('mihomo') or {}).get('commit', '')}")
    # 一行摘要进工作流摘要;GITHUB_OUTPUT 不接受换行
    print("summary=" + ";".join(summary))


def main():
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)

    r = sub.add_parser("resolve")
    r.add_argument("--out", required=True)
    r.add_argument("--repo-singbox", default="https://github.com/SagerNet/sing-box")
    r.add_argument("--repo-mihomo", default="https://github.com/MetaCubeX/mihomo")
    r.add_argument("--repo-geodata", default="https://github.com/MetaCubeX/meta-rules-dat")
    r.add_argument("--geodata-branch", default="sing")

    c = sub.add_parser("compare")
    c.add_argument("--state", required=True)
    c.add_argument("--observed", required=True)
    c.add_argument("--track-kernels", default="0")
    c.add_argument("--force", default="0")

    args = ap.parse_args()
    try:
        resolve(args) if args.cmd == "resolve" else compare(args)
    except Exception as exc:  # 网络/仓库改名/标签消失:如实报错,别让发布带着猜测往下走
        print(f"[check-upstream] 错误:{exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
