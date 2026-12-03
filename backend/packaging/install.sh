#!/bin/sh
# Open-Box 安装 / 升级脚本(自研后端)。设计见 backend/docs/M6.md 第五节。
#
# 用法:
#   curl -fsSL .../install.sh | sh
#   sh install.sh [--version vX] [--mirror <前缀>] [--file <本地包>] [--port <端口>]
#                 [--force] [--no-start] [--root <假根目录>]
#
# 做什么:认平台与架构 → 取安装包 → 校验(SHA256SUMS + 逐文件对 manifest)→ 查冲突 →
# 放文件 → 写服务脚本 → 启用并只启动后端。
#
# 不做什么:不启动内核、不接管 DNS、不改防火墙——这些都要用户在面板里点了才发生(M6 第五节第 6 条)。
#
# 幂等:重复运行是「升级式覆盖」——二进制、前端、规则库、服务脚本覆盖;数据目录与配置目录**一律不动**。
#
# --root 只给测试用(假根目录):所有路径都前缀到它,服务管理器的调用全部跳过。
set -eu

PROG=install.sh
die() { echo "[$PROG] 错误:$*" >&2; exit 1; }
info() { echo "[$PROG] $*" >&2; }
warn() { echo "[$PROG] 注意:$*" >&2; }

ROOT=/
VERSION=""
MIRROR=""
FILE=""
PORT=""
FORCE=0
START=1
REPO_SLUG=timeflysoon/Open-Box

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version) [ "$#" -ge 2 ] || die "--version 后面要跟版本号"; VERSION=$2; shift 2 ;;
    --mirror) [ "$#" -ge 2 ] || die "--mirror 后面要跟前缀"; MIRROR=$2; shift 2 ;;
    --file) [ "$#" -ge 2 ] || die "--file 后面要跟路径"; FILE=$2; shift 2 ;;
    --port) [ "$#" -ge 2 ] || die "--port 后面要跟端口"; PORT=$2; shift 2 ;;
    --root) [ "$#" -ge 2 ] || die "--root 后面要跟目录"; ROOT=$2; shift 2 ;;
    --force) FORCE=1; shift ;;
    --no-start) START=0; shift ;;
    -h|--help) sed -n '2,20p' "$0" 2>/dev/null || true; exit 0 ;;
    *) die "不认识的参数:$1" ;;
  esac
done

case "$ROOT" in
  */) ROOT=${ROOT%/} ;;
esac
[ -z "$ROOT" ] && ROOT=/
# p <绝对路径>:前缀假根目录
p() { printf '%s%s' "$ROOT" "$1"; }

REAL_ROOT=0
[ "$ROOT" = / ] && REAL_ROOT=1

# ---------- 1. 平台与架构 ----------

if [ -f "$(p /etc/openwrt_release)" ]; then
  PLATFORM=openwrt
elif [ -f "$(p /etc/os-release)" ] && grep -qiE '^(ID|ID_LIKE)=.*(debian|ubuntu)' "$(p /etc/os-release)"; then
  PLATFORM=debian
else
  die "只支持 OpenWrt 与 Debian / Ubuntu(没找到 /etc/openwrt_release,os-release 里也不是 debian 系)"
fi

MACHINE=$(uname -m)
case "$MACHINE" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) die "不支持的架构:$MACHINE(只支持 x86_64 / aarch64)" ;;
esac

info "平台 $PLATFORM,架构 $ARCH"

# ---------- 工具 ----------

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

# fetch <url> <目标文件>
fetch() {
  _url=$1
  _dest=$2
  [ -n "$MIRROR" ] && _url="$MIRROR$_url"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 3 --connect-timeout 20 -o "$_dest" "$_url" || die "下载失败:$_url"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$_dest" "$_url" || die "下载失败:$_url"
  else
    die "找不到 curl / wget,没法下载 $_url"
  fi
}

TMP=$(mktemp -d 2>/dev/null || mktemp -d -t openbox-install)
# 统一成 POSIX 路径:MSYS / Cygwin 上 mktemp 会给出 C://... 混着正斜杠,后面拼给 tar 会打不开
TMP=$(cd "$TMP" && pwd)
cleanup_tmp() { ( cd "$TMP" && rm -rf ./* ) 2>/dev/null || true; rmdir "$TMP" 2>/dev/null || true; }
trap cleanup_tmp EXIT INT TERM

# ---------- 2. 取安装包 ----------

if [ -n "$FILE" ]; then
  [ -f "$FILE" ] || die "找不到安装包:$FILE"
  TARBALL=$FILE
  info "用本地安装包:$TARBALL"
  if [ -f "$FILE.sha256" ]; then
    WANT=$(cut -d' ' -f1 "$FILE.sha256")
    GOT=$(sha256_of "$TARBALL")
    [ "$WANT" = "$GOT" ] || die "校验和不符:$GOT,应为 $WANT"
  else
    info "没有 $FILE.sha256,跳过压缩包整体校验(解包后仍逐文件核对 manifest)"
  fi
  TAG=""
else
  if [ -z "$VERSION" ]; then
    info "查最新版本"
    fetch "https://api.github.com/repos/$REPO_SLUG/releases/latest" "$TMP/latest.json"
    VERSION=$(sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$TMP/latest.json" | head -n 1)
    [ -n "$VERSION" ] || die "没查到最新版本(网络或 GitHub API 不通),请用 --version 指定"
  fi
  TAG=$VERSION
  NAME="openbox-$VERSION-linux-$ARCH.tar.gz"
  BASE="https://github.com/$REPO_SLUG/releases/download/$TAG"
  info "下载 $NAME"
  fetch "$BASE/$NAME" "$TMP/$NAME"
  fetch "$BASE/SHA256SUMS" "$TMP/SHA256SUMS"
  WANT=$(sed -n "s/^\([0-9a-f]\{64\}\)[ *][ *]*$NAME\$/\1/p" "$TMP/SHA256SUMS")
  [ -n "$WANT" ] || die "SHA256SUMS 里没有 $NAME"
  GOT=$(sha256_of "$TMP/$NAME")
  [ "$WANT" = "$GOT" ] || die "压缩包校验和不符:$GOT,应为 $WANT"
  TARBALL="$TMP/$NAME"
fi

info "解包"
mkdir -p "$TMP/unpack"
tar xzf "$TARBALL" -C "$TMP/unpack" || die "解包失败"
TOP=$(cd "$TMP/unpack" && ls -1 | head -n 1)
[ -d "$TMP/unpack/$TOP" ] || die "压缩包里没有顶层目录"
SRC="$TMP/unpack/$TOP"
[ -f "$SRC/manifest.json" ] || die "压缩包里没有 manifest.json"

# ---------- 3. 逐文件核对 manifest ----------

info "核对 manifest"
# manifest.json 是「path / sha256 / size」的数组,一个文件一个对象;用 sed 拆成行,不依赖 jq。
awk '
  /"path"[[:space:]]*:/    { p=$0; sub(/.*"path"[[:space:]]*:[[:space:]]*"/, "", p); sub(/".*/, "", p) }
  /"sha256"[[:space:]]*:/  { s=$0; sub(/.*"sha256"[[:space:]]*:[[:space:]]*"/, "", s); sub(/".*/, "", s) }
  /"size"[[:space:]]*:/    { z=$0; sub(/.*"size"[[:space:]]*:[[:space:]]*/, "", z); sub(/[^0-9].*/, "", z);
                             if (p != "" && s != "") { print p, s, z; p=""; s=""; z="" } }
' "$SRC/manifest.json" > "$TMP/files.txt"
[ -s "$TMP/files.txt" ] || die "manifest.json 里没解析出文件清单"

# 大小逐个核(便宜),校验和批量核:路由器上 800 个文件逐个起进程太慢,能一次算完就一次算完
COUNT=0
: >"$TMP/check.txt"
while read -r path sum size; do
  f="$SRC/$path"
  [ -f "$f" ] || die "包里缺文件:$path"
  if [ -n "$size" ]; then
    actual=$(wc -c < "$f" | tr -d ' ')
    [ "$actual" = "$size" ] || die "$path 的大小是 $actual,清单写的是 $size"
  fi
  printf '%s  %s\n' "$sum" "$path" >>"$TMP/check.txt"
  COUNT=$((COUNT + 1))
done <"$TMP/files.txt"

if command -v sha256sum >/dev/null 2>&1; then
  # 不用 --quiet:busybox 的 sha256sum 不认这个长选项。失败时只把不是 OK 的那几行打出来
  if ! ( cd "$SRC" && sha256sum -c "$TMP/check.txt" >"$TMP/check.out" 2>&1 ); then
    grep -v ': OK$' "$TMP/check.out" >&2 || true
    die "文件校验和对不上(上面那条就是)"
  fi
else
  while read -r sum path; do
    got=$(sha256_of "$SRC/$path")
    [ "$got" = "$sum" ] || die "$path 的 sha256 是 $got,清单写的是 $sum"
  done <"$TMP/check.txt"
fi
info "核对通过:$COUNT 个文件"

# ---------- 4. 冲突检测 ----------

CONFLICTS="openclash passwall passwall2 homeproxy shadowsocksr nikki mihomo clash clash-meta v2raya v2ray xray"
FOUND=""
if [ "$REAL_ROOT" = 1 ]; then
  for name in $CONFLICTS; do
    if [ "$PLATFORM" = openwrt ]; then
      [ -x "/etc/init.d/$name" ] && FOUND="$FOUND $name"
    else
      if command -v systemctl >/dev/null 2>&1; then
        systemctl list-unit-files "$name.service" 2>/dev/null | grep -q "$name.service" && FOUND="$FOUND $name"
      fi
    fi
  done
fi
if [ -n "$FOUND" ]; then
  if [ "$FORCE" = 1 ]; then
    info "检测到其它代理服务:$FOUND(已按 --force 继续)"
  else
    die "检测到其它代理服务:$FOUND。它们会和本面板抢 DNS / 防火墙,请先停用;确实要继续请加 --force"
  fi
fi

# ---------- 系统依赖:内核模块与命令 ----------
# 路由器固件的默认镜像常缺其中一两样(#44 缺 kmod-nft-queue;有用户缺 kmod-veth 导致规则页不能模拟 LAN
# 终端)。这里按"功能是否可用"检查(模块可能直接编进内核,不看包名),缺的就地用 opkg / apk 装;装不上
# 只警告不中断——面板和内核在缺项下各有明确提示,不该因为软件源不通就装不了 Open-Box。
#   kmod-tun           tun 设备,内核起不来的硬要求
#   kmod-nft-queue     首包预判的 queue 表达式,缺了只关闭预判,仍保留 auto_redirect
#   kmod-nft-nat       auto_redirect 的 redirect 表达式(fw4 默认自带,顺手核对)
#   kmod-veth ip-full  规则页「真实路由 · 模拟 LAN 终端」要建网络命名空间和 veth
#   ca-bundle          HTTPS 证书(订阅、更新下载)
# OPENBOX_SKIP_DEPS=1 跳过这一步(自己管软件包的人用)。三个路径变量只为测试时能指到假目录。
DEP_TUN_DEV="${DEP_TUN_DEV:-/dev/net/tun}"
DEP_SYS_MODULE="${DEP_SYS_MODULE:-/sys/module}"
DEP_CA_BUNDLE="${DEP_CA_BUNDLE:-/etc/ssl/certs/ca-certificates.crt}"
dep_ok() {
  case "$1" in
    kmod-tun) [ -e "$DEP_TUN_DEV" ] || { modprobe tun >/dev/null 2>&1; [ -e "$DEP_TUN_DEV" ]; } ;;
    kmod-nft-queue) [ -d "$DEP_SYS_MODULE/nft_queue" ] || modprobe nft_queue >/dev/null 2>&1 ;;
    kmod-nft-nat) [ -d "$DEP_SYS_MODULE/nft_redir" ] || modprobe nft_redir >/dev/null 2>&1 ;;
    kmod-veth) [ -d "$DEP_SYS_MODULE/veth" ] || modprobe veth >/dev/null 2>&1 ;;
    ip-full) ip netns list >/dev/null 2>&1 ;;
    ca-bundle) [ -s "$DEP_CA_BUNDLE" ] ;;
    # 下面这项只在 Debian / Ubuntu 上检查:nft 命令装 Open-Box 自己的表
    nftables) command -v nft >/dev/null 2>&1 ;;
    *) return 0 ;;
  esac
}
# 依赖名按 OpenWrt 的包名写;Debian / Ubuntu 换成 apt 的包名,内核模块随发行版内核自带(没有单独的包,装不上只能提示)
dep_pkg() {
  [ "${_dep_pm:-}" = "apt-get" ] || { echo "$1"; return 0; }
  case "$1" in
    kmod-*) echo "" ;;
    ip-full) echo "iproute2" ;;
    ca-bundle) echo "ca-certificates" ;;
    *) echo "$1" ;;
  esac
}
dep_effect() {
  case "$1" in
    kmod-tun) echo "内核起不来(没有 tun 设备)" ;;
    # queue 是首包预判的可选能力;tcp31 已单独探测表达式,不可用时仍保留 auto_redirect。
    # 核心自用的上游 DNS 由 entry-bypass 的 output 防循环规则保护,与预判无关。
    kmod-nft-queue)
      echo "只影响入口的「首包预判放行」,仍保留 nftables 转发;内核自用 DNS 由防循环规则保护"
      ;;
    kmod-nft-nat) echo "auto_redirect 转发规则加不上,退到兼容模式" ;;
    kmod-veth|ip-full) echo "规则页不能模拟 LAN 终端(可改用内核诊断)" ;;
    ca-bundle) echo "HTTPS 订阅和更新下载会因证书校验失败" ;;
    nftables) echo "起内核前装不上 Open-Box 自己的 nft 表(进内核前放行 / 直连应答放行不生效)" ;;
  esac
}
# 各包管理器的软件源配置在哪(提示用)
dep_feeds() {
  case "${_dep_pm:-}" in
    opkg) echo "/etc/opkg/distfeeds.conf" ;;
    apk) echo "/etc/apk/repositories.d/distfeeds.list" ;;
    apt-get) echo "/etc/apt/sources.list(.d)" ;;
    *) echo "软件源配置" ;;
  esac
}
ensure_dependencies() {
  if [ "${OPENBOX_SKIP_DEPS:-}" = "1" ]; then
    info "按 OPENBOX_SKIP_DEPS=1 跳过系统依赖检查。"
    return 0
  fi
  _dep_all="kmod-tun kmod-nft-queue kmod-nft-nat kmod-veth ip-full ca-bundle"
  [ "${PLATFORM:-openwrt}" = "systemd" ] && _dep_all="$_dep_all nftables"
  _dep_missing=""
  for _d in $_dep_all; do dep_ok "$_d" || _dep_missing="$_dep_missing $_d"; done
  if [ -z "$_dep_missing" ]; then
    info "系统依赖齐全(tun / nftables queue+nat / veth / ip netns / 证书)。"
    return 0
  fi
  _dep_pm=""
  _dep_verb=""
  _dep_updated=1
  _dep_unknown=""
  _dep_kernel=""
  if command -v opkg >/dev/null 2>&1; then _dep_pm=opkg; _dep_verb="opkg install"
  elif command -v apk >/dev/null 2>&1; then _dep_pm=apk; _dep_verb="apk add"
  elif command -v apt-get >/dev/null 2>&1; then _dep_pm=apt-get; _dep_verb="apt-get install -y --no-install-recommends"; export DEBIAN_FRONTEND=noninteractive
  fi
  if [ -z "$_dep_pm" ]; then
    warn "缺少系统依赖:${_dep_missing# };没找到 opkg / apk / apt-get,请自行安装。"
  else
    info "缺少系统依赖:${_dep_missing# },尝试用 $_dep_pm 安装(软件源不通时只提示,不中断)..."
    _dep_to=""
    command -v timeout >/dev/null 2>&1 && _dep_to="timeout 180"
    _dep_updated=1
    $_dep_to $_dep_pm update >/dev/null 2>&1 || { _dep_updated=0; warn "$_dep_pm update 失败(软件源不通?),仍尝试安装。"; }
    # 逐个装:一个装不上不连累其它(内核模块包要和当前内核版本一致,厂商固件常对不上)。记下装不上的原因,
    # 最后按原因提示——以前一律提示「opkg install 包名」,软件源不通 / 源里没有这个包时照着敲也只会得到 Unknown package
    for _d in $_dep_missing; do
      _dep_pkg=$(dep_pkg "$_d")
      [ -n "$_dep_pkg" ] || continue
      _dep_out=$($_dep_to $_dep_verb "$_dep_pkg" 2>&1) || true
      # 内核对不上时 opkg 也先打一行 Unknown package(真机输出),所以先认内核
      case "$_dep_out" in
        *"kernel (="*|*"kernel="*) _dep_kernel="$_dep_kernel $_d" ;;
        *"Unknown package"*|*"no such package"*) _dep_unknown="$_dep_unknown $_d" ;;
      esac
    done
  fi
  _dep_still=""
  for _d in $_dep_missing; do dep_ok "$_d" || _dep_still="$_dep_still $_d"; done
  if [ -z "$_dep_still" ]; then
    info "系统依赖已补齐:${_dep_missing# }"
    return 0
  fi
  for _d in $_dep_still; do
    _dep_pkg=$(dep_pkg "$_d")
    if [ -z "$_dep_pkg" ]; then
      warn "仍缺 $_d:$(dep_effect "$_d")。这个内核模块应随系统内核自带,请检查内核配置(modprobe ${_d#kmod-} 的报错)。"
    elif [ "$_d" = "kmod-nft-queue" ]; then
      # 用户 2026-10-01:装不上就不管了——提示不装也能用,给出手动安装命令,用户自己装。v0.1.267~272 会按内核版本
      # 去别的源自动找,而且找不到时把整个安装 / 升级带退出了(set -e,GitHub #354 #358),这段已经拿掉
      _dep_why=""
      case " $_dep_unknown " in *" $_d "*) _dep_why="固件的软件源里没有这个包,要从固件作者的软件源装" ;; esac
      case " $_dep_kernel " in *" $_d "*) _dep_why="软件源里的包和本机内核版本对不上,要从固件作者的软件源装" ;; esac
      [ "$_dep_updated" = "0" ] && _dep_why="${_dep_pm:-opkg} update 没成功,先检查 $(dep_feeds) 里的软件源地址"
      warn "仍缺 $_d:$(dep_effect "$_d")。不装也能用;要装请自行执行:${_dep_pm:-opkg} update && ${_dep_verb:-opkg install} $_dep_pkg${_dep_why:+($_dep_why)}"
    elif [ "$_dep_updated" = "0" ]; then
      warn "仍缺 $_d:$(dep_effect "$_d")。$_dep_pm update 没成功,软件源连不上时什么包都装不了:先检查 $(dep_feeds) 里的软件源地址(国内连不上官方源可换镜像),等 $_dep_pm update 能成功后再执行:$_dep_pm update && $_dep_verb $_dep_pkg"
    else
      case " $_dep_unknown " in
        *" $_d "*) warn "仍缺 $_d:$(dep_effect "$_d")。软件源里没有这个包(第三方固件的软件源里常没有官方内核模块):换一个自带 $_dep_pkg 的固件,或者从固件作者的软件源安装。" ;;
        *)
          case " $_dep_kernel " in
            *" $_d "*) warn "仍缺 $_d:$(dep_effect "$_d")。软件源里的 $_dep_pkg 和本机内核版本对不上(第三方 / 厂商固件常见):从固件作者的软件源安装,或者换一个自带它的固件。" ;;
            *) warn "仍缺 $_d:$(dep_effect "$_d")。可稍后手动执行:$_dep_pm update && ${_dep_verb:-opkg install} $_dep_pkg" ;;
          esac
          ;;
      esac
    fi
  done
  return 0
}

# 真机装了才检查:假根目录下 modprobe / opkg 都不该跑
if [ "$REAL_ROOT" = 1 ]; then
  ensure_dependencies
else
  info "假根目录:跳过系统依赖检查"
fi

# ---------- 5. 放文件 ----------

DEST="$ROOT/opt/open-box"
info "安装到 $DEST"

mkdir -p "$DEST/bin" "$DEST/etc" "$DEST/data" "$DEST/panel" "$DEST/geodata"
cp -f "$SRC/bin/"* "$DEST/bin/" || die "复制 bin 失败"
chmod 0755 "$DEST/bin/"* 2>/dev/null || true
[ -f "$DEST/bin/core-build.json" ] && chmod 0644 "$DEST/bin/core-build.json"

# 前端目录:先放到 .new,再把旧的挪成 .old,最后换位——中途失败也不会留下半个前端
if [ -d "$DEST/panel/dist" ]; then
  ( cd "$DEST/panel" && rm -rf dist.old && mv dist dist.old ) || die "挪走旧前端失败"
fi
cp -R "$SRC/panel/dist" "$DEST/panel/dist" || die "复制前端失败"
( cd "$DEST/panel" && rm -rf dist.old )

# 同步来的 openwrt / debian(内核服务脚本、LuCI、安装辅助)
for d in openwrt debian; do
  [ -d "$SRC/$d" ] || continue
  ( cd "$DEST" && rm -rf "$d" )
  cp -R "$SRC/$d" "$DEST/$d" || die "复制 $d 失败"
done

if [ -d "$SRC/geodata" ] && ls "$SRC/geodata"/*.srs >/dev/null 2>&1; then
  cp -f "$SRC/geodata/"*.srs "$DEST/geodata/" || die "复制规则库失败"
  info "已放随包规则库"
else
  info "这个包没带规则库,首次启动后按面板提示下载"
fi

# ---------- 6. 服务脚本 ----------

# 两份服务脚本都用随包同步来的上游原件,与官方 install.sh 完全一致:
#   内核 openbox      → /etc/init.d/openbox(bin/openbox)
#   面板 openbox-panel → /etc/init.d/openbox-panel(bin/openbox-panel serve)
#
# 早先 main 只装了面板那一个,内核那份漏了。后果是真机上一整片功能不可用:
# 面板查内核状态时后端报「找不到内核服务脚本 /etc/init.d/openbox」,
# 「启动 / 停止 / 重启」三个按钮全灰,内核状态三项都显示「—」。
# 而真正会删这个文件的是卸载脚本(uninstall.sh 的 rm -f),所以装的时候必须铺回去。
if [ "$PLATFORM" = openwrt ]; then
  [ -f "$DEST/openwrt/initd/openbox" ] || die "包里没有 openwrt/initd/openbox(内核服务脚本)"
  [ -f "$DEST/openwrt/initd/openbox-panel" ] || die "包里没有 openwrt/initd/openbox-panel(面板服务脚本)"
  mkdir -p "$(p /etc/init.d)"
  cp -f "$DEST/openwrt/initd/openbox" "$(p /etc/init.d/openbox)" || die "装内核 procd 脚本失败"
  cp -f "$DEST/openwrt/initd/openbox-panel" "$(p /etc/init.d/openbox-panel)" || die "装面板 procd 脚本失败"
  chmod 0755 "$(p /etc/init.d/openbox)" "$(p /etc/init.d/openbox-panel)" 2>/dev/null || true
  # 装完自检:这两个脚本是面板查内核状态的依据,缺了面板三项都显示「—」、启停按钮全灰,
  # 用户看不出原因。真正会删它们的是卸载脚本,所以这里再确认一次,不在就从包里重铺。
  for _svc in openbox openbox-panel; do
    if [ ! -x "$(p /etc/init.d/$_svc)" ]; then
      warn "/etc/init.d/$_svc 缺失,正在从安装包补回"
      cp -f "$DEST/openwrt/initd/$_svc" "$(p /etc/init.d/$_svc)" \
        && chmod 0755 "$(p /etc/init.d/$_svc)" \
        || warn "补回 /etc/init.d/$_svc 失败;面板会提示「找不到内核服务脚本」,请重跑本安装脚本"
    fi
  done
  unset _svc
else
  [ -f "$DEST/debian/systemd/openbox.service" ] || die "包里没有 debian/systemd/openbox.service(内核单元)"
  [ -f "$DEST/debian/systemd/openbox-panel.service" ] || die "包里没有 debian/systemd/openbox-panel.service(面板单元)"
  mkdir -p "$(p /etc/systemd/system)"
  cp -f "$DEST/debian/systemd/openbox.service" "$(p /etc/systemd/system/openbox.service)" || die "装内核 systemd 单元失败"
  cp -f "$DEST/debian/systemd/openbox-panel.service" "$(p /etc/systemd/system/openbox-panel.service)" || die "装面板 systemd 单元失败"
  chmod 0644 "$(p /etc/systemd/system/openbox.service)" "$(p /etc/systemd/system/openbox-panel.service)" 2>/dev/null || true
fi

# 命令行 open-box:SSH 登上路由器后敲 open-box,看面板密码 / 检查升级(忘了密码的人靠它找回)。
# OpenWrt 放 /usr/bin,Debian 放 /usr/local/bin。不覆盖别人放在那里的真文件;建不了只警告。
if [ "$REAL_ROOT" = 1 ] && [ -f "$DEST/openwrt/bin/open-box" ]; then
  _cli_dir=/usr/bin
  [ "$PLATFORM" = debian ] && _cli_dir=/usr/local/bin
  _cli_link="$(p "$_cli_dir")/open-box"
  # 目录先建出来:精简固件上 /usr/local/bin 可能不存在,ln 会直接失败
  mkdir -p "$(p "$_cli_dir")" 2>/dev/null || true
  if [ ! -e "$_cli_link" ] || [ -L "$_cli_link" ]; then
    chmod +x "$DEST/openwrt/bin/open-box" 2>/dev/null || true
    ln -sf "$DEST/openwrt/bin/open-box" "$_cli_link" \
      || warn "无法创建 $_cli_link(不影响面板;需要时可直接运行 $DEST/openwrt/bin/open-box)"
  fi
  unset _cli_dir _cli_link
fi

# LuCI 三件套(只有 OpenWrt 有):视图、菜单、rpcd ACL。缺任何一件,LuCI 里就看不到入口。
if [ "$PLATFORM" = openwrt ] && [ "$REAL_ROOT" = 1 ]; then
  _luci_view_src="$DEST/openwrt/luci/htdocs/luci-static/resources/view/openbox"
  if [ -d "$_luci_view_src" ] && ls "$_luci_view_src"/*.js >/dev/null 2>&1; then
    mkdir -p "$(p /www/luci-static/resources/view/openbox)"
    # 按目录拷,不写死文件名:视图文件改过名(status.js → main.js),以后还可能再改
    cp -f "$_luci_view_src"/*.js "$(p /www/luci-static/resources/view/openbox)/" || warn "无法安装 LuCI 视图文件"
    chmod 644 "$(p /www/luci-static/resources/view/openbox)"/*.js 2>/dev/null || true
  fi
  _luci_menu="$DEST/openwrt/luci/root/usr/share/luci/menu.d/luci-app-openbox.json"
  if [ -f "$_luci_menu" ]; then
    mkdir -p "$(p /usr/share/luci/menu.d)"
    cp -f "$_luci_menu" "$(p /usr/share/luci/menu.d/luci-app-openbox.json)" || warn "无法安装 LuCI 菜单文件"
    chmod 644 "$(p /usr/share/luci/menu.d/luci-app-openbox.json)" 2>/dev/null || true
  fi
  _acl_src="$DEST/openwrt/luci/root/usr/share/rpcd/acl.d/luci-app-openbox.json"
  _acl_dst="$(p /usr/share/rpcd/acl.d/luci-app-openbox.json)"
  _acl_changed=0
  if [ -f "$_acl_src" ]; then
    mkdir -p "$(p /usr/share/rpcd/acl.d)"
    # 先比对再覆盖:重启 rpcd 会清空它内存里的全部 LuCI 会话(等于把人踢回登录页),
    # 只有 ACL 真的变了才需要重启。
    if [ ! -f "$_acl_dst" ] || ! cmp -s "$_acl_src" "$_acl_dst"; then
      _acl_changed=1
    fi
    cp -f "$_acl_src" "$_acl_dst" || warn "无法安装 rpcd ACL 文件"
    chmod 644 "$_acl_dst" 2>/dev/null || true
  fi
  # 不清缓存的话,新菜单 / 视图不会立即生效。用 -rf 而不是 -f:老版 LuCI 里
  # /tmp/luci-modulecache 是目录,rm -f 对目录返回非零,在 set -eu 下会直接中止脚本。
  rm -rf /tmp/luci-*cache* 2>/dev/null || true
  if [ "$_acl_changed" = "1" ] && [ -x /etc/init.d/rpcd ]; then
    /etc/init.d/rpcd restart >/dev/null 2>&1 || warn "重启 rpcd 失败,LuCI 页面权限可能要等下次重启路由器后才生效。"
  fi
  unset _luci_view_src _luci_menu _acl_src _acl_dst _acl_changed
fi

# 面板端口:沿用已有的(升级不动它),没有就按 --port 或 2026 写一份
if [ ! -f "$DEST/data/panel-port" ]; then
  [ -n "$PORT" ] || PORT=2026
  printf '%s\n' "$PORT" > "$DEST/data/panel-port"
  info "面板端口:$PORT"
else
  info "面板端口沿用已有设置:$(cat "$DEST/data/panel-port")"
fi

# ---------- 7. 启用并只启动后端 ----------

if [ "$START" = 0 ]; then
  info "按 --no-start 不启动服务"
elif [ "$REAL_ROOT" = 0 ]; then
  info "假根目录:跳过服务管理器的启用与启动"
elif [ "$PLATFORM" = openwrt ]; then
  /etc/init.d/openbox-panel enable || die "启用 openbox-panel 失败"
  /etc/init.d/openbox-panel restart || die "启动 openbox-panel 失败"
  info "已启动后端(内核与 DNS 接管请在面板里点)"
else
  systemctl daemon-reload || true
  systemctl enable openbox-panel >/dev/null 2>&1 || die "启用 openbox-panel 失败"
  systemctl restart openbox-panel || die "启动 openbox-panel 失败"
  info "已启动后端(内核与 DNS 接管请在面板里点)"
fi

# ---------- 8. 装完自检:缺什么就说清楚 ----------

# 为什么需要这一步:--purge 卸载会把 etc/ 与 data/ 一起删掉,重装后 etc/ 是空的
# (内核选择 router-kernel、已部署的 config.json / mihomo.yaml 都不在)。这时后端能起来,
# 但内核一定起不来——没有配置文件,服务脚本直接报 "config not found"。
# 以前这里只 mkdir -p 了 etc/,既不检查也不提示,用户只看到「安装完成」,
# 然后发现内核怎么点都不启动(真机踩过)。
GEOS_MISSING=""
if [ -d "$DEST/geodata" ]; then
  for _t in geosite-cn geoip-cn; do
    [ -s "$DEST/geodata/$_t.srs" ] || GEOS_MISSING="$GEOS_MISSING $_t"
  done
fi

KERNEL_SEL=""
[ -f "$DEST/etc/router-kernel" ] && KERNEL_SEL=$(cat "$DEST/etc/router-kernel" 2>/dev/null)

DEPLOYED=""
case "$KERNEL_SEL" in
  mihomo)            [ -s "$DEST/etc/mihomo.yaml" ] && DEPLOYED=1 ;;
  sing-box)          [ -s "$DEST/etc/config.json" ] && DEPLOYED=1 ;;
  *)                 [ -s "$DEST/etc/config.json" ] && DEPLOYED=1 ;;
esac

PORT_NOW=$(cat "$DEST/data/panel-port" 2>/dev/null || echo 2026)

if [ -n "$GEOS_MISSING" ]; then
  warn "规则库里缺这些分类:$GEOS_MISSING"
  warn "  缺失的分类会退化成空规则集(该分类不命中),其余分流照常。"
  warn "  要用上它们,把对应的 .srs 放进 $DEST/geodata/,再在面板里重切一次内核。"
fi

if [ -z "$DEPLOYED" ]; then
  warn "还没有已部署的内核配置:$DEST/etc/ 里没有内核选择与配置文件。"
  warn "  这通常是 --purge 卸载后重装:数据与配置一起清掉了,属于正常。"
  warn "  内核不会自己起来也是正常的。请打开面板 http://<路由器地址>:$PORT_NOW/"
  warn "  确认「出站节点」有节点,再点内核卡片的「启动 / 重启」——"
  warn "  它会按当前设置重新生成配置并应用(这一步就是部署)。"
  if [ -z "$KERNEL_SEL" ]; then
    warn "  现在没有内核选择,后端按 sing-box 处理;想用 Mihomo 请在面板里切换。"
  fi
fi

info "完成。面板:http://<路由器地址>:$PORT_NOW/"
if [ -n "$(ls -A "$DEST/etc" 2>/dev/null)" ]; then
  info "配置目录已保留:$DEST/etc"
else
  info "配置目录是空的:$DEST/etc(首次使用请在面板里点启动 / 重启)"
fi
info "数据目录:$DEST/data(--purge 卸载会连它一起删)"
