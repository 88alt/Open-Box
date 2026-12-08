#!/bin/sh
# 内核产物指纹(规范第六节第 7 步、第七节第 4 条)。
#
# 标识 = 源码包 sha256 + 标签 + 编译参数 + Go 版本 + 架构。
# 时间、路径、构建机、流水号都不进去 —— 进去就等于永远不命中缓存,每次都得重编。
#
# 为什么不用单独的补丁集哈希:上游发的源码包本身就是「打好补丁的整棵树」,
# 包 sha256 已经同时涵盖了「上游改了什么」和「魔改改了什么」。换包就换指纹,
# 同一个包在什么机器、什么目录编都不该影响缓存命中。
#
# **两个内核分开算**:一个 sing-box 的升级不该让 mihomo 跟着重编(第八节层间隔离)。
#
# 用法:
#   kernel-fingerprint.sh <amd64|arm64> [--kernel sing-box|mihomo]   打印该内核的 16 位指纹
#   kernel-fingerprint.sh <amd64|arm64> --all                        打印 sing-box=<fp> / mihomo=<fp> 两行
# 不带参数时等同 --all。
set -eu

[ "$#" -ge 1 ] || { echo "用法: $0 <amd64|arm64> [--kernel sing-box|mihomo|--all]" >&2; exit 2; }
case "$1" in
  amd64|arm64) ARCH=$1 ;;
  *) echo "架构只认 amd64 / arm64,得到:$1" >&2; exit 2 ;;
esac

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=/dev/null
. "$HERE/versions.env"

# 版本号/源码包哈希不在 versions.env 里了,由 resolve-kernel-release.sh 现算。
# 正常路径是父进程(build-kernels.sh)已经 export 好,这里直接继承、不再联网;
# 单独跑本脚本时(调试缓存键)才自己解析一次。set -u 下不兜这一手会直接报错。
if [ -z "${SINGBOX_PATCH:-}" ] || [ -z "${SINGBOX_SOURCE_SHA256:-}" ] \
   || [ -z "${MIHOMO_PATCH:-}" ] || [ -z "${MIHOMO_SOURCE_SHA256:-}" ]; then
  # shellcheck disable=SC2086
  eval "$(sh "$HERE/resolve-kernel-release.sh" ${KERNEL_SOURCE_TAG:+--tag "$KERNEL_SOURCE_TAG"})"
fi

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

# 上游号 = 修订号 + 源码包 sha256。包名也进去:openbox-66 → openbox-67 时即使哈希
# 碰巧相同,语义也已经变了,不该复用缓存。
SB_UP="${SINGBOX_PATCH}/${SINGBOX_SOURCE_SHA256}"
MH_UP="${MIHOMO_PATCH}/${MIHOMO_SOURCE_SHA256}"

fp_singbox() {
  {
    printf 'kernel=sing-box\n'
    printf 'source=%s\n' "$SB_UP"
    printf 'tags=%s\n' "$SINGBOX_BUILD_TAGS"
    printf 'go=%s\n' "$SINGBOX_GO_TOOLCHAIN"
    printf 'isa=%s %s\n' "$GOAMD64_LEVEL" "$GOARM64_LEVEL"
    printf 'arch=%s\n' "$ARCH"
  } | sha256_stdin | cut -c1-16
}

fp_mihomo() {
  {
    printf 'kernel=mihomo\n'
    printf 'source=%s\n' "$MH_UP"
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
  *)
    echo "第二个参数只认 --kernel / --all,得到:$2" >&2
    exit 2
    ;;
esac
