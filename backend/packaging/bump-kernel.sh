#!/usr/bin/env bash
# bump-kernel.sh — 把 versions.env 钉到「自己仓库里已备份」的某个上游版本(v0.1.*)。
#
# 用法:
#   backend/packaging/bump-kernel.sh              # 取自己仓库里最大的 v0.1.*
#   backend/packaging/bump-kernel.sh v0.1.509     # 指定版本
#   backend/packaging/bump-kernel.sh --skip-verify  # 只信 .sha256 资产,不下载源码包复算
#
# 只改 versions.env,不提交。改完自己看 git diff,再提交。
# 前提:该版本已经按 SOP 备份成自己仓库的 Release(components.json 和两个源码包都在)。
#
# 注意:KERNEL_SOURCE_BASE 不在这里改。它由 OPENBOX_UPSTREAM 派生
# (https://github.com/<backup>/releases/download/v0.1.${OPENBOX_UPSTREAM}),
# 所以换版本只动 OPENBOX_UPSTREAM 一个数字,不会出现「改了版本忘了改地址」的半套。
# 下载地址必须指向自己的备份:备份仓里同时有 v0.1.*(内核)和 v1.1.*(整包发布),
# 不能用 /releases/latest —— 那个指向整包。
set -euo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
ENV_FILE="$HERE/versions.env"
OWN_REPO="${OWN_REPO:-timeflysoon/Open-Box}"

die() { echo "错误: $*" >&2; exit 1; }

tag=""
verify=1
for a in "$@"; do
  case "$a" in
    --skip-verify) verify=0 ;;
    v0.1.[0-9]*)   tag="$a" ;;
    *)             die "不认识的参数: $a(版本号写法 v0.1.509)" ;;
  esac
done
[ -f "$ENV_FILE" ] || die "找不到 $ENV_FILE"

# 1. 定版本:没指定就取最大的 v0.1.*(sort -V 按版本号排,不是按字符串)
if [ -z "$tag" ]; then
  tag=$(git ls-remote --tags --refs "https://github.com/$OWN_REPO.git" 'refs/tags/v0.1.*' \
        | sed 's#.*refs/tags/##' | grep -E '^v0\.1\.[0-9]+$' | sort -V | tail -n 1 || true)
  [ -n "$tag" ] || die "$OWN_REPO 里没有 v0.1.* 标签"
fi
new=${tag#v0.1.}
cur=$(sed -n 's/^OPENBOX_UPSTREAM=\([0-9][0-9]*\).*/\1/p' "$ENV_FILE")
[ -n "$cur" ] || die "versions.env 里读不到 OPENBOX_UPSTREAM"
if [ "$new" -lt "$cur" ]; then
  die "$tag 比当前的 v0.1.$cur 还旧,不降级"
fi
echo "目标版本: $tag(当前 v0.1.$cur)"

BASE="https://github.com/$OWN_REPO/releases/download/$tag"
tmp=$(mktemp -d)
# 清理失败不要改退出码:临时目录留在那儿是小事,把一次成功的 bump 变成 exit 1 是大事。
trap 'rm -rf "$tmp" 2>/dev/null || true' EXIT

# 2. 从该 release 的 components.json 读两个内核的版本号
comp="$tmp/components.json"
curl -fsSL --retry 3 -o "$comp" "$BASE/open-box-$tag-linux-x64-components.json" \
  || die "取不到 $tag 的 components.json,这个版本备份了吗?"

comp_version() { # $1=层名(kernel / kernel-mihomo)
  awk -v k="\"$1\": {" '
    index($0, k)            { f = 1 }
    f && /"version":/       { sub(/.*"version": *"/, ""); sub(/".*/, ""); print; exit }
  ' "$comp"
}
sb_full=$(comp_version kernel)
mh_full=$(comp_version kernel-mihomo)
[ -n "$sb_full" ] || die "components.json 里没有 kernel 版本"
[ -n "$mh_full" ] || die "components.json 里没有 kernel-mihomo 版本"

# 1.14.4-openbox-67 → 1.14.4 / openbox-67;  v1.19.34-openbox.28 → v1.19.34 / openbox.28
sbv=${sb_full%%-*}; sbp=${sb_full#*-}
mhv=${mh_full%%-*}; mhp=${mh_full#*-}
[ "$sbv" != "$sb_full" ] || die "sing-box 版本号格式不对: $sb_full"
[ "$mhv" != "$mh_full" ] || die "mihomo 版本号格式不对: $mh_full"
sb_asset="sing-box-$sbv-$sbp-source.tar.gz"
mh_asset="mihomo-$mhv-$mhp-source.tar.gz"
echo "sing-box: $sb_full   mihomo: $mh_full"

# 3. 取哈希;默认再下载源码包自己复算一遍,并核对包内顶层目录
want_sha() {
  local s
  # 只取 64 位十六进制:Git Bash 的 sha256sum 对二进制文件会输出 "\<hash> *<file>"
  # (binary 模式标记),按空白切第一列会把这个反斜杠一起带进来。
  s=$(curl -fsSL --retry 3 "$BASE/$1.sha256" | grep -oE '[0-9a-f]{64}' | head -n 1) \
    || die "取不到 $1.sha256"
  [ -n "$s" ] || die "$1.sha256 里没有 64 位十六进制哈希"
  printf '%s' "$s"
}
sb_sha=$(want_sha "$sb_asset")
mh_sha=$(want_sha "$mh_asset")

# 用相对路径调 tar:Windows 下 $tmp 是 "C:\...",直接传进去 tar 会把 C: 当成远程主机
# (rsh 语法),报 "Cannot connect to C: resolve failed"。
top_of() { ( cd "$tmp" && tar -tzf "$(basename "$1")" | sed -n '1p' | cut -d/ -f1 ); }
if [ "$verify" = 1 ]; then
  exp_sb_top=$(sed -n 's/^SINGBOX_SOURCE_TOP="\(.*\)"/\1/p' "$ENV_FILE")
  for pair in "$sb_asset|$sb_sha|$exp_sb_top" "$mh_asset|$mh_sha|mihomo-$mhv-$mhp"; do
    a=${pair%%|*}; rest=${pair#*|}; want=${rest%%|*}; exp_top=${rest#*|}
    echo "下载并复算: $a"
    curl -fsSL --retry 3 -o "$tmp/$a" "$BASE/$a" || die "下载失败: $a"
    got=$(sha256sum "$tmp/$a" | grep -oE '[0-9a-f]{64}' | head -n 1)
    [ -n "$got" ] || die "算不出 $a 的 sha256"
    [ "$got" = "$want" ] || die "$a 的 sha256 与 .sha256 资产不符: $got ≠ $want"
    top=$(top_of "$tmp/$a")
    [ "$top" = "$exp_top" ] || die "$a 的顶层目录是「$top」,versions.env 里期望「$exp_top」,上游改了包结构,先看一眼再改"
  done
fi

# 4. 改 versions.env:每个变量必须恰好出现一次
setline() { # $1=变量名  $2=整行新内容
  local n
  n=$(grep -c "^$1=" "$ENV_FILE" || true)
  [ "$n" = 1 ] || die "versions.env 里 $1= 出现 $n 次,应该恰好 1 次"
  sed -i "s#^$1=.*#$2#" "$ENV_FILE"
}
setline OPENBOX_UPSTREAM        "OPENBOX_UPSTREAM=$new"
setline SINGBOX_VERSION         "SINGBOX_VERSION=$sbv"
setline SINGBOX_PATCH           "SINGBOX_PATCH=$sbp"
setline SINGBOX_SOURCE_SHA256   "SINGBOX_SOURCE_SHA256=$sb_sha"
setline MIHOMO_VERSION          "MIHOMO_VERSION=$mhv"
setline MIHOMO_PATCH            "MIHOMO_PATCH=$mhp"
setline MIHOMO_SOURCE_SHA256    "MIHOMO_SOURCE_SHA256=$mh_sha"

# KERNEL_SOURCE_BASE 应当仍是从 OPENBOX_UPSTREAM 派生的形态;被改成硬编码地址就报出来,
# 否则下次换版本会悄悄指向旧 tag。
if ! grep -q '^KERNEL_SOURCE_BASE="https://github.com/${KERNEL_BACKUP_REPO}/releases/download/v0.1.${OPENBOX_UPSTREAM}"$' "$ENV_FILE"; then
  echo "警告: KERNEL_SOURCE_BASE 不再是从 OPENBOX_UPSTREAM 派生的写法,确认它指向 v0.1.$new" >&2
fi

echo
echo "已改 versions.env(未提交):"
git -C "$HERE" --no-pager diff -U0 -- versions.env || true
cat <<'EOF'

还要人工确认:
  - 新版 BUILD-INFO.json 里的构建标签 / Go 工具链 / GOAMD64 / GOARM64 有没有变(versions.env 的「构建参数」段)
  - 重编后产物与上游 release 里 bin/sing-box、bin/mihomo 的 sha256 一致
  - 过 size-baseline.json 的体积门禁,再做 sing-box check -c、mihomo -t 和真机验收
  - upstream-state.json 不要手改,只在手动发布成功后自动更新
EOF
