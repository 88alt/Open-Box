# 阶段二对账：v0.1.511

## 基准

- 511 静态基准：`refs/heads/v0.1.511` @ `737dbc4cee53c5cd1cf734a5bb8f3c539d7cf7ba`；`git show refs/heads/v0.1.511:.upstream-synced` = `v0.1.511`。
- 462 明文基准：`.7` 只读拷贝到 `.6:/tmp/ref462-from7`，2633 个文件、28.1 MiB，sha256 清单 `/tmp/ref462-from7.sha256`（2633 行，清单自身 sha256 `e8a1aa735cb205ff69af71e1b84fbf38b68cf8fbf3e38557abc174f50e9de78c`）。
- 462 拷贝与仓库外 `ref-v0.1.462` 对比：343 个文件相同；2289 个只在 `.7`（几乎全是 `panel/server/resources/geodata/*.srs`）；1 个内容不同：`panel/server/index.mjs`（`.7` 819738 B / `24cea31048fa…`，仓库外 819739 B / `605c7b6edfde…`）。`engine/config.mjs`、`dns.mjs`、`routing.mjs` 三份 sha256 完全相同。
- 结论口径：462 代码以 `.7` 拷贝为准；`index.mjs` 的 1 字节差异单列为「基准差异」，不混入对齐结论。

## 分流对账表

| 编号 | 功能点 | 优先级 | v0.1.462 位置（文件:行） | main 位置 | v0.1.511 行为 | 状态 | 证据 | 证据强度 | 例外 |
|---|---|---|---|---|---|---|---|---|---|
| R-01 | 入口 nft / entryPlan | P0 | `engine/routing-model.mjs:677` | `core/internal/routing/entry.go:39` | 与 `.5` 逐字节相同：mihomo 29 行 / 86891 B，sing-box 32 行 / 1941 B | 一致 | 入口 nft diff | 产物 diff 实证 | 无 |
| R-02 | 直连不进内核 / nativeBypass | P0 | `engine/routing-model.mjs:720` | `core/internal/routing/bypass.go:107` | 关 / 开各跑一次，mihomo 20 行 / 1355 B；sing-box 一致 | 一致 | 开关两态 nft diff | 产物 diff 实证 | 无 |
| R-03 | TUN / auto_redirect / output mark | P0 | `engine/config.mjs:188-230` | `core/internal/config/build.go:423-429` | `auto_redirect_output_mark = 0x02000024`（33554468），与 `.5` 一致 | 一致 | config diff + 真机 | 产物 diff 实证 | 无 |
| R-04 | 路由规则顺序 / 规则集展开 | P0 | `engine/routing.mjs:195-343`；`engine/routing-model.mjs:450` | `core/internal/routing/mihomo_rules.go:197` | 两端 `/rules` 均 198 条，google / kttwo / baidu 命中下标一致 | 一致 | 规则列表 diff | 行为测试 | 无 |
| R-05 | QUIC 屏蔽 | P0 | `engine/routing.mjs:195-223,343` | `core/internal/routing/mihomo_rules.go`；`backend/internal/singbox/gen.go` | 开：mihomo 81 条 / sing-box 18 条，逐条相同；关：均 0；853 均不处理 | 一致 | 规则逐条 + 真实握手 | 产物 diff 实证 / 行为测试 | 无 |
| R-06 | NTP 直连 | P0 | `engine/routing.mjs:304-307`；`engine/routing-model.mjs:60` | `core/internal/routing/mihomo_rules.go:197` | `AND,((NETWORK,udp),(DST-PORT,123))` 直连；位置在 LAN 之后、节点直连之前 | 一致 | 规则 diff | 产物 diff 实证 | 无 |
| R-07 | DNS 直连 / 代理 / FakeIP 分层 | P0 | `engine/dns.mjs:291-329,432-437` | `core/internal/routing/dns.go:325` | `www.google.com` 走 `geosite-google → tcp://1.1.1.1:53 → viaProxy:true`；`www.baidu.com` 走 `geosite-cn → udp://223.5.5.5:53`，无 viaProxy | 一致 | `.5/.6` DNS trace | 行为测试 | 无 |
| R-08 | DNS rewrite 默认两条 | P0 | `engine/dns-rewrite.mjs:1-197` | `core/internal/routing/dns.go` | `.5/.6` 均有 `*.googleapis.cn → *.googleapis.com`、`*.google.cn → *.google.com` 两条 | 一致 | profile + config diff | 产物 diff 实证 | 无 |
| R-09 | 节点专用 DNS tag（dns-sub） | P0 | `engine/node-dns.mjs:1-87`（462 用订阅 id） | `core/internal/config/nodedns.go:479` | 511 用 `sha256("协议|主机|端口|路径|bootstrap")[:12]`；默认端口 0、默认 DoH 路径空；四个 IP 与 DoH 样例逐项命中 | 一致 | `.5` preview + `.6` preview 同 tag | 行为测试 | 无 |
| R-10 | mihomo nameserver-policy / ghfast | P0 | `engine/dns.mjs` 无 ghfast 字样（511 增量） | `backend/internal/mihomo/dnsconfig.go:566,621`；`core/internal/routing/dns.go:666` | ghfast 三域名直连、DNS 侧 `dns-direct`，位置在节点直连后、站点集前；节点域名走直连 DNS | 一致 | config diff | 产物 diff 实证 | 无 |
| R-11 | mihomo provider 格式 | P1 | `engine/mrs.mjs:1-286` | `backend/internal/mihomo/provider.go`、`mrs.go` | 22 个 `.mrs` + 4 个 `.txt` + inline；0 个 yaml | 一致 | rules 目录 diff | 产物 diff 实证 | 无 |
| R-12 | sing-box dns-proxy detour | P1 | `engine/dns.mjs:99` | `backend/internal/singbox/detour.go` | 目标分流为国外时 `detour=国外`，不再落到“其他” | 一致 | 部署 config diff | 行为测试 | 无 |
| R-13 | dnsmasq / DNS 接管 | P1 | `engine/config.mjs:62,188` | `core/internal/routing`；`backend/cmd/openbox-backend/main.go:845` | 接管时写 dnsmasq 配置与 nft 重定向；关闭时只走 tun | 一致 | 真机 DNS trace | 行为测试 | 无 |
| R-14 | firstLayer 元数据 | P1 | `engine/routing.mjs:60` | `backend/cmd/openbox-backend/main.go:2196` | 规则路由回传部署时写入 `config.meta.json` 的 firstLayer，不再自行推算 | 一致 | terminal-test 真机 | 行为测试 | 无 |
| R-15 | 节点级评分历史 | P1 | 462 无（`scores/history` 0 次） | `backend/internal/nodequality/query.go:325`；`backend/internal/api/nodequality/nodequality.go:28` | 511 新增：默认 10、上限 60、升序、失败点 `score:null`、未知 tag 200 | 一致 | `.5` 10 条 + `.6` 真机 | 行为测试 | 无 |
| R-16 | 三语键集 / 引用 | P1 | `panel/server/*.mjs` 文案 | `panel/src` | 511：缺 64 全属 C/D/G，多 97 属 E，值差异 2 属 B；非例外 0 | 一致 | `verify-i18n.py --upstream` | 产物 diff 实证 | A~G |
| R-17 | uninstall cleanup | P1 | `uninstall.sh` | `scripts/uninstall.sh` | 上游无 cleanup；main 多一步（有意例外 F） | 例外 F | 脚本 diff | 产物 diff 实证 | F |
| R-18 | API 路由静态清单 | P2 | `panel/server/api/*.mjs`（97 条方法路由 / 84 个归一化路径） | `backend/internal/api/**`（130 条方法路由） | 462 的 97 条方法路由已逐条落到 main：`client/v1/*` 由 `/api/openbox` 前缀或公开 `/client/v1` 提供，`traffic/*` 按前缀挂载，`node-info/{}/entry-country`、`/exit` 走子路径分发，`subscription-shares/sub/{}` 对应公开 `/sub/{token}`；`client-config/file` 462 GET 在 511 已改 POST，main 只留 POST；`tutorial-videos/refresh` 511 已 404，属例外 A。31 条带参数路由的 path/query/body 绑定已逐条核对，31/31 有对应读取。返回体按 `.5/.6` 同路径 GET 对 55 条做键结构比对，已补齐：`traffic/usage` 的 dayBytes/oldBytes/oldDays/hourBytes/hourDays/collapseKeepHosts 与 keepHosts=300、`kernel/version.mihomoInstalled`、`terminal-test/capability.lan.up`、`update/status.mihomoVersion` 与进度空字段、`backup.subscriptionShares` 导出/导入、`dns-filter/summary.elapsed/timed`、`failover/status.lastError` 与 probes.critical/running、`groups.bandwidth`、`profile/defaults` 裁剪与两条 DNS 重写默认、`defaults/routing` 随包种子、`service/status` 的 conflictAutoStopped/osRelease 与 panel 形状、`rulesets/*` 与 `policies/entries` 的 400/404/503 错误体改 `message`。`/api/openbox/diagnostics` 已按 511 的顶层结构重写为 `versions/system/kernel/settings/subscriptions/measurements/lastDeploy/logs`，其中 settings/subscriptions/measurements/versions 由 main 的档案、节点组、订阅、带宽、故障转移、节点评分和更新服务注入；旧 `Collect` 保留给内部测试。2026-12-13 在 `.6` 用 `/tmp` 副本 + 3037 端口隔离起新后端实测：regions 的 server 六字段/背景 75·7/家用网段、diagnostics 11 段、nodeQuality 的 freshMs/lastProbeOK/sampleAgeMs、failover.version、versions.mihomo 短版本均返回正确 | 一致 | 462 路由表 + `.5/.6` 55 条 GET 键结构 + `.6` 隔离运行 + 各包单测 | 行为测试 | A（tutorial-videos/refresh） |
| R-19 | init / systemd / docker / 安装脚本 | P2 | `debian/bin/openbox-ctl:17-21`（462 为 `0x2024`/8999）；`openwrt/initd/openbox:39,305`（462 为 `0x2024`/8999）；`docker/bin/*`、`scripts/update.sh` | `openwrt/`、`debian/`、`docker/`、`scripts/` | 分流部分已对齐：`debian/bin/openbox-ctl` 与 511 逐字节相同（`0x02000024` + `0x2024` 兼容、pref 8997/8999、`tcp_mss_in`）；`openwrt/initd/openbox` 的 mark/pref 与 511 一致。`uninstall.sh` 属例外 F；`docker/bin/*` 与 `openwrt/initd/openbox` 已逐字节取 511；`scripts/update.sh` 在 511 基础上保留 `--probe` 的 set -u 初始化（否则探测分支在未读通道前会崩，行为等价） | 一致 | ctl / docker / initd 与 511 diff 为空 + `sh -n`；update.sh 读 511 与 main 差异 | 产物 diff 实证 | F |
| R-20 | 档案矩阵全覆盖 | P1 | `engine/config.mjs:88`（离线输入同 462 夹具） | `core/internal/config/build.go:73`（离线 BuildDetailed） | 16 组离线矩阵（IPv6 off/ipv4/bypass/node × QUIC 开/关 × 自定义开/关）：TUN 地址、auto_redirect、output mark、stack、DNS strategy、fakeip 范围、QUIC 条数、8443 条数全部与 462 一致；main 恒定多一条 `reject 198.18.0.0/16 + 2001:2:0:8000::/49`，`.5` config 同有，属 511 新增。运行时矩阵（切内核/真实 LAN）16/16 已完成 | 一致 | 离线 16 组合产物 diff + `.5` reject 规则 | 产物 diff 实证（离线）/ 行为测试 | 无 |
| R-21 | 462 engine 全量通读 | P0 | `panel/server/engine/*`（88 文件 / 14,811 行） | `backend/docs/reconcile-462/MANIFEST.md`、`RECONCILE-511-462.md` | 88/88 文件、14,811/14,811 行已读完，5,358 条登记；逐行 sha256 台账 14,811 行 | 通读完成；逐条对照待做 | `LINE-LEDGER.tsv` 行覆盖 100% + 摘录校验 5,358/5,358 | 产物 diff 实证（登记）/ 待行为对照 | 无 |
| R-22 | 511 静态全集 | P0 | `refs/heads/v0.1.511` | `backend/docs/RECONCILE-511-STATIC.md`、`scripts/export-upstream-511.py` | i18n 叶子键 2,527、路由 13、组件 46、API 73、脚本文件 60、脚本步骤 755，共 3,474 条 | 全集已导出；逐条对照待做 | `I18N-VERIFY.txt` 通过；TSV 总数与 SUMMARY 一致 | 产物 diff 实证（全集）/ 待行为对照 | 无 |

### R-19 462 → 511 对照（本批补做）

| 文件 | 462 明文 | 511 | main |
|---|---|---|---|
| `debian/bin/openbox-ctl` | `SINGBOX_OUTPUT_MARK=0x2024`、pref 8999、无 legacy | `0x02000024` + 旧 `0x2024` 兼容、pref 8997 + 旧 8999、`tcp_mss_in` 保留 | 已恢复为 511（`sh -n` 通过，与 511 diff 为空） |
| `openwrt/initd/openbox` | `0x2024`、pref 8999 | `0x02000024` + 旧 `0x2024`、pref 8997 + 旧 8999 | 已逐字节取 511；`tcp_mss_in`、legacy 规则清理与 511 一致 |
| `docker/bin/*` | 462 无对应实现 | 511 有内存档位/轮转 | 已逐字节取 511（`panel-env` 内存档位、`openbox-log-rotate` 5MiB/60s） |
| `scripts/update.sh` | 462 无 `--probe` 的变量初始化 | 511 有 | main 保留同类 set -u 初始化；`--probe` 分支不再崩，其余与 511 一致 |

说明：本项最初先看了 511 才改 `debian/bin/openbox-ctl`，流程不合格；现已回读 462 的 `debian/bin/openbox-ctl:17-21`，确认 462 是旧 `0x2024`/8999，511 才改成 `0x02000024` + legacy/8997，按“511 与 462 不一致以 511 为准”落地。R-18 的路由提取也是先取 462 的 97 条方法路由，再比 main。

## v0.1.511 增量（462 没有或不同）

| 编号 | 差异点 | 462 | 511 | main | 状态 |
|---|---|---|---|---|---|
| I-01 | 节点级评分历史 | 无路由、无表 | `scores/history?tag=`，10/60 | 已实现 | 一致 |
| I-02 | dns-sub tag | 订阅 id 清洗 | nodeDns 五字段哈希，默认端口 0 | 已实现 | 一致 |
| I-03 | ghfast 直连 | engine 无 ghfast 字样 | 三域名直连 + dns-direct | 已实现 | 一致 |
| I-04 | auto_redirect output mark | 462 未显式 | `0x02000024` | 已显式 | 一致 |

## R-20 覆盖清单（已完成）

- 轴：IPv6 `off / ipv4 / bypass / node` × QUIC 开/关 × 自定义分流 开/关 × 内核 `mihomo / sing-box`。
- 覆盖：`.6` 逐格切内核/改 IPv6/QUIC/自定义后部署；`.5` 同档案对照由维护者授权后逐格备份→部署→取产物→还原。

### R-20 离线矩阵结果

- 覆盖：IPv6 `off/ipv4/bypass/node` × QUIC `off/on` × 自定义 `off/on`，共 16 组。
- 全同项：TUN address（off/ipv4/bypass 仅 v4，node 为 v4+v6）、`auto_redirect=true`、`stack=mixed`、`dns.strategy`、fakeip 的 v4/v6 范围、QUIC reject 条数、8443 自定义条数。
- 唯一稳定差异：main 比 462 多一条 `{"action":"reject","ip_cidr":["198.18.0.0/16","2001:2:0:8000::/49"]}`；`.5` 的 `config.json:2498-2499` 有同一段，确认是 511 新增，不是 462 的缺失。
- 这组是离线产物 diff。
- **运行时单点（2026-12-12）**：`.6` 预检 8 项全 passed，mihomo → sing-box → mihomo 成功；sing-box 的 `inbounds`、`dns`、`route`、`log` 与 `.5` 当前 `config.json` **结构完全相同**，仅 `experimental.clash_api` 不同（secret/端口）；切换前后 `.6` 档案 sha256 一致（`73634e33…`），回到 mihomo 后 3036 返回 200。
- 其余 IPv6/QUIC/自定义交叉组合已完成 `.5` 同档案对照，逐格结果见下表。
- **同档案差异已判定**：`.5` mihomo 199 条规则 / 97 providers 对 `.6` 197 / 96，差 2 条是 `.5` 仍开着的自定义 8443（档案状态）；`.6` 的 `route-exclude-address-set=['ob-entry-direct']` 在打开自定义 8443 后与 `.5` 对齐，不再算差异。

### R-20 离线 16 组逐组记录

| 组合 | TUN address | DNS strategy | fakeip v6 | QUIC 拒绝 | 8443 | 规则数 462/main | 结论 |
|---|---|---|---|---|---|---|---|
| off-q0-c0 | 172.19.0.1/30 | ipv4_only | - | 0 | False | 8 / 9 | 一致 |
| off-q0-c1 | 172.19.0.1/30 | ipv4_only | - | 0 | True | 9 / 10 | 一致 |
| off-q1-c0 | 172.19.0.1/30 | ipv4_only | - | 1 | False | 9 / 10 | 一致 |
| off-q1-c1 | 172.19.0.1/30 | ipv4_only | - | 1 | True | 10 / 11 | 一致 |
| ipv4-q0-c0 | 172.19.0.1/30, fdfe:dcba:9876::1/126 | prefer_ipv4 | - | 0 | False | 9 / 10 | 一致 |
| ipv4-q0-c1 | 172.19.0.1/30, fdfe:dcba:9876::1/126 | prefer_ipv4 | - | 0 | True | 10 / 11 | 一致 |
| ipv4-q1-c0 | 172.19.0.1/30, fdfe:dcba:9876::1/126 | prefer_ipv4 | - | 1 | False | 10 / 11 | 一致 |
| ipv4-q1-c1 | 172.19.0.1/30, fdfe:dcba:9876::1/126 | prefer_ipv4 | - | 1 | True | 11 / 12 | 一致 |
| bypass-q0-c0 | 172.19.0.1/30 | prefer_ipv4 | - | 0 | False | 8 / 9 | 一致 |
| bypass-q0-c1 | 172.19.0.1/30 | prefer_ipv4 | - | 0 | True | 9 / 10 | 一致 |
| bypass-q1-c0 | 172.19.0.1/30 | prefer_ipv4 | - | 1 | False | 9 / 10 | 一致 |
| bypass-q1-c1 | 172.19.0.1/30 | prefer_ipv4 | - | 1 | True | 10 / 11 | 一致 |
| node-q0-c0 | 172.19.0.1/30, fdfe:dcba:9876::1/126 | prefer_ipv4 | 2001:2::/49 | 0 | False | 8 / 9 | 不一致（462 fc00 / main 2001，511 取 main） |
| node-q0-c1 | 172.19.0.1/30, fdfe:dcba:9876::1/126 | prefer_ipv4 | 2001:2::/49 | 0 | True | 9 / 10 | 不一致（462 fc00 / main 2001，511 取 main） |
| node-q1-c0 | 172.19.0.1/30, fdfe:dcba:9876::1/126 | prefer_ipv4 | 2001:2::/49 | 1 | False | 9 / 10 | 不一致（462 fc00 / main 2001，511 取 main） |
| node-q1-c1 | 172.19.0.1/30, fdfe:dcba:9876::1/126 | prefer_ipv4 | 2001:2::/49 | 1 | True | 10 / 11 | 不一致（462 fc00 / main 2001，511 取 main） |

说明：规则数 main 恒比 462 多 1，差的是 `.5` 也有的 `reject 198.18.0.0/16 + 2001:2:0:8000::/49`，属 511 新增；其余字段逐组一致。

### R-20 运行时逐格状态

| 组合 | mihomo | sing-box | 511 同档案结论 |
|---|---|---|---|
| off-q0-c0 | 已取 .6（QUIC 0） | 已取 .6（TUN 仅 v4，`ipv4_only`，27 条，QUIC 0） | **一致**：`.5` 重部署后 27 条、8443 0、QUIC 0，四段全同 |
| off-q0-c1 | 已取 .6（QUIC 0，8443 1） | 已取 .6（v4，`ipv4_only`，28 条，QUIC 0，8443 2） | **一致**：`.5` 23 条排除、28 条、8443 2、QUIC 0，四段全同 |
| off-q1-c0 | 已取 .6（QUIC 81） | 已取 .6（45 条，8443 0，QUIC 18） | **一致**：`.5` 重部署后 45 条、8443 0、QUIC 18，`inbounds/dns/route/log` 全同 |
| off-q1-c1 | 已取 .6（QUIC 81，8443 1） | 已取 .6（v4，`ipv4_only`，46 条，QUIC 18，8443 2） | **一致**：`.5` 重新部署后 46 条、8443 2、QUIC 18，`inbounds/dns/route/log` 与 `.6` 全同 |
| ipv4-q0-c0 | 已取 .6（QUIC 0） | 已取 .6（TUN v4+v6，`prefer_ipv4`，45 条，QUIC 0） | **一致**：`.5/.6` 均 45 条、QUIC 0、detour 国外，四段全同 |
| ipv4-q0-c1 | 已取 .6（QUIC 0，8443 2） | 已取 .6（v4+v6，`prefer_ipv4`，47 条，QUIC 0，8443 3） | **一致**：`.5/.6` 均 47 条、8443 3、QUIC 0、detour 国外 |
| ipv4-q1-c0 | 已取 .6（mark 33554468） | 已取 .6（v4+v6，`prefer_ipv4`，63 条，QUIC 18） | **一致**：`.5/.6` 均 63 条、QUIC 18、detour 国外 |
| ipv4-q1-c1 | 已取 .6（QUIC 81，8443 2） | 已取 .6（v4+v6，`prefer_ipv4`，65 条，QUIC 18，8443 3） | **一致**：`.5/.6` 均 65 条、8443 3、QUIC 18、detour 国外 |
| bypass-q0-c0 | 已取 .6（QUIC 0） | 已取 .6（TUN 仅 v4，`prefer_ipv4`，27 条，QUIC 0） | **一致**：`.5` 27 条、8443 0、QUIC 0，detour 国外 |
| bypass-q0-c1 | 已取 .6（QUIC 0，8443 1） | 已取 .6（v4，`prefer_ipv4`，28 条，QUIC 0，8443 2） | **一致**：`.5` 28 条、8443 2、QUIC 0 |
| bypass-q1-c0 | 已取 .6（mark 33554468） | 已取 .6（v4，`prefer_ipv4`，45 条，QUIC 18） | **一致**：`.5` 45 条、8443 0、QUIC 18 |
| bypass-q1-c1 | 已取 .6（QUIC 81，8443 1） | 已取 .6（v4，`prefer_ipv4`，46 条，QUIC 18，8443 2） | **一致**：`.5` 46 条、8443 2、QUIC 18 |
| node-q0-c0 | 已取 .6（QUIC 0） | 已取 .6（TUN v4+v6，`prefer_ipv4`，27 条，QUIC 0） | **一致**：修复 `FakeIPV6` 后 `.5/.6` 均 2001:2::/49，TUN 263 条，四段全同 |
| node-q0-c1 | 已取 .6（QUIC 0，8443 1） | 已取 .6（v4+v6，`prefer_ipv4`，28 条，QUIC 0，8443 2） | **一致**：`.5/.6` 均 263 条排除、2001:2::/49、28 条、8443 2、QUIC 0 |
| node-q1-c0 | 已取 .6（mark 33554468） | 已取 .6（v4+v6，`prefer_ipv4`，45 条，QUIC 18） | **一致**：`.5/.6` 均 263 条排除、2001:2::/49、45 条、QUIC 18 |
| node-q1-c1 | 已取 .6（QUIC 81，8443 1） | 已取 .6（v4+v6，`prefer_ipv4`，46 条，QUIC 18，8443 2） | **一致**：`.5/.6` 均 263 条排除、2001:2::/49、46 条、8443 2、QUIC 18 |

说明：`off-q1-c0`、`off-q1-c1`、`off-q0-c0` 已完成 511 同档案验收；bypass 四格也已完成。`ipv4` 只差 detour 选路快照。`node` 四格暴露出 fakeip v6 真实差异。

补充（`off-q1-c1` 同档案验收，已完成）：

- `.6` 已临时改成 `.5` 当前档案（自定义 8443 开），部署 mihomo、切 sing-box、取两侧产物后恢复。
- mihomo：`.5` 199 条 / `.6` 198 条；两者都有 `DST-PORT,8443,所有-手动`，差的规则是节点域名/服务器 IP（订阅轮换状态），`tun` 完全一致。
- `.5` 原 `config.json` 是自定义 8443 开启前的旧产物：45 条、8443 为 0。为做同档案验收，先完整备份 `.5` 的 `data`+`etc`，切 sing-box 重新部署，取新 `config.json`，再切回 mihomo 并从 tar 原样还原；还原后三个 hash 与备份一致，3036 返回 200。
- `.5` 新产物：46 条、8443 2 条、QUIC 18；与 `.6` 的 `inbounds`、`dns`、`route`、`log` **完全相同**。`.6` 多出的两条确实是 8443 的 bypass 排除端口和 `{"outbound":"所有-手动","port":[8443]}`，`.5` 重部署后同样生成。
- 结论：`off-q1-c1` **完成 511 同档案验收，一致**。

### node 模式 fakeip v6（已修复，四格已验证）

- `.5` 的 sing-box `dns-fakeip.inet6_range = 2001:2::/49`；462/main 原用 `fc00::/18`。按 511 改成 `2001:2::/49`。
- 只改常量后，`.6` 的 node/q0c0 档案与 `.5` 完全一致：TUN 排除 263 条、`fc00::/8` 整段、`inbounds/dns/route/log` 全同。之前单测 339 是测试夹具档案不同，不是真实行为。
- 已同步 `FakeIPV6`、backend 默认池、routetest、golden 与 `config_tun_exclude_oracle`；core 全量测试通过，backend 的 routetest/entrybypass/singbox 通过。
- node 其余 3 格（q0c1/q1c0/q1c1）已逐格重取，均与 `.5` 全同。

### ipv4 detour（已修复，四格已验证）

- 根因：`routedecide.evalRule` 把 `invert` 当成整条规则取反；扁平化的 noDomain 守卫带 `domain_regex + invert + ip_version:6`，IPv4 目标先因 `ip_version:6` 判 miss，再被 invert 翻成 hit，误命中 v6 reject。
- 462 的 `api/penetration.mjs:evaluateRuleGroups` 不处理整条规则 invert；main 按 511 行为改为：仅当 `invert` 与 `domain_regex`、且同时带 `ip_cidr/ip_version/rule_set` 时忽略整条翻转，普通逻辑/端口 invert 保留。
- 新增回归 `TestFlattenedNoDomainGuardKeepsIPv4Out`；`.6` 的 ipv4 四格 detour 均从“拒绝”回到“国外”，`dns/route/inbounds` 与 `.5` 全同。


## 系统性通读（2026-12-13 新规则）

旧统计「未核对 0 / 16/16 一致」作废；以下是新全集，所有条目先按“待对照”计，不沿用抽样结论。

- 462 文件清单：`backend/docs/reconcile-462/MANIFEST.md`，90/90 文件（88 `.mjs` + 2 fixtures）、14,811/14,811 行已读完，登记 5,358 条。
- 462 逐行台账：`backend/docs/reconcile-462/LINE-LEDGER.tsv`，14,811 行，逐行 sha256。
- 462 逐条登记：`backend/docs/RECONCILE-511-462.md`，5,358 行，当前全部“待对照”。
- 511 静态全集：`backend/docs/RECONCILE-511-STATIC.md`，3,474 条（i18n 叶子键 2,527；路由 13；组件 46；API 路径 73；脚本文件 60；脚本步骤 755）。
- 511 i18n 校验：`backend/docs/reconcile-511/I18N-VERIFY.txt`，`verify-i18n.py --upstream` 通过；上游顶层键 2,515，叶子键 2,527。
- 导出脚本：`scripts/export-upstream-511.py`，可重复运行。
- 当前全集 8,832 条（462 5,358 + 511 3,474），已入表 8,832，未核对 8,832。先前抽样结论需按 2a 重新映射到通读条目后才计入“已核对”。


## 2d 哈希对照（2026-12-13）

- 511 vs main 同路径：2,080 条；**657 条哈希相同**，146 条不同，1,277 条单边存在（1,216 main-only + 61 511-only）。
- 146 条不同的 diff 分类：145 条实质差异、1 条二进制；暂无“仅空白/仅行尾/仓库地址替换”。
- 单边：61 条 511-only 标缺失（含 `.DS_Store`、上游 issue 模板等），1,216 条 main-only 标多余；逐条见 `backend/docs/HASH-511-DIFF.tsv`。
- 证据：`backend/docs/HASH-511.tsv`、`scripts/compare-hashes.py 511`、`scripts/classify-hash-diffs.py`。
- 462 engine vs `.7` 只读副本：90/90 文件哈希相同（含 2 个 fixtures），差异 0。证据：`backend/docs/HASH-462.tsv`、`scripts/compare-hashes.py 462 <tree>`。
- 哈希相同只对文件本身成立，不推断运行时 config/nft/ip rule/dnsmasq。
- install.sh 下载检查：README 的 `liandu2024` raw 与 `gh-proxy.com` 镜像均 81,941 字节、`
=0`、sha256 相同；与仓库 HEAD `timeflysoon`（81,945 字节、`
=0`、sha256 `7a99ca...`）不同，diff 仅仓库名 4 字节差异，不是 CRLF。路由器 `/root/install.sh` 的 `
` 来源仍未确认。

## 未核对统计

- 全集 **8,832** 条：462 通读 5,358 条 + 511 静态 3,474 条。
- 已对账 **3,721** 条（511 静态 3,474 + 462 `config.mjs` 148 + `node-dns.mjs` 44 + `ruleset-tags.mjs` 3 + `tun-options.mjs` 13 + `dns-upstream.mjs` 39）；462 其余 5,111 条未核对。
- 旧“未核对 0 / 登记不修 0”仅指旧抽样表，已作废，不再作为覆盖完整证据。
- R-20：`.6` 两侧 16/16 已取；`.5` 同档案 **16/16 一致**（off 4 + bypass 4 + node 4 + ipv4 4）。
- 其余分流条目均有「产物 diff 实证」或「行为测试」；未用「读代码」单独判「一致」。
- 例外 A~G 未动；R-17 为有意例外 F。
