# tools/perf

性能与稳定性审计的长期机制。只提供可重复的只读采样、窗口校验、对齐模板和发布前检查；不在未授权时修改设备配置。

## 目录

- `window_guard.py`：对设备做窗口起止快照并比较 router-kernel、config、mihomo.yaml、PID/starttime、autostart、app_storage 和外部 SSH 登录。
- `alignment-template.tsv`：462/main/511 对齐项与 `.5/.6` 并排数据模板。
- `release-side-by-side.md`：发布前并排验收清单。
- `assert_static.py`：无网络、无设备访问的 CI 静态断言。

## 窗口校验

```bash
python tools/perf/window_guard.py snapshot START
# 采样期间不手动改设备
python tools/perf/window_guard.py compare START END
```

默认设备：

```text
5=192.168.2.5,6=192.168.2.6,7=192.168.2.7
```

可用环境变量 `OPENBOX_PERF_HOSTS` 覆盖。快照默认写到仓库下 `.perf/windows/`。

判定规则：

- 比较间隔不足 600 秒时拒绝判定。
- 起止状态不一致时整窗标“无效，需重测”，不得只剔除变化项后继续并入结果。
- 本会话自身 SSH 连接和登录窗口应排除，避免把采样工具误判为外部操作。

## CI 断言

```bash
python tools/perf/assert_static.py
```

检查：

- 面板构建脚本调用 `precompress-dist.mjs`。
- 静态服务保留 `Accept-Encoding` 处理。
- 对齐模板、发布清单和窗口校验工具存在。
- 若 `panel/dist` 已构建，≥1024B 的 JS/CSS 必须有同名 `.gz`。

## 对齐口径

1. 除例外 A~G 外先对齐 462 明文。
2. 462 与 511 不一致时，按 511 行为做增量调整，验收只认 511。
3. 462 没有而 511 有的功能，观察 511 行为并做等效自构。
4. 例外 A~G 只记录，不修改。
