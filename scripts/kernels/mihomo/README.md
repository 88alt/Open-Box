# mihomo 补丁集（待批次 2–3 填充）

批次 2 将迁入新增文件的 `overlay/`（排除 `.orig`），并为 70 个被修改的官方文件生成主模块补丁与 `series`；批次 3 为 `sing-tun`、`mipstack`、`wireguard-go`、`amneziawg-go` 四个 `deps/` 分叉生成独立补丁；批次 6 再按主题拆分。

- 官方上游资产：`mihomo-v1.19.34-upstream.tar.gz`（见 `../kernels.lock.json`）
- Go 工具链：`1.26.11`
