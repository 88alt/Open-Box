#!/bin/sh
# 检查发布包暂存目录里的脚本/配置没有 CRLF。
# 用法: sh scripts/check-package-lf.sh <stage-dir>
# 扫描: stage 下所有 *.sh / *.py,以及 openwrt/、debian/ 下所有文件。
# 退出码: 0 干净; 1 有 CRLF; 2 参数/目录错误。
set -eu
[ "$#" -eq 1 ] || { echo "用法: $0 <stage-dir>" >&2; exit 2; }
STAGE=$1
[ -d "$STAGE" ] || { echo "找不到暂存目录: $STAGE" >&2; exit 2; }

crlf=$(
  {
    find "$STAGE" -type f \( -name '*.sh' -o -name '*.py' \) -print
    find "$STAGE/openwrt" "$STAGE/debian" -type f -print 2>/dev/null
  } | while IFS= read -r f; do
    [ -f "$f" ] || continue
    if ! tr -d '\r' < "$f" | cmp -s - "$f"; then
      echo "${f#"$STAGE"/}"
    fi
  done
)
if [ -n "$crlf" ]; then
  echo "以下发布包文件含 CRLF(要求 LF):" >&2
  echo "$crlf" | sed 's/^/  /' >&2
  exit 1
fi
echo "发布包行尾检查通过:没有 CRLF"
