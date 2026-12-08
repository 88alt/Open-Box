#!/bin/sh
# 内核产物指纹(规范第六节第 7 步、第七节第 4 条)。
#
# 标识 = 上游提交号(跟随最新时)或补丁源码 sha256(钉住时) + 补丁集 sha256 + 标签
#        + 编译参数 + Go 版本 + 架构。
# 时间、路径、构建机、流水号都不进去 —— 进去就等于永远不命中缓存,每次都得重编。
#
# 用法: sh backend/packaging/kernel-fingerprint.sh <amd64|arm64> [--patchset sing-box|mihomo]
# 输出: 16 位十六进制(给 build-kernels.sh 判缓存、给工作流当 actions/cache 的 key);
#       带 --patchset 时只打印那个内核的补丁集 sha256(没补丁就是空行),供 BUILD-INFO 记录。
set -eu

[ "$#" -ge 1 ] || { echo "用法: $0 <amd64|arm64> [--patchset sing-box|mihomo]" >&2; exit 2; }
case "$1" in
  amd64|arm64) ARCH=$1 ;;
  *) echo "架构只认 amd64 / arm64,得到:$1" >&2; exit 2 ;;
esac

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=/dev/null
. "$HERE/versions.env"

# 输入一律走 sha256sum / shasum / openssl,与 build-kernels.sh 同一套兜底
sha256_stdin() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum | cut -d' ' -f1
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 | cut -d' ' -f1
  else
    openssl dgst -sha256 | sed 's/.*= *//'
  fi
}

# 补丁集 sha256:目录里所有 *.patch 的 (文件 sha256, 文件名) 排序后汇总。
# 补丁还没导出时目录不存在,记空串 —— 空串和「有补丁但内容变了」不会撞车,
# 因为一旦导出补丁,这个字段就不再是空串。
patchset_sha() {
  _dir="$HERE/$1"
  [ -d "$_dir" ] || { printf ''; return 0; }
  _list=$( cd "$_dir" && ls ./*.patch 2>/dev/null | sort ) || true
  [ -n "$_list" ] || { printf ''; return 0; }
  (
    cd "$_dir" || exit 1
    for f in $_list; do
      if command -v sha256sum >/dev/null 2>&1; then
        _s=$(sha256sum "$f" | cut -d' ' -f1)
      elif command -v shasum >/dev/null 2>&1; then
        _s=$(shasum -a 256 "$f" | cut -d' ' -f1)
      else
        _s=$(openssl dgst -sha256 "$f" | sed 's/.*= *//')
      fi
      printf '%s  %s\n' "$_s" "$f"
    done
  ) | sha256_stdin
}

# 钉住时用源码包 sha256 当「上游号」:同一份源码编出来的产物必须一致,
# 换了源码包(哪怕版本串没变)指纹也必须变。
SB_ID=${SINGBOX_UPSTREAM_COMMIT:-$SINGBOX_SOURCE_SHA256}
MH_ID=${MIHOMO_UPSTREAM_COMMIT:-$MIHOMO_SOURCE_SHA256}

# --patchset:只取补丁集 sha256,BUILD-INFO.json 要单独记它(补丁集还没导出时是空)
if [ "${2:-}" = "--patchset" ]; then
  case "${3:-}" in
    sing-box) patchset_sha "${SINGBOX_PATCHSET_DIR:-none}" ;;
    mihomo)   patchset_sha "${MIHOMO_PATCHSET_DIR:-none}" ;;
    *) echo "--patchset 只认 sing-box / mihomo,得到:${3:-}" >&2; exit 2 ;;
  esac
  exit 0
fi

{
  printf 'sing-box=%s\n' "$SB_ID"
  printf 'mihomo=%s\n' "$MH_ID"
  printf 'patchset-sing-box=%s\n' "$(patchset_sha "${SINGBOX_PATCHSET_DIR:-none}")"
  printf 'patchset-mihomo=%s\n' "$(patchset_sha "${MIHOMO_PATCHSET_DIR:-none}")"
  printf 'tags-sing-box=%s\n' "$SINGBOX_BUILD_TAGS"
  printf 'tags-mihomo=%s\n' "$MIHOMO_BUILD_TAGS"
  printf 'go-sing-box=%s\n' "$SINGBOX_GO_TOOLCHAIN"
  printf 'go-mihomo=%s\n' "$MIHOMO_GO_TOOLCHAIN"
  printf 'amd64=%s arm64=%s\n' "$GOAMD64_LEVEL" "$GOARM64_LEVEL"
  printf 'arch=%s\n' "$ARCH"
} | sha256_stdin | cut -c1-16
