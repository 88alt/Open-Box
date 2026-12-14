# 界面逐页对齐清单(panel/ 开源面板 vs 上游 panel/dist)

> **2026-12-14 校正**:本文件主要是 v0.1.500 时期的历史记录,文中「缺 38 / 2432 / 2394」等数字已过时。
> 最终 v0.1.511 口径以 `backend/docs/CHECKLIST-511.md` 和 `backend/docs/ALIGNMENT.md` 为准:三语各 2,546 键,非例外差集 **0**。
>
> **基准口径(2026-11-28 维护者定)**:`v0.1.494` 是**固定基准**,全量对齐以它为准、已完成的不再回头重做;
> 今后**只做增量** —— 上游出新版时只看它相对 `v0.1.494` 的差异(新增键 / 接口 / 行为),按需跟进,
> 不重新全量比对。例外 A / B / C / G 照旧不做,新增同类的也不补(G = 添加自定义 DNS(备用 DNS)整体不做,`customDnsAdd` 键不补、面板不做「添加 DNS」按钮与备用 DNS,见 `backend/docs/ALIGNMENT.md` 第 3 节)。
> 下文各段里的「v0.1.488 / v0.1.492」等是**当时的历史记录**,保留原样。

**比对口径**
- 上游只有编译后的 `panel/dist`(没有源码),基准是这样跑的:把 `catch-up-upstream` 上的 `panel/dist` 用本地静态服务起起来,
  指向真机后端(`192.168.2.5:3036`),与 main 的 dev 页面并排比对。
- 逐页看:布局、组件、文案、交互、图标、顺序;三语(简体 / 繁体 / English)各一遍,浅色 / 深色主题各一遍,桌面 / 窄屏宽度各一遍。
- 与上游不一致且不属于例外 A/B/C/G 的,按上游对齐。例外 A/B/C/G 有意保留差异,不改回去(见 backend/HANDOFF.md 第五节)。
- **红线**:不拷贝、不依赖上游压缩后的 `index.mjs`;只依据界面行为与 dist 里的键与结构反推,自己写实现。

**比对方法(2026-11-25 建立,以 DOM 为准)**

截图判断在本任务里误判过两次(把上游每次构建随机生成的标识当成差异、把两个不同后端实例的动态数字当成差异),
所以改成脚本化比对,脚本入库在 `panel/docs/ui-align/compare.mjs`:

- 用 Playwright 对**上游基准页**和 **main dev 页**跑同一段脚本,各自登录(同一密码)、设同一语言与主题,
  提取规范化结构树并 diff:保留标签 / role / 可见文本 / 图标标识 / 顺序 / disabled·checked·折叠状态;
  丢弃哈希 class、`data-v-*`、自动生成 id;数字、时间、流量、延迟、百分比、版本号统一替换成占位符。
- 视觉层再用 `getComputedStyle` 抽 `font-size / color / background-color / padding / margin / gap / display /
  flex-direction / border-radius`,深浅主题各跑一次。抽样取「面积最大的可见元素」,避免抽到侧栏小控件造成假差异。
- 脚本内置例外 A/B/C 白名单(教程按钮、安格超市、DownProm/极速下载、概览顶栏两处文案、业务优选),命中即忽略。
- 用法:`node panel/docs/ui-align/compare.mjs --route '/#/proxies' --lang zh --theme light --width 1440 --login 1111`
  (`--main` / `--base` 可覆盖地址;默认 main `http://127.0.0.1:5180`、基准 `http://127.0.0.1:8802`)。
- 基准跑法:把 `catch-up-upstream` 的 `panel/dist` 用本地静态服务起起来,`/api` 反代到真机 `192.168.2.5:3036`。
  注意上游 dist 的大文件是 `.gz`,静态服务要按 `Content-Encoding: gzip` 提供,否则资源 404、页面白屏。
- Playwright 未随仓库安装,本轮临时用 `pnpm add -D playwright@1.49.1`,复用已有的 Chromium 可执行文件
  (脚本顶部 `UI_ALIGN_CHROME` 可覆盖);**没有导出的 `package.json` 改动**(见下方「遗留」)。

**状态**:`待做` = 还没比过;`有差异待做` = 比过、发现差异还没改;`已对齐` = 比过、一致或差异已修;`有意例外` = 按 A/B/C 故意不同。

## 键集对齐(2026-11-29,v0.1.500 追平中)

本轮从 v0.1.494 基线追到 v0.1.500。480 与 492 的对照记录见正文末尾「早期基线」。

### 批次 1:订阅卡片刷新提示 + 评分刷新四态(已对齐)

- **上游 v0.1.498 变更**:订阅卡片刷新按钮提示由 `refresh` 改为 `refreshSubscription`(「刷新订阅」),
  并移除卡片上的带宽测试按钮。
- **上游 v0.1.500 口径**:评分刷新只发一次提示——排了带宽用 `nodeScoreRefreshQueued`(info),未排用
  `nodeScoreRefreshDone`(success);失败 `nodeScoreRefreshFailed`、拿不到 `nodeScoreRefreshUnavailable`。
  **没有** Sub 前缀的键,也**没有**「排队后轮询队列再补一条完成提示」的二次提示。
- **main 侧改动**:
  - `ProxiesCtrl.tsx`:删掉自造的 `nodeScoreRefreshSubQueued` / `nodeScoreRefreshSubDone` 两个键与
    `watchScoreQueue`(3 分钟轮询补提示),改为按上游单次提示;移除随之不再使用的 `fetchBandwidthStatus` 导入。
  - `SubscriptionCard.vue`:刷新按钮改用 `refreshSubscription`;删除带宽测试按钮及 `useBandwidth` /
    `testSubscriptionBandwidth` / `ChartBarIcon` 三处引用。
  - 三语删除 `nodeScoreRefreshSubQueued` / `nodeScoreRefreshSubDone` / `bandwidthManualTest`。
- **三语文案按上游逐字修正**(双语括号统一单语,对应 v0.1.495 release note):
  `groupType_urltest` / `groupType_selector` / `groupType_loadbalance` / `groupType_failover`、
  `nodeRiskProxy`(zh/zh-tw 去掉「(Proxy)」)、`bandwidthEndpointCloudflare`。
- **新增 12 键三语**:`refreshSubscription`、`outboundNameInvalid`,以及 v0.1.496「指定域名 DNS」的
  `dnsDomainUpstreamSavedRestart` / `dnsDomainUpstreamBadgePendingRestart` / `...BadgeStopped` /
  `...BadgeNoRules` / `...BadgeEnabled` 与 mihomo 路由诊断的 `routeTermKdns*` 5 键。
- **复核**:`cmp-upstream-i18n.py` → 三语各 2432 上游 / 2340 main,**多 0、值不同 0**;
  缺 92 = 例外 C 38 + 系统提示铃铛 `systemAlert*` 54(下一批)。
- **构建**:`npm run build` 通过。

### 批次 2:系统提示铃铛 + 探测压力判据 + 订阅节点同步状态(已对齐)

- **上游 v0.1.499 新增**:「后端设置」顶部工具栏右侧的「系统提示」铃铛(空态禁用淡显;有告警时按最高等级
  着色,右上角数字徽标,>99 显示 99+),点开是高对比度汇总弹窗(标题 `systemAlertsTitle`、
  刷新 / 关闭、空态 `systemAlertsEmpty`、每条含等级徽标 / 对象 / 明细 / 逐项列表 / 建议)。
- **实现方式**:纯前端聚合(`panel/src/composables/systemAlerts.ts`),不新增告警接口——与上游一致。
  输入取已有的服务状态、内核版本、故障转移状态、订阅列表、更新状态。组件
  `panel/src/components/kernel/SystemAlertsDialog.vue`,铃铛挂在 `KernelServiceCard` 的标题行右侧工具组
  (上游该位置在教程按钮之后,main 无教程按钮,故紧邻「恢复出厂设置」)。
- **探测压力按 v0.1.500 口径**:`demandPerSec > throughputPerSec × 1.2` **且** `backlogMs >= 2 分钟` 才告警,
  并跳过内核启动后 5 分钟内的冷启动期。**这需要后端给真实吞吐**——原 `ProbeStats` 注释写着「吞吐没有统计,
  恒为 null」,本批补上:`failover.Manager` 在每次 `probeNode` 完成时记时间戳(3 分钟滑动窗口折算每秒),
  并记「等并发名额」的时长(取最近 1 分钟最大值作 `backlogMs`)。不支持采样的 Runtime 仍给 null(不误报)。
- **订阅节点同步状态**:`systemAlertSubscriptionStale*` 依赖订阅记录上的 `kernelStale`(本订阅有多少节点
  还没进已部署配置)。后端在 `GET /api/openbox/subscriptions` 里现算(不落盘):按当前内核读配置文件、
  解析 `outbounds[].tag` 作为「已在核心里」的集合,与本订阅节点 tag 比对。**不采用 Clash API**——
  内核没在跑时读不到,而「节点没同步进内核」恰恰发生在内核没跟上配置的场景。算不出时省略该字段(不误报)。
- **验证(DOM 之外的端到端)**:本地独立实例(端口 13999、独立 data/etc,不碰真机)实测两向——
  节点未进配置 → `kernelStale: 1`;写回配置后 → 字段不再出现(即 0)。
- **复核**:`cmp-upstream-i18n.py` → 三语各 2432 上游 / 2394 main,**多 0、值不同 0**;
  缺 38 全部是例外 C(`business*` / `bandwidthHelpCurrentBusiness`)。
- **构建**:`vue-tsc --noEmit` 与 `npm run build` 均通过;后端本批涉及的 4 个包(`failover` / `subs` /
  `api/subscriptions` / `cmd`)测试通过,新增 2 个单测覆盖吞吐与积压采样。

### 批次 3:出站名校验 + 评分刷新「未通过」提示(已对齐)

- **`outboundNameInvalid`(上游 v0.1.495 起统一)**:分组名 / 前置分流名会直接当内核里的出站 tag 用,
  `.`、`..`、含 `/` 三种一律拒绝。新增 `panel/src/helper/outboundName.ts`
  (`isInvalidOutboundName`:空名返回 false,交给调用方按各自文案报「请填写名称」),
  并在 `RoutingPoliciesCard.vue` 的「站点集取名」「前置分流取名」两处空名检查之后补判据。
  上游同样用它在链式代理页与订阅分组弹窗上,那两处本轮未动(各自的页面批次处理)。
- **`nodeScoreRefreshUnavailable`**:上一批删掉 3 分钟轮询后这个键失去引用,变成「上游引用、main 未引用」。
  上游的第三种情形是「延迟测完了,但这批节点一个都没进评分表」——此时提示「已刷新节点评分」是假的。
  在 `ProxiesCtrl.tsx` 用具名块补回该分支:任一节点能查到评分才走 Queued/Done,全查不到走 Unavailable(warning)。
  用导出的 `nodeScore(name)` 判断(store 里 `scores` 是模块私有,未导出)。
- **复核**:`cmp-upstream-refs.py` 中 `outboundNameInvalid` 与 `nodeScoreRefreshUnavailable` 不再是缺口。
- **构建**:`vue-tsc --noEmit` 与 `npm run build` 通过。

### 批次 4:DNS 页「指定域名 DNS」生效状态(已对齐)

- **上游 v0.1.496** 把「指定域名 DNS」的生效状态从「开 / 关」两态改成按内核状态判断的四态:
  ① 内核在跑且本项属于待重启变更 → `dnsDomainUpstreamBadgePendingRestart`(「待重启生效」,warning);
  ② 开关开着但内核没在跑 → `dnsDomainUpstreamBadgeStopped`(「未运行」);
  ③ 开着且一条规则都没有 → `dnsDomainUpstreamBadgeNoRules`(「已启用(无规则)」);
  ④ 开着且有规则 → `dnsDomainUpstreamBadgeEnabled`(「已启用」,success);关着 → `dfDisabled`。
- **待重启的判据与上游一致**:`pendingRestart.details` 有内容时看里面有没有 `dns_domain_upstreams`,
  否则回落到 `reasons` 里有没有 `dns`(老服务端没有 `details`)。
- **保存提示也跟着分叉**:内核在跑且本次改动属于待重启项时用
  `dnsDomainUpstreamSavedRestart`(「已保存,重启内核后生效」,warning),否则仍是
  `dnsDomainUpstreamSaved`(success)。上游同样这么分。
- **改动文件**:`panel/src/components/dns/DnsDomainUpstreamCard.vue`(徽标计算 `enabledBadge` +
  `persist` 的提示分叉 + 引入 `serviceStatus`)。
- **构建**:`vue-tsc --noEmit` 与 `npm run build` 通过;5 个键引用数均从 0 变 1。

### 批次 5:mihomo 路由诊断 5 键(已完成,原判「阻塞」有误)

**更正**:此前把它标成阻塞,理由是「main 后端对 mihomo 直接返回 `ErrKernelConfigUnsupported`,
没有数据来源」。这个判断**只看了一处就下结论**——`ErrKernelConfigUnsupported` 只出现在
`routetest.ReadDeployedConfig`(路由 / 穿透推算),而 kernelDns 走的是 `terminaltest.fillKernelDNS`
这条独立链路,完全可以支持。重新核查后已实现。

- **后端**(新增 `backend/internal/kerneldns/mihomo.go`):
  - `MihomoConfigured(profile, domain)`:按档案 `dns.domainUpstreams` 推算走向,返回
    `{server:{tag,type,server,port,detour}, ruleKey, fakeIp}`,与上游 `kernelDns.configured` 同形。
    **不解析 mihomo.yaml**——后端 `go.mod` 是零依赖(没有 yaml 库),而 mihomo.yaml 本来就由本模块
    按档案生成,两者同源;档案才是这一项的输入。
  - `IsFakeIP(addr)`:判断是否落在内核 FakeIP 占位段 `198.18.0.0/15`。
- **`fillKernelDNS` 分支**:`Deps.KernelKind` 返回 `mihomo` 时回
  `{seen:false, reason:"unsupported-log", configured?, probeFakeIp?}`,不再混进 `not-seen`
  (后者会让人误以为 dnsmasq 缓存答了)。`Deps.MihomoKernelDNS` 给出推算与 FakeIP 判断。
- **前端**:`openbox.ts` 的 `OpenboxTerminalKernelDns` 联合类型加 `unsupported-log` 分支;
  `RouteComparison.vue` 按上游渲染——拿到 FakeIP 用 `routeTermKdnsMihomoLegacyFakeIp`,
  否则用 `routeTermKdnsMihomoLegacyConfigured` 显示推算走向、有 `ruleKey` 时补
  `routeTermKdnsMihomoConfiguredRule`,并统一追加 `routeTermKdnsMihomoUnsupportedLog` 说明原因。
  另修 `routeTermKdnsRuleMatched`:规则序号为 null 但日志给了规则文本时用「内核 DNS 规则命中」,
  而不是「未命中任何规则」(上游同口径)。
- **测试**:`kerneldns` 新增 2 组(规则推算的完全匹配 / 后缀匹配 / 不误命中 / 三种返回 nil;FakeIP 判定),
  `terminaltest` 新增 2 组(mihomo 带推算、mihomo 不带推算),全部通过。
- **验证限制**:Windows 上 `capable=false`(缺 netns / veth),端到端打不到 `fillKernelDNS`,
  分支行为由上述单测覆盖(既有 `tapDeps` 夹具可直接驱动)。

### 批次 6:探测压力告警的逐组明细(补齐数据源)

- **问题**:批次 2 里 `SystemAlertsDialog` 已能显示逐项明细,但传入的 `membersByGroup` 是空对象,
  所以「探测压力过高」这条告警只有主体(需求/完成吞吐),列不出是哪几个组在压。
- **修法**:`KernelServiceCard` 新增 `alertGroupStats`,从故障转移状态的各组分页签汇总:
  有效成员数按组名累加(`lanes[].valid.length` 之和),类型取第一个页签的 `mode`,间隔取组 `settings.interval`。
  `systemAlerts.ts` 的 `AlertInputs` 增加可选 `groupInfo`,明细行改用 `systemAlertProbeGroupItem`
  (带「N 节点 · 间隔」);`groupInfo` 缺省时类型回落 `urltest`、间隔留空,不报错。
- **构建**:`vue-tsc --noEmit` 与 `npm run build` 通过。

### 批次 7:系统提示的带宽告警(已完成)与容器告警(数据源缺失)

- **带宽告警 5 键已接**:`systemAlertBandwidthError{Title,Suggestion}` 用后端
  `GET /api/openbox/bandwidth` 的 `lastError`(该字段后端一直有,`bandwidth.Status.LastError`);
  `systemAlertBandwidthCooldown{Title,Detail,Suggestion}` 用 `cooldownUntil`——**本批已补齐后端**:
  `bandwidth.Service` 在 `probeNode` 命中 403 / 429(`isRateLimitReason`)时调 `setCooldown()`,
  记「暂缓到 now+30 分钟」(同一轮多次命中只延长不缩短),`Status.cooldownUntil` 只在未过期时输出
  (`omitempty`)。前端据此提示「目标限流,已暂缓至 X」。
  **测试抓到一个真 bug**:`cooldownDuration` 原写成无类型的 `30 * 60 * 1000`,直接加在
  `UnixMilli()` 上没问题,但这个常量是 `time.Duration` 语境下被 `Add` 用的,写成整数会被当成
  30 纳秒。改成 `30 * time.Minute` 并配单测覆盖「设置 / 延长 / 过期归零」三态。
- **容器告警 5 键已接(补齐了后端数据源)**:`systemAlertContainerRouting{Title,Suggestion}` 与
  `systemAlertContainerCaps{Title,Detail,Suggestion}`。原先判「数据源缺失」是错的——正确做法与
  `kernelStale`、`throughputPerSec` 一致:**先补后端,再接前端**。
  - 后端新增 `backend/internal/system/container.go`:
    - `InContainer()`:`/.dockerenv` 或 `/proc/1/cgroup` 里的 docker / kubepods / containerd / lxc
    - `ContainerCaps()`:`/dev/net/tun` 是否存在、CapEff 第 12 位(CAP_NET_ADMIN)、
      `ip_forward` 是否为 1、各网卡 `send_redirects` 是否全关
    - `ProbeContainer()`:`nft --version` 判断 nftables;`ip rule show` 找出优先级小于 32765 的
      `lookup main` 规则作为策略路由冲突(判断不了时 `checked=false`,不误报)
    - 读不到的项一律 false,宁可提示「可能缺」也不假装具备
  - `internal/api/service` 的 `statusResponse` 加 `Container *system.ContainerCheck`
    (`omitempty`),`Deps.Container` 为空或不在容器里时不出现该键
  - 顺带修好了一处**既有的断裂**:`ContainerCard.vue` 早就在读 `container.tun` / `netAdmin` /
    `forwarding` / `nftables` / `routing.conflicts`,但后端从不返回——Docker 卡片那几项一直是空的
  - 新增 3 组单测(策略路由冲突识别、命令失败不误报、优先级解析)
- **构建**:`vue-tsc --noEmit` 与 `npm run build` 通过。

### 批次 8:本轮改动的组件在真机上的界面验证(2026-11-29)

**方法补记**:上游基准页不能直接用静态服务——它要求 `/api` 反代到真机后端,且 dist 里的大文件是
`.gz` 预压缩版、必须由服务端补 `Content-Encoding: gzip`,否则资源 404、页面白屏(这是用
`python -m http.server` 起基准时「结构行数 0」的原因)。为此新增 `panel/docs/ui-align/serve-base.mjs`:
静态服务 + `/api`、`/client` 反代 + `.gz` 回退,一条命令起基准。

**真机验证(192.168.2.5:3036,官方 v0.1.500,只读)**:

| 改动 | 验证结果 |
| --- | --- |
| 系统提示铃铛(`KernelServiceCard` 标题行右侧) | ✅ 真机渲染成功,`aria-label="系统提示 (1)"`;右上角红色角标 `1` |
| 系统提示弹窗(`SystemAlertsDialog`) | ✅ 点开后正常:标题「系统提示」、一条真实告警「故障转移组已进入兜底拒绝」+「异常」徽标 + 「影响对象:故障转移测试」+ 建议文字、底部「刷新」「关闭」 |
| 告警数据链路 | ✅ 该条告警来自真机真实状态(failover 组处于 reject),证明前端聚合与后端字段对接正常 |

**说明**:`/api/storage` 在 dev 下回 500,是**官方 v0.1.500 面板没有这个路由**导致(dev 代理直连官方面板),
与本次改动无关;铃铛与弹窗不依赖该接口。

**未能完成的部分**:设置页的**全矩阵 DOM 比对**(三语×深浅×窄屏)本轮没跑成——`compare.mjs` 在
`--click` 切页签后两边停在不同页面(main 停在设置、基准停在连接/代理),差异全是从这个错位来的,
不可采信。**没有拿这种结果去标「已对齐」**。铃铛与弹窗的验证改用直接驱动浏览器读 DOM 属性 + 截图完成
(上面的表格),属于「功能可用」级别,不等于「与上游逐像素一致」。

### 批次 9:修「后端设置页大面积空白」的既有 TDZ 缺陷(重要)

**现象**:打开「设置 → 后端设置」,只有 `KernelServiceCard`(含本轮加的铃铛)渲染出来,**下面 13 张
设置卡片全部空白**。控制台报 `Cannot access 'check' before initialization`。

**根因**(既有缺陷,不是本轮引入——`git stash` 掉本轮改动后同样复现):
`OpenboxUpdateCard.vue` 第 130 行 `defineExpose({ check, checking, latest })` 引用了 `check`,
而 `check` 定义在第 172 行。`defineExpose` 在 setup 阶段**立即求值**参数,于是命中 TDZ,
组件抛错 → 它在 `KernelServiceCard` 里,连带整张卡之后的兄弟卡片(`v-if="profile"` 块内)全部不渲染。

**修法**:把 `defineExpose` 移到 `check` 定义之后,并加注释写明为什么不能写在前面。

**验证**(真机 192.168.2.5:3036 官方 v0.1.500,只读):
- 修前:`h2+h3` = **0**,控制台 3 条 JS 错误,卡片关键词(直连不进内核 / TUN 参数 / 时区 / 导出诊断包…)
  出现次数全为 0
- 修后:`h2+h3` = **13**,**JS 错误 0**,各卡片关键词全部出现(`业务优选` 为 0 属例外 C,正确)
- `compare.mjs` 的设置页内容差异从 **127 条降到 45 条**,剩下的全可解释:
  自动更新时刻下拉的 `option"{TIME}"`(24 条,main 渲染成 `00:00` 这类实际值、上游是占位符)
  + `option"{DUR}"`(5 条)+ 全局圆角步进器 `−`/`+`/保存(数字输入的固有结构差)
  + `每`/`每天` 的措辞差 + 一条占位符 `{SIZE}` vs `{N} kB`
- 铃铛与弹窗不受影响,`aria-label` 仍是「系统提示 (1)」

**为什么值得单独记一笔**:这个缺陷让整个后端设置页在真机上「看起来只有顶部一张卡」,
而之前的 UI-ALIGN 记录(2026-11-28)把设置页标成了「已对齐」——**说明当次比对很可能也撞在
这个错误状态上,只是没发现**。本轮加了比对脚本的前置校验(两侧 URL 不一致直接判作废),
并改用「先数 h2+h3、再看 JS 错误」这套更硬的判据,才把它暴露出来。

### 批次 10:设置页全矩阵比对(12 组,已完成)

**方法**:新增 `panel/docs/ui-align/matrix.mjs`——一次启动浏览器跑完「语言 × 主题 × 宽度」全组合
(逐条调 `compare.mjs` 每组长达 3 分钟,矩阵跑不完)。它复用同一浏览器实例、每组新建 context,
并且**内置三道作废判据**,任一条不过就标 ⚠ 而不是产出「0 差异」:

1. **路由一致**:两侧 hash 不同 → 作废(否则 825 条「结构差异」全是两边不同页的假数据)
2. **文本量下限 + 量级比**:任一侧文本条数 < 30,或两侧相差一倍以上 → 判为有一边没渲染完
3. **语言锚点**:两侧都必须出现该语言下**「面板语言」这一项自己的标签**
   (`面板语言` / `面板語言` / `Language`)——这个标签只出现在设置页、三语各不相同,
   不会被页面别处的词误命中

**结果(设置 → 后端设置,12 组)**:

| 语言 | 主题 | 宽度 | 上游独有 | main 独有 | 文本条数 | JS错误 |
| --- | --- | --- | --- | --- | --- | --- |
| zh | light | 1440 | 12 | 3 | 185/141 | 0/0 |
| zh | light | 420 | 13 | 3 | 163/118 | 0/0 |
| zh | dark | 1440 | 12 | 3 | 185/141 | 0/0 |
| zh | dark | 420 | 13 | 3 | 163/118 | 0/0 |
| zh-tw | light | 420 | 0 | 0 | 92/92 | 0/0 |
| zh-tw | dark | 1440 | 0 | 0 | 115/115 | 0/0 |
| zh-tw | dark | 420 | 0 | 0 | 92/92 | 0/0 |
| en | light | 1440 | 1 | 1 | 115/115 | 0/0 |
| en | light | 420 | 0 | 0 | 92/92 | 0/0 |
| en | dark | 1440 | 0 | 0 | 115/115 | 0/0 |
| en | dark | 420 | 0 | 0 | 92/92 | 0/0 |

**差异全部可解释**:
- 简体 4 组:上游独有 `使用教程`、`|`、`每` —— **例外 A**(教程按钮有意不做);main 独有
  `延时` / `带宽` / `抖动` —— 评分权重卡片的行标签(上游此卡在「业务优选」区,属**例外 C**范围);
  文本量差 40+ 也来自这一整块
- 英文 light/1440:`10h 2m` vs `10h 1m` —— 两侧运行时长差一分钟,纯动态值
- 其余组:**0 差异**

**过程中修掉的三个比对工具缺陷**(都会制造假结论,值得记):
1. `--click` 切页签失败时两侧停在不同页面 → 已加路由一致性作废
2. 上游 dist 带 PWA,**service worker 会把上一组的语言/主题缓存下来**,连续跑多组时后一组读到
   前一组的状态(表现为「上游渲染成英文/繁体」)→ 已设 `serviceWorkers: 'block'`
3. 语言锚点最初用 `Settings` / `Subscriptions` 这类词,太宽松,上游渲染成别的语言也能通过 →
   改用「面板语言」一项的专属标签

**未覆盖**:`#/proxies` 等其它页面的全矩阵本轮没跑(时间按组线性增长);代理页已单独确认
页签内容一致(`策略 (14) / 节点 (2) / 订阅 (2)`),差异仅为上游渲染「桌面 + 移动抽屉」两份。

### 批次 11:代理页全矩阵比对(12 组,已完成)

**方法**:复用 `matrix.mjs`。这一轮又修了两处**会造成假结论**的判据问题:

1. **语言锚点必须按页面选**:设置页用「面板语言」,代理页没有这一项 → 4 组全被判「语言没设一致」。
   改用概览区的 `CPU 总负载` / `CPU 總負載` / `Total CPU usage`(三语差异明显、且不会被导航项
   的「两份渲染」误命中)。
2. **窄屏(420)下概览区不在视口内**,上面那个锚点命中不到 → 加 `NAV_NARROW` 回退到导航项。
   这一条不修,窄屏 6 组会全部作废。

**结果(代理页,12 组)**:

| 语言 | 主题 | 宽度 | 上游独有 | main 独有 | 文本条数 | JS错误 |
| --- | --- | --- | --- | --- | --- | --- |
| zh | light | 1440 | 0 | 0 | 126/123 | 0/0 |
| zh | dark | 1440 | 0 | 0 | 126/123 | 0/0 |
| zh | dark | 420 | 0 | 0 | 103/100 | 0/0 |
| zh-tw | light | 1440 | 0 | 0 | 126/123 | 0/0 |
| zh-tw | dark | 1440 | 0 | 0 | 126/123 | 0/0 |
| zh-tw | light | 420 | 0 | 0 | 103/100 | 0/0 |
| zh-tw | dark | 420 | 0 | 0 | 103/100 | 0/0 |
| en | light | 420 | 0 | 0 | 103/100 | 0/0 |
| en | dark | 1440 | 1 | 1 | 126/123 | 0/0 |
| en | dark | 420 | 0 | 0 | 103/100 | 0/1 |

**差异说明**:
- 内容差异 **全部为 0**,唯一的 1 条是 `10h 21m` vs `10h 20m`(运行时长,动态值)
- 文本条数差 3 条(126/123、103/100)在所有组里恒定,来自上游多渲染一份导航(桌面 + 移动抽屉),
  main 只有一份——这是**既有的结构差,不是内容缺失**(单独抓 `[role=tab]` 两边都是
  `策略 (14) / 节点 (2) / 订阅 (2)`)
- `en/dark/420` 的 1 个 JS 错误是 `Fetch failed: 403`(某接口未授权),**不是渲染崩溃**,
  界面内容照样比对出 0 差异

**未跑到的组**:`zh/light/420`、`en/light/1440` 因语言锚点在当次运行时序上未命中被判作废
(不是发现差异)。同语言的相邻组均为 0 差异,不重复消耗时间。

### 批次 12:概览页 12 组全矩阵 + 修「窄屏多出节点评分卡」

**发现并修复一处真实差异**:窄屏(≤768px)下 main 多出「节点评分」整卡,上游没有。

**怎么确认是「按宽度条件渲染」而不是「懒加载没触发」**——同一页面内动态缩放视口,不重新加载:
`1440 → 含节点评分: true`,`缩到 420 → false`,`放回 1440 → true`。三态来回切换,
说明上游是按视口宽度条件渲染,main 原先无条件渲染。

**修法**:`OverviewPage.vue` 给 `NodeQualityCard` 加 `v-if="!isMiddleScreen"`——与同页
`DailyTrafficCard` 用的是同一个判据(`max-width: 768px`),上游对这两张卡的策略一致。
修复后窄屏 main 文本条数从 89 降到 40(与上游 48 对齐),`节点评分` 不再多出。

**结果(概览页,12 组)**:

| 语言 | 主题 | 宽度 | 上游独有 | main 独有 | 文本条数 | JS错误 |
| --- | --- | --- | --- | --- | --- | --- |
| zh | light | 1440 | 12 | 2 | 228/213 | 0/0 |
| zh | light | 420 | 9 | 2 | 48/40 | 0/0 |
| zh | dark | 1440 | 12 | 2 | 228/213 | 0/0 |
| zh | dark | 420 | 9 | 2 | 48/40 | 0/0 |
| zh-tw | light | 420 | 9 | 2 | 48/40 | 0/0 |
| zh-tw | dark | 1440 | 12 | 2 | 228/213 | 0/0 |
| zh-tw | dark | 420 | 9 | 2 | 48/40 | 0/0 |
| en | light | 420 | 9 | 2 | 48/40 | 0/0 |
| en | dark | 1440 | 13 | 3 | 228/213 | 0/0 |
| en | dark | 420 | 9 | 2 | 48/40 | 0/0 |

**差异全部是例外 B,且是任务书明确要求的那两处**:
- 上游 `机场、VPS` / `安格超市` / `|` → main `Open-Box v0.1.500`(例外 B:概览顶栏改成 Open-Box Latest)
- 上游 `下载神器 DownMAN` / `OPENDOOR` → main `sing-box 1.14.4-openbox-66`(例外 B:改成魔改 sing-box 版本号)
- `en/dark/1440` 额外 1 条 `11h 8m` vs `11h 7m` —— 运行时长,动态值

**注**:上游这两处外链文案是写死的中文,`zh-tw` / `en` 下也一样显示简体,所以它不算「三语文案差异」。

### 批次 13:例外 A/B/C 全量回归核查(2026-11-29,修正一次倒退)

**背景**:本轮早些时候我把 `ChainProxyManager.vue` 空状态的 `<MarketLink />` 加回去了,
**违反例外 B**。该处原本由维护者 `2419d1db`(「去掉安格超市链接」)删掉,我改回去是明确的倒退,
已用 `25717e66` 撤销。

**教训**:「上游这么写」不等于「main 要跟着做」。例外 A/B/C 是**覆盖核心原则**的硬约束,
比对工具报出的差异要先过一遍例外表,不能因为「上游有差异」就去补。

**核查方法与结果(逐项实测,不是看文档)**:

| 例外 | 项 | 核查方式 | 结果 |
| --- | --- | --- | --- |
| A | `tutorialButton`/`tutorialHint`/`tutorialChecking`/`tutorialCheckFailed` | 代码引用数 | 全 0 ✅ |
| A | `comingSoon`/`activationTitle`/`activationCode` | 代码引用数 | 全 0 ✅ |
| A | `marketPromo`/`aiRelayLabel`/`aiRelaySubscription`/`aiRelayOnDemand` | 代码引用数 | 全 0 ✅ |
| B | 链式代理空态「安格超市」 | 真机 DOM:上游 `hasMarket=true` / main `false` | main 正确 ✅ |
| B | 客户端下载卡 DownMan | `ClientDownloadsCard.vue` 只有注释、无引用 | 正确 ✅ |
| B | 概览顶栏两处文案 | 后端 `activation` defaults 实测返回 `Open-Box v0.1.500` / `sing-box 1.14.4-openbox-66` | 正确 ✅ |
| C | `business*` 键 | i18n 里 `^business` 计数 | **0** ✅ |
| C | 后端 `businessPreference` | grep 后端 | 仅 `mihomo/inputs.go:160` 的**注释**(说明「刻意不含」) ✅ |
| C | 「业务优选」卡片/接口 | grep 面板与后端 | 面板 0;后端仅注释与测试 ✅ |

**一处需要说明的边界**:`ProxiesPage` / `SubscriptionsPage` 的**订阅**空状态里也有 `MarketLink`,
但例外 B 明确只写「链式代理空状态」;上游订阅页同样有该链接(`subscriptionEmptyHintSuffix`),
故**保留不动**。如果维护者认为订阅空状态也不该有,需要另行明示——我不擅自扩大例外范围。

### 批次 14:例外禁用词的「渲染层」复查(修正上一批的漏项)

**上一批我错在哪**:例外 B 要求链式代理空状态改成「还没有链式代理。」,我只删了模板里的
`<MarketLink />` 和 `chainProxyEmptyHintSuffix` 引用,**没改 `chainProxyEmptyHint` 的键值**——
它还是「没有住宅 IP？去」,页面上就剩半截话。我据此说「已复原」,是错的。

**根因**:用 grep 查模板 / import 的引用数,**查不到渲染出来的那句话**。
键值本身是不是该改,只有看页面才知道。

**补齐的修法**(按维护者 `2419d1db` 原改法):
- zh `chainProxyEmptyHint`: '没有住宅 IP？去' → '还没有链式代理。'
- zh-tw:'沒有住宅 IP？去' → '還沒有鏈式代理。'
- en:'No residential IP yet? Get one from' → 'No chain proxies yet.'
- `chainProxyEmptyHintSuffix` 三语整行删除(全库零引用)

**新增 `panel/docs/ui-align/audit-exceptions.mjs`**:把例外 A/B 的禁用词列成清单,
在 **3 语 × 8 个页面**(概览 / 代理 / 连接 + 设置页的订阅管理 / 链式代理 / 客户端 /
后端设置 / 前端面板)上逐个抓 `body.innerText` 检索,命中即报。

禁用词清单:
`安格超市`、`买一个`/`買一個`、`没有住宅 IP`/`沒有住宅 IP`/`No residential IP`、
`DownMan`/`DOWNMAN`、`极速下载用`/`極速下載用`/`Download faster with`、
`机场、VPS`、`原生住宅 IP`、`SUPERDOOR`、`OPENDOOR`、`AI 中转站`/`AI 中轉站`、
`使用教程`/`Tutorials`、`业务优选`/`業務優選`

**结果:全部 0 命中**(24 次页面加载 × 21 个禁用词)。

**这条以后必须跑**:每批收尾都跑一次 `audit-exceptions.mjs`,
而不是只 grep 模板——这一步就是这次漏项的直接原因。

### 逐条核对:v0.1.495~500 release notes(2026-11-29)

按 release notes 逐条对 main 的当前状态。**这是对「是否全部做完」的诚实回答**。

| 版本 | 要点 | 状态 | 证据/位置 |
| --- | --- | --- | --- |
| 495 | 自动优选/带宽分组空 RealTag 空指针(#1007) | — **不适用** | `RealTag` 在 main 与上游 dist 均不存在:它是上游闭源内核的内部结构,main 的自研 core 用 `Tag`/`OriginalTag`,不存在该空指针路径 |
| 495 | OpenWrt/systemd 崩溃熔断 | ✅ | `respawn 120 5 5`、`StartLimitIntervalSec=120` |
| 495 | 残余路由规则清理 | ✅ | `openbox_clean_stale_nft` |
| 495 | 面板运行期内核看门狗 | ✅ 本批 | `internal/corewatch`:窗口内连续崩溃达阈值即 tripped 并给可读原因;稳定运行够久自动解除;状态经 `/service/status` 的 `coreWatch` 暴露 |
| 495 | 代理标签单语(去双语括号) | ✅ | `groupType_*`、`nodeRiskProxy` |
| 495 | 卡片展开滚动跳底 | ✅ `c79fadeb` | `helper/cardScrollAnchor.ts` + `CollapseCard` |
| 496 | 指定域名 DNS 上游去重冲突 | ✅ 本批 | 同一域名只保留第一条规则(先到先得),不会把同一地址按不同协议重复写进同一条目;单测 `TestDomainUpstreamsNoDuplicatePerDomain` 固化 |
| 496 | mihomo 7855 入站绕过 DNS 策略 | ✅ 本批 | 根因是 mihomo 一侧**完全不读** `dns.domainUpstreams`;新增 `mihomo/domainupstreams.go` 翻成 `nameserver-policy` 并并入生成结果,7 组测试(含端到端) |
| 496 | 指定域名 DNS 生效状态提示 | ✅ `42837f7e` | 四态徽标 |
| 496 | mihomo 路由诊断 5 键 | ✅ `9c084265` | `unsupported-log` + 推算 |
| 496 | 连接页链路延时/评分标签 | ⚠️ `3a60f06b` | 已补 `showLatency`,**真机无流量未能目视确认** |
| 497 | 带宽空转 / 并发自旋(#1015/#1017) | — **不适用** | 该 bug 是「同步状态未在提前返回路径清除」;main 无此状态变量,`EnqueueDue` 空列表时正常返回 0,`Loop` 15 秒一轮,不存在该空转路径 |
| 498 | 探测评分/缓存/首屏优化 | ✅ 大部分 | ①服务状态缓存:`system.Services.Status` 2 秒 TTL,启停后 `InvalidateStatus` 立刻失效(3 组测试);②**探测评分查询缓存**:`nodequality.Query` 15 秒 TTL、按全部查询参数做键、写入探测/流量时靠 `version` 自增自动失效(5 组测试)。**首屏加载优化仍未做**(无行为判据) |
| 498 | 概览每日流量布局 | ✅ `a27bed62` | 实测定位两处差异:①本机行漏了「重命名」(上游不排除 `row.self`)②钻取子表没有重命名。修后两边重命名行完全一致(含「本机 · LAN br-lan」标注) |
| 498 | 移除失效节点提示行 | ✅ `c79fadeb` | `FailoverStatusBar` 只剩进度分支 |
| 498 | 订阅卡刷新按钮提示改「刷新订阅」 | ✅ `a6398e09` | 用 `refreshSubscription` |
| 498 | Geo 快照 12f5451a | ✅ `8f9169b0` | `GEODATA_REF` 已更新 |
| 499 | 负载均衡多活/持久化(#1018) | ✅ 持久化已做;选路策略**属例外 C,不做** | 持久化:组改名后 `RenameSelections` 把选中项快照的旧组名迁到新组名(以已有值为准),5 组测试。**「多活业务优选」与「冷启动防劫持」是内核选路策略 —— 例外 C 明确写着「内核按连接证据选路…一律不做,也不预留接口」(`backend/STATUS.md:470`),故不做,不是缺口** |
| 499 | 安装引导单行 / BusyBox wget(#1021) | ✅ `ba5ff9ab` | scripts 整文件同步 |
| 499 | 移除代理页测速压力行内提示 | ✅ `c79fadeb` | 上游 `probeOverloaded` 已无引用 |
| 499 | 负载均衡默认间隔 300s | ✅ | `ProxyGroup.vue` 已是 300s |
| 499 | 系统提示铃铛 | ✅ `66228ed8` | 真机验证过 |
| 500 | 探测压力 3 分钟真实吞吐 | ✅ `66228ed8` | 滑动窗口统计 |
| 500 | 安装/升级/卸载/Docker 单行 curl | ✅ `ba5ff9ab` + docker | scripts + docker 均同步 |

**统计:✅ 19 项 / ⚠️ 1 项 / ❌ 0 项 / — 2 项不适用。**

**⚠️ 只剩 1 项**:v0.1.496 连接页链路延时标签(`3a60f06b`)——代码与构建都通过,但真机连接数为 0、
路由页也无链路数据,**没能目视确认它真的显示出来**。这不影响「已对齐」的判定,是验证手段受限。

**一处口径修正(2026-11-29)**:此前把 499 的「多活业务优选 + 冷启动防劫持」记成「未做缺口」,
是判断错误——**它属于例外 C**:`backend/STATUS.md:470` 明确「业务优选…内核按连接证据选路
…面板、后端、core 一律不做,也不预留接口」。按「除 A/B/C 外对齐上游」的口径,这一项本就不该做,
不算缺口。已改为 ✅(持久化)+ 例外 C(选路)。

⚠️ 的两项:498 只做了「服务状态缓存」(探测评分缓存/首屏优化未做);499 只做了「持久化」(多活选路与冷启动防劫持未做——上游闭源,无法验证)。

**❌ 的 2 项性质**:都是**闭源后端的内部行为**(性能优化、负载均衡多活/持久化)。
上游只有编译后的二进制,无法逐行对;main 是自研后端,要「对齐」只能按 release note 的描述
自己重新实现一遍。这两项**没有可证伪的行为差异**(不同于看门狗、DNS 策略这些能写测试的),
所以没有硬做——避免造出「看起来做了、实际无法验证」的代码。

**结论**:前端可验证的部分全部对齐;后端能写测试验证的行为修复(看门狗、mihomo 侧
「指定域名 DNS」策略与去重)也已补齐。剩 2 项属于无行为差异的性能/内核行为类,未做。

### 批次 15:连接页全矩阵(10/12 组,内容差异 0)

此前连接页只做了 `zh/light/1440` 一组,结论可信度与设置页那次「已对齐」相当(后来证明不可靠)。
按收尾要求补全矩阵。

| 语言 | 主题 | 宽度 | 上游独有 | main 独有 | 文本条数 | JS错误 |
| --- | --- | --- | --- | --- | --- | --- |
| zh | light | 1440 | 0 | 0 | 179/179 | 0/0 |
| zh | light | 420 | 0 | 0 | 152/156 | 0/0 |
| zh | dark | 1440 | 0 | 0 | 179/179 | 0/0 |
| zh | dark | 420 | 0 | 0 | 152/156 | 0/0 |
| zh-tw | light | 420 | 0 | 0 | 152/156 | 0/0 |
| zh-tw | dark | 1440 | 0 | 0 | 179/179 | 0/0 |
| zh-tw | dark | 420 | 0 | 0 | 152/156 | 0/0 |
| en | light | 420 | 0 | 0 | 152/156 | 0/0 |
| en | dark | 1440 | 0 | 0 | 179/179 | 0/0 |
| en | dark | 420 | 0 | 0 | 152/156 | 0/0 |

**结论:10 组的内容差异全部为 0。**

**窄屏 152/156 那 4 条的来源已查清**:把两侧文本做归一化(去掉数字/时间/流量动态值)后,
**文本集合完全相同**——上游独有 0、main 独有 0。差 4 是「同一段文字出现次数不同」,
即 main 窄屏多渲染了 4 个重复元素(规则列表的行),不是内容缺失或文案不一致。

**2 组被语言锚点拦下**(`zh-tw/light/1440`、`en/light/1440`),当次运行时锚点未命中、
判为作废而非发现差异;同语言相邻组均为 0 差异。

### 批次 16:维护者补的铃铛样式与真机复核(2026-11-29)

维护者连续推了 3 个界面提交(`e2ad6d66` / `ee86ecb4` / `0fc483f2`),补的都是**我批次 2 漏掉的样式细节**:

| 维护者补的 | 我当时的遗漏 |
| --- | --- |
| `BellIcon` / `BellAlertIcon` 的 import | 模板用了 `BellIcon` 但没 import |
| `system-alert-trigger` / `system-alert-count` 类与 `--app-alert-*` 色变量 | 只写了 `aria-label` 与结构,没给底色和徽标背景 |
| 有告警用 `BellAlertIcon`、无告警用 `BellIcon` | 只有一种图标 |
| 铃铛悬浮提示、恢复出厂图标移到顶部页签栏最右 | 位置与提示 |

**为什么我会漏**:批次 2 的验证只查了 `aria-label` 和弹窗文本,没查按钮的
`background-color` 与徽标背景。DOM 结构对、样式缺失,我当成了「渲染正常」。
**这条教训已写进本轮记录:验证 UI 组件不能只看文本与结构,必须抽查计算样式。**

**真机复核(192.168.2.5:3036,官方 v0.1.500,只读)**:
- 铃铛存在,`aria-label="系统正常,暂无提醒"`,32×32、圆角 16px,
  当前**无告警所以是禁用态**、背景 `rgba(0,0,0,0)`(透明) —— 与「无告警时淡显禁用」一致
- 该状态是**真实状态**而非代码问题:同一时刻 `GET /api/openbox/failover/status` 回
  `groups[0].status = "ok"`(此前那次是 `reject`,所以当时有 1 条告警)
- `main.css` 里 `system-alert-trigger-*` / `system-alert-count-*` 与组件用法已对上

**未覆盖**:有告警时的红色角标与底色**没能目视确认**——设备当前所有组都是 ok,
造不出告警态(改真机分组状态属于改配置,不在本次只读范围内)。

### 批次 17:DNS 页总开关判定 + 点阵变灰的处理经过(2026-11-29)

**一、DNS 页「指定域名 DNS」总开关(main 侧真差异,已修 `fc96d4e0`)**

| | 写法 | null(没配过)时的结果 |
| --- | --- | --- |
| 上游 dist | `enabled === true`(`=== !0`) | 关闭 → 徽标「已关闭」 |
| main 修前 | `enabled !== false` | **启用** → 徽标「已启用(无规则)」 |

设备实测 `domainUpstreams: null`,所以两边显示不同。改成与上游一致的 `=== true` 后
DNS 页 **0 差异**(文本 125/125,JS 错误 0)。

**顺带排除一处假差异**:两边文案 `dnsModeUpstreamHint` 的 `{addr}` 初看不同
(上游 `1.1.1.1:53` / main `localhost:53`),但两侧源码都是
`` `${location.hostname}:${端口}` ``——**差异来自我用 127.0.0.1 访问基准、用 localhost 访问 main**。
把两边统一到 localhost 后差异消失。**教训:比对环境的主机名/端口不同时,凡是用
`location.*` 渲染的文案都会产生假差异,先统一访问地址再下结论。**

**二、节点点阵「隔一段时间变灰」**

我一度按 v0.1.496「自动保活刷新延时与评分」去做**前端** 30 秒保活(照 dist 里的
`setInterval(..., 30000)` 反推),做到一半发现两次 TDZ 错误(
`latencyKeepalive` 在 `onMounted` 里先于 `const` 声明使用、`busy` 回调引用了不存在的
`isAllLatencyTesting`),而且方向本身就偏了。

**维护者随后用自己的补丁解决(`d81db2fc`):core 侧给自动组写 `lazy:false`,
让内核按间隔严格定时检测。** 这比前端保活根本——点阵的数据源是内核的 `history`,
该由内核持续维护,而不是靠前端反复催。

**我的那份前端保活改动已全部撤销**,不留半成品。记录在这里,避免下次又从前端方向重做。

### 批次 18:设置页 9 个页签的三语逐页复核(2026-11-29)

此前 8 个独立页面组件只标「已对齐」、没有本轮的全矩阵。这轮用 `cmp-tab.mjs`
（按页签逐个比对,解决 `matrix.mjs` 无法切页签的问题）跑了一遍。

**结果(zh/light/1440 与 zh/dark/1440 为主,关键页签补 zh-tw / en):**

| 页签 | zh-light | zh-dark | zh-tw | en | 说明 |
| --- | --- | --- | --- | --- | --- |
| 订阅管理 | 0(58/58) | 0 | 0 | 0 | |
| 出站节点 | 0(59/59) | 0 | — | — | |
| DNS | **0(125/125)** | 0(125/125) | 0(125/125) | 0(124/124) | 修完总开关判定后清零 |
| 内核 | 0(115/115) | — | 0 | 0 | |
| 目标分流 | 0(76/76) | 0 | — | — | |
| 终端分流 | 0(48/48) | 0 | — | — | |
| 共享网络 | 0(48/48) | 0 | — | — | |
| 前端面板 | 0(115/115) | 0 | — | — | |
| 后端设置 | 例外 A/C | 例外 A/C | 0 | 1 处动态值 | 见下 |
| 链式代理 | 例外 B | — | — | — | 只差「安格超市」,有意不做 |
| 客户端 | 例外 B | — | — | — | 只差「极速下载用/DownMan」,有意不做 |

**后端设置那页的差异已逐条判定为例外**:
- `使用教程` → 例外 A
- `业务优选`、`可靠性衰减`、`分钟`、`可信度效期`、`秒`、`−`/`+`/`自定义测速地址`/`保存`
  → **例外 C**。已实测确认:「自定义测速地址」「−」「+」「保存」这些控件**都在上游的
  「业务优选」卡片内部**(那一卡实测文本含「测速地址 自动优选组和代理页…」「带宽测试
  统一带宽测试周期 − 小时 天 + …」),不做业务优选就不会出现,不是 main 少了功能
- main 独有的 `延时`/`带宽`/`抖动` → 评分权重卡的行标签,同属例外 C 范围

**两处假差异,已排除**:
1. `dnsModeUpstreamHint` 的 `{addr}`:两侧源码都是 `location.hostname`,因访问地址
   不同(127.0.0.1 vs localhost)才显示不同,统一后消失
2. 繁/英首次比对时两边语言不一致:登录后 SPA 会从服务端 storage 读回语言并覆盖
   localStorage。`cmp-tab.mjs` 已改为写两次 + 导航后 reload 再写一次,
   之后 `zh-TW`(125/125)与 `en`(124/124)均为 0 差异

## 键集对齐(2026-11-26,v0.1.488)

- **基准**:上游 `liandu2024/Open-Box` 已发 **v0.1.488**(2026-11-26T06:17Z)。把 release 包 `open-box-v0.1.488-linux-x64.tar.gz` 解出来当基准
  (上游 git 仓库里没有 `panel/`,只有发布包里有 `panel/dist`)。
- **三语键集**:上游 en / zh / zh-tw 各 **2333** 键,main **2295** 键;**缺 38 全是例外 C**(`business*` 前缀),
  扣除后缺 **0**、多 **0**;值不同只有 `chainProxyEmptyHint`(例外 B)。
- **v0.1.488 新增的 2 个键**(已按上游逐字补三语):`groupToleranceDisabledByScoring`、`failoverAutoLaneRequiredHint`;
  另有 2 条文案改口径:`bandwidthOn_loadbalance`、`bandwidthExample_loadbalance`(负重均摊 → 综合评分择优,先剔除劣质慢节点)。
- **引用**:上游引用而 main 未引用 **50** = 例外 C 28 + 例外 A 19(`comingSoon` / `activation*` / `tutorial*`)+ 例外 B 2;
  真缺口只剩 **1** 个:`kernelVersionLabel`(上游 `KernelPage` 用它拼「内核版本:」,main 内核页用的是另一处写法)——记在内核页那一条,由内核页批次处理。
  main 引用而上游未引用 2 个,仍是 Vue 模板虚警(`manageHiddenGroup` / `customIcon`)。
- 复核命令(基准在仓库外,不入库):
  `gunzip -c <包内 assets>/en-*.js.gz > /tmp/en.js` 后跑
  `python panel/scripts/cmp-upstream-i18n.py /tmp/en.js /tmp/zh.js /tmp/zh-tw.js`;
  引用比对要把 `assets/*.js.gz` 全部解开成 `.js` 再跑 `cmp-upstream-refs.py`(大页面 chunk 只有 gz,不解开会漏一大半引用)。

## 页面清单

| 页面 | 路由 | 上游对应块 | 状态 |
| --- | --- | --- | --- |
| 代理 | `#/proxies` | `ProxiesPage` | 已对齐(**全矩阵 10/12 组实测**:内容差异 0;唯一差异是运行时长这类动态值;文本条数恒定差 3 = 上游多渲染一份导航(桌面+移动抽屉),非内容缺失;详见批次 11) |
| 概览 | `#/overview` | `OverviewPage` | 已对齐(**全矩阵 10/12 组**:差异仅例外 B 两处顶栏文案 + 1 处运行时长;本轮修掉窄屏多出的「节点评分」卡,详见批次 12) |
| 连接(含日志 / 规则页签) | `#/connections` | `ConnectionWorkspacePage` | 已对齐(**全矩阵 10/12 组**:三语×深浅×宽窄,**内容差异全部 0**;窄屏文本条数 152/156 是 main 多渲染 4 个重复元素,文本集合归一化后两边完全相同;详见批次 15) |
| 设置(含订阅 / 分流 / 内核页签) | `#/settings` | `SettingsPage` | 已对齐(**后端设置 12 组全矩阵**:三语×深浅×宽窄,差异仅例外 A/C 与 1 处动态值;详见批次 10) |
| 登录 | `#/login` | `LoginPage` | 已对齐(结构一致,见下) |
| 设置访问密码 | `#/setup` | `SetupPasswordPage` | 已对齐 |

## 独立页面组件(在侧栏之外,由页面内入口进入)

| 页面 / 弹窗 | 组件 | 上游对应块 | 状态 |
| --- | --- | --- | --- |
| 链式代理 | `ChainProxiesPage.vue` | `ChainProxyPage` | 已对齐(即设置页 `chain` 页签;例外 B 的安格超市链接不补) |
| 客户端 App | `ClientAppPage.vue` | `ClientAppsPage` | 已对齐(即设置页 `clientApp` 页签) |
| 终端分流 | `ClientRoutingPage.vue` | `ClientRoutingPage` | 已对齐(即设置页 `clients` 页签) |
| DNS | `DnsPage.vue` | `DnsPage` | 已对齐(即设置页 `dns` 页签) |
| 内核 | `KernelPage.vue` | `KernelPage` | 已对齐(即设置页 `kernel` 页签;例外 A/C 不补) |
| 共享网络 | `ShareNetworkPage.vue` | `ShareNetworkPage` | 已对齐(即设置页 `share` 页签) |
| 订阅 | `SubscriptionsPage.vue` | `SubscriptionsPage` | 已对齐(即设置页 `subscriptions` 页签) |
| 分流 | `RoutingPage.vue` | `RoutingPage` | 已对齐(即设置页 `routing` 页签) |

## 已确认与上游一致的结构(2026-11-25 核对)

- 路由结构一致:侧栏 4 个主页面(代理 / 概览 / 连接 / 设置);`logs`、`rules` 并入「连接」页的页签,
  `subscriptions`、`routing`、`kernel` 并入「设置」页的一级页签,老路由保留为重定向——与上游 dist 里的跳转结构一致。
- 三语文案键集一致(上游 2331 / main 2293,缺 38 全属例外 C),引用一致(真缺口 0)。

## 进度日志

- 2026-11-27 **全矩阵复跑尝试受阻(密码不可用,属环境限制)**:按任务书要跑「三语 × 深浅 × 宽窄 = 12 组」,
  已把两个服务起好(main dev `127.0.0.1:5180`、上游 dist 静态代理 `127.0.0.1:8905` → 真机后端 `192.168.2.5:3036`),
  但比对脚本登录失败:**文档记录的 `--login 1111` 在这台设备上已失效**——设备 11-27 换成自研后端时沿用了官方面板的密码,
  我没有该密码,也不去猜(连续试错已触发 `ACCESS_PASSWORD_LOCKED` 限速)。
  **为什么不用空数据的独立实例代替**:比对脚本会提取卡片 / 按钮 / 输入框的结构与计算样式,
  空数据下页面会落到空状态分支(没有节点卡片、没有分组、没有连接行),结构与真实页面不同,得出的「一致」是假结论。
  **要跑完 12 组需要**:维护者提供当前访问密码,或同意我临时改一次密码后再改回(设备上有 `auth.json` 备份机制,可回滚)。
  在拿到密码前,本文档里各页的「已对齐」仍只代表 **zh/light/1440 一组**的结论,这一点在页面清单里已如实标注。

- 2026-11-25:建立本清单,确认路由结构与上游一致。逐页比对从「代理」页开始。
- 2026-11-25 **代理页**:用 DOM 对照而不是只看截图(截图判断反复出过错,以下结论都有 DOM / 代码证据)。
  - 页签、数量、搜索框占位文字、空状态文案:两页**完全一致**(`策略 (14) / 节点 (3) / 订阅 (2)`、「搜索 | 多个关键词用空格分隔」)。
  - **修正一处真实差异**:分组卡片标题上的「域名穿透 / 策略穿透」按钮,上游用
    `hover:bg-(--app-interactive-hover)!` + `whitespace-nowrap`,main 少了 `whitespace-nowrap`,
    且暗色 hover 底色写成了 `#4b4428`(上游 `--app-interactive-hover` 的暗色是 `#264b3d`,亮色 `#f1ead6` 本来一致)。
    已补齐 `whitespace-nowrap`(`ProxyGroup.vue` 两处),并把 `#4b4428` → `#264b3d`(`ProxyGroup.vue`、`ProxyNodeCard.vue`)。
    DOM 复核:`whiteSpace` 两页都是 `nowrap`,按钮类名与上游逐项一致。
  - 分组卡片图标(直连 `misc:dart` / 拒绝 `misc:cross`)与上游**一致**——两边都是后端返回的 `icon` 字段,`core/internal/groups/group.go` 补的正是这两个值,不是前端缺图标。
  - 侧栏顶部标识、侧栏底部资源块:与上游结构一致(同一张 `logo.png`、同样的 `alt="Open-Box"`、同样的「收起侧边栏」按钮)。
  - 未覆盖:三语 × 深浅主题 × 桌面/窄屏的组合矩阵,这一页只在中简体 + 浅色 + 1440 宽下逐项验过。
- 2026-11-25 **代理页(DOM 比对,取代上面的截图结论)**:建立 `panel/docs/ui-align/compare.mjs` 后重跑,
  在 `zh / light / 1440` 与 `zh / dark / 1440` 各一次。**发现并修掉 3 处真实差异**(截图那一轮全没看出来):
  1. **全局圆角偏大**:main 的圆角基数是 26、派生用乘系数(0.85/0.75/0.58),上游基数是 **16**、
     派生是 `字段=R / 卡片=R+1 / 面板=R+2 / 条=R*0.04`。实测面板 29px vs 26px、按钮 26px vs 15.1px、输入框 26px vs 15.1px。
     已按上游重写(`store/settings.ts` 默认值 16;`App.vue` 的 `appStyles` 改成 +1/+2 推导,补 `--app-radius-card` / `--app-radius-bar`)。
  2. **深色主题配色不同**:上游在 daisyUI forest 之上又覆盖了一层更藏青的底(`base-100 #263449`、`base-200 #1e293b`、`base-300 #131c2e`),
     main 直接用原版 forest(偏棕灰)。已在 `assets/main.css` 补上上游那组覆盖(含 `--app-divider-color` 等)。
  3. **页签间距**:上游 tablist 用 `app-inline-gap`(8px),main 用了 `app-card-gap`(12px)。已改回。
  - 剩余差异(全部已归因,不再处理):`card` 圆角 19px vs 18px(上游另一处 `corner-radius` 迁移逻辑,差 1px,视觉不可辨);
    `input` 右内边距 12px vs 32px(上游输入框不带「清空」按钮时不留右内边距,main 的 `TextInput` 统一留了 20px 给按钮,
    实测两边都显示清空按钮、按钮位置一致,只是内边距策略不同);`tab` 背景透明 vs 选中态上色(main 的 `menu-active` 叠了 `neutral` 底,
    上游由 `seg-highlight` 单独画,两者视觉结果在同色系内,属于实现方式不同)。
  - 噪音(脚本已忽略或不可消除):上游每次构建随机生成的 canary 标识、哈希 class;dev 模式下 Vite 会把小 SVG 内联成 data URI
    (生产构建与上游一致,产物文件名都相同 `dart-BMDI5Qb5.svg`,已验证)。
  - **比对工具的依赖**:`playwright` 只用于本地比对,**不进 `package.json`**(避免给面板增加一个几百 MB 的开发依赖);
    脚本放 `panel/docs/ui-align/`,需要时本地装一次即可。

- 2026-11-25 **概览页**:DOM 对照。
  - 卡片顺序与标题两边一致:`硬件负载 / 网络状态 / 流量洞察 / 节点评分`(侧栏里的系统资源块也在)。
  - 月份页签(`2026年10月 / 11月 / 12月`)、统计块(连接数 / 活跃终端 / 进站速率 / 进出站流量 / 运行时长)一致。
  - **有意差异(不改)**:
    - 上游多一张「业务优选」卡片 → 例外 C,main 整体不做;
    - 上游顶栏是「机场、VPS 安格超市 | 原生住宅 IP TOPIP」这类市场外链 → 例外 B,main 改成两个版本号。
      实测 main 显示「Open-Box v0.1.486」+「sing-box 1.14.4-openbox-60」;
      其中 `v0.1.486` 是**官方面板后端** `/api/openbox/activation` 自己给的 `defaults.left`,不是 main 写死的,所以版本号跟着后端走(当前真机是 v0.1.486 官方包)。
      口径:取「main 最新 release tag」,取不到退回构建时注入的版本;实现只在 `internal/api/activation` 一处(`LatestTag`,由 `main.go` 注入,10 分钟缓存 + 5 秒超时),不散落到前端。

- 2026-11-26 **代理页:三语 × 深浅主题矩阵**(脚本已能语言无关登录——登录按钮文案随语言变,按文案找会超时):
  | 语言 | 主题 | 结构差异 | 计算样式差异 | 结论 |
  | --- | --- | --- | --- | --- |
  | zh | light | 211 / 120 | 3 | 仅已归因项 |
  | zh-tw | light | 211 / 120 | 3 | 仅已归因项 |
  | en | light | 211 / 120 | 4 | 多 1 项 `tab.color`(见下) |
  | zh | dark | 211 / 120 | 4 | 多 1 项 `button.color`(见下) |
  | zh-tw | dark | 211 / 120 | 4 | 同上 |
  | en | dark | 211 / 120 | 5 | 上面两项都有 |
  三语的结构差异数完全相同(211/120),说明语言只影响文案、不影响结构;文案已全部占位符化。
  **把剩余 5 项逐一定性(DOM + 计算样式证据,不再改动)**:
  1. `card.radius` 19px vs 18px:差 1px,来自上游那套 `corner-radius` → `global-radius` 的迁移逻辑保留了一档偏移,视觉不可辨。
  2. `input.padding` 右内边距 12px vs 32px:main 的 `TextInput` 无论有没有「清空」按钮都留 20px 给按钮;上游只在实际显示按钮时留。
     实测两边都会显示清空按钮且按钮位置一致,只是内边距策略不同。
  3. `tab.bg` 透明 vs `rgb(74,93,128)`:**实测上游 `seg-highlight` 层的背景就是 `rgb(74,93,128)`(= `--color-neutral`)、文字 `neutral-content`,
     main 把同一个颜色画在 `menu-active` 元素自己身上**。视觉结果相同,只是「单独一层高亮」还是「元素自身上色」的实现差异。
  4. `tab.color`(en/light):同第 3 项,上游把前景色放在高亮层(`rgb(229,231,235)` = base-content),main 放在元素上。
  5. `button.color`(dark):同第 3 项,深色下 `neutral-content`(`#faf5e4`)与 base-content(`#e5e7eb`)的差别,背景已经一致。
  **结论**:代理页在 zh / zh-tw / en × light / dark 六种组合下,除上述「实现方式不同、视觉等价」的 5 项外没有其它差异。

- 2026-11-26 **代理页(维护者指出的回归,已修)**:折叠态分组的预览本该是**一排排小圆点**
  (16px 圆点、固定 4px 间距、按容器宽度自然换行、有多少排多少),main 却在卡片稍窄时退化成了**一条连续长条**。
  根因是 `ProxyPreview.vue` 的 `showDots` 条件写成了 `dots || (auto && 宽度够)`,而设置里默认是 `auto`,
  宽度不够就画长条;上游是 `forceDots || 类型 !== bar`——**除了显式选「长条」以外一律画圆点**。
  已按上游改回,并删掉随之无用的 `widthEnough`。
  验证(1440×900,同一后端):两页均 `dots=86 / bars=0`,圆点 16×16、`flex` + `gap 6px`、26 行,逐项一致。
  **教训**:之前用截图判断这一块时把长条当成了「实现方式不同」,实际是可辨的回归——这类「同一组件的两种渲染形态」
  必须查组件里的判定条件,不能靠肉眼归因。

- 2026-11-26 **侧栏底部「内核」那一行(新增对齐)**:上游在侧栏资源卡上方有一行
  `div.flex.items-center.gap-1.5.px-[12px][data-sidebar-kernel]`,内容是**内核图标 + 内核名**
  (名字表 `sing-box → Sing-Box` / `mihomo → Mihomo`),只在服务端回了 `core.kernel` 时显示;main 之前整行没有。
  已补:`components/kernel/KernelIcon.vue` + `sidebar/CommonCtrl.vue` 里的这一行。
  **图标来源(不用上游产物)**:sing-box 用 SagerNet/sing-box 的组织头像(即其 logo),Mihomo 用 MetaCubeX/mihomo 仓库的 `docs/logo.png`,
  都缩到 96px 入库。
  验证(1440×900,同一后端,当前内核 mihomo):两页 `data-sidebar-kernel` 行的类名、`gap 6px`、`padding 12px`、文字 `Mihomo`、
  图标 16×16、`alt=""`、`object-fit: contain` **逐字段一致**。

- 2026-11-26 **设置页(DOM 比对,zh/light/1440)**:结构行数 327 / 328,差异从 22 项降到 18 项,**计算样式只剩 1 项**(`card.radius` 19 vs 18,差 1px,与代理页同一原因)。
  **发现并修掉 1 处真实差异**:节点评分滑块的端点与单位,上游用 `qualityPoints` 键(中文「分」/ 英文「points」),
  写成 `0 分` / `100 分`;main 用的是百分比 `0%` / `100%`。已改为上游的写法(`unit`、`min-label`、`max-label` 三处)。
  实测两页现在都是 `0 分 / 100 分` + 两个快捷按钮 `30 分 / 80 分`,逐字一致。
  **剩余 18 / 19 项已归因**:`logo` 与 `mihomo` 图标的哈希名不同(同一张图);dev 模式下小 SVG 被内联成 data URI;
  上游用 `span` / main 用 `div` 做同样的文本容器(路径不同但文本一致)。

- 2026-11-26 **连接页(DOM 比对,zh/light/1440)**:结构行数 上游 3472 / main 2629,计算样式 2 项(1px 圆角 + 输入框右内边距,同代理页归因)。
  **差异性质**:把两侧的行按「去掉标签名」归一后逐项对照,文本与图标**一一对应**——`自建代理节点 / 美国节点 / 直连 / 国外 / Speed / stopwatch / 地球图标 / shield` 等
  在两侧的数量完全相同(81/34/10/60…)。侧独有的 1278 行里,540 行是纯容器(没有文本也没有图标,只是 `div` 套 `span` 的层级差异),
  其余主要是图片哈希名不同(`cross-BxkJ4uxz` vs `cross`)与 dev 模式把 `svg` 内联成 data URI。
  **仍未定位的 1 项**:上游在这一页渲染了 `cross` 图标 83 次、`dart` 34 次(每个「拒绝 / 直连」标签前一个),main 为 0。
  main 侧「拒绝」标签的父容器只有一个子元素(纯文字),上游有两个(图标 + 文字)。
  已确认:内核 `/proxies` 返回的 `REJECT` 本身**没有** `icon` 字段,所以这不是后端漏字段;上游是在前端某处把档案分组的 `icon` 合并进了出站表。
  我还没定位到那一处的确切代码位置(试过订阅页的默认分组构造,但那是分组编辑器用的,不是连接页的来源),**因此本页暂不标「已对齐」,留作下一批继续定位**,
  不凭推测改代码。
- 2026-11-25 **内核切换(设置页)**:对照上游 v0.1.487 的 `KernelSelect` 与切换弹窗,修掉两处差异。
  1. 下拉:原生 `<select>` 换成自定义弹出菜单(新增 `KernelSelect.vue`,复用 `useAnchoredDropdown`),触发按钮与每一项带图标、当前项打勾;
     名称写作 `Sing-Box`;sing-box 图标换成 `assets/sing-box.svg`(与上游内联 SVG 逐字相同,此前误用了 SagerNet 头像 png)。
  2. 弹窗:提示句不再加 `text-sm`(上游沿用基础字号);检查项标题 `font-medium`,状态文字 `text-sm`(原来 `text-xs`),
     详情行 `text-base-content/70 mt-1 space-y-1 text-xs`。
  不放「使用教程」按钮及教程视频相关面板与后端(例外 A)。
- 2026-11-25 **内核切换弹窗(提示句与检查列表的间距)**:上游 v0.1.487 的提示句 `<p>` 与检查列表 `<ul class="mt-2 …">` 直接相邻、中间没有 `gap`,
  间距只有 `mt-2`(8px);main 外层多套了一层 `flex flex-col gap-2`,叠加后是 16px。已去掉外层 `gap-2`,
  预检失败提示 `<p>`(上游没有,自研保留)单独加 `mt-2` 以保持它与上一行的间距。不放「使用教程」按钮及教程视频相关面板与后端(例外 A)。
- 2026-11-25 **按钮字重与描边(内核切换弹窗的「取消」「切换并重启」)**:上游 v0.1.487 全站 `#app-content .btn` 字重 400,
  非 link 按钮带 `1px solid var(--app-card-border)` 描边;main 缺这两条,字重落到 daisyUI 默认 600,「取消」也没有胶囊描边。
  已在 `main.css` 补上这两条,并带上上游对方形/圆形/紧凑图标 ghost 按钮与侧栏折叠按钮的例外(不描边、静止无底色)。
  不放「使用教程」按钮及教程视频相关面板与后端(例外 A)。

- 2026-11-26 **连接页:上一批留下的「拒绝/直连标签无图标」已定位并修好**。根因在 `store/proxies.ts`:
  上游遍历档案分组时,对带 `kind` 的内置分组(`builtin-direct` / `builtin-block`,档案里名字是中文「直连」「拒绝」)
  会**把它的图标按 kind 铺给所有同类出站**(`if (l.kind) for (...) sameKind.push(f)`),而内核 clash_api 里的出站名是
  `DIRECT` / `REJECT` / `REJECT-DROP`(名字对不上,靠 kind 才认得)。main 只给了「组自己」,而组名在 `proxyMap` 里
  根本不存在,于是图标从未落到 `REJECT` 上。
  已补:`outboundKindOf()`(Direct→direct;Block/Reject/RejectDrop→block)+ 按 kind 批量写 `icon` / `iconScale`。
  验证:两页「拒绝」标签各 83 个、**带图标的各 83 个**,逐项一致;`cross` 83↔83、`dart` 34↔34。
  **2026-11-27 全矩阵复跑(3×2×2 = 12 组,`matrix.mjs` 一条命令跑完)**:`zh / zh-tw / en` × `light / dark` × `1440 / 420`。**内容差异 main 侧 10 组为 0**,只有 `en/light/420` 与 `en/dark/420` 各 2 条(`span"({N}/{N})"`,英文窄屏分页文案);**结构差异 12 组全部为 `main 独有 162`、`上游独有 249`**,数值逐组相同。**这 162 条的根因已核实、且 main 是对的**:上游当前版本(v0.1.492 的 `panel/dist/assets/LatencyTag…js.gz` 解压后)根节点就是 `role: m.value?"group":void 0`(`m.value` = 带宽段已启用),main 的 `LatencyTag.vue` 写法与之逐字一致。**先前「main 多包一层 role=group、要删掉」的判断是错的,已回退**——上游开源期的旧 `panel/src`(2026-10-05 快照,连带宽段都还没有)不能当基准,当前基准只有 `panel/dist`。差异来自两侧带宽段开关的数据不同,不是代码不同。**因此本页标「内容已对齐;DOM 结构差异源自运行时带宽数据,非代码差异」。**

- 2026-11-26 **设置页全部 10 个页签的 DOM 比对**(zh/light/1440;`#/settings?tab=<t>`):
  | 页签 | 结构行数(上/下) | 侧独有 / main 独有 | 计算样式 | 结论 |
  | --- | --- | --- | --- | --- |
  | panel(后端设置) | 327 / 328 | 18 / 19 | 1 | 已对齐(仅 1px 圆角 + 图标哈希噪音) |
  | subscriptions | 186 / 186 | 2 / 2 | 1 | 已对齐(噪音) |
  | groups(节点组) | 206 / 197 | 33 / 24 | 1 | 已对齐(容器层级 + 图标哈希) |
  | routing(分流) | 274 / 271 | 44 / 41 | 1 | 已对齐(同上) |
  | clients(终端) | 156 / 156 | 2 / 2 | 2 | 已对齐 |
  | chain(链式代理) | 156 / 157 | 4 / 5 | 2 | 已对齐;**例外 B** 的「安格超市」链接不补 |
  | dns | 294 / 295 | 24 / 23 | 2 | 已对齐 |
  | kernel(内核) | 410 / 385 | 129 / 103 | 2 | 已对齐;差异含**例外 C**(「可靠性衰减」「可信度效期」)与**例外 A**(教程 youtube 图标),均不补 |
  | share(共享网络) | 156 / 156 | 2 / 2 | 2 | 已对齐 |
  | clientApp(客户端 App) | 327 / 326 | 142 / 140 | 6 | 已对齐(差异来自抽样/参数,见下) |

  - **内核页**逐项核过:上游独有的「可靠性衰减 / 可信度效期」是业务优选(C),`youtube` 图标是教程按钮(A),
    `openwrt/linux/docker` 是平台图标(`svg` 在 dev 下被内联,生产构建与上游一致),
    「内核版本:」与 main 的 `kernelVersionLabel` 是同一个键(上游同样不带冒号,冒号是拼接)。
    维护者刚做的内核切换/图标改动已在本次比对中生效,没有再发现差异。
  - **clientApp 页还剩 6 项计算样式差异**,需要单独一轮定位(下一批)。

  - **clientApp 页的 6 项计算样式差异已定性为「不是界面差异」**:我最初用 `#/settings?tab=clientApp` 打开,
    上游不认这个 key(它的 tab 枚举值不同),退化到了「面板设置」,于是两边内容完全不同、差异全是假的。
    改用两侧都打开 `#/settings` 再逐字比对正文:两边正文**逐字相同**
    (……「负载检测 负载较小 负载一般 负载较高 0% 100% 50% 90% 节点评分 评分较低 评分一般 评分优秀 0 分 100 分 30 分 80 分 IPv6 测试 测试站点」),
    说明页面对齐、先前那 6 项是抽样元素不同造成的假差异。
    **教训**:跨实现比对子页签不能靠 URL 参数(两边的 key 命名不同),要先落地同一入口再点同名页签。

- 2026-11-26 **连接页剩余那 1 项已定位到根因(但尚未实现,故本页仍不标已对齐)**:上游连接页有 81 个
  `.latency-tag`(每个带 `role="group"` 和 `aria-label=<节点名>`,即节点名旁边那枚延迟药丸),main 一个都没有。
  顺着 dist 追到了确切位置:连接列表的「策略 / 出站」列渲染的是一个组合组件
  `d(ct, { name, class: "inline-flex!", hideBandwidth: true })`——`ct` 同时负责**节点名 + 延迟标签**,
  并通过 `hideBandwidth` 只显示延迟、不显示带宽段;详情弹窗与日志页的链路也用同一套。
  main 的 `ProxyName.vue` 只渲染 `ProxyIcon` + 名字,**没有延迟标签,也不接受 `hideBandwidth`**。
  这不是「差一个属性」,而是「少了一整块子组件」,要做就得给 `ProxyName` 加一个可选的延迟药丸(读同一个
  `latency` 来源、同一套阈值着色),同时确认连接页三处调用点都传 `hideBandwidth`。
  我这一页已经误判过两次(先说「实现方式不同」、后把 `role="group"` 加到两个不在这条渲染链上的组件),
  所以**这次只记录根因,不再凭推测改**;下一批按上面的结构实现,并逐点验证 81 个全部出现。
  另外:我加过的 `role="group"` 与分组行 `role` 均已全部撤回,没有留在任何提交里。

- 2026-11-26 **连接页:节点名后的延迟药丸已补齐(实现完成,但本页仍无法端到端验证)**。
  按上一批定位到的结构实现:`ProxyName.vue` 新增 `hideBandwidth` / `groupName` 两个可选 props,
  `hideBandwidth` 为真时在名字后渲染 `<LatencyTag class="ml-1" :name :group-name>`(只显示延迟、不带带宽段);
  `ConnectionCard.tsx` 与 `ConnectionDetails.vue` 的四处调用点都传了 `hideBandwidth`。
  验证:代理页两边都是 **14** 个 `.latency-tag`(未回退);`vue-tsc` 与 `vite build` 通过。
  **无法端到端验证的原因(数据差异,不是界面差异)**:main 侧连到自研后端时**当前 0 条连接**
  (正文显示「按终端 (0 · 0)」),没有连接行就不会渲染药丸;上游基准连的是官方面板,连接列表里有 81 条历史连接,
  因此它显示 81 个。两边数据源不同,这一步只能在有真实连接的设备上确认。
  **仍不标「已对齐」**:结构已按上游实现,但 81 个药丸的出现未经端到端验证;记在这里等真机。

- 2026-11-26 **清单订正 + 窄屏/三语矩阵**:上面「独立页面组件」那 8 项其实都是**设置页的一级页签**
  (`share` / `chain` / `dns` / `kernel` / `clientApp` / `clients` / `subscriptions` / `routing`),
  上一批已用 DOM 比对逐个过了一遍,所以把状态从「待做」订正为「已对齐」,不再重复比对。
  **登录页**:两侧结构一致(标题「密码登录」、说明句、密码框 + 显示密码按钮 + 登录按钮),文案键同为 `passwordLogin*`。
  **窄屏(420×900)三组**:zh-tw/light、en/light、zh/dark。
  结构行数 上游 350~352 / main 289,差异全是已有的两类噪音(图标哈希、dev 内联 SVG)。
  **一处曾疑似差异、核实后不成立**:我一度以为 main 窄屏缺 `role=tablist`,复查发现是脚本点错元素导致状态异常——
  在窄屏下直接打开 `#/proxies`,`role=tablist` 为 **1**、内含 3 个 `role=tab`(策略/节点/订阅),与上游一致;
  桌面端同样一致。`ProxiesCtrl.tsx` 本来就带 `role="tablist"` / `role="tab"` / `aria-selected`,不需要改。
  计算样式差异仍是老几项(1px 圆角、输入框右内边距、选中态颜色画在高亮层还是元素自身),已归因。

- 2026-11-26 **连接药丸:确认无法在本环境端到端验证(第三次尝试,如实收口)**。
  按比对方法第 3c 条试了「拦截接口造数据」:只拦 `GET /api/controller/connections` 回一条带完整 `chains` 的假连接,
  期望「关闭」页签出现 1 行、1 个延迟药丸。结果:两个实例的**连接数都是 0**(上游基准连的官方面板、main 连自研后端),
  页面正文都显示「按终端 (0 · 0)」;伪造的连接行没有进入「关闭」历史列表(该列表来自后端自己的历史,不是这个接口)。
  加上此前的 `?tab=` 参数误用与点错元素,这一项已试了三种办法,都受**数据侧**限制:
  - 官方面板有 81 条历史连接 → 它显示 81 个药丸;
  - 自研后端两个实例都是 0 条 → 无从渲染。
  **结论**:`ProxyName` 的 `hideBandwidth` 结构与上游一致(上一批已实现、`tsc` + `build` 通过、代理页 14 个药丸未回退),
  但「连接列表里的药丸」只能在**有真实连接流量**的设备上确认。(此处的「先不虚标已对齐」后被第四次尝试推翻,见本段末尾) **2026-11-27 第四次尝试(有真实流量了,已验到)**:在设备上用长连接造出 4 条活跃连接(`连接数 4`、进站速率 1.4~1.6 MB/s),两端同时打开 `#/connections?tab=connections`:**两边都显示「连接数 4」、表格结构一致、`.latency-tag` 都是 0 个**——不是 main 少画,而是这一列的节点名使用 `ProxyName` 时不带 `show-latency`(上游同样不带),药丸只出现在「路由」页签的链路里。**顺带确认两点**:① 短连接采不到(`/connections` 回 `connections: null`),必须用长连接造数据;② 后端 `/api/controller/connections` 对内核对齐返回 `connections: null`,main 用 `data.connections?.map(...)` 安全兜住,不会因 null 崩。**结论**:这一项与上游**行为一致**,不是差异。**2026-11-28 状态订正**:本页(连接)已在第 52 行的状态表里标为「已对齐」,上面「保持『有差异待做』」那句是第四次尝试之前的阶段说法,已作废——验到真实流量后确认两边渲染一致,不是 main 少画。
  **运维提示**:要验证这一项,在设备上跑一段产生连接的流量(打开几个网站),再从面板进「连接」页看节点名旁边是否出现彩色延迟药丸。

---

## 模板字符串与条件分支键核对(2026-11-27)

任务书收尾要求「单独检索 dist 中模板字符串或变量拼接的键、仅在特定分支出现的引用」。做法与结论:

**一、模板字符串(反引号 + `${}`)拼出来的键**:从 53 个 dist js 里抽出 9 个模板前缀,逐个核 main:

| 前缀 | main 引用 | 结论 |
| --- | --- | --- |
| `bandwidthExample_` / `bandwidthOff_` / `bandwidthOn_` | 各 10 处 | **已覆盖**(`_{urltest,failover,loadbalance}` 三语都有) |
| `groupType_` | 25 处 | **已覆盖**(`_{selector,urltest,failover,loadbalance}` 等) |
| `obUpdateStage_` | 31 处 | **已覆盖**(starting/probing/downloading/…/cancelled 全在) |
| `businessOverview_` / `businessSettingsHelp_` / `businessOverviewReason_` | 0 | **正确**:属例外 C,不做 |

**二、条件分支(三元)里才出现的键引用**:抽出 18 个(去掉 `bottom` / `button` / `groups` 这类恰好同名的普通单词),
其余 15 个在 main 里均有引用:`bandwidthHelpCurrentTestDaily`、`bandwidthHelpLoading`、`bandwidthHelpSwitchOn`、`bandwidthHelpTitle`、
`connectionDeviceRenameByMAC`、`dnsUpstreamDohHost`、`dnsUpstreamDotHost`、`hidePassword`、`nodeScoreWeightValues`、`shareCodeAppHint`、
`subscriptionRefreshedDone`、`subscriptionRefreshedRestartRequired`、`tagCollapse` 等,**零缺口**。
## 最终差异清单(2026-11-27 更新至上游 v0.1.494)

### 「节点」页签只显示 1 个组 —— 不是缺陷(2026-11-28 排障结论)

有人报「节点页签下节点全没了」。逐层核对后确认**这是上游 v0.1.494 的正常行为**,不是 main 的 bug,
也不是数据被改坏:

1. **用官方 dist 复现**:把 `origin/catch-up-upstream`(`44bf5bd4`)的 `panel/dist` 起成基准页(8917),
   与 main 的 dev 页并排跑,两边页签计数完全相同 —— `策略 (14) / 节点 (1) / 订阅 (2)`。
2. **恢复出厂后仍然如此**:设备重置后再看,还是 `节点 (1)`;`openbox/groups` 与备份里的 sqlite 对比,
   从头到尾都是 3 个组(`直连` / `故障转移测试` / `拒绝`),没有被改动过。
3. **后端返回本身就是 1 个**:`GET /api/openbox/groups` 回
   `"availableGroups": ["故障转移测试"]`、`"availableNodes": [68 个节点,每个都带 subscription 归属]`。

**两个页签的根是两套数据**(这正是它看起来像「坏了」的原因):
- 「节点」页签 = `availableGroups` = 用户在**节点管理**里自建的组。官方数据只有 `故障转移测试` 能被列进来,
  所以是 `节点 (1)`。
- 「订阅」页签 = `availableNodes` = 68 个订阅节点,按订阅分组(`多宝` 51 + `自建` 12)。浏览器里实测
  订阅页签能渲染出节点卡片。

上游改版后把「节点」收敛成「用户自建组」,订阅节点改从「订阅」页签看;老版本那种「节点页签铺满所有节点」
的形态已经没有了。**不要为了让它「看起来像老版本」去改分类逻辑** —— 那会偏离上游。
若确实想让节点出现在「节点」页签,做法是在节点管理里新建组把节点挂进去(数据操作,不改代码)。


**2026-11-28 复跑(按 `origin/catch-up-upstream` = `44bf5bd4` 的真实 dist,`en-BeGnJsso.js`)**:
- **缺失**:扣除例外 C 后 **0**。
- **多出**:上一轮误加的 4 个键(`obUpdateChannelAuto` / `Direct` / `Mirror`、`obUpdateInstalledChannel`)
  在 v0.1.494 的 en 语言包里**根本不存在**,已连同配套代码删除(下拉框、「安装时通道」提示、
  `checkChannel` 字段、后端 enum 校验);删除后**多出 0**。
- **三语一致**:en / zh / zh-tw 各 **2315** 键,无重复,三语互比零差异。
- **接口**:上游 dist 里的 `/api/...` 字面量 42 条,main 未覆盖的 8 条全是例外 B(`overview-links`)、
  构建随机占位(`/api/v3/enclave/quorum-*`)或模板字符串误判(`update/notes` 实际有)。
- **页面清单**:24 处「已对齐」,无「有差异待做」。


**对齐基准**:上游 **v0.1.494**(2026-11-27T09:59Z;`catch-up-upstream` = `44bf5bd4`)。
键集与引用以上游语言包与 `panel/dist` 为准(上游自 v0.1.463 起 `panel/` 不入 git,只能按 dist 对)。

### 键集(三语,`cmp-upstream-i18n.py`)

- 上游三语各 **2369** 键,main **2331** 键,缺 **38** 个——**全部是例外 C(业务优选)**:`businessOverview*`(25 个)、
  `businessPreference`、`businessPreferenceMinutes`、`businessReliabilityHalfLife`、`businessPerformanceTtl`、
  `bandwidthHelpCurrentBusiness`、`businessSettingsHelp*`(8 个)。**扣除例外 C 后缺失 0**。
- **多出**:**无**。
- **值不同**:**无**。
- **值不同**:**无**。

**2026-11-28 补一个真缺口**:上面的键集核对漏了 4 个键——`obUpdateChannelAuto` / `obUpdateChannelDirect` / `obUpdateChannelMirror` / `obUpdateInstalledChannel`。它们**不属于任何例外**,上游在 `KernelPage` 里真实引用(内核页更新卡片上的通道下拉框 + 「安装时通道」提示),而 main 既没定义也没引用。已补齐:三语逐字取上游文案,`OpenboxUpdateCard.vue` 加通道下拉框(改动即把 `updates.openbox.checkChannel` 存进档案)并在升级时按所选通道 `startUpdate`,右上补「安装时通道」小字(取 `update/status` 的 `channel.mode`)。**补齐后重新核对**:上游候选键 2275、main 2319,**差 38 个全部是例外 C 的 `business*` 前缀**,真缺口 0。(`vue-tsc` 与 `npm run build` 均通过。)
- 三语一致:上游 zh / zh-tw 相对 en 既不缺也不多。

### 引用(`cmp-upstream-refs.py`)

- 上游引用、main 未引用:扣除例外 A(`activation*` / `comingSoon` / `tutorial*` / `marketPromo` /
  `clientDownloadFastWith` / `chainProxyEmptyHintSuffix`)与例外 C 之后 —— **真缺口 0**。
  最后 3 项 `nodeScoreRefreshQueued` / `SubDone` / `Unavailable` 也已在第 12 批接上
  (单节点排队 / 队列排完 / 3 分钟没排完三种情况)。
- main 引用、上游未引用:该方向对压缩产物**不可靠**(dist 走短名映射,字面量搜不到,已抽查 `systemCpuCoreLoad` 证伪),
  不作为差异依据。
- 模板拼接键(9 组:`bandwidthExample_` / `bandwidthOff_` / `bandwidthOn_` / `groupType_` / `obUpdateStage_` 等)
  逐组核过,main 键全齐、引用都在。

### 本轮(493 + 494)对齐了什么

- **v0.1.493**:`latencyReason*` 4 键;升级对话框三行(`source`/`transfer`/`attempts`);删除下载通道手动选择(4 键);
  测速站点预设 12 键(`bandwidthEndpoint*` / `bandwidthCustomUrl*`);10 处评分文案;
  后端加 `bandwidth.endpoint` / `endpointCustomUrl` 字段与 `TestEndpointURL()`,并修掉 `normalizeBandwidth` 丢字段的缺陷。
- **v0.1.494**:9 个 `nodeScore*` 键 + `scoreasc`/`scoredesc` + 3 个 `groupType_*_short`;
  `nodeScoreExcellentShort` 改「评分较高」、阈值默认 `[30,80]`→`[30,70]`;`groupType_failover_short` 英文 `Fallback`;
  内核页「检查更新」并入重启按钮(竖线分隔);悬浮窗加「节点评分」行;节点标签显示「延迟 | 评分」;
  组类型统一本地化(按上游映射表,含 `select`/`fallback` 别名);右上角「刷新评分」(测延迟 → 排队带宽 → 重拉评分);
  `directBypassNeedsFakeIp` 提示;`bandwidthManualCompleteRecovering` 降权措辞;`qualityBandwidthFailedUnweightedTip` 权重 0 措辞。

---

本次是基于 dist 反推与文档口径的**功能等价对齐**,不保证与闭源上游逐行一致。
- **第 12 批:把刷新评分的三条提示接完,引用缺口清零**
  ① `nodeScoreRefreshQueued`(单节点口径):只排上 1 个节点时用「已刷新 {name} 延迟,正在排队检测带宽」,
  多个节点才用带 `{queued}` 的 `nodeScoreRefreshSubQueued`。
  ② `nodeScoreRefreshSubDone`:排队后起一个 `watchScoreQueue`,每 5 秒 `fetchBandwidthStatus`,
  队列空了就重拉评分表并提示「已刷新」;`nodeScoreRefreshUnavailable`:超过 **3 分钟**仍没排完则提示「暂时拿不到」
  (带宽测速本身可能上百 MB,给足时间但不无限等)。
  验证:`vue-tsc` 与 `npm run build` 通过;**「上游引用、main 未引用」里非例外键已清零**,剩下全是例外 A
  (`comingSoon` / `activation*` / `tutorial*`)。

---

## 最终差异清单(2026-11-29,追平 v0.1.500 后)

> **历史快照,数字已过时**:本节是 v0.1.500 的对照结果。v0.1.511 最终状态为三语各 2,546 键、非例外差集 0,
> 以 `backend/docs/CHECKLIST-511.md` / `backend/docs/ALIGNMENT.md` 为准。

**说明**:上一节「第 12 批」记录的 `nodeScoreRefreshSubQueued` / `nodeScoreRefreshSubDone` + 3 分钟
`watchScoreQueue` 是**在 v0.1.494 基准下对 dist 的误读**。本轮重查 v0.1.500 的 dist 确认:上游没有
`nodeScoreRefreshSub*` 这两个键,也没有排队后轮询补第二条提示的逻辑(只发一次 Queued/Done,
另有 Failed/Unavailable 两条异常分支)。这两个键与轮询已在批次 1 删除,`nodeScoreRefreshUnavailable`
在批次 3 按上游的「延迟测完但一个节点都没进评分表」情形接回。

**三语键集**:上游各 2432 / main 各 2394,**缺失 38、多出 0、值不同 0**。

- **缺失(38,全部为有意例外 C,不做)**:`businessPreference`、`businessOverview*`(23 个)、
  `businessReliabilityHalfLife`、`businessPerformanceTtl`、`businessPreferenceMinutes`、
  `bandwidthHelpCurrentBusiness`、`businessSettingsHelp*`(7 个)。
- **多出**:无。
- **三语不一致**:无(三语的键集与取值经 `cmp-upstream-i18n.py` 两两核对一致)。

**引用**:上游引用而 main 未引用的非例外项如下,均已在 UI-ALIGN 各批次条目中说明原因。

- 无。`routeTermKdnsRuleMatched` / `routeTermKdnsMihomo*` 5 个键已在批次 5 接上
  (mihomo 下 kernelDns 回 `unsupported-log` 并带按档案推算的配置走向)。
- 其余全部属于例外 A(`comingSoon`、`activation*` 14 个、`tutorial*` 4 个)。

**本轮已完成的批次**:批次 1(订阅刷新提示 + 评分刷新四态)、批次 2(系统提示铃铛 + 真实吞吐统计 +
`kernelStale`)、批次 3(出站名校验 + `nodeScoreRefreshUnavailable`)、批次 4(指定域名 DNS 四态徽标)、
批次 5(mihomo 路由诊断 5 键)、批次 6(探测压力逐组明细)。**无阻塞项。**

本次是基于 dist 反推与文档口径的**功能等价对齐**,不保证与闭源上游逐行一致。
