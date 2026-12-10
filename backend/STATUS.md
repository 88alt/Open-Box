# 进度

只记**现在的状态**:当前状态、待办、已知限制、CI 门禁。做过什么看 `git log -- backend`;
2026-12-10 整理前的完整旧版(M0~M6 勾选清单、逐批日志)在 tag `docs-before-cleanup-*` 里,要查某个日期的细节就在那份里搜日期。
规则与有意例外见 `docs/ALIGNMENT.md`,对上游真机比对的结论见 `docs/UPSTREAM-DIFF.md`。

## 怎么用

1. 对账:`git fetch` 后 `git log --oneline origin/main -- backend`,和下面的「待办」对照;已做完的先改文档,不要重复实现。
2. 做「待办」里的第一项;完成 = 实现 + 测试通过 + 更新本文件 + 提交(`backend: <做了什么>`)+ 推送后 Backend 工作流全绿(见「CI 门禁」)。**文档更新与代码放同一个提交。**
3. 需真机的项:代码和单元测试做完后记入「需真机验证」,验完删掉。真机一律用**隔离安装根 + 独立端口 + 独立服务名**(`/tmp/<名字>/root`),不碰 `/opt/open-box`。
4. 接口分组名对应 `docs/ENDPOINTS.md` 里的二级标题。

## 当前状态(2026-12-10)

- 模块:M0 骨架、M1 配置流水线、M2 DNS 与过滤、M3 观测、M4 自动化、M5 系统运维、M6 打包与发布,代码与单元测试均已完成;
  双内核(sing-box / Mihomo)装配、预检、切换与回滚已完成;`update` 的下载 → 校验 → 解包 → 提交 → 重启已在隔离安装根上真跑通。
- 与上游:`catch-up-upstream` 当前是 v0.1.511;main 近期按 v0.1.509 / v0.1.510 对齐(见 `git log`)。键集与引用的核对口径见 `docs/ALIGNMENT.md` 第 2 节。
- 面板 / 后端接口:面板调用的接口后端全部有路由,`docs/ENDPOINTS.md` 无「缺口」条目。
- 工作流:`origin/main` 上 `backend.yml` 与 `release-backend.yml` 都在(同步脚本删过它们多次,开工先确认)。

## 待办(按顺序做)

1. **对齐 v0.1.511 的剩余 28 键**(2026-12-10 比对结论:462 与 511 **不一致**,main 对齐 511;462 的 Node 明文只作理解参考)。
   依据:462 2230 键、500 2420 键、511 2515 键;462 独有 `bandwidthManualTest` / `obUpdateChannel*`;`uptimeUnderMinute` 在 462 与 500 都有、511 删除;500→511 新增 96 键、改写 10 条长文案(评分公式、订阅登录提示等)。
   已对齐:6 条评分公式长文案(1.5×→2×、每周期补测 2 次、最新成功记录)、`unitMinute` / `unitSecond`、4 个 `quality*` 键(上游亦未引用)、删除 `uptimeUnderMinute`(511 已删)。
   已对齐(2026-12-10 晚):22 个 `subscriptionProgress*` + `subscriptionPreviewRetry`。后端在 `POST /subscriptions`、`/preview`、`/login`、`PATCH /{id}` 上按 `Accept: application/x-ndjson` 逐行回 `{progress}` / `{result}` / `{error}`,阶段 `login → fetching → parsing → vetting → saving → applying`;前端 `requestNdjson` 在 content-type 不是 ndjson 时回落 `json()`,老后端照样能用。
   **文案已改、代码未改**:`bwDrop` 仍是 6·(1.5ⁿ−1)(3 / 7.5 / 14.25 / 24.375 / 30);511 文案是首次 6 分、有效权重 2 时 18 分,对应 6·(2ⁿ−1)(封顶值未在文案里出现,按 30 推)。改代码要连 `nodequality` 的测试一起,否则面板说明与选路结果不符。
   剩余 28 键(节点标签 25、单点 3)都必须**连配套代码一起做**,只补键会变成死键且与上游引用不一致:
   - **节点标签 25 键**:`nodeTip*` 9 + `nodeUnlock*` 16。其中 6 个 tab 键里 4 个是**改名**(`nodeTipTabLatency/Bandwidth/Info/Risk` ↔ 现在用的 `nodeTipLatency` / `nodeTipBandwidth` / `nodeInfo` / `nodeRiskAssessment`,文案也不同),另 2 个是新 tab(score / unlock)。落点 `NodeLatencyTip.vue`;`LatencyTag.vue` 的评分刷新入口按上游改。
     解锁检测后端没有,**但不必从零猜**:上游调 `POST /api/openbox/node-info/{节点}/unlock`、请求体 `{refresh}`、返回 6 个流媒体与 6 个 AI 服务的状态,状态取值 `yes / originals / restricted / banned / no / failed`,detail 里再分 `full / rate_limit / vpn / timeout`;来源字段写的是 `MediaUnlockTest`。
   - **单点 3 键**:`customDnsAdd` / `iconIgoutuOnlineResults` / `routingPolicyRuleFormat`。`customDnsAdd` 不是改名:上游是「一条规则下挂多条上游服务器」的列表(`CustomDnsList` 在链式代理 / 客户端路由 / 设置 / 订阅四处复用),main 弹窗里只有一条 `CustomDnsFields`,要补列表。另两个是补界面(在线结果标题、路由规则格式化按钮)。
   - **顺带**:`nodeScoreRefresh*` 6 键 main 语言包里已有、代码里没有引用,属死键;其中只有 `nodeScoreRefresh` 是刷新按钮的 aria-label,另外 5 个是 Toast,做节点标签时一起接上。
   
2. **待核对的上游差异**(2026-12-09 真机比对留下的;之后的提交可能已处理一部分,开工前先看 `git log`,处理完删掉):
   - core 金标准要不要按 509 重建:509 的 sing-box 产物比 main 多两条写死的路由规则(`reject` `198.18.0.0/16` + `2001:2:0:8000::/49`;ghfast 三个域名直连,DNS 侧对应 `dns-direct`),
     以及出站挂 `domain_resolver: dns-sub-<hash16>`;改它们会打翻 `core/testdata/route_golden.json` 与 dns 金标准(462 口径),需先定基线策略;
   - `GET /client/v1/{rid}/regions`:`server` 段形状(509 是 `{name, region, regionAuto, icon, iconSvg, regionSvg}`)与 `groups[].rules` 多一条 LAN 网段直连;
   - 默认档案里 `dns.rewrite` 没种上游首次运行会种的两条默认重写规则;
   - 509 面板启动后 60 秒补跑一次 egress 探测,main 没有(509 没有后台周期,只有这一次补跑和 POST 触发),`isDue` 口径未取到,先不做。
   以上细节见 `docs/UPSTREAM-DIFF.md`。

## 需真机验证(代码与单元测试已完成)

以下在旧日志里标了「需真机」,真机验完后从这里删掉:

- DNS 页「不进 FakeIP 的域名」(mihomo `fake-ip-filter`,例外 E)的后端部分。
- 路由页两列根因修复(`ip_is_private` 内建兜底、mihomo `no-resolve` 与 `AND` 端口规则、`preMatch` 的真实地址判定、`mihomo-dnsmasq` 标记与服务脚本 uci 全量接管)。
- 部署「怎么判定失败」两条内核各一套(`internal/kernelwatch`:重启前日志标记、FATAL 提取、起 tun / auto_redirect 的重试、晚崩盯防、auto_redirect 降级)。
- 站点集翻面 FlipSyncer 的 routingHash 闸与前两项正确性补齐(只覆盖 sing-box)。
- 全新安装的默认档案补齐成上游那一套(12 个站点集、2 个默认组、FakeIP 默认开)。

## 已知限制

- Windows 上有几个既有测试包不过(与改动无关,Linux / CI 不触发):`internal/store`(rename 覆盖被占用文件)、`internal/system`(脚本路径分隔符)、`internal/nsprobe`、`internal/clientapp`、`internal/mihomo` 的路径与权限位断言(2026-11-25 记录)。
- 本机 `bin/` 下的测试二进制在 Windows 上可能报 `Access is denied`(执行策略),CI 上正常。涉及 sing-box 的测试**不要只看 SKIP**,先用本机的 sing-box 实跑。
- mihomo 的日志不含单次 DNS 解析行,所以 `terminal-test` 的 `kernelDns` 在 mihomo 下取不到,是内核能力差异,与上游一致。
- 预检里 sing-box 一侧的 `firewall` 回 `notApplicable`(main 的 sing-box 配置不生成入口 nft)。
- 站点集翻面只覆盖 sing-box、`detectedNodeDns` 只读订阅原文的 `dns` 段:见 `backend/README.md`「已知限制」。
- Docker(`container`)平台不在范围内,不做。
- 设备上 `PUT /profile` 是**补丁合并**,只带要改的键;带整份档案会写出重复键导致后写覆盖前写。
- 路由器上没有 `nohup` / `pkill`,后台起进程用 `setsid`;交叉编译前先确认目标架构(amd64 / arm64)。
- 面板整页白屏的教训:上游 `panel/dist` 入口文件只有 `.gz` 预压缩版,后端 `serveFile` 必须保留 gzip 回退(`internal/server/static.go`,带 `Content-Encoding` 与 `Vary`)。

## CI 门禁(每次开工、续跑先读;优先级高于一切待办)

Backend 工作流(`.github/workflows/backend.yml`)是 main 上唯一的自动验收:在 `backend/` 或该文件有改动的推送上跑,任务是 `Test`(行尾门禁、gofmt、go vet、go test -race)和 `Build (amd64)` / `Build (arm64)`。`release-backend.yml` 只能手动触发。

1. **开工先确认两个工作流还在**:`git ls-tree origin/main .github/workflows/` 必须同时列出 `backend.yml` 和 `release-backend.yml`。不在 → 用 `git log --diff-filter=D --format=%h -- .github/workflows/backend.yml` 找到删除它的提交,从该提交的**父提交**原样取回(`git checkout <父提交> -- .github/workflows/`),单独一个提交(`ci: 恢复被同步删掉的工作流`)推送。
2. **改了 `backend/` 下的文件**,推送前在 `backend/` 下依次跑:`gofmt -l .`(必须没有任何输出)、`go vet ./...`、`go test ./...`;行尾一律 LF(CI 第一步 `scripts/check-eol.sh` 会拦 CRLF)。本地要有同版本 sing-box 才能跑依赖内核的包,`REQUIRE_SINGBOX=1` 时缺依赖直接红,`skip` 一律不当通过。
3. **推送后查云端结果**(公开仓库,不用登录):`git rev-parse HEAD` 取完整提交号,
   `curl -s https://api.github.com/repos/timeflysoon/Open-Box/commits/<完整提交号>/check-runs`,
   要看到 `Test`、`Build (amd64)`、`Build (arm64)` 每一项都是 `status: completed` 且 `conclusion: success`。还没出现或 `in_progress` 就等 30 秒再查,最多等 10 分钟。
4. **红了就停在这一批**:读失败任务的 `steps` 找 `conclusion: failure` 的那一步,先修,修复单独提交、单独推送,等修复提交全绿;红叉没清掉之前不许开始下一批。job 日志接口要 admin 权限,拿不到逐行输出时按 `steps` 判断。
5. **涉及 `backend/` 却没出现任何检查,当异常处理**,先按第 1 条确认工作流还在,再等。只改前端面板或文档(不碰 `backend/` 和 `backend.yml`)不会触发 Backend,没有检查是正常的。
6. **`cancelled` ≠ 失败**:先看同一分支上是否有更晚的提交把它顶掉;是 → 不回退、不修代码,如实记「该批 run 被取消,后续提交 <sha> 已通过」,以最新提交的检查为准。没有后续推送却 cancelled → 当异常,先重新观察一次。
7. **一次只推一批**:main 上的推送按队列依次运行、不会互相取消(`concurrency` 是维护者设的,**不要改**);涉及 `backend/` 的批次必须等 Backend 三项全绿才开始下一批。
8. 连续 3 批验证失败,或 main 上出现不是本任务产生的陌生提交(维护者的 `ci:` 提交、作者栏含 timeflysoon 的提交除外,先对账再继续),立即停止推送,把现状写进本文件。
9. **每次推送前都先 `git fetch` + rebase 到最新 `origin/main`**,不要假设远端没动。

## 核对工具

- 键集:`python3 panel/scripts/cmp-upstream-i18n.py`;引用:`python3 panel/scripts/cmp-upstream-refs.py`。口径、例外剔除与方法学陷阱见 `docs/ALIGNMENT.md` 第 2 节。
- 界面比对:`panel/docs/UI-ALIGN.md` 与 `panel/docs/ui-align/`。
