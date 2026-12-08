#!/bin/sh
# 取三个上游的最新号码,跟上次发布记录的比对(规范第七节第 3 条)。
#
# 用法: sh backend/packaging/check-upstream.sh [0|1]
#   参数是 workflow_dispatch 的 force:1 = 哈希没变也当「变了」,强制重编内核与规则库。
#
# 输出(GITHUB_OUTPUT 格式,本地跑就直接打在屏幕上):
#   singbox_changed / mihomo_changed / singbox_drift / mihomo_drift / rules_changed / geodata_ref / singbox_ref /
#   singbox_commit / mihomo_commit / summary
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
command -v git >/dev/null 2>&1 || die "需要 git(用 ls-remote 取上游提交号)"
[ -f "$HERE/upstream-state.json" ] || die "找不到 $HERE/upstream-state.json"

TMP=$(mktemp -d)
trap 'rm -rf "$TMP" 2>/dev/null || true' EXIT INT TERM

info "取上游最新号码"
python3 "$HERE/check-upstream.py" resolve \
  --out "$TMP/observed.json" \
  --repo-singbox "https://github.com/$SINGBOX_UPSTREAM_REPO" \
  --repo-mihomo "https://github.com/$MIHOMO_UPSTREAM_REPO" \
  --mihomo-branch "$MIHOMO_UPSTREAM_BRANCH" \
  --repo-geodata "https://github.com/$GEODATA_UPSTREAM_REPO" \
  --geodata-branch "$GEODATA_UPSTREAM_BRANCH" || die "取上游号码失败"

info "与 upstream-state.json 比对(sing-box 跟踪=$SINGBOX_TRACK_UPSTREAM,mihomo 跟踪=$MIHOMO_TRACK_UPSTREAM,force=$FORCE)"
OUT=$(python3 "$HERE/check-upstream.py" compare \
  --state "$HERE/upstream-state.json" \
  --observed "$TMP/observed.json" \
  --track-singbox "${SINGBOX_TRACK_UPSTREAM:-0}" \
  --track-mihomo "${MIHOMO_TRACK_UPSTREAM:-0}" \
  --force "$FORCE") || die "比对失败"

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
    echo "- sing-box:\`$(printf '%s\n' "$OUT" | sed -n 's/^singbox_ref=//p')\`"
    echo "- Mihomo:\`$(printf '%s\n' "$OUT" | sed -n 's/^mihomo_commit=//p')\`"
    echo "- 规则库:\`$(printf '%s\n' "$OUT" | sed -n 's/^geodata_ref=//p')\`"
  } >> "$GITHUB_STEP_SUMMARY"
fi
