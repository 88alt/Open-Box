#!/bin/sh
# 从 versions.env 钉住的「整包源码」编两个内核(双内核第 7 步 / M6 第六节 c)。
#
# 用法: sh backend/packaging/build-kernels.sh <amd64|arm64> <outdir> [sing-box|mihomo|all]
# 产出: <outdir>/sing-box、<outdir>/mihomo,都是 linux 静态二进制(CGO_ENABLED=0)。
#
# 为什么自己编:发布包里的内核必须是打过 open-box 补丁的那份(sing-box 的 node_score_weights / bandwidth /
# openbox-* 字段、Mihomo 的 openbox-* 补丁键),官方二进制没有这些,配置会起不来或功能不全。
# 上游 release 直接发**打好补丁的整棵源码树**(go.mod 的 replace 已指向包内 third_party/ deps/),
# 所以这里只有下载、校验、解压、go build 四步,不套任何 patch,也不碰闭源产物。
# 下载走 KERNEL_SOURCE_BASE(本仓库自己的备份 release),不是作者的仓库:作者删仓库、
# 清旧 release、把 tag 指向别的内容,这里都不受影响。探测作者的仓库是 check-upstream 的事。
# 两者的哈希必须一致 —— 备份就是同一份文件,不是重新打包的。
#
# 缓存:源码包与解包结果放 ${OPENBOX_KERNEL_CACHE:-$TMPDIR/openbox-kernels/<两个源码包的 sha256 前 12 位>},
# 同一台机器上重复构建不会重新下载。校验和每次都核,缓存命中也要核。
# 缓存键用 sha256 而不是版本串:v0.1.482 → v0.1.484 时源码包**同名但内容变了**,
# 按版本串做键会一直用旧的那份,然后在校验和上失败。
set -eu

die() { echo "[build-kernels] 错误:$*" >&2; exit 1; }
# 日志走 stderr:unpack 用 $(...) 取「解包后的路径」,日志混进 stdout 会让 SRC 变成两行
info() { echo "[build-kernels] $*" >&2; }

[ "$#" -ge 2 ] || die "用法: $0 <amd64|arm64> <outdir> [sing-box|mihomo|all]"

case "$1" in
  amd64|x64) ARCH=amd64 ;;
  arm64|aarch64) ARCH=arm64 ;;
  *) die "不支持的架构:$1(只认 amd64 / arm64)" ;;
esac
WHICH="${3:-all}"
case "$WHICH" in
  sing-box|mihomo|all) ;;
  *) die "第三个参数只认 sing-box / mihomo / all,得到:$WHICH" ;;
esac

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=/dev/null
. "$HERE/versions.env"

# 编哪个版本、源码包叫什么、哈希多少 —— 全部从备份 release 现算,不读钉死的值。
# build-package.sh 已经解析过就直接用(它 export 了 KERNEL_RESOLVED=1),一次构建只解析一遍。
if [ "${KERNEL_RESOLVED:-0}" != "1" ]; then
  # shellcheck disable=SC2086
  _kv=$(sh "$HERE/resolve-kernel-release.sh" ${KERNEL_SOURCE_TAG:+--tag "$KERNEL_SOURCE_TAG"}) \
    || die "解析内核版本失败(备份 release 里缺 components.json 或源码包?)"
  eval "$_kv"
  KERNEL_RESOLVED=1
  export KERNEL_RESOLVED
fi
# export 下去:kernel-fingerprint.sh 是子进程,它靠环境里的修订号和源码包哈希算指纹。
# 以前这些值是 versions.env 里的 shell 变量,子进程拿不到也无所谓(指纹脚本自己也 source),
# 现在值是现算的,不 export 就会算出一个「空来源」的指纹,缓存永远打不中。
export OPENBOX_UPSTREAM KERNEL_SOURCE_TAG KERNEL_SOURCE_BASE \
  SINGBOX_VERSION SINGBOX_PATCH SINGBOX_BUILD_VERSION \
  SINGBOX_SOURCE_ASSET SINGBOX_SOURCE_TOP SINGBOX_SOURCE_SHA256 \
  MIHOMO_VERSION MIHOMO_PATCH MIHOMO_BUILD_VERSION \
  MIHOMO_SOURCE_ASSET MIHOMO_SOURCE_TOP MIHOMO_SOURCE_SHA256

mkdir -p "$2"
OUT=$(CDPATH= cd -- "$2" && pwd)

TMPBASE="${TMPDIR:-/tmp}"
# 缓存键用「源码包的 sha256」而不是版本串:v0.1.482 → v0.1.484 时源码包**同名但内容变了**,
# 按版本串做键会一直用旧的那份,然后在校验和上失败。
_sb_key=$(printf '%s' "${SINGBOX_SOURCE_SHA256:-$SINGBOX_BUILD_VERSION}" | cut -c1-12)
_mh_key=$(printf '%s' "${MIHOMO_SOURCE_SHA256:-$MIHOMO_BUILD_VERSION}" | cut -c1-12)
CACHE="${OPENBOX_KERNEL_CACHE:-$TMPBASE/openbox-kernels/$_sb_key-$_mh_key}"
mkdir -p "$CACHE"
CACHE=$(CDPATH= cd -- "$CACHE" && pwd)

# 产物缓存(规范第六节第 7 步):标识是「源码包 sha256 + 标签 + 参数 + Go 版本 + 架构」的哈希,
# 算法在 kernel-fingerprint.sh 里,工作流用它当 actions/cache 的 key。
# **两个内核各算各的**:sing-box 升一个修订不该让 mihomo 跟着重编(第八节层间隔离)。
# 指纹一样就直接拷上次的二进制,不重编。
OUT_CACHE_ROOT="${OPENBOX_KERNEL_OUT_CACHE:-$CACHE/out}"
kernel_fp() {
  case "$1" in
    sing-box) printf '%s' "${FP_SB:-}" ;;
    mihomo)   printf '%s' "${FP_MH:-}" ;;
    *)        printf '' ;;
  esac
}
FP_SB=$(sh "$HERE/kernel-fingerprint.sh" "$ARCH" --kernel sing-box 2>/dev/null) || FP_SB=""
FP_MH=$(sh "$HERE/kernel-fingerprint.sh" "$ARCH" --kernel mihomo 2>/dev/null) || FP_MH=""
if [ -n "$FP_SB" ] && [ -n "$FP_MH" ]; then
  info "内核指纹 sing-box $FP_SB / mihomo $FP_MH($ARCH)"
else
  # 拿不到指纹不该静默跳过缓存(那样每次都重编还查不出原因),但也不该拦发布
  info "警告:算不出内核指纹,本次不使用产物缓存"
fi


# sha256_of <文件>:优先 sha256sum(linux / busybox),其次 shasum -a 256(macOS),再其次 openssl
sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | cut -d' ' -f1
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 "$1" | sed 's/.*= *//'
  else
    die "找不到 sha256sum / shasum / openssl,没法校验下载的文件"
  fi
}

# fetch <资产名> <sha256>:下载到缓存并校验,已存在就只校验
fetch() {
  _asset=$1; _want=$2
  _file="$CACHE/$_asset"
  if [ ! -f "$_file" ]; then
    _url="$KERNEL_SOURCE_BASE/$_asset"
    info "下载 $_asset"
    if command -v curl >/dev/null 2>&1; then
      curl -fsSL --retry 3 --connect-timeout 20 -o "$_file.part" "$_url" || die "下载失败:$_url"
    elif command -v wget >/dev/null 2>&1; then
      wget -q -O "$_file.part" "$_url" || die "下载失败:$_url"
    else
      die "找不到 curl / wget,没法下载 $_url"
    fi
    mv "$_file.part" "$_file"
  fi
  _got=$(sha256_of "$_file")
  [ "$_got" = "$_want" ] || {
    rm -f "$_file"
    die "$_asset 的 sha256 是 $_got,versions.env 写的是 $_want(已删掉这个文件,请核对来源)"
  }
}

# unpack <资产名> <顶层目录名>:解到缓存里的 src/,已经解过就跳过
unpack() {
  _asset=$1; _top=$2
  _dir="$CACHE/src/$_top"
  if [ ! -d "$_dir" ]; then
    info "解包 $_asset"
    mkdir -p "$CACHE/src"
    rm -rf "$CACHE/src/.unpack"
    mkdir -p "$CACHE/src/.unpack"
    case "$_asset" in
      *.tar.gz|*.tgz) tar xzf "$CACHE/$_asset" -C "$CACHE/src/.unpack" || die "解包 $_asset 失败" ;;
      *.tar.xz)       tar xJf "$CACHE/$_asset" -C "$CACHE/src/.unpack" || die "解包 $_asset 失败" ;;
      *)              die "不认识的压缩格式:$_asset" ;;
    esac
    [ -d "$CACHE/src/.unpack/$_top" ] || die "$_asset 里没有顶层目录 $_top(源码包结构变了?)"
    mv "$CACHE/src/.unpack/$_top" "$_dir"
    rmdir "$CACHE/src/.unpack" 2>/dev/null || true
  fi
  printf '%s\n' "$_dir"
}

# prepare_singbox_tree:下载上游整包源码 → 校验 → 解压,把树写进全局 SRC。
# 用全局而不是 $(...) 返回路径:源码包 sha256 也要留给 BUILD-INFO,
# 走命令替换会丢在子 shell 里(第一版就是这么把 source_sha256 记成空的)。
# 包里是 source-bundle/,go.mod 的五个 replace 已指向内置 third_party/*-patched,解压即可编。
prepare_singbox_tree() {
  [ -n "${SINGBOX_SOURCE_ASSET:-}" ] || die "versions.env 里没写 SINGBOX_SOURCE_ASSET"
  [ -n "${SINGBOX_SOURCE_TOP:-}" ] || die "versions.env 里没写 SINGBOX_SOURCE_TOP"
  [ -n "${SINGBOX_SOURCE_SHA256:-}" ] || die "versions.env 里没写 SINGBOX_SOURCE_SHA256"
  fetch "$SINGBOX_SOURCE_ASSET" "$SINGBOX_SOURCE_SHA256"
  SB_UPSTREAM_SHA="$SINGBOX_SOURCE_SHA256"
  SRC=$(unpack "$SINGBOX_SOURCE_ASSET" "$SINGBOX_SOURCE_TOP")
  [ -f "$SRC/go.mod" ] || die "$SRC 里没有 go.mod(源码包结构变了?)"
}

# reuse_kernel <名字>:缓存里有同一指纹的产物就直接用,返回 0 表示不用编了。
# 拷之前按它自己的 BUILD-INFO 校验 sha256:缓存可能被别的东西写过,
# 也可能在 CI 的 cache 里被截断,校验不过就当没命中。
reuse_kernel() {
  if [ "${OPENBOX_KERNEL_FORCE:-0}" = "1" ]; then return 1; fi
  _fp=$(kernel_fp "$1")
  if [ -z "$_fp" ]; then return 1; fi
  _dir="$OUT_CACHE_ROOT/$1-$_fp"
  [ -s "$_dir/$1" ] || return 1
  [ -f "$_dir/$1.BUILD-INFO.json" ] || return 1
  _want=$(sed -n 's/.*"binary_sha256": *"\([0-9a-f]*\)".*/\1/p' "$_dir/$1.BUILD-INFO.json")
  [ -n "$_want" ] || return 1
  [ "$(sha256_of "$_dir/$1")" = "$_want" ] || return 1
  cp "$_dir/$1" "$OUT/$1" || return 1
  cp "$_dir/$1.BUILD-INFO.json" "$OUT/" || return 1
  chmod 0755 "$OUT/$1"
  info "复用缓存里的 $1(指纹 $_fp),不重编"
  return 0
}

# save_kernel <名字>:把刚编好的产物存进缓存。存不进去只提示,不影响本次发布。
save_kernel() {
  _fp=$(kernel_fp "$1")
  [ -n "$_fp" ] || return 0
  _dir="$OUT_CACHE_ROOT/$1-$_fp"
  mkdir -p "$_dir" 2>/dev/null || return 0
  cp "$OUT/$1" "$_dir/$1" 2>/dev/null || return 0
  cp "$OUT/$1.BUILD-INFO.json" "$_dir/" 2>/dev/null || return 0
  return 0
}

# prepare_mihomo_tree:整包解压。mihomo 包内是 mihomo-<版本>-<修订>/ + deps/ 五个依赖分叉,
# go.mod 的 replace 指向 deps/,解压即可编 —— 包里没有 .patch,也不需要。
prepare_mihomo_tree() {
  [ -n "${MIHOMO_SOURCE_ASSET:-}" ] || die "versions.env 里没写 MIHOMO_SOURCE_ASSET"
  [ -n "${MIHOMO_SOURCE_TOP:-}" ] || die "versions.env 里没写 MIHOMO_SOURCE_TOP"
  [ -n "${MIHOMO_SOURCE_SHA256:-}" ] || die "versions.env 里没写 MIHOMO_SOURCE_SHA256"
  fetch "$MIHOMO_SOURCE_ASSET" "$MIHOMO_SOURCE_SHA256"
  MH_UPSTREAM_SHA="$MIHOMO_SOURCE_SHA256"
  SRC=$(unpack "$MIHOMO_SOURCE_ASSET" "$MIHOMO_SOURCE_TOP")
  [ -f "$SRC/go.mod" ] || die "$SRC 里没有 go.mod(源码包结构变了?)"
  [ -d "$SRC/deps" ] || die "$SRC 里没有 deps/(go.mod 的 replace 指向它,缺了编不过)"
}

# 上游的额外链接参数(release/LDFLAGS):内容是运行时默认值 multipathtcp=0,tlssha1=1 和
# -checklinkname=0(与 badlinkname 标签配套)。不读它,同一份源码编出来的运行时行为就不一样,
# 不只是体积差。
ldflags_extra() {
  [ -f "$1/release/LDFLAGS" ] || die "$1 里没有 release/LDFLAGS(上游用它带运行时默认值)"
  tr -d '\r\n' < "$1/release/LDFLAGS"
}

# 逗号分隔的标签 → JSON 数组字面量
tags_json() {
  _j=""
  for _t in $(printf '%s' "$1" | tr ',' ' '); do
    _j="$_j\"$_t\","
  done
  printf '[%s]' "${_j%,}"
}

# write_build_info <名字> <版本串> <源码资产名> <源码sha256> <标签> <工具链> <额外ldflags> <源码目录>
# 产物旁落一份 BUILD-INFO.json。没有它,以后只能靠体积反推「这个内核带哪些标签、是哪个源码编的」;
# 这次多出来的 34 MB 就是这么被漏掉的。
#
# 源码包本身就是「打好补丁的整树」,所以没有 patchset_sha256 / upstream_ref 这类字段:
# source_repo + source_release + source_asset + source_sha256 唯一确定这棵树,换包就换哈希。
# source_repo 是实际下载处(我们自己的备份 release),upstream_repo 是这份源码对应的作者仓库 ——
# 两个分开记,出问题时才能一眼看出「这个包是从备份拿的,对应作者哪个版本」。
write_build_info() {
  _name=$1
  _ver=$2
  _asset=$3
  _asset_sha=$4
  _tags=$5
  _tc=$6
  _ldf=$7
  _src=$8
  _rel=${KERNEL_SOURCE_BASE##*/download/}
  _bin="$OUT/$_name"
  _sha=$(sha256_of "$_bin")
  _size=$(wc -c < "$_bin" | tr -d ' ')
  _gov=$( ( cd "$_src" && GOTOOLCHAIN="$_tc" go version ) 2>/dev/null || echo unknown )
  cat > "$OUT/$_name.BUILD-INFO.json" <<INFOEOF
{
  "name": "$_name",
  "version": "$_ver",
  "target": "linux-$ARCH",
  "arch": "$ARCH",
  "source": "upstream-source-tarball",
  "source_repo": "${KERNEL_BACKUP_REPO:-}",
  "upstream_repo": "${KERNEL_SOURCE_REPO:-}",
  "source_release": "$_rel",
  "source_asset": "$_asset",
  "source_sha256": "$_asset_sha",
  "fingerprint": "$(kernel_fp "$_name")",
  "build_tags": $(tags_json "$_tags"),
  "go_toolchain": "$_tc",
  "go_version": "$_gov",
  "cgo_enabled": false,
  "trimpath": true,
  "ldflags_extra": "$_ldf",
  "binary_sha256": "$_sha",
  "binary_size": $_size,
  "built_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
}
INFOEOF
  info "BUILD-INFO: $OUT/$_name.BUILD-INFO.json"
}

build_singbox() {
  if reuse_kernel sing-box; then
    # 复用的必然是**目标架构**的产物。而规则库那一步(build-geodata.sh)要拿一个
    # 「本机能跑」的 sing-box 去跑 `rule-set compile`:
    #   - amd64 任务:x86 runner 直接跑得动那份 amd64 二进制,不需要源码;
    #   - arm64 任务:那份 arm64 二进制在 x86 runner 上 exec format error,脚本会退到
    #     「用内核源码现编一个本机的」——可缓存命中时源码根本没解包,于是直接 die
    #     「找不到可执行的 sing-box,也没有可用的内核源码」。
    # 表现就是同一份代码 amd64 绿、arm64 红,唯一差异是「这份二进制能不能在这台机器上执行」。
    # 所以这里试跑一次(不是看权限位),跑不了就把源码解出来:只解包、不编译,
    # 把「编一个本机版」留给规则库那一步(它编一次就缓存到 geodata 缓存目录里复用)。
    if ! "$OUT/sing-box" version >/dev/null 2>&1; then
      info "复用的 sing-box($ARCH)在这台机器上跑不了,解一份源码给规则库编译用"
      prepare_singbox_tree
    fi
    return 0
  fi
  [ -n "${SINGBOX_BUILD_TAGS:-}" ] || die "versions.env 里没写 SINGBOX_BUILD_TAGS"
  prepare_singbox_tree
  [ -f "$SRC/go.mod" ] || die "$SRC 里没有 go.mod"
  # 标签不读源码包的 DEFAULT_BUILD_TAGS_OTHERS:那是 sing-box 全平台发布用的全量清单,
  # 会多编 acme / tailscale / openvpn 等八项,体积从 44.3 MiB 顶到 75 MiB 量级。
  _ldf=$(ldflags_extra "$SRC")
  info "编 sing-box $SINGBOX_BUILD_VERSION($ARCH,$SINGBOX_GO_TOOLCHAIN,源码 $SINGBOX_SOURCE_ASSET)"
  (
    cd "$SRC" || exit 1
    export CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" GOTOOLCHAIN="$SINGBOX_GO_TOOLCHAIN"
    # 指令集按目标架构注入,两个都设会被 go 忽略一个,但别让 go version -m 的输出和断言对不上
    if [ "$ARCH" = amd64 ]; then export GOAMD64="${GOAMD64_LEVEL:-v1}"; else export GOARM64="${GOARM64_LEVEL:-v8.0}"; fi
    # -buildvcs=false 不是可选项:解压目录一旦落在 git 仓库里(本地构建常见),
    # Go 会把 vcs.revision / vcs.modified 嵌进二进制,同一份源码换个目录编出来就换了哈希。
    # 上游产物里没有这段,加上它才能和上游逐字节一致。
    go build -buildvcs=false -trimpath -tags "$SINGBOX_BUILD_TAGS" \
      -ldflags "-X 'github.com/sagernet/sing-box/constant.Version=$SINGBOX_BUILD_VERSION' $_ldf -s -w -buildid=" \
      -o "$OUT/sing-box" ./cmd/sing-box
  ) || die "sing-box 编译失败"
  [ -s "$OUT/sing-box" ] || die "没有产出 $OUT/sing-box"
  chmod 0755 "$OUT/sing-box"
  write_build_info sing-box "$SINGBOX_BUILD_VERSION" "$SINGBOX_SOURCE_ASSET" \
    "${SB_UPSTREAM_SHA:-}" "$SINGBOX_BUILD_TAGS" "$SINGBOX_GO_TOOLCHAIN" "$_ldf" "$SRC"
  save_kernel sing-box
}

build_mihomo() {
  if reuse_kernel mihomo; then return 0; fi
  [ -n "${MIHOMO_BUILD_TAGS:-}" ] || die "versions.env 里没写 MIHOMO_BUILD_TAGS"
  prepare_mihomo_tree
  [ -f "$SRC/go.mod" ] || die "$SRC 里没有 go.mod"
  info "编 Mihomo $MIHOMO_BUILD_VERSION($ARCH,$MIHOMO_GO_TOOLCHAIN,源码 $MIHOMO_SOURCE_ASSET)"
  # 与 mihomo 自己的 Makefile 一致:-tags with_gvisor,版本走 constant 包的 -X。
  #
  # 不写 BuildTime:上游的 mihomo 里没有构建时间(只有 2006-01-02T15:04:05Z 这个
  # 格式模板),传了反而有两个坏处 —— 每次构建哈希都不同(规则库单独升级时没法靠 SHA256
  # 判断内核层有没有被触动),而且跟上游不再逐字节相同。实测:同源码 + 同标签 + 同工具链 +
  # -trimpath -buildid= -buildvcs=false + 不写 BuildTime,编出来的 linux/amd64 与上游 sha256 完全一致。
  (
    cd "$SRC" || exit 1
    export CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" GOTOOLCHAIN="$MIHOMO_GO_TOOLCHAIN"
    if [ "$ARCH" = amd64 ]; then export GOAMD64="${GOAMD64_LEVEL:-v1}"; else export GOARM64="${GOARM64_LEVEL:-v8.0}"; fi
    go build -buildvcs=false -tags "$MIHOMO_BUILD_TAGS" -trimpath \
      -ldflags "-X 'github.com/metacubex/mihomo/constant.Version=$MIHOMO_BUILD_VERSION' -w -s -buildid=" \
      -o "$OUT/mihomo" .
  ) || die "Mihomo 编译失败"
  [ -s "$OUT/mihomo" ] || die "没有产出 $OUT/mihomo"
  chmod 0755 "$OUT/mihomo"
  write_build_info mihomo "$MIHOMO_BUILD_VERSION" "$MIHOMO_SOURCE_ASSET" \
    "${MH_UPSTREAM_SHA:-}" "$MIHOMO_BUILD_TAGS" "$MIHOMO_GO_TOOLCHAIN" "" "$SRC"
  save_kernel mihomo
}

case "$WHICH" in
  sing-box) build_singbox ;;
  mihomo) build_mihomo ;;
  all) build_singbox; build_mihomo ;;
esac

info "完成:$OUT"
