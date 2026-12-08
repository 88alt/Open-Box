#!/bin/sh
# 取上游的最新号码,跟上次发布记录的比对(规范第七节第 3 条)。
#
# 上游只有两个:作者的内核发布仓库(liandu2024/Open-Box)和规则库(MetaCubeX/meta-rules-dat)。
# 不再盯 SagerNet/sing-box 和 MetaCubeX/mihomo —— 我们不在它们的标签上打补丁。
#
# 用法: sh backend/packaging/check-upstream.sh [0|1]
#   参数是 workflow_dispatch 的 force:1 = 哈希没变也当「变了」,强制重编内核与规则库。
#
# 输出(GITHUB_OUTPUT 格式,本地跑就直接打在屏幕上):
#   kernel_changed / kernel_ref / kernel_asset_singbox / kernel_asset_mihomo / kernel_has_source /
#   kernel_stale / rules_changed / geodata_ref / summary
#
# kernel_stale=1 有两个含义,都指向同一件事「该自己拆魔改了」:
#   - 上游最新 release 不再提供 *-source.tar.gz(只剩预编译内核);
#   - 上游标签超过 STALE_DAYS 天没动。
#
# 只读 upstream-state.json,不写它:状态只在**手动发布成功后**由发布任务更新,
# 试编和失败的运行都不许改,否则「上次发布用的什么」就失真了。
set -eu

die() { echo "[check-upstream] 错误:$*" >&2; exit 1; }
info() { echo "[check-upstream] $*" >&2; }

FORCE=${1:-0}
case "$FORCE" in
  0|1) ;;
  *) die "force 只认 0 / 1,得到:$FORCE" ;;
esac

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=/dev/null
. "$HERE/versions.env"

command -v python3 >/dev/null 2>&1 || die "需要 python3"
command -v git >/dev/null 2>&1 || die "需要 git(用 ls-remote 取上游标签)"
[ -f "$HERE/upstream-state.json" ] || die "找不到 $HERE/upstream-state.json"

TMP=$(mktemp -d)
trap 'rm -rf "$TMP" 2>/dev/null || true' EXIT INT TERM

info "取上游最新号码(内核 $KERNEL_SOURCE_REPO)"
python3 "$HERE/check-upstream.py" resolve \
  --out "$TMP/observed.json" \
  --repo-kernel "https://github.com/$KERNEL_SOURCE_REPO" \
  --repo-geodata "https://github.com/$GEODATA_UPSTREAM_REPO" \
  --geodata-branch "$GEODATA_UPSTREAM_BRANCH" || die "取上游号码失败"

info "与 upstream-state.json 比对(force=$FORCE,停更阈值 ${STALE_DAYS:-90} 天)"
OUT=$(python3 "$HERE/check-upstream.py" compare \
  --state "$HERE/upstream-state.json" \
  --observed "$TMP/observed.json" \
  --force "$FORCE" \
  --stale-days "${STALE_DAYS:-90}") || die "比对失败"

printf '%s\n' "$OUT"
printf '%s\n' "$OUT" >> "${GITHUB_OUTPUT:-/dev/null}"

# 工作流首页的摘要:定时试编时不用点进日志就能看到「今天变没变」
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  _sum=$(printf '%s\n' "$OUT" | sed -n 's/^summary=//p')
  {
    echo "### 上游比对"
    echo ""
    echo "$_sum" | tr ';' '\n' | sed 's/^/- /'
    echo ""
    echo "- 内核:\`$(printf '%s\n' "$OUT" | sed -n 's/^kernel_ref=//p')\`"
    echo "- sing-box 源码包:\`$(printf '%s\n' "$OUT" | sed -n 's/^kernel_asset_singbox=//p')\`"
    echo "- mihomo 源码包:\`$(printf '%s\n' "$OUT" | sed -n 's/^kernel_asset_mihomo=//p')\`"
    echo "- 规则库:\`$(printf '%s\n' "$OUT" | sed -n 's/^geodata_ref=//p')\`"
    if [ "$(printf '%s\n' "$OUT" | sed -n 's/^kernel_stale=//p')" = "true" ]; then
      echo ""
      echo "> **停更信号**:上游可能不再维护内核源码包,已到「自己拆魔改」的时点。"
    fi
  } >> "$GITHUB_STEP_SUMMARY"
fi
