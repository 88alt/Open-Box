# mihomo 补丁集

官方基线：`MetaCubeX/mihomo v1.19.34`；golden 511：`v1.19.34-openbox.29`。

## 当前内容（批次 2–3，主模块 + deps）

- `overlay/`：511 相对官方新增的 48 个非 `.orig` 文件（含 `component/openbox/`、`adapter/outboundgroup/openbox_group*.go`、`hub/route/openbox_*.go` 等）。业务优选相关文件按计划保留，供批次 5 删除。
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

脚本从锁文件下载官方 `mihomo-v1.19.34-upstream.tar.gz`（自有固定 Release）和 511 基线 `mihomo-v1.19.34-openbox.29-source.tar.gz`，校验 SHA256，应用主模块 overlay/补丁；按 `deps/baselines.json` 校验官方 `go.mod` 版本并用 Go 模块缓存获取四个基线源码，核对 module/go.mod sum 后分别应用 overlay/补丁；最后用 `scripts/kernels/lib/compare-trees.py` 比对整树（统一排除 `.orig` 等规则）。

本地和 CI 结果：全树 1482/1482 文件一致（golden 1488 含 6 个 `.orig`，排除后 1482），缺失/多出/变更均为 0。

## 构建入口

`backend/packaging/build-kernels.sh` 调用本目录的 `prepare-source.sh <官方源码包> <目标树目录> [go-bin]` 生成可编译的完整树（主模块 + deps 四个分叉）。构建脚本从固定 Release 下载官方 `mihomo-v1.19.34-upstream.tar.gz`、校验 SHA256 后调用本脚本，再以 Go `1.26.11`、`with_gvisor` 编译，并写含 `upstream_ref`/`patchset_sha256` 的 BUILD-INFO。
