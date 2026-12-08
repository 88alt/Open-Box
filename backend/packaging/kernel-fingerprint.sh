#!/bin/sh
# 内核产物指纹(规范第六节第 7 步、第七节第 4 条)。
#
# 标识 = 上游提交号(跟随最新时)或「基准标签 + 官方 tarball sha256」(钉住时)
#        + 补丁集 sha256 + 标签 + 编译参数 + Go 版本 + 架构。
# 时间、路径、构建机、流水号都不进去 —— 进去就等于永远不命中缓存,每次都得重编。
#
# **两个内核分开算**:一个 sing-box 的升级不该让 mihomo 跟着重编(第八节层间隔离)。
#
# 用法:
#   kernel-fingerprint.sh <amd64|arm64> [--kernel sing-box|mihomo]   打印该内核的 16 位指纹
#   kernel-fingerprint.sh <amd64|arm64> --all                        打印 sing-box=<fp> / mihomo=<fp> 两行
#   kernel-fingerprint.sh <amd64|arm64> --patchset sing-box|mihomo   单独打印补丁集 sha256(给 BUILD-INFO)
# 不带参数时等同 --all。
set -eu

[ "$#" -ge 1 ] || { echo "用法: $0 <amd64|arm64> [--kernel sing-box|mihomo|--all|--patchset sing-box|mihomo]" >&2; exit 2; }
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

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | cut -d' ' -f1
  else
    openssl dgst -sha256 "$1" | sed 's/.*= *//'
  fi
}

# 补丁集 sha256:目录里**所有**文件的 (sha256, 相对路径) 排序后汇总。
# 不只算 *.patch:补丁集里还有一百多个新增的 .go、prepare-source.sh 的套用顺序、
# versions.sh 的标签与工具链 —— 这些变了产物就变了,漏算等于缓存命中一份错的二进制。
patchset_sha() {
  _dir="$HERE/$1"
  [ -d "$_dir" ] || { printf ''; return 0; }
  [ -n "$(find "$_dir" -type f 2>/dev/null | head -n 1)" ] || { printf ''; return 0; }
  (
    cd "$_dir" || exit 1
    # LC_ALL=C:排序不能随 locale 变,否则同一份补丁集在不同机器上算出不同指纹
    find . -type f -print | LC_ALL=C sort | while IFS= read -r f; do
      printf '%s  %s\n' "$(sha256_file "$f")" "${f#./}"
    done
  ) | sha256_stdin
}

# 钉住时用「上游基准 + 它的 tarball sha256」当上游号;跟随时 check-upstream 会把
# SINGBOX_UPSTREAM_COMMIT / MIHOMO_UPSTREAM_COMMIT 写进环境,那时以提交号为准。
SB_UP=${SINGBOX_UPSTREAM_COMMIT:-"v${SINGBOX_UPSTREAM_VERSION:-$SINGBOX_VERSION}/${SINGBOX_UPSTREAM_SHA256}"}
MH_UP=${MIHOMO_UPSTREAM_COMMIT:-"${MIHOMO_UPSTREAM_REF:-$MIHOMO_VERSION}/${MIHOMO_UPSTREAM_SHA256}"}

fp_singbox() {
  {
    printf 'kernel=sing-box\n'
    printf 'upstream=%s\n' "$SB_UP"
    printf 'patchset=%s\n' "$(patchset_sha "${SINGBOX_PATCHSET_DIR:-none}")"
    printf 'tags=%s\n' "$SINGBOX_BUILD_TAGS"
    printf 'go=%s\n' "$SINGBOX_GO_TOOLCHAIN"
    printf 'isa=%s %s\n' "$GOAMD64_LEVEL" "$GOARM64_LEVEL"
    printf 'arch=%s\n' "$ARCH"
  } | sha256_stdin | cut -c1-16
}

fp_mihomo() {
  {
    printf 'kernel=mihomo\n'
    printf 'upstream=%s\n' "$MH_UP"
    printf 'patchset=%s\n' "$(patchset_sha "${MIHOMO_PATCHSET_DIR:-none}")"
    printf 'tags=%s\n' "$MIHOMO_BUILD_TAGS"
    printf 'go=%s\n' "$MIHOMO_GO_TOOLCHAIN"
    printf 'isa=%s %s\n' "$GOAMD64_LEVEL" "$GOARM64_LEVEL"
    printf 'arch=%s\n' "$ARCH"
  } | sha256_stdin | cut -c1-16
}

case "${2:---all}" in
  --kernel)
    case "${3:-}" in
      sing-box) fp_singbox ;;
      mihomo)   fp_mihomo ;;
      *) echo "--kernel 只认 sing-box / mihomo,得到:${3:-}" >&2; exit 2 ;;
    esac
    ;;
  --all|"")
    printf 'sing-box=%s\n' "$(fp_singbox)"
    printf 'mihomo=%s\n' "$(fp_mihomo)"
    ;;
  --patchset)
    case "${3:-}" in
      sing-box) patchset_sha "${SINGBOX_PATCHSET_DIR:-none}" ;;
      mihomo)   patchset_sha "${MIHOMO_PATCHSET_DIR:-none}" ;;
      *) echo "--patchset 只认 sing-box / mihomo,得到:${3:-}" >&2; exit 2 ;;
    esac
    ;;
  *)
    echo "第二个参数只认 --kernel / --all / --patchset,得到:$2" >&2
    exit 2
    ;;
esac
