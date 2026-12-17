# mihomo 补丁集

官方基线：`MetaCubeX/mihomo v1.19.34`；当前锁版本：`v1.19.34-openbox.30`（批次 5 删除业务优选后修订号 +1；基线来源 `v0.1.511`）。

## 当前内容（批次 2–3，主模块 + deps）

- `overlay/`：相对官方新增的非 `.orig` 文件（含 `component/openbox/`、`adapter/outboundgroup/openbox_group*.go`、`hub/route/openbox_*.go` 等）。业务优选文件 `openbox_business*.go` 已在批次 5 删除，相关字段/选路/测试同步清理。
- `patches/series` + `patches/0001-openbox-main.patch`：70 个被修改官方文件的单一机械补丁（含 `go.mod`、`go.sum`）。不含新增文件、`deps/**` 或 `.orig`。
- 511 包内 6 个 `.orig` 文件已丢弃，不在 overlay/补丁中出现。
- `deps/baselines.json`：从官方 `v1.19.34 go.mod` 读取的四个依赖基线、版本、module sum 与 go.mod sum。
- `deps/<name>/overlay/` + `deps/<name>/patches/series` + 补丁：
  - `sing-tun v0.4.29`：新增 `openbox_pure_entry_test.go`；修改 6 个文件；
  - `mipstack v0.0.0-20261019124225-9a80a07eaeb9`：新增 `openbox_mipstack_wait_test.go`；修改 `stack.go`；
  - `wireguard-go v0.0.0-20250820062549-a6cecdd7f57f`：新增 `device/openbox_wireguard_idle_test.go`；修改 `device/send.go`；
  - `amneziawg-go v0.0.0-20260908071407-0c1c6f40ecd7`：新增 `device/openbox_amneziawg_idle_test.go`；修改 `device/send.go`、`device_v1/send.go`。

## 重放校验与构建

```sh
PYTHON=python3 sh scripts/kernels/mihomo/verify-replay.sh
```

脚本从锁文件下载官方 `mihomo-v1.19.34-upstream.tar.gz` 与锁定的重放整树源码包（自有固定 Release），校验 SHA256，应用主模块 overlay/补丁；按 `deps/baselines.json` 校验官方 `go.mod` 版本并用 Go 模块缓存获取四个基线源码，核对 module/go.mod sum 后分别应用 overlay/补丁；最后用 `scripts/kernels/lib/compare-trees.py` 比对整树（统一排除 `.orig` 等规则）。

批次 5 在本地已通过 mihomo 重放准备与 `GOOS=linux go test -c`（`adapter/outboundgroup`、`component/openbox`）；新版本整树源码已由 `publish-kernel-sources` 上传到固定 Release，本地 `verify-replay.sh` 对照锁定资产为 1479/1479 文件一致。

## 构建入口

`backend/packaging/build-kernels.sh` 调用本目录的 `prepare-source.sh <官方源码包> <目标树目录> [go-bin]` 生成可编译的完整树（主模块 + deps 四个分叉）。构建脚本从固定 Release 下载官方 `mihomo-v1.19.34-upstream.tar.gz`、校验 SHA256 后调用本脚本，再以 Go `1.26.11`、`with_gvisor` 编译，并写含 `upstream_ref`/`patchset_sha256` 的 BUILD-INFO。
