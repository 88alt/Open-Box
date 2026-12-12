#!/bin/sh
# 推送前检查(按用户 2026-12-12 规则):
#  - 阻塞项:行尾、backend/core gofmt、GOOS=linux 的 vet 与 build(amd64/arm64)、backend go test(Windows 可跑部分)
#  - 警告项:core/internal/config 的 golden(push CI 不跑它)
# 用法:sh scripts/precheck.sh [--with-panel]
set -u
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT" || exit 1
fail=0
warn=0
step() { printf '\n== %s\n' "$1"; }

step "环境"
(uname -s 2>/dev/null || echo windows)
command -v go >/dev/null 2>&1 && go version || { echo "缺 go"; exit 1; }

step "line endings (LF)"
sh scripts/check-eol.sh || fail=1

step "QUIC 对齐证据（STATUS + 仓库外 ref-v0.1.462）"
REF462="${OPENBOX_REF_462:-/e/Projects/ref-v0.1.462}"
for f in "$REF462/engine/routing.mjs" "$REF462/engine/config.mjs" "$REF462/engine/dns.mjs"; do
  [ -s "$f" ] || { echo "缺引用文件: $f（可用 OPENBOX_REF_462 指定）"; fail=1; }
done
grep -q "QUIC_MATCH" "$REF462/engine/routing.mjs" 2>/dev/null || { echo "routing.mjs 缺 QUIC_MATCH"; fail=1; }
grep -q "QUIC 对齐（2026-12-12" backend/STATUS.md || { echo "STATUS 缺 QUIC 对齐小节"; fail=1; }
for k in "v0.1.462" "v0.1.511 实测" "比对"; do
  grep -q "$k" backend/STATUS.md || { echo "STATUS 缺标记: $k"; fail=1; }
done

step "backend: gofmt"
( cd backend && out=$(gofmt -l .) && { [ -z "$out" ] || { echo "$out"; exit 1; }; } ) || fail=1

step "core: gofmt"
( cd core && out=$(gofmt -l .) && { [ -z "$out" ] || { echo "$out"; exit 1; }; } ) || fail=1

step "backend: GOOS=linux go vet"
( cd backend && GOOS=linux go vet ./... ) || fail=1

step "core: GOOS=linux go vet"
( cd core && GOOS=linux go vet ./... ) || fail=1

step "backend: GOOS=linux build amd64/arm64"
for arch in amd64 arm64; do
  ( cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags "-s -w" -o /tmp/precheck-backend-$arch ./cmd/openbox-backend ) || fail=1
done

step "core: GOOS=linux build amd64/arm64"
for arch in amd64 arm64; do
  ( cd core && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags "-s -w" -o /tmp/precheck-core-$arch ./cmd/openbox-core ) || fail=1
done

step "shell 脚本语法"
sh -n scripts/uninstall.sh || fail=1
sh -n openwrt/initd/openbox || fail=1
for s in backend/scripts/dns-verify/*-test.sh; do
  [ -f "$s" ] || continue
  sh "$s" || fail=1
done

step "backend: go test(阻塞包)"
# 已知平台相关、只在 Linux 成立的包:internal/mihomo(路径分隔符/文件权限/规则库文件)、
# internal/nsprobe(需要 root 与 netns)。这两个在 Linux CI 上跑,本机作为警告。
bpkgs=$( cd backend && go list ./... | grep -Ev '/(internal/mihomo|internal/nsprobe)$' )
( cd backend && go test -count=1 -p 1 $bpkgs ) || fail=1

step "backend: 平台相关包(警告;Linux CI 覆盖)"
for pkg in ./internal/mihomo ./internal/nsprobe; do
  if ! ( cd backend && go test -count=1 -p 1 $pkg 2>&1 | tail -5 ); then
    echo "警告:$pkg 在本机失败(平台差异,Linux CI 为准)"; warn=1
  fi
done

step "core: go test(除 internal/config)"
pkgs=$( cd core && go list ./... | grep -v '/internal/config$' )
( cd core && go test -count=1 $pkgs ) || fail=1

step "core: golden(警告,不作门槛;CI 不跑 core)"
if ! ( cd core && go test -count=1 ./internal/config 2>&1 | tail -20 ); then
  echo "警告:core/internal/config golden 仍红(已知,按 511 重建中)"; warn=1
fi

if [ "${1:-}" = "--with-panel" ]; then
  step "panel: install/build(release 工作流步骤,可选)"
  if command -v pnpm >/dev/null 2>&1; then
    ( cd panel && pnpm install --frozen-lockfile && pnpm build ) || fail=1
  else
    echo "缺 pnpm,跳过"; warn=1
  fi
fi

step "结论"
[ "$fail" -eq 0 ] && echo "PRE-CHECK OK(warn=$warn)" || echo "PRE-CHECK FAILED"
exit "$fail"
