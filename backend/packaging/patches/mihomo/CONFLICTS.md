# 补丁集对上游 Alpha 的试套结果

指令要求「导出之后先拿最新上游试套一次，记录冲突文件，不要自动绕过」。这里是记录。

## 2026-12-08

| 项 | 值 |
| --- | --- |
| 试套基准 | `MetaCubeX/mihomo` 的 `Alpha` 分支 `88001617`（不是 `main`，见下） |
| 补丁集 | 本目录 11 个 `.patch`（基准 `v1.19.34`） |
| 结果 | 9 个补丁干净套上，2 个失败：13 个 hunk 落在 6 个文件 |

### 冲突明细

| 补丁 | 文件 | 失败的 hunk |
| --- | --- | --- |
| `01-openbox.16.patch` | `config/config.go` | #3 |
| | `dns/enhancer.go` | #1、#2 |
| | `dns/middleware.go` | #3 |
| | `hub/executor/executor.go` | #4 |
| | `tunnel/tunnel.go` | #3 |
| `10-openbox.26.patch` | `config/config.go` | #1 |

### 结论

`MIHOMO_TRACK_UPSTREAM` 暂时保持 `0`。要打开，需要人工把这 13 个 hunk 对齐到新上游
（看清上游在这几处改了什么、我们的改动怎么落上去），然后在 `v1.19.34` 上确认能编出与
现有产物一致的二进制，再开开关。**不要**用 `patch --merge`、`-l`（忽略空白）或
`--fuzz` 混过去 —— 那会把半截改动编进内核，而且 `go build` 不会报错。

规模评估：冲突集中在 6 个文件，`dns/enhancer.go` 的 2 个 hunk 是整段被上游重排，
其余是上下文挪位，属于可处理的量级。

## 为什么基准是 `Alpha` 而不是 `main`

`MetaCubeX/mihomo` 的默认分支是 `main`，里面放的是一个 Python 包（Pydantic 模型），
不是这个 Go 项目。Go 代理在 `Alpha` 分支上。

所以：

- `git ls-remote <url> HEAD` 取到的是 `main` 的头（`008b91bf`），拿它当基准套补丁
  必然全失败 —— 2026-12-08 第一次试套就是这么错的。
- `check-upstream` 已改成取 `refs/heads/Alpha`，`versions.env` 里是
  `MIHOMO_UPSTREAM_BRANCH="Alpha"`。
- 判断「哪些文件被上游改过」时也要用 `0455d0d2...88001617` 这个区间比对，不要用 `main`。
