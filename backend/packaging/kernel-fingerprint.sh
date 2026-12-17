#!/bin/sh
# 内核产物指纹(规范第六节第 7 步、第七节第 4 条)。
#
# 标识 = 修订号 + 官方上游 ref + 官方源包 sha256 + 补丁集 sha256
#        + 标签 + 编译参数 + Go 版本 + 架构。
# 时间、路径、构建机、流水号都不进去 —— 进去就等于永远不命中缓存,每次都得重编。
#
# 独立维护后官方源码与补丁集分开:官方源码 sha 不变、补丁改了也必须换指纹,
# 所以 patchset_sha256(scripts/kernels/lib/patchset-hash.py)必须计入。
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
ROOT=$(CDPATH= cd -- "$HERE/../.." && pwd)
PYTHON_BIN="${PYTHON:-python3}"
PATCHSET_HASH_PY="$ROOT/scripts/kernels/lib/patchset-hash.py"
# shellcheck source=/dev/null
. "$HERE/versions.env"

# 版本号/源码包哈希不在 versions.env 里了,由 resolve-kernel-release.sh 现算。
# 正常路径是父进程(build-kernels.sh)已经 export 好,这里直接继承、不再联网;
# 单独跑本脚本时(调试缓存键)才自己解析一次。set -u 下不兜这一手会直接报错。
if [ -z "${SINGBOX_PATCH:-}" ] || [ -z "${SINGBOX_UPSTREAM_SHA256:-}" ] \
   || [ -z "${MIHOMO_PATCH:-}" ] || [ -z "${MIHOMO_UPSTREAM_SHA256:-}" ]; then
  # shellcheck disable=SC2086
  eval "$(sh "$HERE/resolve-kernel-release.sh" ${KERNEL_SOURCE_TAG:+--tag "$KERNEL_SOURCE_TAG"})"
fi

[ -f "$PATCHSET_HASH_PY" ] || { echo "找不到补丁集哈希脚本 $PATCHSET_HASH_PY" >&2; exit 2; }
command -v "$PYTHON_BIN" >/dev/null 2>&1 || { echo "需要 python3(可用 PYTHON 指定)" >&2; exit 2; }
SB_PATCHSET=$("$PYTHON_BIN" "$PATCHSET_HASH_PY" sing-box) || { echo "计算 sing-box 补丁集哈希失败" >&2; exit 2; }
MH_PATCHSET=$("$PYTHON_BIN" "$PATCHSET_HASH_PY" mihomo) || { echo "计算 mihomo 补丁集哈希失败" >&2; exit 2; }
if [ -n "${SINGBOX_PATCHSET_SHA256:-}" ] && [ "$SB_PATCHSET" != "$SINGBOX_PATCHSET_SHA256" ]; then
  echo "sing-box 补丁集哈希与锁不一致:实际 $SB_PATCHSET 锁 ${SINGBOX_PATCHSET_SHA256}" >&2
  exit 2
fi
if [ -n "${MIHOMO_PATCHSET_SHA256:-}" ] && [ "$MH_PATCHSET" != "$MIHOMO_PATCHSET_SHA256" ]; then
  echo "mihomo 补丁集哈希与锁不一致:实际 $MH_PATCHSET 锁 ${MIHOMO_PATCHSET_SHA256}" >&2
  exit 2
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

# 上游号 = 修订号 + 官方 ref/官方源 sha + 补丁集 sha。修订号也进去:openbox-66 → openbox-67
# 即使哈希碰巧相同,语义也已经变了,不该复用缓存。
SB_UP="${SINGBOX_PATCH}/${SINGBOX_UPSTREAM_REF:-$SINGBOX_VERSION}/${SINGBOX_UPSTREAM_SHA256}/${SB_PATCHSET}"
MH_UP="${MIHOMO_PATCH}/${MIHOMO_UPSTREAM_REF:-$MIHOMO_VERSION}/${MIHOMO_UPSTREAM_SHA256}/${MH_PATCHSET}"

fp_singbox() {
  {
    printf 'kernel=sing-box\n'
    printf 'source=%s\n' "$SB_UP"
    printf 'patchset=%s\n' "$SB_PATCHSET"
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
    printf 'patchset=%s\n' "$MH_PATCHSET"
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
