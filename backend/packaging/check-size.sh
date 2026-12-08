#!/bin/sh
# 发布前门禁:体积(按字节) + 内核构建标签 + BUILD-INFO 自洽(M6 第四节、第五节)。
#
# 用法: sh backend/packaging/check-size.sh <amd64|arm64> <包.tar.gz>
# 阈值在 size-baseline.json(字节),标签在 versions.env。
#
# 为什么单独成脚本而不是内联进工作流:内联的一大段 python 既难改,也没法在本地复现,
# 出问题只能等 CI 跑完才知道是哪一项超了。
set -eu

die() { echo "[check-size] 错误:$*" >&2; exit 1; }
info() { echo "[check-size] $*" >&2; }

[ "$#" -eq 2 ] || die "用法: $0 <amd64|arm64> <包.tar.gz>"
ARCH=$1
PKG=$2
case "$ARCH" in
  amd64|arm64) ;;
  *) die "架构只认 amd64 / arm64,得到:$ARCH" ;;
esac
[ -f "$PKG" ] || die "找不到安装包:$PKG"
# 后面要进临时目录里解包,先把包路径定成绝对的(工作流传的是相对路径 pkg/xxx.tar.gz)
PKG=$(CDPATH= cd -- "$(dirname -- "$PKG")" && pwd)/$(basename -- "$PKG")

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=/dev/null
. "$HERE/versions.env"

command -v python3 >/dev/null 2>&1 || die "需要 python3(解析 size-baseline.json 与包内文件)"
command -v go >/dev/null 2>&1 || die "需要 go(读内核的构建标签)"

python3 "$HERE/check-size.py" "$ARCH" "$PKG" "$HERE/size-baseline.json"

# 标签断言:只限体积会漏掉「编残变小」。逐字比对,顺序也要一致(go build 按传入顺序记录)。
_tmp=$(mktemp -d)
trap 'rm -rf "$_tmp" 2>/dev/null || true' EXIT INT TERM

# 取包内路径:我们的包是扁平的(bin/sing-box),老版本套过一层 openbox-<版本>-linux-<架构>/,
# 两种都认。不用 tar --wildcards:MSYS / bsdtar 上行为不一致,而且同名文件会取错。
_pick() {
  _p=$(tar -tzf "$PKG" | grep -x "bin/$1" | head -n 1)
  if [ -z "$_p" ]; then
    _p=$(tar -tzf "$PKG" | grep -E "(^|/)bin/$1\$" | awk '{print length, $0}' | sort -n | head -n 1 | cut -d' ' -f2-)
  fi
  printf '%s' "$_p"
}
_sb_path=$(_pick sing-box)
_mh_path=$(_pick mihomo)
[ -n "$_sb_path" ] || die "包里没有 bin/sing-box"
[ -n "$_mh_path" ] || die "包里没有 bin/mihomo"
tar -xzf "$PKG" -C "$_tmp" "$_sb_path" "$_mh_path" 2>/dev/null \
  || ( cd "$_tmp" && tar -xzf "$PKG" "$_sb_path" "$_mh_path" ) \
  || die "从包里取内核失败(包结构变了?)"
_sb="$_tmp/$_sb_path"
_mh="$_tmp/$_mh_path"

go version -m "$_sb" | grep -F -- "-tags=$SINGBOX_BUILD_TAGS" >/dev/null \
  || die "sing-box 的构建标签与 versions.env 不一致(应为 -tags=$SINGBOX_BUILD_TAGS)"
go version -m "$_mh" | grep -F -- "-tags=$MIHOMO_BUILD_TAGS" >/dev/null \
  || die "mihomo 的构建标签与 versions.env 不一致(应为 -tags=$MIHOMO_BUILD_TAGS)"

info "体积与标签门禁通过($ARCH)"
