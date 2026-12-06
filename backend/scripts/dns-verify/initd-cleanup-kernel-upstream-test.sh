#!/bin/sh
# 验证 openwrt/initd/openbox 里「没有备份也要摘掉指向内核的上游」(openbox_strip_kernel_upstream)
# 和 openbox_uci_has_kernel_upstream:只摘我们的 127.0.0.1#7853,用户自己的上游与 noresolv 在还有上游时原样,
# noresolv 只有接管记录里明确写着 noresolv=1(证明确实是我们写的)才摘,commit 失败要撤销暂存。
# 用假的 uci,只在临时目录里跑。用法: sh backend/scripts/dns-verify/initd-cleanup-kernel-upstream-test.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
INITD="$HERE/../../../openwrt/initd/openbox"
T="$(mktemp -d)" || exit 1
trap 'rm -rf "$T"' EXIT
fail=0
check() { if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (got '$2', want '$3')"; fail=1; fi; }

OPENBOX_DNS_UPSTREAM='127.0.0.1#7853'
DNSMASQ_TAKEOVER="$T/takeover.txt"
sed -n '/^openbox_uci_has_kernel_upstream() {/,/^}/p;/^openbox_took_noresolv() {/,/^}/p;/^openbox_strip_kernel_upstream() {/,/^}/p' "$INITD" > "$T/fn.sh"
[ -s "$T/fn.sh" ] || { echo "FAIL 摘不到函数"; exit 1; }
U="$T/uci"
uci() {
  [ "$1" = "-q" ] && shift
  _c=$1; shift
  case "$_c" in
    get) case "$1" in
           *.server) tr '\n' ' ' < "$U/work/server" | sed 's/ *$//' ;;
           *.noresolv) [ -f "$U/work/noresolv" ] && cat "$U/work/noresolv" || return 1 ;;
         esac ;;
    delete) case "$1" in *.noresolv) rm -f "$U/work/noresolv" ;; esac ;;
    del_list) _v=${1#*.server=}; grep -vxF -- "$_v" "$U/work/server" > "$U/w2"; mv "$U/w2" "$U/work/server" ;;
    commit) [ -f "$U/failcommit" ] && return 1; rm -rf "$U/committed"; cp -a "$U/work" "$U/committed" ;;
    revert) rm -rf "$U/work"; cp -a "$U/committed" "$U/work" ;;
  esac
}
openbox_dnsmasq_restart_checked() { echo r >> "$T/restarts"; }
logger() { :; }
. "$T/fn.sh"

# $1 = server 列表 $2 = noresolv $3 = 接管记录内容(空 = 没有接管记录)
setup() {
  rm -rf "$U" "$T/restarts" "$DNSMASQ_TAKEOVER"; mkdir -p "$U/work"; : > "$U/work/server"
  for _s in $1; do echo "$_s" >> "$U/work/server"; done
  [ -n "${2:-}" ] && echo "$2" > "$U/work/noresolv"
  [ -n "${3:-}" ] && printf '%s\n' "$3" > "$DNSMASQ_TAKEOVER"
  cp -a "$U/work" "$U/committed"
}
servers() { tr '\n' ' ' < "$U/committed/server" | sed 's/ *$//'; }
nr() { [ -f "$U/committed/noresolv" ] && cat "$U/committed/noresolv" || echo none; }

# 接管记录里写着 noresolv=1:证明这个 noresolv 是我们写的,可以摘
setup "127.0.0.1#7853" 1 "plan=all
noresolv=1"
openbox_strip_kernel_upstream
check "只剩内核上游:摘掉" "$(servers)" ""
check "只剩内核上游:noresolv 去掉" "$(nr)" "none"
[ -e "$T/restarts" ]; check "摘掉后重启了 dnsmasq" "$?" 0

# 没有接管记录 = 拿不到「noresolv 是我们写的」的证据:一个字不动,交给卸载的核对报出来
setup "127.0.0.1#7853" 1 ""
openbox_strip_kernel_upstream
check "没有接管记录:上游仍摘掉" "$(servers)" ""
check "没有接管记录:noresolv 不猜、保留" "$(nr)" "1"

# 接管记录存在但没有 noresolv 行(比如 hijack 模式没改过它):同样不许猜
setup "127.0.0.1#7853" 1 "plan=hijack"
openbox_strip_kernel_upstream
check "记录里没写 noresolv:不猜、保留" "$(nr)" "1"

setup "223.5.5.5 127.0.0.1#7853" 1 "plan=all
noresolv=1"
openbox_strip_kernel_upstream
check "混着用户上游:只摘我们的" "$(servers)" "223.5.5.5"
check "混着用户上游:noresolv 保留" "$(nr)" "1"

setup "223.5.5.5" 1
openbox_strip_kernel_upstream
check "没有我们的条目:上游不变" "$(servers)" "223.5.5.5"
[ -e "$T/restarts" ]; check "没有我们的条目:不重启 dnsmasq" "$?" 1

setup "" ""
openbox_strip_kernel_upstream; check "空配置:什么都不做" "$(nr)" "none"

# 用户自己的 noresolv=1 且没有任何上游(没接管过):不是我们的残留,不碰
setup "" 1
openbox_strip_kernel_upstream; check "没接管过:noresolv 不碰" "$(nr)" "1"

setup "127.0.0.1#7853" 1
touch "$U/failcommit"
openbox_strip_kernel_upstream 2>/dev/null
check "commit 失败:暂存撤销、已提交的不变" "$(servers)" "127.0.0.1#7853"

exit "$fail"
