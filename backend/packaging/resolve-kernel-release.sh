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

# 没指定就取最大的 v0.1.*。按版本号排(sort -V),不是按字符串 —— 否则 v0.1.99 会排到
# v0.1.100 后面。备份仓里还有我们自己的 v1.1.* 整包发布,所以必须按前缀筛掉。
if [ -z "$TAG" ]; then
  TAG=$(git ls-remote --tags --refs "https://github.com/$REPO.git" 'refs/tags/v0.1.*' 2>/dev/null \
        | sed 's#.*refs/tags/##' | grep -E '^v0\.1\.[0-9]+$' | sort -V | tail -n 1 || true)
  [ -n "$TAG" ] || die "$REPO 里没有 v0.1.* 标签(仓库改名了?还是备份没建?)"
fi
case "$TAG" in
  v0.1.[0-9]*) ;;
  *) die "标签格式不对:$TAG(只认 v0.1.N)" ;;
esac
UPSTREAM=${TAG#v0.1.}

BASE="https://github.com/$REPO/releases/download/$TAG"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP" 2>/dev/null || true' EXIT

# 1. components.json:两个内核各自的版本字符串
COMP="$TMP/components.json"
curl -fsSL --retry 3 --connect-timeout 20 -o "$COMP" "$BASE/open-box-$TAG-linux-x64-components.json" \
  || die "取不到 $TAG 的 components.json —— 这个版本还没备份成自己仓库的 release,先备份"

versions=$(python3 - "$COMP" <<'PY'
import json, sys
d = json.load(open(sys.argv[1], encoding="utf-8"))
c = d.get("components") or {}
sb = (c.get("kernel") or {}).get("version") or ""
mh = (c.get("kernel-mihomo") or {}).get("version") or ""
print(sb)
print(mh)
PY
) || die "解析 components.json 失败"
sb_full=$(printf '%s\n' "$versions" | sed -n '1p')
mh_full=$(printf '%s\n' "$versions" | sed -n '2p')
[ -n "$sb_full" ] || die "components.json 里没有 kernel 版本"
[ -n "$mh_full" ] || die "components.json 里没有 kernel-mihomo 版本"

# 1.14.4-openbox-67 → 1.14.4 / openbox-67;  v1.19.34-openbox.28 → v1.19.34 / openbox.28
sb_ver=${sb_full%%-*}; sb_patch=${sb_full#*-}
mh_ver=${mh_full%%-*}; mh_patch=${mh_full#*-}
[ "$sb_ver" != "$sb_full" ] || die "sing-box 版本字符串格式不对:$sb_full"
[ "$mh_ver" != "$mh_full" ] || die "mihomo 版本字符串格式不对:$mh_full"

sb_asset="sing-box-$sb_ver-$sb_patch-source.tar.gz"
mh_asset="mihomo-$mh_ver-$mh_patch-source.tar.gz"

# 2. 两个源码包的 sha256:读 release 里的 .sha256 资产,不信任何本地记录
want_sha() {
  _s=$(curl -fsSL --retry 3 --connect-timeout 20 "$BASE/$1.sha256" 2>/dev/null \
       | grep -oE '[0-9a-f]{64}' | head -n 1 || true)
  [ -n "$_s" ] || die "取不到 $1.sha256(备份里缺这个资产)"
  printf '%s' "$_s"
}
sb_sha=$(want_sha "$sb_asset")
mh_sha=$(want_sha "$mh_asset")

# 3. 包内顶层目录:sing-box 固定 source-bundle;mihomo 就是去后缀的资产名
sb_top="source-bundle"
mh_top=${mh_asset%-source.tar.gz}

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
