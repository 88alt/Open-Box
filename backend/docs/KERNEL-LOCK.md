# 内核基线锁（main）

## 当前基线
- 对齐基线：`v0.1.511`
- sing-box：`1.14.4-openbox-68`
- mihomo：`v1.19.34-openbox.29`
- 唯一清单：`backend/packaging/kernels.lock.json`（版本、资产名、下载 URL、SHA256、解包顶层目录）
- 下载源只能是自有备份 release（`timeflysoon/Open-Box`）；**不得指向上游作者仓库（liandu2024/Open-Box）**，上游 release 可能很快删除或替换。resolver 会校验 URL 属于 `backup_repo` 与基线 tag。
- 构建读取：`backend/packaging/resolve-kernel-release.sh` 默认离线读锁；`build-kernels.sh` / `build-package.sh` / `kernel-fingerprint.sh` 都通过它取同一份值。
- 上游探测：`check-upstream` 仍会报告作者最新（例如 `v0.1.516`），但输出 `kernel_ref` 是锁定的构建基线，不会自动采用最新内核。`KERNEL_SOURCE_TAG` / `--tag` 仅作为显式临时实验覆盖，不是默认构建路径。

## 为什么锁定
`.5`（511 对照）实际运行 `1.14.4-openbox-68` / `v1.19.34-openbox.29`，而 `.6` 曾运行 516 的 `openbox-70` / `openbox.31`。实测已看到内核版本改变后端行为（如 mihomo `.29` 能加载 `etc/mihomo.hot.yaml`，`.31` 报 SAFE_PATHS 拒绝）。在逐项链路审计完成前，main 不能自动跟随上游最新内核。

## 升级流程（只有基线移动时才走）
1. 下载新旧版本的 sing-box / mihomo 源码包，先比对官方基线版本与 open-box 补丁差异，记录上游安全修复/bug 修复。
2. 更新 `kernels.lock.json` 的 baseline、version、asset、url、sha256，并保留上一基线记录。
3. 用 511/新基线设备跑双内核状态迁移矩阵与已有关键回归；`.6` 连续 3 次与 `.5`（目标基线）一致后再升级。
4. 更新 `AUDIT-TABLE.md` / `UNKNOWN-LIST.md`、版本日期，再提交推送。

## 待拆分项（后续）
当前上游源码包是“已打好补丁的整棵树”，官方内核与 Open-Box 魔改没有分成可独立升级的两层。这会导致官方内核安全修复/bug 修复无法只升官方部分。后续需要拆成“官方上游源码 + Open-Box 补丁序列”，并让构建重放补丁；在拆分完成前，每次升级都按上面的源码包差分流程人工审计，不直接追 `v0.1.*` 最新。
