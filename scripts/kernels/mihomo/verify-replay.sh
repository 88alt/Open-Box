#!/bin/sh
# Replay scripts/kernels/mihomo (batch 2: main module only) against official
# mihomo v1.19.34 and compare with the 511 golden source tree (openbox.29).
#
# Inputs from scripts/kernels/kernels.lock.json:
#   - kernels.mihomo.upstream.url/sha256/top_dir : official source archive (own mirror)
#   - kernels.mihomo.url/sha256/top_dir          : 511 golden patched source bundle
# Current batch applies overlay/ and patches/series, then compares everything
# except deps/** (handled in batch 3) and .orig files.
set -eu

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
ROOT=$(CDPATH= cd -- "$HERE/../../.." && pwd)
LOCK="$ROOT/scripts/kernels/kernels.lock.json"
COMPARE="$ROOT/scripts/kernels/lib/compare-trees.py"
RULES="$ROOT/scripts/kernels/lib/compare-rules.txt"
PYTHON_BIN="${PYTHON:-python3}"

die() { echo "[mihomo-replay] 错误:$*" >&2; exit 1; }
info() { echo "[mihomo-replay] $*" >&2; }

command -v "$PYTHON_BIN" >/dev/null 2>&1 || die "需要 python3（可用 PYTHON 指定解释器）"
[ -f "$LOCK" ] || die "找不到锁文件 $LOCK"
[ -f "$COMPARE" ] || die "找不到比对脚本 $COMPARE"
[ -f "$RULES" ] || die "找不到排除规则 $RULES"
[ -d "$HERE/overlay" ] || die "找不到 overlay 目录"
[ -f "$HERE/patches/series" ] || die "找不到 patches/series"
command -v tar >/dev/null 2>&1 || die "需要 tar"
command -v curl >/dev/null 2>&1 || die "需要 curl"
command -v git >/dev/null 2>&1 || die "需要 git apply"

_kv=$("$PYTHON_BIN" - "$LOCK" <<'PY'
import json
import sys

doc = json.load(open(sys.argv[1], encoding="utf-8"))
mh = (doc.get("kernels") or {}).get("mihomo") or {}
up = mh.get("upstream") or {}
fields = {
    "MH_UPSTREAM_URL": up.get("url", ""),
    "MH_UPSTREAM_ASSET": up.get("asset", ""),
    "MH_UPSTREAM_SHA256": up.get("sha256", ""),
    "MH_UPSTREAM_TOP": up.get("top_dir", ""),
    "MH_BASE_URL": (doc.get("source_base") or "").rstrip("/"),
    "MH_BASE_ASSET": mh.get("asset", ""),
    "MH_BASE_SHA256": mh.get("sha256", ""),
    "MH_BASE_TOP": mh.get("top_dir", ""),
    "MH_BUILD_VERSION": mh.get("version", ""),
}
for key, value in fields.items():
    if not value:
        raise SystemExit("lock field missing: " + key)
    print("%s=%s" % (key, value))
PY
) || die "读取锁文件失败:$LOCK"
eval "$_kv"

WORK=$(mktemp -d "${TMPDIR:-/tmp}/openbox-mihomo-replay.XXXXXX")
cleanup() { rm -rf "$WORK" 2>/dev/null || true; }
trap cleanup EXIT INT TERM

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}' | sed 's/^\\//'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}' | sed 's/^\\//'
  else
    openssl dgst -sha256 "$1" | sed 's/.*= *//'
  fi
}

fetch() { # fetch <url> <dest>
  _url=$1; _dest=$2
  info "下载 $_url"
  curl -fsSL --retry 3 --connect-timeout 20 --max-time 300 -o "$_dest.part" "$_url" \
    || die "下载失败:$_url"
  mv "$_dest.part" "$_dest"
}

verify_sha() { # verify_sha <file> <expected> <label>
  _got=$(sha256_of "$1")
  [ "$_got" = "$2" ] || die "$3 SHA256 不匹配: got $_got, want $2"
  info "$3 SHA256 校验通过"
}

# 1. official source archive (own fixed Release)
OFFICIAL="$WORK/official.tar.gz"
if [ -n "${OPENBOX_MIHOMO_SOURCE_ARCHIVE:-}" ]; then
  cp "$OPENBOX_MIHOMO_SOURCE_ARCHIVE" "$OFFICIAL"
else
  fetch "$MH_UPSTREAM_URL" "$OFFICIAL"
fi
verify_sha "$OFFICIAL" "$MH_UPSTREAM_SHA256" "$MH_UPSTREAM_ASSET"

# 2. golden 511 source bundle (own v0.1.511 backup Release)
GOLDEN_TAR="$WORK/$MH_BASE_ASSET"
fetch "$MH_BASE_URL/$MH_BASE_ASSET" "$GOLDEN_TAR"
verify_sha "$GOLDEN_TAR" "$MH_BASE_SHA256" "$MH_BASE_ASSET"

mkdir -p "$WORK/actual" "$WORK/gold"
tar -xzf "$OFFICIAL" -C "$WORK/actual" || die "解包官方源码失败"
[ -d "$WORK/actual/$MH_UPSTREAM_TOP" ] || die "官方源码缺少顶层目录 $MH_UPSTREAM_TOP"
tar -xzf "$GOLDEN_TAR" -C "$WORK/gold" || die "解包 511 基线失败"
[ -d "$WORK/gold/$MH_BASE_TOP" ] || die "511 基线缺少顶层目录 $MH_BASE_TOP"
ACTUAL="$WORK/actual/$MH_UPSTREAM_TOP"
GOLDEN="$WORK/gold/$MH_BASE_TOP"

# 3. apply overlay (new files) and patches/series (modified official files)
info "复制 overlay 新文件"
cp -a "$HERE/overlay/." "$ACTUAL/"

while IFS= read -r _name || [ -n "$_name" ]; do
  case "$_name" in
    ''|'#'*) continue ;;
  esac
  _patch="$HERE/patches/$_name"
  [ -f "$_patch" ] || die "series 中的补丁不存在: $_name"
  info "检查并应用补丁 $_name"
  git -C "$ACTUAL" -c core.autocrlf=false apply --check "$_patch" \
    || die "git apply --check 失败: $_name"
  git -C "$ACTUAL" -c core.autocrlf=false apply "$_patch" \
    || die "git apply 失败: $_name"
done < "$HERE/patches/series"

# 4. compare main module with 511 golden tree (deps handled in batch 3)
info "比对 mihomo 主模块重放树与 511 基线(排除 deps/** 与 .orig)"
"$PYTHON_BIN" "$COMPARE" \
  --expected "$GOLDEN" \
  --actual "$ACTUAL" \
  --rules "$RULES" \
  --exclude 'deps/**'
info "mihomo 主模块重放与 511 基线一致"
