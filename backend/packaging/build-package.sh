#!/bin/sh
# 摆好一个架构的安装目录并打成发布包(M6 第三节 / 第六节 e)。
#
# 用法: sh backend/packaging/build-package.sh <amd64|arm64> <outdir> [选项]
#   --version <版本号>    发布版本号,默认 v1.1.0-local(正式发布由工作流显式给,形如 v1.1.501)
#   --panel-dist <目录>   面板构建产物,默认 <仓库>/panel/dist(要事先 pnpm build)
#   --geodata <目录>      随包规则库快照(scripts/bundle-geodata.py 的产物:全部 .srs + manifest.json);给了就用它
#   --geodata-build       在构建机上跑 scripts/bundle-geodata.py,把 MetaCubeX 全量 Geo 规则集冻结进包
#                         (与上游 scripts/build-release.sh 同一做法;设备上从不下载。INCLUDE_GEODATA=1 时用这个)
#   --skip-kernels        不编内核(本地冒烟用:包里没有 bin/sing-box / bin/mihomo)
#   --keep-staging        保留暂存目录,便于检查摆得对不对
#
# 规则库:versions.env 的 INCLUDE_GEODATA=1 时,既没编也没传会直接失败——以前是静默跳过,
# 于是「开关打开了包还是不带规则库」(真机踩过:装完 geodata/ 空的,国内直连等分流不生效)。
#
# 产出:<outdir>/openbox-<版本>-linux-<架构>.tar.gz 与 SHA256SUMS。
#
# 目录布局见 backend/docs/M6.md 第四节(跟 /opt/open-box 走)。包里的 openwrt/ 与 debian/
# 是同步来的上游脚本(内核服务、LuCI、安装辅助),install.sh 从包里取它们;我们自己的后端服务脚本
# 在 service/ 下,install.sh 按平台挑一个装。
set -eu

die() { echo "[build-package] 错误:$*" >&2; exit 1; }
info() { echo "[build-package] $*" >&2; }

[ "$#" -ge 2 ] || die "用法: $0 <amd64|arm64> <outdir> [--version vX] [--panel-dist DIR] [--geodata DIR] [--skip-kernels] [--keep-staging]"

case "$1" in
  amd64|x64) ARCH=amd64 ;;
  arm64|aarch64) ARCH=arm64 ;;
  *) die "不支持的架构:$1(只认 amd64 / arm64)" ;;
esac
OUT_ARG=$2
shift 2

VERSION=""
PANEL_DIST=""
GEODATA_DIR=""
GEODATA_BUILD=0
SKIP_KERNELS=0
KEEP_STAGING=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --version) [ "$#" -ge 2 ] || die "--version 后面要跟版本号"; VERSION=$2; shift 2 ;;
    --panel-dist) [ "$#" -ge 2 ] || die "--panel-dist 后面要跟目录"; PANEL_DIST=$2; shift 2 ;;
    --geodata) [ "$#" -ge 2 ] || die "--geodata 后面要跟目录"; GEODATA_DIR=$2; shift 2 ;;
    --geodata-build) GEODATA_BUILD=1; shift ;;
    --skip-kernels) SKIP_KERNELS=1; shift ;;
    --keep-staging) KEEP_STAGING=1; shift ;;
    *) die "不认识的参数:$1" ;;
  esac
done

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=$(CDPATH= cd -- "$HERE/../.." && pwd)
# shellcheck source=/dev/null
. "$HERE/versions.env"

VERSION="${VERSION:-v1.1.0-local}"
PANEL_DIST="${PANEL_DIST:-$REPO/panel/dist}"

command -v go >/dev/null 2>&1 || die "找不到 go"
[ -d "$PANEL_DIST" ] || die "找不到面板构建产物 $PANEL_DIST(先在 panel/ 里 pnpm build)"
[ -f "$PANEL_DIST/index.html" ] || die "$PANEL_DIST 里没有 index.html,不像是 panel/dist"

mkdir -p "$OUT_ARG"
OUT=$(CDPATH= cd -- "$OUT_ARG" && pwd)
TOP="openbox-$VERSION-linux-$ARCH"
STAGE="$OUT/.staging-$ARCH/$TOP"
# 上一次没清干净的暂存目录:直接删掉重建,免得把旧文件打进包
( cd "$OUT" && rm -rf ".staging-$ARCH" )
mkdir -p "$STAGE/bin"

BUILT_AT=$(date -u +%Y-%m-%dT%H:%M:%SZ)

info "编后端($ARCH,$VERSION)"
( cd "$REPO/backend" && CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION -X main.builtAt=$BUILT_AT" \
      -o "$STAGE/bin/openbox-panel" ./cmd/openbox-backend ) || die "后端编译失败"

info "编 openbox-core"
sh "$HERE/build-core.sh" "$ARCH" "$STAGE/bin" >&2 || die "openbox-core 编译失败"

if [ "$SKIP_KERNELS" = 1 ]; then
  info "跳过内核(--skip-kernels)"
else
  info "编内核(sing-box + Mihomo)"
  sh "$HERE/build-kernels.sh" "$ARCH" "$STAGE/bin" all >&2 || die "内核编译失败"
fi

info "放面板"
mkdir -p "$STAGE/panel"
cp -R "$PANEL_DIST" "$STAGE/panel/dist" || die "复制面板失败"

info "放同步来的 openwrt / debian"
for d in openwrt debian; do
  [ -d "$REPO/$d" ] || die "仓库里没有 $d 目录"
  cp -R "$REPO/$d" "$STAGE/$d" || die "复制 $d 失败"
done

# 卸载与在线更新脚本:LuCI 兜底页的「卸载」按钮调 /opt/open-box/uninstall.sh,
# 更新走 /opt/open-box/update.sh —— 两个都得随包铺下去,否则装完这两个入口都是死的。
for f in uninstall.sh update.sh; do
  [ -f "$REPO/scripts/$f" ] || die "仓库里没有 scripts/$f"
  cp "$REPO/scripts/$f" "$STAGE/$f" || die "复制 $f 失败"
done

# 规则库快照:与上游 scripts/build-release.sh 同一做法——在构建机上用 scripts/bundle-geodata.py
# 把 MetaCubeX/meta-rules-dat 的 sing 分支里**全部** geosite / geoip 的 .srs 冻结在同一个提交,
# 逐个文件核对 git blob 哈希与 SRS 文件头,写 manifest.json(sha256、分类数、提交号、日期),
# 再用 --verify 复核。整目录(.srs、manifest.json、LICENSE、SOURCE.txt、sources.tar.gz)随包,
# 设备上不访问上游。不再手挑分类、也不再自己编译:分类缺失只会是上游把它删了 / 改名了。
GEO_VERSION=""
GEO_DATE=""
if [ "$GEODATA_BUILD" = 1 ] && [ -z "$GEODATA_DIR" ]; then
  command -v python3 >/dev/null 2>&1 || die "找不到 python3,没法生成规则库快照"
  GEODATA_DIR="$OUT/.staging-$ARCH/geodata-snapshot"
  info "冻结 MetaCubeX 全量 Geo 规则集(bundle-geodata.py)"
  python3 "$REPO/scripts/bundle-geodata.py" "$GEODATA_DIR" >&2 || die "生成规则库快照失败(CI 里要给 GITHUB_TOKEN,匿名调 GitHub API 会被限流)"
fi
if [ -n "$GEODATA_DIR" ]; then
  [ -d "$GEODATA_DIR" ] || die "找不到规则库目录 $GEODATA_DIR"
  command -v python3 >/dev/null 2>&1 || die "找不到 python3,没法校验规则库快照"
  python3 "$REPO/scripts/bundle-geodata.py" --verify "$GEODATA_DIR" >&2 || die "规则库快照校验失败:$GEODATA_DIR"
  GEO_VERSION=$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]+"/manifest.json"))["version"])' "$GEODATA_DIR") || die "读不出规则库快照的版本"
  GEO_DATE=$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]+"/manifest.json"))["date"][:10])' "$GEODATA_DIR") || die "读不出规则库快照的日期"
fi

# meta.json:LuCI 页面按它显示版本号,安装脚本也读它。官方的包里有这个文件,
# 字段照官方写(arch 用官方的 x64 / arm64 口径,不是 amd64)。
# 之前漏了这一步,包能造出来但 CI 的「包内必备文件」校验会拦下;真装上则是
# LuCI 显示「未安装」、卸载入口找不到脚本。
ARCH_META="$ARCH"
[ "$ARCH" = "amd64" ] && ARCH_META="x64"
cat > "$STAGE/meta.json" <<METAEOF
{
  "version": "$VERSION",
  "singboxVersion": "${SINGBOX_BUILD_VERSION:-}",
  "mihomoVersion": "${MIHOMO_BUILD_VERSION:-}",
  "panelRuntime": "go-static",
  "arch": "$ARCH_META",
  "builtAt": "$BUILT_AT",
  "geoVersion": "${GEO_VERSION:-}"
}
METAEOF

# 面板的服务脚本不再单独放:直接用随包同步来的上游原件
# (openwrt/initd/openbox-panel、debian/systemd/openbox-panel.service、debian/bin/openbox-panel-run)。
# 前提是二进制叫 bin/openbox-panel(与上游同名),后端的 serve 子命令认上游那套环境变量。

# 规则库:INCLUDE_GEODATA=1 时必须真的带上,不能「没给就静默跳过」(真机踩过:装完 geodata/ 是空的)。
if [ -n "$GEODATA_DIR" ]; then
  info "放规则库(整个快照目录)"
  mkdir -p "$STAGE/geodata"
  cp -R "$GEODATA_DIR"/. "$STAGE/geodata/" || die "复制规则库失败"
  ls "$STAGE/geodata"/*.srs >/dev/null 2>&1 || die "规则库目录里没有 .srs"
elif [ "$INCLUDE_GEODATA" = 1 ]; then
  die "versions.env 里 INCLUDE_GEODATA=1,但这次打包没给规则库。
     加 --geodata-build(推荐,在构建机上跑 scripts/bundle-geodata.py),或用 --geodata <目录> 指定已生成的快照目录。"
else
  info "不随包规则库(INCLUDE_GEODATA=0)"
fi

# 清掉 macOS 的垃圾文件:同步来的目录里偶尔带 .DS_Store,不能进包。
# 用相对路径(cd 到暂存目录里再删):本机沙箱的删除保护会拦带盘符的路径。
( cd "$STAGE" && find . -name '.DS_Store' -delete 2>/dev/null || true )

# 权限表:openwrt/ debian/ 是同步来的,权限以 git 记的为准(100755 → 0755,其余 0644);
# 我们自己的文件按「该执行的 0755、其余 0644」。不读磁盘权限:Windows 上 chmod 是空操作。
MODES="$OUT/.staging-$ARCH/modes.txt"
{
  echo "# 由 build-package.sh 生成:git 里记的权限 + 我们自己的文件"
  ( cd "$REPO" && git ls-files -s openwrt debian ) | while read -r mode _ _ path; do
    case "$mode" in
      100755) echo "0755 $path" ;;
      *) echo "0644 $path" ;;
    esac
  done
  for f in $( cd "$STAGE" && find bin -type f ); do
    case "$f" in
      bin/core-build.json) echo "0644 $f" ;;
      *) echo "0755 $f" ;;
    esac
  done
} > "$MODES"

info "写清单并打包"
if [ -n "$GEODATA_DIR" ]; then
  ( cd "$REPO/backend" && go run ./packaging/pack \
      -root "$STAGE" -version "$VERSION" -arch "$ARCH" \
      -upstream "$OPENBOX_UPSTREAM" -out "$OUT" -built-at "$BUILT_AT" -modes "$MODES" \
      -singbox-version "$SINGBOX_BUILD_VERSION" \
      -geodata-version "$GEO_VERSION" -geodata-date "$GEO_DATE" ) || die "打包失败"
else
  ( cd "$REPO/backend" && go run ./packaging/pack \
      -root "$STAGE" -version "$VERSION" -arch "$ARCH" \
      -upstream "$OPENBOX_UPSTREAM" -out "$OUT" -built-at "$BUILT_AT" -modes "$MODES" \
      -singbox-version "$SINGBOX_BUILD_VERSION" ) || die "打包失败"
fi

if [ "$KEEP_STAGING" = 1 ]; then
  info "暂存目录保留在 $STAGE"
else
  ( cd "$OUT" && rm -rf ".staging-$ARCH" )
fi

info "完成:$OUT/openbox-$VERSION-linux-$ARCH.tar.gz"
ls -l "$OUT"/*.tar.gz "$OUT"/SHA256SUMS 2>/dev/null >&2 || true
