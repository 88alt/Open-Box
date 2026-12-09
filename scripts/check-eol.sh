#!/bin/sh
# 行尾检查:仓库里的文本文件必须是 LF,不许带 CRLF。
#
# 为什么要有这个:脚本在 Windows 上编辑过之后每行末尾会变成 \r\n,传到路由器上 sh 会把 \r
# 当成命令/参数的一部分 —— 报 ": not found"、"set: illegal option -",脚本看着一模一样却
# 跑不起来;gofmt 也会把整个文件判成未格式化,而 git status 因为 eol=lf 归一化后显示干净,
# 所以本地完全看不出来。只能靠门禁 + 传文件前自己跑一遍拦。
#
# 用法:
#   sh scripts/check-eol.sh                    # 检查全部已跟踪文件(CI 与提交前跑这个)
#   sh scripts/check-eol.sh scripts/install.sh # 只查指定文件(往路由器传之前跑一遍)
#
# 退出码:0 干净;1 有 CRLF;2 参数里的文件不存在。
set -eu

cr=$(printf '\r')

offenders=$(
	if [ "$#" -gt 0 ]; then
		for f in "$@"; do
			[ -f "$f" ] || { echo "找不到文件: $f" >&2; exit 2; }
		done
		# 不用 grep 找 \r:Windows 上的 grep / sed 默认把 CR 当行尾吃掉,查不出来。
		# 用 tr 去掉 CR 再跟原文比字节,不同就说明有 CRLF。
		for f in "$@"; do
			if ! tr -d '\r' < "$f" | cmp -s - "$f"; then
				echo "$f"
			fi
		done
	else
		# git grep 看工作区里的已跟踪文件;-I 跳过二进制(gz/png 里出现 \r 是正常的)
		git grep -I -l "$cr" -- . 2>/dev/null || true
	fi
)

if [ -n "$offenders" ]; then
	echo "以下文件含 CRLF(仓库要求 LF):" >&2
	echo "$offenders" | sed 's/^/  /' >&2
	echo "" >&2
	echo "修法(任选其一):" >&2
	echo '  1) 编辑器里改成 LF 保存' >&2
	echo '  2) tr -d "\r" < 文件 > 文件.tmp && mv 文件.tmp 文件' >&2
	echo "" >&2
	echo "别等传到路由器再修:那边不一定有 dos2unix,同一个脚本会反复踩。" >&2
	exit 1
fi

echo "行尾检查通过:没有 CRLF"
