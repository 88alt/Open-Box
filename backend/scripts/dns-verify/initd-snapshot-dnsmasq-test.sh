#!/bin/sh
# 验证 openwrt/initd/openbox 里 openbox_snapshot_dnsmasq:拍 dnsmasq 备份时就把我们自己那条
# 127.0.0.1#7853 剔掉。备份是「用户基线」,而还原时那条又必须丢掉——留在备份里就等于让用户
# 原来的上游永远回不来(真机上「偶发:卸载完还得修网络」的来源之一)。
# 用假的 uci,只在临时目录里跑。用法: sh backend/scripts/dns-verify/initd-snapshot-dnsmasq-test.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
INITD="$HERE/../../../openwrt/initd/openbox"
T="$(mktemp -d)" || exit 1
trap 'rm -rf "$T"' EXIT
fail=0
check() { if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (got '$2', want '$3')"; fail=1; fi; }

OPENBOX_DNS_UPSTREAM='127.0.0.1#7853'
DATA="$T/data"
DNSMASQ_BACKUP="$DATA/dnsmasq-backup.txt"
sed -n '/^openbox_snapshot_dnsmasq() {/,/^}/p' "$INITD" > "$T/fn.sh"
[ -s "$T/fn.sh" ] || { echo "FAIL 摘不到 openbox_snapshot_dnsmasq"; exit 1; }

# 假的 uci:server / noresolv 从 $T/srv、$T/nr 读,show 直接吐 $T/show
uci() {
  [ "$1" = "-q" ] && shift
  _c=$1; shift
  case "$_c" in
    get)
      case "$1" in
        *.server) tr '\n' ' ' < "$T/srv" | sed 's/ *$//' ;;
        *.noresolv) [ -f "$T/nr" ] && cat "$T/nr" || return 1 ;;
        *) return 1 ;;
      esac ;;
    show) cat "$T/show" ;;
  esac
}
. "$T/fn.sh"

# $1 = 现在的 server 列表(空格分隔) $2 = 现在的 noresolv(空 = 没设)
setup() {
  rm -rf "$DATA"
  mkdir -p "$DATA"
  : > "$T/srv"
  for _s in $1; do echo "$_s" >> "$T/srv"; done
  rm -f "$T/nr"
  [ -n "$2" ] && echo "$2" > "$T/nr"
  {
    echo "dhcp.cfg01=dnsmasq"
    echo "dhcp.cfg01.domainneeded='1'"
    if [ -n "$1" ]; then
      printf "dhcp.cfg01.server="
      for _s in $1; do printf "'%s' " "$_s"; done | sed 's/ $//'
      echo
    fi
    [ -n "$2" ] && echo "dhcp.cfg01.noresolv='$2'"
  } > "$T/show"
}
backup() { cat "$DNSMASQ_BACKUP" 2>/dev/null; }
has() { grep -qF -- "$1" "$DNSMASQ_BACKUP" 2>/dev/null; }

# 1. uci 里只有我们那条 + noresolv:备份里一条都不留(noresolv 是接管时加的,也不能写回去)
setup "127.0.0.1#7853" 1
openbox_snapshot_dnsmasq
has "7853"; check "1 备份里没有内核上游" "$?" 1
has ".noresolv="; check "1 只剩我们的条目时不写 noresolv" "$?" 1
has "dhcp.cfg01=dnsmasq"; check "1 段名还在" "$?" 0
has "domainneeded"; check "1 别的键原样保留" "$?" 0

# 2. 用户上游 + 我们那条 + noresolv:只剔我们那条,noresolv 原样(用户自己可能就要它)
setup "223.5.5.5 127.0.0.1#7853" 1
openbox_snapshot_dnsmasq
has "7853"; check "2 备份里没有内核上游" "$?" 1
has "dhcp.cfg01.server='223.5.5.5'"; check "2 用户上游留下了" "$?" 0
has ".noresolv='1'"; check "2 还有用户上游时 noresolv 保留" "$?" 0

# 3. 多个用户上游:格式要和 uci show 一致(还原端按 '...' 逐个切)
setup "223.5.5.5 119.29.29.29 127.0.0.1#7853" 1
openbox_snapshot_dnsmasq
check "3 多值格式" "$(sed -n 's/^.*\.server=//p' "$DNSMASQ_BACKUP")" "'223.5.5.5' '119.29.29.29'"

# 4. 本来就没有我们的条目(hijack 模式 / 从没接管过):整份原样抄,不要因为「过滤」少东西
setup "223.5.5.5" ""
openbox_snapshot_dnsmasq
has "dhcp.cfg01.server='223.5.5.5'"; check "4 用户上游原样" "$?" 0
has ".noresolv="; check "4 没设 noresolv 就不写" "$?" 1

# 5. 完全没有上游:备份只有段名和别的键
setup "" ""
openbox_snapshot_dnsmasq
check "5 无上游时备份正文" "$(backup | grep -c '^dhcp\.')" "2"

exit "$fail"
