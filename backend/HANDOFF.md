自研后端交接笔记(第 3 版,只管 backend 的**规则与口径**;core 另见 core/HANDOFF.md)

写给下一位接手后端的 AI。读完这份,再按顺序读 backend/README.md、backend/docs/DESIGN.md、backend/STATUS.md,
改接口时读 backend/docs/ENDPOINTS.md。
**进度只在 backend/STATUS.md**,本文不记进度;**具体上游版本号只在 STATUS 的交接快照里写**,本文不写。
开工前先读 STATUS.md 文首的「交接快照」与「CI 门禁」。


# 零、先读这一节

- backend 是什么:自己写的 Go 后端(目录 backend/),取代上游闭源的 panel/server。前端(panel/)通过 HTTP 调用它,
  接口清单是 backend/docs/ENDPOINTS.md。
  目录名故意不用 panel/server:同步脚本会把 panel/server 从 main 剔除,而 backend/ 在 KEEP 里。
- 它与 core 的关系:core(openbox-core)是另一个独立项目,无状态的 stdin/stdout JSON 程序,后端用子进程方式调用它生成配置。
  后端只当使用者,不改 core/;需要 core 新增或改动方法时,在 STATUS.md 记一条「需要 core 配合」,由 core 那边按 core/HANDOFF.md 另做。
- 不带激活机制:前端残留的 `/api/openbox/activation*` 只返回固定的「无需激活」状态。
- 工作单元:STATUS.md 里的一个条目 = 一个提交 = 实现 + 测试 + 打勾 + 日志。
- 推送方式:AI 跑在维护者本机时,直接在 main 提交并推送(remote 是 SSH 别名,见 README),**不 force push**。
  只有拿不到推送权限的沙箱才出 `.patch`(第七节)。每批推送前后的检查见 STATUS 文首「CI 门禁」。
- 真机:设备与面板密码都已提供。标「需真机」的条目视为已授权执行,**红线除外**。
  **真机一律用隔离安装根 + 独立端口 + 独立服务名**(`/tmp/<名字>/root`),**不碰 `/opt/open-box`**;
  线上版本保持现状,升级只在隔离环境里验能力。

接手后先做:

1. 克隆 https://github.com/timeflysoon/Open-Box (公开),`git checkout main`。
2. 对账:git fetch 后把 `git log --oneline origin/main -- backend` 和 STATUS.md 对照着看。提交里已经做了、STATUS.md 没打勾的,
   先单独补打勾和日志,不要重复实现、重复推送;STATUS.md 打了勾、找不到对应提交的,当作未完成。对完账再取第一个没打勾的条目。
3. 确认 `go version` 不低于 `backend/go.mod` 里写的那一版;优先用标准库。需要 sing-box 的测试在没有可执行文件时 `t.Skip`。
4. 做完一个条目:`gofmt -l .` 无输出、`go vet ./...` 与 `go test ./...` 全绿,STATUS.md 打勾并加日志
   —— **和代码放在同一个提交里,不要拆开,也不要留到最后补**(额度可能随时用完,拆开就会出现代码已交付、清单没更新的漂移);
   提交说明 `backend: <阶段> <做了什么>`。


# 一、已定决策(详细见 docs/DESIGN.md 第二节)

Go 静态编译;模块名 `github.com/timeflysoon/Open-Box/backend`;接口契约就是 ENDPOINTS.md 加前端 TypeScript 类型;
第一阶段用子进程方式调 core;不校验 hello 的 buildID;数据先用 JSON 文件加原子写;认证用密码哈希加会话 Cookie 加登录限速;
前端静态文件由后端提供;订阅「登录」来源暂返回 501;教程视频返回空列表;默认监听 `0.0.0.0:3036`;
只依赖标准库和少量成熟库,引入依赖要在提交说明里写理由。

**「变更安全」是最重要的一条**:任何改 DNS、防火墙、路由、sing-box 启停的操作都要先校验再应用、可回滚,
无法确认系统状态时返回错误而不是猜(DESIGN 第四节)。

Go 版本:backend 与 core 各自以自己 `go.mod` 写的为准,不强行统一;升级时一并改 CI 里固定的版本。


# 二、仓库与同步(只列与 backend 有关的)

- 自研只在 main;catch-up-upstream 纯拉取上游,是上游的备份。
- main 的内容每次由 `sync-main.sh`(在维护者本机)重新生成:除 `panel/` 和 KEEP 目录外都被上游版本覆盖。
  `backend/` 在 KEEP 里,不会被覆盖。KEEP 的内容:`core`、`backend`、`.github/workflows`、`scripts`,共这四项,只能写目录。
  KEEP 只保留 main 里**已有**的目录:目录一旦从 main 消失,以后同步不会再补回来。
  所以 `.github/workflows/backend.yml` 与 `release-backend.yml` **不要删、不要改、不要挪位置**;
  开工先确认它们还在,不在的恢复步骤见 STATUS 文首「CI 门禁」第 1 条。
- `openwrt/`、`debian/`、`docker/`、`docs/`、`templates/` 不在 KEEP 里,每次同步都被上游覆盖;
  自写的服务脚本、安装脚本不能放在那里(M6 的放法见 `backend/docs/M6.md`)。
- 自己的东西放进这些目录,放在别处会在下次同步时丢失。根目录的 `.gitignore`、`README.md` 等会被上游覆盖,
  忽略规则写在 `backend/.gitignore` 里。
- 后端有独立的 Actions 工作流 `backend.yml`(gofmt、vet、test -race、编译 amd64 / arm64;
  只在 `backend/**` 或它自己变动时跑,**不覆盖 `core/`**)和只能手动触发的 `release-backend.yml`;
  不动 `release.yml`(它是上游版本,会被同步覆盖)。
- `backend.yml` 的 concurrency 已设好:main 上的推送按顺序自动排队,不会互相取消。**不要改它。**
- 过渡期的发布版本号规则 `v0.1.<上游号>-main.<n>`;main 上不要随便跑完整的 Release(会建标签并发布)。


# 三、对齐口径

**基线固定**:`v0.1.494` 是固定基准(记在 STATUS 交接快照里),全量对齐以它为准、已完成的不再回头重做。
上游出新版时**只做增量** —— 只看新版相对基线的差异(新增键 / 接口 / 行为),按需跟进,不重新全量比对。

对账方法:面板文案键集对上游打包产物(`catch-up-upstream` 的 `panel/dist`),面板与上游打包产物调用的接口对后端路由;
结果写进 STATUS「前后端对账缺口」。上游自 v0.1.463 起后端是闭源二进制,只能对着前端行为和公开材料对齐。

- 前端是规格:`panel/src` 要什么接口、什么字段,后端就实现什么;前端改了,ENDPOINTS.md 与后端**同一提交**里跟着改。
- 公开材料都可参考:`catch-up-upstream` 同步树与随包默认、Release 包、`panel/server` 可读部分、Release 说明、
  sing-box 文档与二进制、协议规范。观察结论记在提交说明或 STATUS 即可。
- 本仓库 `core/` 只当使用者调用,改 core 走 `core/HANDOFF.md`。
- 实现与测试自己维护;上游安装包不必放进 `backend/`。

**遇到拿不准的地方不要停**:按「对齐最新上游」(例外 A~F 除外)定结论;反推不出就换方法继续反推
(看 dist 的键与结构、跑上游基准面板观察实际行为、真机核对),直到对齐为止。**只有触碰红线才停。**


# 四、产品边界(与对齐无关;**各区只有这一处**)

- 不加激活机制;授权三个方法固定返回「未限制」。
- 有意不与上游一致、同步时不要改回、也不要补回的;除 A~F 外,main 里没有别的自有键,也没有别的有意缺失的键:
  A. 键保留,main 有意不引用:
    - 激活码类、comingSoon 的键;
    - 教程类的键:后端设置页顶部的「使用教程」按钮(YouTube 图标,tutorialButton / tutorialHint / tutorialChecking / tutorialCheckFailed)。
      main 不放这个按钮,也不做教程视频列表相关的面板与后端;
    - marketPromo、aiRelayLabel、aiRelaySubscription、aiRelayOnDemand(上游已不引用,main 也不引用)。
  B. 键保留,但 main 的显示或代码有意不同:
    - 链式代理空状态:不显示「安格超市」链接。文案「还没有链式代理。」(键 `chainProxyEmptyHint`);
      ChainProxyManager.vue 若出现 chainProxyEmptyHintSuffix 或该链接,删除;
    - 订阅空状态:同样不显示「安格超市」链接。订阅管理页与代理页「订阅」标签的空状态,
      文案统一「还没有订阅。」/「還沒有訂閱。」/「No subscriptions yet.」(键 `subscriptionEmptyHint`);
      `subscriptionEmptyHintSuffix`(「买一个？」)不再引用。`MarketLink.vue` 与 `constant/market.ts` 已删除,
      `marketName` 键保留但不引用——同步上游时若这几个文件/引用又回来,删掉,不要留;也要注意不要顺手把市场外链加回去;
    - 客户端下载卡:见下面 D,整张卡整体移除(不止 DownMan 那一行);
    - 概览页顶部文案:上游的两条市场外链(「机场、VPS 安格超市 | 原生住宅 IP TOPIP」「AI 中转站 · 订阅服务 SUPERDOOR | 按需付费 OPENDOOR」)不显示,换成本机版本:
      左侧「Open-Box <本机安装版本>」,发布包里与后端设置内核卡片标题的版本号一致(不查线上发布,不带 Latest 字样);
      右侧是当前运行内核的版本,与后端设置内核卡片完全一致(`sing-box-<版本>` / `mihomo-<版本>`,两处共用 `panel/src/helper/kernelVersionText.ts`),切换内核后跟着变。
  C. 整体不做:键、面板、后端、core 全部没有(覆盖核心原则第 1 条):
    - 「业务优选」相关的一切都不要:设置页「业务优选」卡、概览页「业务优选」统计卡、内核按连接证据选路,
      以及对应的接口、档案字段和三语键;
    - 键按前缀识别,上游以后新增同类的键也不补:businessOverview*、businessPreference*、businessSettingsHelp*、
      businessReliabilityHalfLife、businessPerformanceTtl、bandwidthHelpCurrentBusiness;
    - 注意:ipTypeBusiness(商业宽带)与业务优选无关,照常按上游保留;
    - 核对键集和引用时,把以上键从「缺失」中剔除。

  D. 整体移除「客户端下载卡」及其全部关联实现:
    - 卡片本体、组件(ClientDownloadsCard.vue 一类)、i18n 键(clientDownload* 全部)、
      后端接口与 core 实现一律不保留,main 里不得有任何残留;
    - 上游 v0.1.500 dist 里仍有这块(「客户端下载」「从 GitHub 下载 {name}」「下载 {name} 客户端」),
      同步时不要补回,也不要只删 DownMan 那一行而留下整张卡;
    - 核对时:`grep -rn "clientDownload\|DOWNMAN" panel/src backend core` 必须为空。

  E. main 自有功能(上游没有;同步上游时不要当成「多出来的偏差」删掉、覆盖或破坏):
    - **「不进 FakeIP 的域名」(档案 `dns.fakeIpFilter`)**:DNS 页第 2 张卡,条目原样写进 mihomo 的 `fake-ip-filter`(rule 模式写法),
      不做自动转换。校验在 `backend/internal/fakeipfilter`,渲染在 `backend/internal/mihomo/dnsconfig.go`;
      引用未注册的规则集时渲染跳过并进 `Warnings`,不让内核起不来。
    - **节点端口(档案 `nodePorts`)**:一个节点一个本地监听端口,流量直连该节点、绕过所有分流;
      与「共享网络」(`profile.servers`)不是一回事。起始端口 8001 递增、上限 500、可选起点 8001~8500;
      监听非本机时认证必填。校验在 `backend/internal/nodeport`,mihomo 侧并入现有 `listeners`,
      sing-box 侧渲染成「入站 + inbound 路由规则」且必须排在全局 `action:sniff` 之后。
    - 六条与上游不一致的语义(维护者已确认,不要「修正」):左右栏一一对应、左栏随订阅实时同步、
      右栏保存后固定不变、失效节点只是不通、端口持久不按序号重算、监听 0.0.0.0 必须设认证。

  F. 虚拟终端卸载清理:uninstall.sh 多一步 `openbox-panel cleanup`(与上游「只差这一处」):
    - 位置:停面板之后、停内核之前(cleanup 自己会撤 DNS、停内核、拆 netns/veth);限时 90 秒,失败不挡卸载。调用行上方注释写明这是有意例外及原因;
    - 保留:后端 cleanup 子命令、internal/cleanup 包、vterm 落盘记账(terminal-net / Recover / Guard),不得当死代码删;
    - 原因:账存在 SQLite,卸载 --purge 删库后 Guard 无从清,残留 netns/veth 再没人知道;
    - 口径:uninstall.sh 与上游「只差这一处」,不算多余;其余仍须一致。同步上游时取上游版本,再把这一处加回去;
    - 不属于本例外、仍与上游对齐的:内核不自启、不恢复 --file / --version / --force 离线安装;
    - 核对脚本差异与 A–E 扫描时,uninstall.sh 里 `openbox-panel cleanup` 的命中视为预期;
    - **【待落地,2026-12-09】** 现状与本条不符:提交 32f445c 已删除 cleanup 子命令与 internal/cleanup 包,uninstall.sh 目前与上游逐字节一致(md5 aaea7ecb…,21895 字节),F 还没做。要做:① 从 `git show 32f445c^` 取回 internal/cleanup 与 main.go 的 cleanup 子命令(dnsReverter / runCleanup);② 提交 07c3cbf 已把 vterm 的命名空间 / veth 命名与固定 MAC 改成对齐上游,恢复后必须核对 cleanup 拆的名字是新名字,否则拆不到;③ uninstall.sh 在「$PANEL_SVC disable」之后、「$CORE_SVC stop」之前插入一行(限时 90 秒、`|| true`);④ 落地后删掉本条「待落地」。


# 五、红线(任何情况下都不做)

- 不用上游压缩后的 `index.mjs`、官方 `openbox-core` 二进制来对齐实现。
- 不碰授权绕过。
- 不 force push;不删分支或 tag;不改动 `catch-up-upstream` 上的上游备份 release。
- 详见 `core/HANDOFF.md` 第五、六节。


# 六、来源与说明

1. 上游随包有专有许可;本仓库 backend 是独立自研实现,不附带上游闭源服务端。
2. 对齐行为时参考公开同步树、随包默认、Release 包等均可;写入 backend 的是自写代码与自维护数据
   (例如 defaults 内容可与上游随包一致,由本仓库持有更新)。上游安装包不必进仓库。
3. engine-snapshot 等历史材料可作行为/格式参考。
4. 激活接口固定「无需激活」,不实现授权体系;前端残留入口按产品边界(第四节)处理。


# 七、与维护者协作的约定

1. 用中文,简洁,先说结论。不要重复提醒他已经知道的事。
2. 交付方式见 README:本机直推 main(SSH 别名 remote,不 force push);
   只有没有推送权限的沙箱才出 `.patch`(`git format-patch -1`,另一份干净克隆上 `git apply --check`,
   `go vet ./...` 与 `go test ./...` 全绿才交;出补丁前先 `git fetch`,main 前进了就在最新 main 上重做)。
3. 沙箱模式下要读他本机的文件:给 PowerShell 脚本把内容写进剪贴板,他直接粘贴回来;不要在磁盘上生成文件,
   输出尽量短。他的 PowerShell 不支持 `&&`,也没有 grep、awk,需要这类命令放 Git Bash。
4. 前端联调:在 `panel/` 下 `ZASHBOARD_DEV_PROXY_TARGET=http://<路由器IP>:3036 npm run dev`,把前端的 `/api` 代理到真实后端。
5. 沙箱的坑:sh 不支持花括号展开,用 bash;`cut -c` 会切断多字节中文,输出含二进制或超长单行时终端会报编码错误,
   用 Python 读再打印;换会话后沙箱里的克隆、Go 环境都会丢,要重新准备;沙箱里 `git pull` 遇分叉会拒绝,
   用 `git fetch` 加 `git reset --hard origin/main`(只影响沙箱本地);克隆后默认分支是 catch-up-upstream,要 `git checkout main`。
6. 交付文档给他时用纯文本:不要表格,UTF-8 带 BOM、Windows 换行。


# 八、验证方法

- 表驱动单元测试;处理函数用 httptest;会改系统的代码放 `internal/system`,通过接口抽象,单元测试用假实现。
- 需要 sing-box 的测试在没有可执行文件时 `t.Skip`;云端工作流里装好固定版本后跑。
- 真机验证一律用隔离安装根,不碰线上;结果与备份位置记在 STATUS.md。
- 所有改动 `gofmt -l .` 无输出、`go vet ./...` 与 `go test ./...` 全绿才推。


# 八·五、真机比对结论(2026-12-09:v0.1.462 / v0.1.509 / 自研)

方法:154 条路径 × GET/POST/PUT/DELETE/PATCH × 有无会话 = 924 格,三台机各打一遍,只比状态码;
已登录 GET 另比响应体。脚本与原始结果在 `E:/Projects/_probe3`(`probe_matrix.py` / `matrix.json`)。

**462 vs 509**:924 格里 34 格不同,**全部**落在「静态回落 / 守卫 / 路由存在性」上,业务路由零差异。
已登录 GET 的 154 条路径状态码与响应体**逐条相同**。

**自研 vs 509**:0 处真差异(唯一一格是 .5 被连续错密打成 `429 ACCESS_LOCKED`,自研同样有限流)。

以下是 509 的实际行为,写代码前先看这一段,别再凭 462 的 Node 明文猜:

- 路由层方法不匹配 = **404 纯文本** `404 page not found\n`(19 字节、无 `Allow`),不是 405。
- 守卫只拦 `/api/` 前缀:`/api` 本身全方法通(回落入口页)。豁免集合只有 health / status / setup。
- 静态回落是**无条件**的:缺失资源、非 GET 方法、`/sub/<token>` 非 GET 全回 200 + index.html(462 是 404)。
  例外是显式 `/index.html`:GET 与 PUT/DELETE/PATCH 都 **301 到 `/`**(查询串保留),只有 POST 回 200。
- `POST /api/auth/login` 空体 / 坏 JSON = 401 `ACCESS_PASSWORD_INVALID`(当空密码试一次、计入失败次数),不是 400。
- `POST /client/v1/{rid}/pair`(与 `share/{sid}/pair`)空体 = 404 `{"error":"unpaired"}`:先认路由器,再管请求体。
- 非 POST 的 `/api/auth/change-password` 落到路由层 = 404 纯文本(509 的 auth 组不在会话中间件下,改密由处理函数自查)。
- `client-config/file` 与 `client-app/egress-country` 是 **POST-only**,GET 回 404 是正常,不是路径不存在。
- `POST client-app/share-codes`:请求体任何问题(空体 / 坏 JSON / `links` 非对象 / **超 64 KiB**)一律
  400 `{"error":"links required"}`,不区分原因、不回 413;**没有条数上限**(65 条、1000 条都 200)。
  `rotate` 不存在的服务器 = 404 `{"error":"not found"}`。
- `/api/controller*` 代理失败 = 502 `{"message":"<底层错误原文>"}`(462 明文是 `t.status(502).json({message:l.message})`)。
  内核没起时前端会刷出一片 502,属正常。

**egress 自动探测**:509 面板 09:25 启动、`at` 是 09:26 → `isDue` 为真时启动后等 60s 补跑一次
(`NewTimer` 常量 `0xdf8475800` = 60s,已反汇编确认)。之后只读轮询 72 分钟 `at` 未动,后台 ticker 周期
(`+0x2a0` 字段)没取到常量 → **间隔未确认,不实现后台循环**,只保留 POST 触发即刷新(与 462 相同)。

**egress 周期:查清了,是「没有周期」(2026-12-09 收尾)**。给 `_dis509` 加了 `--callers=<地址>`(扫 .text 里
所有 CALL 到该地址的指令并标出所属函数)与 `--leas=<地址>`(扫 LEA 取方法值 / 函数指针的位置),扫出 509 里
**全部 14 处 `time.NewTicker`** 调用点:corewatch.Run、probe.waitListening、bandwidth.Loop、
subs.Scheduler.Run、singbox.FlipSyncer.Run、dnsqlog.flushLoop、latencyhistory.Collect、
nodequality.Run(×2)、routetest.confirmEstablished、sysres.Start.func1、traffic.Collector.Run、
update.Scheduler.Run、main.newApp.func159.2。**没有一处碰 clientapp / egress**;`DetectEgressCountry` 的直接
调用者是 0 个(只有 `api/clientapp.Register` 用 `-fm` 方法值挂成 HTTP 处理函数),`cachedEgress` 的唯一调用者
是 `(*Service).Info`。→ 509 的 `egressCountry.at` **只由 `GET/POST /api/openbox/client-app/egress-country`
按需推进**,没有后台循环;`+0x2a0` 那个「周期字段」在 509 里不存在赋值点。
**只读轮询 128 次 / 3 小时 0 分(`egress_at.log`,1796790528→1796801346)`at` 恒为 1796790508990 不变**,两路对上。
main 的形态(egress.go 只在 DetectEgressCountry 里写 At)与之一致,**不需要实现后台循环**。
仍缺的是 509 的「启动后 60s 补跑一次」:main 没有这个启动补跑(`60s` 的 NewTimer 在 main 里没有对应物)。
补跑时 `isDue` 的判定口径没取到(只有时间戳巧合 + 常量两条证据),**先不做,标疑问**。

**FakeIP(sing-box 侧全部实测,2026-12-09)**:
- 同一份档案(FakeIP 开、网段留空)`.5` 与 `.6` 产物一致:`dns.servers` 有
  `{"type":"fakeip","tag":"dns-fakeip","inet4_range":"198.19.0.0/16"}`,14 条带 `dns-fakeip` 的逻辑规则,
  `experimental.cache_file.path` 形如 `…/cache.db.fakeip-198_19_0_0_16_fc00___18` 且 `store_fakeip:true`。
- 网段跟着档案走:`/15` → `inet4_range` 与 cache 文件名一起变(`…_15_…`),`198.20.0.0/16` → `…/16` 且文件名换。
- 关 FakeIP:`cache.db`、`store_fakeip:false`、没有 fakeip server / 规则;路由规则条数不变(43)。
- 保存只存档案(200,24ms),产物不动,`pendingRestart.details=["dns_fakeip"]`;`POST /deploy`(200,10.8s)才生效。
- 非法网段(`/14`、`/25`、IPv6、`abc`、无掩码)一律 400 +
  `dns.fakeIpRange 只能是掩码 /15~/24 的 IPv4 网段(例如 198.20.0.0/16),留空用内核默认`;留空存 `''`。
  前端 `dnsFakeIpRangeInvalid` 三语与上游逐字相同(相关 17 键三语全一致)。
- **mihomo 侧修了一个 bug**:`fake-ip-range` 原来写死 `198.18.0.1/16`,档案 `dns.fakeIpRange` 在 mihomo 下等于无效
  (真机 `.6` 设 `198.20.0.0/16` 后产物仍是 `198.18.0.1/16`)。按上游反汇编
  `internal/kernel.MihomoFakeIPRangeOption`(`%s/%d` + 网络地址 +1,失败回落字面量)改成
  `mihomoFakeIPRange()`;测试 `TestMihomoFakeIPRangeFollowsProfile`(11 例)、
  `TestBuildDNSConfigUsesProfileFakeIPRange`。**mihomo 的 FakeIP 开/关与 DNS 联动仍只验了网段,没逐项比产物**。

**导入码**:代码与后端测试都是 `v=2&p=<nonce>`(`clientfile.go`),`.5` 弹窗读到
`v=2&r=…&n=…&lan=192.168.2.5&port=3036&p=2f0a85…`。`.6` 弹窗显示 `v=1&t=undefined&k=undefined` 是因为设备上跑的是
`built_at 2026-12-08T14:19:57Z` 的包,早于修复提交 `1bfe4e19`(2026-12-09 10:41)—— **属构建产物过期,代码已对**;
顺手删掉了 `clientfile.go` 里那段说「v=1 带 t/k」的自相矛盾注释。

**regions 逐键对照(`GET /client/v1/{rid}/regions`,测速设置没有面板卡片,只能用这个接口比)**:
`testSettings` **完全一致**;`testSites`、`nodes`、`groups` 结构一致。差异三处:
1. `server` 段形状不同 —— 509 是 `{name, region:"CN", regionAuto:true, icon:"", iconSvg:"", regionSvg:"<embedded 国旗 svg>"}`,
   main 是 `{serverInfo:{}, detectedRegion:"US"}`。**main 这边是照 client-app/info 的 serverInfo 猜的,口径不对**。
   要补 `regionSvg` 得从面板 dist 的 `assets/<cc>-<hash>.svg` 取(509 就是这么发的:59 个国旗文件,
   main 的 `panel/src/assets/flags` 只有 53 个),实现前先定「国旗 SVG 从哪来、缺的 6 面怎么补」。
2. `groups[].rules` 509 **多一条 LAN 网段直连** `{"type":"ipcidr","value":"192.168.2.0/24"}`(每个分组第 0 条)。
3. `version` 是 groups 的摘要,不同属正常;`background` 是状态(没设背景图就是 null)。

**共享码(在自研机 .6 上实测,项 4)**:档案加一台 `{"id":"s1","name":"测试共享","protocol":"mixed","port":7080}` →
`POST /api/openbox/client-app/share-codes` 200 `{"s1":{pairCode:"<4 位>", gen:"0000000000000001", sealed:"{kdf:{alg:pbkdf2-sha256,iterations:200000,salt:…},data:…}"}}`;
`GET regions` 的 `nodes` 变成 `[{"id":"s1","name":"测试共享","g":"0000000000000001"}]`;
`POST …/share-codes/s1/rotate` 200 `{pairCode:"<换了一个>", gen:"0000000000000002", server:{…}, applied:"saved"}`。
取回 `GET /client/v1/share?sid=s1&g=<代数>` 在设备上两代都 404 —— 仍是旧包(`state.Config` 与 `Shares` 的
写入口径在 `2026-12-08` 那版之后改过),仓库里的 `public_e2e_test.go` 覆盖了 200/404 两条路径。测完已恢复
`servers:[]` 并 `POST /deploy`(200 `{"ok":true,"stage":"running"}`,`pendingRestart` 回到 false)。
**三语显示**由键集核对覆盖:share* 相关键三语与上游零差异。

**三语键集重算(期望集 = 上游 − A/C/D + E)**:上游 2491 键 / main 2468 键 / 期望集 2414。
- 上游有 main 缺 **58**:`quality{Health,NodeDownload,Status,ColTime}`(4)、`nodeTip*`(9)、`nodeUnlock*`(16)、
  `icon{Igoutu,Iconify,Custom}*` 等图标库 26、`customDnsAdd`、`unitSecond`、`chainProxyEmptyHintSuffix`(B 类,有意不引用)。
- main 有上游无 **1**:`uptimeUnderMinute`(上游只有 `kernelUptimeLabel`,不足 1 分钟没有专门文案)—— 这是 main 自有键。
- 共有但值不同 **2**:`subscriptionEmptyHint`、`chainProxyEmptyHint`,**都是 B 类**(main 有意不显示「安格超市」链接)。
除掉 B 类后**值差异为 0**。那 57 个缺失键对应**两整套上游功能**,不是接口小缺口:
节点评分/解锁检测(`node-quality/scores` 与概览节点卡片的评分/解锁/风险 tab)、图标库在线搜索
(`icons/custom` + igoutu/iconify)。**都不属 A/C/D/E,按口径该对齐;量级是两个子系统,待维护者拍板**。

**同期发现、已实测但没实施的 core 差异**(sing-box 产物 byte 级):509 的 `route.rules` 45 条、main 43 条,差的正是:
1. `{"action":"reject","ip_cidr":["198.18.0.0/16","2001:2:0:8000::/49"]}`,位置:tun 防回环 reject 之后、
   `ip_is_private` 之前;档案里搜不到这两个网段 → 上游写死。
2. `{"domain":["ghfast.top","gh-proxy.com","gh.llkk.cc"],"outbound":"直连"}`,位置:「订阅和节点站点直连」那条之后、
   站点集之前;DNS 侧对应 `{"domain":[…同上…],"server":"dns-direct"}`,位置:`obnode-direct` 那条之后。
**没实施的原因**:core 的 `testdata/route_golden.json`(1000 条)与 `dns_golden.json` 是 462 的 JS 生成的金标准,
插这两条规则会让 route 金标准**整批**不一致;按既有做法只能加「跳过判定」,那等于把 1000 条 route 回归全部跳过,
代价不可接受。要动就得先定「金标准要不要按 509 重建」——**留给维护者决定**。
另外 `.5` 的 DNS 比 main 多一条 `dns-rewrite` 规则(googleapis.cn/google.cn),那是**档案状态**差异
(`.5` 的 `dns.rewrite = {initialized:1, rules:[2 条默认]}`、`.6` 是 `{enabled:false, initialized:0, rules:[]}`),
不是代码差异;上游首次运行会种两条默认重写规则,main 的默认档案没种 —— 这条单列。

**双内核真机**(自研机实切):`kernel/switch` 两向都成功,mihomo 产物过 `mihomo -t`。
E 类「不进 FakeIP 的域名」**只在 mihomo 生效**(出现在 `fake-ip-filter` 头部);sing-box 的 `config.json`
里一条都没有 —— `core/internal/routing/dns.go` 没有 fakeIpFilter 概念。**这一处待维护者定口径**。
四条回归测试落点:节点端口 sing-box = `core/internal/config/nodeport_e2e_test.go` 的 `TestNodePortsEndToEnd`
(入站 + inbound 路由规则 + 排在 `action:sniff` 之后),mihomo = `backend/internal/mihomo/buildconfig_test.go` 的
`TestBuildConfigNodePortsEndToEnd`(listeners 段);fakeIpFilter sing-box = 新增
`core/internal/config/fakeipfilter_singbox_test.go` 两条(产物里一条都不出现 / 开关两份 config 逐字节相同),
mihomo = `fakeipfilter_test.go`(黑/白/规则三模式 + 顺序 + 去重)。前端置灰在
`panel/src/components/dns/DnsFakeIpFilterCard.vue` 的 `notMihomo`(内核是 sing-box 时整卡 inert)。



**发布流水线的 arm64 规则库编译**(Release (backend) #48,`c12ffce`):Package (amd64) 绿、Package (arm64) 红,
失败在 `Build package` 的最后一句「找不到可执行的 sing-box,也没有可用的内核源码」。链路是这样:
1. arm64 任务命中内核二进制缓存(`sing-box-<指纹>`,指纹含 arch,所以复用的是 arm64 ELF),`reuse_kernel`
   直接拷走、**不解源码**;
2. 规则库那一步要跑 `sing-box rule-set compile`,需要一个**本机能执行**的 sing-box。x86 runner 跑不了
   arm64 二进制,脚本按设计退回「用内核源码现编一个本机的」;
3. 可源码根本没解包 → 两个来源同时为空 → die。amd64 之所以绿,只是那份二进制在 runner 上直接能跑。

修两处:
- `backend/packaging/build-kernels.sh`:`reuse_kernel sing-box` 命中后试跑一次 `$OUT/sing-box version`
  (不是看权限位),跑不了就 `prepare_singbox_tree` —— **只解包不编译**,把「编本机版」留给规则库那步。
- `backend/packaging/build-geodata.sh`:把「找可执行 sing-box / 编本机版」整段从「取源码」之前挪到
  **geodata 缓存判断之后**。缓存命中时(`REF` 相同、`.srs` ≥1000 份)本来就不需要 sing-box,
  原来却先 die 在找内核上,多了一层没必要的失败面。

本地实测(Windows/amd64 上跑 arm64 目标,等价于 CI 的交叉场景):第一次 `build-kernels.sh arm64 … sing-box`
19s 命中复用并打出「复用的 sing-box(arm64)在这台机器上跑不了,解一份源码给规则库编译用」;
随后 `build-geodata.sh arm64 … geosite-cn` 50s 走「改用内核源码 source-bundle 编一个本机的」,
产出 `geosite-cn.srs`(434275 字节,`SRS` 头自检通过)。指纹与 CI 一致(arm64 `11737994019a9626`)。

## 八·六 mihomo 侧 FakeIP / 代理服务器解析对齐（v0.1.509 真机）

三台设备都切到 mihomo 后,取 `.5`(509)、`.7`(462)、`.6`(自研) 的 `/opt/open-box/etc/mihomo.yaml` 逐段比:

- **462 与 509 的 mihomo 产物只差 3 条**:`rules` 里 `DOMAIN,ghfast.top|gh-proxy.com|gh.llkk.cc,DIRECT`
  与 `fake-ip-filter` 里同样三条 `real-ip`;其余(dns 段、proxies、groups、fake-ip-range 198.18.0.1/16、
  nameserver-policy 90 vs 87 条中的共有键)完全一致 → 462 与 509 在 mihomo 侧口径一致,ghfast 是 509 新增。
- **自研三处偏离**(真机 `.6` 产物):`proxy-server-nameserver` 写成了代理 DNS(`tcp://1.1.1.1:53#RULES`),
  上游是直连 DNS 原样 `udp://223.5.5.5:53`;代理服务器域名一条都没进 `fake-ip-filter`(上游 11 个域名全在,
  按 proxies 顺序 `DOMAIN,<host>,real-ip`);ghfast 三条缺失。
  已修:`proxy-server-nameserver` 改用直连上游、`BuildDNSInput.ProxyHosts` 收集 proxies 的域名型 server
  去重后写进 real-ip 段、补 ghfast 三条;新增 `proxyhosts_test.go` 两条断言,`dnsconfig_test`/`fakeipfilter_test`
  的期望随之补上 ghfast。
- **真机复验**(`.6` 换新 panel → `POST /deploy` 200「已应用并正常运行」):`proxy-server-nameserver` 变成
  `["udp://223.5.5.5:53"]`;代理域名覆盖 0/11 → **11/11**;real-ip 18 条 vs 上游 22 条,差的 4 条是
  `.6` 档案 `dns.rewrite` 没种默认两条(状态差异,见八·五待决策 6)+ 上游自己的两个节点域名(订阅不同)。
- **仍未对齐(核心侧,需先定金标准)**:509 在 sing-box 写死的 `{"action":"reject","ip_cidr":
  ["198.18.0.0/16","2001:2:0:8000::/49"]}`(route 第 6 条)、ghfast 直连(route 第 9 条 + dns 第 4 条
  `→dns-direct`),以及每个出站挂 `domain_resolver: dns-sub-<hash16>`(509 有 53/71 个出站带,
  dns.servers 里多一台 `{"type":"udp","server":"223.5.5.5","tag":"dns-sub-…"}`)。
  这三处一改就会打翻 `route_golden.json`/dns 金标准/`TestMihomoRules*`(全是 462 口径),要动必须先重建基线。

## 八·七 策略 / 节点页签的组卡片标题：桌面端恒用大图标（v0.1.509 真机）

用户报「509 的策略、节点页签卡片是大图标,main 是小图标」。用 `.5`(509)、`.7`(462) 的 dist 逐块比,
再在 `.6` 上用 CDP 量 DOM,结论:

- **上游 462 与 509 一致**,两版都不需要再分。`ProxyGroup` 组件的 chunk 里**只有一套标题布局**
  ——`class:"relative flex items-center gap-[var(--app-card-space)]"` + 图标容器
  `class:"flex shrink-0 items-center justify-center overflow-visible"`,图标尺寸 `Math.max(iconSize,46)`,
  没有小图标分支。`use-large-proxy-group-icon` 这个设置在设置页照旧存在、默认 `false`、键名不变,
  但它**不决定组卡片的布局**。
- 真正用到「`!isMobile || 开关`」的只有**嵌套组** `ProxyEmbeddedGroup` 和故障转移页签标题
  `FailoverLaneDetail`(`runtime-streams` 里 `TR=computed(()=>!ve.value||d0.value)`,`ve` 是
  `matchMedia("(max-width: 768px)")`,与 main 的 `isMiddleScreen` 同口径),两版相同。
- **main 的偏离**:`ProxyGroup.vue` 自己保留了大图标 / 小图标两套布局,并且两套都由开关决定,
  开关默认 `false` 就落到小图标 → 桌面也画 24px 小图标。
- **改法**:`store/settings.ts` 新增 `largeProxyGroupIcon = computed(() => !isMiddleScreen.value ||
  useLargeProxyGroupIcon.value)`(留给嵌套组/故障转移页签);`ProxyGroup.vue` 默认恒大图标,
  加 `compactIcon` prop 给连接详情(`ConnectionDetails.vue`)、规则卡片(`RuleCard.vue`)两处调用,
  这两处行为与改前完全一致。范围只落在策略 / 节点两个页签,其他页签不动。

真机复验(`.6` 换新 dist,`panel/dist` 外置目录,`dist.bak-20261209` 留底),用 CDP 量同一台机器与 `.5`:

| 指标 | `.5`(509) | `.6`(改后) |
| --- | --- | --- |
| 组图标 `img` | 46×46 @ (288, 81) | 46×46 @ (288, 81) |
| 卡片周期(相邻图标 y 差) | 112px | 112px |
| 标题 / 类型 / 当前节点字号 | 16/24 · 12/16 · 14/20 | 16/24 · 12/16 · 14/20 |

三语文案(采用大图标 / 採用大圖示 / Use large proxy group icons 等三条)main 本来就与上游逐字相同,未改。

## 八·八 版本号来源：读安装根的 meta.json（v0.1.509 真机）

用户报「概览顶栏和后端设置标识行的版本号,刚装时正常,过一阵变成只显示 Open-Box / Open-Box dev」。

**上游的做法(462 与 509 一致,不需分版本)**:版本号与构建时间都在安装根 `/opt/open-box/meta.json`
(`version` / `builtAt`),跟此刻跑的二进制怎么编出来的无关。实测三台:

| | `meta.json` | `/api/openbox/update/status` | `activation.defaults.left` |
| --- | --- | --- | --- |
| `.7`(462) | `v0.1.462` / `2026-11-19T15:25:16Z` | 逐字相同 | `Open-Box v0.1.462` |
| `.5`(509) | `v0.1.509` / `2026-12-04T10:01:22Z` | 逐字相同 | `Open-Box v0.1.509` |
| `.6`(main,修前) | `v1.1.524` / `2026-12-09T08:26:38Z` | **`dev` / 空** | **`Open-Box`** |

两台上游的 `bin/` 里都没有后端二进制(462 是 Node、509 是 go-static 的 `openbox-panel`),
说明它不靠「二进制自带版本」。**main 的偏离**:`version` / `builtAt` 是编译期
`-ldflags "-X main.version=..."` 注入,`build-package.sh` 会注入、`backend.yml`(开发构建)注入的是
`dev-<sha7>`,而**本地 `go build`、手工替换二进制、或升级只换 bin 都会掉成 `dev`** ——
于是面板顶栏、后端设置标识行、组件更新页一起显示 dev,连「检查更新」也因为 `ParseVersion("dev")`
不成立而没法比版本。`.6` 上当时跑的就是 18:01 换上去的本地构建(vcs.revision=adc35e96,无 ldflags)。

**改法**:
- 新增 `internal/release/meta.go`:`release.MetaName` + `ReadMeta(installRoot)`,读不出一律 ok=false。
- `cmd/openbox-backend/main.go` 新增 `installedVersion(installRoot)`:meta 优先,没有才回落编译注入;
  `newApp` 里算出 `appVersion/appBuiltAt`,server / clientapp / diagnostics / update / activation 五处统一用它。
- 升级提交(`internal/update`):`replaceList` 只换目录,`meta.json` 一直没被换过 → 加 `replaceFiles`,
  `planCommit` 追加文件条目(两步 rename 对文件同样适用),否则升级完成后版本号会停在旧版;
  `extract.go` 的扁平包识别名单里补上 `meta.json`,免得它被当成外层目录。
- 测试:`meta_test.go`(正常/去空白/缺失/坏 JSON/空版本)、`commit_test.go` 加「换 meta.json + 能回滚」
  与「包内没 meta.json 时不凭空造条目」两条。

**真机复验**(`.6` 换成**故意不带 `-X main.version`** 的本地构建,证明不再依赖注入):
`update/status` → `"version":"v1.1.524","builtAt":"2026-12-09T08:26:38Z"`;
`activation.defaults.left` → `Open-Box v1.1.524`;两个页面截图均显示版本号
(概览 `Open-Box v1.1.524`,后端设置 `OPEN-BOX v1.1.524`)。旧二进制留底
`bin/openbox-panel.bak-before-meta`。

## 八·九 “检查更新”弹「启动更新失败/无响应」：20 秒看门狗误判（v0.1.509 真机）

用户报：LuCI 里点「检查更新」，弹窗说「更新未能启动,20 秒内没有任何响应」。
真机（`.6`）查下来是两层，得分开看。

**表层（环境，不是代码）**：`.6` 当时选中的节点 `🇺🇸美国01-拉斯维加斯`(anytls
16.106.37.201:4725) 已经连不通，整机出网全挂（`curl` 到 gstatic / api.github.com 全 000），
所以 `update.sh` 下不到 `SHA256SUMS`。脚本本身是对的：它 `die` 出
「下载校验文件失败(或其中没有 openbox-v1.1.525-linux-amd64.tar.gz)…现有安装未改动。」
同网段另一个节点 42.200.177.31:24484 TCP 44 ms 就通，`.5`(509) 也是同样出不去。

**深层（代码，真 bug）**：`update.sh` 在「取脚本 → 预检 → 取校验文件」这整段里阶段一直是
`starting`，而且取脚本结束后还写过一条**空 message** 的 `stage=starting`，之后 20 多秒一个字
都不刷新。LuCI 的 `STARTING_STUCK_TIMEOUT_MS = 20000` 只看 stage，于是第 20 秒判「没启动起来」，
`handleStartingStuck()` 把 `finished` 置真、换了弹窗，脚本随后真正报的错被吞掉 —— 用户看到
的永远是「无响应」，永远看不到「下载校验文件失败」。

真机复现（`.6`，断网时每个源 ~5s）：

```
t=1  starting 正在获取最新升级脚本(GitHub 直连)
t=11 starting 正在获取最新升级脚本(ghfast.top)      …每 5~6s 换一个源
t=19 starting 正在获取最新升级脚本(gh.llkk.cc)
t=24 starting （空 message，从这里开始 23 秒不动）
t=46 failed   下载校验文件失败(…)                     ← 真结论，但第 20 秒就被盖掉了
```

**462 与 509 在这件事上没有差别**：`isUpdateStartStuck()` 与 `update.sh` 的阶段写入序列逐字
相同（两版差异只在渠道：462 有下拉框，509 改成自动选源，main 已是 509 口径）。所以这是上游
共有的缺陷，main 修的是「误报」，不是把对齐口径改回去。

**改法**：
- `scripts/update.sh`：新增 `status_note()`（只改 message、不推进 stage）；把取脚本之后那条
  空 `starting` 改成「正在预检环境」；`ensure_dependencies()` 开头刷「正在检查系统依赖」；
  `fetch_to_file_trusted()` 的镜像循环里逐源刷「正在获取校验文件(<源>)」。
- `openwrt/luci/.../main.js`：新增纯函数 `advanceStartingWatchdog()`——阶段推进到 starting
  之外归零；阶段仍是 starting 但状态内容(stage/message/pid)变了也归零，只有内容一字不变地
  干等满 20 秒才算卡死。

**复验**：同一失败路径再跑，状态刷新最大间隔 10s（`t=1/11/16/19/24/34/39/41/46`），
不再有 20 秒真空；把两条纯函数抽出来喂真机时间线跑仿真：修复前第 20 秒误判、
修复后不误报、真卡死（内容不变干等）第 21 秒判定。`.6` 上换的是新 `update.sh`
（留底 `update.sh.bak-20261209`）与新 LuCI `main.js`（留底 `main.js.bak-20261209`）。

## 八·十 卸载“破坏底层网络”：开机自接管没留 dnsmasq 备份（v0.1.509 真机）

用户报：卸载 Open-Box 之后路由器的底层网络就坏了，得跑一遍自己的静态 IPv4 硬化脚本
（`/root/clashkit/sr_static_onlyIPv4.sh`，重设 dnsmasq 上游 + 重启 dnsmasq）才恢复；
`curl` 的第一句就是 `Could not resolve host: gh-proxy.org` —— 全 LAN 没有 DNS 的典型现场。

**先对齐上游**：`.5`(v0.1.509) 与 `.7`(v0.1.462) 的 `uninstall.sh` **逐字节相同**
（md5 `aaea7ecbb29c02c83d24dcf4b792285f`），`openbox_apply_takeover` / `openbox_cleanup`
两个函数也逐字相同 → 卸载口径按 509 即可，462 无更新。main 的 `uninstall.sh` 与它只差
「停面板后调一次 `openbox-panel cleanup`」（撤自研 netns+veth）+ 注释。

**根因（main 独有，不是上游）**：上游 `openbox_apply_takeover` 在改写 dnsmasq 的 uci 之前有一道
「第一次接管前先留底」：

```sh
# 备份文件是 stop 清理与面板还原的依据:第一次接管前先留底
if [ ! -f "$DNSMASQ_BACKUP" ]; then
	mkdir -p "$DATA"
	uci -q show dhcp.@dnsmasq[0] > "$DNSMASQ_BACKUP"
fi
```

main 这边**没有这五行** —— `f23fda96`（卸载还原回退成上游 509 原样）删自研 `openbox_snapshot_dnsmasq`
时把这五行的调用一起删了，却没有换回上游的 inline 版本。后果是：只要接管是 init 脚本发起的
（开机、`/etc/init.d/openbox start`、面板重启内核之后），uci 被改成 `server=127.0.0.1#7853`
+ `noresolv=1`，**而 `data/dnsmasq-backup.txt` 根本不存在** → 之后 stop / 卸载的
`openbox_cleanup` 走 `[ -f "$DNSMASQ_BACKUP" ]` 分支为假，什么都不做 → dnsmasq 一直指着一个
已经停掉的内核。这台机器的 dnsmasq 是 `noresolv=1` + `resolvfile=/dev/null` + 显式
`223.5.5.5 / 119.29.29.29`，上游列表被换成内核且没有备份可还原 = **路由器自己和全 LAN 都没有解析**，
看起来就是「底层网络被卸载搞坏了」。

真机复现（`.6`，缺失该块的 init 脚本）：

```
# 内核停着、uci 只剩内核条目、data/ 下没有 dnsmasq-backup.txt
/etc/init.d/openbox stop        → uci 仍是 server='127.0.0.1#7853' / noresolv='1'
nslookup www.baidu.com          → 只有 CNAME、没有 Address
curl http://www.baidu.com       → 失败（curl: (6) Could not resolve host）
```

**改法**：把上游那五行原样放回 `openwrt/initd/openbox` 的 `openbox_apply_takeover`
（排在 `uci -q delete dhcp.@dnsmasq[0].server` 之前）。改完与 509 的 init 脚本只差自研的
`openbox_clean_stale_iprules` 两处调用。

**复验（`.6` 换新 init 脚本）**：

- 先把 dnsmasq 基线恢复成 `server='223.5.5.5' '119.29.29.29'` + `noresolv='1'`、删掉残留备份，
  再 `/etc/init.d/openbox start`：uci → `127.0.0.1#7853`，`data/dnsmasq-backup.txt` 出现且
  **894 字节**（整份 `uci show`，含用户上游列表）。
- `/etc/init.d/openbox stop`：uci 回到 `'223.5.5.5' '119.29.29.29'` + `noresolv='1'`，
  备份被消费掉，`nslookup www.baidu.com` 出 Address，`curl http://www.baidu.com` 200。
- 卸载的其余两步（`nft delete table inet openbox`、删 `firewall.openbox_*` + `firewall reload`）
  单独跑过：`/etc/config/network` 的 md5 前后一字不差（`d6325bd5…`），DNS 与出网不受影响 →
  卸载不会碰 `network` / `dhcp` 的结构，能坏的只有「dnsmasq 上游指向」这一处。

**回归测试**：`backend/internal/system/initdtakeover_test.go` 直接从仓库里的 init 脚本截出
`openbox_apply_takeover`，钉住「备份块在，且排在改写 uci 之前」。

**已在坏状态里的机器怎么救**：把 dnsmasq 的上游改回自己的（或跑一遍自己的硬化脚本）再启动一次内核，
新 init 脚本会自己补上备份；只升级不修 dnsmasq 的话，下一次卸载仍然会把上游留在内核上。

## 八·十一 「前端面板」页签：默认外观与控件逐项对齐（v0.1.509 真机）

用户给的两张截图（图一说是 v0.1.509，图二 main）里三处箭头看着不一样：`全局圆角` 15 vs 16、
`面板背景` 有图 vs 空、`主题` 两边都是“跟随系统”。逐个查下来只有一处是 main 的锅。

**先比 462 与 509**（规则：一致才按 462，不一致必须按 509）：

| 项 | v0.1.462 | v0.1.509 | 依据 |
|---|---|---|---|
| `config/corner-radius` | `15` | `16` | 两版随包 `panel/server/defaults/storage-defaults.json` |
| `config/dashboard-transparent` | `75` | `75` | 同上 |
| `config/blur-intensity` | `7` | `7` | 同上 |
| `config/custom-background-image` | `local-image-1788361724032` | 同左 | 同上 |
| `config/theme-mode` | `system` | `system` | 同上 |
| `background-image.txt` | 38939 B | 38939 B（sha256 相同） | 两版随包文件 |
| `node-score-poor/fair-threshold` | 没有 | `30` / `70` | 509 新增“节点评分” |

→ 两版**不一致**，按 509。

**图一里那个 15 其实是 462 的默认值，不是 509 的**：

- `.7`(v0.1.462) 的库里 `config/corner-radius` = `15`（updated_at = 它今天的安装时间）；
  `.5`(v0.1.509) 的同一条 = `16`（安装时间 2026-12-09 01:26:32，74 条 `config/*` 与
  `__background_image__` 就是那次全新安装播种进去的）。
- 直接打开 `.5` 读 DOM：`input#global-corner-radius` 的 `value="16"`，`select`（主题）的
  `value="system"` —— 和 main 现在完全一样。所以「圆角」「主题」两处 main 本来就是对的，
  按用户定的规则（462 与 509 不一致 → 对齐 509）**不能**改成 15。

**真正对不上的只有“默认背景”这一条**，而且根因不在前端：上游在面板进程启动时把随包的
`storage-defaults.json`（74 条）+ `background-image.txt`（data URL JPEG）整份写进 `app_storage`
（`panel/server/system/seed-defaults.mjs` 的 `seedDefaultStorage`：**库里一条 `config/*` 都没有**时才播）。
main 以前只有“档案”会按默认值算，面板设置完全没播种 → 新装机器库里 0 条 `config/*`，前端于是把
自己代码里的出厂值回传上去（透明度 90 / 模糊 10 / 背景地址空），看起来就和上游不一样：
没有那张模糊背景、没有 `local-image-…` 标签、没有“清空 / 调参”两个按钮。

### 改法

1. **随包播种**（`backend/internal/panelseed`，新增）：内嵌 509 的
   `defaults/storage-defaults.json`（80 个 key，含 `config/access-*` 过滤规则）与
   `defaults/background-image.txt`；`Seed(st)` 在「库里还没有任何 `config/*`」时写入 80 条设置
   + `__background_image__`（裸 data URL，与上游一致；main 读取时两种写法都认）。
2. **一次性补账**（同包 `Repair(st)`）：给“在这套逻辑之前装上的机器”补一次默认背景 ——
   仅当**既没有背景图、也没有背景地址**时写入随包图 + `local-image-…`；透明度 / 模糊
   **只在还是前端出厂值 90 / 10 时**才改成 75 / 7（用户调过的值不动）。标记键
   `openbox/repair/panel-defaults-20261209`，只跑一次；用户之后清掉背景不会被塞回来。
3. **恢复出厂设置**：在清空数据之后补一步 `panelseed.Seed`，重置完还是上游那套默认外观
   （上游 `wipeAll` 之后也再播一次）。
4. 顺带修 `store.Clear`：官方库里有带子路径的 key（`openbox/repair/…`、`openbox/private/…`、
   `openbox/subscription-login/<uuid>`），去掉前缀不是合法文件名，以前会让「恢复出厂设置」
   整段失败；现在这类 key 按原样 key 删掉。

### 同一页签里的其它差异（逐项量过）

用无头 Edge + CDP 把 `.5` 与本机新装的 main 逐行量 DOM / 文本 / 几何：

- 三个卡片（`通用` / `检测阈值` / `测试站点`）的标题、行序、文案、控件类型、选项表、
  每一行的 `x/y/w/h` **完全一致**（卡片 317 / 327 / 142 px 也对得上）；420 px 手机视口下也一样。
- 差异只有三处样式细节，已按上游改：
  1. 阈值刻度上的单位：上游是 `500<span class="font-normal"> ms</span>`（数字半粗、单位常规），
     main 原来整串半粗 —— `ThresholdRangeBar.vue` 改成同样的 `span.font-normal`。
  2. 面板背景那行少 `min-w-0` / `shrink-0`（窄屏会被挤压）—— 补齐到与上游同一组类。
  3. 全局圆角外面多套了一层 `max-w-64` —— 去掉。
  4. `隐藏不可用节点` 的开关键补 `:aria-label`（上游有，main 漏了）。
- 三语文案：把 509 的 `en/zh/zh-tw` 语言包从 dist 里解出来、与 main 的 `i18n/*.ts` 逐键比，
  **这一页用到的键值全部一致**；有差异的 4 条都在别处（`chainProxyEmptyHint` = 例外 B，
  `subscriptionEmptyHint` 标点，两条 `routerKernel*` 是对象比较假阳性）。
- 图标选择器 6 个页签已补齐（见下一节）：`全部 / 地区 / 公司 / 其他 / igoutu / iconify`。
- 品牌表：已整表对齐 509 的 711 条 `brand:*`——顺序、`zh` / `en` / `keywords` 逐条照上游，
  缺的 281 条（各家 `-light` / `-tile` 变体居多）补齐；另有 133 条 main 原来用单色
  `path` + 品牌色，509 用的是彩色 `svg`，一并换成彩色；7 条关键词与上游有出入的也改齐。
  彩色标记统一内联在 `panel/src/constant/brands.ts`（`assets/openbox-logo*.svg` 随之删掉，
  内容已在表里）。

## 第三方图标库(igoutu / iconify)整块复刻 v0.1.509

旧结论说这块"依赖 igoutu.cn 的私有接口、没法复刻"是错的：igoutu = icons8 中文站，
搜索走 `https://search.icons8.com/api/iconsets/v5/search?term=&amount=&offset=&platform=ios7&language=zh`
（公开、无需 token），预览/下载走 `https://img.icons8.com/<platform>/96/<commonName>.png`；
iconify 走 `https://api.iconify.design/search?query=&limit=&start=` 与
`https://api.iconify.design/<prefix>/<name>.svg?height=96`。两条链都用真机 `.5` 对过字节。

- 后端新增 `internal/api/icons`（`store` 里一行 `icons`：`{"icons":[…]}`，图标存 dataUrl）：
  - `GET /api/openbox/icons/custom` → `{"icons":[…]}`（每条带 `inUse` / `refCount` / `refs`）
  - `GET /api/openbox/icons/custom/{id}` → 图片字节（mime 按记录的 `mime`；svg 带
    `Content-Security-Policy: default-src 'none'; sandbox`）
  - `DELETE /api/openbox/icons/custom/{id}` → `{"ok":true,"id","code","icons":[…]}`；被档案 / 节点组
    引用时 409 `{"error":"当前正在使用，无法删除","refs":["分组名"],"refCount":n}`
  - `GET .../igoutu/search`、`POST .../igoutu/download`、`GET .../igoutu/preview/{id}`
  - `GET .../iconify/search`、`POST .../iconify/download`、`GET .../iconify/preview/{prefix}/{name}`
  - 值前缀 `custom:<id>`：igoutu `igoutu-<小写 id>`、iconify `iconify-<prefix>--<name>`；
    关键词顺序与 509 逐字一致（igoutu：`igoutu,id,name,commonName,commonName 空格化,category,platform,query`）。
- 前端：`api/icons.ts`（请求封装）、`store/customIcons.ts`（本地图标表 + 首屏 / 打开面板时刷新）、
  `CountryFlag.vue` / `helper/iconUrl.ts` 支持 `custom:` 值（优先 dataUrl，未读到表时退回
  `/api/openbox/icons/custom/{id}`）、`CountrySelect.vue` 加两栏（在线网格 6 列、已下载列表带删除、
  下载/删除提示、来源链接）、`brands.ts` 补 `openbox-light`、三语新增 25 个键（与 509 文案逐字一致）。
- 复验：`go test ./internal/api/icons/`（搜索映射 / 下载落盘 / 图片输出 / 409 引用 / 空关键词不打上游）；
  本机起后端点真 icons8 与 iconify：搜索结果、`keywords`、PNG 字节数（2469）与真机 `.5` 完全一致。
  无头 Edge 打开真实面板：6 个页签、igoutu 搜索 30 个预览图 + 「共 75 个」、点选后下载并回填、
  「已下载」计数与删除、刷新后图标仍渲染、「公司」栏出现 `Open-Box(浅色)`。

### 复验

- `go test ./internal/panelseed/`：全新安装播 81 行（80 设置 + 背景图）、已有设置不覆盖、
  幂等、补账只做一次、用户调过的 60/20 不动、已有背景图不覆盖。
- `go test ./cmd/openbox-backend/`：`TestFreshInstallSeedsPanelDefaults` 走完整装配 →
  `GET /api/storage` 返回 80 条（`corner-radius=16`、`dashboard-transparent=75`、
  `blur-intensity=7`、`custom-background-image=local-image-1788361724032`）、
  `GET /api/background-image` 返回 `data:image/jpeg;base64,…`。
- `.6`（v1.1.525 真机，换新后端 + 新 dist）启动日志
  `已补上随包默认面板背景(此前没有播种逻辑的老安装)`；`/api/storage` 变为 75 / 7 /
  `local-image-1788361724032` / 16 / system，`/api/background-image` 出 JPEG。
  面板截图与 `.5` 并排：背景、标签、两个按钮、刻度文字粗细全部一致，只剩侧边栏内核名与统计数字不同。
- 另起一个全新实例（`.6:3037`，空 `data/`）：首启日志 `全新安装:已写入默认面板设置 rows=81`，
  打开面板即上游默认外观（不需要任何手工操作）。

## 地区自动识别（出口 IP + 随包 geoip）对齐 v0.1.509

症状：自研面板「设置 · 客户端」→「路由器标识」的地区显示 `自动:美国`，上游 `.5` 同一台网络是 `自动:中国`。

根因不是文案也不是坐标，是**取出口 IP 的方式**：旧代码问 `api.ip.sb / ipwho.is / api.ipapi.is`
（`regiondetect.Detector`，注释里写着「自己的设计，没有参照上游」）。路由器开着 tun / auto_redirect 时，
**路由器自己发起的连接一样会被抓进内核按分流规则走**，这些「IP 检测」站正好落进代理规则，回的是节点的 IP：

```
.6 直连 curl https://api.ip.sb/geoip  → 209.141.37.44 / US / FranTech Solutions（节点出口）
.6 直连 curl https://ip.3322.net      → 39.190.55.110（真实 WAN，CN）
.6 直连 curl https://ddns.oray.com/checkip → Current IP Address: 39.190.55.110
.5 与 .7 的 egressCountry            → {"ip":"39.190.55.110","country":"CN"}（462 与 509 一致）
```

对齐口径照上游 `system/router-region.mjs`（v0.1.462 明文，509 行为一致）：

- 出口 IP 只问两家国内 DDNS 回显（`ip.3322.net`、`ddns.oray.com/checkip`），且**经打上内核自身流量标记
  （mark `0x2024`，十进制 8228）的连接直连去取**——nftables 里 `meta mark 0x00002024 … return`，不走 tun。
  自研这边用临时 sing-box `tools fetch` 实现（Go 直接 `SO_MARK` 也能做，但临时实例不用自己解析域名，
  fake-ip 也不会掺进来）。`default_mark` 只在 Linux 写，其它平台写了就是配置不合法。
- 国家不看任何外部接口，按随包 `geoip-<cc>.srs` 查（和内核匹配同一份名单）：地区分流里出现的国家先查，
  再按上游 `COMMON_COUNTRIES` 的顺序，最后才遍历目录里的全部国家；命中就停。
- 「DNS 上游」卡片的地区判定（`/dns/region-detect`）与客户端页的 `egress-country` **共用同一个判定器**
  （上游两处本来就是一个 `fetchEgressIp`）。

改动：新增 `internal/egresscountry`（Fetcher + Countries + Detector），`cmd/openbox-backend/main.go`
把 `dns/region-detect` 与 `client-app/egress-country` 都接到它上面；`geodata` 库提前到 DNS 接口注册之前建好。

复验（真机 `.6`，换新 `openbox-panel`）：

```
POST /api/openbox/client-app/egress-country → {"ip":"39.190.55.110","country":"CN","at":…}   0.76s
POST /api/openbox/dns/region-detect         → {"region":"cn","ip":"39.190.55.110"}            0.56s
GET  /api/openbox/client-app/info           → egressCountry = 同上（此后一天内不再重判）
无头 Edge 打开 /#/settings?tab=apps          → 地区显示「自动:中国」（与 .5 逐字一致）
```

`go test ./internal/egresscountry/` 覆盖：两家回显竞速（快的那家先回就用）、私网 / CGNAT / fake-ip 回显按失败算、
临时配置内容（只有 direct 出站 + 一台直连 DNS + Linux 上 `default_mark=8228`）、国家顺序
（地区分流国家 → Common → 目录其余）、坏掉的 geoip 跳过、查不到时返回空串。

# 九、提交记录

以 `git log -- backend` 为准;更早的提交清单已删(都在 git 历史里)。
