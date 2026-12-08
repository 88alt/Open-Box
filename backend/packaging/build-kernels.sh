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
# 缓存键用「上游基准的哈希/提交号」而不是版本串:v0.1.482 → v0.1.484 时补丁源码包**同名但
# 内容变了**,按版本串做键会一直用旧的那份。现在基准是官方 tarball,键取它的 sha256;
# 跟随时取提交号(上游不给 tarball 哈希,但提交号唯一)。
_sb_key=$(printf '%s' "${SINGBOX_UPSTREAM_COMMIT:-${SINGBOX_UPSTREAM_SHA256:-$SINGBOX_VERSION}}" | cut -c1-12)
_mh_key=$(printf '%s' "${MIHOMO_UPSTREAM_COMMIT:-${MIHOMO_UPSTREAM_SHA256:-$MIHOMO_VERSION}}" | cut -c1-12)
CACHE="${OPENBOX_KERNEL_CACHE:-$TMPBASE/openbox-kernels/$_sb_key-$_mh_key}"
mkdir -p "$CACHE"
CACHE=$(CDPATH= cd -- "$CACHE" && pwd)

# 产物缓存(规范第六节第 7 步):标识是「上游提交号或基准 sha256 + 补丁集 + 标签 + 参数 +
# Go 版本 + 架构」的哈希,算法在 kernel-fingerprint.sh 里,工作流用它当 actions/cache 的 key。
# **两个内核各算各的**:sing-box 升一个补丁不该让 mihomo 跟着重编(第八节层间隔离)。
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

# fetch_official <完整 URL> <目标文件> <期望 sha256 或空>:取官方源码 tarball。
# 不复用 fetch():fetch 拼的是 KERNEL_SOURCE_BASE(我们自己 release 的资产),
# 官方源码在 codeload 上,两套地址不能混。期望值为空时只算不核(跟随最新时上游不给哈希)。
fetch_official() {
  _url=$1; _file=$2; _want=$3
  if [ ! -f "$_file" ]; then
    info "下载官方源码 $_url"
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
  if [ -n "$_want" ] && [ "$_got" != "$_want" ]; then
    rm -f "$_file"
    die "$_file 的 sha256 是 $_got,versions.env 写的是 $_want(已删掉,请核对来源)"
  fi
  printf '%s' "$_got"
}

# prepare_singbox_tree:官方 tarball + 补丁集,套完把源码树写进全局 SRC。
# 用全局而不是 $(...) 返回路径:下载算出来的 tarball sha256 也要留给 BUILD-INFO,
# 走命令替换会丢在子 shell 里(第一版就是这么把 source_sha256 记成空的)。
# 补丁顺序在 patches/sing-box/prepare-source.sh 里(60 个 .patch + 一百多个新 .go +
# 五个依赖库的分叉),照抄一遍没有意义,直接 source 它,只从外面覆盖「基准版本/哈希」。
# 套不上就是套不上:按规范第九节停下,不修补丁绕过。
prepare_singbox_tree() {
  _ver=${SINGBOX_UPSTREAM_VERSION:-$SINGBOX_VERSION}
  _pdir="$HERE/${SINGBOX_PATCHSET_DIR:-patches/sing-box}"
  [ -d "$_pdir" ] || die "没有补丁集目录 $_pdir(不能再退回打好的整包源码,见规范第三节)"
  [ -f "$_pdir/prepare-source.sh" ] || die "$_pdir 里没有 prepare-source.sh"
  # 钉住的版本核官方哈希;跟随最新时上游不给哈希,只记录实际值(进 BUILD-INFO)
  _want=""
  [ "$_ver" = "$SINGBOX_VERSION" ] && _want="${SINGBOX_UPSTREAM_SHA256:-}"
  _tarball="$CACHE/sing-box-v$_ver.tar.gz"
  _sha=$(fetch_official "$SINGBOX_TARBALL_BASE/refs/tags/v$_ver" "$_tarball" "$_want")

  _ps=$(sh "$HERE/kernel-fingerprint.sh" "$ARCH" --patchset sing-box 2>/dev/null || true)
  _tree="$CACHE/patched/sing-box-v$_ver-${_ps:-nops}"
  if [ ! -d "$_tree" ]; then
    info "套补丁:sing-box v$_ver($(ls "$_pdir"/*.patch 2>/dev/null | wc -l | tr -d ' ') 个补丁)"
    _work=$(mktemp -d "${TMPBASE%/}/openbox-sbpatch.XXXXXX")
    (
      cd "$_work" || exit 1
      . "$_pdir/versions.sh"
      # 这两个变量决定 prepare-source.sh 取哪个标签、核哪个哈希。跟随最新时它们都不是
      # versions.sh 里钉的值,所以在 source 之后覆盖,不改上游脚本本身。
      SINGBOX_UPSTREAM_VERSION="$_ver"
      SINGBOX_SOURCE_SHA256="$_sha"
      export SINGBOX_UPSTREAM_VERSION SINGBOX_SOURCE_SHA256
      hotfix_dir="$_pdir"
      hotfix_go=$(command -v go)
      OPENBOX_SINGBOX_SOURCE_ARCHIVE="$_tarball"
      export OPENBOX_SINGBOX_SOURCE_ARCHIVE
      # stdout 让给下面的路径:prepare-source.sh 的日志一律走 stderr
      . "$_pdir/prepare-source.sh" 1>&2 || exit 1
      printf '%s' "$hotfix_src"
    ) > "$_work/.tree" || die "sing-box 补丁集套用失败(补丁打不上/编不过就是这里,按第九节停下由人处理)"
    _src_tmp=$(cat "$_work/.tree")
    [ -d "$_src_tmp" ] || die "prepare-source.sh 没给出源码树路径"
    mkdir -p "$CACHE/patched"
    rm -rf "$_tree"
    mv "$_src_tmp" "$_tree" || die "把补丁后的源码树挪到 $_tree 失败"
    rm -rf "$_work"
  else
    info "复用已套补丁的源码树($_tree)"
  fi
  SB_UPSTREAM_SHA=$_sha
  SRC=$_tree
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

# prepare_mihomo_tree:官方 tarball + 补丁集(按修订拆的 11 个)+ deps/ 分叉,套完把树写进全局 SRC。
# 上游不发补丁,只发改好的整树;补丁集是我们按相邻修订反推的,见 patches/mihomo/README.md。
# 补丁打不上就停(第九节):说明上游改了我们也改过的地方,要人看一眼,不能自动跳过。
prepare_mihomo_tree() {
  _ref=${MIHOMO_UPSTREAM_REF:-$MIHOMO_VERSION}
  _pdir="$HERE/${MIHOMO_PATCHSET_DIR:-patches/mihomo}"
  [ -d "$_pdir" ] || die "没有补丁集目录 $_pdir"
  [ -n "$(ls "$_pdir"/*.patch 2>/dev/null | head -n 1)" ] || die "$_pdir 里没有 .patch"
  [ -d "$_pdir/deps" ] || die "$_pdir 里没有 deps/(go.mod 的 replace 指向它,缺了编不过)"
  case "$_ref" in
    v[0-9]*) _url="$MIHOMO_TARBALL_BASE/refs/tags/$_ref" ;;
    *)       _url="$MIHOMO_TARBALL_BASE/$_ref" ;;
  esac
  # 钉住的标签核官方哈希;跟随最新时基准是提交号,上游不给 tarball 哈希,只记录实际值
  _want=""
  [ "$_ref" = "$MIHOMO_VERSION" ] && _want="${MIHOMO_UPSTREAM_SHA256:-}"
  _tarball="$CACHE/mihomo-$_ref.tar.gz"
  _sha=$(fetch_official "$_url" "$_tarball" "$_want")

  _ps=$(sh "$HERE/kernel-fingerprint.sh" "$ARCH" --patchset mihomo 2>/dev/null || true)
  _tree="$CACHE/patched/mihomo-$_ref-${_ps:-nops}"
  if [ ! -d "$_tree" ]; then
    info "套补丁:Mihomo $_ref($(ls "$_pdir"/*.patch | wc -l | tr -d ' ') 个补丁 + deps/)"
    _work=$(mktemp -d "${TMPBASE%/}/openbox-mhpatch.XXXXXX")
    tar xzf "$_tarball" -C "$_work" || die "解包 $_tarball 失败"
    _top=$(find "$_work" -mindepth 1 -maxdepth 1 -type d | head -n 1)
    [ -n "$_top" ] || die "$_tarball 里没有顶层目录"
    for _p in "$_pdir"/*.patch; do
      if ! patch -p1 -d "$_top" --no-backup-if-mismatch < "$_p" > "$_work/patch.log" 2>&1; then
        tail -20 "$_work/patch.log" >&2
        die "补丁 $(basename "$_p") 打不上(基准 $_ref)。按第九节停下,由人把补丁对齐到新上游,不绕过。"
      fi
    done
    cp -R "$_pdir/deps" "$_top/deps" || die "拷 deps/ 失败"
    mkdir -p "$CACHE/patched"
    rm -rf "$_tree"
    mv "$_top" "$_tree" || die "把补丁后的源码树挪到 $_tree 失败"
    rm -rf "$_work"
  else
    info "复用已套补丁的源码树($_tree)"
  fi
  MH_UPSTREAM_SHA=$_sha
  SRC=$_tree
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

# write_build_info <名字> <版本串> <源码来源> <源码sha256> <标签> <工具链> <额外ldflags> <源码目录> <上游 ref> [上游提交号]
# 产物旁落一份 BUILD-INFO.json。没有它,以后只能靠体积反推「这个内核带哪些标签、是哪个源码编的」;
# 这次多出来的 34 MB 就是这么被漏掉的。
#
# upstream_ref 是补丁集套用的上游标签(如 v1.14.4)或提交号;跟随时它与 upstream_commit 都指向
# 真实提交,钉住时 upstream_commit 为空、靠 ref + patchset_sha256 区分内容。
write_build_info() {
  _name=$1
  _ver=$2
  _asset=$3
  _asset_sha=$4
  _tags=$5
  _tc=$6
  _ldf=$7
  _src=$8
  _ref=${9:-}
  _upstream=${10:-}
  _source=pinned
  [ -n "$_ref" ] && _source=upstream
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
  "upstream_ref": "$_ref",
  "upstream_commit": "$_upstream",
  "patchset_sha256": "${_ps:-}",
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
  if reuse_kernel sing-box; then return 0; fi
  [ -n "${SINGBOX_BUILD_TAGS:-}" ] || die "versions.env 里没写 SINGBOX_BUILD_TAGS"
  prepare_singbox_tree
  [ -f "$SRC/go.mod" ] || die "$SRC 里没有 go.mod"
  # 标签不读源码包的 DEFAULT_BUILD_TAGS_OTHERS:那是 sing-box 全平台发布用的全量清单,
  # 会多编 acme / tailscale / openvpn 等八项,体积从 44.3 MiB 顶到 75 MiB 量级。
  _ldf=$(ldflags_extra "$SRC")
  info "编 sing-box $SINGBOX_BUILD_VERSION($ARCH,$SINGBOX_GO_TOOLCHAIN,基准 v${SINGBOX_UPSTREAM_VERSION:-$SINGBOX_VERSION})"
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
  write_build_info sing-box "$SINGBOX_BUILD_VERSION" "SagerNet/sing-box@v${SINGBOX_UPSTREAM_VERSION:-$SINGBOX_VERSION}" \
    "${SB_UPSTREAM_SHA:-}" "$SINGBOX_BUILD_TAGS" "$SINGBOX_GO_TOOLCHAIN" "$_ldf" "$SRC" \
    "v${SINGBOX_UPSTREAM_VERSION:-$SINGBOX_VERSION}" "${SINGBOX_UPSTREAM_COMMIT:-}"
  save_kernel sing-box
}

build_mihomo() {
  if reuse_kernel mihomo; then return 0; fi
  [ -n "${MIHOMO_BUILD_TAGS:-}" ] || die "versions.env 里没写 MIHOMO_BUILD_TAGS"
  prepare_mihomo_tree
  [ -f "$SRC/go.mod" ] || die "$SRC 里没有 go.mod"
  info "编 Mihomo $MIHOMO_BUILD_VERSION($ARCH,$MIHOMO_GO_TOOLCHAIN,基准 ${MIHOMO_UPSTREAM_REF:-$MIHOMO_VERSION})"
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
  write_build_info mihomo "$MIHOMO_BUILD_VERSION" "MetaCubeX/mihomo@${MIHOMO_UPSTREAM_REF:-$MIHOMO_VERSION}" \
    "${MH_UPSTREAM_SHA:-}" "$MIHOMO_BUILD_TAGS" "$MIHOMO_GO_TOOLCHAIN" "" "$SRC" \
    "${MIHOMO_UPSTREAM_REF:-$MIHOMO_VERSION}" "${MIHOMO_UPSTREAM_COMMIT:-}"
  save_kernel mihomo
}

case "$WHICH" in
  sing-box) build_singbox ;;
  mihomo) build_mihomo ;;
  all) build_singbox; build_mihomo ;;
esac

info "完成:$OUT"
