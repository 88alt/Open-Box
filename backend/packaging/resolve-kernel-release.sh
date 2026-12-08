#!/bin/sh
# 解析「当前该编哪个内核版本」——不读任何钉死的版本号,全部从备份 release 自己算。
#
# 用法:
#   sh backend/packaging/resolve-kernel-release.sh              # 取自己仓库里最大的 v0.1.*
#   sh backend/packaging/resolve-kernel-release.sh --tag v0.1.509   # 指定(回滚/离线复现)
#   sh backend/packaging/resolve-kernel-release.sh --print        # 只在屏幕上给人看
#
# 输出:KEY=VALUE,可直接 `eval`。build-kernels.sh / build-package.sh 就是这么用的。
#
# 为什么不再把版本号和哈希写在 versions.env 里:
# 作者还在更新,写死就意味着「每次发新版都有人要改文件」。改成从 release 派生之后,
# 发新版是一条 git 都不用的自动路径 —— 备份进了自己仓库,下次构建自己就跟上了。
#
# 版本号从该 release 的 -linux-x64-components.json 读(内核层的就是 1.14.4-openbox-67
# 这种字符串);哈希从两个源码包的 .sha256 资产读。所以备份里必须同时有这三样东西,
# 少一样就报错,不会退回「猜一个版本继续编」。
set -eu

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=/dev/null
. "$HERE/versions.env"

die() { echo "[resolve-kernel] 错误:$*" >&2; exit 1; }
info() { echo "[resolve-kernel] $*" >&2; }

REPO="${KERNEL_BACKUP_REPO:-timeflysoon/Open-Box}"
# 钉住版本有两个来源:环境变量(或 versions.env 里的 KERNEL_SOURCE_TAG)和 --tag 参数。
# 参数优先。留空才是「取最大」——不读这一手的话,想回滚到某一版会被静默忽略,
# 编出来还是最新版。
TAG="${KERNEL_SOURCE_TAG:-}"
PRINT=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --tag) TAG="${2:-}"; [ -n "$TAG" ] || die "--tag 后面要跟版本号"; shift 2 ;;
    --print) PRINT=1; shift ;;
    *) die "不认识的参数:$1" ;;
  esac
done

# ---- 候选标签:按版本号降序 ----
# 备份仓里有两套 tag:v0.1.*(内核备份)和 v1.1.*(我们自己的整包发布),必须按前缀筛掉;
# 「最大」也要按版本号排(sort -V),不能按字符串 —— 否则 v0.1.99 会排到 v0.1.100 后面。
#
# 为什么是从大到小逐个探测,而不是只取最大的那个:
#   tag 可以先推上去、release 资产后传,也可能传到一半断了。那种版本看着是「最新」,实际
#   编不了 —— 要么构建直接失败,要么悄悄退回旧版。所以按版本降序找第一个**资产齐**的版本,
#   也就是「版本号最大的有效版本」。正常情况第一个就命中(只多几个 KB 的请求);只有那版
#   真的缺资产时才往下退一版,并在日志里写明跳过了谁、为什么。
if [ -z "$TAG" ]; then
  CANDIDATES=$(git ls-remote --tags --refs "https://github.com/$REPO.git" 'refs/tags/v0.1.*' 2>/dev/null \
    | sed 's#.*refs/tags/##' | grep -E '^v0\.1\.[0-9]+$' | sort -Vr || true)
  [ -n "$CANDIDATES" ] || die "$REPO 里没有 v0.1.* 标签(仓库改名了?还是备份没建?)"
else
  case "$TAG" in
    v0.1.[0-9]*) ;;
    *) die "标签格式不对:$TAG(只认 v0.1.N)" ;;
  esac
  CANDIDATES=$TAG
fi

TMP=$(mktemp -d)
trap 'rm -rf "$TMP" 2>/dev/null || true' EXIT

# 下面这组由 probe_tag 填写,成功一个就停
CHOSEN=""; BASE=""; UPSTREAM=""
sb_full=""; mh_full=""; sb_sha=""; mh_sha=""
sb_ver=""; sb_patch=""; mh_ver=""; mh_patch=""
sb_asset=""; mh_asset=""; sb_top=""; mh_top=""

# probe_tag <tag>:这一版是不是「有效」—— components.json + 两个 .sha256 三样都在、都能解析。
# 只拉这几个 KB 的小资产,不下源码包本身(几十 MB),所以探测一版只要三个请求。
probe_tag() {
  _tag=$1
  _base="https://github.com/$REPO/releases/download/$_tag"
  _comp="$TMP/comp-$_tag.json"

  # 1. components.json:两个内核各自的版本字符串
  if ! curl -fsSL --retry 2 --connect-timeout 15 -o "$_comp" \
       "$_base/open-box-$_tag-linux-x64-components.json" 2>/dev/null; then
    info "$_tag:取不到 components.json(资产还没传完?),跳过"
    return 1
  fi
  if ! _v=$(python3 - "$_comp" <<'PY'
import json, sys
d = json.load(open(sys.argv[1], encoding="utf-8"))
c = d.get("components") or {}
sb = (c.get("kernel") or {}).get("version") or ""
mh = (c.get("kernel-mihomo") or {}).get("version") or ""
if not sb or not mh:
    sys.exit(1)
print(sb)
print(mh)
PY
  ); then
    info "$_tag:components.json 里没有两个内核的版本,跳过"
    return 1
  fi
  _sb_full=$(printf '%s\n' "$_v" | sed -n '1p')
  _mh_full=$(printf '%s\n' "$_v" | sed -n '2p')

  # 1.14.4-openbox-67 → 1.14.4 / openbox-67;  v1.19.34-openbox.28 → v1.19.34 / openbox.28
  case "$_sb_full" in *-*) ;; *) info "$_tag:sing-box 版本字符串不对($_sb_full),跳过"; return 1 ;; esac
  case "$_mh_full" in *-*) ;; *) info "$_tag:mihomo 版本字符串不对($_mh_full),跳过"; return 1 ;; esac
  _sb_ver=${_sb_full%%-*}; _sb_patch=${_sb_full#*-}
  _mh_ver=${_mh_full%%-*}; _mh_patch=${_mh_full#*-}
  _sb_asset="sing-box-$_sb_ver-$_sb_patch-source.tar.gz"
  _mh_asset="mihomo-$_mh_ver-$_mh_patch-source.tar.gz"

  # 2. 两个源码包的 sha256:读 release 里的 .sha256 资产,不信任何本地记录
  _sb_sha=$(curl -fsSL --retry 2 --connect-timeout 15 "$_base/$_sb_asset.sha256" 2>/dev/null \
           | grep -oE '[0-9a-f]{64}' | head -n 1 || true)
  [ -n "$_sb_sha" ] || { info "$_tag:缺 $_sb_asset.sha256,跳过"; return 1; }
  _mh_sha=$(curl -fsSL --retry 2 --connect-timeout 15 "$_base/$_mh_asset.sha256" 2>/dev/null \
           | grep -oE '[0-9a-f]{64}' | head -n 1 || true)
  [ -n "$_mh_sha" ] || { info "$_tag:缺 $_mh_asset.sha256,跳过"; return 1; }

  # 3. 包内顶层目录:sing-box 固定 source-bundle;mihomo 就是去后缀的资产名
  CHOSEN=$_tag; BASE=$_base
  sb_full=$_sb_full; mh_full=$_mh_full
  sb_ver=$_sb_ver; sb_patch=$_sb_patch
  mh_ver=$_mh_ver; mh_patch=$_mh_patch
  sb_asset=$_sb_asset; mh_asset=$_mh_asset
  sb_sha=$_sb_sha; mh_sha=$_mh_sha
  sb_top="source-bundle"
  mh_top=${_mh_asset%-source.tar.gz}
  return 0
}

for cand in $CANDIDATES; do
  if probe_tag "$cand"; then
    UPSTREAM=${cand#v0.1.}
    info "选用 $cand"
    break
  fi
done

# 指定了版本却用不了:要明确报错,不能往下退到别的版本(那就不叫「钉住」了)
if [ -n "$TAG" ] && [ -z "$CHOSEN" ]; then
  die "指定的 $TAG 没有可用资产(components.json / 两个 .sha256 缺一不可)"
fi
[ -n "$CHOSEN" ] || die "备份仓里的 v0.1.* 全都没有可用资产 —— 先把 release 备份完整"
TAG=$CHOSEN

if [ "$PRINT" = 1 ]; then
  {
    echo "标签:     $TAG($REPO)"
    echo "sing-box: $sb_full   哈希 $sb_sha"
    echo "mihomo:   $mh_full   哈希 $mh_sha"
  } >&2
  exit 0
fi

# 值里没有空格和引号,可以直接不带引号 —— eval 之后是正常赋值
cat <<EOF
OPENBOX_UPSTREAM=$UPSTREAM
KERNEL_SOURCE_TAG=$TAG
KERNEL_SOURCE_BASE=$BASE
SINGBOX_VERSION=$sb_ver
SINGBOX_PATCH=$sb_patch
SINGBOX_BUILD_VERSION=$sb_full
SINGBOX_SOURCE_ASSET=$sb_asset
SINGBOX_SOURCE_TOP=$sb_top
SINGBOX_SOURCE_SHA256=$sb_sha
MIHOMO_VERSION=$mh_ver
MIHOMO_PATCH=$mh_patch
MIHOMO_BUILD_VERSION=$mh_full
MIHOMO_SOURCE_ASSET=$mh_asset
MIHOMO_SOURCE_TOP=$mh_top
MIHOMO_SOURCE_SHA256=$mh_sha
EOF
info "解析到 $TAG:sing-box $sb_full / mihomo $mh_full"
