# mihomo 补丁集

官方基线：`MetaCubeX/mihomo v1.19.34`；golden 511：`v1.19.34-openbox.29`。

## 当前内容（批次 2，主模块）

- `overlay/`：511 相对官方新增的 48 个非 `.orig` 文件（含 `component/openbox/`、`adapter/outboundgroup/openbox_group*.go`、`hub/route/openbox_*.go` 等）。业务优选相关文件按计划保留，供批次 5 删除。
- `patches/series` + `patches/0001-openbox-main.patch`：70 个被修改官方文件的单一机械补丁（含 `go.mod`、`go.sum`）。不含新增文件、`deps/**` 或 `.orig`。
- 511 包内 6 个 `.orig` 文件已丢弃，不在 overlay/补丁中出现。
- `deps/` 四个分叉（`sing-tun`、`mipstack`、`wireguard-go`、`amneziawg-go`）由批次 3 单独处理。

## 重放校验

```sh
PYTHON=python3 sh scripts/kernels/mihomo/verify-replay.sh
```

脚本从锁文件下载官方 `mihomo-v1.19.34-upstream.tar.gz`（自有固定 Release）和 511 基线 `mihomo-v1.19.34-openbox.29-source.tar.gz`，校验 SHA256，依次复制 `overlay/`、按 `patches/series` 执行 `git apply --check` / `git apply`，最后用 `scripts/kernels/lib/compare-trees.py` 比对（本批排除 `deps/**` 与 `.orig`）。本地和 CI 结果：主模块 1098/1098 文件一致，缺失/多出/变更均为 0。
