#!/bin/sh
# Windows desktop client kernel (openbox-core.exe): the same patched source as the router kernel (prepare-source.sh), the
# same tags, linker flags and Go as build.sh, the same entry (cmd/sing-box: run / check / version unchanged) plus the
# `openbox` subcommands (clients/core/_entry/cmd_openbox.go → clients/core/obclient). Pure Go, cross-compiled; sing-tun
# carries Wintun inside the binary. Windows 10 / 11 x64 only for now (docs/superpowers/specs/2026-10-06-client-windows-design.md),
# so the stock Go toolchain is used (no Windows 7 patches). Unsigned on purpose. Does not deploy or publish.
#
# Usage: build-windows.sh [amd64] [output-dir]
# Needs: OPENBOX_GO_BINARY (or go in PATH).
set -eu

hotfix_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "$hotfix_dir/versions.sh"
export SINGBOX_SOURCE_SHA256 SINGBOX_BUILD_TAGS
hotfix_arch=${1:-amd64}
case "$hotfix_arch" in amd64) ;; *) echo 'Expected amd64 (the Windows edition is x64 only)' >&2; exit 2 ;; esac
hotfix_output=${2:-"$hotfix_dir/../../.build-cache/openbox-core"}
mkdir -p "$hotfix_output"
hotfix_output=$(CDPATH= cd -- "$hotfix_output" && pwd)
hotfix_go=${OPENBOX_GO_BINARY:-go}
hotfix_go=$(command -v "$hotfix_go")
hotfix_version=$SINGBOX_VERSION
hotfix_client_dir=$(CDPATH= cd -- "$hotfix_dir/../../clients/core/obclient" && pwd)
hotfix_entry="$hotfix_dir/../../clients/core/_entry/cmd_openbox.go"
[ -f "$hotfix_entry" ] || { echo "Missing $hotfix_entry" >&2; exit 1; }

. "$hotfix_dir/prepare-source.sh"

hotfix_run_patch_tests

# obclient 和入口文件放进源码树:obclient 进 experimental/obclient(和 build-libbox.sh 一样),入口进 cmd/sing-box
python3 "$hotfix_dir/integrate-client-engine.py" "$hotfix_go"
mkdir -p experimental/obclient
for f in "$hotfix_client_dir"/*.go; do
  case "$f" in *_test.go) ;; *) cp "$f" experimental/obclient/ ;; esac
done
cp "$hotfix_entry" cmd/sing-box/cmd_openbox.go

CGO_ENABLED=0 GOOS=windows GOARCH="$hotfix_arch" "$hotfix_go" vet -tags "$SINGBOX_BUILD_TAGS" \
  ./common/openbox ./dns ./experimental/clashapi ./protocol/tun ./experimental/obclient ./cmd/sing-box

hotfix_bundle="$hotfix_output/openbox-core-$hotfix_version-windows-$hotfix_arch"
rm -rf "$hotfix_bundle"
mkdir -p "$hotfix_bundle"
hotfix_binary="$hotfix_bundle/openbox-core.exe"
CGO_ENABLED=0 GOOS=windows GOARCH="$hotfix_arch" GOMAXPROCS=2 \
  "$hotfix_go" build -p 2 -trimpath -buildvcs=false -tags "$SINGBOX_BUILD_TAGS" \
  -ldflags "$hotfix_ldflags" \
  -o "$hotfix_binary" ./cmd/sing-box
cp LICENSE "$hotfix_bundle/LICENSE"
python3 "$hotfix_dir/windows-manifest.py" create "$hotfix_bundle" "$hotfix_arch" "$hotfix_version" "$hotfix_go"
python3 "$hotfix_dir/windows-manifest.py" verify "$hotfix_bundle" "$hotfix_arch" "$hotfix_version"
cd /
rm -rf "$hotfix_work"
printf 'Kernel: %s\n' "$hotfix_binary"
printf 'Tags: %s. No deployment or release was performed.\n' "$SINGBOX_BUILD_TAGS"
