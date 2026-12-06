#!/bin/sh
# 验证 scripts/uninstall.sh 里 openbox-net-verify 那一段:卸载后 dnsmasq / 隧道网卡 / 命名空间是不是真的还原了,
# 没还原的能不能就地修好,修不好是不是会被核对拦住(而不是悄悄继续删文件)。
# 用假的 uci / ip / pidof 在临时目录里跑,不动系统。用法: sh backend/scripts/dns-verify/uninstall-net-verify-test.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
UNINSTALL="$HERE/../../../scripts/uninstall.sh"
T="$(mktemp -d)" || exit 1
trap 'rm -rf "$T"' EXIT
fail=0
check() { if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (got '$2', want '$3')"; fail=1; fi; }

sed -n '/^# ---- openbox-net-verify:start ----$/,/^# ---- openbox-net-verify:end ----$/p' "$UNINSTALL" > "$T/block.sh"
[ -s "$T/block.sh" ] || { echo "FAIL 摘不到 openbox-net-verify 段"; exit 1; }

INSTALL_ROOT="$T/root"; PLATFORM=openwrt
U="$T/uci"; CONFD="$T/conf.d"
warn() { :; }
. "$T/block.sh"
OB_SYS_NET="$T/sys"

# ---- 假的 uci:work = 暂存区,commited = 已提交;revert 把暂存区退回已提交 ----
uci() {
  [ "$1" = "-q" ] && shift
  _c=$1; shift
  case "$_c" in
    get)
      case "$1" in
        *.server) tr '\n' ' ' < "$U/work/server" | sed 's/ *$//' ;;
        *.noresolv) [ -f "$U/work/noresolv" ] && cat "$U/work/noresolv" || return 1 ;;
        *.confdir) echo "$CONFD" ;;
        # resolvfile 决定「没有 server 时 dnsmasq 还能不能读 WAN 下发的 DNS」:默认给一个带
        # nameserver 的假文件(真机上就是 /tmp/resolv.conf.d/resolv.conf.auto),需要测「读了也是空」
        # 的场景就设 RESOLVFILE=/dev/null。
        *.resolvfile) echo "${RESOLVFILE:-$T/resolv.auto}" ;;
        *) return 1 ;;
      esac ;;
    show) echo "dhcp.cfg01=dnsmasq" ;;
    delete)
      case "$1" in *.server) : > "$U/work/server" ;; *.noresolv) rm -f "$U/work/noresolv" ;; esac
      touch "$U/dirty" ;;
    del_list) _v=${1#*.server=}; grep -vxF -- "$_v" "$U/work/server" > "$U/w2"; mv "$U/w2" "$U/work/server"; touch "$U/dirty" ;;
    add_list) echo "${1#*.server=}" >> "$U/work/server"; touch "$U/dirty" ;;
    set) case "$1" in *.noresolv=*) echo "${1#*=}" > "$U/work/noresolv" ;; esac; touch "$U/dirty" ;;
    changes) [ -f "$U/dirty" ] && echo "dhcp.cfg01.changed" ; return 0 ;;
    commit)
      [ -f "$U/failcommit" ] && return 1
      rm -rf "$U/committed"; cp -a "$U/work" "$U/committed"; rm -f "$U/dirty"; echo c >> "$U/commits" ;;
    revert) rm -rf "$U/work"; cp -a "$U/committed" "$U/work"; rm -f "$U/dirty" ;;
  esac
}
pidof() { [ -f "$T/dnsmasq.running" ]; }
ip() {
  case "$1 $2" in
    "netns list") [ -f "$T/netns" ] && cat "$T/netns" ; return 0 ;;
    "netns del") : > "$T/netns"; echo "netns-del $3" >> "$T/ip.log" ;;
    "link del") rm -f "$OB_SYS_NET/$3"; echo "link-del $3" >> "$T/ip.log" ;;
  esac
  return 0
}
sleep() { :; }
ob_dnsmasq_expected() { [ -f "$T/dnsmasq.enabled" ]; }
ob_dnsmasq_restart() { echo restart >> "$T/restarts"; touch "$T/dnsmasq.running"; return 0; }

# 每个场景一个干净环境。$1 = server 列表(空格分隔) $2 = noresolv(空 = 没设) $3 = 备份里的 server $4 = 备份里的 noresolv
setup() {
  rm -rf "$U" "$CONFD" "$INSTALL_ROOT" "$T/sys" "$T/restarts" "$T/ip.log" "$T/netns" "$T/resolv.auto"
  mkdir -p "$U/work" "$CONFD" "$INSTALL_ROOT/data" "$T/sys"
  RESOLVFILE=""
  # 每个场景都从「没有接管记录」开始:要不要删 noresolv 全看场景自己给不给证据。
  OB_TOOK_NORESOLV=0; OB_TAKEOVER_SNAPSHOT="$T/takeover.snapshot"
  printf 'nameserver 223.5.5.5\n' > "$T/resolv.auto"
  : > "$U/work/server"
  for _s in $1; do echo "$_s" >> "$U/work/server"; done
  [ -n "$2" ] && echo "$2" > "$U/work/noresolv"
  cp -a "$U/work" "$U/committed"; : > "$U/commits"
  touch "$T/dnsmasq.running" "$T/dnsmasq.enabled"
  if [ -n "$3$4" ]; then
    {
      echo "dhcp.cfg01=dnsmasq"
      [ -n "$3" ] && { printf "dhcp.cfg01.server="; for _s in $3; do printf "'%s' " "$_s"; done | sed 's/ $//'; echo; }
      [ -n "$4" ] && echo "dhcp.cfg01.noresolv='$4'"
    } > "$INSTALL_ROOT/data/dnsmasq-backup.txt"
  fi
}
servers() { tr '\n' ' ' < "$U/committed/server" | sed 's/ *$//'; }
nr() { [ -f "$U/committed/noresolv" ] && cat "$U/committed/noresolv" || echo none; }
commits() { wc -l < "$U/commits" | tr -d ' '; }

# 1. 接管还在 + 备份正常(用户基线 = 国内上游 + noresolv=1,和真机上一样):按备份还原
setup "127.0.0.1#7853" 1 "223.5.5.5 119.29.29.29" 1
ob_net_verify; check "1 污染时核对不通过" "$?" 1
ob_net_repair; ob_net_verify; check "1 修复后核对通过" "$?" 0
check "1 上游回到备份" "$(servers)" "223.5.5.5 119.29.29.29"
check "1 noresolv 回到备份" "$(nr)" "1"
[ -e "$INSTALL_ROOT/data/dnsmasq-backup.txt" ]; check "1 备份已消费" "$?" 1

# 2. 备份本身就是污染的(重装时在接管还留着的状态下拍的):内核上游不能被写回去,也不能留下 noresolv=1 无上游
setup "127.0.0.1#7853" 1 "127.0.0.1#7853" 1
ob_net_repair; ob_net_verify; check "2 污染备份修复后通过" "$?" 0
check "2 没有内核上游" "$(servers)" ""
check "2 无上游时 noresolv 被去掉" "$(nr)" "none"

# 3. 没有备份:只摘我们的条目,用户别的上游和 noresolv 原样
setup "223.5.5.5 127.0.0.1#7853" 1 "" ""
ob_net_repair; ob_net_verify; check "3 无备份修复后通过" "$?" 0
check "3 只摘掉内核上游" "$(servers)" "223.5.5.5"
check "3 还有上游时 noresolv 保留" "$(nr)" "1"

# 4. 受管文件残留:open-box.conf 和带标记的 openbox-dns.conf 删;没标记的同名文件(别人的)不碰
setup "223.5.5.5" "" "" ""
printf 'server=/a.com/127.0.0.1#7853\n' > "$CONFD/open-box.conf"
printf '# openbox-dns-takeover: generated\nno-resolv\n' > "$CONFD/openbox-dns.conf"
ob_net_verify; check "4 有残留时核对不通过" "$?" 1
ob_net_repair; ob_net_verify; check "4 残留清掉后通过" "$?" 0
[ -e "$CONFD/open-box.conf" ]; check "4 open-box.conf 已删" "$?" 1
[ -e "$CONFD/openbox-dns.conf" ]; check "4 带标记的 openbox-dns.conf 已删" "$?" 1
setup "223.5.5.5" "" "" ""
printf 'server=9.9.9.9\n' > "$CONFD/openbox-dns.conf"
ob_net_repair; ob_net_verify; check "4b 别人的同名文件不算残留" "$?" 0
[ -e "$CONFD/openbox-dns.conf" ]; check "4b 别人的文件保留" "$?" 0

# 5. 本来就干净:一次 commit、一次重启都不该有(不能无谓地重启全 LAN 的 DNS)
setup "223.5.5.5" 1 "" ""
rm -f "$T/restarts"
ob_net_repair; ob_net_verify; check "5 干净系统通过" "$?" 0
check "5 没有多余的 uci commit" "$(commits)" "0"
[ -e "$T/restarts" ]; check "5 没有多余的 dnsmasq 重启" "$?" 1

# 6. 隧道网卡 / 虚拟终端残留:删掉
setup "223.5.5.5" "" "" ""
touch "$T/sys/openbox-tun" "$T/sys/obtv-h"; echo "obterm (id: 0)" > "$T/netns"
ob_net_verify; check "6 有隧道 / 命名空间残留时不通过" "$?" 1
ob_net_repair; ob_net_verify; check "6 清掉后通过" "$?" 0
grep -q 'netns-del obterm' "$T/ip.log"; check "6 删了命名空间" "$?" 0
grep -q 'link-del openbox-tun' "$T/ip.log"; check "6 删了隧道网卡" "$?" 0

# 7. dnsmasq 本来就没启用(DNS 交给别的程序):没在跑不算问题,也不替用户拉起来
setup "223.5.5.5" "" "" ""
rm -f "$T/dnsmasq.running" "$T/dnsmasq.enabled"
ob_net_repair; ob_net_verify; check "7 dnsmasq 未启用时通过" "$?" 0
[ -e "$T/dnsmasq.running" ]; check "7 没有替用户拉起 dnsmasq" "$?" 1
# 启用却没在跑:要拉起来
touch "$T/dnsmasq.enabled"; rm -f "$T/dnsmasq.running"
ob_net_verify; check "7b 启用却没在跑 -> 核对不通过" "$?" 1
ob_net_repair; ob_net_verify; check "7b 拉起后通过" "$?" 0

# 8. uci commit 失败(闪存写满):修不好,核对必须报出来,而不是放行
setup "127.0.0.1#7853" 1 "223.5.5.5" 1
touch "$U/failcommit"
ob_net_repair; ob_net_verify; check "8 commit 失败时核对不通过" "$?" 1
case "$OB_NET_PROBLEMS" in *7853*) r=0 ;; *) r=1 ;; esac; check "8 问题里点名了内核上游" "$r" 0
[ -e "$INSTALL_ROOT/data/dnsmasq-backup.txt" ]; check "8 失败时备份留着,方便重试" "$?" 0

# 9. 真机顺序:后端 cleanup 先跑。它第一步就删掉 data/dnsmasq-takeover.txt(dnstakeover.go 的
#    restoreLocked 无条件删,不管 uci 到底还原成没成功),而且它的「无备份」分支只摘我们那一行、
#    不碰 noresolv。之后脚本必须仍认这个账——凭据是 cleanup 之前抄下来的那份内容,不是文件本身
#    (文件已经没了)。这也是这一版把判据从「文件存在」改成「文件里写着 noresolv=1」的原因。
setup "" 1 "" ""
mkdir -p "$INSTALL_ROOT/bin"
printf '#!/bin/sh\nrm -f "%s/data/dnsmasq-takeover.txt"\nexit 0\n' "$INSTALL_ROOT" > "$INSTALL_ROOT/bin/openbox-panel"
chmod +x "$INSTALL_ROOT/bin/openbox-panel"
printf 'plan=all\nnoresolv=1\n' > "$INSTALL_ROOT/data/dnsmasq-takeover.txt"
ob_backend_cleanup
[ -e "$INSTALL_ROOT/data/dnsmasq-takeover.txt" ]; check "9 后端 cleanup 已经把状态文件删了" "$?" 1
[ -e "$T/takeover.snapshot" ]; check "9 删之前留了内容副本" "$?" 0
check "9 认得出 noresolv 是我们写的" "$OB_TOOK_NORESOLV" "1"
ob_net_verify; check "9 这种状态核对不通过" "$?" 1
ob_net_repair; ob_net_verify; check "9 修复后通过" "$?" 0
check "9 noresolv 被去掉" "$(nr)" "none"

# 9b. 同样的残留,但快照和接管记录都没了(--purge / data 损坏 / 上次卸载中途被打断):
#     拿不到「noresolv 是我们写的」的证据。这时宁可不动、让核对停下来讲清楚,
#     也不能替用户删掉他自己设的 noresolv——那是改人家的网络。
setup "" 1 "" ""
ob_net_repair; ob_net_verify; check "9b 没有证据时核对不通过" "$?" 1
check "9b noresolv 一个字没动" "$(nr)" "1"
case "$OB_NET_SUMMARY" in *"可用上游"*) r=0 ;; *) r=1 ;; esac; check "9b 问题里点名了没有可用上游" "$r" 0

# 10. 这台旁路由的形态:上游全靠 server 固化、resolvfile=/dev/null。备份丢了,我们的条目也摘掉了,
#     这时 noresolv 一去就真的一个上游都没有——核对必须报出来,不能因为「server 空 + noresolv 没了」放行。
setup "" 1 "" ""
OB_TOOK_NORESOLV=1
RESOLVFILE="/dev/null"
ob_net_repair; ob_net_verify; check "10 resolvfile=/dev/null 修不好,核对不通过" "$?" 1
check "10 noresolv 去掉了但确实没上游" "$(nr)" "none"
case "$OB_NET_SUMMARY" in *"可用上游"*) r=0 ;; *) r=1 ;; esac; check "10 问题里点名了没有可用上游" "$r" 0

# 11-14. 停服务之前的预检:算的是「停完、修完之后」的状态。算不出来就不开始,因为服务一停
#        网络已经断了,事后再核对只是亡羊补牢。
setup "" 1 "" ""
OB_TOOK_NORESOLV=1
ob_dns_would_survive; check "11 无备份但能回退 WAN DNS:放行" "$?" 0
setup "" 1 "" ""
RESOLVFILE="/dev/null"
ob_dns_would_survive; check "12 resolvfile=/dev/null 且没有备份:拦住" "$?" 1
setup "127.0.0.1#7853" 1 "223.5.5.5 119.29.29.29" 1
RESOLVFILE="/dev/null"
ob_dns_would_survive; check "13 备份里有用户上游:放行" "$?" 0
setup "127.0.0.1#7853" 1 "127.0.0.1#7853" 1
RESOLVFILE="/dev/null"
ob_dns_would_survive; check "14 备份本身也被污染:拦住" "$?" 1
# dnsmasq 不归它管时(DNS 交给 AdGuard),怎么算都不该拦
setup "" 1 "" ""
RESOLVFILE="/dev/null"
rm -f "$T/dnsmasq.enabled"
ob_dns_would_survive; check "15 dnsmasq 没启用:不拦" "$?" 0

# 16. 卸载之后留下的自救脚本:/etc/openbox-restore.sh 是脚本里一段 heredoc 生成的。真机写 /etc
#     这里不碰,只把那段摘出来做语法检查——生成的是坏脚本,就等于「卸载完再出问题还是没有工具」。
sed -n "/<<'OBRESTORE'\$/,/^OBRESTORE\$/p" "$UNINSTALL" | sed '1d;$d' > "$T/restore.sh"
[ -s "$T/restore.sh" ]; check "16 摘得到自救脚本" "$?" 0
if [ -s "$T/restore.sh" ]; then
  sh -n "$T/restore.sh"; check "16 自救脚本语法通过" "$?" 0
  grep -q 'openbox-dnsmasq-backup.txt' "$T/restore.sh"; check "16 自救脚本读的是 /etc 那份备份" "$?" 0
  grep -q "127.0.0.1#7853" "$T/restore.sh"; check "16 自救脚本会摘掉内核上游" "$?" 0
fi
grep -q '^openbox_leave_restore_helper() {' "$UNINSTALL"; check "16 卸载里确实会留这个脚本" "$?" 0

exit "$fail"
