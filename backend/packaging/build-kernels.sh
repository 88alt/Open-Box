#!/bin/sh
# 从 versions.env 钉住的「补丁源码」编两个内核(双内核第 7 步 / M6 第六节 c)。
#
# 用法: sh backend/packaging/build-kernels.sh <amd64|arm64> <outdir> [sing-box|mihomo|all]
# 产出: <outdir>/sing-box、<outdir>/mihomo,都是 linux 静态二进制(CGO_ENABLED=0)。
#
# 为什么自己编:发布包里的内核必须是打过 open-box 补丁的那份(sing-box 的 node_score_weights / bandwidth /
# openbox-* 字段、Mihomo 的 openbox-* 补丁键),官方二进制没有这些,配置会起不来或功能不全。
# 上游把补丁源码作为 release 资产公开,所以这里下载源码自己编,不碰闭源产物。
#
# 缓存:源码包与解包结果放 ${OPENBOX_KERNEL_CACHE:-$TMPDIR/openbox-kernels/<两个源码包的 sha256 前 12 位>},
# 同一台机器上重复构建不会重新下载。校验和每次都核,缓存命中也要核。
# 缓存键用 sha256 而不是版本串:v0.1.482 → v0.1.484 时 sing-box 的补丁源码包**同名但内容变了**
# (版本串还是 1.14.4-openbox-60),按版本串做键会一直用旧的那份,然后在校验和上失败。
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

mkdir -p "$2"
OUT=$(CDPATH= cd -- "$2" && pwd)

TMPBASE="${TMPDIR:-/tmp}"
_sb_key=$(printf '%s' "$SINGBOX_SOURCE_SHA256" | cut -c1-12)
_mh_key=$(printf '%s' "$MIHOMO_SOURCE_SHA256" | cut -c1-12)
CACHE="${OPENBOX_KERNEL_CACHE:-$TMPBASE/openbox-kernels/$_sb_key-$_mh_key}"
mkdir -p "$CACHE"
CACHE=$(CDPATH= cd -- "$CACHE" && pwd)

# 产物缓存(规范第六节第 7 步):标识是「上游提交号或源码 sha256 + 补丁集 + 标签 + 参数 +
# Go 版本 + 架构」的哈希,算法在 kernel-fingerprint.sh 里,工作流用它当 actions/cache 的 key。
# 指纹一样就直接拷上次的二进制,不重编 —— 规则库单独升级时内核层不该被触动,
# 否则同一份源码每次编出来的哈希都不同,「内核没变」这件事没法验证。
FP=$(sh "$HERE/kernel-fingerprint.sh" "$ARCH" 2>/dev/null) || FP=""
OUT_CACHE="${OPENBOX_KERNEL_OUT_CACHE:-$CACHE/out}/${FP:-no-fp}"
if [ -n "$FP" ]; then
  info "内核指纹 $FP($ARCH)"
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

# reuse_kernel <名字>:缓存里有同一指纹的产物就直接用,返回 0 表示不用编了。
# 拷之前按它自己的 BUILD-INFO 校验 sha256:缓存可能被别的东西写过,
# 也可能在 CI 的 cache 里被截断,校验不过就当没命中。
reuse_kernel() {
  if [ "${OPENBOX_KERNEL_FORCE:-0}" = "1" ]; then return 1; fi
  if [ -z "$FP" ]; then return 1; fi
  [ -s "$OUT_CACHE/$1" ] || return 1
  [ -f "$OUT_CACHE/$1.BUILD-INFO.json" ] || return 1
  _want=$(sed -n 's/.*"binary_sha256": *"\([0-9a-f]*\)".*/\1/p' "$OUT_CACHE/$1.BUILD-INFO.json")
  [ -n "$_want" ] || return 1
  [ "$(sha256_of "$OUT_CACHE/$1")" = "$_want" ] || return 1
  cp "$OUT_CACHE/$1" "$OUT/$1" || return 1
  cp "$OUT_CACHE/$1.BUILD-INFO.json" "$OUT/" || return 1
  chmod 0755 "$OUT/$1"
  info "复用缓存里的 $1(指纹 $FP),不重编"
  return 0
}

# save_kernel <名字>:把刚编好的产物存进缓存。存不进去只提示,不影响本次发布。
save_kernel() {
  [ -n "$FP" ] || return 0
  mkdir -p "$OUT_CACHE" 2>/dev/null || return 0
  cp "$OUT/$1" "$OUT_CACHE/$1" 2>/dev/null || return 0
  cp "$OUT/$1.BUILD-INFO.json" "$OUT_CACHE/" 2>/dev/null || return 0
  return 0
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

# write_build_info <名字> <版本串> <源码资产名> <源码sha256> <标签> <工具链> <额外ldflags> <源码目录> <上游提交号>
# 产物旁落一份 BUILD-INFO.json。没有它,以后只能靠体积反推「这个内核带哪些标签、是哪个源码编的」;
# 这次多出来的 34 MB 就是这么被漏掉的。
#
# upstream_commit 现在为空:手上是上游打好的整包源码,没有独立的上游提交号。
# 补丁集导出、KERNEL_TRACK_UPSTREAM=1 之后,这里记的是真正的上游提交号,
# 在那之前靠 source_sha256 与 fingerprint 区分内容。
write_build_info() {
  _name=$1
  _ver=$2
  _asset=$3
  _asset_sha=$4
  _tags=$5
  _tc=$6
  _ldf=$7
  _src=$8
  _upstream=${9:-}
  _source=pinned
  [ -n "$_upstream" ] && _source=upstream
  case "$_name" in
    sing-box) _ps=$(sh "$HERE/kernel-fingerprint.sh" "$ARCH" --patchset sing-box 2>/dev/null || true) ;;
    *)        _ps=$(sh "$HERE/kernel-fingerprint.sh" "$ARCH" --patchset mihomo 2>/dev/null || true) ;;
  esac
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
  "source": "$_source",
  "source_asset": "$_asset",
  "source_sha256": "$_asset_sha",
  "upstream_commit": "$_upstream",
  "patchset_sha256": "${_ps:-}",
  "fingerprint": "$FP",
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
  if reuse_kernel sing-box; then return 0; fi
  fetch "$SINGBOX_SOURCE_ASSET" "$SINGBOX_SOURCE_SHA256"
  SRC=$(unpack "$SINGBOX_SOURCE_ASSET" "$SINGBOX_SOURCE_DIR")
  [ -f "$SRC/go.mod" ] || die "$SRC 里没有 go.mod"
  [ -n "${SINGBOX_BUILD_TAGS:-}" ] || die "versions.env 里没写 SINGBOX_BUILD_TAGS"
  # 标签不读源码包的 DEFAULT_BUILD_TAGS_OTHERS:那是 sing-box 全平台发布用的全量清单,
  # 会多编 acme / tailscale / openvpn 等八项,体积从 44.3 MiB 顶到 75 MiB 量级。
  _ldf=$(ldflags_extra "$SRC")
  info "编 sing-box $SINGBOX_BUILD_VERSION($ARCH,$SINGBOX_GO_TOOLCHAIN)"
  (
    cd "$SRC" || exit 1
    export CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" GOTOOLCHAIN="$SINGBOX_GO_TOOLCHAIN"
    # 指令集按目标架构注入,两个都设会被 go 忽略一个,但别让 go version -m 的输出和断言对不上
    if [ "$ARCH" = amd64 ]; then export GOAMD64="${GOAMD64_LEVEL:-v1}"; else export GOARM64="${GOARM64_LEVEL:-v8.0}"; fi
    go build -trimpath -tags "$SINGBOX_BUILD_TAGS" \
      -ldflags "-X 'github.com/sagernet/sing-box/constant.Version=$SINGBOX_BUILD_VERSION' $_ldf -s -w -buildid=" \
      -o "$OUT/sing-box" ./cmd/sing-box
  ) || die "sing-box 编译失败"
  [ -s "$OUT/sing-box" ] || die "没有产出 $OUT/sing-box"
  chmod 0755 "$OUT/sing-box"
  write_build_info sing-box "$SINGBOX_BUILD_VERSION" "$SINGBOX_SOURCE_ASSET" "$SINGBOX_SOURCE_SHA256" \
    "$SINGBOX_BUILD_TAGS" "$SINGBOX_GO_TOOLCHAIN" "$_ldf" "$SRC" "${SINGBOX_UPSTREAM_COMMIT:-}"
  save_kernel sing-box
}

build_mihomo() {
  if reuse_kernel mihomo; then return 0; fi
  fetch "$MIHOMO_SOURCE_ASSET" "$MIHOMO_SOURCE_SHA256"
  SRC=$(unpack "$MIHOMO_SOURCE_ASSET" "$MIHOMO_SOURCE_DIR")
  [ -f "$SRC/go.mod" ] || die "$SRC 里没有 go.mod"
  [ -n "${MIHOMO_BUILD_TAGS:-}" ] || die "versions.env 里没写 MIHOMO_BUILD_TAGS"
  info "编 Mihomo $MIHOMO_BUILD_VERSION($ARCH,$MIHOMO_GO_TOOLCHAIN)"
  # 与 mihomo 自己的 Makefile 一致:-tags with_gvisor,版本走 constant 包的 -X。
  #
  # 不写 BuildTime:上游 v0.1.500 的 mihomo 里没有构建时间(只有 2006-01-02T15:04:05Z 这个
  # 格式模板),传了反而有两个坏处 —— 每次构建哈希都不同(规则库单独升级时没法靠 SHA256
  # 判断内核层有没有被触动),而且跟上游不再逐字节相同。实测:同源码 + 同标签 + 同工具链 +
  # -trimpath -buildid= + 不写 BuildTime,编出来的 linux/amd64 与上游 sha256 完全一致。
  (
    cd "$SRC" || exit 1
    export CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" GOTOOLCHAIN="$MIHOMO_GO_TOOLCHAIN"
    if [ "$ARCH" = amd64 ]; then export GOAMD64="${GOAMD64_LEVEL:-v1}"; else export GOARM64="${GOARM64_LEVEL:-v8.0}"; fi
    go build -tags "$MIHOMO_BUILD_TAGS" -trimpath \
      -ldflags "-X 'github.com/metacubex/mihomo/constant.Version=$MIHOMO_BUILD_VERSION' -w -s -buildid=" \
      -o "$OUT/mihomo" .
  ) || die "Mihomo 编译失败"
  [ -s "$OUT/mihomo" ] || die "没有产出 $OUT/mihomo"
  chmod 0755 "$OUT/mihomo"
  write_build_info mihomo "$MIHOMO_BUILD_VERSION" "$MIHOMO_SOURCE_ASSET" "$MIHOMO_SOURCE_SHA256" \
    "$MIHOMO_BUILD_TAGS" "$MIHOMO_GO_TOOLCHAIN" "" "$SRC" "${MIHOMO_UPSTREAM_COMMIT:-}"
  save_kernel mihomo
}

case "$WHICH" in
  sing-box) build_singbox ;;
  mihomo) build_mihomo ;;
  all) build_singbox; build_mihomo ;;
esac

info "完成:$OUT"
