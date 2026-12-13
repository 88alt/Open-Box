#!/bin/sh
# 检查发布包暂存目录里的脚本/配置没有 CRLF。
# 用法: sh scripts/check-package-lf.sh <stage-dir>
# 扫描: stage 下所有 *.sh / *.py,以及 openwrt/、debian/ 下所有文件。
# 退出码: 0 干净; 1 有 CRLF; 2 参数/目录错误。
set -eu
[ "$#" -eq 1 ] || { echo "用法: $0 <stage-dir>" >&2; exit 2; }
STAGE=$1
[ -d "$STAGE" ] || { echo "找不到暂存目录: $STAGE" >&2; exit 2; }

# 二进制不是文本,不能按 CRLF 判。openwrt/bin/compat 下是编译好的 .so(ELF),里面天然会有 0x0d 0x0a
# 字节;以前这里只按「在 openwrt/ 下」就整棵扫,发布包会在打包前被误判成 CRLF 直接失败。
# 先按扩展名挡掉常见二进制,再用 file 的 MIME 编码兜底(没有 file 命令时只靠扩展名)。
is_text() {
  case "$1" in
    *.so|*.so.*|*.a|*.o|*.dll|*.dylib|*.bin|*.png|*.jpg|*.jpeg|*.webp|*.gif|*.ico|*.svgz|*.gz|*.xz|*.zst|*.zip|*.tar|*.tgz|*.apk|*.deb|*.woff|*.woff2|*.ttf|*.otf) return 1 ;;
  esac
  if command -v file >/dev/null 2>&1; then
    case "$(file -b --mime-encoding "$1" 2>/dev/null)" in
      binary) return 1 ;;
    esac
  fi
  return 0
}

crlf=$(
  {
    find "$STAGE" -type f \( -name '*.sh' -o -name '*.py' \) -print
    find "$STAGE/openwrt" "$STAGE/debian" -type f -print 2>/dev/null
  } | while IFS= read -r f; do
    [ -f "$f" ] || continue
    is_text "$f" || continue
    if ! tr -d '\r' < "$f" | cmp -s - "$f"; then
      echo "${f#"$STAGE"/}"
    fi
  done | sort -u
)
if [ -n "$crlf" ]; then
  echo "以下发布包文件含 CRLF(要求 LF):" >&2
  echo "$crlf" | sed 's/^/  /' >&2
  exit 1
fi
echo "发布包行尾检查通过:没有 CRLF"
