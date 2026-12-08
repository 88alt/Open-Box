#!/usr/bin/env python3
"""上游比对(规范第二节第 2 条、第七节)。

三个上游各自独立判断:
  sing-box        最新**稳定发布标签**(SagerNet/sing-box 的 vX.Y.Z,排除 alpha/beta/rc)
  mihomo          Alpha 分支最新提交(MetaCubeX/mihomo 的默认分支 main 放的是另一个
                  项目,Go 版在 Alpha,不能按 HEAD 取)
  meta-rules-dat  sing 分支最新提交(geo/ 下的规则库源码)

与 upstream-state.json 里上次**成功发布**记录的比对,把「哪几个变了」交给后面的任务。
只用 git ls-remote:不要 token,也不吃 GitHub API 的 60 次/小时匿名限额 —— 这个工作流每天
都会跑一次,用 API 会在月中就把限额烧光,然后每天红一次。

子命令:
  resolve  --out <file> [--repo-* ...]
           取三个上游的最新号码,写成 JSON(测试可以传别的仓库地址,免得联网)
  compare  --state <file> --observed <file> [--track-singbox 0|1] [--track-mihomo 0|1] [--force 0|1]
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

    mh_ref = f"refs/heads/{args.mihomo_branch}"
    mh = ls_remote(args.repo_mihomo, mh_ref)
    mh_sha = mh.get(mh_ref)
    if not mh_sha:
        raise RuntimeError(f"{args.repo_mihomo} 没有 {args.mihomo_branch} 分支")

    geo = ls_remote(args.repo_geodata, f"refs/heads/{args.geodata_branch}")
    geo_sha = geo.get(f"refs/heads/{args.geodata_branch}")
    if not geo_sha:
        raise RuntimeError(f"{args.repo_geodata} 没有 {args.geodata_branch} 分支")

    observed = {
        "sing_box": {"ref": sb_ref, "commit": sb_sha},
        "mihomo": {"ref": f"{args.mihomo_branch}@{mh_sha[:12]}", "commit": mh_sha},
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

    # 两个内核各自一个开关(2026-12-08 拆分):sing-box 的补丁集先就绪,不该等 mihomo。
    track = {
        "sing_box": args.track_singbox == "1",
        "mihomo": args.track_mihomo == "1",
    }
    force = args.force == "1"

    changed = {}
    reasons = {}
    drift = {}
    drift_reasons = []

    # 没有历史提交号(state.commit 是 null)说明这一层还没跟上上游:开了跟踪就当「变了」,
    # 先编一次把提交号记下来;没开跟踪则一律不动 —— 钉住的是补丁基准,跟上游最新无关。
    for key, label in (("sing_box", "sing-box"), ("mihomo", "Mihomo")):
        st = state.get(key) or {}
        obs = observed.get(key) or {}
        prev, cur = st.get("commit"), obs.get("commit")
        changed[key] = False
        reasons[key] = []
        drift[key] = False
        if track[key]:
            if prev is None:
                changed[key] = True
                reasons[key].append(f"{label} 首次跟随上游")
            elif cur and prev != cur:
                changed[key] = True
                reasons[key].append(f"{label} {prev[:12]}→{cur[:12]}")
        elif prev and cur and prev != cur:
            drift[key] = True
            drift_reasons.append(f"{label} 上游已到 {cur[:12]},本仓库仍钉在 {st.get('ref') or prev[:12]}")
        changed[key] = force or changed[key]

    # sing-box 另外比标签:钉住时 state.ref 是我们钉的那个标签,上游发了新版就是 drift
    st_sb = (state.get("sing_box") or {}).get("ref")
    obs_sb = (observed.get("sing_box") or {}).get("ref")
    if not track["sing_box"] and st_sb and obs_sb and st_sb != obs_sb:
        drift["sing_box"] = True
        msg = f"sing-box 上游稳定版已到 {obs_sb},本仓库仍用 {st_sb} 的补丁基准"
        if msg not in drift_reasons:
            drift_reasons.append(msg)
    # mihomo 跟的是默认分支,钉住时 state.ref 记的是基准标签;上游每天都在动,只记不报红
    if not track["mihomo"]:
        obs_mh = (observed.get("mihomo") or {}).get("commit") or ""
        st_mh = (state.get("mihomo") or {}).get("commit")
        if obs_mh and st_mh is None:
            drift_reasons.append(
                f"Mihomo 上游默认分支在 {obs_mh[:12]},本仓库补丁基于 "
                f"{(state.get('mihomo') or {}).get('ref') or '标签'}"
            )

    # ---- 规则库层 ----
    st_geo = (state.get("geodata") or {}).get("commit")
    obs_geo = (observed.get("geodata") or {}).get("commit") or ""
    rules_changed = force or st_geo != obs_geo

    def kernel_line(key, label):
        if not track[key]:
            return f"{label}:钉住补丁基准"
        if reasons[key]:
            return f"{label}:重编({','.join(reasons[key])})"
        return f"{label}:未变,复用"

    sb_line = kernel_line("sing_box", "sing-box")
    mh_line = kernel_line("mihomo", "Mihomo")
    rules_line = "规则库:" + (f"更新到 {obs_geo[:12]}" if rules_changed else "未变,复用")

    print(f"  {sb_line}", file=sys.stderr)
    print(f"  {mh_line}", file=sys.stderr)
    for r in drift_reasons:
        print(f"  注意:{r}", file=sys.stderr)
    print(f"  {rules_line}", file=sys.stderr)

    summary = [sb_line, mh_line]
    if drift_reasons:
        summary.append("上游有新版但内核未跟随:" + " / ".join(drift_reasons))
    summary.append(rules_line)

    sb_changed = changed["sing_box"]
    mh_changed = changed["mihomo"]
    kernel_changed = sb_changed or mh_changed
    sb_drift = drift["sing_box"]
    mh_drift = drift["mihomo"]

    print(f"singbox_changed={'true' if sb_changed else 'false'}")
    print(f"mihomo_changed={'true' if mh_changed else 'false'}")
    print(f"kernel_changed={'true' if kernel_changed else 'false'}")
    print(f"singbox_drift={'true' if sb_drift else 'false'}")
    print(f"mihomo_drift={'true' if mh_drift else 'false'}")
    print(f"kernel_drift={'true' if (sb_drift or mh_drift) else 'false'}")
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
    r.add_argument("--mihomo-branch", default="Alpha")
    r.add_argument("--repo-geodata", default="https://github.com/MetaCubeX/meta-rules-dat")
    r.add_argument("--geodata-branch", default="sing")

    c = sub.add_parser("compare")
    c.add_argument("--state", required=True)
    c.add_argument("--observed", required=True)
    # 两个内核各一个开关
    c.add_argument("--track-singbox", default="0")
    c.add_argument("--track-mihomo", default="0")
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
