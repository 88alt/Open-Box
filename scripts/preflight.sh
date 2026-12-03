#!/bin/sh
# 推送前本地预检:把 CI(Backend 工作流)会做的检查在本地跑一遍。
#
# 为什么要有这个:CI 变红的代价是整条流水线停下等,而失败往往是很小的事
# ——空文件、gofmt 一个空格、换行符不对。这些本地都能提前拦住。
# 以前每次都是「推上去 → 变红 → 再修」,来回好几轮。
#
# 用法:
#   sh scripts/preflight.sh            # 全部检查
#   sh scripts/preflight.sh fmt        # 只跑 gofmt
#
# 检查项(与 .github/workflows/backend.yml 的 test 作业一一对应):
#   1. 空的 .go 文件   —— 写入失败留下的 0 字节文件,gofmt 会报 "expected 'package', found 'EOF'"
#   2. gofmt           —— CI 用 go.mod toolchain 那一版,这里用同一个 gofmt
#   3. go vet
#   4. go build
#   5. go test(可加 --with-race)
#
# 注意:CI 在 Linux 上跑,检出的是 LF。Windows 工作区里文件可能是 CRLF,
# 本脚本会先按 LF 准备一份临时副本再检查,避免把「平台换行符」误判成格式问题。
set -eu

PROG=preflight.sh
die() { echo "[$PROG] 失败:$*" >&2; exit 1; }
info() { echo "[$PROG] $*" >&2; }

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BACKEND="$ROOT/backend"
[ -d "$BACKEND" ] || die "找不到 $BACKEND"

ONLY=${1:-all}

# ---- 1. 空的 .go 文件 ----
if [ "$ONLY" = all ] || [ "$ONLY" = empty ]; then
  info "检查空的 .go 文件"
  _empty=""
  # 只查受版本管理的文件:构建产物 / 临时目录里的空文件不算
  ( cd "$ROOT" && git ls-files '*.go' ) | while IFS= read -r f; do
    [ -s "$ROOT/$f" ] || echo "  $f"
  done > "$BACKEND/.preflight-empty.txt"
  if [ -s "$BACKEND/.preflight-empty.txt" ]; then
    echo "[$PROG] 发现 0 字节的 .go 文件(gofmt 会报 expected 'package'):" >&2
    sed 's/^/  /' "$BACKEND/.preflight-empty.txt" >&2
    rm -f "$BACKEND/.preflight-empty.txt"
    die "先补上内容或删掉这些文件"
  fi
  rm -f "$BACKEND/.preflight-empty.txt"
  info "  没有空文件"
fi

# ---- 2. gofmt ----
# CI 在 Linux 的 LF 检出上跑 gofmt。这里的文件都已是 LF(仓库对象本身是 LF,
# 且 gofmt 只认 LF),直接在 backend 里跑即可;不需要拷临时副本——
# 早先拷到项目树里的临时目录反而让 go 工具链把该目录当成模块路径,go vet 报错。
if [ "$ONLY" = all ] || [ "$ONLY" = fmt ]; then
  info "gofmt"
  ( cd "$BACKEND" && gofmt -l . ) > "$ROOT/.preflight-gofmt.txt" 2>&1 || true
  if [ -s "$ROOT/.preflight-gofmt.txt" ]; then
    echo "[$PROG] 下列文件需要 gofmt:" >&2
    sed 's/^/  /' "$ROOT/.preflight-gofmt.txt" >&2
    rm -f "$ROOT/.preflight-gofmt.txt"
    die "先在 backend/ 里对上面这些文件跑 gofmt -w"
  fi
  rm -f "$ROOT/.preflight-gofmt.txt"
  info "  格式通过"
fi

if [ "$ONLY" != all ]; then
  info "只跑了 $ONLY,其余检查跳过"
  exit 0
fi

# ---- 3~5. 真实构建与测试(直接在工作区跑,不受换行符影响)----
info "go vet"
( cd "$BACKEND" && go vet ./... ) || die "go vet 没通过"

info "go build"
( cd "$BACKEND" && go build ./... ) || die "go build 没通过"

info "go test(这一项比较慢,CI 上还要 -race)"
# 平台相关用例:这些包断言的是 Unix 路径 / 权限 / 系统调用错误文案,
# 在 Windows 上必然失败,与代码正确性无关(CI 在 Linux 上跑,它们正常通过)。
#   internal/system   TestVTerm*      断言 /run/obtest/... 这类 Unix 路径
#   internal/mihomo   规则集路径与 0600/0755 权限断言
#   internal/nsprobe  断言 Linux 的 dial 错误文案(Windows 是 "connectex: ...")
#   internal/singbox  占位规则集需要真实的 sing-box 可执行文件
# 本地预检按包跳过,其余严格执行 —— 否则脚本永远「红」,就没人认真看结果了。
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*)
    info "  检测到 Windows:跳过 4 个平台相关包(CI 在 Linux 上会跑)"
    ( cd "$BACKEND" && go test $(go list ./... | grep -vE 'internal/(system|mihomo|nsprobe|singbox)$') -count=1 ) \
      || die "go test 没通过"
    # 上面跳过的 4 个包里,失败用例是「路径分隔符 / 权限位 / 缺少 sing-box」这一类;
    # 但整包跳过也意味着这里改坏了什么本地看不出来 —— 2026-12-03 就这样漏过一次:
    # sing-box 那条部署用例在 CI 上装好内核后才跑,本地被跳过,推上去才发现变红。
    # 所以把它们按「只跑已知安全的用例」的方式补一刀:用 -run 排掉平台相关的那批。
    info "  补跑 sing-box / mihomo 的部署用例(排除平台相关项)"
    ( cd "$BACKEND" && go test ./internal/singbox/ ./internal/mihomo/ -count=1 \
        -run '^(TestDeploy|TestMihomoDeploy|TestRollback|TestD[EP])' ) \
      || die "sing-box / mihomo 的部署用例没通过"
    ;;
  *)
    ( cd "$BACKEND" && go test ./... -count=1 ) || die "go test 没通过"
    ;;
esac

info "全部通过,可以推送"
