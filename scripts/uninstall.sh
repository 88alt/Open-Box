#!/bin/sh
# Open-Box 卸载脚本(POSIX sh,兼容 OpenWrt ash)。
#
# 用法:
#   sh uninstall.sh           # 停服务、清理系统改动、删除程序文件,保留 data/
#   sh uninstall.sh --purge   # 同上,但连 data/(数据库、订阅、规则集等)一起删
#   sh uninstall.sh --detach  # 派生一个后台子进程去真正执行卸载,自己立即返回;进度写进
#                             # ${TMPDIR:-/tmp}/openbox-uninstall.status,输出写进同名 .log。
#                             # 给 LuCI 页面用:rpcd 的 fs.exec 是一次有超时的 XHR,而卸载
#                             # 要停服务、重载防火墙、删几百 MB 文件,同步调用必然先超时
#                             # (页面上就是「卸载失败:XHR request timed out」,其实后台还在跑)。
#
# 系统还原复用 P5 的 /etc/init.d/openbox stop 清理逻辑(摘掉 Open-Box 的 dnsmasq
# 接管、删 noresolv、移除 IPv6 拦截,且仅在确实接管过时才动 dnsmasq——细节见该
# init 脚本自己的注释),这里只做卸载独有的部分:移除面板放行规则
# (firewall.openbox_panel)。停止/回滚流程刻意保留这条规则(是用户访问恢复界面
# 的通道),只有卸载才应该删它。

set -eu
# 从 LuCI(rpcd 管道)触发时读端可能先没了,写 stdout 不能把脚本杀掉
trap '' PIPE

INSTALL_ROOT="/opt/open-box"
# 进度文件:LuCI 页面轮询它看卸载走到哪一步(和 update.sh 的 openbox-update.status 同一套写法)。
# stage 取值:starting / stopping / firewall / files / removing / done / failed
STATUS_PATH="${TMPDIR:-/tmp}/openbox-uninstall.status"
UNINSTALL_LOG="${TMPDIR:-/tmp}/openbox-uninstall.log"
DETACH=0
STATUS_ON=0
# 卸载脚本需要先复制一份再删除自身所在目录。/tmp 在升级失败后可能已经被
# 下载包占满，继续复制到 /tmp 会让“卸载重新安装也不行”变成死循环；默认放到
# 安装目录所在的持久化分区，也允许用 OPENBOX_TMPDIR 指定其它可写位置。
# 见下面 openbox_pick_tmp_parent:自迁移副本要放在一个真能写的地方
UNINSTALL_TMP_PARENT=""
PURGE=0
FORCE=0

info() { echo "[open-box] $*"; }
warn() { echo "[open-box] 警告:$*" >&2; }

# 写进度文件(临时文件 + 原子 mv);只有真正干活的那个进程会写(STATUS_ON=1)。
# 写失败(/tmp 满等)不能让 set -e 把卸载中途杀掉,所以最后总是 return 0
write_status() {
  [ "$STATUS_ON" = "1" ] || return 0
  _ws_tmp="$STATUS_PATH.$$.tmp"
  {
    echo "pid=$$"
    echo "stage=$1"
    echo "message=${2:-}"
  } > "$_ws_tmp" 2>/dev/null && mv -f "$_ws_tmp" "$STATUS_PATH" 2>/dev/null
  return 0
}

# curl | sh 的时候,脚本本身是从 stdin 读进来的:我们一 exit,管道读端就关了,curl 还在写剩下的
# 内容就吃一个 EPIPE,于是用户在我们那句中文错误下面又看到一行莫名其妙的
# `curl: (23) Failure writing output to destination`(真机截图里就是这样,很容易被当成"下载失败")。
# 退出前把 stdin 剩下的内容读完,curl 就能正常写完、安静退出。只在 stdin 不是终端时做 ——
# 交互式跑 `sh install.sh` 时 stdin 是终端,cat 会一直等输入,那就真卡死了。
# ---- openbox-env-report:start ----
# 这一段在 install.sh / update.sh / uninstall.sh 三份里**一模一样**,由
# panel/server/system/script-parity.test.mjs 守着逐字相同。
#
# 装不上 / 升不上时把环境摊开来打一遍。起因是 GitHub #191:用户只看到一句「无法创建临时目录」,
# 我这边既不知道 /opt 为什么写不了,也没法让他一次就把该给的信息给全,来回问了好几轮还是靠猜。
# 这里的每一行都是排查时真会问的东西,而且全部容错——诊断信息自己出错绝不能把退出流程再搞砸。
openbox_env_report() {
  [ "${ENV_REPORT_ON:-0}" = "1" ] || return 0
  _er_root_parent=$(dirname -- "$INSTALL_ROOT")
  {
    echo ""
    echo "---- 环境信息(反馈问题时请连同上面的错误一起贴出来)----"
    echo "固件: $(sed -n 's/^DISTRIB_DESCRIPTION=//p' /etc/openwrt_release 2>/dev/null | tr -d "\"'" | head -n 1)"
    echo "系统: $(sed -n 's/^PRETTY_NAME=//p' /etc/os-release 2>/dev/null | tr -d "\"'" | head -n 1)  服务管理: $([ -d /run/systemd/system ] && echo systemd || echo procd)"
    echo "内核: $(uname -r 2>/dev/null)  架构: $(uname -m 2>/dev/null)"
    echo "安装目录: $INSTALL_ROOT"
    echo "$_er_root_parent 所在文件系统: $(awk -v d="$_er_root_parent" '{ mp=$2; if (mp=="/" || index(d"/", mp"/")==1) { if (length(mp) > bl) { bl=length(mp); best=$1" 挂在 "mp" ("$3", "$4")" } } } END { print best }' /proc/mounts 2>/dev/null)"
    echo "$_er_root_parent 空间: $(df -Pk "$_er_root_parent" 2>/dev/null | awk 'END {printf "%s MB 可用 / 共 %s MB", int($4/1024), int($2/1024)}')"
    echo "$_er_root_parent 属性: $(ls -ld "$_er_root_parent" 2>&1 | head -n 1)"
    # 逐个试候选临时目录:这是 #191 那类故障最直接的证据
    for _er_c in ${OPENBOX_TMPDIR:+"$OPENBOX_TMPDIR"} "$_er_root_parent" /var/tmp /root /tmp; do
      [ -n "$_er_c" ] || continue
      _er_probe="$_er_c/.open-box-wtest.$$"
      rm -rf "$_er_probe" 2>/dev/null
      if _er_err=$( ( umask 077; mkdir -p "$_er_probe" ) 2>&1 ); then
        rmdir "$_er_probe" 2>/dev/null
        echo "可写检查 $_er_c: 可以建目录"
      else
        echo "可写检查 $_er_c: $_er_err"
      fi
    done
    echo "内存: $(awk '/^MemAvailable:/ {printf "%d MB 可用", $2/1024}' /proc/meminfo 2>/dev/null)"
    # 必需的只有 tar、gzip 和 curl / wget 其中一个;其余要么有退路(mktemp、ss / netstat),要么只在特定平台用(uci、nft)。
    # 以前一律写「缺少的命令」,好几个人把「ss」当成了安装失败的原因(GitHub #248 #250 #255)
    _er_need=""
    _er_opt=""
    for _er_t in tar gzip; do
      command -v "$_er_t" >/dev/null 2>&1 || _er_need="$_er_need $_er_t"
    done
    command -v curl >/dev/null 2>&1 || command -v wget >/dev/null 2>&1 || _er_need="$_er_need curl/wget"
    for _er_t in mktemp ss netstat uci nft; do
      command -v "$_er_t" >/dev/null 2>&1 || _er_opt="$_er_opt $_er_t"
    done
    [ -n "$_er_need" ] && echo "缺少必需的命令:$_er_need"
    [ -n "$_er_opt" ] && echo "未安装的可选命令(不影响安装):$_er_opt"
    echo "----------------------------------------------------"
  } >&2
  return 0
}
# ---- openbox-env-report:end ----

# ---- openbox-tmp-parent:start ----
# 这一段在 install.sh / update.sh / uninstall.sh 三份里**一模一样**(三个脚本各自单独 curl 下来跑,
# 没法共用文件),由 panel/server/system/script-parity.test.mjs 守着逐字相同。
#
# 临时目录默认放在安装目录所在的持久化分区(/opt):下载包上百 MB,塞进 /tmp 的 tmpfs 会吃光内存。
# 但不是每台机器的 /opt 都能写 —— iStoreOS 25.12.5 上就建不了目录,老版本直接 die「无法创建临时
# 目录」,用户连装都装不上(GitHub #191)。所以按顺序试几个位置,挑第一个真能创建目录的;
# 一个都不行才报错,并且把最后一次的真实报错带出来,不再只甩一句"无法创建"。
openbox_tmp_probe_err=""
openbox_pick_tmp_parent() {
  _optp_install_parent=$(dirname -- "$INSTALL_ROOT")
  openbox_tmp_probe_err=""
  for _optp in ${OPENBOX_TMPDIR:+"$OPENBOX_TMPDIR"} "$_optp_install_parent" /var/tmp /root /tmp; do
    [ -n "$_optp" ] || continue
    mkdir -p "$_optp" 2>/dev/null || continue
    _optp_probe="$_optp/.open-box-wtest.$$"
    rm -rf "$_optp_probe" 2>/dev/null
    openbox_tmp_probe_err=$( ( umask 077; mkdir "$_optp_probe" ) 2>&1 ) || continue
    rmdir "$_optp_probe" 2>/dev/null
    printf '%s\n' "$_optp"
    return 0
  done
  return 1
}
# ---- openbox-tmp-parent:end ----

drain_stdin() {
  [ -t 0 ] && return 0
  # 必须有时间上限:stdin 是一个"开着但永远不来数据也不关"的管道时(从别的脚本里调、
  # 某些自动化环境),无限制的 cat 会把脚本挂死——本地实测就卡住过。curl | sh 的场景里
  # 剩下的脚本内容早就排在管道里了,几秒足够读完。
  if command -v timeout >/dev/null 2>&1; then
    timeout 3 cat >/dev/null 2>&1
    return 0
  fi
  # 没有 timeout 就退回 read -t(busybox ash 支持;dash 不支持会立刻失败,那就干脆不排空:
  # 顶多是 curl 再报一次 23,总比挂死强)
  while IFS= read -r -t 1 _ds_line 2>/dev/null; do :; done
  return 0
}

die() {
  echo "[open-box] 错误:$*" >&2
  write_status failed "$*"
  openbox_env_report
  drain_stdin
  exit 1
}

usage() {
  cat <<'EOF'
用法: sh uninstall.sh [--purge] [--detach] [--force]

  --purge     同时删除 /opt/open-box/data(数据库、订阅、规则集等)。默认保留。
  --detach    交给后台进程执行,自己立即返回;进度写进
              /tmp/openbox-uninstall.status,输出写进同名 .log。
  --force     网络还原核对没通过时也继续删文件(默认会停下并保留 init 脚本,方便重试)。
  -h, --help  显示本帮助
EOF
}

safe_rm_rf() {
  target="$1"
  if [ -z "$target" ] || [ "$target" = "/" ]; then
    die "内部错误:拒绝删除空路径或根目录"
  fi
  rm -rf -- "$target"
}

# 本脚本现在会随发布包铺到 /opt/open-box/uninstall.sh(LuCI 兜底页要能在没有外网
# 时调起卸载)。但它接下来要删除的正是自己所在的目录——busybox ash 是边读边执行
# 脚本文件的,删掉正在执行的文件属于自找麻烦。所以:若发现自己就在安装目录里,
# 先把自己复制到安装目录旁的持久化临时目录,再从那里重新执行,原地那份随目录一起被删掉即可。
if [ "${OPENBOX_UNINSTALL_RELOCATED:-0}" != "1" ]; then
  case "$0" in
    "$INSTALL_ROOT"/*)
      UNINSTALL_TMP_PARENT=$(openbox_pick_tmp_parent) || die "找不到可写的临时目录(依次试过 ${OPENBOX_TMPDIR:+${OPENBOX_TMPDIR}、}$(dirname -- "$INSTALL_ROOT")、/var/tmp、/root、/tmp)。最后一次的错误:${openbox_tmp_probe_err:-未知}。"
      _self_copy="$UNINSTALL_TMP_PARENT/.openbox-uninstall.$$.sh"
      cp -f -- "$0" "$_self_copy" || die "无法复制卸载脚本到临时目录:$UNINSTALL_TMP_PARENT,请改用:wget -O- <脚本地址> | sh"
      chmod +x "$_self_copy" 2>/dev/null || true
      OPENBOX_UNINSTALL_RELOCATED=1
      export OPENBOX_UNINSTALL_RELOCATED
      exec sh "$_self_copy" "$@"
      ;;
  esac
else
  # 迁移后的这一份跑完就把自己删掉,不在 /tmp 里留垃圾。
  trap 'rm -f -- "$0"' EXIT
fi

while [ $# -gt 0 ]; do
  case "$1" in
    --purge)
      PURGE=1
      shift
      ;;
    --detach)
      DETACH=1
      shift
      ;;
    --force)
      FORCE=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      die "未知参数:$1(可用 --detach、--purge、--force;--help 查看用法)"
      ;;
  esac
done

check_root() {
  [ "$(id -u)" = "0" ] || die "请以 root 身份运行本脚本。"
}

# 跑在哪种系统上。OpenWrt(procd / uci / LuCI)是原生形态;Debian / Ubuntu(systemd)2026-09 起也能装:
# 服务由 systemd 管(debian/systemd/*.service),面板用 debian/bin/ 下的 systemctl 包装脚本代替 /etc/init.d,
# 没有 LuCI、没有 dnsmasq 分流、防火墙自理(README 有说明)。两种都不是就拒绝。
PLATFORM=""
detect_platform() {
  if [ -r /etc/openwrt_release ]; then
    PLATFORM="openwrt"
    CORE_SVC=/etc/init.d/openbox
    PANEL_SVC=/etc/init.d/openbox-panel
    CLI_LINK=/usr/bin/open-box
  elif [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1; then
    PLATFORM="systemd"
    CORE_SVC="$INSTALL_ROOT/debian/bin/openbox-ctl"
    PANEL_SVC="$INSTALL_ROOT/debian/bin/openbox-panel-ctl"
    CLI_LINK=/usr/local/bin/open-box
  else
    die "未检测到 OpenWrt(缺少 /etc/openwrt_release),也不是 systemd 系统。Open-Box 支持 OpenWrt 路由器和 Debian / Ubuntu(systemd)。"
  fi
}

# ---- openbox-net-verify:start ----
# 卸载时的网络还原:后端 cleanup、核对、兜底修复。这一段只依赖 uci / ip / nft / pidof 和下面两个变量,
# 测试(backend/scripts/dns-verify/uninstall-net-verify-test.sh)会把它单独摘出来、用假的 uci 跑。
OB_KERNEL_DNS='127.0.0.1#7853'
OB_TUN=openbox-tun
OB_SYS_NET=/sys/class/net
OB_VTERM_NS=obterm
OB_VTERM_IFS="obtv-h obtv-t"
OB_NET_PROBLEMS=""
# 同一批问题的单行版本:die 写进 /tmp/openbox-uninstall.status 的 message 只能一行
# (面板 parseUninstallStatus 按行读 key=value),所以这里顺手拼一份,面板上才看得到「坏在哪几项」。
OB_NET_SUMMARY=""
# 调用后端 cleanup 之前留的证据:后端的 Revert 第一步就删 data/dnsmasq-takeover.txt
# (dnstakeover.go restoreLocked),不管 uci 到底还原成没成功;之后再想判断只能靠这份副本。
# 只有里面写着 noresolv=1,才说明「这个 noresolv 是我们写上去的」——文件存在只能证明接管过,
# 证明不了 noresolv 归我们,而卸载不该删用户自己设的东西。
# 卸载里唯一一处「不是重放快照」的改动(去 noresolv),靠的就是这一行证据;拿不到证据就不动,
# 交给核对拦住并讲清楚,绝不靠猜。
OB_TOOK_NORESOLV=0
# cleanup 第一步就会删掉那个文件,先把内容抄一份,后面取证只看这份副本。
OB_TAKEOVER_SNAPSHOT="/tmp/openbox-takeover.precleanup.txt"

ob_problem() {
  OB_NET_PROBLEMS="$OB_NET_PROBLEMS
  - $*"
  if [ -n "$OB_NET_SUMMARY" ]; then
    OB_NET_SUMMARY="$OB_NET_SUMMARY;$*"
  else
    OB_NET_SUMMARY="$*"
  fi
  warn "$*"
}

# 后端自己撤销它做过的改动(openbox-panel 的 cleanup 子命令,M6 第五节)。退出码非 0 不终止卸载:
# 后面有 shell 版还原 + 核对兜底;但要把原因留在日志里。限时 90 秒,别让一个卡住的子命令把卸载挂死。
ob_backend_cleanup() {
  # 先留证据,再看能不能调 cleanup:cleanup 会删掉那个状态文件,而它是
  # 「这次有没有我们留下的 dnsmasq 残留」的唯一凭据。cleanup 不在(半装)、失败、超时,都还要靠它。
  # 内容也抄一份:光有文件不足以证明 noresolv 是我们写的,得看里面有没有 noresolv=1 那一行。
  if [ -f "$INSTALL_ROOT/data/dnsmasq-takeover.txt" ]; then
    cp -f "$INSTALL_ROOT/data/dnsmasq-takeover.txt" "$OB_TAKEOVER_SNAPSHOT" 2>/dev/null || true
    if grep -qx 'noresolv=1' "$OB_TAKEOVER_SNAPSHOT" 2>/dev/null; then
      OB_TOOK_NORESOLV=1
    fi
  fi
  _obc_bin="$INSTALL_ROOT/bin/openbox-panel"
  [ -x "$_obc_bin" ] || return 0
  _obc_to=""
  command -v timeout >/dev/null 2>&1 && _obc_to="timeout 90"
  # shellcheck disable=SC2086
  if $_obc_to "$_obc_bin" cleanup -data-dir "$INSTALL_ROOT/data" -install-root "$INSTALL_ROOT" 2>&1 | sed 's/^/[open-box] cleanup: /'; then
    :
  fi
  return 0
}

# dnsmasq 读的 conf-dir 候选:uci 的 confdir、按段名推出来的 /tmp/dnsmasq.<段>.d、通配、/etc/dnsmasq.d、主配置里的 conf-dir=
ob_dnsmasq_dirs() {
  _obd_c="$(uci -q get dhcp.@dnsmasq[0].confdir 2>/dev/null | cut -d, -f1)"
  [ -n "$_obd_c" ] && echo "$_obd_c"
  _obd_s="$(uci -q show dhcp.@dnsmasq[0] 2>/dev/null | sed -n 's/^dhcp\.\([^.=]*\)=dnsmasq.*/\1/p' | head -n 1)"
  [ -n "$_obd_s" ] && echo "/tmp/dnsmasq.$_obd_s.d"
  for _obd_d in /tmp/dnsmasq*.d /etc/dnsmasq.d; do
    [ -d "$_obd_d" ] && echo "$_obd_d"
  done
  for _obd_m in /var/etc/dnsmasq.conf.* /etc/dnsmasq.conf; do
    [ -f "$_obd_m" ] || continue
    sed -n 's/^[[:space:]]*conf-dir=\([^,[:space:]]*\).*/\1/p' "$_obd_m" 2>/dev/null
  done
}

# 我们的受管文件还在不在:open-box.conf(按域名转发 / rebind 例外 / 查询日志,整个文件都是我们的)
# 和 openbox-dns.conf(自研后端的接管,只认第一行带标记的)
ob_dnsmasq_conf_leftovers() {
  for _obl_d in $(ob_dnsmasq_dirs | sort -u); do
    [ -f "$_obl_d/open-box.conf" ] && echo "$_obl_d/open-box.conf"
    if [ -f "$_obl_d/openbox-dns.conf" ] && head -n 1 "$_obl_d/openbox-dns.conf" 2>/dev/null | grep -q '^# openbox-dns-takeover:'; then
      echo "$_obl_d/openbox-dns.conf"
    fi
  done
}

ob_uci_servers() { uci -q get dhcp.@dnsmasq[0].server 2>/dev/null; }

# dnsmasq 起不来时会去读的 resolv 文件。没设 resolvfile 就是 OpenWrt 的默认
# /tmp/resolv.conf.d/resolv.conf.auto(由 netifd 按 WAN 下发写)。
ob_dnsmasq_resolvfile() {
  _obrf="$(uci -q get dhcp.@dnsmasq[0].resolvfile 2>/dev/null)"
  if [ -n "$_obrf" ]; then
    echo "$_obrf"
  else
    echo "/tmp/resolv.conf.d/resolv.conf.auto"
  fi
}

# 给定「还原之后」的 server 列表和 noresolv,判断 dnsmasq 还能不能找到上游。
# 判据照 dnsmasq 自己的回退顺序:显式 server 非空 → 有;noresolv=1 → 只认 server;
# 否则看 resolvfile(未设 = /tmp/resolv.conf.d/resolv.conf.auto)里有没有 nameserver。
# $1 = server 列表(空格分隔) $2 = noresolv(空 = 没设)
ob_servers_have_upstream() {
  [ -n "$1" ] && return 0
  [ "$2" = "1" ] && return 1
  _obsu_rf="$(ob_dnsmasq_resolvfile)"
  [ "$_obsu_rf" = "/dev/null" ] && return 1
  [ -s "$_obsu_rf" ] && grep -q '^nameserver[[:space:]]' "$_obsu_rf" 2>/dev/null
}

# dnsmasq 现在到底有没有「能用的」上游。只看 server 列表空不空不够,这台旁路由(ipv6 优化脚本)
# 就是把上游固化成 server + noresolv=1 + resolvfile=/dev/null:摘掉我们的条目、删掉 noresolv 之后,
# server 仍然是空的,而 resolvfile 指向 /dev/null —— 配置看着干净,DNS 全死。
ob_dnsmasq_has_upstream() {
  ob_servers_have_upstream "$(ob_uci_servers)" "$(uci -q get dhcp.@dnsmasq[0].noresolv 2>/dev/null)"
}

# 这台机器的 dnsmasq 本来就该在跑吗:init 脚本在、并且开机自启开着。DNS / DHCP 交给 AdGuard Home 等别的程序、
# 把 dnsmasq 关掉的路由器上,dnsmasq 没在跑是正常的——不能因此拦住卸载,更不能替用户把它拉起来(会抢 53 端口)。
ob_dnsmasq_expected() {
  [ -x /etc/init.d/dnsmasq ] && /etc/init.d/dnsmasq enabled >/dev/null 2>&1
}

ob_uci_has_kernel_upstream() {
  for _obu_v in $(ob_uci_servers); do
    case "$_obu_v" in *"$OB_KERNEL_DNS") return 0 ;; esac
  done
  return 1
}

# 内核那条已经被摘掉了,但 noresolv=1 还留着、server 又是空的:结果和「还指着内核」一样,
# 都是全 LAN 无解析,只是少了一步。真机上很常见——后端 Revert 的「无备份」分支只 del_list
# 我们那一行,不碰 noresolv,摘完就报成功了。判据用调用 cleanup 之前抄下的接管记录:
# cleanup 的第一步就是删 data/dnsmasq-takeover.txt,事后没法再从文件判断到底接管过没有;
# 而且必须是记录里明确写了 noresolv=1 —— 只证明「接管过」不够,用户自己设的 noresolv 不能动。
ob_uci_stranded_noresolv() {
  [ "$OB_TOOK_NORESOLV" = "1" ] || return 1
  [ -z "$(ob_uci_servers)" ] || return 1
  [ "$(uci -q get dhcp.@dnsmasq[0].noresolv 2>/dev/null)" = "1" ]
}

# 停服务之前先算一遍:停掉、还原之后,dnsmasq 还能不能找到上游。算出来「不能」就别开始——
# 服务一停网络就断了,后面再怎么核对都只是亡羊补牢(真机上「卸载完还得修网络」就是这么来的)。
# 判的是「修复之后」的状态,不是「现在」:
#   有备份 → 还原成备份里的上游(过滤掉我们那条),备份里也空了就等于没有上游、要靠 resolv.conf;
#   无备份 → 现在的 uci 去掉我们那条;
# 两种都再套一遍 repair 的规则(列表空了 noresolv 也会被去掉),最后看 resolvfile 能不能兜住。
ob_dns_would_survive() {
  [ "$PLATFORM" = "openwrt" ] && command -v uci >/dev/null 2>&1 || return 0
  # dnsmasq 本来就不归它管(DNS 交给 AdGuard 等):停了也不影响解析,不该拦
  ob_dnsmasq_expected || return 0
  _obw_servers=""
  _obw_nr=""
  if [ -f "$INSTALL_ROOT/data/dnsmasq-backup.txt" ]; then
    while IFS= read -r _obw_line || [ -n "$_obw_line" ]; do
      case "$_obw_line" in
        *.server=*)
          _obw_rhs="${_obw_line#*.server=}"
          while [ -n "$_obw_rhs" ]; do
            case "$_obw_rhs" in
              "'"*) _obw_rhs="${_obw_rhs#\'}"; _obw_v="${_obw_rhs%%\'*}"; _obw_rhs="${_obw_rhs#*\'}"; _obw_rhs="${_obw_rhs# }" ;;
              *) _obw_v="$_obw_rhs"; _obw_rhs="" ;;
            esac
            case "$_obw_v" in
              ""|*"$OB_KERNEL_DNS") ;;
              *) _obw_servers="$_obw_servers $_obw_v" ;;
            esac
          done
          ;;
        *.noresolv=*)
          _obw_nr="${_obw_line#*.noresolv=}"; _obw_nr="${_obw_nr#\'}"; _obw_nr="${_obw_nr%\'}"
          ;;
      esac
    done < "$INSTALL_ROOT/data/dnsmasq-backup.txt"
  else
    for _obw_v in $(ob_uci_servers); do
      case "$_obw_v" in *"$OB_KERNEL_DNS") ;; *) _obw_servers="$_obw_servers $_obw_v" ;; esac
    done
    _obw_nr="$(uci -q get dhcp.@dnsmasq[0].noresolv 2>/dev/null)"
  fi
  # 和 ob_net_repair 一致:列表空了 noresolv 会被去掉,只剩 resolvfile 兜底
  if [ -z "$(echo $_obw_servers)" ]; then
    _obw_nr=""
  fi
  # 上面两个分支都可能以非 0 结束(while read 读到 EOF 返回 1),set -e 下不能让它把卸载杀掉
  :
  ob_servers_have_upstream "$_obw_servers" "$_obw_nr"
}

# 按备份把 dnsmasq 的 server / noresolv 还原(丢掉备份里混进来的内核上游),和 init 脚本 openbox_cleanup 同一语义。
ob_restore_dnsmasq_from_backup() {
  _obr_bk="$INSTALL_ROOT/data/dnsmasq-backup.txt"
  [ -f "$_obr_bk" ] || return 1
  uci -q delete dhcp.@dnsmasq[0].server || true
  uci -q delete dhcp.@dnsmasq[0].noresolv || true
  _obr_nr=""
  _obr_had_ours=""
  while IFS= read -r _obr_line || [ -n "$_obr_line" ]; do
    case "$_obr_line" in
      *.server=*)
        _obr_rhs="${_obr_line#*.server=}"
        while [ -n "$_obr_rhs" ]; do
          case "$_obr_rhs" in
            "'"*) _obr_rhs="${_obr_rhs#\'}"; _obr_val="${_obr_rhs%%\'*}"; _obr_rhs="${_obr_rhs#*\'}"; _obr_rhs="${_obr_rhs# }" ;;
            *) _obr_val="$_obr_rhs"; _obr_rhs="" ;;
          esac
          case "$_obr_val" in
            *"$OB_KERNEL_DNS") _obr_had_ours=1; _obr_val="" ;;
          esac
          [ -n "$_obr_val" ] && uci -q add_list dhcp.@dnsmasq[0].server="$_obr_val"
        done
        ;;
      *.noresolv=*)
        _obr_nr="${_obr_line#*.noresolv=}"; _obr_nr="${_obr_nr#\'}"; _obr_nr="${_obr_nr%\'}"
        ;;
    esac
  done < "$_obr_bk"
  # 备份里只有我们自己的条目(重装时在「上次没收干净」的状态下拍的):过滤之后一个上游都不剩,
  # 这时候再把 noresolv=1 写回去,就是「既不许读 resolv.conf、也没有上游」——比不还原还坏。
  # 和后端 readBaseline 的 backupHadOurs 处理、init 脚本拍备份时的过滤是同一套判据。
  if [ -n "$_obr_had_ours" ] && [ -z "$(ob_uci_servers)" ] && [ "$_obr_nr" = "1" ]; then
    _obr_nr=""
  fi
  [ -n "$_obr_nr" ] && uci -q set dhcp.@dnsmasq[0].noresolv="$_obr_nr"
  return 0
}

# 把 dnsmasq 重启到「真的在跑」;起不来再试一次,还不行就报告失败
ob_dnsmasq_restart() {
  /etc/init.d/dnsmasq restart >/dev/null 2>&1 || true
  sleep 1
  pidof dnsmasq >/dev/null 2>&1 && return 0
  sleep 2
  pidof dnsmasq >/dev/null 2>&1 && return 0
  /etc/init.d/dnsmasq restart >/dev/null 2>&1 || true
  sleep 1
  pidof dnsmasq >/dev/null 2>&1
}

# 兜底修复:到这里 stop 已经跑过。凡是还留着的,就地处理。每一步都容错——修复自己出错不能把卸载杀掉。
ob_net_repair() {
  # 1. 隧道网卡 / 虚拟终端:内核和面板都停了,这些不该再存在
  if command -v ip >/dev/null 2>&1; then
    if [ -e "$OB_SYS_NET/$OB_TUN" ]; then
      ip link del "$OB_TUN" >/dev/null 2>&1 || true
    fi
    if ip netns list 2>/dev/null | awk '{print $1}' | grep -qx "$OB_VTERM_NS"; then
      ip netns del "$OB_VTERM_NS" >/dev/null 2>&1 || true
    fi
    for _obp_if in $OB_VTERM_IFS; do
      [ -e "$OB_SYS_NET/$_obp_if" ] && { ip link del "$_obp_if" >/dev/null 2>&1 || true; }
    done
    # 内核被强杀留下的悬空策略路由
    if [ -x "$INSTALL_ROOT/bin/openbox-panel" ]; then
      "$INSTALL_ROOT/bin/openbox-panel" sweep-iprules >/dev/null 2>&1 || true
    fi
  fi

  # 2. dnsmasq(只有 OpenWrt + uci 才有这回事)
  [ "$PLATFORM" = "openwrt" ] || return 0
  command -v uci >/dev/null 2>&1 || return 0
  _obp_dirty=""
  _obp_left="$(ob_dnsmasq_conf_leftovers)"
  if [ -n "$_obp_left" ]; then
    for _obp_f in $_obp_left; do rm -f "$_obp_f" || true; done
    _obp_dirty=1
  fi
  # 「还指着内核」和「内核那条已摘掉、noresolv 却留着」是同一种结果(全 LAN 无解析),都要处理。
  if ob_uci_has_kernel_upstream || ob_uci_stranded_noresolv; then
    # 有备份就按备份重建(顺手过滤污染、顺手处理「备份里只剩我们的条目」);没有备份才逐条摘,
    # 逐条摘只认我们自己那一行,用户自己的上游不动。
    if ! ob_restore_dnsmasq_from_backup; then
      for _obp_v in $(ob_uci_servers); do
        case "$_obp_v" in *"$OB_KERNEL_DNS") uci -q del_list dhcp.@dnsmasq[0].server="$_obp_v" || true ;; esac
      done
    fi
    # 折腾完仍然没有可用上游(server 空 + resolvfile=/dev/null 这种),就把 noresolv 去掉,
    # 让 dnsmasq 回退到 WAN 下发的 resolv.conf。但前提是接管记录里写着 noresolv=1 ——
    # 那是「这个 noresolv 是我们加的」的唯一证据。证据拿不到就不动:用户自己设的 noresolv
    # 删了就是改了人家的网络,宁可让下面的核对报出来、停下来讲清楚。
    # 去完还是没有上游,那就是真的没上游了——不假装修好。
    if [ "$OB_TOOK_NORESOLV" = "1" ] \
       && [ "$(uci -q get dhcp.@dnsmasq[0].noresolv 2>/dev/null)" = "1" ] \
       && ! ob_dnsmasq_has_upstream; then
      uci -q delete dhcp.@dnsmasq[0].noresolv || true
    fi
    if [ -n "$(uci -q changes dhcp 2>/dev/null)" ]; then
      if uci -q commit dhcp; then
        rm -f "$INSTALL_ROOT/data/dnsmasq-backup.txt"
      else
        uci -q revert dhcp || true
      fi
    fi
    _obp_dirty=1
  fi
  # dnsmasq 没在跑(上一次重启中途被打断之类)也要拉起来:它是全 LAN 的 DNS 和 DHCP
  if ob_dnsmasq_expected && { [ -n "$_obp_dirty" ] || ! pidof dnsmasq >/dev/null 2>&1; }; then
    ob_dnsmasq_restart || true
  fi
  rm -f /var/run/dnsmasq/open-box-query.log /var/run/openbox-dnsmasq.log 2>/dev/null || true
  return 0
}

# 核对:全部通过返回 0;有残留就把每一项记进 OB_NET_PROBLEMS 并返回 1。
ob_net_verify() {
  OB_NET_PROBLEMS=""
  OB_NET_SUMMARY=""
  if [ "$PLATFORM" = "openwrt" ] && command -v uci >/dev/null 2>&1; then
    ob_uci_has_kernel_upstream && ob_problem "dnsmasq 的上游里仍有 $OB_KERNEL_DNS(内核已停,全 LAN 会没有 DNS):uci show dhcp.@dnsmasq[0]"
    _obv_left="$(ob_dnsmasq_conf_leftovers)"
    [ -n "$_obv_left" ] && ob_problem "dnsmasq 的受管配置文件仍在:$(echo $_obv_left)"
    # 这一条看的是「真有没有上游」,不是「某个键删干净了没有」:server 空 + noresolv 删掉,
    # 在 resolvfile=/dev/null 的机器上依然是死配置(见 ob_dnsmasq_has_upstream 的注释)。
    # dnsmasq 本来就没启用的机器(53 端口交给 AdGuard Home)不算问题——它不解析也不影响谁。
    if ob_dnsmasq_expected && ! ob_dnsmasq_has_upstream; then
      ob_problem "dnsmasq 没有任何可用上游(server 列表是空的,resolvfile=$(ob_dnsmasq_resolvfile) 里也没有 nameserver):LAN 上的设备会完全解析不了域名"
    fi
    if ob_dnsmasq_expected && ! pidof dnsmasq >/dev/null 2>&1; then
      ob_problem "dnsmasq 没有在运行(DNS / DHCP 全停):/etc/init.d/dnsmasq restart"
    fi
  fi
  if command -v ip >/dev/null 2>&1; then
    [ -e "$OB_SYS_NET/$OB_TUN" ] && ob_problem "隧道网卡 $OB_TUN 仍存在"
    ip netns list 2>/dev/null | awk '{print $1}' | grep -qx "$OB_VTERM_NS" && ob_problem "虚拟终端的网络命名空间 $OB_VTERM_NS 仍存在"
    for _obv_if in $OB_VTERM_IFS; do
      [ -e "$OB_SYS_NET/$_obv_if" ] && ob_problem "虚拟终端的网卡 $_obv_if 仍存在"
    done
  fi
  [ -z "$OB_NET_PROBLEMS" ]
}
# ---- openbox-net-verify:end ----

# 卸载真正开工前打开环境信息(参数错误不打)
ENV_REPORT_ON=1
check_root
detect_platform

if [ ! -e "$INSTALL_ROOT" ]; then
  info "未检测到 Open-Box 安装($INSTALL_ROOT 不存在),无需卸载。"
  exit 0
fi

# ---------- 被 rpcd 直接调起时,自己补上 --detach ----------
# 页面那边的 --detach 只对"新页面"生效,而 LuCI 的视图 JS 是浏览器缓存的静态文件:升级之后
# 用户浏览器里往往还是旧版 status.js,照样同步调用本脚本 —— 真机上就是这么中招的:旧页面报
# 「XHR request timed out」,后台却把整个安装删干净了。所以这里加一道与页面无关的兜底:父进程
# 是 rpcd 就当作带了 --detach。这样旧页面拿到的是一个秒回的成功结果,不会再报超时;SSH 下跑
# (父进程是 shell)行为完全不变,交互问"data 留不留"照旧。
if [ "$DETACH" = "0" ] && [ "$(cat "/proc/$PPID/comm" 2>/dev/null)" = "rpcd" ]; then
  DETACH=1
fi

# ---------- --detach:派生后台子进程,自己立刻返回 ----------
# 和 update.sh 同一套做法:先把 starting 写进状态文件(页面轮询马上有东西看),再 setsid / 双重 fork
# 把真正干活的那份放到后台、脱离 fs.exec 的会话,这样 rpcd 那条 XHR 超时、连接被切断也不会打断卸载。
# 注意自迁移副本($0 在 /opt 下的那份)的删除 trap:派发进程退出时不能删,不然把 worker 的脚本文件删了。
if [ "$DETACH" = "1" ]; then
  STATUS_ON=1
  write_status starting ""
  STATUS_ON=0
  trap - EXIT
  _detach_args=""
  [ "$PURGE" -eq 1 ] && _detach_args="--purge"
  [ "$FORCE" -eq 1 ] && _detach_args="$_detach_args --force"
  # setsid 也套一层子壳 ( … & ):worker 直接挂在派发进程底下时,rpcd 的 fs.exec 一直不回话(GitHub #469,见 update.sh)
  if command -v setsid >/dev/null 2>&1; then
    # shellcheck disable=SC2086
    ( setsid sh "$0" $_detach_args >"$UNINSTALL_LOG" 2>&1 </dev/null & )
  elif command -v busybox >/dev/null 2>&1 && busybox setsid true 2>/dev/null; then
    # shellcheck disable=SC2086
    ( busybox setsid sh "$0" $_detach_args >"$UNINSTALL_LOG" 2>&1 </dev/null & )
  else
    # 没有 setsid 的极简固件:双重 fork、忽略挂断信号,同样不把 worker 留在前台会话里。有 nohup 就套上;
    # 连 nohup 都没有的固件(#406)直接起 sh
    _ob_nohup=""
    if command -v nohup >/dev/null 2>&1; then _ob_nohup="nohup"; fi
    (
      trap '' HUP
      (
        trap '' HUP
        # shellcheck disable=SC2086
        $_ob_nohup sh "$0" $_detach_args >"$UNINSTALL_LOG" 2>&1 </dev/null &
      ) >/dev/null 2>&1 &
    ) >/dev/null 2>&1 &
  fi
  info "卸载已在后台开始,进度见 ${STATUS_PATH}。"
  exit 0
fi

# 到这里就是真正干活的进程(同步调用,或 --detach 派生出来的那个):从现在起写进度
STATUS_ON=1
write_status starting ""

# ---------- 动服务之前:先算停完还上不上得了网 ----------
# 这一步在停止任何服务之前。服务一停,网络就已经断了——事后的「核对 + 修复」只能拦住继续删文件,
# 拦不住已经断掉的 DNS;真机上遇到的正是这个顺序问题。算不出可用上游就原地退出,什么都不改。
if ! ob_dns_would_survive; then
  if [ "$FORCE" -eq 1 ]; then
    warn "停掉 Open-Box 之后 dnsmasq 会没有任何可用上游,但指定了 --force,继续。"
  else
    die "停掉 Open-Box 之后 dnsmasq 会没有任何可用上游(resolvfile=$(ob_dnsmasq_resolvfile) 里读不到 nameserver,备份和 uci 里也没有你自己的上游),继续会让路由器整个断掉 DNS。已停止,服务和配置都没动。请先给 dnsmasq 配一个上游(或跑一次网络修复脚本)再来卸载;确认无碍可加 --force。"
  fi
fi

# ---------- 停止并禁用两个服务 ----------
# 顺序:先停面板(它是唯一会往 dnsmasq / 防火墙里写接管的后台进程,不先停它,下面撤销的时候它可能又写回去),
# 再让后端自己撤销它做过的系统改动(DNS 接管、虚拟终端的网络命名空间 + veth),最后停内核——
# 内核 stop 时 init 脚本还会再做一遍 shell 版的还原(两份幂等,谁先谁后都行,双保险)。
# 以前这里只有「停服务 + 把所有输出丢掉」,后端那条 cleanup 子命令写了却没人调用,
# 还原失败也没人知道:init 脚本和程序照删不误,留下一个指着死上游的 dnsmasq(用户原话:每次卸载完还要网络修复)。
info "停止服务..."
write_status stopping ""
if [ -x "$PANEL_SVC" ]; then
  "$PANEL_SVC" stop >/dev/null 2>&1 || true
  "$PANEL_SVC" disable >/dev/null 2>&1 || true
fi
ob_backend_cleanup
if [ -x "$CORE_SVC" ]; then
  "$CORE_SVC" stop >/dev/null 2>&1 || true
  "$CORE_SVC" disable >/dev/null 2>&1 || true
fi

# ---------- 核对并兜底还原网络 ----------
# 不信「stop 返回了」:逐项看 dnsmasq / 隧道网卡 / 命名空间 / 防火墙表是不是真的回到了安装前,
# 没回去的就地修;修完还不对,就停在这里(不删 init 脚本和程序),把剩下什么讲清楚。
info "核对网络是否已还原..."
write_status verifying ""
ob_net_repair
if ! ob_net_verify; then
  if [ "$FORCE" -eq 1 ]; then
    warn "网络还原核对未通过,但指定了 --force,继续卸载。"
  else
    # 清单要进 status 的 message(单行),否则面板上只看到「失败」,看不到坏在哪几项。
    # 「服务已停、文件未删」这半卸状态也要写清楚:备份、init 脚本、二进制都还在,start 能回去,
    # 修完再跑一次或 --force 都能继续——这是它可恢复的前提,不写用户就以为只能重装。
    die "网络没有完全还原,为避免留下断网的路由器,已停止卸载:服务已停、init 脚本和程序文件都还在(可 sh /etc/init.d/openbox start 临时恢复,或用 /etc/openbox-restore.sh)。问题:${OB_NET_SUMMARY}。处理完重新执行 sh /opt/open-box/uninstall.sh;确认无碍可加 --force 继续。"
  fi
fi

# ---------- 卸载独有的系统清理:移除面板放行规则 ----------
info "移除防火墙规则..."
write_status firewall ""
# A stopped core keeps only its TUN DNS egress guard for stale DNAT sessions.
# Complete uninstall removes the remaining owned table as well.
if command -v nft >/dev/null 2>&1; then
  nft delete table inet openbox >/dev/null 2>&1 || true
  nft delete table inet openbox_dns_transition >/dev/null 2>&1 || true
fi
if command -v uci >/dev/null 2>&1; then
  # 面板放行、内核 DNS 入站放行、v6 拦截,以及共享网络从 WAN 放行的各服务器端口
  # (firewall.openbox_srv_*)——都是我们写的,一个不留;留着的话以后任何服务占了
  # 那个端口就直接暴露到公网。
  uci -q delete firewall.openbox_panel || true
  uci -q delete firewall.openbox_dns || true
  uci -q delete firewall.openbox_tun_forward || true
  uci -q delete firewall.openbox_tun_docker_forward || true
  uci -q delete firewall.openbox_tun_input || true
  uci -q delete firewall.openbox_v6block || true
  for _ob_rule in $(uci -q show firewall 2>/dev/null | sed -n 's/^firewall\.\(openbox_srv_[A-Za-z0-9_]*\)=rule$/\1/p'); do
    uci -q delete "firewall.$_ob_rule" || true
  done
  # 仅在确有变更时才 commit/reload——避免一次无意义的全 LAN 防火墙重载,也避免
  # 顺带提交用户在别处暂存的改动(与 openwrt/initd/openbox 的 openbox_cleanup 同一套顾虑)。
  if [ -n "$(uci -q changes firewall)" ]; then
    uci -q commit firewall
    /etc/init.d/firewall reload >/dev/null 2>&1 || true
  fi
else
  warn "未找到 uci 命令,跳过防火墙规则清理。"
fi

# ---------- 留一个自救入口 ----------
# 卸载完成之后还可能再出网络问题:重启后 dnsmasq 配置被重新生成、用户又跑了别的 DNS 优化脚本、
# resolv 文件变了。那时 init 脚本和程序都已经删掉,用户只剩「重装一遍」这一条路——而这恰恰是
# 最不该发生的事。所以删之前把「按备份还原 dnsmasq」单独留成一个小脚本,输入用 /etc 那份备份镜像。
# 它不装服务、不常驻、不改别的东西,只在用户手动执行时跑一次。
openbox_leave_restore_helper() {
  [ "$PLATFORM" = "openwrt" ] || return 0
  command -v uci >/dev/null 2>&1 || return 0
  if ! cat > /etc/openbox-restore.sh 2>/dev/null <<'OBRESTORE'
#!/bin/sh
# Open-Box 卸载时留下的 DNS 自救脚本(uninstall.sh 生成,不是常驻服务)。
# 用途:卸载之后 LAN 又解析不了域名时,执行  sh /etc/openbox-restore.sh
# 它只做一件事:把 dnsmasq 的上游从「指向已经不在的内核」改回卸载前的样子。
# 输入是 /etc/openbox-dnsmasq-backup.txt(接管前的基线);没有那份备份时只摘掉我们自己的条目,
# 用户自己配的上游一个字不动。
set -u
BK=/etc/openbox-dnsmasq-backup.txt
OURS='127.0.0.1#7853'
changed=0

servers() { uci -q get dhcp.@dnsmasq[0].server 2>/dev/null; }

has_ours() {
	for v in $(servers); do
		case "$v" in *"$OURS") return 0 ;; esac
	done
	return 1
}

if [ -f "$BK" ]; then
	uci -q delete dhcp.@dnsmasq[0].server
	uci -q delete dhcp.@dnsmasq[0].noresolv
	nr=''
	while IFS= read -r line || [ -n "$line" ]; do
		case "$line" in
			*.server=*)
				rhs=${line#*.server=}
				while [ -n "$rhs" ]; do
					case "$rhs" in
						"'"*) rhs=${rhs#\'}; val=${rhs%%\'*}; rhs=${rhs#*\'}; rhs=${rhs# } ;;
						*) val=$rhs; rhs='' ;;
					esac
					case "$val" in *"$OURS") val='' ;; esac
					[ -n "$val" ] && uci -q add_list dhcp.@dnsmasq[0].server="$val"
				done
				;;
			*.noresolv=*) nr=${line#*.noresolv=}; nr=${nr#\'}; nr=${nr%\'} ;;
		esac
	done < "$BK"
	[ -n "$nr" ] && uci -q set dhcp.@dnsmasq[0].noresolv="$nr"
	changed=1
elif has_ours; then
	for v in $(servers); do
		case "$v" in *"$OURS") uci -q del_list dhcp.@dnsmasq[0].server="$v" ;; esac
	done
	changed=1
fi

if [ "$changed" = 1 ] && [ -n "$(uci -q changes dhcp 2>/dev/null)" ]; then
	if uci -q commit dhcp; then
		/etc/init.d/dnsmasq restart >/dev/null 2>&1 || true
	else
		uci -q revert dhcp
		echo "还原失败:uci commit dhcp 没成功(闪存写满?),配置未改动。" >&2
		exit 1
	fi
fi

if [ -n "$(servers)" ]; then
	echo "dnsmasq 上游:$(servers)"
elif [ "$(uci -q get dhcp.@dnsmasq[0].noresolv 2>/dev/null)" = "1" ]; then
	echo "dnsmasq 仍是 noresolv=1 且没有上游,请手动检查 /etc/config/dhcp。" >&2
	exit 1
else
	echo "dnsmasq 没有显式上游,依赖 resolvfile;若仍解析不了,检查 WAN 下发 DNS。"
fi
OBRESTORE
  then
    warn "没能留下 /etc/openbox-restore.sh(不影响卸载)"
    return 0
  fi
  chmod 0755 /etc/openbox-restore.sh 2>/dev/null || true
  info "已留下 DNS 自救脚本:/etc/openbox-restore.sh"
}

# ---------- 删除 init 脚本与 LuCI 三文件 ----------
info "删除 init 脚本与 LuCI 文件..."
write_status files ""
openbox_leave_restore_helper
rm -f /etc/init.d/openbox /etc/init.d/openbox-panel
# Debian / Ubuntu:systemd 单元和 /usr/local/bin 下的命令行软链接
if [ "$PLATFORM" = "systemd" ]; then
  rm -f /etc/systemd/system/openbox.service /etc/systemd/system/openbox-panel.service
  systemctl daemon-reload >/dev/null 2>&1 || true
  [ -L /usr/local/bin/open-box ] && rm -f /usr/local/bin/open-box
fi
# main.js 是现名,status.js 是 v0.1.215 及更早的旧名 —— 从老版本升上来的机器上两个都可能在,
# 一个都不能留(留下的那个会让 LuCI 以为插件还在)。
rm -f /www/luci-static/resources/view/openbox/main.js /www/luci-static/resources/view/openbox/status.js
# 目录本身也要删:留着一个空的 openbox/ 目录既不干净,也会让人误以为还装着。
# 用 rmdir 而不是 rm -rf——只在确实空了的时候删,避免误伤别人的东西。
rmdir /www/luci-static/resources/view/openbox 2>/dev/null || true
rm -f /usr/share/luci/menu.d/luci-app-openbox.json
rm -f /usr/lib/lua/luci/controller/openbox_compat.lua
rm -f /usr/share/rpcd/acl.d/luci-app-openbox.json
# 命令行 open-box:只删我们自己建的那个软链接,别人放在那里的真文件不动
[ -L /usr/bin/open-box ] && rm -f /usr/bin/open-box
# 用 -rf 而不是 -f:OpenWrt <=22.03 的 Lua 版 LuCI 里 /tmp/luci-modulecache 是
# 目录,rm -f 对目录返回非零,在 set -eu 下会直接中止脚本(P6 终审 Important 4)。
rm -rf /tmp/luci-*cache* 2>/dev/null || true
# 这里不重启 rpcd(理由见文件末尾):它会清空 LuCI 的全部登录会话,把正在看卸载进度的用户
# 踢回登录页;而且脚本的 stdout 就是 rpcd 的管道,重启它还会让后面的 echo 吃 SIGPIPE。

# ---------- 数据目录:默认保留,--purge 或交互确认后删除 ----------
# 通过 curl | sh 运行时 stdin 是脚本内容本身,不能直接 read;因此改问 /dev/tty——
# 有真实终端就能问到,没有(比如全自动场景,或者 /dev/tty 节点存在但没有控制终端,
# 打开会报 ENXIO)就静默保留默认值(保留 data/)。注意:不能先用 [ -c /dev/tty ]
# 之类的测试来"预判"能不能用——设备节点存在不代表当前进程有控制终端,真正打开
# 才知道;所以直接尝试重定向,并且必须放在 if 的测试位置上,这样即使打开失败,
# set -e 也不会把整个脚本杀掉(杀掉的话就会停在"服务已停、文件已删,但数据目录
# 还没处理"的半吊子状态)。
if [ "$PURGE" -eq 0 ] && [ -e "$INSTALL_ROOT/data" ]; then
  if printf '是否保留 %s/data(数据库、订阅、规则集等)?[Y/n] ' "$INSTALL_ROOT" > /dev/tty 2>/dev/null; then
    if read -r ans < /dev/tty 2>/dev/null; then
      case "$ans" in
        [nN]*) PURGE=1 ;;
        *) PURGE=0 ;;
      esac
    fi
  fi
fi

write_status removing ""
if [ "$PURGE" -eq 1 ]; then
  info "删除 $INSTALL_ROOT(含数据)..."
  safe_rm_rf "$INSTALL_ROOT"
  # --purge 意味着"什么都不留":自救脚本和它依赖的那份备份镜像也一并清掉。
  rm -f /etc/openbox-dnsmasq-backup.txt /etc/openbox-restore.sh 2>/dev/null || true
  echo ""
  echo "Open-Box 已完全卸载(含数据)。"
else
  info "保留 $INSTALL_ROOT/data,删除其余文件..."
  for entry in "$INSTALL_ROOT"/*; do
    [ -e "$entry" ] || continue
    base=$(basename -- "$entry")
    [ "$base" = "data" ] && continue
    safe_rm_rf "$entry"
  done
  # 上面的通配符 "$INSTALL_ROOT"/* 不匹配点开头的文件名,而崩溃中断的升级(断电、
  # OOM-kill)可能残留 "$INSTALL_ROOT/.update-stage.<pid>"(约 200MB,见
  # update.sh 里 cleanup_stale_stage_dirs 的说明)。这里显式清掉,避免用户以为
  # "已卸载、只留了 data/" 但其实还藏着一个隐藏大目录。
  for entry in "$INSTALL_ROOT"/.update-stage.*; do
    [ -e "$entry" ] || continue
    safe_rm_rf "$entry"
  done
  echo ""
  # /etc/openbox-dnsmasq-backup.txt 故意留着:它和 /etc/openbox-restore.sh 是一对,
  # 卸载之后再出 DNS 问题还能按「卸载前的基线」还原一次。只有 --purge 才清掉。
  echo "Open-Box 已卸载,数据保留在 $INSTALL_ROOT/data。"
  echo "如需完全删除,请重新执行: sh uninstall.sh --purge"
fi

# 安装/升级在断电或 OOM-kill 时可能来不及执行 EXIT trap，清理安装目录旁边留下的
# 下载临时目录，避免下次安装因旧包占满持久化分区而再次失败。只匹配 Open-Box
# 自己创建的隐藏目录，不碰用户在同一分区上的其它文件。
for _tmp in ${UNINSTALL_TMP_PARENT:-$(dirname -- "$INSTALL_ROOT")}/.open-box-install.* ${UNINSTALL_TMP_PARENT:-$(dirname -- "$INSTALL_ROOT")}/.open-box-update.*; do
  [ -e "$_tmp" ] || continue
  safe_rm_rf "$_tmp"
done

# ---------- 不重启 rpcd ----------
# 以前这里会 /etc/init.d/rpcd restart"让 LuCI 忘掉已删除的页面"。实测代价太大:LuCI 的登录
# 会话全存在 rpcd 内存里,一重启就全没了 —— 用户正看着"正在卸载",页面突然被踢回 OpenWrt
# 登录页(用户原话:「卸载过程会退出 openwrt?」)。
# 而且它并不必要:菜单项来自 /usr/share/luci/menu.d 里那个已经被删掉的 json,配合上面清掉的
# /tmp/luci-*cache*,刷新一下页面就不见了,不需要重启 rpcd。rpcd 内存里残留的那份 ACL 只授权
# 读/执行几个已经不存在的文件,留到下次重启也无害。
write_status done ""
echo ""
