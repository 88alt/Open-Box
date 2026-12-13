# v0.1.462 通读逐条登记（全集）
每一行对应一个 462 登记条目；main/511 对照列在后续批次填写。未填对照的条目统计为“未核对”。
| 编号 | 462 文件:行 | 类型 | 符号 / 说明 | main 位置 | 511 行为 | 状态 |
|---:|---|---|---|---|---|---|
| 1 | `anytls.test.mjs:1` | import | assert — 从 node:assert/strict 导入 assert |  |  | 待对照 |
| 2 | `anytls.test.mjs:2` | import | test — 从 node:test 导入 test |  |  | 待对照 |
| 3 | `anytls.test.mjs:3` | import | parseShareLink — 从 ./sharelink.mjs 导入分享链接解析 |  |  | 待对照 |
| 4 | `anytls.test.mjs:4` | import | parseClashProxies — 从 ./clash.mjs 导入 Clash YAML 节点解析 |  |  | 待对照 |
| 5 | `anytls.test.mjs:5` | import | parseSingboxOutbounds — 从 ./singbox-in.mjs 导入 sing-box JSON 出站解析 |  |  | 待对照 |
| 6 | `anytls.test.mjs:6` | import | parseSubscription — 从 ./subscription.mjs 导入订阅解析 |  |  | 待对照 |
| 7 | `anytls.test.mjs:7` | import | emitOutbound — 从 ./emit-outbound.mjs 导入出站生成 |  |  | 待对照 |
| 8 | `anytls.test.mjs:12` | constant | SHARELINK — 测试样本:anytls:// 分享链接(insecure=1、sni=buylite.music.apple.com、端口 23130) |  |  | 待对照 |
| 9 | `anytls.test.mjs:15` | constant | CLASH_YAML — 测试样本:Clash YAML,type anytls + skip-cert-verify + client-fingerprint |  |  | 待对照 |
| 10 | `anytls.test.mjs:28` | constant | SINGBOX_JSON — 测试样本:sing-box JSON,anytls 出站带 tls.utls |  |  | 待对照 |
| 11 | `anytls.test.mjs:47` | test | 分享链接:anytls:// 能解析出节点,且带上 sni 与 insecure — parseShareLink(SHARELINK) 断言 type/server/port/password/tls.enabled/server_name/insecure |  |  | 待对照 |
| 12 | `anytls.test.mjs:48` | command | parseShareLink(SHARELINK) — 调用被测解析函数 |  |  | 待对照 |
| 13 | `anytls.test.mjs:49` | branch | assert.ok(node) — anytls 链接不得返回 null |  |  | 待对照 |
| 14 | `anytls.test.mjs:56` | branch | assert tls.enabled — anytls 强制 TLS,tls.enabled 必须为 true |  |  | 待对照 |
| 15 | `anytls.test.mjs:57` | branch | assert tls.server_name — 必须采集 sni |  |  | 待对照 |
| 16 | `anytls.test.mjs:58` | branch | assert tls.insecure — 必须采集 insecure |  |  | 待对照 |
| 17 | `anytls.test.mjs:61` | test | Clash:type: anytls 能解析,skip-cert-verify / client-fingerprint 都带过去 — parseClashProxies(CLASH_YAML) 断言 skipped 0、1 个节点、tls / utls 字段 |  |  | 待对照 |
| 18 | `anytls.test.mjs:62` | command | parseClashProxies(CLASH_YAML) — 调用 Clash 解析 |  |  | 待对照 |
| 19 | `anytls.test.mjs:63` | branch | assert skipped.length === 0 — anytls 不应被跳过 |  |  | 待对照 |
| 20 | `anytls.test.mjs:68` | branch | assert utls — utls { enabled:true, fingerprint:'chrome' } |  |  | 待对照 |
| 21 | `anytls.test.mjs:71` | test | sing-box JSON:anytls outbound 不再被当成不支持的类型跳过 — parseSingboxOutbounds(SINGBOX_JSON) 断言 skipped 0、1 个 anytls 节点 |  |  | 待对照 |
| 22 | `anytls.test.mjs:72` | command | parseSingboxOutbounds(SINGBOX_JSON) — 调用 sing-box JSON 解析 |  |  | 待对照 |
| 23 | `anytls.test.mjs:73` | branch | assert skipped.length === 0 — anytls 类型应被支持 |  |  | 待对照 |
| 24 | `anytls.test.mjs:78` | test | 整段 base64 的 anytls 分享链接订阅能被识别（不再是 unknown） — parseSubscription(base64(SHARELINK)) 断言 format sharelink 与节点类型 |  |  | 待对照 |
| 25 | `anytls.test.mjs:79` | command | parseSubscription(buffer→base64) — 把 SHARELINK 转 base64 后交给订阅解析 |  |  | 待对照 |
| 26 | `anytls.test.mjs:80` | branch | assert format === 'sharelink' — 订阅格式识别为分享链接 |  |  | 待对照 |
| 27 | `anytls.test.mjs:85` | test | 生成的 anytls 出站形状与 sing-box 1.13.14 一致 — emitOutbound(parseShareLink(...)) 断言 type/tag/server/port/password/tls |  |  | 待对照 |
| 28 | `anytls.test.mjs:86` | command | parseShareLink(SHARELINK) — 先解析出节点 |  |  | 待对照 |
| 29 | `anytls.test.mjs:87` | command | emitOutbound({...node, tag:'anytls-out'}) — 生成出站对象 |  |  | 待对照 |
| 30 | `anytls.test.mjs:88` | branch | assert out.type === 'anytls' — 出站类型保持 anytls |  |  | 待对照 |
| 31 | `anytls.test.mjs:93` | branch | assert out.tls.enabled — 出站必须带 tls 且启用 |  |  | 待对照 |
| 32 | `anytls.test.mjs:94` | branch | assert out.tls.server_name — 出站 tls.server_name 保持 sni |  |  | 待对照 |
| 33 | `chain-proxy.mjs:12` | import | parseSubscription — 从 ./subscription.mjs 导入订阅 / 节点内容解析 |  |  | 待对照 |
| 34 | `chain-proxy.mjs:13` | import | parseHttpProxyLink — 从 ./sharelink.mjs 导入 HTTP 代理链接解析 |  |  | 待对照 |
| 35 | `chain-proxy.mjs:14` | import | emitUserGroups,builtinTags — 从 ./user-groups.mjs 导入节点组生成与内置 tag 提取(用于环检测) |  |  | 待对照 |
| 36 | `chain-proxy.mjs:16` | export | CHAIN_SUBSCRIPTION_ID — 导出 'chain-proxy':链式节点归属的订阅 id |  |  | 待对照 |
| 37 | `chain-proxy.mjs:17` | export | CHAIN_SOURCE_LABEL — 导出 '链式代理':来源标签 |  |  | 待对照 |
| 38 | `chain-proxy.mjs:18` | constant | ID_RE — id 校验正则 /^[A-Za-z0-9_-]{1,40}$/ |  |  | 待对照 |
| 39 | `chain-proxy.mjs:19` | function | isPlainObject — 非 null、非数组的对象判断 |  |  | 待对照 |
| 40 | `chain-proxy.mjs:25` | constant | HOST_RE — 主机名正则(域名或 [IPv6]) |  |  | 待对照 |
| 41 | `chain-proxy.mjs:26` | constant | PORT_RE — 端口正则 1-5 位数字 |  |  | 待对照 |
| 42 | `chain-proxy.mjs:27` | export | residentialToShareLink — 导出函数:住宅代理纯文本账号 → http:// 形式链接,不是这种写法返回空串 |  |  | 待对照 |
| 43 | `chain-proxy.mjs:28` | default | residentialToShareLink 排除 — 含空白或 '://' 的一律不改写 |  |  | 待对照 |
| 44 | `chain-proxy.mjs:30` | branch | at = lastIndexOf('@') — 有 '@' 走 user:pass@host:port 形态 |  |  | 待对照 |
| 45 | `chain-proxy.mjs:31` | branch | at > 0 — 拆凭据与 host:port |  |  | 待对照 |
| 46 | `chain-proxy.mjs:34` | default | colon 校验 — host:port 里找不到冒号返回空串 |  |  | 待对照 |
| 47 | `chain-proxy.mjs:37` | default | 格式校验 — host / port / 凭据分隔符不合法返回空串 |  |  | 待对照 |
| 48 | `chain-proxy.mjs:38` | default | 返回 http 链接 — 用户名与密码各 encodeURIComponent,密码里的冒号保留 |  |  | 待对照 |
| 49 | `chain-proxy.mjs:40` | constant | parts — 按冒号切分 host:port:user:pass 形态 |  |  | 待对照 |
| 50 | `chain-proxy.mjs:41` | branch | 两段 host:port — 无凭据 → http://host:port |  |  | 待对照 |
| 51 | `chain-proxy.mjs:42` | branch | 四段以上 — host:port:user:pass(密码可含冒号) |  |  | 待对照 |
| 52 | `chain-proxy.mjs:45` | default | residentialToShareLink — 都不匹配返回空串 |  |  | 待对照 |
| 53 | `chain-proxy.mjs:48` | export | parseChainNode — 导出函数:一条链式节点内容 → { node } 或 { error }(只允许一个节点) |  |  | 待对照 |
| 54 | `chain-proxy.mjs:49` | constant | text — 输入去空白 |  |  | 待对照 |
| 55 | `chain-proxy.mjs:50` | default | 空内容 — 返回 error '节点内容不能为空' |  |  | 待对照 |
| 56 | `chain-proxy.mjs:52` | default | httpText — 优先用住宅代理改写结果,否则原文本 |  |  | 待对照 |
| 57 | `chain-proxy.mjs:53` | branch | http(s) 分支 — 是 http(s) 链接且无空白时按 HTTP 代理解析 |  |  | 待对照 |
| 58 | `chain-proxy.mjs:55` | branch | parseHttpProxyLink 异常 — catch 后返回解析失败原因 |  |  | 待对照 |
| 59 | `chain-proxy.mjs:56` | default | http 解析结果 — 有节点返回 { node },否则返回格式错误文案 |  |  | 待对照 |
| 60 | `chain-proxy.mjs:58` | constant | parsed — parseSubscription(text) 的结果 |  |  | 待对照 |
| 61 | `chain-proxy.mjs:61` | branch | parseSubscription 异常 — catch 返回解析失败原因 |  |  | 待对照 |
| 62 | `chain-proxy.mjs:64` | branch | 过滤 wireguard — wireguard 是 endpoint 不是出站,剔除 |  |  | 待对照 |
| 63 | `chain-proxy.mjs:65` | branch | 无可用节点 — 返回错误并附跳过原因与支持的格式说明 |  |  | 待对照 |
| 64 | `chain-proxy.mjs:69` | branch | nodes.length > 1 — 多于一个节点报错(一条链式代理只能一个节点) |  |  | 待对照 |
| 65 | `chain-proxy.mjs:70` | default | parseChainNode 成功 — 返回 { node: nodes[0] } |  |  | 待对照 |
| 66 | `chain-proxy.mjs:74` | export | validateChainProxies — 导出函数:chainProxies 形状校验,合法返回空串 |  |  | 待对照 |
| 67 | `chain-proxy.mjs:75` | branch | 非数组 — 返回 'chainProxies must be an array' |  |  | 待对照 |
| 68 | `chain-proxy.mjs:76` | branch | 超过 64 条 — 返回条数上限错误 |  |  | 待对照 |
| 69 | `chain-proxy.mjs:79` | branch | entries 循环 — 逐条校验 |  |  | 待对照 |
| 70 | `chain-proxy.mjs:80` | branch | 非对象 — 返回 entries must be objects |  |  | 待对照 |
| 71 | `chain-proxy.mjs:81` | branch | id 非法 — 不符合 ID_RE 报错 |  |  | 待对照 |
| 72 | `chain-proxy.mjs:82` | branch | id 重复 — 报重复 id |  |  | 待对照 |
| 73 | `chain-proxy.mjs:84` | branch | enabled 类型 — 存在时必须布尔 |  |  | 待对照 |
| 74 | `chain-proxy.mjs:85` | branch | name 校验 — 非空字符串且 ≤64 字 |  |  | 待对照 |
| 75 | `chain-proxy.mjs:87` | branch | name 重复 — 报名称重复 |  |  | 待对照 |
| 76 | `chain-proxy.mjs:89` | branch | upstream 必填 — 必须是非空字符串 |  |  | 待对照 |
| 77 | `chain-proxy.mjs:90` | branch | 上游指向自己 — 报错 |  |  | 待对照 |
| 78 | `chain-proxy.mjs:91` | branch | link 校验 — 必须是字符串且 ≤16384 |  |  | 待对照 |
| 79 | `chain-proxy.mjs:93` | branch | 节点内容解析失败 — parseChainNode 有 error 时把原因拼进文案 |  |  | 待对照 |
| 80 | `chain-proxy.mjs:95` | default | validateChainProxies 通过 — 返回空串 |  |  | 待对照 |
| 81 | `chain-proxy.mjs:99` | export | normalizeChainProxies — 导出函数:存库前整理(去空白、补 enabled、按 link 重算摘要) |  |  | 待对照 |
| 82 | `chain-proxy.mjs:100` | branch | parsed — 按 link 重新解析,不信客户端传来的 node |  |  | 待对照 |
| 83 | `chain-proxy.mjs:101` | constant | out — id / enabled(缺省 true)/ name / link / upstream 去空白 |  |  | 待对照 |
| 84 | `chain-proxy.mjs:102` | branch | parsed.node — 解析成功才写 node 摘要 { type, server, port } |  |  | 待对照 |
| 85 | `chain-proxy.mjs:107` | export | chainNodes — 导出函数:启用着、解析得出的链式节点(未核对上游与环),tag 用用户起的名字 |  |  | 待对照 |
| 86 | `chain-proxy.mjs:108` | constant | out — 结果列表 |  |  | 待对照 |
| 87 | `chain-proxy.mjs:109` | branch | chainProxies 循环 — 非数组按空数组 |  |  | 待对照 |
| 88 | `chain-proxy.mjs:110` | branch | 停用 / 非对象 — 跳过 |  |  | 待对照 |
| 89 | `chain-proxy.mjs:113` | branch | name / upstream 为空 — 跳过 |  |  | 待对照 |
| 90 | `chain-proxy.mjs:114` | branch | parseChainNode — 解析失败跳过 |  |  | 待对照 |
| 91 | `chain-proxy.mjs:116` | command | out.push — 带 tag / originalTag / chain / chainId / detour / subscriptionId 的节点 |  |  | 待对照 |
| 92 | `chain-proxy.mjs:127` | export | resolveChainNodes — 导出函数:进内核前核对(detour 悬空 → 去掉,成环 → 去掉),循环到稳定为止 |  |  | 待对照 |
| 93 | `chain-proxy.mjs:128` | constant | candidates — 初始候选 = chainNodes({ chainProxies }) |  |  | 待对照 |
| 94 | `chain-proxy.mjs:129` | constant | skipped — 被剔除的条目及原因 |  |  | 待对照 |
| 95 | `chain-proxy.mjs:130` | function | drop — 记录 { id, name, reason, upstream } |  |  | 待对照 |
| 96 | `chain-proxy.mjs:131` | function | builtin — builtinTags(userGroups):内置直连 / 拒绝 tag |  |  | 待对照 |
| 97 | `chain-proxy.mjs:132` | constant | baseTags — 已被占用的 tag:节点、节点组、内置直连拒绝、reservedTags |  |  | 待对照 |
| 98 | `chain-proxy.mjs:133` | branch | 重名过滤 — 与 baseTags 重名的链式节点剔除(reason 'duplicate') |  |  | 待对照 |
| 99 | `chain-proxy.mjs:137` | constant | maxRounds — 循环上界在开始前定死(candidates.length + 1),避免名单变短导致漏剔 |  |  | 待对照 |
| 100 | `chain-proxy.mjs:138` | branch | 轮次循环 — 每轮至少剔掉一个坏条目 |  |  | 待对照 |
| 101 | `chain-proxy.mjs:139` | constant | all — 普通节点 + 当前候选链式节点 |  |  | 待对照 |
| 102 | `chain-proxy.mjs:140` | function | emitUserGroups — 用全部节点生成节点组,拿组内引用关系图 |  |  | 待对照 |
| 103 | `chain-proxy.mjs:141` | constant | edges — tag → 引用列表 的边表 |  |  | 待对照 |
| 104 | `chain-proxy.mjs:142` | branch | 节点组边 — 组出站的 outbounds 记为边 |  |  | 待对照 |
| 105 | `chain-proxy.mjs:143` | branch | 链式节点边 — 链式节点 detour 记为边 |  |  | 待对照 |
| 106 | `chain-proxy.mjs:144` | branch | nodeTags — 可选作上游的节点 tag(排除 wireguard) |  |  | 待对照 |
| 107 | `chain-proxy.mjs:145` | branch | groupTags — 可选作上游的节点组 tag |  |  | 待对照 |
| 108 | `chain-proxy.mjs:146` | function | reaches — 深度优先判断 from 是否能走到 target(带 seen 防环) |  |  | 待对照 |
| 109 | `chain-proxy.mjs:155` | function | bad — 本轮找出的第一个坏条目 |  |  | 待对照 |
| 110 | `chain-proxy.mjs:156` | branch | okUpstream — 上游不能是自己 / 内置直连 / 内置拒绝,且必须是存在的节点或节点组 |  |  | 待对照 |
| 111 | `chain-proxy.mjs:157` | branch | 上游不合法 — 剔除并记 reason 'upstream' |  |  | 待对照 |
| 112 | `chain-proxy.mjs:158` | branch | 成环 — 剔除并记 reason 'cycle' |  |  | 待对照 |
| 113 | `chain-proxy.mjs:161` | branch | bad 为空 — 本轮没有坏条目,结束循环 |  |  | 待对照 |
| 114 | `chain-proxy.mjs:162` | command | candidates.filter — 去掉本轮坏条目继续 |  |  | 待对照 |
| 115 | `chain-proxy.mjs:164` | default | resolveChainNodes 返回 — { nodes: candidates, skipped } |  |  | 待对照 |
| 116 | `chain-proxy.test.mjs:1` | import | assert — 从 node:assert/strict 导入 assert |  |  | 待对照 |
| 117 | `chain-proxy.test.mjs:2` | import | test — 从 node:test 导入 test |  |  | 待对照 |
| 118 | `chain-proxy.test.mjs:3` | import | chainNodes,normalizeChainProxies,parseChainNode,residentialToShareLink,resolveChainNodes,validateChainProxies — 从 ./chain-proxy.mjs 导入被测函数 |  |  | 待对照 |
| 119 | `chain-proxy.test.mjs:4` | import | emitOutbound — 从 ./emit-outbound.mjs 导入出站生成(校验生成的出站形状) |  |  | 待对照 |
| 120 | `chain-proxy.test.mjs:5` | import | buildConfig — 从 ./config.mjs 导入配置生成(端到端校验) |  |  | 待对照 |
| 121 | `chain-proxy.test.mjs:6` | import | defaultGroups — 从 ./user-groups.mjs 导入默认节点组 |  |  | 待对照 |
| 122 | `chain-proxy.test.mjs:8` | constant | SOCKS — 测试样本:socks5:// 分享链接(带 #住宅 标签) |  |  | 待对照 |
| 123 | `chain-proxy.test.mjs:9` | constant | SS — 测试样本:ss:// 分享链接 |  |  | 待对照 |
| 124 | `chain-proxy.test.mjs:10` | function | node — 构造测试节点(shadowsocks,服务器是 <tag>.example.com:443) |  |  | 待对照 |
| 125 | `chain-proxy.test.mjs:11` | function | entry — 构造 chainProxies 条目(默认 id c1、上游 HK-01、link SOCKS) |  |  | 待对照 |
| 126 | `chain-proxy.test.mjs:13` | test | parseChainNode:一条链接出一个节点;空的 / 解析不出 / 多个节点都报人话 — 断言 socks 节点字段与三类 error |  |  | 待对照 |
| 127 | `chain-proxy.test.mjs:14` | command | parseChainNode(SOCKS) — 解析 socks5 链接 |  |  | 待对照 |
| 128 | `chain-proxy.test.mjs:15` | branch | assert node.type === 'socks' — socks5 解析成 socks |  |  | 待对照 |
| 129 | `chain-proxy.test.mjs:18` | branch | 空内容报错 — /不能为空/ |  |  | 待对照 |
| 130 | `chain-proxy.test.mjs:19` | branch | 无效内容报错 — /没有解析出可用的节点/ |  |  | 待对照 |
| 131 | `chain-proxy.test.mjs:20` | branch | 多节点报错 — /只能填一个节点/ |  |  | 待对照 |
| 132 | `chain-proxy.test.mjs:23` | test | validateChainProxies:id / 名称 / 上游 / 节点内容逐项查,名称重复和上游指向自己都拦 — 逐项断言各类校验文案 |  |  | 待对照 |
| 133 | `chain-proxy.test.mjs:24` | branch | 合法条目 — validateChainProxies([entry()]) === '' |  |  | 待对照 |
| 134 | `chain-proxy.test.mjs:25` | branch | 非数组 — /must be an array/ |  |  | 待对照 |
| 135 | `chain-proxy.test.mjs:26` | branch | id 非法 — /id must match/ |  |  | 待对照 |
| 136 | `chain-proxy.test.mjs:27` | branch | 名称为空 — /名称不能为空/ |  |  | 待对照 |
| 137 | `chain-proxy.test.mjs:28` | branch | 名称重复 — /名称重复/ |  |  | 待对照 |
| 138 | `chain-proxy.test.mjs:29` | branch | 缺上游 — /还没有选上游/ |  |  | 待对照 |
| 139 | `chain-proxy.test.mjs:30` | branch | 上游是自己 — /不能是它自己/ |  |  | 待对照 |
| 140 | `chain-proxy.test.mjs:31` | branch | link 无效 — /没有解析出可用的节点/ |  |  | 待对照 |
| 141 | `chain-proxy.test.mjs:34` | test | normalizeChainProxies:去空白、补 enabled、按节点内容重算摘要(不信客户端传来的 node) — 断言整理后的对象(忽略伪造 node) |  |  | 待对照 |
| 142 | `chain-proxy.test.mjs:35` | command | normalizeChainProxies — 传入带空白与伪造 node 的条目 |  |  | 待对照 |
| 143 | `chain-proxy.test.mjs:36` | branch | assert.deepEqual — 结果为 socks://res.example.net:1080 摘要 |  |  | 待对照 |
| 144 | `chain-proxy.test.mjs:39` | test | chainNodes:只出启用着、解析得出来的;tag 用用户起的名字,带 chain / detour 标记 — 断言只有 1 条、tag/chain/detour 正确 |  |  | 待对照 |
| 145 | `chain-proxy.test.mjs:40` | command | chainNodes — 传入启用 / 停用 / 坏链接三条 |  |  | 待对照 |
| 146 | `chain-proxy.test.mjs:41` | branch | assert length === 1 — 停用与坏链接被过滤 |  |  | 待对照 |
| 147 | `chain-proxy.test.mjs:43` | branch | assert chain === true — 链式节点标记 |  |  | 待对照 |
| 148 | `chain-proxy.test.mjs:44` | branch | assert detour === 'HK-01' — 上游即 detour |  |  | 待对照 |
| 149 | `chain-proxy.test.mjs:47` | test | resolveChainNodes:上游不存在 / 指向内置直连 / 名称重复 / 成环的条目不进配置,原因记下来 — 断言留下与剔除的条目及原因 |  |  | 待对照 |
| 150 | `chain-proxy.test.mjs:48` | constant | nodes — HK-01 / US-01 两个节点 |  |  | 待对照 |
| 151 | `chain-proxy.test.mjs:49` | constant | groups — 默认组 + 静态组「住宅组」(成员是环里的节点) |  |  | 待对照 |
| 152 | `chain-proxy.test.mjs:50` | command | resolveChainNodes — 传入 6 条链式代理 |  |  | 待对照 |
| 153 | `chain-proxy.test.mjs:61` | branch | assert 留下的 tag — 只剩「二跳」「住宅-美国」(链式可再套一层) |  |  | 待对照 |
| 154 | `chain-proxy.test.mjs:63` | branch | assert reasons — 没上游/走直连 → upstream,US-01 → duplicate,环里的 → cycle |  |  | 待对照 |
| 155 | `chain-proxy.test.mjs:68` | test | resolveChainNodes:再多条链式代理同时没了上游也一条不留 — 回归 2026-09-22 内核 FATAL:6 条上游全失效时全部剔除 |  |  | 待对照 |
| 156 | `chain-proxy.test.mjs:69` | constant | chainProxies — 6 条上游都指向「香港-自动」的链式代理 |  |  | 待对照 |
| 157 | `chain-proxy.test.mjs:70` | command | resolveChainNodes — 默认组里没有「香港-自动」 |  |  | 待对照 |
| 158 | `chain-proxy.test.mjs:71` | branch | assert nodes 为空 — 一条都不留 |  |  | 待对照 |
| 159 | `chain-proxy.test.mjs:72` | branch | assert skipped.length === 6 — 6 条都被记录 |  |  | 待对照 |
| 160 | `chain-proxy.test.mjs:73` | branch | assert 原因全为 upstream — 原因一致 |  |  | 待对照 |
| 161 | `chain-proxy.test.mjs:75` | command | buildConfig — 端到端生成配置 |  |  | 待对照 |
| 162 | `chain-proxy.test.mjs:76` | branch | assert 配置里没有链式节点 — outbounds 里没有 /^住宅-/ 的 tag |  |  | 待对照 |
| 163 | `chain-proxy.test.mjs:79` | test | buildConfig:链式节点带 detour 进出站;静态成员能引用它,「全部节点」这类动态组不会自动收它;它的地址不进节点站点直连 — 配置级断言 |  |  | 待对照 |
| 164 | `chain-proxy.test.mjs:80` | constant | nodes — 只有 HK-01 |  |  | 待对照 |
| 165 | `chain-proxy.test.mjs:81` | constant | groups — 默认组 + 静态组「住宅组」(成员为链式节点) |  |  | 待对照 |
| 166 | `chain-proxy.test.mjs:82` | constant | profile — 带 chainProxies、空 policies、dns.split 的档案 |  |  | 待对照 |
| 167 | `chain-proxy.test.mjs:83` | command | buildConfig — 生成配置 |  |  | 待对照 |
| 168 | `chain-proxy.test.mjs:84` | branch | chain 出站 — 找到 tag 为「住宅-美国」的出站 |  |  | 待对照 |
| 169 | `chain-proxy.test.mjs:86` | branch | assert detour === 'HK-01' — 链式节点带 detour |  |  | 待对照 |
| 170 | `chain-proxy.test.mjs:88` | branch | assert 静态组成员 — 「住宅组」outbounds 为 ['住宅-美国'] |  |  | 待对照 |
| 171 | `chain-proxy.test.mjs:89` | branch | 动态组断言循环 — 其它含 outbounds 的组不得自动收链式节点 |  |  | 待对照 |
| 172 | `chain-proxy.test.mjs:92` | branch | assert 路由规则不含链式节点地址 — res.example.net 不进直连规则 |  |  | 待对照 |
| 173 | `chain-proxy.test.mjs:93` | branch | assert 普通节点无 detour — HK-01 的 detour 为 undefined |  |  | 待对照 |
| 174 | `chain-proxy.test.mjs:96` | test | parseChainNode:住宅代理的纯文本账号 / http:// / https:// 都按 HTTP 代理接;出站带账号密码,https 带 TLS — 断言改写结果与生成的 http 出站 |  |  | 待对照 |
| 175 | `chain-proxy.test.mjs:97` | branch | Thordata 纯文本 — host:port:user:pass → http://user:pass@host:port |  |  | 待对照 |
| 176 | `chain-proxy.test.mjs:98` | branch | 密码含冒号 — user:p:a:ss@host:port → 密码 url 编码为 p%3Aa%3Ass |  |  | 待对照 |
| 177 | `chain-proxy.test.mjs:99` | branch | host:port — 无凭据 → http://host:port |  |  | 待对照 |
| 178 | `chain-proxy.test.mjs:100` | branch | 带 :// 不改写 — socks5:// 返回空串 |  |  | 待对照 |
| 179 | `chain-proxy.test.mjs:101` | branch | 端口非法 — host:99999x:u:p 返回空串 |  |  | 待对照 |
| 180 | `chain-proxy.test.mjs:102` | branch | 普通文本 — 'just some text' 返回空串 |  |  | 待对照 |
| 181 | `chain-proxy.test.mjs:103` | branch | HTTP 代理循环 — 两种写法都解析成 http 节点 |  |  | 待对照 |
| 182 | `chain-proxy.test.mjs:108` | branch | assert node.type === 'http' — 统一按 HTTP 代理出站 |  |  | 待对照 |
| 183 | `chain-proxy.test.mjs:111` | branch | assert emitOutbound — 出站带 username / password,无 TLS |  |  | 待对照 |
| 184 | `chain-proxy.test.mjs:113` | branch | https 账号 — 解析 https:// 形式 |  |  | 待对照 |
| 185 | `chain-proxy.test.mjs:116` | branch | assert tls.enabled — https 出站带 TLS |  |  | 待对照 |
| 186 | `chain-proxy.test.mjs:117` | branch | assert tls.server_name — server_name 为主机名 |  |  | 待对照 |
| 187 | `chain-proxy.test.mjs:118` | branch | assert server — user:p:a:ss@1.2.3.4:1080 的服务器为 1.2.3.4 |  |  | 待对照 |
| 188 | `chain-proxy.test.mjs:119` | branch | assert password — 密码保留为 p:a:ss |  |  | 待对照 |
| 189 | `chain-proxy.test.mjs:120` | branch | assert 无主机报错 — http://nohost 报格式不对 / 解析失败 |  |  | 待对照 |
| 190 | `chain-proxy.test.mjs:122` | branch | assert socks5 仍是 socks — socks5:// 链接类型为 socks |  |  | 待对照 |
| 191 | `config.mjs:1` | import | emitOutbound — 从 ./emit-outbound.mjs 导入 emitOutbound(节点 → 出站对象) |  |  | 待对照 |
| 192 | `config.mjs:2` | import | TUN_INTERFACE_NAME,tunStack,tunMtu — 从 ./tun-options.mjs 导入 tun 接口名、协议栈、MTU |  |  | 待对照 |
| 193 | `config.mjs:3` | import | resolveChainNodes — 从 ./chain-proxy.mjs 导入链式节点核对函数 |  |  | 待对照 |
| 194 | `config.mjs:4` | import | emitEndpoint — 从 ./emit-endpoint.mjs 导入 wireguard endpoint 生成函数 |  |  | 待对照 |
| 195 | `config.mjs:5` | import | emitUserGroups — 从 ./user-groups.mjs 导入节点组出站生成函数 |  |  | 待对照 |
| 196 | `config.mjs:6` | import | customOutboundTag,customPolicyActive,effectiveOutbound,nativeBypassPlan,normalizeRouting,policyClasses,policyOutboundOptions — 从 ./routing-model.mjs 导入分流模型归一化与计划函数 |  |  | 待对照 |
| 197 | `config.mjs:7` | import | buildRoute — 从 ./routing.mjs 导入路由表生成函数 |  |  | 待对照 |
| 198 | `config.mjs:8` | import | buildServerInbounds — 从 ./servers.mjs 导入共享网络入站生成函数 |  |  | 待对照 |
| 199 | `config.mjs:9` | import | admitDnsDirect,admitSources,bypassSources,guardTerminalRules,normalizeClientRoutes — 从 ./client-routes.mjs 导入终端分流相关函数 |  |  | 待对照 |
| 200 | `config.mjs:10` | import | planNodeDns,withNodeResolver — 从 ./node-dns.mjs 导入节点域名专用解析器函数 |  |  | 待对照 |
| 201 | `config.mjs:11` | import | buildDnsWithResolvers,dnsFakeIpEnabled,fakeIpCachePath,ipv6InTun,ipv6ProxyMode,FAKEIP_V6 — 从 ./dns.mjs 导入 DNS 配置生成与 FakeIP/IPv6 判断 |  |  | 待对照 |
| 202 | `config.mjs:12` | import | NODE_DIRECT_DOMAIN_TAG,NODE_DIRECT_IP_TAG,NODE_DIRECT_PLACEHOLDER,collectDirectHosts,isSharedCdnCidr,nodeDirectRuleSets — 从 ./direct-hosts.mjs 导入节点站点直连相关函数与常量 |  |  | 待对照 |
| 203 | `config.mjs:13` | import | cidrsOverlap,parseCidr,subtractCidrs — 从 ./cidr.mjs 导入 CIDR 解析 / 重叠 / 相减 |  |  | 待对照 |
| 204 | `config.mjs:14` | import | buildFilterConfig — 从 ./dns-filter.mjs 导入域名过滤配置生成函数 |  |  | 待对照 |
| 205 | `config.mjs:15` | import | FLIP_DIR_NAME,FLIP_NEED_FIXED,flipBypassCandidates,flipBypassTag,flipFlagMap,flipNeedTag — 从 ./flip.mjs 导入热切换开关与动态集合函数 |  |  | 待对照 |
| 206 | `config.mjs:18` | export | PANEL_INBOUND_PORT — 导出常量 7891:面板专用回环 mixed 入站端口 |  |  | 待对照 |
| 207 | `config.mjs:20` | export | PANEL_INBOUND_TAG — 导出常量 'panel-in':面板回环 mixed 入站 tag(route-test 靠 metadata.type 识别探测连接) |  |  | 待对照 |
| 208 | `config.mjs:22` | constant | TUN_V4 — tun IPv4 地址 172.19.0.1/30 |  |  | 待对照 |
| 209 | `config.mjs:23` | constant | TUN_V6 — tun IPv6 地址 fdfe:dcba:9876::1/126 |  |  | 待对照 |
| 210 | `config.mjs:25` | export | TUN_V4_NET — 导出 172.19.0.0/30:tun 网段,路由防回环用 |  |  | 待对照 |
| 211 | `config.mjs:26` | export | TUN_V6_NET — 导出 fdfe:dcba:9876::/126:tun v6 网段 |  |  | 待对照 |
| 212 | `config.mjs:30` | constant | TUN_V4_PEER — tun 对端地址 172.19.0.2(DNS 劫持 DNAT 目标) |  |  | 待对照 |
| 213 | `config.mjs:31` | constant | TUN_V6_PEER — tun v6 对端地址 fdfe:dcba:9876::2 |  |  | 待对照 |
| 214 | `config.mjs:44` | constant | TUN_EXCLUDE_V4 — 默认 v4 排除段:10/8、100.64/10、169.254/16、172.16/12、192.168/16、224/4 |  |  | 待对照 |
| 215 | `config.mjs:45` | constant | TUN_EXCLUDE_V6 — 默认 v6 排除段:fc00::/7、fe80::/10、ff00::/8 |  |  | 待对照 |
| 216 | `config.mjs:53` | constant | END_OF_ADDRESS_SPACE — 地址空间末地址 255.255.255.255/32、ffff:...:ffff/128,auto_redirect 时从排除段挖掉以避开 nft 区间编码溢出 |  |  | 待对照 |
| 217 | `config.mjs:56` | constant | TUN_UDP_TIMEOUT — 默认值 '60s':tun UDP 会话空闲超时(替代 sing-box 默认 5 分钟) |  |  | 待对照 |
| 218 | `config.mjs:58` | export | DNS_INBOUND_PORT — 导出常量 7853:内核 DNS 入站端口(与 system/dns-takeover.mjs 一致) |  |  | 待对照 |
| 219 | `config.mjs:60` | export | DNS_DIRECT_INBOUND_TAG — 导出 'dns-in-direct':白名单外终端查询的直连解析入站 tag |  |  | 待对照 |
| 220 | `config.mjs:61` | export | DNS_DIRECT_INBOUND_PORT — 导出常量 7855:直连解析专用 DNS 入站端口 |  |  | 待对照 |
| 221 | `config.mjs:63` | export | findDuplicateTag — 导出箭头函数:扫描出站列表返回第一个重复 tag,无重复返回 null |  |  | 待对照 |
| 222 | `config.mjs:64` | branch | findDuplicateTag — 初始化 seen Set 后遍历 list |  |  | 待对照 |
| 223 | `config.mjs:65` | branch | findDuplicateTag — for...of 逐个出站检查 tag |  |  | 待对照 |
| 224 | `config.mjs:67` | branch | findDuplicateTag — tag 不是字符串时 continue 跳过 |  |  | 待对照 |
| 225 | `config.mjs:68` | branch | findDuplicateTag — seen 已有该 tag → 立即返回该 tag |  |  | 待对照 |
| 226 | `config.mjs:71` | default | findDuplicateTag — 无重复时默认返回 null |  |  | 待对照 |
| 227 | `config.mjs:75` | export | DNSMASQ_OUTBOUND_TAG — 导出 'dnsmasq':dnsmasq 分流模式回送出站 tag(init 脚本据它判断是否接管 dnsmasq) |  |  | 待对照 |
| 228 | `config.mjs:84` | export | DEFAULT_RULESET_DIR — 导出默认规则集目录 '/opt/open-box/data/rulesets' |  |  | 待对照 |
| 229 | `config.mjs:86` | export | flipDirFor — 导出函数:由规则集目录推导 data/flip 目录(去掉最后一段路径再拼 FLIP_DIR_NAME) |  |  | 待对照 |
| 230 | `config.mjs:88` | export | buildConfigDetailed — 导出主函数:由节点 / 档案 / 订阅生成完整 sing-box 配置,并返回 dnsRuleOwners、directHosts、failover;解构参数含 nodes、profile、userGroups、systemDns、localSubnets、directHostCidrs、subscriptions、ruleLists、cacheFilePath(默认 /opt/open-box/data/cache.db)、rulesetDir、selections、tlsCert(默认 /opt/open-box/etc/certs/...)、nativeBypass、dnsFilter、flipDir、inlineDirectHosts |  |  | 待对照 |
| 231 | `config.mjs:92` | field | profile.directForNodes — 档案字段:false 时不做订阅 / 节点站点直连(directHosts=null) |  |  | 待对照 |
| 232 | `config.mjs:94` | function | collectDirectHosts 分支 — directForNodes 未关闭时的 IIFE:收集直连域名与 CIDR |  |  | 待对照 |
| 233 | `config.mjs:97` | branch | directHosts 过滤 — 合并 directHostCidrs 去重后过滤 isSharedCdnCidr(共享 CDN 地址不按 IP 直连) |  |  | 待对照 |
| 234 | `config.mjs:104` | branch | directHostSets — 部署路径(非 inlineDirectHosts)引用两份本地规则集 tag,否则 null |  |  | 待对照 |
| 235 | `config.mjs:105` | branch | inlineHosts — 三态:有规则集 / 无直连 → null;'aligned' → 空地址补占位;否则直连地址原样 |  |  | 待对照 |
| 236 | `config.mjs:106` | default | NODE_DIRECT_PLACEHOLDER.domain — 'aligned' 模式 domains 为空时写占位域名 |  |  | 待对照 |
| 237 | `config.mjs:107` | default | NODE_DIRECT_PLACEHOLDER.cidr — 'aligned' 模式 cidrs 为空时写占位 CIDR |  |  | 待对照 |
| 238 | `config.mjs:111` | field | profile.chainProxies — 档案字段:链式代理列表,经 resolveChainNodes 核对上游与环后并入节点表 |  |  | 待对照 |
| 239 | `config.mjs:112` | function | allNodes — 普通节点 + 链式节点合并 |  |  | 待对照 |
| 240 | `config.mjs:113` | branch | wireguardNodes — 按 type === 'wireguard' 分流:走 endpoint |  |  | 待对照 |
| 241 | `config.mjs:114` | branch | outboundNodes — 非 wireguard 节点走 outbound |  |  | 待对照 |
| 242 | `config.mjs:121` | function | emitUserGroups — 生成节点组出站,返回 outbounds / builtin / publicTags / failover |  |  | 待对照 |
| 243 | `config.mjs:122` | field | profile.testUrl — 档案字段:节点组健康检查 URL,传给 emitUserGroups |  |  | 待对照 |
| 244 | `config.mjs:123` | field | profile.testExpectedStatus — 档案字段:健康检查期望状态码 |  |  | 待对照 |
| 245 | `config.mjs:130` | field | profile.routing — 档案字段:分流设置,经 normalizeRouting 归一化 |  |  | 待对照 |
| 246 | `config.mjs:132` | function | policyMemberTags — 站点集 selector 的成员表(公开 tag + 内置直连 / 拒绝) |  |  | 待对照 |
| 247 | `config.mjs:135` | function | asSelector — 构造 selector 出站:成员表 + effectiveOutbound 算出的 default |  |  | 待对照 |
| 248 | `config.mjs:139` | default | selector.default — selector 默认选中项由 effectiveOutbound 兜底,保证是成员之一 |  |  | 待对照 |
| 249 | `config.mjs:141` | function | policyOutbounds — 每个启用站点集一个同名 selector,末尾追加兜底 selector |  |  | 待对照 |
| 250 | `config.mjs:146` | function | planNodeDns — 按订阅生成节点域名专用解析器计划 |  |  | 待对照 |
| 251 | `config.mjs:147` | function | outbounds — 出站顺序:节点组 → 站点集 selector → 普通节点(带可选的 domain_resolver) |  |  | 待对照 |
| 252 | `config.mjs:150` | function | withNodeResolver — 按节点 subscriptionId 给域名服务器节点挂 domain_resolver |  |  | 待对照 |
| 253 | `config.mjs:152` | function | endpoints — wireguard 节点映射为 endpoint |  |  | 待对照 |
| 254 | `config.mjs:154` | default | dnsMode — 档案 dns.mode 缺省值 'hijack' |  |  | 待对照 |
| 255 | `config.mjs:155` | branch | dnsMode === 'dnsmasq' — dnsmasq 模式下追加绑定 lo 的直连回送出站(DNSMASQ_OUTBOUND_TAG) |  |  | 待对照 |
| 256 | `config.mjs:157` | command | outbounds.push(dnsmasq) — 追加 {type:'direct', tag:'dnsmasq', bind_interface:'lo'}(auto_detect_interface 对 bind_interface 无效,必须绑 lo) |  |  | 待对照 |
| 257 | `config.mjs:162` | function | duplicateTag — 出站 + endpoint 合并后检查同名 tag |  |  | 待对照 |
| 258 | `config.mjs:163` | branch | duplicateTag — 发现重复 tag 直接抛错(内核 duplicate tag FATAL) |  |  | 待对照 |
| 259 | `config.mjs:164` | command | throw Error — 抛出「出站名称重复」错误并中止生成 |  |  | 待对照 |
| 260 | `config.mjs:168` | field | profile.clientRoutes — 档案字段:终端分流规则,经 normalizeClientRoutes 归一化 |  |  | 待对照 |
| 261 | `config.mjs:169` | function | knownOutbounds — 配置里真实存在的出站 / endpoint tag 集合,用于筛掉悬空出口 |  |  | 待对照 |
| 262 | `config.mjs:173` | function | classes — policyClasses:站点集(含兜底)此刻的出口类别表,DNS/旁路/选择同步共用 |  |  | 待对照 |
| 263 | `config.mjs:174` | function | isProxyOutbound — 判断某 tag 此刻是否落在代理线路 |  |  | 待对照 |
| 264 | `config.mjs:175` | branch | isProxyOutbound — 内置直连 / 拒绝直接返回 false |  |  | 待对照 |
| 265 | `config.mjs:176` | branch | isProxyOutbound — 在类别表里则按类别判断是否 'proxy' |  |  | 待对照 |
| 266 | `config.mjs:177` | default | isProxyOutbound — 不在类别表(节点 / 节点组 / 隧道)默认视为代理线路 true |  |  | 待对照 |
| 267 | `config.mjs:179` | branch | rejectV6For — ipv6ProxyMode === 'ipv4' 时传函数,否则 null(不插 v6 拒绝) |  |  | 待对照 |
| 268 | `config.mjs:181` | field | profile.rejectQuic — 档案字段:=== true 时对代理线路 UDP 443 插拒绝(屏蔽 QUIC) |  |  | 待对照 |
| 269 | `config.mjs:187` | function | filtering — 域名过滤配置(规则 + 规则集),buildFilterConfig(profile, dnsFilter) |  |  | 待对照 |
| 270 | `config.mjs:190` | default | autoRedirect — Boolean(profile.tun.autoRedirect && dnsMode !== 'off'),默认 false |  |  | 待对照 |
| 271 | `config.mjs:194` | field | profile.directBypass — 档案字段:!== false 表示「直连不进内核」开启(默认开) |  |  | 待对照 |
| 272 | `config.mjs:195` | function | admitDirect — admitDnsDirect(...):是否有终端查询需要专用直连 DNS 入站 |  |  | 待对照 |
| 273 | `config.mjs:198` | function | buildDnsWithResolvers — 生成 dns 段与 DNS 规则归属;传入 systemDns/groupTags/builtin/selections/directHostSets/directHosts/ruleLists/clientRoutes/knownOutbounds/filterRules/terminalDns |  |  | 待对照 |
| 274 | `config.mjs:200` | branch | nodeDns.servers.length — 有节点专用解析器时追加进 dns.servers(不进 dns.rules) |  |  | 待对照 |
| 275 | `config.mjs:203` | function | buildRoute — 生成 route;传 dnsMode、内置直连 / 拒绝 tag、直连集合、rejectV6For、rejectQuicFor、tunCidrs、dnsmasqTag、clientRoutes、knownOutbounds、ruleLists、preMatchBypass、dnsDirectInbound |  |  | 待对照 |
| 276 | `config.mjs:205` | branch | tunCidrs — ipv6InTun 为真时传 v4+v6 两个 tun 网段,否则只传 v4 |  |  | 待对照 |
| 277 | `config.mjs:206` | branch | dnsmasqTag — dnsmasq 模式才传 DNSMASQ_OUTBOUND_TAG,否则空串 |  |  | 待对照 |
| 278 | `config.mjs:211` | field | preMatchBypass — autoRedirect && directBypass 时才生成首包预判放行规则 |  |  | 待对照 |
| 279 | `config.mjs:214` | branch | filtering.sets.length — 域名过滤规则集追加到 route.rule_set |  |  | 待对照 |
| 280 | `config.mjs:215` | branch | directHostSets — 节点站点直连的两份本地规则集追加到 route.rule_set |  |  | 待对照 |
| 281 | `config.mjs:217` | default | flipDir — flipDirOption 未传时按 flipDirFor(rulesetDir) 推导 |  |  | 待对照 |
| 282 | `config.mjs:218` | file-write | ${flipDir}/${tag}.json — 每个站点集 / 兜底一个热切换开关规则集(source 格式本地文件),路径由部署 / 翻面流程写(system/flip-files.mjs) |  |  | 待对照 |
| 283 | `config.mjs:219` | branch | flagEntries — 开关规则集追加到 route.rule_set |  |  | 待对照 |
| 284 | `config.mjs:223` | function | v6InTun — ipv6InTun(profile):v6 是否进 tun |  |  | 待对照 |
| 285 | `config.mjs:224` | branch | tunAddress — v6 进 tun 时写双栈地址,否则只写 v4 |  |  | 待对照 |
| 286 | `config.mjs:236` | branch | holes — auto_redirect + 劫持模式才把本机接口网段挖出排除表;否则只挖 tun 两个网段 |  |  | 待对照 |
| 287 | `config.mjs:239` | function | fakeIp — dnsFakeIpEnabled(profile) |  |  | 待对照 |
| 288 | `config.mjs:240` | branch | fakeIp && ipv6ProxyMode==='node' — FakeIP v6 占位段 FAKEIP_V6 也要从排除表挖掉 |  |  | 待对照 |
| 289 | `config.mjs:248` | branch | excludeBase — v6 进 tun 时排除 v4+v6 段,否则只 v4 |  |  | 待对照 |
| 290 | `config.mjs:249` | constant | protectedSubnets — 保护段:本机接口网段、tun 网段、127/8、169.254/16、::1/128、fe80::/10 永不被挖走 |  |  | 待对照 |
| 291 | `config.mjs:250` | branch | customPolicyActive(routingConf.custom) — 遍历前置自定义分流规则,把送去节点的私网段从排除表挖出来 |  |  | 待对照 |
| 292 | `config.mjs:252` | branch | rule.type !== 'ipCidr' — 非 ipCidr 或 parseCidr 失败的行 continue |  |  | 待对照 |
| 293 | `config.mjs:254` | branch | target 检查 — 出口是直连 / 拒绝或不在 knownOutbounds 里则 continue |  |  | 待对照 |
| 294 | `config.mjs:255` | branch | cidrsOverlap — 规则与排除基础段无交集则 continue |  |  | 待对照 |
| 295 | `config.mjs:256` | command | holes.push(subtractCidrs) — 把规则网段减去保护段后挖进 holes |  |  | 待对照 |
| 296 | `config.mjs:259` | function | routeExclude — route_exclude_address 基础表 = 排除段 - holes |  |  | 待对照 |
| 297 | `config.mjs:263` | constant | tunInbound.interface_name — tun 入站:interface_name=TUN_INTERFACE_NAME('openbox-tun')、tag='tun-in'、address=tunAddress |  |  | 待对照 |
| 298 | `config.mjs:267` | default | tunInbound.auto_route/strict_route — auto_route 固定 true;strict_route 在 ipv6ProxyMode==='bypass' 时为 false,其余 true |  |  | 待对照 |
| 299 | `config.mjs:268` | branch | tunMtu — tunMtu(profile) 非 0 才写 mtu 字段 |  |  | 待对照 |
| 300 | `config.mjs:269` | branch | route_exclude_address — autoRedirect 时再减去 END_OF_ADDRESS_SPACE,否则原样 |  |  | 待对照 |
| 301 | `config.mjs:270` | default | tunInbound.udp_timeout — udp_timeout 固定 '60s' |  |  | 待对照 |
| 302 | `config.mjs:272` | branch | autoRedirect — auto_redirect 为真时才写 auto_redirect: true |  |  | 待对照 |
| 303 | `config.mjs:276` | function | bypassMacs — 终端分流「不进内核」按 MAC 的地址 |  |  | 待对照 |
| 304 | `config.mjs:277` | branch | bypassMacs.length — autoRedirect 且有 MAC 时写 exclude_mac_address |  |  | 待对照 |
| 305 | `config.mjs:281` | function | admit — admitSources(profile.clientRoutes):白名单 MAC / IP |  |  | 待对照 |
| 306 | `config.mjs:282` | branch | admit.macs.length && !admit.ips.length — 只有按 MAC 的白名单才用内核原生 include_mac_address |  |  | 待对照 |
| 307 | `config.mjs:290` | branch | autoRedirect && dnsMode !== 'off' — 写 dns_mode='hijack' 与 dns_address(tun 对端,双栈视 v6InTun) |  |  | 待对照 |
| 308 | `config.mjs:292` | default | tunInbound.dns_address — v6 进 tun 时写 [TUN_V4_PEER, TUN_V6_PEER],否则只 TUN_V4_PEER |  |  | 待对照 |
| 309 | `config.mjs:294` | default | tunInbound.dns_mode — 禁用模式或无 auto_redirect 时 dns_mode='disabled' |  |  | 待对照 |
| 310 | `config.mjs:302` | branch | nativeBypass — 调用方带核对过的旁路计划就用它,否则用纯函数 nativeBypassPlan 的保守结论 |  |  | 待对照 |
| 311 | `config.mjs:304` | function | nativeBypassPlan — 纯函数旁路计划:members/builtin/selections/clientRoutes/fakeIp/dnsMode/directBypass |  |  | 待对照 |
| 312 | `config.mjs:305` | branch | autoRedirect — 有 nft 重定向:入口旁路与白名单都用动态集合 |  |  | 待对照 |
| 313 | `config.mjs:310` | function | candidates — flipBypassCandidates(normalizeRouting(profile.routing)):静态旁路候选集合 |  |  | 待对照 |
| 314 | `config.mjs:311` | branch | candidates.length — 有候选时写 route_exclude_address_set 与对应 obflip-byp-* 规则集(二进制,路径 flipDir/*.srs) |  |  | 待对照 |
| 315 | `config.mjs:313` | file-write | ${flipDir}/${flipBypassTag(tag)}.srs — 旁路动态集规则集声明,文件由部署 / 翻面流程写 |  |  | 待对照 |
| 316 | `config.mjs:319` | constant | need — 必须进内核的集合 = FLIP_NEED_FIXED + 各候选对应的 flipNeedTag |  |  | 待对照 |
| 317 | `config.mjs:320` | constant | tunInbound.route_address_set — 白名单侧入口集合列表 |  |  | 待对照 |
| 318 | `config.mjs:321` | file-write | ${flipDir}/${tag}.srs — 白名单动态集规则集声明(二进制本地文件) |  |  | 待对照 |
| 319 | `config.mjs:322` | branch | bypass.enabled && bypass.sets.length — 纯 tun 降级路径:把旁路集合编成路由表排除项(不能在线换) |  |  | 待对照 |
| 320 | `config.mjs:327` | branch | trimmedTags — 挑出被裁剪过的集合(引用部署时编好的 obflip-byp-* 文件) |  |  | 待对照 |
| 321 | `config.mjs:328` | function | whole — 未被裁剪、原样引用 geoip-* 的集合 |  |  | 待对照 |
| 322 | `config.mjs:329` | constant | tunInbound.route_exclude_address_set — 旁路集合 = whole + trimmedTags 映射成 flipp 动态集 tag |  |  | 待对照 |
| 323 | `config.mjs:330` | branch | trimmedTags.length — 被裁剪的集合追加二进制规则集声明 |  |  | 待对照 |
| 324 | `config.mjs:335` | constant | inbounds — 入站列表:先 tun 入站,再面板回环 mixed 入站(127.0.0.1:7891, tag panel-in) |  |  | 待对照 |
| 325 | `config.mjs:342` | branch | dns-in 入站 listen — profile.ipv6 时监听 '::',否则 '0.0.0.0';端口 DNS_INBOUND_PORT 7853 |  |  | 待对照 |
| 326 | `config.mjs:344` | branch | admitDirect — 需要时追加 dns-in-direct 直连解析入站(DNS_DIRECT_INBOUND_PORT 7855) |  |  | 待对照 |
| 327 | `config.mjs:346` | function | shareInbounds — buildServerInbounds(profile.servers, tlsCert):共享网络服务器入站 |  |  | 待对照 |
| 328 | `config.mjs:349` | function | shareTags — 共享入站的 tag 列表 |  |  | 待对照 |
| 329 | `config.mjs:350` | command | route.rules = guardTerminalRules — 终端分流 / 不进内核规则加上「入站不是共享网络」前提 |  |  | 待对照 |
| 330 | `config.mjs:351` | branch | dns.rules — 有 DNS 规则时同样加共享网络前提 |  |  | 待对照 |
| 331 | `config.mjs:354` | default | config.log.level — 日志级别默认 'warn' |  |  | 待对照 |
| 332 | `config.mjs:360` | constant | experimental.clash_api — clash_api 监听 127.0.0.1:9095,secret 取 profile.clashApiSecret |  |  | 待对照 |
| 333 | `config.mjs:365` | file-write | cache_file.path — 持久化 selector 选择 / FakeIP 映射;FakeIP 开启时用 fakeIpCachePath(cacheFilePath),否则 cacheFilePath |  |  | 待对照 |
| 334 | `config.mjs:369` | branch | fakeIp — FakeIP 开启时用 selections 把 selector.default 改成当前选择(换池首次使用新缓存文件时保留出口) |  |  | 待对照 |
| 335 | `config.mjs:372` | branch | outbound.type==='selector' && includes(selected) — 只有选中项在成员表里才写为 default |  |  | 待对照 |
| 336 | `config.mjs:375` | branch | endpoints.length — 有 wireguard endpoint 时才写 config.endpoints |  |  | 待对照 |
| 337 | `config.mjs:378` | default | buildConfigDetailed 返回 — 返回 { config, dnsRuleOwners, directHosts, failover } |  |  | 待对照 |
| 338 | `config.mjs:381` | export | buildConfig — 导出函数:buildConfigDetailed(options).config,只要配置本体 |  |  | 待对照 |
| 339 | `dns-filter.mjs:1` | import | createHash — 从 node:crypto 导入 createHash(内容寻址 key) |  |  | 待对照 |
| 340 | `dns-filter.mjs:2` | import | domainToASCII — 从 node:url 导入 domainToASCII(IDNA → punycode) |  |  | 待对照 |
| 341 | `dns-filter.mjs:4` | export | DNS_FILTER_DEFAULT — 导出默认配置:enabled false、一份 anti-AD 名单、allowDomains 空、autoUpdate {enabled:false, days:1, hour:4} |  |  | 待对照 |
| 342 | `dns-filter.mjs:6` | default | DNS_FILTER_DEFAULT.lists — 默认名单 https://anti-ad.net/easylist.txt,id 'anti-ad',默认启用 |  |  | 待对照 |
| 343 | `dns-filter.mjs:9` | default | DNS_FILTER_DEFAULT.autoUpdate — 默认 { enabled:false, days:1, hour:4 } |  |  | 待对照 |
| 344 | `dns-filter.mjs:11` | export | DNS_FILTER_RUNTIME — 导出 'openbox/dns-filter-runtime':运行时集合 tag |  |  | 待对照 |
| 345 | `dns-filter.mjs:12` | export | DNS_FILTER_RULESET_PREFIX — 导出 'dns-filter-':编译产物 tag 前缀 |  |  | 待对照 |
| 346 | `dns-filter.mjs:15` | constant | COMPILED_LABEL — 新标签格式:user-allow 或 <名单 id>-<important\|block\|allow\|allow-important>[-N] |  |  | 待对照 |
| 347 | `dns-filter.mjs:16` | constant | LEGACY_LABEL — 老标签格式:<名>-<16 位内容摘要> |  |  | 待对照 |
| 348 | `dns-filter.mjs:17` | export | isDnsFilterRulesetTag — 导出函数:tag 以 dns-filter- 开头且后缀符合新旧两种格式 |  |  | 待对照 |
| 349 | `dns-filter.mjs:20` | export | filterSettings — 导出函数:档案 dns.filter 与默认值合并(autoUpdate 单独合并) |  |  | 待对照 |
| 350 | `dns-filter.mjs:29` | export | contentKey — 导出函数:文本 sha256 前 16 位作为内容 key(替代 rest-spread 大对象) |  |  | 待对照 |
| 351 | `dns-filter.mjs:30` | export | filterKey — 导出函数:设置的内容寻址 key(排除 autoUpdate,避免改时间造成待应用) |  |  | 待对照 |
| 352 | `dns-filter.mjs:31` | branch | filterKey 字符串 — 直接走 contentKey |  |  | 待对照 |
| 353 | `dns-filter.mjs:32` | branch | filterKey 对象 — 去掉 autoUpdate 后 JSON 序列化再哈希 |  |  | 待对照 |
| 354 | `dns-filter.mjs:36` | export | filterForwardPlan — 导出函数:过滤开启时强制 DNS 全量转发(mode:'all'),否则原计划不变 |  |  | 待对照 |
| 355 | `dns-filter.mjs:40` | function | domainName — 域名归一化:字符集校验 + domainToASCII + 标签校验,非法返回空串 |  |  | 待对照 |
| 356 | `dns-filter.mjs:41` | default | domainName 类型 — 非字符串或含非法字符返回空串 |  |  | 待对照 |
| 357 | `dns-filter.mjs:43` | default | domainName 返回 — 长度 ≤253、含点、每标签合法才返回 |  |  | 待对照 |
| 358 | `dns-filter.mjs:45` | export | allowDomainCondition — 导出函数:放行域名 → 匹配条件(泛域名用 domain_regex) |  |  | 待对照 |
| 359 | `dns-filter.mjs:46` | branch | wildcard — '*. ' 开头视为泛域名 |  |  | 待对照 |
| 360 | `dns-filter.mjs:48` | default | allowDomainCondition 非法 — 域名非法直接抛错 |  |  | 待对照 |
| 361 | `dns-filter.mjs:49` | default | allowDomainCondition 返回 — 泛域名 → '^.+\.name$' 正则,否则 domain |  |  | 待对照 |
| 362 | `dns-filter.mjs:51` | export | validateDnsFilter — 导出函数:校验 dns.filter,合法返回 null,否则返回文案 |  |  | 待对照 |
| 363 | `dns-filter.mjs:52` | branch | 非对象 — 返回 'dns.filter must be an object' |  |  | 待对照 |
| 364 | `dns-filter.mjs:53` | branch | enabled 类型 — 必须是布尔 |  |  | 待对照 |
| 365 | `dns-filter.mjs:54` | branch | autoUpdate — 存在时校验形状 |  |  | 待对照 |
| 366 | `dns-filter.mjs:55` | branch | autoUpdate 类型 — 必须是对象 |  |  | 待对照 |
| 367 | `dns-filter.mjs:57` | branch | autoUpdate.enabled — 必须是布尔 |  |  | 待对照 |
| 368 | `dns-filter.mjs:58` | branch | autoUpdate.days — 1..30 整数 |  |  | 待对照 |
| 369 | `dns-filter.mjs:59` | branch | autoUpdate.hour — 0..23 整数 |  |  | 待对照 |
| 370 | `dns-filter.mjs:61` | branch | lists — 必须是数组且最多 8 份 |  |  | 待对照 |
| 371 | `dns-filter.mjs:63` | branch | lists 循环 — 逐份校验 id / 名称 / enabled / url |  |  | 待对照 |
| 372 | `dns-filter.mjs:64` | branch | id 校验 — 1-40 位字母数字下划线连字符且不重复 |  |  | 待对照 |
| 373 | `dns-filter.mjs:66` | branch | name 校验 — 非空字符串且 ≤80 字 |  |  | 待对照 |
| 374 | `dns-filter.mjs:67` | branch | enabled 校验 — 必须是布尔 |  |  | 待对照 |
| 375 | `dns-filter.mjs:69` | branch | url 校验 — 必须 http(s)、无用户名密码、长度 ≤2048 |  |  | 待对照 |
| 376 | `dns-filter.mjs:73` | branch | allowDomains — 必须是数组且最多 500 条 |  |  | 待对照 |
| 377 | `dns-filter.mjs:74` | branch | allowDomains 逐条 — allowDomainCondition 抛错即返回统一文案 |  |  | 待对照 |
| 378 | `dns-filter.mjs:75` | default | validateDnsFilter 通过 — 返回 null |  |  | 待对照 |
| 379 | `dns-filter.mjs:78` | function | and — 单条直接返回,多条包 logical AND |  |  | 待对照 |
| 380 | `dns-filter.mjs:79` | constant | TYPES — 支持的 DNS 查询类型集合(A/AAAA/.../ANY) |  |  | 待对照 |
| 381 | `dns-filter.mjs:80` | function | escapeRegex — 正则元字符转义 |  |  | 待对照 |
| 382 | `dns-filter.mjs:84` | export | parseDnsFilter — 导出函数:解析 adblock 风格名单 → { rules, count, unsupported, unsupportedExamples, entries? } |  |  | 待对照 |
| 383 | `dns-filter.mjs:85` | constant | groups — 按 kind + 附加条件分组的 Map |  |  | 待对照 |
| 384 | `dns-filter.mjs:86` | branch | entries — collectEntries 时才收集逐条明细 |  |  | 待对照 |
| 385 | `dns-filter.mjs:88` | constant | 计数 — count / unsupported / regexCount 计数 |  |  | 待对照 |
| 386 | `dns-filter.mjs:89` | branch | 按行循环 — 按 \r?\n 逐行解析 |  |  | 待对照 |
| 387 | `dns-filter.mjs:91` | branch | 注释 / 空行 — 空行、! / # / [ 开头整行跳过 |  |  | 待对照 |
| 388 | `dns-filter.mjs:94` | branch | 长度 / 条数上限 — 单行 >4096 或累计 >250000 视为不支持 |  |  | 待对照 |
| 389 | `dns-filter.mjs:95` | branch | allow — '@@' 开头为放行规则 |  |  | 待对照 |
| 390 | `dns-filter.mjs:98` | branch | 正则规则 — '/' 开头解析末尾 '/' 后的修饰符 |  |  | 待对照 |
| 391 | `dns-filter.mjs:100` | branch | 正则格式非法 — 无收尾 / 或修饰符不以 $ 开头 → 不支持 |  |  | 待对照 |
| 392 | `dns-filter.mjs:103` | branch | $ 修饰符 — 按 $ 切出修饰符 |  |  | 待对照 |
| 393 | `dns-filter.mjs:110` | branch | 修饰符循环 — 逐个解析 important / dnstype / denyallow / dnsrewrite |  |  | 待对照 |
| 394 | `dns-filter.mjs:111` | branch | important — 标记重要规则 |  |  | 待对照 |
| 395 | `dns-filter.mjs:113` | branch | dnstype — 解析类型列表与取反,校验每个类型 |  |  | 待对照 |
| 396 | `dns-filter.mjs:117` | command | extra.push(query_type) — 附加 query_type 条件(可 invert) |  |  | 待对照 |
| 397 | `dns-filter.mjs:118` | branch | denyallow — 解析排除域名,附加 domain_suffix invert |  |  | 待对照 |
| 398 | `dns-filter.mjs:122` | branch | dnsrewrite / 未知修饰符 — 只接受 dnsrewrite=0.0.0.0 / ::,其余不支持 |  |  | 待对照 |
| 399 | `dns-filter.mjs:124` | constant | conditions — 本行的匹配条件列表 |  |  | 待对照 |
| 400 | `dns-filter.mjs:125` | branch | 正则体 — /.../ 形式生成 domain_regex,超过 2048 条不支持 |  |  | 待对照 |
| 401 | `dns-filter.mjs:128` | branch | hosts 写法 — 0.0.0.0 / 127.0.0.1 / :: 开头取域名列表 |  |  | 待对照 |
| 402 | `dns-filter.mjs:130` | branch | hosts 域名校验 — 没有域名或有非法域名 → 不支持 |  |  | 待对照 |
| 403 | `dns-filter.mjs:133` | branch | \|\| 后缀 — '\|\|' 开头表示域名后缀 |  |  | 待对照 |
| 404 | `dns-filter.mjs:134` | branch | \| 精确 — 单个 '\|' 开头表示精确域名 |  |  | 待对照 |
| 405 | `dns-filter.mjs:135` | command | line.replace — 去掉前导 \|\| / \| 与尾部 ^ / \| |  |  | 待对照 |
| 406 | `dns-filter.mjs:136` | branch | 含 * 的规则 — 必须带 \|\|、字符集受限、正则数 ≤2048,生成 domain_regex |  |  | 待对照 |
| 407 | `dns-filter.mjs:140` | branch | 普通域名 — domainName 校验后按后缀 / 精确写入 domain |  |  | 待对照 |
| 408 | `dns-filter.mjs:145` | constant | kind — 分组键前缀:allow / block + Important |  |  | 待对照 |
| 409 | `dns-filter.mjs:146` | constant | key — kind + 附加条件的 JSON 作为分组键 |  |  | 待对照 |
| 410 | `dns-filter.mjs:147` | branch | 新建分组 — 不存在则建 { kind, extra, match:{} } |  |  | 待对照 |
| 411 | `dns-filter.mjs:149` | branch | 合并条件 — 把条件值并入分组的 match 字段 |  |  | 待对照 |
| 412 | `dns-filter.mjs:150` | branch | entries 收集 — 逐条记录 type / value / 原文 / 动作 / important / conditional |  |  | 待对照 |
| 413 | `dns-filter.mjs:153` | command | count++ — 识别成功的行计数 |  |  | 待对照 |
| 414 | `dns-filter.mjs:154` | branch | catch 不支持 — 解析失败计入 unsupported |  |  | 待对照 |
| 415 | `dns-filter.mjs:156` | branch | unsupportedExamples — 最多留 5 条、每条截 200 字样例 |  |  | 待对照 |
| 416 | `dns-filter.mjs:159` | constant | rules — 四类输出:block / allow / blockImportant / allowImportant |  |  | 待对照 |
| 417 | `dns-filter.mjs:160` | branch | 分组循环 — 每组生成一条规则 |  |  | 待对照 |
| 418 | `dns-filter.mjs:161` | command | match 去重 — 每个字段的值去重 |  |  | 待对照 |
| 419 | `dns-filter.mjs:162` | command | rules[kind].push — match + 附加条件包成 and 规则 |  |  | 待对照 |
| 420 | `dns-filter.mjs:164` | default | parseDnsFilter 返回 — { rules, count, unsupported, unsupportedExamples, entries? } |  |  | 待对照 |
| 421 | `dns-filter.mjs:171` | export | DNS_FILTER_SET_ENTRIES — 导出 25000:单份规则集条目上限(控制内核编译峰值内存) |  |  | 待对照 |
| 422 | `dns-filter.mjs:172` | constant | DOMAIN_FIELDS — domain / domain_suffix / domain_regex 三个域名类字段 |  |  | 待对照 |
| 423 | `dns-filter.mjs:173` | function | matchEntries — 统计一条 match 的域名条目数 |  |  | 待对照 |
| 424 | `dns-filter.mjs:174` | export | chunkRules — 导出函数:按条目数把规则切成多份集合 |  |  | 待对照 |
| 425 | `dns-filter.mjs:177` | function | push — 超上限时开新 chunk,再追加并累计条目数 |  |  | 待对照 |
| 426 | `dns-filter.mjs:178` | branch | push 换份 — used+size 超上限且当前份非空 → 新开一份 |  |  | 待对照 |
| 427 | `dns-filter.mjs:182` | branch | rules 循环 — 逐条规则切分 |  |  | 待对照 |
| 428 | `dns-filter.mjs:183` | branch | logical — logical 规则取第一段为 match,其余为附加条件 |  |  | 待对照 |
| 429 | `dns-filter.mjs:187` | branch | 单条不超限 — 直接 push 原规则 |  |  | 待对照 |
| 430 | `dns-filter.mjs:189` | branch | 单条超限 — 按域名条件顺序切段,每段带同样的附加条件 |  |  | 待对照 |
| 431 | `dns-filter.mjs:191` | default | room — 当前份剩余空间(空份则为上限) |  |  | 待对照 |
| 432 | `dns-filter.mjs:192` | default | take — 本次取多少条,受剩余空间与剩余条目限制 |  |  | 待对照 |
| 433 | `dns-filter.mjs:195` | command | push(and(...)) — 切出的一段包成规则并写入 |  |  | 待对照 |
| 434 | `dns-filter.mjs:199` | default | chunkRules 返回 — 过滤掉空份后返回 |  |  | 待对照 |
| 435 | `dns-filter.mjs:202` | export | ruleHasRegex — 导出函数:规则(含 logical 子规则)是否含 domain_regex |  |  | 待对照 |
| 436 | `dns-filter.mjs:204` | export | buildFilterConfig — 导出函数:由档案 + 编译产物生成 DNS 过滤规则与规则集 |  |  | 待对照 |
| 437 | `dns-filter.mjs:205` | default | buildFilterConfig 未启用 — dns.filter.enabled 为假 → { rules: [], sets: [] } |  |  | 待对照 |
| 438 | `dns-filter.mjs:206` | branch | artifact key 校验 — key 与当前设置不符直接抛错(名单未准备好) |  |  | 待对照 |
| 439 | `dns-filter.mjs:207` | constant | artifact 解构 — sets / blocks / allow / allowImportant / userAllow,缺省空数组 |  |  | 待对照 |
| 440 | `dns-filter.mjs:209` | branch | blocks 分组循环 — important 与非 important 两轮 |  |  | 待对照 |
| 441 | `dns-filter.mjs:210` | constant | excluded — 放行集合:userAllow + allowImportant(+ 非重要轮再加 allow) |  |  | 待对照 |
| 442 | `dns-filter.mjs:211` | command | rules.push(NXDOMAIN) — 命中 block 集合且不在放行集合 → predefined NXDOMAIN |  |  | 待对照 |
| 443 | `dns-filter.mjs:213` | default | buildFilterConfig 返回 — 返回 { rules, sets } |  |  | 待对照 |
| 444 | `dns-rewrite.mjs:19` | import | net — 从 node:net 导入 net(IP 校验) |  |  | 待对照 |
| 445 | `dns-rewrite.mjs:20` | import | dnsmasqSafeDomain — 从 ./dns-names.mjs 导入 dnsmasq 域名规范化 |  |  | 待对照 |
| 446 | `dns-rewrite.mjs:22` | export | DNS_REWRITE_TAG — 导出 'dns-rewrite':重写解析器 tag |  |  | 待对照 |
| 447 | `dns-rewrite.mjs:23` | export | DNS_REWRITE_PORT — 导出 7854:面板进程重写服务端口 |  |  | 待对照 |
| 448 | `dns-rewrite.mjs:24` | export | DNS_REWRITE_MAX_RULES — 导出 200:最多重写规则条数 |  |  | 待对照 |
| 449 | `dns-rewrite.mjs:25` | export | DNS_REWRITE_MAX_ADDRESSES — 导出 16:单条最多固定地址数 |  |  | 待对照 |
| 450 | `dns-rewrite.mjs:27` | export | DNS_REWRITE_FIXED_TTL — 导出 60:固定地址 / 合成 CNAME 的 TTL 秒数 |  |  | 待对照 |
| 451 | `dns-rewrite.mjs:28` | export | DNS_REWRITE_INIT_VERSION — 导出 1:初始化版本号 |  |  | 待对照 |
| 452 | `dns-rewrite.mjs:30` | export | DNS_REWRITE_DEFAULTS — 导出冻结的两条默认规则(services.googleapis.cn / developers.google.cn → .com) |  |  | 待对照 |
| 453 | `dns-rewrite.mjs:35` | constant | DNS_LABEL — DNS 标签正则(1-63,首尾非连字符) |  |  | 待对照 |
| 454 | `dns-rewrite.mjs:38` | export | normalizeDomain — 导出函数:域名小写 / 去空白 / 去末尾点,可选支持 *. 泛域名;非法返回空串 |  |  | 待对照 |
| 455 | `dns-rewrite.mjs:39` | command | d — 原始值 trim + 小写 + 去掉末尾点 |  |  | 待对照 |
| 456 | `dns-rewrite.mjs:41` | branch | allowWildcard — 允许时识别 '*.',剥掉前缀并置 wildcard |  |  | 待对照 |
| 457 | `dns-rewrite.mjs:42` | branch | 长度 / 星号校验 — 空、>253 字符、含 '*' 返回空串 |  |  | 待对照 |
| 458 | `dns-rewrite.mjs:43` | branch | labels — 按点切分后逐标签校验 |  |  | 待对照 |
| 459 | `dns-rewrite.mjs:45` | default | normalizeDomain 返回 — 泛域名补回 '*.' 前缀 |  |  | 待对照 |
| 460 | `dns-rewrite.mjs:47` | export | isWildcardSource — 导出函数:源域名是否 '*. ' 开头 |  |  | 待对照 |
| 461 | `dns-rewrite.mjs:48` | function | wildcardBase — 去掉 '*.' 前缀得到根域 |  |  | 待对照 |
| 462 | `dns-rewrite.mjs:50` | function | normalizeAddress — 固定地址归一化:小写 + net.isIP 校验 |  |  | 待对照 |
| 463 | `dns-rewrite.mjs:53` | default | normalizeAddress — 非 IPv4 / IPv6 返回空串 |  |  | 待对照 |
| 464 | `dns-rewrite.mjs:56` | export | normalizeRule — 导出函数:一条重写规则归一化(id/enabled/source/domain/addresses/note) |  |  | 待对照 |
| 465 | `dns-rewrite.mjs:59` | branch | addresses 收集 — 非数组按空数组,逐项归一化并去重 |  |  | 待对照 |
| 466 | `dns-rewrite.mjs:60` | branch | address 合法 — 合法且未出现过才加入 |  |  | 待对照 |
| 467 | `dns-rewrite.mjs:65` | default | normalizeRule.id — 缺省 'rw-<index+1>' |  |  | 待对照 |
| 468 | `dns-rewrite.mjs:66` | default | normalizeRule.enabled — enabled !== false,默认启用 |  |  | 待对照 |
| 469 | `dns-rewrite.mjs:70` | branch | normalizeRule 域名 / IP 二选一 — 有目标域名时 addresses 置空,否则保留地址 |  |  | 待对照 |
| 470 | `dns-rewrite.mjs:71` | default | normalizeRule.note — 备注截到 200 字 |  |  | 待对照 |
| 471 | `dns-rewrite.mjs:76` | export | normalizeDnsRewrite — 导出函数:档案 dns 段的重写配置 → { enabled, initialized, rules } |  |  | 待对照 |
| 472 | `dns-rewrite.mjs:77` | default | rw — dns.rewrite 非对象时按 null(等于还没初始化) |  |  | 待对照 |
| 473 | `dns-rewrite.mjs:78` | branch | rules 过滤 — 逐条归一化,只留「有源 + 有目标域名或地址」的 |  |  | 待对照 |
| 474 | `dns-rewrite.mjs:79` | default | normalizeDnsRewrite 返回 — enabled 默认 true,initialized 由 rw.initialized 决定 |  |  | 待对照 |
| 475 | `dns-rewrite.mjs:83` | export | validateDnsRewrite — 导出函数:写入前校验重写配置,合法返回空串,不合法返回具体文案 |  |  | 待对照 |
| 476 | `dns-rewrite.mjs:84` | default | validateDnsRewrite null — null / undefined 视为不修改,返回空串 |  |  | 待对照 |
| 477 | `dns-rewrite.mjs:85` | branch | validateDnsRewrite 类型 — 非对象 / 数组 → 'must be an object' |  |  | 待对照 |
| 478 | `dns-rewrite.mjs:86` | branch | enabled 类型 — 必须是布尔 |  |  | 待对照 |
| 479 | `dns-rewrite.mjs:87` | branch | rules 存在 — 存在则逐条校验 |  |  | 待对照 |
| 480 | `dns-rewrite.mjs:88` | branch | rules 类型 — 必须是数组 |  |  | 待对照 |
| 481 | `dns-rewrite.mjs:89` | branch | rules 条数 — 超过 DNS_REWRITE_MAX_RULES(200)报错 |  |  | 待对照 |
| 482 | `dns-rewrite.mjs:91` | branch | 逐条循环 — 按下标校验每条规则 |  |  | 待对照 |
| 483 | `dns-rewrite.mjs:93` | branch | 单条类型 — 非对象报「第 N 条不是对象」 |  |  | 待对照 |
| 484 | `dns-rewrite.mjs:94` | function | source — 源域名归一化(允许泛域名) |  |  | 待对照 |
| 485 | `dns-rewrite.mjs:95` | branch | source 非法 — 报非法源域名 |  |  | 待对照 |
| 486 | `dns-rewrite.mjs:96` | branch | 源重复 — seen 已有 → 报重复 |  |  | 待对照 |
| 487 | `dns-rewrite.mjs:98` | branch | hasDomain — domain 非空 |  |  | 待对照 |
| 488 | `dns-rewrite.mjs:100` | branch | addresses 类型 — 不是数组报错 |  |  | 待对照 |
| 489 | `dns-rewrite.mjs:101` | branch | 二选一 — 域名与地址同时填报错 |  |  | 待对照 |
| 490 | `dns-rewrite.mjs:102` | branch | 都为空 — 报「要填目标域名或至少一个地址」 |  |  | 待对照 |
| 491 | `dns-rewrite.mjs:103` | branch | 域名型校验 — 目标域名归一化 + 不能等于源 |  |  | 待对照 |
| 492 | `dns-rewrite.mjs:105` | branch | 目标域名非法 — 报错 |  |  | 待对照 |
| 493 | `dns-rewrite.mjs:106` | branch | 目标等于源 — 报错 |  |  | 待对照 |
| 494 | `dns-rewrite.mjs:108` | branch | 地址数量 — 超过 16 个报错 |  |  | 待对照 |
| 495 | `dns-rewrite.mjs:109` | branch | 地址合法性 — 逐个 net.isIP 校验 |  |  | 待对照 |
| 496 | `dns-rewrite.mjs:111` | branch | enabled 类型 — 必须是布尔 |  |  | 待对照 |
| 497 | `dns-rewrite.mjs:112` | branch | note 类型 — 必须是字符串 |  |  | 待对照 |
| 498 | `dns-rewrite.mjs:113` | branch | id 类型 — 必须是字符串 |  |  | 待对照 |
| 499 | `dns-rewrite.mjs:116` | default | validateDnsRewrite 通过 — 返回空串 |  |  | 待对照 |
| 500 | `dns-rewrite.mjs:120` | export | matchRewrite — 导出函数:找命中的规则(精确优先,其次后缀最长的泛域名) |  |  | 待对照 |
| 501 | `dns-rewrite.mjs:121` | function | name — 查询名归一化 |  |  | 待对照 |
| 502 | `dns-rewrite.mjs:122` | branch | name 非法 — 返回 null |  |  | 待对照 |
| 503 | `dns-rewrite.mjs:124` | branch | rules 循环 — 遍历规则 |  |  | 待对照 |
| 504 | `dns-rewrite.mjs:125` | branch | 规则停用 — 跳过 |  |  | 待对照 |
| 505 | `dns-rewrite.mjs:126` | branch | 精确规则 — 源 === 查询名立即返回 |  |  | 待对照 |
| 506 | `dns-rewrite.mjs:131` | branch | 泛域名匹配 — 必须比根域多一级以上且以 '.根域' 结尾 |  |  | 待对照 |
| 507 | `dns-rewrite.mjs:132` | branch | 最长后缀 — 根域更长才替换 best |  |  | 待对照 |
| 508 | `dns-rewrite.mjs:135` | default | matchRewrite 返回 — 没命中返回 null |  |  | 待对照 |
| 509 | `dns-rewrite.mjs:138` | export | enabledRewriteRules — 导出函数:启用的、有效的重写规则 |  |  | 待对照 |
| 510 | `dns-rewrite.mjs:142` | export | rewriteForwardDomains — 导出函数:dnsmasq 转发名单里的源域名(泛域名写根域) |  |  | 待对照 |
| 511 | `dns-rewrite.mjs:144` | branch | 规则循环 — 逐条取源域名 |  |  | 待对照 |
| 512 | `dns-rewrite.mjs:145` | function | safe — dnsmasqSafeDomain(泛域名取根域) |  |  | 待对照 |
| 513 | `dns-rewrite.mjs:146` | branch | safe 有效 — 写不进 dnsmasq 的域名丢弃 |  |  | 待对照 |
| 514 | `dns-rewrite.mjs:148` | default | rewriteForwardDomains 返回 — 返回去重后的域名数组 |  |  | 待对照 |
| 515 | `dns-rewrite.mjs:152` | export | rewriteDnsRules — 导出函数:生成内核 dns.rules 里的重写匹配规则 |  |  | 待对照 |
| 516 | `dns-rewrite.mjs:155` | branch | 规则循环 — 精确进 exact,泛域名进 suffix(带前导点) |  |  | 待对照 |
| 517 | `dns-rewrite.mjs:160` | branch | exact 非空 — 生成 { domain, server: DNS_REWRITE_TAG } |  |  | 待对照 |
| 518 | `dns-rewrite.mjs:161` | branch | suffix 非空 — 生成 { domain_suffix, server: DNS_REWRITE_TAG } |  |  | 待对照 |
| 519 | `dns-rewrite.mjs:164` | export | rewriteDnsServer — 导出函数:重写解析器服务器 { type:'udp', tag, server:'127.0.0.1', server_port:7854 } |  |  | 待对照 |
| 520 | `dns-rewrite.mjs:166` | export | enabledRewriteSources — 导出函数:启用的重写源域名列表 |  |  | 待对照 |
| 521 | `dns-rewrite.mjs:170` | export | ensureDnsRewriteDefaults — 导出函数:首次引入功能时补两条默认规则并记 initialized,返回是否写过 |  |  | 待对照 |
| 522 | `dns-rewrite.mjs:171` | default | profile — store.getProfile() 为空时按空对象 |  |  | 待对照 |
| 523 | `dns-rewrite.mjs:172` | function | current — 现有重写配置归一化 |  |  | 待对照 |
| 524 | `dns-rewrite.mjs:173` | branch | 已初始化 — initialized 为真 → 返回 false,不动用户数据 |  |  | 待对照 |
| 525 | `dns-rewrite.mjs:174` | branch | existing — 已有规则逐条归一化,非数组则空 |  |  | 待对照 |
| 526 | `dns-rewrite.mjs:175` | constant | sources — 已有源域名集合(同源的默认项不覆盖) |  |  | 待对照 |
| 527 | `dns-rewrite.mjs:176` | constant | rules — 已有规则 + 未出现过的默认规则 |  |  | 待对照 |
| 528 | `dns-rewrite.mjs:177` | file-write | store.setProfile — 写回档案 dns.rewrite:initialized=1 + rules(经 store 持久化) |  |  | 待对照 |
| 529 | `dns-rewrite.mjs:178` | default | ensureDnsRewriteDefaults 返回 — 写过返回 true |  |  | 待对照 |
| 530 | `dns-rewrite.mjs:182` | export | restoreDefaultRules — 导出函数:「恢复默认」只重置两条默认项,其余规则原样保留 |  |  | 待对照 |
| 531 | `dns-rewrite.mjs:183` | default | list — 非数组按空数组后逐条归一化 |  |  | 待对照 |
| 532 | `dns-rewrite.mjs:186` | branch | 规则循环 — 按稳定 id 找默认项 |  |  | 待对照 |
| 533 | `dns-rewrite.mjs:188` | branch | 命中默认 id — 重置为默认值并记录已出现 |  |  | 待对照 |
| 534 | `dns-rewrite.mjs:190` | branch | 默认项补齐循环 — 补齐尚未出现的默认项 |  |  | 待对照 |
| 535 | `dns-rewrite.mjs:191` | branch | 已出现 — 跳过 |  |  | 待对照 |
| 536 | `dns-rewrite.mjs:193` | branch | 用户已建同源规则 — 默认项让位,避免重复源 |  |  | 待对照 |
| 537 | `dns-rewrite.mjs:196` | default | restoreDefaultRules 返回 — 返回新规则列表 |  |  | 待对照 |
| 538 | `dns-upstream.mjs:10` | constant | IPV4_RE — IPv4 严格正则(0-255 每段) |  |  | 待对照 |
| 539 | `dns-upstream.mjs:11` | constant | IPV6_RE — IPv6 粗略正则 /^[0-9a-f:]+$/i |  |  | 待对照 |
| 540 | `dns-upstream.mjs:13` | export | DNS_PROTOCOLS — 导出 ['udp','tcp']:只支持两种协议(DoT/DoH/DoQ 不做) |  |  | 待对照 |
| 541 | `dns-upstream.mjs:14` | export | DEFAULT_DNS_PORT — 导出常量 53 |  |  | 待对照 |
| 542 | `dns-upstream.mjs:15` | export | DEFAULT_DIRECT_UPSTREAM — 导出 '223.5.5.5':国内默认直连上游 |  |  | 待对照 |
| 543 | `dns-upstream.mjs:16` | export | DEFAULT_PROXY_UPSTREAM — 导出 '1.1.1.1':默认代理侧上游 |  |  | 待对照 |
| 544 | `dns-upstream.mjs:19` | export | MAX_DNS_EXTRAS — 导出常量 3:每侧备用上游上限(每个多一轮 evaluate + respond) |  |  | 待对照 |
| 545 | `dns-upstream.mjs:26` | export | WAN_UPSTREAM — 导出 'wan':「上游 DNS」记号(不显示给用户) |  |  | 待对照 |
| 546 | `dns-upstream.mjs:27` | export | isWanUpstream — 导出函数:值 === 'wan' |  |  | 待对照 |
| 547 | `dns-upstream.mjs:32` | export | DNS_REGIONS — 导出 ['cn','intl']:路由器所在地区 |  |  | 待对照 |
| 548 | `dns-upstream.mjs:33` | export | dnsRegionOf — 导出函数:dns.region === 'intl' 返回 intl,否则默认 'cn' |  |  | 待对照 |
| 549 | `dns-upstream.mjs:36` | export | wanFallbackUpstream — 导出函数:读不到系统上游时 intl→1.1.1.1,cn→223.5.5.5 |  |  | 待对照 |
| 550 | `dns-upstream.mjs:39` | export | regionDnsDefaults — 导出函数:按地区给整套 DNS 默认(direct/proxy 上游、协议、端口、备用) |  |  | 待对照 |
| 551 | `dns-upstream.mjs:40` | branch | regionDnsDefaults intl — intl:两侧都用 wan,udp,53,无备用 |  |  | 待对照 |
| 552 | `dns-upstream.mjs:41` | default | regionDnsDefaults cn — cn:直连 wan/udp,代理 1.1.1.1/tcp |  |  | 待对照 |
| 553 | `dns-upstream.mjs:43` | export | regionDnsError — 导出函数:中国大陆时代理侧用上游 DNS 返回错误说明,否则 null |  |  | 待对照 |
| 554 | `dns-upstream.mjs:44` | branch | 无 dns 或 intl — 返回 null |  |  | 待对照 |
| 555 | `dns-upstream.mjs:45` | default | proxyExtras — 非数组按空数组 |  |  | 待对照 |
| 556 | `dns-upstream.mjs:46` | branch | 代理侧用 wan — proxy 或任一备用 server 是 wan → 返回污染错误文案 |  |  | 待对照 |
| 557 | `dns-upstream.mjs:47` | default | regionDnsError — 通过时返回 null |  |  | 待对照 |
| 558 | `dns-upstream.mjs:50` | export | isDnsProtocol — 导出函数:是否 udp / tcp |  |  | 待对照 |
| 559 | `dns-upstream.mjs:51` | export | isValidDnsPort — 导出函数:1..65535 整数 |  |  | 待对照 |
| 560 | `dns-upstream.mjs:52` | export | dnsPortOr — 导出函数:端口合法才用,否则缺省 53 |  |  | 待对照 |
| 561 | `dns-upstream.mjs:53` | export | dnsProtocolOr — 导出函数:协议合法才用,否则用传入 fallback |  |  | 待对照 |
| 562 | `dns-upstream.mjs:55` | export | isValidDnsUpstream — 导出函数:只认裸 IPv4 / IPv6(排除 0.0.0.0 / ::) |  |  | 待对照 |
| 563 | `dns-upstream.mjs:56` | branch | isValidDnsUpstream 类型 — 非字符串返回 false |  |  | 待对照 |
| 564 | `dns-upstream.mjs:58` | branch | isValidDnsUpstream 空 — 空串返回 false |  |  | 待对照 |
| 565 | `dns-upstream.mjs:59` | branch | IPv4 — 匹配 IPv4 且不是 0.0.0.0 |  |  | 待对照 |
| 566 | `dns-upstream.mjs:60` | branch | 无冒号 — 不是 IPv4 又没有冒号 → false |  |  | 待对照 |
| 567 | `dns-upstream.mjs:61` | branch | IPv6 校验 — 字符集 + 非 :: + '::' 最多一处 + 段数 ≤ 8 |  |  | 待对照 |
| 568 | `dns-upstream.mjs:66` | export | normalizeDnsUpstream — 导出函数:DoH 链接 / [IPv6] / 裸地址 → 裸 IP;折不出返回空串 |  |  | 待对照 |
| 569 | `dns-upstream.mjs:67` | branch | normalizeDnsUpstream 类型 — 非字符串返回空串 |  |  | 待对照 |
| 570 | `dns-upstream.mjs:69` | branch | 带协议头 — 匹配 scheme:// 时用 URL().hostname |  |  | 待对照 |
| 571 | `dns-upstream.mjs:70` | branch | URL 解析失败 — catch 返回空串 |  |  | 待对照 |
| 572 | `dns-upstream.mjs:72` | command | host.replace — 去掉方括号 |  |  | 待对照 |
| 573 | `dns-upstream.mjs:73` | default | normalizeDnsUpstream 返回 — 合法返回裸地址,否则空串 |  |  | 待对照 |
| 574 | `dns-upstream.mjs:77` | export | dnsServerEntry — 导出函数:{protocol,server,port} → sing-box DNS server 对象 |  |  | 待对照 |
| 575 | `dns-upstream.mjs:81` | branch | server_port — 端口合法且不是 53 才写 server_port |  |  | 待对照 |
| 576 | `dns-upstream.mjs:82` | branch | detour — 有 detour 才写 |  |  | 待对照 |
| 577 | `dns.mjs:1` | import | DEFAULT_BUILTIN,customOutboundTag,customPolicyActive,customRuleTag,dnsRulesetTags,normalizeRouting,policyOutboundOptions,policyGoesDirect,splitRuleSetConditions — 从 ./routing-model.mjs 导入分流模型函数 |  |  | 待对照 |
| 578 | `dns.mjs:2` | import | normalizeDnsRewrite,rewriteDnsRules,rewriteDnsServer — 从 ./dns-rewrite.mjs 导入 DNS 重写函数 |  |  | 待对照 |
| 579 | `dns.mjs:3` | import | FLIP_FALLBACK_TAG,andRule,flipFlagMap — 从 ./flip.mjs 导入热切换开关与 logical 规则拼装 |  |  | 待对照 |
| 580 | `dns.mjs:4` | import | clientSourceMatch,terminalDnsRedirected — 从 ./client-routes.mjs 导入终端来源匹配 / 是否按终端答 |  |  | 待对照 |
| 581 | `dns.mjs:5` | import | DEFAULT_DNS_PORT,DEFAULT_PROXY_UPSTREAM,MAX_DNS_EXTRAS,WAN_UPSTREAM,dnsPortOr,dnsProtocolOr,dnsRegionOf,dnsServerEntry,isWanUpstream,normalizeDnsUpstream,wanFallbackUpstream — 从 ./dns-upstream.mjs 导入上游 DNS 常量与归一化函数 |  |  | 待对照 |
| 582 | `dns.mjs:22` | export | HTTPS_RR_RULE — 导出冻结常量:HTTPS / SVCB 查询直接回 NOERROR 空应答(避免浏览器等 Type 65 超时) |  |  | 待对照 |
| 583 | `dns.mjs:26` | function | wanServer — 算出「上游 DNS」此刻是哪台:系统上游第一台,读不到按地区回退 |  |  | 待对照 |
| 584 | `dns.mjs:27` | default | wanServer.systemDns — options.systemDns 非数组时按空数组处理 |  |  | 待对照 |
| 585 | `dns.mjs:28` | default | wanServer 返回值 — systemDns[0] \|\| wanFallbackUpstream(dnsRegionOf(profile)) |  |  | 待对照 |
| 586 | `dns.mjs:33` | function | upstreamOf — 档案里的一条上游 → { protocol, server, port, wan } |  |  | 待对照 |
| 587 | `dns.mjs:34` | branch | upstreamOf.server — wan 记号时 server 置空串,否则 normalizeDnsUpstream |  |  | 待对照 |
| 588 | `dns.mjs:35` | branch | upstreamOf wan 分支 — server 为空且原值 / invalid 是 wan → 上游 DNS,固定 udp / 53 / wan=true |  |  | 待对照 |
| 589 | `dns.mjs:36` | default | upstreamOf wan — 返回 { protocol:'udp', server: wanServer(...), port: DEFAULT_DNS_PORT, wan: true } |  |  | 待对照 |
| 590 | `dns.mjs:38` | default | upstreamOf 普通分支 — 协议按 dnsProtocolOr(protocol, fallbackProtocol),地址为空时用 invalid 兜底,端口 dnsPortOr |  |  | 待对照 |
| 591 | `dns.mjs:43` | export | directUpstream — 导出函数:直连侧解析器(档案 dns.direct / directProtocol / directPort,兜底 udp + WAN_UPSTREAM) |  |  | 待对照 |
| 592 | `dns.mjs:44` | default | directUpstream.dns — profile 或 profile.dns 缺失时按空对象处理 |  |  | 待对照 |
| 593 | `dns.mjs:51` | export | directResolverServers — 导出函数:面板进程直连解析用哪些地址(主 + 备用;wan 展开成全部系统上游;非 53 端口写 ip:port) |  |  | 待对照 |
| 594 | `dns.mjs:52` | branch | directResolverServers.wan — systemDns 非数组时按空数组 |  |  | 待对照 |
| 595 | `dns.mjs:53` | function | address — 端口 53 直接返回地址;IPv6 加方括号,其它拼 ip:port |  |  | 待对照 |
| 596 | `dns.mjs:55` | branch | directResolverServers 循环 — 遍历主上游与 directExtraUpstreams |  |  | 待对照 |
| 597 | `dns.mjs:56` | branch | directResolverServers 去重 — up.wan 且系统上游非空时展开全部,否则单条;已存在的不重复加 |  |  | 待对照 |
| 598 | `dns.mjs:60` | function | directServerFor — 主直连解析器条目(tag 'dns-direct') |  |  | 待对照 |
| 599 | `dns.mjs:66` | function | extraUpstreams — 备用上游归一化:上限 MAX_DNS_EXTRAS、去重、非法项跳过 |  |  | 待对照 |
| 600 | `dns.mjs:67` | constant | extraUpstreams.seen — 初始集合含主上游地址,避免备用与主重复 |  |  | 待对照 |
| 601 | `dns.mjs:69` | branch | extraUpstreams 列表截断 — 非数组按空数组,slice(0, MAX_DNS_EXTRAS) 限 3 个 |  |  | 待对照 |
| 602 | `dns.mjs:70` | branch | extraUpstreams 非法项 — 空项或地址既非 wan 也折不出 IP 时 continue |  |  | 待对照 |
| 603 | `dns.mjs:71` | function | upstreamOf — 备用项按 upstreamOf 归一化(invalid 用 WAN_UPSTREAM) |  |  | 待对照 |
| 604 | `dns.mjs:72` | branch | extraUpstreams 去重 — 与已收集地址相同则 continue |  |  | 待对照 |
| 605 | `dns.mjs:73` | command | out.push(up) — 记入已见集合并追加结果 |  |  | 待对照 |
| 606 | `dns.mjs:78` | export | directExtraUpstreams — 导出函数:档案 dns.directExtras 归一化(协议 udp) |  |  | 待对照 |
| 607 | `dns.mjs:83` | export | proxyUpstream — 导出函数:代理侧主上游(档案 dns.proxy / proxyProtocol,兜底 tcp + DEFAULT_PROXY_UPSTREAM) |  |  | 待对照 |
| 608 | `dns.mjs:99` | function | proxyServerFor — 代理解析器条目:交给 dnsServerEntry(upstream, tag, detour) |  |  | 待对照 |
| 609 | `dns.mjs:100` | export | PROXY_RESOLVER_TAG — 导出 'dns-proxy':代理侧解析器主 tag |  |  | 待对照 |
| 610 | `dns.mjs:103` | export | isProxyResolverTag — 导出函数:按 tag 正则识别代理侧解析器(dns-proxy / dns-policy-N / dns-custom-N / dns-client-N,可带 __altN) |  |  | 待对照 |
| 611 | `dns.mjs:108` | export | proxyExtraUpstreams — 导出函数:档案 dns.proxyExtras 归一化(协议 tcp) |  |  | 待对照 |
| 612 | `dns.mjs:111` | function | extraTag — 备用上游 tag:主 tag 后挂 __alt1..N |  |  | 待对照 |
| 613 | `dns.mjs:120` | export | FAKEIP_V4 — 导出 '198.19.0.0/16':FakeIP v4 占位段(避开 OpenClash 的 198.18/16) |  |  | 待对照 |
| 614 | `dns.mjs:121` | export | FAKEIP_V6 — 导出 'fc00::/18':FakeIP v6 占位段 |  |  | 待对照 |
| 615 | `dns.mjs:124` | export | fakeIpCachePath — 导出函数:按地址池隔离 FakeIP 缓存文件名(${base}.fakeip-...,非字母数字替换为 _) |  |  | 待对照 |
| 616 | `dns.mjs:125` | export | FAKEIP_TAG — 导出 'dns-fakeip':FakeIP 解析器 tag |  |  | 待对照 |
| 617 | `dns.mjs:126` | export | dnsFakeIpEnabled — 导出函数:仅当 dns.split !== false 且 dns.fakeIpForProxy === true 时启用 |  |  | 待对照 |
| 618 | `dns.mjs:136` | export | ipv6ProxyMode — 导出函数:返回 off / ipv4 / bypass / node(默认 node) |  |  | 待对照 |
| 619 | `dns.mjs:136` | branch | ipv6ProxyMode — ipv6 关 → 'off';ipv6Proxy==='ipv4' → 'ipv4';==='bypass' → 'bypass';其余 'node' |  |  | 待对照 |
| 620 | `dns.mjs:138` | export | ipv6InTun — 导出函数:ipv6 开启且模式不是 bypass 时 v6 进 tun |  |  | 待对照 |
| 621 | `dns.mjs:143` | function | customDnsMatch — 前置自定义分流一行 → DNS 匹配条件 |  |  | 待对照 |
| 622 | `dns.mjs:144` | branch | customDnsMatch 纯 IP — ipCidr / geoip / port 返回 null(DNS 阶段无 IP / 端口) |  |  | 待对照 |
| 623 | `dns.mjs:146` | branch | customDnsMatch 规则集 — 有规则集 tag 时用 dnsRulesetTags,无域名份则 null |  |  | 待对照 |
| 624 | `dns.mjs:150` | constant | customDnsMatch 字段映射 — domain→domain,domainSuffix→domain_suffix,domainKeyword→domain_keyword |  |  | 待对照 |
| 625 | `dns.mjs:151` | default | customDnsMatch — 不认识的类型返回 null |  |  | 待对照 |
| 626 | `dns.mjs:157` | constant | LOCAL_SUFFIXES — .lan / .local / .home / .internal / .home.arpa:交给本机 dnsmasq 的本地域名后缀 |  |  | 待对照 |
| 627 | `dns.mjs:158` | function | localNameRules — 本地主机名规则:劫持模式返回后缀 + 无点域名正则,其它模式空数组 |  |  | 待对照 |
| 628 | `dns.mjs:159` | branch | localNameRules — dnsMode === 'hijack' 才生成 dns-local 规则 |  |  | 待对照 |
| 629 | `dns.mjs:161` | constant | localServer — 本地解析器 {type:'local', tag:'dns-local'} |  |  | 待对照 |
| 630 | `dns.mjs:166` | export | TERMINAL_DIRECT_TAG — 导出 'dns-terminal-direct':按终端答的直连解析器(不进 dns-direct 入口放行集合) |  |  | 待对照 |
| 631 | `dns.mjs:172` | function | policyDnsRule — 站点集域名类条件 → 一条 DNS 规则(server 可选 + 规则集 + 域名三类) |  |  | 待对照 |
| 632 | `dns.mjs:175` | branch | policyDnsRule.rule_set — 有域名规则集才写 rule_set |  |  | 待对照 |
| 633 | `dns.mjs:176` | branch | policyDnsRule.domain — domain 非空才写 |  |  | 待对照 |
| 634 | `dns.mjs:177` | branch | policyDnsRule.domain_suffix — domainSuffix 非空才写 |  |  | 待对照 |
| 635 | `dns.mjs:178` | branch | policyDnsRule.domain_keyword — domainKeyword 非空才写 |  |  | 待对照 |
| 636 | `dns.mjs:182` | function | hasDomainCondition — 站点集是否有任何域名类条件(规则集域名份 / domain / domainSuffix / domainKeyword) |  |  | 待对照 |
| 637 | `dns.mjs:185` | export | buildDns — 导出函数:buildDnsWithResolvers(...).dns |  |  | 待对照 |
| 638 | `dns.mjs:192` | export | dnsStrategy — 导出函数:ipv6 开启 'prefer_ipv4',否则 'ipv4_only' |  |  | 待对照 |
| 639 | `dns.mjs:194` | export | buildDnsWithResolvers — 导出主函数:生成 dns 段 + 解析器归属表 resolvers + 规则区段 ruleOwners |  |  | 待对照 |
| 640 | `dns.mjs:196` | default | buildDnsWithResolvers.dnsMode — dns.mode 缺省 'hijack' |  |  | 待对照 |
| 641 | `dns.mjs:197` | function | directServer — 主直连解析器(dns-direct) |  |  | 待对照 |
| 642 | `dns.mjs:198` | function | localRules — 本地主机名规则 |  |  | 待对照 |
| 643 | `dns.mjs:199` | branch | localServers — 有本地规则才把 dns-local 服务器加进列表 |  |  | 待对照 |
| 644 | `dns.mjs:204` | default | resolvers — 归属表默认值 { policies:{}, custom:[], clients:[], fallback:'dns-direct' } |  |  | 待对照 |
| 645 | `dns.mjs:208` | constant | ruleOwners — 每条 DNS 规则归属区段 [from,to) 的列表 |  |  | 待对照 |
| 646 | `dns.mjs:209` | function | own — 包住一段规则生成,事后记录 ruleOwners(kind/index/name) |  |  | 待对照 |
| 647 | `dns.mjs:216` | function | rewrite — normalizeDnsRewrite(profile.dns) |  |  | 待对照 |
| 648 | `dns.mjs:217` | branch | rewriteRules — 重写启用时才生成重写规则 |  |  | 待对照 |
| 649 | `dns.mjs:218` | default | filterRules — options.filterRules 缺省空数组 |  |  | 待对照 |
| 650 | `dns.mjs:219` | branch | rewriteServers — 有重写规则才加 dns-rewrite 服务器 |  |  | 待对照 |
| 651 | `dns.mjs:222` | constant | clientRoutes — options.clientRoutes 非数组时按空数组 |  |  | 待对照 |
| 652 | `dns.mjs:223` | constant | terminalDns — 终端分流参数:dnsMode/splitDns/内置直连 / 拒绝 tag,并合并 options.terminalDns |  |  | 待对照 |
| 653 | `dns.mjs:224` | function | answersPerTerminal — 内核是否看得到该终端来源:劫持模式恒真,否则看 terminalDnsRedirected |  |  | 待对照 |
| 654 | `dns.mjs:227` | default | admitInbound — terminalDns.admitDirect 为字符串时用它,否则空串 |  |  | 待对照 |
| 655 | `dns.mjs:228` | branch | terminalLocalRules — dnsmasq 模式下给转进来的终端补本地主机名规则(按来源 + admit 入站) |  |  | 待对照 |
| 656 | `dns.mjs:230` | branch | terminalLocalRules 来源 — clientRoutes 中需要按终端答的生成 clientSourceMatch,过滤空值 |  |  | 待对照 |
| 657 | `dns.mjs:231` | branch | terminalLocalRules admit — admitInbound 存在时加 { inbound:[admitInbound] } 匹配 |  |  | 待对照 |
| 658 | `dns.mjs:234` | branch | !profile.dns.split — 不分流:只返回单台直连解析器的极简配置 |  |  | 待对照 |
| 659 | `dns.mjs:235` | constant | only — 不分流时的 dns:{servers, final:'dns-direct', strategy, reverse_mapping:true} |  |  | 待对照 |
| 660 | `dns.mjs:236` | branch | only.rules — 有重写 / 本地 / 过滤规则时才写 rules |  |  | 待对照 |
| 661 | `dns.mjs:237` | default | 不分流返回 — 返回 { dns: only, resolvers, ruleOwners: [] } |  |  | 待对照 |
| 662 | `dns.mjs:241` | function | proxyUp — 代理侧主上游 |  |  | 待对照 |
| 663 | `dns.mjs:242` | function | proxyExtras — 代理侧备用上游 |  |  | 待对照 |
| 664 | `dns.mjs:243` | function | directExtras — 直连侧备用上游 |  |  | 待对照 |
| 665 | `dns.mjs:244` | function | directExtraServers — 直连备用上游的服务器条目(dns-direct__altN) |  |  | 待对照 |
| 666 | `dns.mjs:247` | function | proxyDetour — 代理侧 detour:上游 DNS(wan)不写,其余先写兜底 selector 名 |  |  | 待对照 |
| 667 | `dns.mjs:248` | constant | servers — 服务器声明顺序:直连主 / 直连备用 / 重写 / 代理主 / 代理备用 |  |  | 待对照 |
| 668 | `dns.mjs:252` | constant | proxyServerFor(proxyUp) — 代理主解析器 dns-proxy(带 detour) |  |  | 待对照 |
| 669 | `dns.mjs:253` | branch | proxyExtras.map — 每个代理备用上游一台(dns-proxy__altN,同 detour) |  |  | 待对照 |
| 670 | `dns.mjs:258` | constant | rules — 规则顺序:重写 → 本地主机名 → 终端本地规则 → HTTPS/SVCB 空应答 → 域名过滤 |  |  | 待对照 |
| 671 | `dns.mjs:260` | constant | terminalDirectServers — 标志:按终端答的直连解析器是否已建 |  |  | 待对照 |
| 672 | `dns.mjs:261` | function | terminalDirect — 惰性建 dns-terminal-direct 解析器组(主 + 备用) |  |  | 待对照 |
| 673 | `dns.mjs:262` | branch | terminalDirect 首次调用 — 未建时 push {...directServer, tag: TERMINAL_DIRECT_TAG} 与备用 |  |  | 待对照 |
| 674 | `dns.mjs:266` | default | terminalDirect 返回 — 返回 TERMINAL_DIRECT_TAG |  |  | 待对照 |
| 675 | `dns.mjs:280` | default | builtin — options.builtin 缺省 DEFAULT_BUILTIN |  |  | 待对照 |
| 676 | `dns.mjs:281` | function | members — policyOutboundOptions(options.groupTags, builtin):selector 成员表 |  |  | 待对照 |
| 677 | `dns.mjs:282` | default | selections — options.selections 非对象时按空对象 |  |  | 待对照 |
| 678 | `dns.mjs:283` | function | goesDirect — policyGoesDirect:站点集此刻是否走直连 |  |  | 待对照 |
| 679 | `dns.mjs:285` | default | ruleLists — options.ruleLists 非对象时按空对象(按老样子引用规则集) |  |  | 待对照 |
| 680 | `dns.mjs:291` | function | fakeIp — dnsFakeIpEnabled(profile) |  |  | 待对照 |
| 681 | `dns.mjs:296` | branch | proxyV4Only — ipv6ProxyMode === 'ipv4' 时走代理的 AAAA 直接回空 |  |  | 待对照 |
| 682 | `dns.mjs:299` | branch | fakeIpTypes — ipv6ProxyMode==='node' 时 ['A','AAAA'],否则 ['A'] |  |  | 待对照 |
| 683 | `dns.mjs:300` | function | emptyAAAA — 生成 AAAA NOERROR 空应答规则(predefined 动作) |  |  | 待对照 |
| 684 | `dns.mjs:310` | constant | raceSeq — 竞速响应 tag 序号(整份配置唯一) |  |  | 待对照 |
| 685 | `dns.mjs:311` | function | pushRaceOrPlain — 主 / 备用上游并发竞速:无备用时退化成一条普通规则 |  |  | 待对照 |
| 686 | `dns.mjs:312` | branch | pushRaceOrPlain 无备用 — extras 为空 → 直接 push 一条普通规则 |  |  | 待对照 |
| 687 | `dns.mjs:316` | constant | pushRaceOrPlain.servers — 主 tag + 各备用 tag 列表 |  |  | 待对照 |
| 688 | `dns.mjs:318` | function | responseTag — evaluate 响应 tag:race-<round>-<i> |  |  | 待对照 |
| 689 | `dns.mjs:319` | branch | pushRaceOrPlain evaluate — 每台上游一条 action:'evaluate' 规则 |  |  | 待对照 |
| 690 | `dns.mjs:322` | branch | pushRaceOrPlain respond — match_response + response_rcode NOERROR + race:true 的 respond 规则 |  |  | 待对照 |
| 691 | `dns.mjs:324` | default | pushRaceOrPlain 兜底 — 都没给出 NOERROR 时落回主上游普通规则 |  |  | 待对照 |
| 692 | `dns.mjs:326` | function | pushProxyRule — 代理侧规则:拆规则集后依次插 AAAA 空应答(可选)/ FakeIP / 真实解析 |  |  | 待对照 |
| 693 | `dns.mjs:327` | branch | pushProxyRule 拆分 — splitRuleSetConditions 拆成多段,每段各插一套规则 |  |  | 待对照 |
| 694 | `dns.mjs:328` | branch | pushProxyRule proxyV4Only — 插 AAAA 空应答规则 |  |  | 待对照 |
| 695 | `dns.mjs:329` | branch | pushProxyRule fakeIp — 插 FakeIP 占位地址规则(query_type=fakeIpTypes) |  |  | 待对照 |
| 696 | `dns.mjs:330` | command | pushRaceOrPlain(proxy) — 真实代理解析规则(带竞速) |  |  | 待对照 |
| 697 | `dns.mjs:336` | function | flipFlags — flipFlagMap(conf):站点集 → 热切换开关规则集 tag |  |  | 待对照 |
| 698 | `dns.mjs:337` | function | pushFlipPair — 站点集成对规则:包开关的代理支 + 紧跟直连支,翻面只换文件 |  |  | 待对照 |
| 699 | `dns.mjs:338` | branch | pushFlipPair 拆分 — splitRuleSetConditions 每段成对写 |  |  | 待对照 |
| 700 | `dns.mjs:339` | branch | pushFlipPair proxyV4Only — AAAA + 开关的 logical 空应答 |  |  | 待对照 |
| 701 | `dns.mjs:341` | branch | pushFlipPair fakeIp — FakeIP 支同样挂开关 |  |  | 待对照 |
| 702 | `dns.mjs:342` | command | pushRaceOrPlain(andRule) — 代理支:part AND 开关 → 代理解析器 |  |  | 待对照 |
| 703 | `dns.mjs:343` | command | pushRaceOrPlain(dns-direct) — 直连支:同条件 → dns-direct(带直连备用竞速) |  |  | 待对照 |
| 704 | `dns.mjs:348` | constant | bypassFrom — 记录「不进内核」终端规则的起点下标 |  |  | 待对照 |
| 705 | `dns.mjs:349` | branch | admitInbound — 白名单入站的查询一律直连解析(排在前置自定义分流前) |  |  | 待对照 |
| 706 | `dns.mjs:350` | branch | clientRoutes 循环(不进内核) — 遍历终端分流规则 |  |  | 待对照 |
| 707 | `dns.mjs:351` | branch | cr.bypass 过滤 — bypass !== true 或该终端答案内核看不到时 continue |  |  | 待对照 |
| 708 | `dns.mjs:352` | function | clientSourceMatch — 来源匹配条件(IP 或 MAC) |  |  | 待对照 |
| 709 | `dns.mjs:353` | branch | match 为空 — 无来源条件则 continue |  |  | 待对照 |
| 710 | `dns.mjs:354` | command | pushRaceOrPlain(terminalDirect) — 不进内核终端 → dns-terminal-direct |  |  | 待对照 |
| 711 | `dns.mjs:355` | branch | match.source_ip_cidr — 按 IP 的来源记进 resolvers.clients |  |  | 待对照 |
| 712 | `dns.mjs:357` | branch | rules.length > bypassFrom — 有新增规则时登记 ruleOwners(kind:'client') |  |  | 待对照 |
| 713 | `dns.mjs:359` | branch | customPolicyActive(custom) — 前置自定义分流逐行生成 DNS 规则,按行记规则区段 |  |  | 待对照 |
| 714 | `dns.mjs:360` | branch | custom.rules.forEach — 每行 own('custom', index) 包住 |  |  | 待对照 |
| 715 | `dns.mjs:362` | branch | customDnsMatch 结果 — 无 DNS 条件 → resolvers.custom 记 null |  |  | 待对照 |
| 716 | `dns.mjs:363` | function | target — customOutboundTag(rule, builtin) |  |  | 待对照 |
| 717 | `dns.mjs:364` | branch | target === builtin.direct — 直连出口 → dns-direct,resolvers 记 'dns-direct' |  |  | 待对照 |
| 718 | `dns.mjs:370` | branch | target === builtin.block — 拒绝出口 → action:'reject',resolvers 记 null |  |  | 待对照 |
| 719 | `dns.mjs:371` | command | rules.push(reject) — 拒绝行生成 DNS reject 规则 |  |  | 待对照 |
| 720 | `dns.mjs:375` | command | pushProxyRule(PROXY_RESOLVER_TAG) — 其余出口走代理侧解析 |  |  | 待对照 |
| 721 | `dns.mjs:382` | constant | dh — options.directHosts:直接写进规则的直连地址 |  |  | 待对照 |
| 722 | `dns.mjs:383` | branch | options.directHostSets — 部署路径引用域名规则集(directHosts 区段) |  |  | 待对照 |
| 723 | `dns.mjs:385` | branch | dh.domains.length — 测试路径把域名直接写进规则 |  |  | 待对照 |
| 724 | `dns.mjs:393` | constant | clientFrom — 记录终端分流(指定出口)规则起点 |  |  | 待对照 |
| 725 | `dns.mjs:395` | branch | clientRoutes 循环(按出口) — 遍历终端分流规则 |  |  | 待对照 |
| 726 | `dns.mjs:396` | branch | cr.bypass 排除 — 不进内核的已在前一节答过,跳过 |  |  | 待对照 |
| 727 | `dns.mjs:398` | function | clientSourceMatch — 来源匹配条件 |  |  | 待对照 |
| 728 | `dns.mjs:399` | branch | !match \|\| !cr.outbound — 缺来源或缺出口跳过 |  |  | 待对照 |
| 729 | `dns.mjs:401` | branch | byIp — 按 IP 来源才记 resolvers.clients |  |  | 待对照 |
| 730 | `dns.mjs:402` | branch | cr.outbound === builtin.block — 出口拒绝 → DNS reject |  |  | 待对照 |
| 731 | `dns.mjs:406` | branch | cr.outbound === builtin.direct — 出口直连 → dns-terminal-direct |  |  | 待对照 |
| 732 | `dns.mjs:408` | branch | byIp(直连) — 按 IP 时记 resolvers.clients(TERMINAL_DIRECT_TAG) |  |  | 待对照 |
| 733 | `dns.mjs:411` | branch | knownOutbounds 校验 — 出口不在配置里则跳过 |  |  | 待对照 |
| 734 | `dns.mjs:412` | command | pushProxyRule(PROXY_RESOLVER_TAG) — 其余出口走代理侧解析 |  |  | 待对照 |
| 735 | `dns.mjs:413` | branch | byIp(代理) — 按 IP 时记 resolvers.clients(PROXY_RESOLVER_TAG) |  |  | 待对照 |
| 736 | `dns.mjs:417` | branch | rules.length > clientFrom — 登记终端分流规则区段(kind:'client') |  |  | 待对照 |
| 737 | `dns.mjs:419` | branch | activePolicies.forEach — 每个站点集一组 DNS 规则 |  |  | 待对照 |
| 738 | `dns.mjs:420` | branch | !hasDomainCondition — 只按 IP 的站点集不进 DNS 规则 |  |  | 待对照 |
| 739 | `dns.mjs:422` | command | own('policy') — 成对规则(代理支挂开关 + 直连支) |  |  | 待对照 |
| 740 | `dns.mjs:423` | branch | resolvers.policies — 按此刻选择记该站点集用 dns-direct 还是 dns-proxy |  |  | 待对照 |
| 741 | `dns.mjs:425` | constant | fallbackFrom — 兜底规则起点 |  |  | 待对照 |
| 742 | `dns.mjs:427` | function | fallbackDirect — 兜底此刻是否走直连 |  |  | 待对照 |
| 743 | `dns.mjs:428` | default | resolvers.fallback — 走直连记 'dns-direct',否则记 PROXY_RESOLVER_TAG |  |  | 待对照 |
| 744 | `dns.mjs:431` | branch | proxyV4Only(兜底) — 兜底开关 OPEN 时 AAAA 回空(final 写不了条件,单独写) |  |  | 待对照 |
| 745 | `dns.mjs:432` | branch | fakeIp(兜底) — FakeIP 服务器与兜底 A/AAAA 占位规则 |  |  | 待对照 |
| 746 | `dns.mjs:435` | branch | fakeip server inet6_range — ipv6ProxyMode==='node' 才写 inet6_range:FAKEIP_V6 |  |  | 待对照 |
| 747 | `dns.mjs:437` | command | fakeip fallback rule — 兜底开关 + fakeIpTypes → FAKEIP_TAG |  |  | 待对照 |
| 748 | `dns.mjs:440` | command | pushRaceOrPlain(fallback proxy) — 兜底代理支真实解析器(挂在兜底开关上) |  |  | 待对照 |
| 749 | `dns.mjs:441` | branch | localServers/terminalLocalRules — 需要本地解析时补 dns-local 服务器 |  |  | 待对照 |
| 750 | `dns.mjs:445` | branch | directExtras.length — 直连备用上游存在时在规则表末尾补无条件竞速段 |  |  | 待对照 |
| 751 | `dns.mjs:446` | constant | tags — 竞速 tag:dns-direct + 各 dns-direct__altN |  |  | 待对照 |
| 752 | `dns.mjs:448` | command | rules.push(evaluate) — 每条无条件下发 evaluate |  |  | 待对照 |
| 753 | `dns.mjs:449` | command | rules.push(respond) — match_response + NOERROR + race:true |  |  | 待对照 |
| 754 | `dns.mjs:451` | branch | rules.length > fallbackFrom — 登记兜底规则区段(kind:'fallback') |  |  | 待对照 |
| 755 | `dns.mjs:456` | default | dns.final — final 固定 'dns-direct' |  |  | 待对照 |
| 756 | `dns.mjs:457` | constant | dns.strategy — strategy 取 dnsStrategy(profile) |  |  | 待对照 |
| 757 | `dns.mjs:458` | default | dns.reverse_mapping — reverse_mapping 固定 true |  |  | 待对照 |
| 758 | `dns.mjs:460` | default | buildDnsWithResolvers 返回 — 返回 { dns, resolvers, ruleOwners } |  |  | 待对照 |
| 759 | `dns.mjs:469` | export | applyProxyUpstreamRoutes — 导出函数:把目标分流对代理侧上游的判定写进 dns.servers 的 detour,返回每台解析器最终 detour |  |  | 待对照 |
| 760 | `dns.mjs:470` | default | servers — config.dns.servers 非数组时按空数组 |  |  | 待对照 |
| 761 | `dns.mjs:472` | branch | servers 循环 — 遍历 dns.servers |  |  | 待对照 |
| 762 | `dns.mjs:473` | branch | tag 过滤 — 只处理 dns-proxy 与 dns-proxy__altN |  |  | 待对照 |
| 763 | `dns.mjs:474` | default | port — server_port 缺省 DEFAULT_DNS_PORT |  |  | 待对照 |
| 764 | `dns.mjs:475` | function | route — 按地址 + 端口在 routes 里找判定结果 |  |  | 待对照 |
| 765 | `dns.mjs:476` | branch | route && !route.error — 有判定且无错误才应用 |  |  | 待对照 |
| 766 | `dns.mjs:477` | branch | route.reject — 拒绝 → detour 到内置拒绝 |  |  | 待对照 |
| 767 | `dns.mjs:478` | branch | 无出口或直连 — delete detour(默认出站就是直连) |  |  | 待对照 |
| 768 | `dns.mjs:479` | default | route.outbound — 其余 detour 到判定出口 |  |  | 待对照 |
| 769 | `dns.mjs:481` | command | applied.push — 记录 {tag, server, port, detour} |  |  | 待对照 |
| 770 | `dns.mjs:483` | default | applyProxyUpstreamRoutes 返回 — 返回 applied 数组 |  |  | 待对照 |
| 771 | `dns.mjs:492` | export | dnsPolicyClasses — 导出函数:每个有域名条件的站点集 / 兜底判成 'direct' 或 'proxy'(落 config.meta.json 用于翻面对比) |  |  | 待对照 |
| 772 | `dns.mjs:494` | function | klass — policyGoesDirect → 'direct' / 'proxy' |  |  | 待对照 |
| 773 | `dns.mjs:496` | branch | activePolicies 循环 — 遍历站点集 |  |  | 待对照 |
| 774 | `dns.mjs:497` | branch | !hasDomainCondition — 无域名条件的不进表 |  |  | 待对照 |
| 775 | `dns.mjs:500` | default | out[fallback] — 兜底也记一类 |  |  | 待对照 |
| 776 | `dns.mjs:501` | default | dnsPolicyClasses 返回 — 返回 { 站点集名: 'direct'\|'proxy' } |  |  | 待对照 |
| 777 | `node-dns.mjs:1` | import | net — 从 node:net 导入 net(IP / URL 处理) |  |  | 待对照 |
| 778 | `node-dns.mjs:12` | export | NODE_DNS_TAG_PREFIX — 导出 'dns-sub-':节点专用解析器 tag 前缀(诊断包按它抹掉私有路径) |  |  | 待对照 |
| 779 | `node-dns.mjs:14` | function | parseDohUrl — 解析 DoH 地址 → { host, port, path },非法返回 null |  |  | 待对照 |
| 780 | `node-dns.mjs:16` | branch | URL 解析 — try new URL,失败返回 null |  |  | 待对照 |
| 781 | `node-dns.mjs:17` | branch | 合法性校验 — 必须 https、有 hostname、无用户名密码、无 hash |  |  | 待对照 |
| 782 | `node-dns.mjs:19` | default | parseDohUrl 返回 — 端口缺省 443,path 由 pathname + search 组成 |  |  | 待对照 |
| 783 | `node-dns.mjs:23` | export | validateNodeDns — 导出函数:保存前校验 nodeDns,合法返回 null |  |  | 待对照 |
| 784 | `node-dns.mjs:24` | default | validateNodeDns 空 — null / undefined 表示不用专用解析器 |  |  | 待对照 |
| 785 | `node-dns.mjs:25` | branch | 类型校验 — 非对象 / 数组 → 'nodeDns must be an object' |  |  | 待对照 |
| 786 | `node-dns.mjs:28` | branch | url 类型 — 有 url 但不是字符串报错 |  |  | 待对照 |
| 787 | `node-dns.mjs:29` | branch | bootstrap 类型 — 有 bootstrap 但不是字符串报错 |  |  | 待对照 |
| 788 | `node-dns.mjs:30` | branch | url 为空 — 有 bootstrap 时 url 必填,否则通过 |  |  | 待对照 |
| 789 | `node-dns.mjs:31` | branch | url 长度 — 超过 2048 报错 |  |  | 待对照 |
| 790 | `node-dns.mjs:33` | branch | 非 https — parseDohUrl 失败 → 报必须是 https DoH 地址 |  |  | 待对照 |
| 791 | `node-dns.mjs:34` | branch | bootstrap 非 IP — net.isIP 失败报错 |  |  | 待对照 |
| 792 | `node-dns.mjs:35` | branch | DoH 是域名却没 bootstrap — 报 bootstrap 必填 |  |  | 待对照 |
| 793 | `node-dns.mjs:36` | default | validateNodeDns 通过 — 返回 null |  |  | 待对照 |
| 794 | `node-dns.mjs:40` | export | normalizeNodeDns — 导出函数:归一化存下来的形状,没配返回 null |  |  | 待对照 |
| 795 | `node-dns.mjs:43` | branch | url 为空或校验失败 — 返回 null |  |  | 待对照 |
| 796 | `node-dns.mjs:44` | branch | bootstrap — 字符串才保留 |  |  | 待对照 |
| 797 | `node-dns.mjs:45` | default | normalizeNodeDns 返回 — 总有 url,有 bootstrap 才带 |  |  | 待对照 |
| 798 | `node-dns.mjs:48` | function | safeId — 订阅 id 转 tag 安全字符并截到 40 位 |  |  | 待对照 |
| 799 | `node-dns.mjs:51` | export | nodeDnsServers — 导出函数:一份 nodeDns → 内核 DNS 服务器(DoH 一台,域名地址时再加 bootstrap) |  |  | 待对照 |
| 800 | `node-dns.mjs:52` | constant | conf — 归一化后的 nodeDns |  |  | 待对照 |
| 801 | `node-dns.mjs:53` | branch | 未配置 — 返回 null |  |  | 待对照 |
| 802 | `node-dns.mjs:54` | constant | host/port/path — 由 parseDohUrl 解出 |  |  | 待对照 |
| 803 | `node-dns.mjs:55` | constant | tag — 'dns-sub-<safeId(id)>',稳定 |  |  | 待对照 |
| 804 | `node-dns.mjs:56` | branch | needsBootstrap — host 不是 IP 时需要 bootstrap 解析器 |  |  | 待对照 |
| 805 | `node-dns.mjs:61` | branch | server_port — 非 443 才写 |  |  | 待对照 |
| 806 | `node-dns.mjs:62` | branch | path — 不是默认 '/dns-query' 才写 |  |  | 待对照 |
| 807 | `node-dns.mjs:63` | branch | domain_resolver — 需要 bootstrap 时 DoH 指向 '<tag>-bootstrap' |  |  | 待对照 |
| 808 | `node-dns.mjs:65` | default | nodeDnsServers.servers — 需要 bootstrap 时 [doh, udp bootstrap],否则 [doh] |  |  | 待对照 |
| 809 | `node-dns.mjs:70` | export | planNodeDns — 导出函数:所有订阅的专用解析器 → { servers, bySubscription } |  |  | 待对照 |
| 810 | `node-dns.mjs:71` | constant | servers — 要加的 DNS 服务器列表 |  |  | 待对照 |
| 811 | `node-dns.mjs:72` | constant | bySubscription — 订阅 id → DoH tag 的 Map |  |  | 待对照 |
| 812 | `node-dns.mjs:73` | branch | subscriptions 循环 — 非数组按空数组 |  |  | 待对照 |
| 813 | `node-dns.mjs:74` | branch | 订阅停用 — enabled === false 跳过 |  |  | 待对照 |
| 814 | `node-dns.mjs:75` | branch | plan — 没配专用解析器跳过 |  |  | 待对照 |
| 815 | `node-dns.mjs:77` | command | servers.push — 合并该订阅的服务器 |  |  | 待对照 |
| 816 | `node-dns.mjs:78` | command | bySubscription.set — 记录订阅 → tag |  |  | 待对照 |
| 817 | `node-dns.mjs:80` | default | planNodeDns 返回 — { servers, bySubscription } |  |  | 待对照 |
| 818 | `node-dns.mjs:84` | export | withNodeResolver — 导出函数:给服务器是域名的节点出站挂 domain_resolver |  |  | 待对照 |
| 819 | `node-dns.mjs:85` | default | withNodeResolver 不挂 — 无 tag / 无出站 / 服务器为空 / 服务器是 IP 时原样返回 |  |  | 待对照 |
| 820 | `node-dns.mjs:86` | default | withNodeResolver 返回 — 返回 { ...outbound, domain_resolver: tag } |  |  | 待对照 |
| 821 | `routing-model.mjs:1` | import | createHash — 从 node:crypto 导入 createHash(分流指纹) |  |  | 待对照 |
| 822 | `routing-model.mjs:2` | import | dnsmasqSafeDomain — 从 ./dns-names.mjs 导入 dnsmasq 可用域名规范化 |  |  | 待对照 |
| 823 | `routing-model.mjs:3` | import | RULE_LIST_IP_SUFFIX,isRuleListTag,listTagForUrl,ruleListIpTag — 从 ./rule-list.mjs 导入规则集链接命名函数 |  |  | 待对照 |
| 824 | `routing-model.mjs:4` | import | stripShareGuardText — 从 ./client-routes.mjs 导入共享网络前提文本剥离 |  |  | 待对照 |
| 825 | `routing-model.mjs:29` | export | CN_RULESETS — 导出冻结常量 ['geosite-cn','geoip-cn'] |  |  | 待对照 |
| 826 | `routing-model.mjs:38` | export | REGION_RULE_TYPES — 导出地区规则类型 geosite/geoip/domain/domainSuffix/ipcidr |  |  | 待对照 |
| 827 | `routing-model.mjs:39` | export | REGION_RULE_ACTIONS — 导出地区规则动作 direct/proxy |  |  | 待对照 |
| 828 | `routing-model.mjs:45` | function | cnRules — 生成 cn 的两条地区规则(geosite/geoip + 动作) |  |  | 待对照 |
| 829 | `routing-model.mjs:49` | constant | BUILTIN_REGIONS — 三个内置地区 cn / hkmo / other(规则 + catchAll) |  |  | 待对照 |
| 830 | `routing-model.mjs:60` | export | ntpDirectRule — 导出函数:NTP 直连规则 { network:'udp', port:[123], outbound } |  |  | 待对照 |
| 831 | `routing-model.mjs:61` | export | isNtpDirectRule — 导出函数:按同一形状识别 NTP 直连规则(规则页归属用) |  |  | 待对照 |
| 832 | `routing-model.mjs:62` | branch | isNtpDirectRule — udp + port 只有 123 + 无 port_range + 只有已知键 |  |  | 待对照 |
| 833 | `routing-model.mjs:66` | constant | REGION_MODE_TO_ID — 老字段 regionMode → 内置地区 id 映射 |  |  | 待对照 |
| 834 | `routing-model.mjs:70` | export | REJECT_TAG — 导出 'block':内置拒绝出站 tag |  |  | 待对照 |
| 835 | `routing-model.mjs:74` | export | FALLBACK_TAG — 导出 '其他':兜底站点集名(即内核出站 tag) |  |  | 待对照 |
| 836 | `routing-model.mjs:75` | export | FALLBACK_ICON — 导出 'globe:earth-meridians':兜底图标 |  |  | 待对照 |
| 837 | `routing-model.mjs:83` | export | CUSTOM_POLICY_NAME — 导出 '前置自定义分流':固定置顶的条目名 |  |  | 待对照 |
| 838 | `routing-model.mjs:86` | export | CUSTOM_POLICY_ICON — 导出 'misc:pin':前置自定义分流默认图标 |  |  | 待对照 |
| 839 | `routing-model.mjs:93` | export | CUSTOM_RULE_TYPES — 导出一行可用的条件类型:domainSuffix/domain/domainKeyword/ipCidr/geosite/geoip/ruleUrl/ruleset/port |  |  | 待对照 |
| 840 | `routing-model.mjs:99` | export | parsePortSpec — 导出函数:端口写法 → { port, port_range },任一项写错整行返回 null |  |  | 待对照 |
| 841 | `routing-model.mjs:102` | branch | parsePortSpec 分词 — 按逗号 / 空白切分并去空 |  |  | 待对照 |
| 842 | `routing-model.mjs:103` | default | parsePortSpec 空值 — 没有 token 时返回 null |  |  | 待对照 |
| 843 | `routing-model.mjs:104` | function | inRange — 1..65535 整数校验 |  |  | 待对照 |
| 844 | `routing-model.mjs:105` | branch | parsePortSpec 循环 — 逐个 token 解析 |  |  | 待对照 |
| 845 | `routing-model.mjs:107` | default | parsePortSpec 格式错 — 不匹配 /^(\d{1,5})(-(\d{1,5}))?$/ 返回 null |  |  | 待对照 |
| 846 | `routing-model.mjs:110` | default | parsePortSpec 越界 — 任一端越界或 a>b 返回 null |  |  | 待对照 |
| 847 | `routing-model.mjs:111` | branch | a === b — 单端口进 port |  |  | 待对照 |
| 848 | `routing-model.mjs:112` | branch | a < b — 范围写成 'a:b' 进 port_range |  |  | 待对照 |
| 849 | `routing-model.mjs:114` | default | parsePortSpec 返回 — 只带有值的字段;都空则返回 {} |  |  | 待对照 |
| 850 | `routing-model.mjs:120` | function | isNonEmptyString — 非空字符串判断(去空白后长度 > 0) |  |  | 待对照 |
| 851 | `routing-model.mjs:121` | function | strList — 数组 → 去空、trim 的字符串列表;非数组返回 [] |  |  | 待对照 |
| 852 | `routing-model.mjs:123` | constant | TARGETS — ['direct','proxy'] |  |  | 待对照 |
| 853 | `routing-model.mjs:129` | constant | availableGeoTags — 随包规则库清单(默认 null = 不筛) |  |  | 待对照 |
| 854 | `routing-model.mjs:130` | export | setAvailableGeoTags — 导出函数:登记随包 geosite/geoip 清单 |  |  | 待对照 |
| 855 | `routing-model.mjs:131` | export | geoRulesetAvailable — 导出函数:未登记 / 非 geo 前缀 / 清单里有 → true |  |  | 待对照 |
| 856 | `routing-model.mjs:134` | export | regionRuleTag — 导出函数:geosite/geoip 规则 → 'geosite-x' / 'geoip-x',其余空串 |  |  | 待对照 |
| 857 | `routing-model.mjs:137` | function | normalizeRegionRule — 归一化一条地区规则 |  |  | 待对照 |
| 858 | `routing-model.mjs:138` | branch | normalizeRegionRule 非对象 — 返回 null |  |  | 待对照 |
| 859 | `routing-model.mjs:139` | branch | normalizeRegionRule 未知类型 — 返回 null |  |  | 待对照 |
| 860 | `routing-model.mjs:140` | branch | normalizeRegionRule 空值 — 返回 null |  |  | 待对照 |
| 861 | `routing-model.mjs:144` | default | normalizeRegionRule.action — 动作缺省 'direct' |  |  | 待对照 |
| 862 | `routing-model.mjs:150` | function | migrateRegionRules — 老地区形状(rulesets + target)→ 规则表 |  |  | 待对照 |
| 863 | `routing-model.mjs:151` | default | migrateRegionRules.target — target 缺省 'direct' |  |  | 待对照 |
| 864 | `routing-model.mjs:153` | branch | tag 前缀 — geoip- 前缀 → geoip,其余 geosite |  |  | 待对照 |
| 865 | `routing-model.mjs:154` | branch | value 截取 — 去掉类型前缀,否则整段当值 |  |  | 待对照 |
| 866 | `routing-model.mjs:159` | export | normalizeRegion — 导出函数:归一化地区(id / name / rules / catchAll) |  |  | 待对照 |
| 867 | `routing-model.mjs:160` | default | normalizeRegion.id — 缺省 'region-<index>' |  |  | 待对照 |
| 868 | `routing-model.mjs:161` | default | normalizeRegion.name — 缺省 '地区-<index+1>' |  |  | 待对照 |
| 869 | `routing-model.mjs:162` | branch | normalizeRegion.rules — 有 rules 则逐条归一化,否则走 migrateRegionRules |  |  | 待对照 |
| 870 | `routing-model.mjs:165` | default | normalizeRegion.catchAll — catchAll → 老 fallback → 默认 'proxy' |  |  | 待对照 |
| 871 | `routing-model.mjs:172` | export | normalizePolicy — 导出函数:归一化站点集(id/name/icon/default/enabled/规则集/域名/IP/备注) |  |  | 待对照 |
| 872 | `routing-model.mjs:176` | function | ruleUrls — 只收 http(s) 开头的规则集链接 |  |  | 待对照 |
| 873 | `routing-model.mjs:177` | function | allRulesets — rulesets + 链接折算出的 tag,去重 |  |  | 待对照 |
| 874 | `routing-model.mjs:178` | function | missingRulesets — 随包清单里没有的规则集 |  |  | 待对照 |
| 875 | `routing-model.mjs:180` | default | normalizePolicy.id — 缺省 'policy-<index>' |  |  | 待对照 |
| 876 | `routing-model.mjs:181` | default | normalizePolicy.name — 缺省 '策略-<index+1>' |  |  | 待对照 |
| 877 | `routing-model.mjs:183` | default | normalizePolicy.icon — 缺省空串(纯界面字段,不进内核) |  |  | 待对照 |
| 878 | `routing-model.mjs:185` | default | normalizePolicy.default — 缺省空串,由 config.mjs 用成员表第一项兜底 |  |  | 待对照 |
| 879 | `routing-model.mjs:187` | default | normalizePolicy.enabled — enabled !== false,默认启用 |  |  | 待对照 |
| 880 | `routing-model.mjs:189` | branch | normalizePolicy.rulesets — 有缺失时过滤掉不可用规则集,否则原样 |  |  | 待对照 |
| 881 | `routing-model.mjs:196` | branch | missingRulesets 字段 — 有缺失才带 missingRulesets |  |  | 待对照 |
| 882 | `routing-model.mjs:201` | export | NOTE_MAX — 导出常量 60:备注最大长度 |  |  | 待对照 |
| 883 | `routing-model.mjs:202` | export | normalizeNotes — 导出函数:备注表 { '类型:值': '一句话' } 归一化 |  |  | 待对照 |
| 884 | `routing-model.mjs:204` | branch | normalizeNotes 非对象 — 返回空对象 |  |  | 待对照 |
| 885 | `routing-model.mjs:206` | branch | normalizeNotes 非法项 — 键或值为空的跳过 |  |  | 待对照 |
| 886 | `routing-model.mjs:214` | export | CN_DIRECT_POLICY_SEED — 导出全新安装的种子站点集「中国大陆·直连」 |  |  | 待对照 |
| 887 | `routing-model.mjs:225` | export | routingFingerprint — 导出函数:归一化后 sha256 取前 16 位作为分流指纹(排除 default/fallbackDefault/notes/note) |  |  | 待对照 |
| 888 | `routing-model.mjs:229` | export | DEFAULT_BUILTIN — 导出默认内置 { direct:'direct', block:'block', directEnabled:true, blockEnabled:true } |  |  | 待对照 |
| 889 | `routing-model.mjs:234` | function | normalizeCustomRule — 归一化前置自定义分流的一行 |  |  | 待对照 |
| 890 | `routing-model.mjs:235` | branch | normalizeCustomRule 非对象 — 返回 null |  |  | 待对照 |
| 891 | `routing-model.mjs:236` | branch | normalizeCustomRule 类型 — 不认识的类型返回 null |  |  | 待对照 |
| 892 | `routing-model.mjs:237` | branch | normalizeCustomRule 值 / 出口 — 值或出口为空返回 null(空条件会匹配全部) |  |  | 待对照 |
| 893 | `routing-model.mjs:240` | branch | ruleUrl 校验 — 不是 http(s) 网址返回 null |  |  | 待对照 |
| 894 | `routing-model.mjs:242` | branch | port 校验 — parsePortSpec 失败返回 null |  |  | 待对照 |
| 895 | `routing-model.mjs:243` | default | normalizeCustomRule.note — 备注截到 NOTE_MAX,空则不写 |  |  | 待对照 |
| 896 | `routing-model.mjs:247` | export | normalizeCustomPolicy — 导出函数:归一化前置自定义分流(name/icon/iconScale/enabled/rules/missingRulesets) |  |  | 待对照 |
| 897 | `routing-model.mjs:249` | branch | normalizeCustomPolicy.rules — 非数组按空数组,逐行归一化后过滤 null |  |  | 待对照 |
| 898 | `routing-model.mjs:251` | function | missingRulesets — 列出行引用的、随包清单里没有的规则集 |  |  | 待对照 |
| 899 | `routing-model.mjs:253` | default | custom.name — 缺省 CUSTOM_POLICY_NAME |  |  | 待对照 |
| 900 | `routing-model.mjs:254` | default | custom.icon — 缺省 CUSTOM_POLICY_ICON |  |  | 待对照 |
| 901 | `routing-model.mjs:255` | default | custom.iconScale — 缺省 0 |  |  | 待对照 |
| 902 | `routing-model.mjs:256` | default | custom.enabled — enabled !== false,默认启用 |  |  | 待对照 |
| 903 | `routing-model.mjs:258` | branch | custom.rules 过滤 — 有缺失时过滤掉引用不可用规则集的行 |  |  | 待对照 |
| 904 | `routing-model.mjs:263` | export | customPolicyActive — 导出函数:前置自定义分流存在、启用且规则非空 |  |  | 待对照 |
| 905 | `routing-model.mjs:267` | export | customRuleTag — 导出一行引用的规则集 tag(域名 / IP 纯条件返回空串) |  |  | 待对照 |
| 906 | `routing-model.mjs:268` | branch | customRuleTag geosite/geoip — 返回 '<type>-<value>' |  |  | 待对照 |
| 907 | `routing-model.mjs:269` | branch | customRuleTag ruleset — 原样返回 value |  |  | 待对照 |
| 908 | `routing-model.mjs:270` | branch | customRuleTag ruleUrl — listTagForUrl(value) |  |  | 待对照 |
| 909 | `routing-model.mjs:271` | default | customRuleTag — 其余返回空串 |  |  | 待对照 |
| 910 | `routing-model.mjs:275` | export | customOutboundTag — 导出函数:占位出口 direct/block 换算成内置出站实际 tag |  |  | 待对照 |
| 911 | `routing-model.mjs:280` | export | collectRuleListUrls — 导出函数:整份档案用到的规则集链接(部署时下载编译),停用站点集不算 |  |  | 待对照 |
| 912 | `routing-model.mjs:281` | constant | seen — url → tag 的 Map |  |  | 待对照 |
| 913 | `routing-model.mjs:284` | branch | customPolicyActive — 前置自定义分流的链接也要收 |  |  | 待对照 |
| 914 | `routing-model.mjs:285` | branch | custom.rules 循环 — 只收 ruleUrl 且未出现过的 |  |  | 待对照 |
| 915 | `routing-model.mjs:289` | branch | activePolicies 循环 — 站点集的 ruleUrls 逐个收 |  |  | 待对照 |
| 916 | `routing-model.mjs:292` | default | collectRuleListUrls 返回 — 返回 [{url, tag}] |  |  | 待对照 |
| 917 | `routing-model.mjs:300` | export | routeRulesetTags — 导出函数:站点集引用的规则集 → 路由规则该引用的 .srs(域名份 + IP 份) |  |  | 待对照 |
| 918 | `routing-model.mjs:301` | branch | 非规则集链接 — 原样返回 tag |  |  | 待对照 |
| 919 | `routing-model.mjs:303` | branch | 无形状信息 — 按老样子只引用一份 |  |  | 待对照 |
| 920 | `routing-model.mjs:304` | default | routeRulesetTags 返回 — shape.domain → tag;shape.ip → ruleListIpTag(tag) |  |  | 待对照 |
| 921 | `routing-model.mjs:313` | export | dnsRulesetTags — 导出函数:DNS 规则只收纯域名规则集(geoip-* 与 IP 份排除) |  |  | 待对照 |
| 922 | `routing-model.mjs:314` | branch | dnsRulesetTags geoip — geoip-* 一律排除 |  |  | 待对照 |
| 923 | `routing-model.mjs:315` | branch | dnsRulesetTags 非链接 — 普通规则集保留 |  |  | 待对照 |
| 924 | `routing-model.mjs:317` | default | dnsRulesetTags 链接 — 无形状或 shape.domain 才保留 |  |  | 待对照 |
| 925 | `routing-model.mjs:322` | export | policyHasCondition — 导出函数:站点集至少有一个匹配条件 |  |  | 待对照 |
| 926 | `routing-model.mjs:330` | function | migrateLegacy — 老档案(categories / directRulesets / fallback)→ 站点集 + 地区 id |  |  | 待对照 |
| 927 | `routing-model.mjs:331` | default | migrateLegacy.categories — 非数组按空数组 |  |  | 待对照 |
| 928 | `routing-model.mjs:333` | default | migrateLegacy.fallback — 缺省空串 |  |  | 待对照 |
| 929 | `routing-model.mjs:337` | branch | hasCn — 始终直连里含 geosite-cn / geoip-cn |  |  | 待对照 |
| 930 | `routing-model.mjs:338` | branch | regionId — 有 cn → 'cn';兜底 direct → 'hkmo';否则 'cn' |  |  | 待对照 |
| 931 | `routing-model.mjs:341` | branch | categories 循环 — 每个老分类翻成一个站点集 |  |  | 待对照 |
| 932 | `routing-model.mjs:342` | branch | cat.ruleset 为空 — 跳过 |  |  | 待对照 |
| 933 | `routing-model.mjs:348` | default | legacy 站点集 default — cat.target 为空时缺省空串 |  |  | 待对照 |
| 934 | `routing-model.mjs:356` | function | extraDirect — 始终直连里除 cn 之外的规则集 |  |  | 待对照 |
| 935 | `routing-model.mjs:357` | branch | extraDirect.length — 非空时补一条默认直连的「始终直连」站点集 |  |  | 待对照 |
| 936 | `routing-model.mjs:365` | default | migrateLegacy 返回 — 返回 { regionId, policies } |  |  | 待对照 |
| 937 | `routing-model.mjs:370` | function | migrateRegion — 退役的地区层 → 按动作拆成站点集 + 兜底默认值 |  |  | 待对照 |
| 938 | `routing-model.mjs:373` | constant | hasRegionData — 档案里有 regions / regionId / regionMode 才算有地区数据 |  |  | 待对照 |
| 939 | `routing-model.mjs:377` | default | migrateRegion 无数据 — 没有地区数据时返回 { policies: [], fallbackDefault: '' } |  |  | 待对照 |
| 940 | `routing-model.mjs:379` | branch | regions 来源 — 有 regions 用档案里的,否则用 BUILTIN_REGIONS |  |  | 待对照 |
| 941 | `routing-model.mjs:382` | branch | wanted — regionId 优先,其次 regionMode 映射,否则空串 |  |  | 待对照 |
| 942 | `routing-model.mjs:387` | default | region 选择 — 按 id 找,找不到退回 regions[0] |  |  | 待对照 |
| 943 | `routing-model.mjs:388` | branch | region 为空 — 返回空策略 |  |  | 待对照 |
| 944 | `routing-model.mjs:391` | branch | 动作循环 — direct / proxy 各生成一个站点集 |  |  | 待对照 |
| 945 | `routing-model.mjs:392` | branch | rules 按动作过滤 — 该动作下没有规则则跳过 |  |  | 待对照 |
| 946 | `routing-model.mjs:396` | constant | region 站点集 id — 'region-<id>-<action>' |  |  | 待对照 |
| 947 | `routing-model.mjs:397` | default | region 站点集 name — '<地区名>·直连' / '·代理' |  |  | 待对照 |
| 948 | `routing-model.mjs:399` | default | region 站点集 default — default = 该动作 |  |  | 待对照 |
| 949 | `routing-model.mjs:407` | default | migrateRegion 返回 — fallbackDefault:catchAll==='proxy' ? 'proxy' : 'direct' |  |  | 待对照 |
| 950 | `routing-model.mjs:413` | export | LEGACY_ROUTING_KEYS — 导出要迁移删除的老字段:regions/regionId/regionMode/outboundOptions/adBlock/adRuleset/categories/directRulesets/fallback/proxyTag |  |  | 待对照 |
| 951 | `routing-model.mjs:422` | export | migrateStoredRouting — 导出函数:老档案 → 存储形状,返回 { routing, changed } |  |  | 待对照 |
| 952 | `routing-model.mjs:423` | default | migrateStoredRouting.raw — 非对象按空对象 |  |  | 待对照 |
| 953 | `routing-model.mjs:424` | branch | 无老字段 — 直接返回 changed:false(不复制) |  |  | 待对照 |
| 954 | `routing-model.mjs:428` | constant | hasLegacy — categories 非空,或 directRulesets 含 cn 之外的规则集 |  |  | 待对照 |
| 955 | `routing-model.mjs:431` | branch | migrated — 无 policies,或 policies 为空且有老字段时才迁移老分类 |  |  | 待对照 |
| 956 | `routing-model.mjs:435` | branch | migratedRegion — 没有 fallbackDefault 时才迁移地区层 |  |  | 待对照 |
| 957 | `routing-model.mjs:437` | constant | next — 复制档案后删除全部老字段 |  |  | 待对照 |
| 958 | `routing-model.mjs:439` | constant | policies — 迁移出的站点集 + 原有站点集 + 地区拆出的站点集 |  |  | 待对照 |
| 959 | `routing-model.mjs:445` | branch | policies 写回 — 原本有 policies 或迁移出新站点集才写 policies(避免 patch 合并清空) |  |  | 待对照 |
| 960 | `routing-model.mjs:446` | branch | fallbackDefault 写回 — 迁移出有效的兜底默认才写 |  |  | 待对照 |
| 961 | `routing-model.mjs:447` | default | migrateStoredRouting 返回 — 返回 { routing: next, changed: true } |  |  | 待对照 |
| 962 | `routing-model.mjs:450` | export | normalizeRouting — 导出主函数:归一化分流模型,返回 { custom, policies, activePolicies, fallback, missingRulesets? } |  |  | 待对照 |
| 963 | `routing-model.mjs:451` | function | raw — 先经 migrateStoredRouting 迁移 |  |  | 待对照 |
| 964 | `routing-model.mjs:454` | default | fallbackName — 缺省 FALLBACK_TAG('其他') |  |  | 待对照 |
| 965 | `routing-model.mjs:455` | default | fallbackIcon — 缺省 FALLBACK_ICON |  |  | 待对照 |
| 966 | `routing-model.mjs:457` | function | normalized — 逐条 normalizePolicy |  |  | 待对照 |
| 967 | `routing-model.mjs:459` | branch | policyHasCondition 过滤 — 去掉没有任何条件的站点集 |  |  | 待对照 |
| 968 | `routing-model.mjs:460` | branch | 与兜底同名过滤 — 名字等于 FALLBACK_TAG / 当前兜底名的站点集去掉 |  |  | 待对照 |
| 969 | `routing-model.mjs:462` | branch | activePolicies — 停用的站点集不进内核配置 |  |  | 待对照 |
| 970 | `routing-model.mjs:464` | constant | fallback — 兜底对象 { name, icon, default } |  |  | 待对照 |
| 971 | `routing-model.mjs:468` | default | fallback.default — 缺省空串,由 effectiveOutbound 取成员表第一项 |  |  | 待对照 |
| 972 | `routing-model.mjs:471` | function | custom — normalizeCustomPolicy(raw.custom) |  |  | 待对照 |
| 973 | `routing-model.mjs:474` | constant | missingRulesets — 按「谁引用的」列出缺失规则集(启用中的前置分流 + 启用中的站点集) |  |  | 待对照 |
| 974 | `routing-model.mjs:475` | branch | custom.missingRulesets — 前置自定义分流启用时才计入 |  |  | 待对照 |
| 975 | `routing-model.mjs:476` | branch | policies.missingRulesets — 每个启用站点集的缺失规则集都列出 |  |  | 待对照 |
| 976 | `routing-model.mjs:492` | export | policyOutboundOptions — 导出函数:站点集 selector 成员表,过滤停用的内置项,空则回落直连 |  |  | 待对照 |
| 977 | `routing-model.mjs:493` | branch | groupTags.filter — 内置直连 / 拒绝按 directEnabled / blockEnabled 过滤 |  |  | 待对照 |
| 978 | `routing-model.mjs:498` | default | policyOutboundOptions 返回 — 空成员表回落 [builtin.direct](空成员会让内核 FATAL) |  |  | 待对照 |
| 979 | `routing-model.mjs:504` | export | PROXY_SENTINEL — 导出 'proxy':迁移占位,表示第一个节点组 |  |  | 待对照 |
| 980 | `routing-model.mjs:509` | export | effectiveOutbound — 导出函数:站点集实际会走哪个出口(空 / 悬空 default 落到成员表第一项) |  |  | 待对照 |
| 981 | `routing-model.mjs:510` | constant | want — 占位 direct / block 换算成内置 tag |  |  | 待对照 |
| 982 | `routing-model.mjs:511` | branch | members.includes(want) — 在成员表里就直接返回 |  |  | 待对照 |
| 983 | `routing-model.mjs:512` | branch | policyDefault === PROXY_SENTINEL — 取第一个非直连 / 非拒绝成员 |  |  | 待对照 |
| 984 | `routing-model.mjs:514` | branch | group 找到 — 返回该节点组 |  |  | 待对照 |
| 985 | `routing-model.mjs:516` | default | effectiveOutbound — 兜底返回 members[0] |  |  | 待对照 |
| 986 | `routing-model.mjs:538` | export | resolveSelectionLeaf — 导出函数:顺着 selections(tag → now)下钻到叶子(上限 16 层防环) |  |  | 待对照 |
| 987 | `routing-model.mjs:539` | default | map — selections 非对象按空对象 |  |  | 待对照 |
| 988 | `routing-model.mjs:542` | branch | 下钻循环 — 当前 tag 在选择表里且未见过才继续 |  |  | 待对照 |
| 989 | `routing-model.mjs:551` | export | policyChosenOutbound — 导出函数:站点集此刻实际出口(有选择按选择,否则按档案默认) |  |  | 待对照 |
| 990 | `routing-model.mjs:552` | branch | selections 有该名字 — 走 resolveSelectionLeaf,否则 effectiveOutbound |  |  | 待对照 |
| 991 | `routing-model.mjs:555` | export | policyGoesDirect — 导出函数:站点集此刻是否直连 |  |  | 待对照 |
| 992 | `routing-model.mjs:567` | constant | CUSTOM_TYPE_LABEL — dnsmasq 展不开的类型文案:domainKeyword / ruleset |  |  | 待对照 |
| 993 | `routing-model.mjs:570` | export | dnsmasqForwardPlan — 导出函数:dnsmasq 接管模式的转发表计划 none / domains / all |  |  | 待对照 |
| 994 | `routing-model.mjs:572` | default | rewriteDomains — extra.rewriteDomains 非数组按空数组,只留非空字符串 |  |  | 待对照 |
| 995 | `routing-model.mjs:573` | function | all — 构造 mode:'all' 的计划(带原因) |  |  | 待对照 |
| 996 | `routing-model.mjs:574` | branch | 兜底走代理 — 代理面无法枚举 → 全量转发 |  |  | 待对照 |
| 997 | `routing-model.mjs:575` | constant | domains — 要转发的域名集合 |  |  | 待对照 |
| 998 | `routing-model.mjs:576` | constant | expand — 部署时要解码的规则集列表 |  |  | 待对照 |
| 999 | `routing-model.mjs:577` | function | addDomain — 按 dnsmasq 形态规范化并加入域名集合,写不进则返回原因 |  |  | 待对照 |
| 1000 | `routing-model.mjs:579` | branch | addDomain 失败 — 返回「…写不进 dnsmasq」原因 |  |  | 待对照 |
| 1001 | `routing-model.mjs:585` | branch | customPolicyActive — 前置自定义分流:走代理 / 拒绝的域名行进名单 |  |  | 待对照 |
| 1002 | `routing-model.mjs:586` | branch | custom.rules 循环 — 逐行处理 |  |  | 待对照 |
| 1003 | `routing-model.mjs:588` | branch | target === builtin.direct — 直连行跳过 |  |  | 待对照 |
| 1004 | `routing-model.mjs:590` | branch | domain / domainSuffix — 写入域名名单,失败则整份 all |  |  | 待对照 |
| 1005 | `routing-model.mjs:593` | branch | geosite / ruleUrl — 记入 expand 由部署时解码 |  |  | 待对照 |
| 1006 | `routing-model.mjs:595` | branch | 关键词 / 规则集 — dnsmasq 展不开 → all |  |  | 待对照 |
| 1007 | `routing-model.mjs:600` | branch | activePolicies 循环 — 走代理的站点集逐个处理 |  |  | 待对照 |
| 1008 | `routing-model.mjs:601` | branch | policyGoesDirect — 走直连的站点集跳过 |  |  | 待对照 |
| 1009 | `routing-model.mjs:602` | branch | domainKeyword — 有关键词 → all |  |  | 待对照 |
| 1010 | `routing-model.mjs:603` | branch | domain / domainSuffix 循环 — 逐个加入名单,失败 → all |  |  | 待对照 |
| 1011 | `routing-model.mjs:608` | branch | rulesets 展开 — 非 geoip 规则集记入 expand |  |  | 待对照 |
| 1012 | `routing-model.mjs:610` | branch | rewriteDomains 添加 — 重写源域名无条件加入名单 |  |  | 待对照 |
| 1013 | `routing-model.mjs:611` | default | dnsmasqForwardPlan mode none — 没有走代理域名 → { mode:'none' } |  |  | 待对照 |
| 1014 | `routing-model.mjs:612` | default | dnsmasqForwardPlan 返回 — { mode:'domains', domains:[...], expand, reason:'' } |  |  | 待对照 |
| 1015 | `routing-model.mjs:615` | export | dnsmasqForwardDomains — 导出老接口:只返回域名名单(none / all 都是空数组) |  |  | 待对照 |
| 1016 | `routing-model.mjs:631` | export | policyClasses — 导出函数:每个站点集(含兜底)此刻出口类别 direct / block / proxy |  |  | 待对照 |
| 1017 | `routing-model.mjs:633` | function | klass — 按 policyChosenOutbound 归类 |  |  | 待对照 |
| 1018 | `routing-model.mjs:638` | branch | activePolicies 循环 — 逐个站点集归类 |  |  | 待对照 |
| 1019 | `routing-model.mjs:639` | default | fallback 归类 — 兜底也记一类 |  |  | 待对照 |
| 1020 | `routing-model.mjs:656` | export | ENTRY_MODE_BLACKLIST — 导出 'blacklist':默认进内核模式 |  |  | 待对照 |
| 1021 | `routing-model.mjs:657` | export | ENTRY_MODE_WHITELIST — 导出 'whitelist':默认放行模式 |  |  | 待对照 |
| 1022 | `routing-model.mjs:659` | export | PURE_TUN_ENTRY_REASON — 导出原因文案:纯 tun 时入口名单不能在线换,只用黑名单 |  |  | 待对照 |
| 1023 | `routing-model.mjs:661` | export | DIRECT_BYPASS_OFF_REASON — 导出原因文案:关闭「直连不进内核」时入口不放行 |  |  | 待对照 |
| 1024 | `routing-model.mjs:666` | function | directAnswerAllowed — 直连应答放行是否允许(白名单 / 黑名单共用前提) |  |  | 待对照 |
| 1025 | `routing-model.mjs:667` | branch | directAnswerAllowed 前提 — 未启用 / 无 FakeIP / DNS 禁用 → false |  |  | 待对照 |
| 1026 | `routing-model.mjs:668` | branch | 有终端指定走代理 — false |  |  | 待对照 |
| 1027 | `routing-model.mjs:669` | branch | customPolicyActive — 前置自定义分流里按端口走代理 / 拒绝的行 → false |  |  | 待对照 |
| 1028 | `routing-model.mjs:671` | branch | rule.type === 'port' — 非直连出口的端口行使直连应答放行不可用 |  |  | 待对照 |
| 1029 | `routing-model.mjs:674` | default | directAnswerAllowed — 其余 true |  |  | 待对照 |
| 1030 | `routing-model.mjs:677` | export | entryModePlan — 导出函数:入口模式计划(blacklist / whitelist),参数 members/builtin/selections/clientRoutes/fakeIp/dnsMode/enabled |  |  | 待对照 |
| 1031 | `routing-model.mjs:679` | constant | domainSafe — FakeIP 开着且查询经内核 |  |  | 待对照 |
| 1032 | `routing-model.mjs:680` | constant | needSets — 必须进内核的 IP 规则集 |  |  | 待对照 |
| 1033 | `routing-model.mjs:681` | constant | needCidrs — 必须进内核的手写网段 |  |  | 待对照 |
| 1034 | `routing-model.mjs:684` | function | black — 构造黑名单计划(带原因与 directAnswer) |  |  | 待对照 |
| 1035 | `routing-model.mjs:685` | branch | !enabled — 关闭「直连不进内核」→ 黑名单 + DIRECT_BYPASS_OFF_REASON |  |  | 待对照 |
| 1036 | `routing-model.mjs:686` | branch | !fakeIp — 没开 FakeIP → 黑名单(原因:入口分不出真实 IP) |  |  | 待对照 |
| 1037 | `routing-model.mjs:687` | branch | dnsMode === 'off' — DNS 禁用 → 黑名单(终端拿不到占位地址) |  |  | 待对照 |
| 1038 | `routing-model.mjs:688` | branch | 兜底走代理 — 黑名单(没命中目标都要进内核) |  |  | 待对照 |
| 1039 | `routing-model.mjs:689` | branch | 有终端指定走代理 — 黑名单 |  |  | 待对照 |
| 1040 | `routing-model.mjs:690` | branch | customPolicyActive — 前置自定义分流逐行核对 |  |  | 待对照 |
| 1041 | `routing-model.mjs:693` | branch | target === builtin.direct — 直连行跳过 |  |  | 待对照 |
| 1042 | `routing-model.mjs:694` | branch | rule.type === 'port' — 端口行 → 黑名单 |  |  | 待对照 |
| 1043 | `routing-model.mjs:695` | branch | ruleUrl / ruleset — 规则集链接 → 黑名单(有没有 IP 段说不清) |  |  | 待对照 |
| 1044 | `routing-model.mjs:696` | branch | rule.type === 'ipCidr' — 网段加入 needCidrs |  |  | 待对照 |
| 1045 | `routing-model.mjs:697` | branch | rule.type === 'geoip' — geoip 集合加入 needSets |  |  | 待对照 |
| 1046 | `routing-model.mjs:701` | branch | activePolicies 循环 — 走代理 / 拒绝的站点集,geoip 与网段进必须进内核名单 |  |  | 待对照 |
| 1047 | `routing-model.mjs:702` | branch | policyGoesDirect — 直连站点集跳过 |  |  | 待对照 |
| 1048 | `routing-model.mjs:706` | default | entryModePlan whitelist — 返回白名单计划:needSets / needCidrs / directAnswer:true |  |  | 待对照 |
| 1049 | `routing-model.mjs:720` | export | nativeBypassPlan — 导出函数:入口原生旁路计划(黑名单前提下的候选集合 / 待核对集合 / 原因) |  |  | 待对照 |
| 1050 | `routing-model.mjs:722` | constant | domainSafe — FakeIP 且查询经内核时域名条件不挡 |  |  | 待对照 |
| 1051 | `routing-model.mjs:723` | default | nativeBypassPlan 关闭 — !enabled → { enabled:false, reason: DIRECT_BYPASS_OFF_REASON } |  |  | 待对照 |
| 1052 | `routing-model.mjs:724` | constant | notes — 原因附加说明 |  |  | 待对照 |
| 1053 | `routing-model.mjs:725` | branch | fakeIp && dnsMode==='off' — 说明 FakeIP 不作旁路前提 |  |  | 待对照 |
| 1054 | `routing-model.mjs:726` | branch | domainSafe — 说明 FakeIP 试验前提与例外 |  |  | 待对照 |
| 1055 | `routing-model.mjs:727` | function | off — 构造不旁路的结论(原因 + notes) |  |  | 待对照 |
| 1056 | `routing-model.mjs:728` | constant | earlier — 排在候选直连集合前面、带 IP 条件的非直连规则 |  |  | 待对照 |
| 1057 | `routing-model.mjs:729` | branch | customPolicyActive — 前置自定义分流逐行核对 |  |  | 待对照 |
| 1058 | `routing-model.mjs:733` | branch | custom.rules 循环 — 每行按类型处理 |  |  | 待对照 |
| 1059 | `routing-model.mjs:735` | branch | target === builtin.direct — 直连行跳过 |  |  | 待对照 |
| 1060 | `routing-model.mjs:736` | branch | rule.type === 'port' — 端口分流 → 不旁路 |  |  | 待对照 |
| 1061 | `routing-model.mjs:737` | branch | ipCidr — 收集网段 |  |  | 待对照 |
| 1062 | `routing-model.mjs:738` | branch | geoip — 收集 geoip-* 集合 |  |  | 待对照 |
| 1063 | `routing-model.mjs:740` | branch | ruleUrl && domainSafe — 记入 lists,部署时解码扣掉重叠段 |  |  | 待对照 |
| 1064 | `routing-model.mjs:741` | branch | ruleUrl / ruleset(非 domainSafe) — 不旁路 |  |  | 待对照 |
| 1065 | `routing-model.mjs:743` | branch | 域名行且 !domainSafe — 不旁路(解析出的 IP 入口分不出) |  |  | 待对照 |
| 1066 | `routing-model.mjs:745` | branch | earlier.push(custom) — 有 IP 条件时记一条核对对象 |  |  | 待对照 |
| 1067 | `routing-model.mjs:747` | branch | 有终端指定走代理 — 不旁路 |  |  | 待对照 |
| 1068 | `routing-model.mjs:751` | branch | !domainSafe — 没有 FakeIP 时按真实 IP 核对域名规则 |  |  | 待对照 |
| 1069 | `routing-model.mjs:753` | branch | byDomain — 有按域名走代理的站点集 → 不旁路 |  |  | 待对照 |
| 1070 | `routing-model.mjs:755` | branch | 兜底走代理 — 不旁路 |  |  | 待对照 |
| 1071 | `routing-model.mjs:757` | constant | sets — 可直接旁路的集合 |  |  | 待对照 |
| 1072 | `routing-model.mjs:758` | constant | pending — 要部署时核对重叠的集合 |  |  | 待对照 |
| 1073 | `routing-model.mjs:759` | branch | activePolicies 循环 — 逐站点集决定候选 / 待核对 |  |  | 待对照 |
| 1074 | `routing-model.mjs:760` | constant | geoip — 该站点集引用的 geoip-* 集合 |  |  | 待对照 |
| 1075 | `routing-model.mjs:761` | branch | 非直连站点集 — 其 geoip / ipCidr / 规则集链接记入 earlier |  |  | 待对照 |
| 1076 | `routing-model.mjs:765` | branch | lists — 规则集链接(IP 份部署时解码) |  |  | 待对照 |
| 1077 | `routing-model.mjs:769` | branch | !geoip.length — 没有 geoip 集合的直连站点集跳过 |  |  | 待对照 |
| 1078 | `routing-model.mjs:770` | branch | earlier.length — 有前置 IP 规则 → 记 pending 待核对 |  |  | 待对照 |
| 1079 | `routing-model.mjs:771` | branch | 无 earlier — 直接进候选集合 |  |  | 待对照 |
| 1080 | `routing-model.mjs:773` | default | nativeBypassPlan 无集合 — 没有可用 IP 集合 → 不旁路 |  |  | 待对照 |
| 1081 | `routing-model.mjs:774` | constant | reasons — 原因列表(notes + 各 pending 说明) |  |  | 待对照 |
| 1082 | `routing-model.mjs:776` | default | nativeBypassPlan 返回 — { enabled: sets.length>0, sets, pending, fakeIp, reason } |  |  | 待对照 |
| 1083 | `routing-model.mjs:781` | export | bypassPlanKey — 导出函数:旁路计划的稳定指纹(集合 / 待核对对象 / FakeIP 前提) |  |  | 待对照 |
| 1084 | `routing-model.mjs:782` | default | bypassPlanKey 非对象 — 返回空串 |  |  | 待对照 |
| 1085 | `routing-model.mjs:783` | function | sorted — 数组 → 字符串化后排序 |  |  | 待对照 |
| 1086 | `routing-model.mjs:784` | default | bypassPlanKey 返回 — JSON.stringify({sets, pending, fakeIp}) |  |  | 待对照 |
| 1087 | `routing-model.mjs:800` | constant | RULE_DEST_KEYS — 规则集可拆的目标字段:domain / domain_suffix / domain_keyword / domain_regex / ip_cidr |  |  | 待对照 |
| 1088 | `routing-model.mjs:801` | export | splitRuleSetConditions — 导出函数:规则集 + 域名 / IP 条件拆成紧邻两条(1.14 规则集语义) |  |  | 待对照 |
| 1089 | `routing-model.mjs:802` | default | splitRuleSetConditions 无规则集 — 原样返回 [rule] |  |  | 待对照 |
| 1090 | `routing-model.mjs:803` | constant | destKeys — 该规则实际带的目标字段 |  |  | 待对照 |
| 1091 | `routing-model.mjs:804` | default | splitRuleSetConditions 无条件 — 只有规则集时原样返回 [rule] |  |  | 待对照 |
| 1092 | `routing-model.mjs:805` | constant | rest — 去掉 rule_set 与目标字段后的其余条件(来源 / 端口 / 动作) |  |  | 待对照 |
| 1093 | `routing-model.mjs:808` | constant | withSet — 只有规则集 + 其余条件的一条 |  |  | 待对照 |
| 1094 | `routing-model.mjs:809` | constant | withDest — 只有域名 / IP + 其余条件的一条 |  |  | 待对照 |
| 1095 | `routing-model.mjs:811` | default | splitRuleSetConditions 返回 — [withSet, withDest] |  |  | 待对照 |
| 1096 | `routing-model.mjs:825` | export | DOMAIN_PRESENT_REGEX — 导出 '^[^:]*[a-z][^:]*$':连接有域名(至少一个字母、无冒号) |  |  | 待对照 |
| 1097 | `routing-model.mjs:827` | export | noDomainGuard — 导出函数:「连接没有域名」前提 { domain_regex, invert:true } |  |  | 待对照 |
| 1098 | `routing-model.mjs:828` | export | isNoDomainGuard — 导出函数:识别该前提子规则(单条正则 + invert + 仅两个键) |  |  | 待对照 |
| 1099 | `routing-model.mjs:832` | export | splitNoDomainGuard — 导出函数:从 logical 规则里去掉 noDomain 前提并返回 { rule, noDomain } |  |  | 待对照 |
| 1100 | `routing-model.mjs:833` | default | splitNoDomainGuard 非目标 — 不是 and logical 或不含该前提 → 原样返回 noDomain:false |  |  | 待对照 |
| 1101 | `routing-model.mjs:834` | constant | rest — 去掉 noDomain 前提后的子规则 |  |  | 待对照 |
| 1102 | `routing-model.mjs:839` | branch | 只剩一条普通规则 — 并回普通规则(保留动作 / 出口) |  |  | 待对照 |
| 1103 | `routing-model.mjs:840` | default | splitNoDomainGuard 其余 — 保留 logical 结构,只去掉前提 |  |  | 待对照 |
| 1104 | `routing-model.mjs:845` | constant | NO_DOMAIN_RULE_TEXT — 内核原文里的前提串 ' && !(domain_regex=...)' |  |  | 待对照 |
| 1105 | `routing-model.mjs:846` | export | stripNoDomainGuardText — 导出函数:界面展示前把 noDomain 前提从规则原文里去掉 |  |  | 待对照 |
| 1106 | `routing-model.mjs:848` | function | s — 先去掉共享网络前提(stripShareGuardText) |  |  | 待对照 |
| 1107 | `routing-model.mjs:849` | branch | stripNoDomainGuardText — 含前提串则去掉并标 noDomain:true |  |  | 待对照 |
| 1108 | `routing-model.mjs:854` | export | isIpRuleSetTag — 导出函数:geoip-* 或规则集链接的 -ip 份视为按 IP 判 |  |  | 待对照 |
| 1109 | `routing-model.mjs:858` | export | policyRouteMatches — 导出函数:站点集条件拆成「看域名」「看 IP」两份路由规则条件 |  |  | 待对照 |
| 1110 | `routing-model.mjs:859` | function | tags — routeRulesetTags(policy, ruleLists) |  |  | 待对照 |
| 1111 | `routing-model.mjs:861` | branch | domain.rule_set — 域名份规则集非空才写 |  |  | 待对照 |
| 1112 | `routing-model.mjs:863` | branch | domain.domain — 域名列表非空才写 |  |  | 待对照 |
| 1113 | `routing-model.mjs:864` | branch | domain.domain_suffix — 域名后缀非空才写 |  |  | 待对照 |
| 1114 | `routing-model.mjs:865` | branch | domain.domain_keyword — 域名关键词非空才写 |  |  | 待对照 |
| 1115 | `routing-model.mjs:868` | branch | ip.rule_set — IP 份规则集非空才写 |  |  | 待对照 |
| 1116 | `routing-model.mjs:869` | branch | ip.ip_cidr — 网段非空才写 |  |  | 待对照 |
| 1117 | `routing-model.mjs:870` | default | policyRouteMatches 返回 — { domain: 条件或 null, ip: 条件或 null } |  |  | 待对照 |
| 1118 | `routing.mjs:1` | import | FLIP_FALLBACK_TAG,andRule,flipFlagMap — 从 ./flip.mjs 导入兜底开关 tag、logical 拼装、开关映射 |  |  | 待对照 |
| 1119 | `routing.mjs:2` | import | customOutboundTag,customPolicyActive,customRuleTag,isIpRuleSetTag,noDomainGuard,normalizeRouting,ntpDirectRule,parsePortSpec,policyRouteMatches,routeRulesetTags,splitRuleSetConditions — 从 ./routing-model.mjs 导入分流模型函数 |  |  | 待对照 |
| 1120 | `routing.mjs:3` | import | clientSourceMatch,isDirectClientRoute — 从 ./client-routes.mjs 导入终端来源匹配 / 直连终端判断 |  |  | 待对照 |
| 1121 | `routing.mjs:11` | function | policyRule — 一条站点集 → 一条路由规则条件(规则集 + 域名三类 + IP + outbound) |  |  | 待对照 |
| 1122 | `routing.mjs:14` | branch | policyRule.rule_set — 有规则集才写 rule_set |  |  | 待对照 |
| 1123 | `routing.mjs:15` | branch | policyRule.domain — 有 domain 才写 |  |  | 待对照 |
| 1124 | `routing.mjs:16` | branch | policyRule.domain_suffix — 有 domainSuffix 才写 |  |  | 待对照 |
| 1125 | `routing.mjs:17` | branch | policyRule.domain_keyword — 有 domainKeyword 才写 |  |  | 待对照 |
| 1126 | `routing.mjs:18` | branch | policyRule.ip_cidr — 有 ipCidr 才写 |  |  | 待对照 |
| 1127 | `routing.mjs:19` | constant | policyRule.outbound — 出口固定为站点集名(同名 selector) |  |  | 待对照 |
| 1128 | `routing.mjs:25` | function | customRule — 前置自定义分流一行 → 一条路由规则 |  |  | 待对照 |
| 1129 | `routing.mjs:27` | branch | customRule 规则集 — 有规则集 tag 时按 routeRulesetTags 折算,无则 null |  |  | 待对照 |
| 1130 | `routing.mjs:32` | branch | customRule 端口 — port 类型解析成 port / port_range(TCP / UDP 都算) |  |  | 待对照 |
| 1131 | `routing.mjs:36` | constant | customRule 字段映射 — domain / domainSuffix / domainKeyword / ipCidr → sing-box 字段名 |  |  | 待对照 |
| 1132 | `routing.mjs:40` | default | customRule — 不认识的类型返回 null |  |  | 待对照 |
| 1133 | `routing.mjs:45` | function | customRuleParts — 前置自定义分流一行 → 配置里的一到两条规则(IP 只管 IP、域名只管域名) |  |  | 待对照 |
| 1134 | `routing.mjs:47` | branch | customRuleParts 规则集 — 规则集链接拆成域名份与 IP 份两条 |  |  | 待对照 |
| 1135 | `routing.mjs:49` | branch | domainTags — 过滤出非 IP 规则集 |  |  | 待对照 |
| 1136 | `routing.mjs:50` | branch | ipTags — 过滤出 IP 规则集 |  |  | 待对照 |
| 1137 | `routing.mjs:52` | branch | 域名份 — domainTags 非空时生成 {rule_set, outbound}, noDomain:false |  |  | 待对照 |
| 1138 | `routing.mjs:53` | branch | IP 份 — ipTags 非空时生成 noDomain:true 的规则 |  |  | 待对照 |
| 1139 | `routing.mjs:56` | function | emitted — 普通行交给 customRule |  |  | 待对照 |
| 1140 | `routing.mjs:57` | branch | customRuleParts 普通行 — 有 ip_cidr 字段则带 noDomain 前提 |  |  | 待对照 |
| 1141 | `routing.mjs:73` | export | preMatchBypassRules — 导出函数:首包预判放行规则(bypass 动作),用于订阅 / 节点站点直连地址与直连终端 |  |  | 待对照 |
| 1142 | `routing.mjs:74` | function | direct — 筛出出口为直连的终端分流规则 |  |  | 待对照 |
| 1143 | `routing.mjs:75` | function | hostCidrs — 没有规则集时取 directHosts.cidrs |  |  | 待对照 |
| 1144 | `routing.mjs:76` | default | preMatchBypassRules 提前返回 — 无直连终端 / 直连地址 / 规则集时返回空数组 |  |  | 待对照 |
| 1145 | `routing.mjs:77` | constant | cidrs — 取反用的 CIDR 列表,初始为 tun 网段 |  |  | 待对照 |
| 1146 | `routing.mjs:78` | constant | sets — 取反用的规则集列表 |  |  | 待对照 |
| 1147 | `routing.mjs:79` | constant | ports — 取反用的端口列表,初始 [53] |  |  | 待对照 |
| 1148 | `routing.mjs:80` | constant | ranges — 取反用的端口范围列表 |  |  | 待对照 |
| 1149 | `routing.mjs:81` | function | add — 去重追加 |  |  | 待对照 |
| 1150 | `routing.mjs:82` | branch | customPolicyActive — 前置自定义分流里走代理 / 拒绝的条件要原样取反挂上 |  |  | 待对照 |
| 1151 | `routing.mjs:84` | branch | custom.rules 循环 — 遍历每一行 |  |  | 待对照 |
| 1152 | `routing.mjs:86` | branch | target === directTag — 直连行跳过 |  |  | 待对照 |
| 1153 | `routing.mjs:87` | branch | knownOutbounds 校验 — 出口不在配置里跳过 |  |  | 待对照 |
| 1154 | `routing.mjs:88` | branch | customRuleParts 循环 — 拆出的每条规则收集 ip_cidr / rule_set / port / port_range |  |  | 待对照 |
| 1155 | `routing.mjs:97` | branch | keep ip_cidr — 有 CIDR 才生成 { ip_cidr, invert:true } |  |  | 待对照 |
| 1156 | `routing.mjs:98` | branch | keep rule_set — 有规则集才生成 { rule_set, invert:true } |  |  | 待对照 |
| 1157 | `routing.mjs:99` | constant | keep 端口 — 端口条件取反(含可选 port_range) |  |  | 待对照 |
| 1158 | `routing.mjs:101` | function | ips — 直连终端按 IP 的来源列表(去重) |  |  | 待对照 |
| 1159 | `routing.mjs:102` | function | macs — 直连终端按 MAC 的来源列表(去重) |  |  | 待对照 |
| 1160 | `routing.mjs:105` | branch | directHostSet — 有 IP 规则集时生成订阅 / 节点站点直连的 bypass 规则 |  |  | 待对照 |
| 1161 | `routing.mjs:106` | branch | hostCidrs — 有直连 CIDR 时生成 ip_cidr 的 bypass 规则 |  |  | 待对照 |
| 1162 | `routing.mjs:107` | branch | ips — 按来源 IP 生成 bypass 规则 |  |  | 待对照 |
| 1163 | `routing.mjs:108` | branch | macs — 按来源 MAC 生成 bypass 规则 |  |  | 待对照 |
| 1164 | `routing.mjs:113` | function | customRowNeedsIp — 自定义行是否含按目标 IP 判的条件 |  |  | 待对照 |
| 1165 | `routing.mjs:114` | branch | ipCidr / geoip — 直接返回 true |  |  | 待对照 |
| 1166 | `routing.mjs:117` | branch | 规则集形状 — 无形状信息时视为有 IP |  |  | 待对照 |
| 1167 | `routing.mjs:118` | default | customRowNeedsIp — shape 为空或 shape.ip 为真 |  |  | 待对照 |
| 1168 | `routing.mjs:120` | function | policyNeedsIp — 站点集是否含 IP 条件(ipCidr / geoip-* / *-ip 规则集) |  |  | 待对照 |
| 1169 | `routing.mjs:121` | function | policyDomainMatch — 站点集只保留域名类条件(去掉 outbound 与 IP 条件)用于预解析 |  |  | 待对照 |
| 1170 | `routing.mjs:126` | branch | policyDomainMatch 规则集过滤 — 去掉 geoip-* 与 *-ip 规则集;为空则删字段 |  |  | 待对照 |
| 1171 | `routing.mjs:130` | default | policyDomainMatch — 无条件时返回 null |  |  | 待对照 |
| 1172 | `routing.mjs:135` | export | preResolveRules — 导出函数:需要真实目标 IP 的范围 → resolve 规则表(本轮不进正式配置) |  |  | 待对照 |
| 1173 | `routing.mjs:136` | default | builtinTags — 内置 tag 缺省 direct / block |  |  | 待对照 |
| 1174 | `routing.mjs:137` | default | known — knownOutbounds 非 Set 时为 null |  |  | 待对照 |
| 1175 | `routing.mjs:139` | constant | ipSeen — 是否已经遇到按 IP 判的规则 |  |  | 待对照 |
| 1176 | `routing.mjs:140` | branch | customPolicyActive — 前置自定义分流各行按顺序处理 |  |  | 待对照 |
| 1177 | `routing.mjs:143` | branch | known 校验 — 出口不在配置里跳过 |  |  | 待对照 |
| 1178 | `routing.mjs:144` | branch | customRowNeedsIp — IP 行:置 ipSeen=true 并跳过 |  |  | 待对照 |
| 1179 | `routing.mjs:146` | branch | ipSeen && server — 前面已有 IP 规则且该行有解析器才插 resolve |  |  | 待对照 |
| 1180 | `routing.mjs:148` | branch | image row — customRule 无结果时跳过 |  |  | 待对照 |
| 1181 | `routing.mjs:150` | command | out.push(resolve) — 生成 { ...row, action:'resolve', server } |  |  | 待对照 |
| 1182 | `routing.mjs:154` | branch | resolvers.clients 循环 — 终端分流本身不需 IP,但记录其后的前后关系 |  |  | 待对照 |
| 1183 | `routing.mjs:155` | branch | client resolve — ipSeen 且来源 / 解析器齐备时插 source_ip_cidr 的 resolve |  |  | 待对照 |
| 1184 | `routing.mjs:157` | branch | activePolicies 循环 — 站点集逐个处理 |  |  | 待对照 |
| 1185 | `routing.mjs:160` | branch | ipSeen && server — 有解析器时按域名条件插 resolve |  |  | 待对照 |
| 1186 | `routing.mjs:162` | branch | policyDomainMatch 拆分 — 按 splitRuleSetConditions 逐段插 resolve |  |  | 待对照 |
| 1187 | `routing.mjs:164` | branch | policyNeedsIp — 该站点集含 IP 条件则此后 ipSeen=true |  |  | 待对照 |
| 1188 | `routing.mjs:167` | branch | 兜底 resolve — ipSeen 时给兜底插无条件 resolve |  |  | 待对照 |
| 1189 | `routing.mjs:171` | export | buildRoute — 导出主函数:生成 route(auto_detect_interface / default_domain_resolver / rule_set / rules / final) |  |  | 待对照 |
| 1190 | `routing.mjs:172` | function | conf — normalizeRouting(routing) |  |  | 待对照 |
| 1191 | `routing.mjs:173` | constant | rulesetTags — 本份配置引用到的规则集 tag 集合 |  |  | 待对照 |
| 1192 | `routing.mjs:174` | function | addTag — 空 tag 忽略,其余加入集合 |  |  | 待对照 |
| 1193 | `routing.mjs:176` | default | dnsMode — options.dnsMode 缺省 'hijack' |  |  | 待对照 |
| 1194 | `routing.mjs:179` | default | known — knownOutbounds 非 Set 时为 null(不校验出口) |  |  | 待对照 |
| 1195 | `routing.mjs:180` | default | ruleLists — 缺省空对象(按老样子引用规则集) |  |  | 待对照 |
| 1196 | `routing.mjs:183` | branch | options.preMatchBypass — 开关打开才生成首包预判规则 |  |  | 待对照 |
| 1197 | `routing.mjs:186` | constant | rules — 规则表起始:预判放行规则 + sniff |  |  | 待对照 |
| 1198 | `routing.mjs:191` | default | rejectV6For — 非函数时为 null(不插 v6 拒绝) |  |  | 待对照 |
| 1199 | `routing.mjs:196` | default | rejectQuicFor — 非函数时为 null(不插 QUIC 拒绝) |  |  | 待对照 |
| 1200 | `routing.mjs:197` | constant | QUIC_MATCH — QUIC 匹配条件 { network:'udp', port:443 } |  |  | 待对照 |
| 1201 | `routing.mjs:201` | function | flipFlags — flipFlagMap(conf):出口 tag → 开关规则集 |  |  | 待对照 |
| 1202 | `routing.mjs:202` | function | canQuic — 规则自身无端口 / 协议条件时才允许叠加 QUIC 拒绝 |  |  | 待对照 |
| 1203 | `routing.mjs:205` | function | pushRule — 写入一条规则:处理 noDomain 前提、热切换开关、v6 / QUIC 拒绝 |  |  | 待对照 |
| 1204 | `routing.mjs:207` | constant | match — 复制规则并删掉 outbound 得到匹配条件 |  |  | 待对照 |
| 1205 | `routing.mjs:208` | constant | guard — noDomain 时附 noDomainGuard 子规则 |  |  | 待对照 |
| 1206 | `routing.mjs:209` | constant | routed — noDomain 时本条为 logical AND,否则原规则 |  |  | 待对照 |
| 1207 | `routing.mjs:210` | constant | flag — 该出口对应的热切换开关 tag |  |  | 待对照 |
| 1208 | `routing.mjs:211` | branch | pushRule 有开关 — 出口是站点集:拒绝与正常规则都挂开关 |  |  | 待对照 |
| 1209 | `routing.mjs:212` | branch | pushRule 有开关 + rejectV6For — 同条件 + 开关 + ip_version 6 的 reject |  |  | 待对照 |
| 1210 | `routing.mjs:213` | branch | pushRule 有开关 + rejectQuicFor — 同条件 + 开关 + QUIC 的 reject |  |  | 待对照 |
| 1211 | `routing.mjs:217` | branch | pushRule 按此刻类别 rejectV6 — 出口此刻是代理线路时插 ip_version 6 的 reject |  |  | 待对照 |
| 1212 | `routing.mjs:220` | branch | pushRule 按此刻类别 rejectQuic — 出口此刻是代理线路且可加条件时插 UDP 443 reject |  |  | 待对照 |
| 1213 | `routing.mjs:223` | command | rules.push(routed) — 正常规则总是最后写 |  |  | 待对照 |
| 1214 | `routing.mjs:229` | branch | dnsMode === 'hijack' — 全局 {protocol:'dns'} 劫持 + dns-in 入站劫持 |  |  | 待对照 |
| 1215 | `routing.mjs:230` | command | rules.push(hijack-dns) — protocol:'dns' 一律劫持到内核 DNS |  |  | 待对照 |
| 1216 | `routing.mjs:235` | command | rules.push(inbound hijack) — dns-in / dns-in-direct 收到的连接一律当 DNS(GitHub #550,防自环) |  |  | 待对照 |
| 1217 | `routing.mjs:236` | branch | dnsMode === 'off' — 禁用模式只劫持 dns-in 入站 |  |  | 待对照 |
| 1218 | `routing.mjs:237` | command | rules.push(off hijack) — { inbound:['dns-in'], action:'hijack-dns' } |  |  | 待对照 |
| 1219 | `routing.mjs:238` | branch | dnsMode === 'dnsmasq' — dnsmasq 模式只劫持入站查询 + 交回本机 dnsmasq |  |  | 待对照 |
| 1220 | `routing.mjs:243` | command | rules.push(dnsmasq hijack) — dns-in / dns-in-direct 入站劫持,避免全局劫持自环 |  |  | 待对照 |
| 1221 | `routing.mjs:252` | branch | tunCidrs && dnsmasqTag — 把被 auto_redirect 改写的查询 override 回 127.0.0.1:53 |  |  | 待对照 |
| 1222 | `routing.mjs:253` | command | rules.push(dnsmasq route) — { ip_cidr: tunCidrs, port:[53], outbound: dnsmasqTag, override_address:'127.0.0.1' } |  |  | 待对照 |
| 1223 | `routing.mjs:264` | branch | tunCidrs — 目标是 tun 网段时直接 reject(防 sing-box 自喂自) |  |  | 待对照 |
| 1224 | `routing.mjs:265` | command | rules.push(reject tun) — { ip_cidr: tunCidrs, action:'reject' } |  |  | 待对照 |
| 1225 | `routing.mjs:278` | default | resolvers — options.resolvers 非对象时为 null(正式生成不启用预解析) |  |  | 待对照 |
| 1226 | `routing.mjs:279` | branch | preResolve — 有解析器映射时才算预解析规则 |  |  | 待对照 |
| 1227 | `routing.mjs:280` | constant | preResolveAt — 预解析规则插入位置(所有分流规则之前) |  |  | 待对照 |
| 1228 | `routing.mjs:290` | branch | customPolicyActive — 前置自定义分流逐行生成路由规则 |  |  | 待对照 |
| 1229 | `routing.mjs:291` | constant | builtinTags — 内置 tag 映射 direct / block |  |  | 待对照 |
| 1230 | `routing.mjs:292` | branch | custom.rules 循环 — 按行顺序写入(内核首条命中) |  |  | 待对照 |
| 1231 | `routing.mjs:294` | branch | known 校验 — 出口不在配置里整行跳过 |  |  | 待对照 |
| 1232 | `routing.mjs:295` | branch | customRuleParts 循环 — 域名 / IP 两条分别写 |  |  | 待对照 |
| 1233 | `routing.mjs:296` | command | addTag — 登记引用的规则集 |  |  | 待对照 |
| 1234 | `routing.mjs:297` | command | pushRule — 写入该行规则(带 noDomain 标记) |  |  | 待对照 |
| 1235 | `routing.mjs:303` | command | ip_is_private rule — 内置私网直连规则(排在自定义分流之后) |  |  | 待对照 |
| 1236 | `routing.mjs:307` | command | ntpDirectRule — 内置 NTP(UDP 123)直连规则 |  |  | 待对照 |
| 1237 | `routing.mjs:312` | branch | options.directHostSets — 引用域名 + IP 两份本地规则集做节点站点直连 |  |  | 待对照 |
| 1238 | `routing.mjs:314` | branch | dh 有地址 — 测试路径把 directHosts 的域名 / CIDR 直接写进一条规则 |  |  | 待对照 |
| 1239 | `routing.mjs:316` | branch | dh.domains — 有域名才写 domain |  |  | 待对照 |
| 1240 | `routing.mjs:317` | branch | dh.cidrs — 有 CIDR 才写 ip_cidr |  |  | 待对照 |
| 1241 | `routing.mjs:324` | branch | clientRoutes 循环 — 终端分流规则排在站点集之前 |  |  | 待对照 |
| 1242 | `routing.mjs:326` | branch | match / outbound 缺失 — 跳过该条 |  |  | 待对照 |
| 1243 | `routing.mjs:327` | branch | known 校验 — 出口不在配置里跳过 |  |  | 待对照 |
| 1244 | `routing.mjs:328` | command | pushRule(clientRoute) — 写入按来源匹配的规则 |  |  | 待对照 |
| 1245 | `routing.mjs:335` | branch | activePolicies 循环 — 站点集按用户顺序逐条写 |  |  | 待对照 |
| 1246 | `routing.mjs:336` | command | addTag — 登记站点集引用的规则集 |  |  | 待对照 |
| 1247 | `routing.mjs:337` | function | policyRouteMatches — 拆出「看域名」「看 IP」两份条件 |  |  | 待对照 |
| 1248 | `routing.mjs:338` | branch | domain 份 — 按 splitRuleSetConditions 逐段写域名规则 |  |  | 待对照 |
| 1249 | `routing.mjs:339` | branch | ip 份 — 逐段写带 noDomain 前提的 IP 规则 |  |  | 待对照 |
| 1250 | `routing.mjs:342` | branch | rejectV6For — 兜底走代理时 v6 目标挂在兜底开关上明确拒绝 |  |  | 待对照 |
| 1251 | `routing.mjs:343` | branch | rejectQuicFor — 兜底走代理时 QUIC 同样拒绝 |  |  | 待对照 |
| 1252 | `routing.mjs:345` | branch | preResolve.length — 把预解析规则插到所有分流规则之前 |  |  | 待对照 |
| 1253 | `routing.mjs:349` | file-write | ${rulesetDir}/${tag}.srs — 每条引用的规则集声明为本地二进制文件(type:local, format:binary) |  |  | 待对照 |
| 1254 | `routing.mjs:354` | default | route.auto_detect_interface — 固定 true |  |  | 待对照 |
| 1255 | `routing.mjs:355` | default | route.default_domain_resolver — 固定 'dns-direct' |  |  | 待对照 |
| 1256 | `routing.mjs:358` | default | route.final — final 指向兜底站点集名(conf.fallback.name) |  |  | 待对照 |
| 1257 | `routing.mjs:360` | default | buildRoute 返回 — 返回 { route, rulesetTags } |  |  | 待对照 |
| 1258 | `rule-list.mjs:11` | export | RULE_LIST_PREFIX — 导出 'list-':规则集链接 tag 前缀 |  |  | 待对照 |
| 1259 | `rule-list.mjs:13` | export | listTagForUrl — 导出函数:URL → FNV-1a 8 位十六进制 tag(同一 URL 恒定) |  |  | 待对照 |
| 1260 | `rule-list.mjs:14` | branch | s — URL 去空白 |  |  | 待对照 |
| 1261 | `rule-list.mjs:15` | branch | 空 URL — 返回空串 |  |  | 待对照 |
| 1262 | `rule-list.mjs:16` | constant | h — FNV-1a 初始值 0x811c9dc5 |  |  | 待对照 |
| 1263 | `rule-list.mjs:17` | branch | 哈希循环 — 逐字符异或并乘 0x01000193 |  |  | 待对照 |
| 1264 | `rule-list.mjs:21` | default | listTagForUrl 返回 — 'list-' + 8 位十六进制 |  |  | 待对照 |
| 1265 | `rule-list.mjs:24` | export | isRuleListTag — 导出函数:tag 是否 'list-' 开头 |  |  | 待对照 |
| 1266 | `rule-list.mjs:31` | export | RULE_LIST_IP_SUFFIX — 导出 '-ip':规则集链接 IP 份文件后缀 |  |  | 待对照 |
| 1267 | `rule-list.mjs:32` | export | ruleListIpTag — 导出函数:规则集 tag → IP 份 tag |  |  | 待对照 |
| 1268 | `rule-list.mjs:34` | constant | DOMAIN_KINDS — 四个域名类字段 |  |  | 待对照 |
| 1269 | `rule-list.mjs:35` | export | splitRuleList — 导出函数:解析结果拆成 domains 与 ips 两份 |  |  | 待对照 |
| 1270 | `rule-list.mjs:42` | export | ruleListShape — 导出函数:由各类条数得出 { domain, ip } 形状 |  |  | 待对照 |
| 1271 | `rule-list.mjs:43` | default | counts — 非对象按空对象 |  |  | 待对照 |
| 1272 | `rule-list.mjs:45` | branch | shape.domain — 任一域名类条数 > 0 |  |  | 待对照 |
| 1273 | `rule-list.mjs:46` | branch | shape.ip — ip_cidr 条数 > 0 |  |  | 待对照 |
| 1274 | `rule-list.mjs:50` | function | isIpLike — IPv4 / IPv6(可带掩码)判断 |  |  | 待对照 |
| 1275 | `rule-list.mjs:52` | function | toCidr — 裸 IP 补单机掩码(/32 或 /128) |  |  | 待对照 |
| 1276 | `rule-list.mjs:56` | constant | CLASH_TYPES — Clash 规则类型 → sing-box 字段映射(DOMAIN/HOST/IP-CIDR 等) |  |  | 待对照 |
| 1277 | `rule-list.mjs:76` | export | parseRuleList — 导出函数:名单文本(Clash 行或裸名单)→ 五类条件 |  |  | 待对照 |
| 1278 | `rule-list.mjs:77` | constant | out — 输出容器:domain / domain_suffix / domain_keyword / domain_regex / ip_cidr |  |  | 待对照 |
| 1279 | `rule-list.mjs:78` | constant | seen — 去重集合 |  |  | 待对照 |
| 1280 | `rule-list.mjs:79` | function | push — 去空白、按 'kind 值' 去重后写入 |  |  | 待对照 |
| 1281 | `rule-list.mjs:81` | branch | push 空值 — 空值忽略 |  |  | 待对照 |
| 1282 | `rule-list.mjs:83` | branch | push 去重 — 已出现过的键跳过 |  |  | 待对照 |
| 1283 | `rule-list.mjs:87` | branch | 按行循环 — 按 \r?\n 切行 |  |  | 待对照 |
| 1284 | `rule-list.mjs:90` | branch | 注释行 — 空行 / # / ; / // 开头跳过 |  |  | 待对照 |
| 1285 | `rule-list.mjs:91` | branch | payload: — yaml 列表头跳过 |  |  | 待对照 |
| 1286 | `rule-list.mjs:92` | branch | '- ' 前缀 — 去掉 yaml 列表符号 |  |  | 待对照 |
| 1287 | `rule-list.mjs:93` | command | 去引号 — 去掉首尾单 / 双引号 |  |  | 待对照 |
| 1288 | `rule-list.mjs:96` | constant | parts — 按逗号切分并去空白 |  |  | 待对照 |
| 1289 | `rule-list.mjs:97` | branch | CLASH_TYPES 命中 — 类型映射 + 至少两段时按 Clash 行处理 |  |  | 待对照 |
| 1290 | `rule-list.mjs:99` | branch | ip_cidr 行 — 补掩码后写入,否则原值 |  |  | 待对照 |
| 1291 | `rule-list.mjs:104` | branch | 不认识的 Clash 类型 — 首段像大写类型名(≥2 段)整行跳过 |  |  | 待对照 |
| 1292 | `rule-list.mjs:106` | branch | 裸 IP — isIpLike → ip_cidr |  |  | 待对照 |
| 1293 | `rule-list.mjs:107` | branch | '+.' 前缀 — 域名后缀 |  |  | 待对照 |
| 1294 | `rule-list.mjs:108` | branch | '.' 前缀 — 域名后缀 |  |  | 待对照 |
| 1295 | `rule-list.mjs:109` | branch | 裸域名 — 按域名后缀写入 |  |  | 待对照 |
| 1296 | `rule-list.mjs:112` | default | parseRuleList 返回 — 其余噪音行丢弃,返回五类条件对象 |  |  | 待对照 |
| 1297 | `rule-list.mjs:115` | export | ruleListIsEmpty — 导出函数:五类条件是否全空 |  |  | 待对照 |
| 1298 | `rule-list.mjs:119` | export | looksLikeSrs — 导出函数:前四字节是否为 'SRS' 魔数 |  |  | 待对照 |
| 1299 | `rule-list.mjs:123` | export | parseRuleSource — 导出函数:内核 decompile 回来的源格式 → 五类条件 |  |  | 待对照 |
| 1300 | `rule-list.mjs:124` | constant | out — 输出容器 |  |  | 待对照 |
| 1301 | `rule-list.mjs:125` | constant | seen — 去重集合 |  |  | 待对照 |
| 1302 | `rule-list.mjs:126` | branch | rules 循环 — 非数组按空数组 |  |  | 待对照 |
| 1303 | `rule-list.mjs:127` | branch | 规则非对象 — 跳过 |  |  | 待对照 |
| 1304 | `rule-list.mjs:128` | branch | 字段循环 — 只取五个目标字段 |  |  | 待对照 |
| 1305 | `rule-list.mjs:130` | branch | 单值 / 多值 — 统一 concat 成数组 |  |  | 待对照 |
| 1306 | `rule-list.mjs:132` | branch | 空值 / 重复 — 跳过 |  |  | 待对照 |
| 1307 | `rule-list.mjs:138` | default | parseRuleSource 返回 — 返回五类条件对象 |  |  | 待对照 |
| 1308 | `rule-list.mjs:143` | export | ruleListToSource — 导出函数:五类条件 → sing-box 规则集源格式 { version:3, rules } |  |  | 待对照 |
| 1309 | `rule-list.mjs:145` | branch | 字段循环 — 非空字段才写进 rule |  |  | 待对照 |
| 1310 | `rule-list.mjs:146` | default | ruleListToSource 返回 — 有字段才生成一条 headless rule |  |  | 待对照 |
| 1311 | `rule-owner.mjs:1` | import | customOutboundTag,customPolicyActive,customRuleTag,isNtpDirectRule,normalizeRouting,parsePortSpec — 从 ./routing-model.mjs 导入分流模型函数 |  |  | 待对照 |
| 1312 | `rule-owner.mjs:2` | import | isNodeDirectTag — 从 ./direct-hosts.mjs 导入节点站点直连规则集 tag 判断 |  |  | 待对照 |
| 1313 | `rule-owner.mjs:3` | import | stripShareGuardText,withoutShareGuard — 从 ./client-routes.mjs 导入共享网络前提的剥离 / 去除 |  |  | 待对照 |
| 1314 | `rule-owner.mjs:9` | constant | CUSTOM_CONDITION_KEY — 自定义行类型 → 规则字段映射(domain/domain_suffix/domain_keyword/ip_cidr) |  |  | 待对照 |
| 1315 | `rule-owner.mjs:12` | function | has — 规则是否有某字段(hasOwnProperty) |  |  | 待对照 |
| 1316 | `rule-owner.mjs:13` | function | list — 值统一成数组(undefined/null → []) |  |  | 待对照 |
| 1317 | `rule-owner.mjs:16` | export | isCustomRule — 导出函数:按内容判断该规则是否来自前置自定义分流的某一行 |  |  | 待对照 |
| 1318 | `rule-owner.mjs:17` | default | isCustomRule 提前返回 — 无规则或前置分流未启用 → false |  |  | 待对照 |
| 1319 | `rule-owner.mjs:18` | branch | custom.rules.some — 逐行比对出口与条件 |  |  | 待对照 |
| 1320 | `rule-owner.mjs:19` | branch | 出口比对 — 规则出口与该行换算后的 tag 不一致 → false |  |  | 待对照 |
| 1321 | `rule-owner.mjs:22` | branch | 规则集行 — rule_set 含 tag 或 '<tag>-ip' 即算这一行 |  |  | 待对照 |
| 1322 | `rule-owner.mjs:24` | branch | 端口行 — 拆出 port / port_range 比对 |  |  | 待对照 |
| 1323 | `rule-owner.mjs:26` | function | same — JSON 比较两个可能为空的数组 |  |  | 待对照 |
| 1324 | `rule-owner.mjs:29` | branch | 普通字段行 — 按类型映射字段,要求只有一个且值相等 |  |  | 待对照 |
| 1325 | `rule-owner.mjs:34` | function | policyNames — 启用站点集 + 兜底的名字集合 |  |  | 待对照 |
| 1326 | `rule-owner.mjs:38` | export | ruleOwner — 导出函数:一条路由规则归谁(policy / custom / builtin 的 private\|ntp\|clients\|kernel\|nodes\|other) |  |  | 待对照 |
| 1327 | `rule-owner.mjs:39` | default | ruleOwner 非对象 — 返回 null |  |  | 待对照 |
| 1328 | `rule-owner.mjs:41` | branch | 出口是站点集名 — 返回 { kind:'policy', name } |  |  | 待对照 |
| 1329 | `rule-owner.mjs:42` | branch | 前置自定义分流 — 返回 { kind:'custom', name } |  |  | 待对照 |
| 1330 | `rule-owner.mjs:43` | branch | ip_is_private — 内置 private(私网直连) |  |  | 待对照 |
| 1331 | `rule-owner.mjs:44` | branch | NTP 直连 — 出口是内置直连且 isNtpDirectRule → builtin ntp |  |  | 待对照 |
| 1332 | `rule-owner.mjs:45` | branch | source_ip_cidr / source_mac_address — 终端分流规则 → builtin clients |  |  | 待对照 |
| 1333 | `rule-owner.mjs:47` | branch | 内核自用规则 — 有 action 或 override_address / override_port / inbound → builtin kernel |  |  | 待对照 |
| 1334 | `rule-owner.mjs:48` | branch | 直连域名 / IP 规则 — 出口直连且带 domain / domain_suffix / ip_cidr → builtin nodes |  |  | 待对照 |
| 1335 | `rule-owner.mjs:50` | branch | 直连规则集 — 出口直连且引用节点直连规则集 → builtin nodes |  |  | 待对照 |
| 1336 | `rule-owner.mjs:51` | default | ruleOwner — 其余 → builtin other |  |  | 待对照 |
| 1337 | `rule-owner.mjs:58` | export | parseKernelRuleText — 导出函数:解析内核 rule.String() + ' => ' + action 文本 |  |  | 待对照 |
| 1338 | `rule-owner.mjs:60` | branch | arrow — 找 ' => ' 分隔符 |  |  | 待对照 |
| 1339 | `rule-owner.mjs:61` | branch | cond — 分隔符前是条件串 |  |  | 待对照 |
| 1340 | `rule-owner.mjs:63` | constant | items — key → { values, truncated } 的 Map |  |  | 待对照 |
| 1341 | `rule-owner.mjs:66` | function | flush — 把当前缓冲解析成一个 key=value 项 |  |  | 待对照 |
| 1342 | `rule-owner.mjs:67` | branch | flush 空缓冲 — 空缓冲直接返回 |  |  | 待对照 |
| 1343 | `rule-owner.mjs:69` | branch | flush 无 '=' — 无等号项忽略 |  |  | 待对照 |
| 1344 | `rule-owner.mjs:74` | branch | 方括号值 — [a b c] 拆成数组;以 ... 结尾记为 truncated |  |  | 待对照 |
| 1345 | `rule-owner.mjs:78` | default | 单值 — 其余按单值数组 |  |  | 待对照 |
| 1346 | `rule-owner.mjs:84` | branch | 按字符扫描 — 逐字符累加,方括号内空格不分词 |  |  | 待对照 |
| 1347 | `rule-owner.mjs:85` | branch | '}[' — 进入方括号 depth++ |  |  | 待对照 |
| 1348 | `rule-owner.mjs:86` | branch | ']' — depth-- |  |  | 待对照 |
| 1349 | `rule-owner.mjs:87` | branch | depth 0 空格 — flush 并继续 |  |  | 待对照 |
| 1350 | `rule-owner.mjs:91` | branch | route(...) — 从 action 里取出口名 |  |  | 待对照 |
| 1351 | `rule-owner.mjs:92` | default | parseKernelRuleText 返回 — { items, outbound, action } |  |  | 待对照 |
| 1352 | `rule-owner.mjs:96` | constant | ITEM_KEYS — 生成配置里认的规则字段列表 |  |  | 待对照 |
| 1353 | `rule-owner.mjs:98` | export | ruleItems — 导出函数:配置里的规则 → key → { values, truncated } |  |  | 待对照 |
| 1354 | `rule-owner.mjs:100` | branch | ITEM_KEYS 循环 — 只处理规则里存在的字段 |  |  | 待对照 |
| 1355 | `rule-owner.mjs:101` | branch | 字段不存在 — 跳过 |  |  | 待对照 |
| 1356 | `rule-owner.mjs:102` | branch | 布尔型私网字段 — 为真时记 values:['true'] |  |  | 待对照 |
| 1357 | `rule-owner.mjs:106` | command | items.set — 值统一成字符串数组 |  |  | 待对照 |
| 1358 | `rule-owner.mjs:111` | function | itemsMatch — 内核原文项与配置项是否一致(允许内核截断) |  |  | 待对照 |
| 1359 | `rule-owner.mjs:112` | branch | size 不等 — 返回 false |  |  | 待对照 |
| 1360 | `rule-owner.mjs:113` | branch | 逐 key 比对 — 配置里没有该 key → false |  |  | 待对照 |
| 1361 | `rule-owner.mjs:116` | branch | 值包含 — 内核列出的每个值都要在配置里 |  |  | 待对照 |
| 1362 | `rule-owner.mjs:118` | branch | 数量比对 — 未截断且数量不同(3 个以上截断除外)→ false |  |  | 待对照 |
| 1363 | `rule-owner.mjs:125` | export | findKernelRule — 导出函数:规则原文对回配置里的规则(按内容,不按下标) |  |  | 待对照 |
| 1364 | `rule-owner.mjs:126` | constant | parsed — 先剥离共享网络前提再解析 |  |  | 待对照 |
| 1365 | `rule-owner.mjs:127` | default | 无解析项 — 返回 { index:-1, rule:null, parsed } |  |  | 待对照 |
| 1366 | `rule-owner.mjs:128` | branch | routeRules 循环 — 逐条比对 |  |  | 待对照 |
| 1367 | `rule-owner.mjs:129` | function | rule — 配置规则先去掉共享网络前提 |  |  | 待对照 |
| 1368 | `rule-owner.mjs:131` | branch | 出口不一致 — 跳过 |  |  | 待对照 |
| 1369 | `rule-owner.mjs:132` | branch | action 不一致 — 原文 reject 而规则不是 reject → 跳过 |  |  | 待对照 |
| 1370 | `rule-owner.mjs:133` | branch | itemsMatch 命中 — 返回 { index, rule, parsed } |  |  | 待对照 |
| 1371 | `rule-owner.mjs:135` | default | findKernelRule 未命中 — 返回 { index:-1, rule:null, parsed } |  |  | 待对照 |
| 1372 | `rule-owner.mjs:140` | export | connectionOwner — 导出函数:连接记录 → 归属(链路根是站点集直接返回,否则按规则原文反查) |  |  | 待对照 |
| 1373 | `rule-owner.mjs:141` | function | conf — normalizeRouting(routing) |  |  | 待对照 |
| 1374 | `rule-owner.mjs:142` | branch | root — chains[0] 为链路根 |  |  | 待对照 |
| 1375 | `rule-owner.mjs:143` | branch | 根是站点集 — 返回 { kind:'policy', name: root } |  |  | 待对照 |
| 1376 | `rule-owner.mjs:144` | function | found — findKernelRule(routeRules, text) |  |  | 待对照 |
| 1377 | `rule-owner.mjs:145` | default | 未找到规则 — 返回 null(界面退回显示出口) |  |  | 待对照 |
| 1378 | `rule-owner.mjs:146` | function | owner — ruleOwner(found.rule, routing, builtin) |  |  | 待对照 |
| 1379 | `rule-owner.mjs:147` | default | connectionOwner 返回 — 归属 + found.index,无归属返回 null |  |  | 待对照 |
| 1380 | `ruleset-tags.mjs:3` | constant | SAFE_TAG — 规则集 tag 安全字符正则 /^[A-Za-z0-9._!@-]+$/ |  |  | 待对照 |
| 1381 | `ruleset-tags.mjs:4` | export | isSafeRulesetTag — 导出函数:tag 是字符串、符合安全字符、且不含 '..' |  |  | 待对照 |
| 1382 | `ruleset-tags.mjs:5` | export | rulesetKind — 导出函数:安全 tag 且以 geoip- / geosite- 开头时返回该前缀,否则 null |  |  | 待对照 |
| 1383 | `tun-options.mjs:11` | export | TUN_INTERFACE_NAME — 导出 'openbox-tun':固定 tun 接口名(不用 tun0 以免被占用) |  |  | 待对照 |
| 1384 | `tun-options.mjs:12` | export | TUN_STACKS — 导出 ['mixed','gvisor','system']:可选协议栈 |  |  | 待对照 |
| 1385 | `tun-options.mjs:13` | export | TUN_MTU_MIN — 导出 1280:MTU 下限 |  |  | 待对照 |
| 1386 | `tun-options.mjs:14` | export | TUN_MTU_MAX — 导出 65535:MTU 上限 |  |  | 待对照 |
| 1387 | `tun-options.mjs:15` | export | TUN_MSS_MIN — 导出 536:TCP MSS 下限 |  |  | 待对照 |
| 1388 | `tun-options.mjs:16` | export | TUN_MSS_MAX — 导出 65495:TCP MSS 上限 |  |  | 待对照 |
| 1389 | `tun-options.mjs:18` | function | tun — 取档案 tun 对象,非对象时按空对象 |  |  | 待对照 |
| 1390 | `tun-options.mjs:20` | export | isTunStack — 导出函数:协议栈是否在 TUN_STACKS 里 |  |  | 待对照 |
| 1391 | `tun-options.mjs:21` | export | isTunMtu — 导出函数:0 表示不写,否则须为 1280..65535 整数 |  |  | 待对照 |
| 1392 | `tun-options.mjs:22` | export | isTunMss — 导出函数:0 表示不钳制,否则须为 536..65495 整数 |  |  | 待对照 |
| 1393 | `tun-options.mjs:24` | default | tunStack — 档案 tun.stack 非法或缺省时返回 'mixed' |  |  | 待对照 |
| 1394 | `tun-options.mjs:25` | default | tunMtu — 档案 tun.mtu 非法或缺省时返回 0(内核默认 9000) |  |  | 待对照 |
| 1395 | `tun-options.mjs:26` | default | tunTcpMss — 档案 tun.tcpMss 非法或缺省时返回 0(不钳制) |  |  | 待对照 |
| 1396 | `check-config.test.mjs:1` | import | assert — import assert from node:assert/strict |  |  | 待对照 |
| 1397 | `check-config.test.mjs:2` | import | test — import test from node:test |  |  | 待对照 |
| 1398 | `check-config.test.mjs:3` | import | execFileSync — import from node:child_process |  |  | 待对照 |
| 1399 | `check-config.test.mjs:4` | import | fs — import fs from node:fs |  |  | 待对照 |
| 1400 | `check-config.test.mjs:5` | import | os — import os from node:os |  |  | 待对照 |
| 1401 | `check-config.test.mjs:6` | import | path — import path from node:path |  |  | 待对照 |
| 1402 | `check-config.test.mjs:7` | import | fileURLToPath — import from node:url |  |  | 待对照 |
| 1403 | `check-config.test.mjs:8` | import | buildConfig, buildConfigDetailed — from ./config.mjs |  |  | 待对照 |
| 1404 | `check-config.test.mjs:9` | import | parseSubscription — from ./subscription.mjs |  |  | 待对照 |
| 1405 | `check-config.test.mjs:10` | import | renameNodes — from ./rename.mjs |  |  | 待对照 |
| 1406 | `check-config.test.mjs:11` | import | groupNodesByRegion — from ./groups.mjs |  |  | 待对照 |
| 1407 | `check-config.test.mjs:12` | import | buildRoute — from ./routing.mjs |  |  | 待对照 |
| 1408 | `check-config.test.mjs:13` | import | builtinTags — from ./user-groups.mjs |  |  | 待对照 |
| 1409 | `check-config.test.mjs:14` | import | FLIP_PLACEHOLDER_SRS_BASE64, flipFlagContent, isFlipBypassTag, isFlipNeedTag, isFlipTag — from ./flip.mjs |  |  | 待对照 |
| 1410 | `check-config.test.mjs:15` | import | isNodeDirectTag, nodeDirectSources — from ./direct-hosts.mjs |  |  | 待对照 |
| 1411 | `check-config.test.mjs:16` | import | withoutShareGuard — from ./client-routes.mjs |  |  | 待对照 |
| 1412 | `check-config.test.mjs:18` | constant | enginedir — path.dirname(fileURLToPath(import.meta.url)) |  |  | 待对照 |
| 1413 | `check-config.test.mjs:19` | constant | sbBin — path.resolve(enginedir, '../../.tools/sing-box') |  |  | 待对照 |
| 1414 | `check-config.test.mjs:20` | constant | hasBin — fs.existsSync(sbBin) |  |  | 待对照 |
| 1415 | `check-config.test.mjs:24` | constant | inCI — process.env.CI === 'true' \|\| GITHUB_ACTIONS === 'true' |  |  | 待对照 |
| 1416 | `check-config.test.mjs:25` | constant | missingBin — missing sing-box binary message |  |  | 待对照 |
| 1417 | `check-config.test.mjs:26` | default | skipIfNoBin — hasBin \|\| inCI ? false : missingBin |  |  | 待对照 |
| 1418 | `check-config.test.mjs:27` | function | requireBin — assert.fail if !hasBin; CI cannot skip |  |  | 待对照 |
| 1419 | `check-config.test.mjs:29` | function | compileSrs — compile placeholder .json to .srs via sing-box rule-set compile |  |  | 待对照 |
| 1420 | `check-config.test.mjs:30` | constant | src — path.join(dir, tag + .json) |  |  | 待对照 |
| 1421 | `check-config.test.mjs:31` | constant | out — path.join(dir, tag + .srs) |  |  | 待对照 |
| 1422 | `check-config.test.mjs:32` | file-write | src — write placeholder rules JSON version 1 domain tag.example.com |  |  | 待对照 |
| 1423 | `check-config.test.mjs:33` | command | sing-box rule-set compile — execFileSync(sbBin, ['rule-set','compile','--output',out,src]) |  |  | 待对照 |
| 1424 | `check-config.test.mjs:41` | function | writeNodeDirect — write node-direct rule set source JSON for entry |  |  | 待对照 |
| 1425 | `check-config.test.mjs:42` | constant | sources — nodeDirectSources({domains:['node.example.com'],cidrs:[]}) |  |  | 待对照 |
| 1426 | `check-config.test.mjs:43` | file-write | entry.path dir — fs.mkdirSync(path.dirname(entry.path),{recursive:true}) |  |  | 待对照 |
| 1427 | `check-config.test.mjs:44` | file-write | entry.path — fs.writeFileSync(entry.path, JSON.stringify(sources[entry.tag])) |  |  | 待对照 |
| 1428 | `check-config.test.mjs:46` | function | prepareFlip — rewrite flip rule_set paths into temp flip/ dir and materialize files |  |  | 待对照 |
| 1429 | `check-config.test.mjs:47` | default | on — let on = true (first flip flag content ON) |  |  | 待对照 |
| 1430 | `check-config.test.mjs:48` | branch | for config.route.rule_set — iterate rule_set entries, tolerate missing route |  |  | 待对照 |
| 1431 | `check-config.test.mjs:49` | branch | if isNodeDirectTag — writeNodeDirect then continue |  |  | 待对照 |
| 1432 | `check-config.test.mjs:53` | branch | if !isFlipTag — continue, leave non-flip entry untouched |  |  | 待对照 |
| 1433 | `check-config.test.mjs:54` | field | entry.path — reassigned to path.join(dir,'flip',path.basename(entry.path)) |  |  | 待对照 |
| 1434 | `check-config.test.mjs:55` | file-write | flip dir — mkdirSync recursive for new path dirname |  |  | 待对照 |
| 1435 | `check-config.test.mjs:56` | branch | isFlipBypassTag \|\| isFlipNeedTag — write embedded FLIP_PLACEHOLDER_SRS_BASE64 bytes |  |  | 待对照 |
| 1436 | `check-config.test.mjs:57` | branch | else flip flag — write flipFlagContent(on) and toggle on |  |  | 待对照 |
| 1437 | `check-config.test.mjs:61` | test | 生成的配置通过 sing-box check（全协议 + wireguard + DNS 分流 + 上游 TCP） — skip: skipIfNoBin |  |  | 待对照 |
| 1438 | `check-config.test.mjs:63` | file-write | dir — fs.mkdtempSync(os.tmpdir()/openbox-check-) |  |  | 待对照 |
| 1439 | `check-config.test.mjs:66` | constant | sub — multi-protocol share links: ss, trojan, hysteria2, anytls, vmess grpc, vless h2, vless ws+ed |  |  | 待对照 |
| 1440 | `check-config.test.mjs:76` | field | parseSubscription(sub).nodes — destructure nodes |  |  | 待对照 |
| 1441 | `check-config.test.mjs:77` | constant | renamed — renameNodes(nodes) |  |  | 待对照 |
| 1442 | `check-config.test.mjs:78` | field | groupNodesByRegion(renamed).groups — region groups |  |  | 待对照 |
| 1443 | `check-config.test.mjs:80` | default | profile.ipv6 — true |  |  | 待对照 |
| 1444 | `check-config.test.mjs:82` | field | profile.dns — split true, direct 223.5.5.5 tcp, proxy 1.1.1.1 tcp |  |  | 待对照 |
| 1445 | `check-config.test.mjs:83` | field | profile.routing — proxyTag PROXY, categories geosite-geolocation-!cn, directRulesets geosite-cn+geoip-cn, adBlock true, fallback PROXY |  |  | 待对照 |
| 1446 | `check-config.test.mjs:84` | field | profile.rulesetDir — dir |  |  | 待对照 |
| 1447 | `check-config.test.mjs:85` | field | profile.clashApiSecret — testsecret |  |  | 待对照 |
| 1448 | `check-config.test.mjs:87` | export | buildConfig — entry point under test: config from nodes/regionGroups/profile |  |  | 待对照 |
| 1449 | `check-config.test.mjs:88` | test | assert dns-direct — server object equals {type:tcp,tag:dns-direct,server:223.5.5.5} |  |  | 待对照 |
| 1450 | `check-config.test.mjs:89` | test | assert dns-proxy type — equals tcp |  |  | 待对照 |
| 1451 | `check-config.test.mjs:91` | field | buildRoute(...).rulesetTags — referenced rule_set tags |  |  | 待对照 |
| 1452 | `check-config.test.mjs:92` | branch | for rulesetTags — compileSrs per tag |  |  | 待对照 |
| 1453 | `check-config.test.mjs:93` | constant | cfgPath — path.join(dir,'config.json') |  |  | 待对照 |
| 1454 | `check-config.test.mjs:94` | function | prepareFlip(config,dir) — materialize flip files |  |  | 待对照 |
| 1455 | `check-config.test.mjs:95` | file-write | cfgPath — write generated config JSON |  |  | 待对照 |
| 1456 | `check-config.test.mjs:97` | command | sing-box check — execFileSync(sbBin,['check','-c',cfgPath]) non-zero throws |  |  | 待对照 |
| 1457 | `check-config.test.mjs:99` | file-write | dir — fs.rmSync(dir,{recursive:true,force:true}) teardown |  |  | 待对照 |
| 1458 | `check-config.test.mjs:103` | test | 热切换模式生成的配置通过 sing-box check — paired logical rules, flip rule sets, bypass dynamic set |  |  | 待对照 |
| 1459 | `check-config.test.mjs:105` | import | flip.mjs dynamic import — flipFlagContent, flipPlaceholderSource, isFlipBypassTag, isFlipTag |  |  | 待对照 |
| 1460 | `check-config.test.mjs:106` | file-write | dir — mkdtemp openbox-check-flip- |  |  | 待对照 |
| 1461 | `check-config.test.mjs:107` | constant | flipDir — path.join(dir,'flip') |  |  | 待对照 |
| 1462 | `check-config.test.mjs:108` | file-write | flipDir — fs.mkdirSync(flipDir) |  |  | 待对照 |
| 1463 | `check-config.test.mjs:112` | field | userGroups — [{id:g,name:香港-自动,type:urltest,mode:dynamic,keywords:[]}] |  |  | 待对照 |
| 1464 | `check-config.test.mjs:114` | field | profile.ipv6/ipv6Proxy/rejectQuic — true / ipv4 / true |  |  | 待对照 |
| 1465 | `check-config.test.mjs:115` | field | profile.dns — split true, mode hijack, direct 223.5.5.5, proxy 1.1.1.1 tcp |  |  | 待对照 |
| 1466 | `check-config.test.mjs:118` | field | profile.tun.autoRedirect — false (macOS binary lacks auto_redirect) |  |  | 待对照 |
| 1467 | `check-config.test.mjs:119` | field | clientRoutes — [{id:c1,enabled:true,sources:[192.168.1.10],outbound:国内}] |  |  | 待对照 |
| 1468 | `check-config.test.mjs:120` | field | profile.routing.custom — fallbackDefault direct, ipCidr 10.8.0.0/16 → 香港-自动, geoip telegram → block |  |  | 待对照 |
| 1469 | `check-config.test.mjs:121` | field | routing.policies[0] — Google: default 香港-自动, rulesets geosite-google+geoip-google, domainSuffix gstatic.com |  |  | 待对照 |
| 1470 | `check-config.test.mjs:122` | field | routing.policies[1] — 国内: default direct, rulesets geoip-cn+geosite-cn |  |  | 待对照 |
| 1471 | `check-config.test.mjs:123` | field | routing.policies[2] — 纯IP: default direct, ipCidr 203.0.113.0/24 |  |  | 待对照 |
| 1472 | `check-config.test.mjs:125` | field | profile.clashApiSecret — testsecret |  |  | 待对照 |
| 1473 | `check-config.test.mjs:127` | export | buildConfig — with userGroups, flipDir, localSubnets 192.168.1.0/24 |  |  | 待对照 |
| 1474 | `check-config.test.mjs:128` | test | assert dns logical — dns rules contain type logical (paired rules) |  |  | 待对照 |
| 1475 | `check-config.test.mjs:129` | test | assert route logical — route rules contain type logical |  |  | 待对照 |
| 1476 | `check-config.test.mjs:131` | constant | guarded — logical rules with inverted domain_regex precondition |  |  | 待对照 |
| 1477 | `check-config.test.mjs:132` | test | assert guarded outbound — includes Google and 纯IP |  |  | 待对照 |
| 1478 | `check-config.test.mjs:133` | test | assert guarded 香港-自动 — custom ipCidr row also guarded |  |  | 待对照 |
| 1479 | `check-config.test.mjs:134` | test | assert guarded reject — action reject rule also guarded |  |  | 待对照 |
| 1480 | `check-config.test.mjs:136` | file-write | ph.json — flipPlaceholderSource() |  |  | 待对照 |
| 1481 | `check-config.test.mjs:137` | command | sing-box rule-set compile — compile ph.json → ph.srs |  |  | 待对照 |
| 1482 | `check-config.test.mjs:138` | default | on — let on = true |  |  | 待对照 |
| 1483 | `check-config.test.mjs:139` | branch | for config.route.rule_set — materialize each rule set file |  |  | 待对照 |
| 1484 | `check-config.test.mjs:140` | branch | if isFlipBypassTag — copy placeholder ph.srs |  |  | 待对照 |
| 1485 | `check-config.test.mjs:141` | branch | else if isFlipTag — write flipFlagContent(on), toggle |  |  | 待对照 |
| 1486 | `check-config.test.mjs:142` | branch | else if isNodeDirectTag — writeNodeDirect(entry) |  |  | 待对照 |
| 1487 | `check-config.test.mjs:143` | branch | else — compileSrs(dir, entry.tag) |  |  | 待对照 |
| 1488 | `check-config.test.mjs:145` | constant | cfgPath — config.json in temp dir |  |  | 待对照 |
| 1489 | `check-config.test.mjs:146` | function | prepareFlip — rewrite flip paths |  |  | 待对照 |
| 1490 | `check-config.test.mjs:147` | file-write | cfgPath — write config |  |  | 待对照 |
| 1491 | `check-config.test.mjs:148` | command | sing-box check — execFileSync check -c cfgPath |  |  | 待对照 |
| 1492 | `check-config.test.mjs:150` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1493 | `check-config.test.mjs:154` | test | 热切换旁路的占位 .srs 与内核现编一致 — base64 byte equality and decompile round trip |  |  | 待对照 |
| 1494 | `check-config.test.mjs:156` | import | FLIP_PLACEHOLDER_SRS_BASE64, FLIP_BYPASS_PLACEHOLDER, flipPlaceholderSource — dynamic import ./flip.mjs |  |  | 待对照 |
| 1495 | `check-config.test.mjs:157` | file-write | dir — mkdtemp openbox-check-ph- |  |  | 待对照 |
| 1496 | `check-config.test.mjs:159` | file-write | ph.json — write flipPlaceholderSource() |  |  | 待对照 |
| 1497 | `check-config.test.mjs:160` | command | sing-box rule-set compile — ph.json → ph.srs |  |  | 待对照 |
| 1498 | `check-config.test.mjs:161` | test | assert placeholder base64 — compiled .srs base64 equals FLIP_PLACEHOLDER_SRS_BASE64 |  |  | 待对照 |
| 1499 | `check-config.test.mjs:163` | file-write | embedded.srs — write embedded placeholder bytes |  |  | 待对照 |
| 1500 | `check-config.test.mjs:164` | command | sing-box rule-set decompile — embedded.srs → back.json |  |  | 待对照 |
| 1501 | `check-config.test.mjs:165` | test | assert decompiled — rules equals [{ip_cidr: FLIP_BYPASS_PLACEHOLDER}] |  |  | 待对照 |
| 1502 | `check-config.test.mjs:167` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1503 | `check-config.test.mjs:171` | test | 坏节点（缺 method）导致 check 失败 — expects sing-box check to throw |  |  | 待对照 |
| 1504 | `check-config.test.mjs:175` | field | config — log warn, tun inbound 172.19.0.1/30, shadowsocks outbound without method |  |  | 待对照 |
| 1505 | `check-config.test.mjs:180` | constant | cfgPath — bad.json |  |  | 待对照 |
| 1506 | `check-config.test.mjs:181` | function | prepareFlip — no-op for config without rule_set |  |  | 待对照 |
| 1507 | `check-config.test.mjs:182` | file-write | cfgPath — write bad config |  |  | 待对照 |
| 1508 | `check-config.test.mjs:183` | command | sing-box check — assert.throws on non-zero exit |  |  | 待对照 |
| 1509 | `check-config.test.mjs:185` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1510 | `check-config.test.mjs:189` | test | sing-box JSON 订阅 → wireguard endpoint 通过 check — endpoints preserved |  |  | 待对照 |
| 1511 | `check-config.test.mjs:196` | field | subJson — outbounds shadowsocks US-SS + endpoints wireguard US-WG with real base64 keys |  |  | 待对照 |
| 1512 | `check-config.test.mjs:212` | field | parseSubscription(subJson) — nodes + format |  |  | 待对照 |
| 1513 | `check-config.test.mjs:213` | test | assert format — equals singbox |  |  | 待对照 |
| 1514 | `check-config.test.mjs:216` | field | profile — ipv6 true, dns split, routing categories, adBlock false |  |  | 待对照 |
| 1515 | `check-config.test.mjs:223` | export | buildConfig — called |  |  | 待对照 |
| 1516 | `check-config.test.mjs:225` | test | assert endpoints — length === 1 |  |  | 待对照 |
| 1517 | `check-config.test.mjs:226` | test | assert endpoint type — wireguard |  |  | 待对照 |
| 1518 | `check-config.test.mjs:228` | field | rulesetTags — from buildRoute |  |  | 待对照 |
| 1519 | `check-config.test.mjs:229` | branch | for rulesetTags — compileSrs per tag |  |  | 待对照 |
| 1520 | `check-config.test.mjs:230` | constant | cfgPath — config.json |  |  | 待对照 |
| 1521 | `check-config.test.mjs:231` | function | prepareFlip — materialize flip files |  |  | 待对照 |
| 1522 | `check-config.test.mjs:232` | file-write | cfgPath — write config |  |  | 待对照 |
| 1523 | `check-config.test.mjs:234` | command | sing-box check — execFileSync check |  |  | 待对照 |
| 1524 | `check-config.test.mjs:236` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1525 | `check-config.test.mjs:240` | test | dns.mode=dnsmasq 配置通过 check（仅 dns-in 劫持） — anti hijack loop regression |  |  | 待对照 |
| 1526 | `check-config.test.mjs:244` | constant | sub — 4 links ss/trojan/hysteria2/anytls |  |  | 待对照 |
| 1527 | `check-config.test.mjs:253` | field | profile — dns mode dnsmasq, adBlock true, adRuleset geosite-category-ads-all |  |  | 待对照 |
| 1528 | `check-config.test.mjs:260` | export | buildConfig — called |  |  | 待对照 |
| 1529 | `check-config.test.mjs:263` | constant | hijack — route rule with action hijack-dns |  |  | 待对照 |
| 1530 | `check-config.test.mjs:264` | test | assert hijack exists — hijack-dns rule required |  |  | 待对照 |
| 1531 | `check-config.test.mjs:265` | test | assert hijack inbound — includes dns-in |  |  | 待对照 |
| 1532 | `check-config.test.mjs:267` | test | assert no protocol:dns global rule — prevents tun→dns-in loop |  |  | 待对照 |
| 1533 | `check-config.test.mjs:269` | field | dnsIn — inbound type direct tag dns-in |  |  | 待对照 |
| 1534 | `check-config.test.mjs:270` | test | assert dnsIn exists — direct inbound present |  |  | 待对照 |
| 1535 | `check-config.test.mjs:271` | test | assert dnsIn listen — 0.0.0.0 or :: |  |  | 待对照 |
| 1536 | `check-config.test.mjs:272` | test | assert dnsIn port — 7853 |  |  | 待对照 |
| 1537 | `check-config.test.mjs:274` | field | rulesetTags — from buildRoute |  |  | 待对照 |
| 1538 | `check-config.test.mjs:275` | branch | for rulesetTags — compileSrs |  |  | 待对照 |
| 1539 | `check-config.test.mjs:276` | constant | cfgPath — config.json |  |  | 待对照 |
| 1540 | `check-config.test.mjs:277` | function | prepareFlip — materialize |  |  | 待对照 |
| 1541 | `check-config.test.mjs:278` | file-write | cfgPath — write config |  |  | 待对照 |
| 1542 | `check-config.test.mjs:280` | command | sing-box check — execFileSync check |  |  | 待对照 |
| 1543 | `check-config.test.mjs:282` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1544 | `check-config.test.mjs:286` | test | 节点服务器/终端分流 直连/不进内核 配置通过 check — bypass first-packet, per-terminal direct resolver, dnsmasq hostnames |  |  | 待对照 |
| 1545 | `check-config.test.mjs:290` | constant | sub — single ss link US-01 |  |  | 待对照 |
| 1546 | `check-config.test.mjs:291` | field | renamed — renameNodes(parseSubscription(sub).nodes) |  |  | 待对照 |
| 1547 | `check-config.test.mjs:292` | field | groups — groupNodesByRegion(renamed).groups |  |  | 待对照 |
| 1548 | `check-config.test.mjs:293` | constant | proxy — groups[0].name |  |  | 待对照 |
| 1549 | `check-config.test.mjs:295` | default | profile.ipv6 — false |  |  | 待对照 |
| 1550 | `check-config.test.mjs:296` | field | profile.tun.autoRedirect — true |  |  | 待对照 |
| 1551 | `check-config.test.mjs:297` | field | profile.dns — mode dnsmasq, fakeIpForProxy true |  |  | 待对照 |
| 1552 | `check-config.test.mjs:299` | field | routing.proxyTag — PROXY |  |  | 待对照 |
| 1553 | `check-config.test.mjs:300` | field | routing.policies — [{id:g,name:谷歌,default:proxy,rulesets:[geosite-google,geoip-google]}] |  |  | 待对照 |
| 1554 | `check-config.test.mjs:301` | field | routing.custom.rules — ipCidr 10.77.0.0/16, geoip telegram, port 51820, domainSuffix x.test all → proxy |  |  | 待对照 |
| 1555 | `check-config.test.mjs:307` | field | routing.fallbackDefault — direct |  |  | 待对照 |
| 1556 | `check-config.test.mjs:311` | field | clientRoutes[0] — id a, sources 192.168.3.18, outbound builtinTags([]).direct |  |  | 待对照 |
| 1557 | `check-config.test.mjs:312` | field | clientRoutes[1] — id b, match mac, macs 00:15:5d:03:0a:12, outbound direct |  |  | 待对照 |
| 1558 | `check-config.test.mjs:313` | field | clientRoutes[2] — id c, match mac, macs aa:bb:cc:00:11:22, bypass true |  |  | 待对照 |
| 1559 | `check-config.test.mjs:315` | field | clientRoutes[3] — id d, match ip, sources 10.99.0.8, admit true |  |  | 待对照 |
| 1560 | `check-config.test.mjs:317` | field | profile.rulesetDir — dir |  |  | 待对照 |
| 1561 | `check-config.test.mjs:318` | field | profile.clashApiSecret — testsecret |  |  | 待对照 |
| 1562 | `check-config.test.mjs:322` | export | buildConfigDetailed — with directHostCidrs 203.0.113.7/32; returns config + directHosts |  |  | 待对照 |
| 1563 | `check-config.test.mjs:323` | test | assert directHosts.cidrs — includes 203.0.113.7/32 |  |  | 待对照 |
| 1564 | `check-config.test.mjs:324` | field | route.rules destructure — [nodesRule, ipRule, macRule, sniff] |  |  | 待对照 |
| 1565 | `check-config.test.mjs:325` | test | assert nodesRule action — bypass |  |  | 待对照 |
| 1566 | `check-config.test.mjs:326` | test | assert nodesRule rule_set — obnode-direct-ip |  |  | 待对照 |
| 1567 | `check-config.test.mjs:327` | test | assert ipRule action — bypass |  |  | 待对照 |
| 1568 | `check-config.test.mjs:328` | test | assert ipRule outbound — undefined (first-packet only) |  |  | 待对照 |
| 1569 | `check-config.test.mjs:329` | test | assert ipRule source — source_ip_cidr 192.168.3.18/32 |  |  | 待对照 |
| 1570 | `check-config.test.mjs:330` | test | assert macRule source_mac_address — 00:15:5d:03:0a:12 |  |  | 待对照 |
| 1571 | `check-config.test.mjs:331` | test | assert sniff — {action:sniff} |  |  | 待对照 |
| 1572 | `check-config.test.mjs:332` | test | assert dns-terminal-direct — dns server tag present |  |  | 待对照 |
| 1573 | `check-config.test.mjs:333` | test | assert dns-in-direct inbound — listen_port 7855 |  |  | 待对照 |
| 1574 | `check-config.test.mjs:334` | test | assert dns rule inbound dns-in-direct — server dns-terminal-direct |  |  | 待对照 |
| 1575 | `check-config.test.mjs:335` | test | assert dns-local server — present |  |  | 待对照 |
| 1576 | `check-config.test.mjs:336` | field | rulesetTags — from buildRoute |  |  | 待对照 |
| 1577 | `check-config.test.mjs:337` | branch | for rulesetTags — compileSrs |  |  | 待对照 |
| 1578 | `check-config.test.mjs:338` | constant | cfgPath — config.json |  |  | 待对照 |
| 1579 | `check-config.test.mjs:339` | function | prepareFlip — materialize |  |  | 待对照 |
| 1580 | `check-config.test.mjs:342` | branch | if process.platform !== linux && tun — delete tun.auto_redirect for macOS check |  |  | 待对照 |
| 1581 | `check-config.test.mjs:344` | file-write | cfgPath — write config |  |  | 待对照 |
| 1582 | `check-config.test.mjs:345` | command | sing-box check — execFileSync check |  |  | 待对照 |
| 1583 | `check-config.test.mjs:347` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1584 | `check-config.test.mjs:354` | branch | for mode of ['dnsmasq','hijack'] — two test variants |  |  | 待对照 |
| 1585 | `check-config.test.mjs:355` | test | 共享网络入站不吃终端分流规则 — share-* inbounds excluded from sourced rules, rule count unchanged |  |  | 待对照 |
| 1586 | `check-config.test.mjs:359` | constant | sub — single ss link |  |  | 待对照 |
| 1587 | `check-config.test.mjs:360` | field | renamed — renameNodes(parseSubscription(sub).nodes) |  |  | 待对照 |
| 1588 | `check-config.test.mjs:361` | field | groups — groupNodesByRegion(renamed) |  |  | 待对照 |
| 1589 | `check-config.test.mjs:363` | constant | builtin — builtinTags([]) |  |  | 待对照 |
| 1590 | `check-config.test.mjs:365` | default | base.ipv6 — false |  |  | 待对照 |
| 1591 | `check-config.test.mjs:366` | field | base.tun.autoRedirect — true |  |  | 待对照 |
| 1592 | `check-config.test.mjs:367` | field | base.dns — split, mode param, fakeIpForProxy true |  |  | 待对照 |
| 1593 | `check-config.test.mjs:370` | field | base.routing.policies — 谷歌 policy → proxy |  |  | 待对照 |
| 1594 | `check-config.test.mjs:371` | field | base.routing.custom.rules — ipCidr 10.77.0.0/16 → proxy |  |  | 待对照 |
| 1595 | `check-config.test.mjs:372` | field | base.routing.fallbackDefault — direct |  |  | 待对照 |
| 1596 | `check-config.test.mjs:375` | field | clientRoutes a — sources 192.168.3.18 → builtin.direct |  |  | 待对照 |
| 1597 | `check-config.test.mjs:376` | field | clientRoutes b — match mac 00:15:5d:03:0a:12 → builtin.direct |  |  | 待对照 |
| 1598 | `check-config.test.mjs:377` | field | clientRoutes c — match mac aa:bb:cc:00:11:22 bypass true |  |  | 待对照 |
| 1599 | `check-config.test.mjs:378` | field | clientRoutes e — sources 192.168.3.20 → proxy |  |  | 待对照 |
| 1600 | `check-config.test.mjs:379` | field | clientRoutes f — sources 192.168.3.21 → builtin.block |  |  | 待对照 |
| 1601 | `check-config.test.mjs:384` | field | servers — home shadowsocks 8388 enabled, lan mixed 7899 enabled, off disabled |  |  | 待对照 |
| 1602 | `check-config.test.mjs:389` | function | build(profile) — buildConfigDetailed(...).config with directHostCidrs |  |  | 待对照 |
| 1603 | `check-config.test.mjs:390` | constant | plain — build(base) baseline without servers |  |  | 待对照 |
| 1604 | `check-config.test.mjs:391` | constant | config — build({...base, servers}) |  |  | 待对照 |
| 1605 | `check-config.test.mjs:392` | constant | shareTags — ['share-home','share-lan'] |  |  | 待对照 |
| 1606 | `check-config.test.mjs:393` | test | assert share inbound tags — disabled server has no inbound |  |  | 待对照 |
| 1607 | `check-config.test.mjs:394` | function | hasSource — rule has source_ip_cidr or source_mac_address |  |  | 待对照 |
| 1608 | `check-config.test.mjs:395` | branch | for key of ['route','dns'] — compare plain vs share-guarded rules |  |  | 待对照 |
| 1609 | `check-config.test.mjs:398` | test | assert rule count — after.length === before.length per key |  |  | 待对照 |
| 1610 | `check-config.test.mjs:400` | branch | after.forEach — per-rule comparison by index |  |  | 待对照 |
| 1611 | `check-config.test.mjs:402` | branch | sourced check — old has source or logical with sourced child |  |  | 待对照 |
| 1612 | `check-config.test.mjs:403` | branch | if !sourced — assert rule deepEqual old (untouched) |  |  | 待对照 |
| 1613 | `check-config.test.mjs:408` | test | assert guarded rule type — logical, mode and |  |  | 待对照 |
| 1614 | `check-config.test.mjs:410` | test | assert share guard child — last child {inbound:shareTags,invert:true} |  |  | 待对照 |
| 1615 | `check-config.test.mjs:411` | test | assert withoutShareGuard(rule) — equals original rule |  |  | 待对照 |
| 1616 | `check-config.test.mjs:413` | test | assert guarded >= 3 — all terminal rules guarded |  |  | 待对照 |
| 1617 | `check-config.test.mjs:415` | field | rulesetTags — buildRoute(base.routing, dir) |  |  | 待对照 |
| 1618 | `check-config.test.mjs:416` | branch | for rulesetTags — compileSrs |  |  | 待对照 |
| 1619 | `check-config.test.mjs:417` | constant | cfgPath — config.json |  |  | 待对照 |
| 1620 | `check-config.test.mjs:418` | function | prepareFlip — materialize |  |  | 待对照 |
| 1621 | `check-config.test.mjs:420` | branch | if platform !== linux && tun — delete auto_redirect |  |  | 待对照 |
| 1622 | `check-config.test.mjs:421` | file-write | cfgPath — write config |  |  | 待对照 |
| 1623 | `check-config.test.mjs:422` | command | sing-box check — execFileSync check |  |  | 待对照 |
| 1624 | `check-config.test.mjs:424` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1625 | `check-config.test.mjs:429` | test | 一个节点都没命中的用户组也能过 check — empty group falls back to 直连 placeholder |  |  | 待对照 |
| 1626 | `check-config.test.mjs:433` | field | nodes — single trojan HK-01 |  |  | 待对照 |
| 1627 | `check-config.test.mjs:436` | command | sing-box rule-set compile — compileSrs geosite-cn placeholder |  |  | 待对照 |
| 1628 | `check-config.test.mjs:437` | command | sing-box rule-set compile — compileSrs geoip-cn placeholder |  |  | 待对照 |
| 1629 | `check-config.test.mjs:438` | export | buildConfig — called with empty user group |  |  | 待对照 |
| 1630 | `check-config.test.mjs:444` | field | profile.dns — split, direct 223.5.5.5, proxy 1.1.1.1 |  |  | 待对照 |
| 1631 | `check-config.test.mjs:447` | field | routing.proxyTag — PROXY |  |  | 待对照 |
| 1632 | `check-config.test.mjs:448` | field | routing.regionId — hkmo |  |  | 待对照 |
| 1633 | `check-config.test.mjs:449` | field | routing.policies[0] — 爱尔兰站点 rulesets geosite-cn default 爱尔兰-自动 |  |  | 待对照 |
| 1634 | `check-config.test.mjs:455` | field | userGroups[0] — id ie, name 爱尔兰-自动, urltest dynamic, keywords ie/爱尔兰, icon IE |  |  | 待对照 |
| 1635 | `check-config.test.mjs:459` | test | assert empty group kept — outbound 爱尔兰-自动 exists |  |  | 待对照 |
| 1636 | `check-config.test.mjs:461` | test | assert empty group fallback — outbounds equals [直连] |  |  | 待对照 |
| 1637 | `check-config.test.mjs:462` | field | sel — outbound 爱尔兰站点 |  |  | 待对照 |
| 1638 | `check-config.test.mjs:463` | test | assert selector default — 爱尔兰-自动 |  |  | 待对照 |
| 1639 | `check-config.test.mjs:464` | test | assert policy rule — route rule outbound 爱尔兰站点 exists |  |  | 待对照 |
| 1640 | `check-config.test.mjs:467` | constant | file — config.json |  |  | 待对照 |
| 1641 | `check-config.test.mjs:468` | function | prepareFlip — materialize |  |  | 待对照 |
| 1642 | `check-config.test.mjs:469` | file-write | file — write pretty config JSON |  |  | 待对照 |
| 1643 | `check-config.test.mjs:470` | command | sing-box check — execFileSync check stdio pipe |  |  | 待对照 |
| 1644 | `check-config.test.mjs:472` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1645 | `check-config.test.mjs:479` | branch | for fallbackDefault of ['direct','proxy'] — two whole-config variants |  |  | 待对照 |
| 1646 | `check-config.test.mjs:480` | test | 兜底=…整份配置过 sing-box check — order, selectors, block outbound, dns local/detour |  |  | 待对照 |
| 1647 | `check-config.test.mjs:482` | file-write | dir — mkdtemp openbox-check-<fallback>- |  |  | 待对照 |
| 1648 | `check-config.test.mjs:484` | field | sub — trojan HK-01, ss US-01, unknown country Node-X |  |  | 待对照 |
| 1649 | `check-config.test.mjs:493` | field | renamed — renameNodes(nodes) |  |  | 待对照 |
| 1650 | `check-config.test.mjs:495` | test | assert unknown country group — groups contain 其他地区 |  |  | 待对照 |
| 1651 | `check-config.test.mjs:499` | field | profile.dns — mode dnsmasq, direct wan, proxy 1.1.1.1 |  |  | 待对照 |
| 1652 | `check-config.test.mjs:501` | field | routing.proxyTag/fallbackDefault/adBlock — PROXY / param / true |  |  | 待对照 |
| 1653 | `check-config.test.mjs:506` | field | policy 谷歌 — default direct, rulesets geosite-google, domain/domainSuffix/domainKeyword/ipCidr |  |  | 待对照 |
| 1654 | `check-config.test.mjs:513` | field | policy 广告拦截 — default block, domainSuffix ads.example.com |  |  | 待对照 |
| 1655 | `check-config.test.mjs:517` | field | policy 中国 rulesets — geosite-cn, geosite-36kr@ads, geosite-geolocation-!cn |  |  | 待对照 |
| 1656 | `check-config.test.mjs:525` | export | buildConfig — with userGroups 所有-自动 and systemDns 192.168.1.1 |  |  | 待对照 |
| 1657 | `check-config.test.mjs:533` | branch | for config.route.rule_set — compileSrs per entry.tag |  |  | 待对照 |
| 1658 | `check-config.test.mjs:536` | test | assert route.final — equals 其他 (fallback selector) |  |  | 待对照 |
| 1659 | `check-config.test.mjs:537` | field | fb — outbound 其他 |  |  | 待对照 |
| 1660 | `check-config.test.mjs:538` | test | assert fallback default — 直连 when direct else 所有-自动 |  |  | 待对照 |
| 1661 | `check-config.test.mjs:542` | test | assert selector members — 谷歌 outbounds [直连, 所有-自动, 拒绝] |  |  | 待对照 |
| 1662 | `check-config.test.mjs:543` | test | assert block outbound exists — type block present |  |  | 待对照 |
| 1663 | `check-config.test.mjs:546` | test | assert dns-direct from systemDns — {type:udp,tag:dns-direct,server:192.168.1.1} without detour |  |  | 待对照 |
| 1664 | `check-config.test.mjs:548` | constant | file — config.json |  |  | 待对照 |
| 1665 | `check-config.test.mjs:549` | function | prepareFlip — materialize |  |  | 待对照 |
| 1666 | `check-config.test.mjs:550` | file-write | file — write pretty config |  |  | 待对照 |
| 1667 | `check-config.test.mjs:551` | command | sing-box check — execFileSync check |  |  | 待对照 |
| 1668 | `check-config.test.mjs:553` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1669 | `check-config.test.mjs:560` | branch | for mode of ['hijack','off'] — two DNS hijack modes |  |  | 待对照 |
| 1670 | `check-config.test.mjs:561` | test | 生成的配置通过 check（dns.mode=…） — hijack uses dns-local, off has no hijack |  |  | 待对照 |
| 1671 | `check-config.test.mjs:563` | file-write | dir — mkdtemp openbox-check-<mode>- |  |  | 待对照 |
| 1672 | `check-config.test.mjs:565` | constant | sub — ss US-01 + trojan JP-01 |  |  | 待对照 |
| 1673 | `check-config.test.mjs:572` | field | profile — ipv6 false, tun autoRedirect true, dns mode param, adBlock |  |  | 待对照 |
| 1674 | `check-config.test.mjs:580` | export | buildConfig — with systemDns 211.139.29.150 + 2409:806c:2000::1 |  |  | 待对照 |
| 1675 | `check-config.test.mjs:582` | test | assert dns-direct uses configured IP — 223.5.5.5 ignores systemDns |  |  | 待对照 |
| 1676 | `check-config.test.mjs:583` | branch | if mode === 'hijack' — global protocol dns hijack assertions |  |  | 待对照 |
| 1677 | `check-config.test.mjs:584` | test | assert protocol dns hijack — route rule protocol dns action hijack-dns |  |  | 待对照 |
| 1678 | `check-config.test.mjs:585` | test | assert dns-local — server tag dns-local type local |  |  | 待对照 |
| 1679 | `check-config.test.mjs:586` | test | assert dns rule first server — dns-local |  |  | 待对照 |
| 1680 | `check-config.test.mjs:587` | test | assert auto_redirect true — inbounds[0] |  |  | 待对照 |
| 1681 | `check-config.test.mjs:588` | branch | else (off) — no hijack, no dns-local, no auto_redirect |  |  | 待对照 |
| 1682 | `check-config.test.mjs:589` | test | assert only inbound hijack — equals [{inbound:[dns-in],action:hijack-dns}] |  |  | 待对照 |
| 1683 | `check-config.test.mjs:590` | test | assert no dns-local — dns servers exclude dns-local |  |  | 待对照 |
| 1684 | `check-config.test.mjs:591` | test | assert auto_redirect undefined — inbounds[0] |  |  | 待对照 |
| 1685 | `check-config.test.mjs:593` | test | assert dns-in listen — 0.0.0.0 or :: |  |  | 待对照 |
| 1686 | `check-config.test.mjs:596` | field | config.inbounds[0].auto_redirect — deleted before sing-box check |  |  | 待对照 |
| 1687 | `check-config.test.mjs:597` | field | rulesetTags — buildRoute(profile.routing, dir) |  |  | 待对照 |
| 1688 | `check-config.test.mjs:598` | branch | for rulesetTags — compileSrs |  |  | 待对照 |
| 1689 | `check-config.test.mjs:599` | constant | cfgPath — config.json |  |  | 待对照 |
| 1690 | `check-config.test.mjs:600` | function | prepareFlip — materialize |  |  | 待对照 |
| 1691 | `check-config.test.mjs:601` | file-write | cfgPath — write config |  |  | 待对照 |
| 1692 | `check-config.test.mjs:602` | command | sing-box check — execFileSync check |  |  | 待对照 |
| 1693 | `check-config.test.mjs:604` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1694 | `check-config.test.mjs:609` | test | 代理 DNS 备用上游并发竞速通过 check — evaluate + respond race |  |  | 待对照 |
| 1695 | `check-config.test.mjs:611` | import | flip.mjs dynamic import — flipFlagContent, flipPlaceholderSource, isFlipBypassTag, isFlipTag |  |  | 待对照 |
| 1696 | `check-config.test.mjs:612` | file-write | dir — mkdtemp openbox-check-race- |  |  | 待对照 |
| 1697 | `check-config.test.mjs:613` | constant | flipDir — path.join(dir,'flip') |  |  | 待对照 |
| 1698 | `check-config.test.mjs:614` | file-write | flipDir — mkdirSync |  |  | 待对照 |
| 1699 | `check-config.test.mjs:616` | field | nodes — single ss HK-01 |  |  | 待对照 |
| 1700 | `check-config.test.mjs:618` | field | userGroups — 香港-自动 urltest dynamic |  |  | 待对照 |
| 1701 | `check-config.test.mjs:620` | field | profile.ipv6/rejectQuic — true / true |  |  | 待对照 |
| 1702 | `check-config.test.mjs:621` | field | profile.dns — mode hijack, direct 223.5.5.5, proxy 1.1.1.1 tcp |  |  | 待对照 |
| 1703 | `check-config.test.mjs:625` | field | profile.dns.proxyExtras — 8.8.8.8 tcp + 9.9.9.9 udp:53 backup upstreams |  |  | 待对照 |
| 1704 | `check-config.test.mjs:627` | field | profile.tun.autoRedirect — false |  |  | 待对照 |
| 1705 | `check-config.test.mjs:628` | field | clientRoutes — c1 sources 192.168.1.10 → 香港-自动 |  |  | 待对照 |
| 1706 | `check-config.test.mjs:629` | field | routing — fallbackDefault 香港-自动, custom domainSuffix example.com, policies Google/国内 |  |  | 待对照 |
| 1707 | `check-config.test.mjs:633` | field | profile.clashApiSecret — testsecret |  |  | 待对照 |
| 1708 | `check-config.test.mjs:635` | export | buildConfig — with flipDir and localSubnets |  |  | 待对照 |
| 1709 | `check-config.test.mjs:637` | constant | evaluates — dns rules with action evaluate (incl logical) |  |  | 待对照 |
| 1710 | `check-config.test.mjs:638` | constant | responds — dns rules action respond with race true |  |  | 待对照 |
| 1711 | `check-config.test.mjs:639` | test | assert evaluates >= 6 — race evaluate rules count |  |  | 待对照 |
| 1712 | `check-config.test.mjs:640` | test | assert responds >= 6 — race respond rules count |  |  | 待对照 |
| 1713 | `check-config.test.mjs:642` | constant | proxyServers — dns servers with tag prefix dns-proxy |  |  | 待对照 |
| 1714 | `check-config.test.mjs:643` | test | assert backup upstream servers — 8.8.8.8 and 9.9.9.9 each get own resolver |  |  | 待对照 |
| 1715 | `check-config.test.mjs:645` | test | assert fallback plain rule — rule_set rule with server dns-proxy remains |  |  | 待对照 |
| 1716 | `check-config.test.mjs:647` | file-write | ph.json — flipPlaceholderSource() |  |  | 待对照 |
| 1717 | `check-config.test.mjs:648` | command | sing-box rule-set compile — ph.json → ph.srs |  |  | 待对照 |
| 1718 | `check-config.test.mjs:649` | default | on — let on = true |  |  | 待对照 |
| 1719 | `check-config.test.mjs:650` | branch | for config.route.rule_set — materialize each rule set |  |  | 待对照 |
| 1720 | `check-config.test.mjs:651` | branch | if isFlipBypassTag — copy ph.srs |  |  | 待对照 |
| 1721 | `check-config.test.mjs:652` | branch | else if isFlipTag — write flipFlagContent(on), toggle |  |  | 待对照 |
| 1722 | `check-config.test.mjs:653` | branch | else if isNodeDirectTag — writeNodeDirect(entry) |  |  | 待对照 |
| 1723 | `check-config.test.mjs:654` | branch | else — compileSrs(dir, entry.tag) |  |  | 待对照 |
| 1724 | `check-config.test.mjs:656` | constant | cfgPath — config.json |  |  | 待对照 |
| 1725 | `check-config.test.mjs:657` | function | prepareFlip — rewrite flip paths |  |  | 待对照 |
| 1726 | `check-config.test.mjs:658` | file-write | cfgPath — write config |  |  | 待对照 |
| 1727 | `check-config.test.mjs:659` | command | sing-box check — execFileSync check |  |  | 待对照 |
| 1728 | `check-config.test.mjs:661` | file-write | dir — rmSync teardown |  |  | 待对照 |
| 1729 | `cidr.mjs:7` | constant | BITS — {4:32, 6:128} address bit width per family |  |  | 待对照 |
| 1730 | `cidr.mjs:9` | function | parseV4 — parse dotted quad into two 16-bit words, null if invalid |  |  | 待对照 |
| 1731 | `cidr.mjs:10` | constant | m — regex four 1-3 digit octets |  |  | 待对照 |
| 1732 | `cidr.mjs:11` | branch | if (!m) — return null on regex mismatch |  |  | 待对照 |
| 1733 | `cidr.mjs:12` | constant | o — four octets as numbers |  |  | 待对照 |
| 1734 | `cidr.mjs:13` | branch | if (o.some(x > 255)) — return null out of range |  |  | 待对照 |
| 1735 | `cidr.mjs:14` | default | return words — [(o0<<8)\|o1, (o2<<8)\|o3] |  |  | 待对照 |
| 1736 | `cidr.mjs:17` | function | parseV6 — parse IPv6 text into 8 words without BigInt |  |  | 待对照 |
| 1737 | `cidr.mjs:18` | branch | if (!chars \|\| !includes(':')) — return null invalid charset |  |  | 待对照 |
| 1738 | `cidr.mjs:20` | constant | text — let text = s (mutable for embedded IPv4) |  |  | 待对照 |
| 1739 | `cidr.mjs:21` | constant | v4 — regex trailing dotted quad |  |  | 待对照 |
| 1740 | `cidr.mjs:22` | branch | if (v4) — convert trailing IPv4 to two hex groups |  |  | 待对照 |
| 1741 | `cidr.mjs:23` | constant | w — parseV4(v4[1]) |  |  | 待对照 |
| 1742 | `cidr.mjs:24` | branch | if (w === null) — return null invalid embedded v4 |  |  | 待对照 |
| 1743 | `cidr.mjs:25` | field | text — rewritten with w[0]/w[1] as hex words |  |  | 待对照 |
| 1744 | `cidr.mjs:27` | constant | halves — text.split('::') |  |  | 待对照 |
| 1745 | `cidr.mjs:28` | branch | if (halves.length > 2) — return null multiple :: |  |  | 待对照 |
| 1746 | `cidr.mjs:29` | constant | head — groups before :: (or all groups) |  |  | 待对照 |
| 1747 | `cidr.mjs:30` | constant | tail — groups after :: when two halves |  |  | 待对照 |
| 1748 | `cidr.mjs:31` | branch | if halves.length===1 && head.length!==8 — return null wrong group count |  |  | 待对照 |
| 1749 | `cidr.mjs:32` | constant | missing — 8 - head.length - tail.length |  |  | 待对照 |
| 1750 | `cidr.mjs:33` | branch | if missing<0 \|\| (2 halves && missing<1) — return null invalid compression |  |  | 待对照 |
| 1751 | `cidr.mjs:34` | constant | groups — head + zeros + tail expanded to 8 |  |  | 待对照 |
| 1752 | `cidr.mjs:35` | branch | if groups.length!==8 — return null |  |  | 待对照 |
| 1753 | `cidr.mjs:37` | branch | for (const g of groups) — validate each 1-4 hex digits |  |  | 待对照 |
| 1754 | `cidr.mjs:38` | branch | if (!hex regex) — return null bad group |  |  | 待对照 |
| 1755 | `cidr.mjs:39` | field | words — push parseInt(g,16) |  |  | 待对照 |
| 1756 | `cidr.mjs:41` | default | return words — 8 element word array |  |  | 待对照 |
| 1757 | `cidr.mjs:44` | function | formatV4 — two words to dotted quad |  |  | 待对照 |
| 1758 | `cidr.mjs:45` | function | formatV6 — 8 words to compressed IPv6 text |  |  | 待对照 |
| 1759 | `cidr.mjs:46` | constant | groups — words mapped to hex strings |  |  | 待对照 |
| 1760 | `cidr.mjs:48` | default | best — {start:-1,len:0} longest zero run |  |  | 待对照 |
| 1761 | `cidr.mjs:49` | branch | for i < 8 — find longest zero run |  |  | 待对照 |
| 1762 | `cidr.mjs:50` | branch | if groups[i] !== '0' — continue |  |  | 待对照 |
| 1763 | `cidr.mjs:52` | branch | while zeros — advance j over zero groups |  |  | 待对照 |
| 1764 | `cidr.mjs:53` | branch | if (j-i > best.len) — record new best run |  |  | 待对照 |
| 1765 | `cidr.mjs:54` | field | i — i = j skip scanned run |  |  | 待对照 |
| 1766 | `cidr.mjs:56` | branch | if (best.len < 2) — no compression, join with colon |  |  | 待对照 |
| 1767 | `cidr.mjs:57` | constant | left — groups before best run |  |  | 待对照 |
| 1768 | `cidr.mjs:58` | constant | right — groups after best run |  |  | 待对照 |
| 1769 | `cidr.mjs:59` | default | return — left + '::' + right |  |  | 待对照 |
| 1770 | `cidr.mjs:63` | function | maskWords — clear bits after prefix (network start) |  |  | 待对照 |
| 1771 | `cidr.mjs:64` | constant | keep — prefix - i*16 bits kept in word i |  |  | 待对照 |
| 1772 | `cidr.mjs:65` | branch | if (keep >= 16) — return x unchanged |  |  | 待对照 |
| 1773 | `cidr.mjs:66` | branch | if (keep <= 0) — return 0 |  |  | 待对照 |
| 1774 | `cidr.mjs:67` | default | return masked — x & ((0xffff << (16-keep)) & 0xffff) |  |  | 待对照 |
| 1775 | `cidr.mjs:69` | function | fillWords — set bits after prefix to 1 (network end) |  |  | 待对照 |
| 1776 | `cidr.mjs:70` | constant | keep — prefix - i*16 |  |  | 待对照 |
| 1777 | `cidr.mjs:71` | branch | if (keep >= 16) — return x |  |  | 待对照 |
| 1778 | `cidr.mjs:72` | branch | if (keep <= 0) — return 0xffff |  |  | 待对照 |
| 1779 | `cidr.mjs:73` | default | return filled — x \| (0xffff >> keep) |  |  | 待对照 |
| 1780 | `cidr.mjs:75` | function | compare — lexicographic word array compare returns -1/0/1 |  |  | 待对照 |
| 1781 | `cidr.mjs:76` | branch | for i < a.length — return on first differing word |  |  | 待对照 |
| 1782 | `cidr.mjs:77` | default | return 0 — arrays equal |  |  | 待对照 |
| 1783 | `cidr.mjs:80` | function | setBit — set bit at index (0 based from MSB) |  |  | 待对照 |
| 1784 | `cidr.mjs:83` | export | parseCidr — cidr string to {family, net(masked words), prefix} or null |  |  | 待对照 |
| 1785 | `cidr.mjs:84` | constant | m — regex optional /prefix on trimmed input |  |  | 待对照 |
| 1786 | `cidr.mjs:85` | branch | if (!m) — return null |  |  | 待对照 |
| 1787 | `cidr.mjs:86` | constant | v4 — parseV4(m[1]) |  |  | 待对照 |
| 1788 | `cidr.mjs:87` | constant | v6 — parseV6 only when v4 null |  |  | 待对照 |
| 1789 | `cidr.mjs:88` | default | family — 4 if v4 else 6 if v6 else 0 (nested ternary) |  |  | 待对照 |
| 1790 | `cidr.mjs:89` | branch | if (!family) — return null |  |  | 待对照 |
| 1791 | `cidr.mjs:90` | constant | bits — BITS[family] |  |  | 待对照 |
| 1792 | `cidr.mjs:91` | default | prefix — m[2] undefined -> bits (host prefix), else Number |  |  | 待对照 |
| 1793 | `cidr.mjs:92` | branch | if prefix<0 or >bits — return null |  |  | 待对照 |
| 1794 | `cidr.mjs:93` | default | return — {family, net: maskWords(...), prefix} |  |  | 待对照 |
| 1795 | `cidr.mjs:96` | export | formatCidr — {family,net,prefix} to canonical string |  |  | 待对照 |
| 1796 | `cidr.mjs:98` | function | endOf — fillWords(c.net, c.prefix) network end address |  |  | 待对照 |
| 1797 | `cidr.mjs:99` | function | overlaps — same family and intervals intersect |  |  | 待对照 |
| 1798 | `cidr.mjs:100` | export | covers — outer contains inner (same family) |  |  | 待对照 |
| 1799 | `cidr.mjs:103` | export | cidrsOverlap — string cidr pair overlap test |  |  | 待对照 |
| 1800 | `cidr.mjs:104` | constant | x — parseCidr(a) |  |  | 待对照 |
| 1801 | `cidr.mjs:105` | constant | y — parseCidr(b) |  |  | 待对照 |
| 1802 | `cidr.mjs:106` | default | return — Boolean(x && y && overlaps(x,y)) |  |  | 待对照 |
| 1803 | `cidr.mjs:109` | export | cidrContains — does cidr contain address/cidr ip |  |  | 待对照 |
| 1804 | `cidr.mjs:110` | constant | c — parseCidr(cidr) |  |  | 待对照 |
| 1805 | `cidr.mjs:111` | constant | p — parseCidr(ip) |  |  | 待对照 |
| 1806 | `cidr.mjs:112` | default | return — Boolean(c && p && covers(c,p)) |  |  | 待对照 |
| 1807 | `cidr.mjs:116` | export | subtractCidrs — bases minus holes, result as CIDR list |  |  | 待对照 |
| 1808 | `cidr.mjs:117` | constant | hs — holes parsed, invalid dropped |  |  | 待对照 |
| 1809 | `cidr.mjs:118` | constant | out — accumulator [] |  |  | 待对照 |
| 1810 | `cidr.mjs:119` | function | walk — recursive split c until disjoint from all holes |  |  | 待对照 |
| 1811 | `cidr.mjs:120` | constant | hit — holes overlapping c |  |  | 待对照 |
| 1812 | `cidr.mjs:121` | branch | if (!hit.length) — push c and return |  |  | 待对照 |
| 1813 | `cidr.mjs:122` | branch | if hit covers c — fully covered, drop |  |  | 待对照 |
| 1814 | `cidr.mjs:123` | branch | if (c.prefix >= BITS[c.family]) — single address, return |  |  | 待对照 |
| 1815 | `cidr.mjs:125` | branch | walk lower half — same net, prefix+1 |  |  | 待对照 |
| 1816 | `cidr.mjs:126` | branch | walk upper half — setBit(net, prefix), prefix+1 |  |  | 待对照 |
| 1817 | `cidr.mjs:128` | branch | for (const b of bases) — walk each parsed base |  |  | 待对照 |
| 1818 | `cidr.mjs:129` | default | return — out.map(formatCidr) |  |  | 待对照 |
| 1819 | `cidr.test.mjs:3` | import | assert — node:assert/strict |  |  | 待对照 |
| 1820 | `cidr.test.mjs:4` | import | test — node:test |  |  | 待对照 |
| 1821 | `cidr.test.mjs:5` | import | * as reference — ../system/local-subnets.mjs BigInt reference implementation |  |  | 待对照 |
| 1822 | `cidr.test.mjs:6` | import | cidrContains, cidrsOverlap, parseCidr, subtractCidrs — from ./cidr.mjs |  |  | 待对照 |
| 1823 | `cidr.test.mjs:8` | function | rng(seed) — deterministic LCG random generator (fixed seed reproducible) |  |  | 待对照 |
| 1824 | `cidr.test.mjs:9` | field | seed — seed = (seed*1103515245 + 12345) & 0x7fffffff |  |  | 待对照 |
| 1825 | `cidr.test.mjs:10` | default | return — seed / 0x7fffffff |  |  | 待对照 |
| 1826 | `cidr.test.mjs:12` | function | int(rand,n) — Math.floor(rand()*n) |  |  | 待对照 |
| 1827 | `cidr.test.mjs:14` | function | randomV4(rand) — random IPv4, often special first octet |  |  | 待对照 |
| 1828 | `cidr.test.mjs:15` | field | ip — octets; 30% from [0,10,127,172,192,255] else random |  |  | 待对照 |
| 1829 | `cidr.test.mjs:16` | default | return — 85% with /0-32 prefix, else bare ip |  |  | 待对照 |
| 1830 | `cidr.test.mjs:18` | function | randomV6(rand) — random IPv6 incl compressed and ::ffff: forms |  |  | 待对照 |
| 1831 | `cidr.test.mjs:19` | constant | groups — 8 groups, 40% zero else random hex |  |  | 待对照 |
| 1832 | `cidr.test.mjs:20` | constant | text — groups.join(':') |  |  | 待对照 |
| 1833 | `cidr.test.mjs:21` | constant | r — rand() |  |  | 待对照 |
| 1834 | `cidr.test.mjs:22` | branch | if (r < 0.3) — compress a zero run (not necessarily longest) |  |  | 待对照 |
| 1835 | `cidr.test.mjs:24` | constant | start — int(rand,7) |  |  | 待对照 |
| 1836 | `cidr.test.mjs:25` | constant | len — 1 + int(rand, 8-start) |  |  | 待对照 |
| 1837 | `cidr.test.mjs:26` | field | text — groups before start + '::' + groups after run |  |  | 待对照 |
| 1838 | `cidr.test.mjs:27` | branch | else if (r < 0.4) — embedded IPv4 form ::ffff:a.b.c.d |  |  | 待对照 |
| 1839 | `cidr.test.mjs:28` | field | text — ::ffff:<four random octets> |  |  | 待对照 |
| 1840 | `cidr.test.mjs:30` | default | return — 85% with /0-128 prefix, else bare text |  |  | 待对照 |
| 1841 | `cidr.test.mjs:32` | constant | junk — 15 invalid/edge strings incl 300.1.1.1/8, 1::2::3, ':::', 1.2.3.4/x, fe80::1%en0, 0.0.0.0/0, ::/0 |  |  | 待对照 |
| 1842 | `cidr.test.mjs:33` | function | sample(rand) — 50% v4 / 45% v6 / 5% junk |  |  | 待对照 |
| 1843 | `cidr.test.mjs:35` | test | 解析和规范写法:认不认、取整后的写法都和 BigInt 写法一样 — compare parseCidr truthiness and subtractCidrs([s],[]) |  |  | 待对照 |
| 1844 | `cidr.test.mjs:36` | constant | rand — rng(7) |  |  | 待对照 |
| 1845 | `cidr.test.mjs:37` | branch | for junk + 5000 samples — full sweep |  |  | 待对照 |
| 1846 | `cidr.test.mjs:38` | test | assert parseCidr parity — Boolean(parseCidr(s)) equals reference.parseCidr(s) |  |  | 待对照 |
| 1847 | `cidr.test.mjs:39` | test | assert canonical form parity — subtractCidrs([s],[]) equals reference output |  |  | 待对照 |
| 1848 | `cidr.test.mjs:43` | test | 重叠、包含:和 BigInt 写法一样 — 5000 random pairs overlap/contains parity |  |  | 待对照 |
| 1849 | `cidr.test.mjs:44` | constant | rand — rng(8) |  |  | 待对照 |
| 1850 | `cidr.test.mjs:45` | branch | for i < 5000 — random pair loop |  |  | 待对照 |
| 1851 | `cidr.test.mjs:46` | constant | v6 — rand() < 0.5 |  |  | 待对照 |
| 1852 | `cidr.test.mjs:47` | constant | a — randomV6 or randomV4 |  |  | 待对照 |
| 1853 | `cidr.test.mjs:48` | constant | b — 10% v4, else same family |  |  | 待对照 |
| 1854 | `cidr.test.mjs:49` | test | assert cidrsOverlap parity — equals reference.cidrsOverlap |  |  | 待对照 |
| 1855 | `cidr.test.mjs:50` | test | assert cidrContains parity — equals reference.cidrContains |  |  | 待对照 |
| 1856 | `cidr.test.mjs:54` | test | 减法(tun 排除段那样挖洞):结果和 BigInt 写法逐条一样 — subtractCidrs parity |  |  | 待对照 |
| 1857 | `cidr.test.mjs:55` | constant | rand — rng(9) |  |  | 待对照 |
| 1858 | `cidr.test.mjs:57` | test | assert concrete subtract — private ranges 10/8,172.16/12,192.168/16,fc00::/7 minus 192.168.3/24,10.0.0/24,fd00:3::/64 |  |  | 待对照 |
| 1859 | `cidr.test.mjs:61` | branch | for i < 400 — randomized subtract loop |  |  | 待对照 |
| 1860 | `cidr.test.mjs:62` | constant | v6 — rand() < 0.4 |  |  | 待对照 |
| 1861 | `cidr.test.mjs:63` | function | pick — v6 or v4 sample |  |  | 待对照 |
| 1862 | `cidr.test.mjs:65` | constant | bases — 1-3 bases with short prefixes (v6 8+, v4 4+) |  |  | 待对照 |
| 1863 | `cidr.test.mjs:66` | constant | holes — 0-4 holes with longer prefixes (v6 40+, v4 16+) |  |  | 待对照 |
| 1864 | `cidr.test.mjs:67` | test | assert subtract parity — subtractCidrs(bases,holes) equals reference |  |  | 待对照 |
| 1865 | `clash.mjs:1` | import | YAML — import YAML from 'yaml' |  |  | 待对照 |
| 1866 | `clash.mjs:2` | import | clashSsPlugin, normalizeHopInterval, normalizeHopPorts, normalizeRealityShortId, normalizeUtlsFingerprint, normalizeVlessFlow — from ./node-fields.mjs |  |  | 待对照 |
| 1867 | `clash.mjs:3` | import | createNode — from ./node-model.mjs |  |  | 待对照 |
| 1868 | `clash.mjs:6` | function | hopFields — hysteria2 port hopping fields, only when ranges valid |  |  | 待对照 |
| 1869 | `clash.mjs:7` | constant | server_ports — normalizeHopPorts(ports) |  |  | 待对照 |
| 1870 | `clash.mjs:8` | branch | if (!server_ports.length) — return {} no hop fields |  |  | 待对照 |
| 1871 | `clash.mjs:9` | constant | hop_interval — normalizeHopInterval(interval) |  |  | 待对照 |
| 1872 | `clash.mjs:10` | default | return — {server_ports, hop_interval only when truthy} |  |  | 待对照 |
| 1873 | `clash.mjs:13` | function | toArray — scalar → [v], null → [], array passthrough |  |  | 待对照 |
| 1874 | `clash.mjs:15` | constant | SUPPORTED_TRANSPORTS — Set ws/http/grpc/httpupgrade/quic |  |  | 待对照 |
| 1875 | `clash.mjs:17` | function | buildClashTransport — clash proxy network opts → sing-box transport object |  |  | 待对照 |
| 1876 | `clash.mjs:18` | field | net — let net = p.network |  |  | 待对照 |
| 1877 | `clash.mjs:19` | branch | if (!net \|\| net === 'tcp') — return undefined (no transport) |  |  | 待对照 |
| 1878 | `clash.mjs:20` | branch | if (net === 'h2') — net = 'http' |  |  | 待对照 |
| 1879 | `clash.mjs:22` | branch | if (!SUPPORTED_TRANSPORTS.has(net)) — throw unsupported transport (kcp/xhttp/splithttp) → skipped |  |  | 待对照 |
| 1880 | `clash.mjs:23` | constant | transport — {type: net} |  |  | 待对照 |
| 1881 | `clash.mjs:24` | branch | if (net === 'ws') — map ws-opts path and Host header |  |  | 待对照 |
| 1882 | `clash.mjs:25` | constant | opts — p['ws-opts'] \|\| {} |  |  | 待对照 |
| 1883 | `clash.mjs:26` | branch | if (opts.path) — transport.path = opts.path |  |  | 待对照 |
| 1884 | `clash.mjs:27` | branch | if (opts.headers && opts.headers.Host) — transport.headers = {Host} |  |  | 待对照 |
| 1885 | `clash.mjs:28` | branch | else if (net === 'grpc') — map grpc-opts grpc-service-name |  |  | 待对照 |
| 1886 | `clash.mjs:29` | constant | opts — p['grpc-opts'] \|\| {} |  |  | 待对照 |
| 1887 | `clash.mjs:30` | branch | if (opts['grpc-service-name']) — transport.service_name |  |  | 待对照 |
| 1888 | `clash.mjs:31` | branch | else if (net === 'http') — map h2-opts/http-opts path and host |  |  | 待对照 |
| 1889 | `clash.mjs:32` | constant | opts — h2-opts \|\| http-opts \|\| {} |  |  | 待对照 |
| 1890 | `clash.mjs:33` | field | transport.path — first element when array |  |  | 待对照 |
| 1891 | `clash.mjs:34` | constant | host — opts.host |  |  | 待对照 |
| 1892 | `clash.mjs:35` | branch | if (host) — transport.headers Host first element |  |  | 待对照 |
| 1893 | `clash.mjs:37` | default | return transport — built transport object |  |  | 待对照 |
| 1894 | `clash.mjs:42` | function | hostHeader — Host header of transport or empty string |  |  | 待对照 |
| 1895 | `clash.mjs:43` | function | buildClashTls — clash proxy tls fields → sing-box tls object |  |  | 待对照 |
| 1896 | `clash.mjs:44` | branch | if no tls/sni/servername/reality-opts — return undefined |  |  | 待对照 |
| 1897 | `clash.mjs:45` | default | tls.enabled — p.tls === true \|\| !!p['reality-opts'] |  |  | 待对照 |
| 1898 | `clash.mjs:46` | default | sni — p.servername \|\| p.sni \|\| hostHeader(transport) fallback (CF IP nodes) |  |  | 待对照 |
| 1899 | `clash.mjs:47` | branch | if (sni) — tls.server_name |  |  | 待对照 |
| 1900 | `clash.mjs:48` | branch | if (p.alpn) — tls.alpn = toArray(p.alpn) |  |  | 待对照 |
| 1901 | `clash.mjs:49` | branch | if (p['skip-cert-verify'] === true) — tls.insecure = true |  |  | 待对照 |
| 1902 | `clash.mjs:50` | branch | if (p['client-fingerprint']) — tls.utls enabled + normalizeUtlsFingerprint |  |  | 待对照 |
| 1903 | `clash.mjs:51` | branch | if (p['reality-opts']) — reality block |  |  | 待对照 |
| 1904 | `clash.mjs:52` | constant | ro — p['reality-opts'] |  |  | 待对照 |
| 1905 | `clash.mjs:53` | field | tls.reality — {enabled:true} |  |  | 待对照 |
| 1906 | `clash.mjs:54` | branch | if (ro['public-key']) — tls.reality.public_key |  |  | 待对照 |
| 1907 | `clash.mjs:55` | constant | sid — normalizeRealityShortId(ro['short-id']) |  |  | 待对照 |
| 1908 | `clash.mjs:56` | branch | if (sid !== undefined) — tls.reality.short_id |  |  | 待对照 |
| 1909 | `clash.mjs:57` | default | tls.utls fallback — reality without fingerprint → chrome |  |  | 待对照 |
| 1910 | `clash.mjs:59` | branch | if (!tls.enabled) — return undefined |  |  | 待对照 |
| 1911 | `clash.mjs:60` | default | return tls — built tls object |  |  | 待对照 |
| 1912 | `clash.mjs:63` | constant | MAPPERS — per clash proxy type mapper table |  |  | 待对照 |
| 1913 | `clash.mjs:64` | function | MAPPERS.ss — shadowsocks → type shadowsocks, fields method/password |  |  | 待对照 |
| 1914 | `clash.mjs:65` | field | fields — method = p.cipher, password |  |  | 待对照 |
| 1915 | `clash.mjs:67` | branch | if (p.plugin) — Object.assign fields from clashSsPlugin(plugin, plugin-opts) |  |  | 待对照 |
| 1916 | `clash.mjs:68` | default | return — {type:'shadowsocks', fields} |  |  | 待对照 |
| 1917 | `clash.mjs:70` | function | MAPPERS.vmess — build transport + tls, uuid/alter_id/security |  |  | 待对照 |
| 1918 | `clash.mjs:71` | constant | transport — buildClashTransport(p) |  |  | 待对照 |
| 1919 | `clash.mjs:72` | constant | tls — buildClashTls(p, transport) |  |  | 待对照 |
| 1920 | `clash.mjs:76` | default | fields.security / alter_id — security default 'auto', alter_id parseInt 0 |  |  | 待对照 |
| 1921 | `clash.mjs:77` | branch | conditional spread transport — include only when transport defined |  |  | 待对照 |
| 1922 | `clash.mjs:78` | branch | conditional spread tls — include only when tls defined |  |  | 待对照 |
| 1923 | `clash.mjs:82` | function | MAPPERS.vless — uuid + normalizeVlessFlow + transport + tls |  |  | 待对照 |
| 1924 | `clash.mjs:88` | branch | conditional flow — flow only when normalizeVlessFlow truthy |  |  | 待对照 |
| 1925 | `clash.mjs:94` | function | MAPPERS.trojan — password + transport + tls fallback enabled |  |  | 待对照 |
| 1926 | `clash.mjs:96` | default | sni — p.sni \|\| hostHeader(transport) |  |  | 待对照 |
| 1927 | `clash.mjs:102` | default | fields.tls — buildClashTls or {enabled:true, server_name} fallback |  |  | 待对照 |
| 1928 | `clash.mjs:106` | function | MAPPERS.hysteria2 — password + forced tls + obfs + hopFields |  |  | 待对照 |
| 1929 | `clash.mjs:113` | default | fields.tls — buildClashTls({...p, tls:true}) \|\| {enabled:true} |  |  | 待对照 |
| 1930 | `clash.mjs:114` | branch | if (p.obfs) — obfs {type, password when obfs-password} |  |  | 待对照 |
| 1931 | `clash.mjs:116` | field | hop fields — hopFields(p.ports, p['hop-interval']) |  |  | 待对照 |
| 1932 | `clash.mjs:119` | function | MAPPERS.tuic — uuid/password + congestion_control + forced tls |  |  | 待对照 |
| 1933 | `clash.mjs:123` | branch | if congestion-controller — congestion_control field |  |  | 待对照 |
| 1934 | `clash.mjs:124` | default | fields.tls — buildClashTls({...p,tls:true}) \|\| {enabled:true} |  |  | 待对照 |
| 1935 | `clash.mjs:130` | function | MAPPERS.anytls — password + forced tls fallback |  |  | 待对照 |
| 1936 | `clash.mjs:134` | default | fields.tls — buildClashTls({...p,tls:true}) \|\| {enabled:true} keeps skip-cert-verify/fingerprint |  |  | 待对照 |
| 1937 | `clash.mjs:140` | function | MAPPERS.http — http proxy username/password plus tls when tls:true |  |  | 待对照 |
| 1938 | `clash.mjs:143` | branch | if (p.username) — username as String |  |  | 待对照 |
| 1939 | `clash.mjs:144` | branch | if (p.password) — password as String |  |  | 待对照 |
| 1940 | `clash.mjs:145` | branch | if (p.tls === true) — tls {enabled:true, server_name: sni\|\|server} |  |  | 待对照 |
| 1941 | `clash.mjs:148` | function | MAPPERS.socks5 — socks5 → type socks |  |  | 待对照 |
| 1942 | `clash.mjs:149` | branch | if (p.tls === true) — throw 'socks5 over tls unsupported' → skipped |  |  | 待对照 |
| 1943 | `clash.mjs:153` | branch | if (p.username) — username as String |  |  | 待对照 |
| 1944 | `clash.mjs:154` | branch | if (p.password) — password as String |  |  | 待对照 |
| 1945 | `clash.mjs:158` | function | MAPPERS.wireguard — wireguard fields private/public key, local_address |  |  | 待对照 |
| 1946 | `clash.mjs:162` | default | local_address — [p.ip, p.ipv6].filter(Boolean) |  |  | 待对照 |
| 1947 | `clash.mjs:163` | branch | if (p['preshared-key']) — pre_shared_key field |  |  | 待对照 |
| 1948 | `clash.mjs:170` | constant | STRING_FIELDS — list of fields kernel requires as string (username/password/uuid/cipher/sni/flow/...) |  |  | 待对照 |
| 1949 | `clash.mjs:171` | function | normalizeProxy — copy proxy and coerce STRING_FIELDS numbers/booleans to string |  |  | 待对照 |
| 1950 | `clash.mjs:172` | constant | out — {...p} |  |  | 待对照 |
| 1951 | `clash.mjs:173` | branch | for STRING_FIELDS — iterate field names |  |  | 待对照 |
| 1952 | `clash.mjs:174` | branch | if number \|\| boolean — String(out[k]) |  |  | 待对照 |
| 1953 | `clash.mjs:176` | default | return out — normalized proxy |  |  | 待对照 |
| 1954 | `clash.mjs:179` | export | parseClashProxies — yamlText → { nodes, skipped } |  |  | 待对照 |
| 1955 | `clash.mjs:180` | constant | nodes — [] |  |  | 待对照 |
| 1956 | `clash.mjs:181` | constant | skipped — [] |  |  | 待对照 |
| 1957 | `clash.mjs:182` | field | doc — let doc (YAML.parse result) |  |  | 待对照 |
| 1958 | `clash.mjs:183` | branch | try YAML.parse — parse errors swallow |  |  | 待对照 |
| 1959 | `clash.mjs:184` | field | doc — YAML.parse(yamlText) |  |  | 待对照 |
| 1960 | `clash.mjs:186` | branch | catch — return empty {nodes, skipped} |  |  | 待对照 |
| 1961 | `clash.mjs:188` | default | proxies — Array.isArray(doc.proxies) ? doc.proxies : [] |  |  | 待对照 |
| 1962 | `clash.mjs:189` | branch | for (const p of proxies) — per proxy entry |  |  | 待对照 |
| 1963 | `clash.mjs:190` | branch | if (!p \|\| typeof p !== object) — continue skip malformed |  |  | 待对照 |
| 1964 | `clash.mjs:191` | field | mapper — MAPPERS[p.type] |  |  | 待对照 |
| 1965 | `clash.mjs:192` | branch | if (!mapper) — skipped reason unsupported-type and continue |  |  | 待对照 |
| 1966 | `clash.mjs:196` | branch | try mapper — map normalized proxy |  |  | 待对照 |
| 1967 | `clash.mjs:197` | field | type/fields — mapper(normalizeProxy(p)) |  |  | 待对照 |
| 1968 | `clash.mjs:199` | default | port — p.port ?? first server_ports entry port when only ports given |  |  | 待对照 |
| 1969 | `clash.mjs:200` | field | nodes.push — createNode({tag:p.name,type,server,server_port:port,fields,source:'clash'}) |  |  | 待对照 |
| 1970 | `clash.mjs:201` | branch | catch (err) — record skipped entry with reason code |  |  | 待对照 |
| 1971 | `clash.mjs:204` | default | code — unsupported-plugin if err.code matches, else unsupported-transport on message prefix, else invalid |  |  | 待对照 |
| 1972 | `clash.mjs:209` | field | skipped.push — {name,type,reason,detail: err.detail\|\|err.message} |  |  | 待对照 |
| 1973 | `clash.mjs:212` | default | return — {nodes, skipped} |  |  | 待对照 |
| 1974 | `clash.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 1975 | `clash.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 1976 | `clash.test.mjs:3` | import | parseClashProxies — from ./clash.mjs |  |  | 待对照 |
| 1977 | `clash.test.mjs:5` | constant | yamlDoc — fixture with US-SS ss, JP-VMess vmess ws, HK-Trojan, WG wireguard, SG-VLESS ws+flow, DE-Hy2 obfs, FR-Tuic alpn, Legacy snell |  |  | 待对照 |
| 1978 | `clash.test.mjs:77` | test | parseClashProxies 映射七协议子集,跳过未知 — main mapping coverage |  |  | 待对照 |
| 1979 | `clash.test.mjs:78` | field | nodes, skipped — parseClashProxies(yamlDoc) |  |  | 待对照 |
| 1980 | `clash.test.mjs:79` | field | byName — Object.fromEntries by originalTag |  |  | 待对照 |
| 1981 | `clash.test.mjs:81` | test | assert US-SS type — shadowsocks |  |  | 待对照 |
| 1982 | `clash.test.mjs:82` | test | assert US-SS method — aes-256-gcm |  |  | 待对照 |
| 1983 | `clash.test.mjs:83` | test | assert US-SS password — sspw |  |  | 待对照 |
| 1984 | `clash.test.mjs:85` | test | assert JP-VMess type — vmess |  |  | 待对照 |
| 1985 | `clash.test.mjs:86` | test | assert vmess uuid — 1111... uuid |  |  | 待对照 |
| 1986 | `clash.test.mjs:87` | test | assert vmess alter_id — 0 |  |  | 待对照 |
| 1987 | `clash.test.mjs:88` | test | assert vmess transport type — ws |  |  | 待对照 |
| 1988 | `clash.test.mjs:89` | test | assert vmess ws path — /vm |  |  | 待对照 |
| 1989 | `clash.test.mjs:90` | test | assert vmess ws Host — cdn.jp.com |  |  | 待对照 |
| 1990 | `clash.test.mjs:91` | test | assert vmess tls enabled — true |  |  | 待对照 |
| 1991 | `clash.test.mjs:92` | test | assert vmess server_name — jp.example.com |  |  | 待对照 |
| 1992 | `clash.test.mjs:94` | test | assert trojan type — trojan |  |  | 待对照 |
| 1993 | `clash.test.mjs:95` | test | assert trojan password — tjpw |  |  | 待对照 |
| 1994 | `clash.test.mjs:97` | test | assert wireguard type — wireguard |  |  | 待对照 |
| 1995 | `clash.test.mjs:98` | test | assert wg private_key — privkey== |  |  | 待对照 |
| 1996 | `clash.test.mjs:99` | test | assert wg peer_public_key — pubkey== |  |  | 待对照 |
| 1997 | `clash.test.mjs:100` | test | assert wg local_address — ['10.0.0.2'] |  |  | 待对照 |
| 1998 | `clash.test.mjs:102` | test | assert vless type — vless |  |  | 待对照 |
| 1999 | `clash.test.mjs:103` | test | assert vless uuid — 2222... uuid |  |  | 待对照 |
| 2000 | `clash.test.mjs:104` | test | assert vless flow — xtls-rprx-vision |  |  | 待对照 |
| 2001 | `clash.test.mjs:105` | test | assert vless transport type — ws |  |  | 待对照 |
| 2002 | `clash.test.mjs:106` | test | assert vless ws path — /vl |  |  | 待对照 |
| 2003 | `clash.test.mjs:107` | test | assert vless ws Host — cdn.sg.com |  |  | 待对照 |
| 2004 | `clash.test.mjs:108` | test | assert vless tls enabled — true |  |  | 待对照 |
| 2005 | `clash.test.mjs:109` | test | assert vless server_name — sg.example.com |  |  | 待对照 |
| 2006 | `clash.test.mjs:111` | test | assert hysteria2 type — hysteria2 |  |  | 待对照 |
| 2007 | `clash.test.mjs:112` | test | assert hy2 password — hy2pw |  |  | 待对照 |
| 2008 | `clash.test.mjs:113` | test | assert hy2 server_name — de.example.com |  |  | 待对照 |
| 2009 | `clash.test.mjs:114` | test | assert hy2 obfs type — salamander |  |  | 待对照 |
| 2010 | `clash.test.mjs:115` | test | assert hy2 obfs password — obfspw |  |  | 待对照 |
| 2011 | `clash.test.mjs:117` | test | assert tuic type — tuic |  |  | 待对照 |
| 2012 | `clash.test.mjs:118` | test | assert tuic uuid — 3333... uuid |  |  | 待对照 |
| 2013 | `clash.test.mjs:119` | test | assert tuic password — tuicpw |  |  | 待对照 |
| 2014 | `clash.test.mjs:120` | test | assert tuic congestion_control — bbr |  |  | 待对照 |
| 2015 | `clash.test.mjs:121` | test | assert tuic server_name — fr.example.com |  |  | 待对照 |
| 2016 | `clash.test.mjs:122` | test | assert tuic alpn — ['h3'] |  |  | 待对照 |
| 2017 | `clash.test.mjs:124` | test | assert unsupported skipped — [{name:Legacy,type:snell,reason:unsupported-type}] |  |  | 待对照 |
| 2018 | `clash.test.mjs:129` | test | clash hysteria2 / tuic 采集 skip-cert-verify 与 client-fingerprint — tls.insecure and utls preserved |  |  | 待对照 |
| 2019 | `clash.test.mjs:130` | constant | yaml — 3 inline proxies: H hy2 skip-cert, T tuic alpn+fingerprint, P hy2 plain |  |  | 待对照 |
| 2020 | `clash.test.mjs:136` | field | nodes — parseClashProxies(yaml) |  |  | 待对照 |
| 2021 | `clash.test.mjs:137` | field | byName — keyed by n.tag |  |  | 待对照 |
| 2022 | `clash.test.mjs:138` | test | assert H insecure — tls.insecure true |  |  | 待对照 |
| 2023 | `clash.test.mjs:139` | test | assert H server_name — kami.im |  |  | 待对照 |
| 2024 | `clash.test.mjs:140` | test | assert H obfs password — o |  |  | 待对照 |
| 2025 | `clash.test.mjs:141` | test | assert T insecure — tls.insecure true |  |  | 待对照 |
| 2026 | `clash.test.mjs:142` | test | assert T alpn — ['h3','h2'] |  |  | 待对照 |
| 2027 | `clash.test.mjs:143` | test | assert T utls — {enabled:true,fingerprint:chrome} |  |  | 待对照 |
| 2028 | `clash.test.mjs:144` | test | assert T congestion_control — bbr |  |  | 待对照 |
| 2029 | `clash.test.mjs:146` | test | assert P insecure undefined — no skip-cert-verify stays strict |  |  | 待对照 |
| 2030 | `clash.test.mjs:147` | test | assert P tls enabled — true |  |  | 待对照 |
| 2031 | `clash.test.mjs:150` | test | Clash unsafe client-fingerprint 归一为 chrome — fingerprint field |  |  | 待对照 |
| 2032 | `clash.test.mjs:151` | field | nodes — parse trojan with client-fingerprint unsafe |  |  | 待对照 |
| 2033 | `clash.test.mjs:152` | test | assert fingerprint chrome — unsafe normalized |  |  | 待对照 |
| 2034 | `clash.test.mjs:155` | test | 非 Clash 文本返回空 — yaml without proxies |  |  | 待对照 |
| 2035 | `clash.test.mjs:156` | test | assert nodes empty — parseClashProxies('just: a string').nodes deepEqual [] |  |  | 待对照 |
| 2036 | `clash.test.mjs:159` | test | clash vless reality + h2 归一 + ss obfs 插件按 SIP003 — reality opts, h2 transport, plugin mapping |  |  | 待对照 |
| 2037 | `clash.test.mjs:160` | constant | doc — fixture R-VLESS reality+h2, SS-Plugin obfs, SS-ShadowTLS, R-NullSid |  |  | 待对照 |
| 2038 | `clash.test.mjs:200` | field | nodes, skipped — parseClashProxies(doc) |  |  | 待对照 |
| 2039 | `clash.test.mjs:201` | field | r — nodes.find originalTag R-VLESS |  |  | 待对照 |
| 2040 | `clash.test.mjs:202` | test | assert reality public_key — Wlpa... |  |  | 待对照 |
| 2041 | `clash.test.mjs:203` | test | assert reality short_id — 01ab |  |  | 待对照 |
| 2042 | `clash.test.mjs:204` | test | assert utls fingerprint — chrome |  |  | 待对照 |
| 2043 | `clash.test.mjs:205` | test | assert h2 transport type — http (h2 normalized) |  |  | 待对照 |
| 2044 | `clash.test.mjs:206` | test | assert h2 path — /h2 |  |  | 待对照 |
| 2045 | `clash.test.mjs:207` | test | assert h2 Host — cdn.com |  |  | 待对照 |
| 2046 | `clash.test.mjs:208` | field | ssp — nodes.find SS-Plugin |  |  | 待对照 |
| 2047 | `clash.test.mjs:209` | test | assert obfs plugin — obfs-local |  |  | 待对照 |
| 2048 | `clash.test.mjs:210` | test | assert plugin_opts — obfs=http;obfs-host=www.bing.com |  |  | 待对照 |
| 2049 | `clash.test.mjs:212` | test | assert shadow-tls skipped — reason unsupported-plugin detail shadow-tls |  |  | 待对照 |
| 2050 | `clash.test.mjs:214` | field | r2 — nodes.find R-NullSid |  |  | 待对照 |
| 2051 | `clash.test.mjs:215` | test | assert null short_id — undefined not string null |  |  | 待对照 |
| 2052 | `clash.test.mjs:216` | test | assert flow normalized — xtls-rprx-vision-udp443 → xtls-rprx-vision |  |  | 待对照 |
| 2053 | `clash.test.mjs:219` | test | 数字密码转字符串;kcp/xhttp 记为 skipped — STRING_FIELDS coercion and unsupported transport |  |  | 待对照 |
| 2054 | `clash.test.mjs:220` | constant | yaml — NUM trojan password 12345678, SSNUM ss password 000123, KCP vmess, XH vless |  |  | 待对照 |
| 2055 | `clash.test.mjs:227` | field | nodes, skipped — parseClashProxies(yaml) |  |  | 待对照 |
| 2056 | `clash.test.mjs:228` | field | byName — keyed by tag |  |  | 待对照 |
| 2057 | `clash.test.mjs:229` | test | assert NUM password — '12345678' |  |  | 待对照 |
| 2058 | `clash.test.mjs:230` | test | assert NUM password typeof — string |  |  | 待对照 |
| 2059 | `clash.test.mjs:231` | test | assert SSNUM password — '123' (leading zeros dropped by YAML number) |  |  | 待对照 |
| 2060 | `clash.test.mjs:232` | test | assert skipped names — ['KCP','XH'] sorted |  |  | 待对照 |
| 2061 | `clash.test.mjs:233` | test | assert skipped reason — every reason unsupported-transport with detail |  |  | 待对照 |
| 2062 | `clash.test.mjs:236` | test | Clash socks5 收进来;带 tls 的 skipped — socks outbound has no TLS |  |  | 待对照 |
| 2063 | `clash.test.mjs:237` | constant | yaml — SK with user/pass number, SKANON anonymous, SKTLS tls true |  |  | 待对照 |
| 2064 | `clash.test.mjs:243` | field | nodes, skipped — parseClashProxies(yaml) |  |  | 待对照 |
| 2065 | `clash.test.mjs:244` | field | byName — keyed by tag |  |  | 待对照 |
| 2066 | `clash.test.mjs:245` | test | assert SK type — socks |  |  | 待对照 |
| 2067 | `clash.test.mjs:246` | test | assert SK username — alice |  |  | 待对照 |
| 2068 | `clash.test.mjs:247` | test | assert SK password — '123456' string |  |  | 待对照 |
| 2069 | `clash.test.mjs:248` | test | assert SK password typeof — string |  |  | 待对照 |
| 2070 | `clash.test.mjs:249` | test | assert anonymous username — undefined |  |  | 待对照 |
| 2071 | `clash.test.mjs:250` | test | assert SKTLS skipped — names ['SKTLS'] |  |  | 待对照 |
| 2072 | `clash.test.mjs:253` | test | ws/h2 没写 servername 时 SNI 按 Host 头兜底 — CF optimized IP nodes |  |  | 待对照 |
| 2073 | `clash.test.mjs:254` | constant | yaml — cf-vless, cf-vless-sni, cf-vmess-h2, cf-trojan, plain-vless |  |  | 待对照 |
| 2074 | `clash.test.mjs:261` | field | nodes — parseClashProxies(yaml) |  |  | 待对照 |
| 2075 | `clash.test.mjs:262` | field | by — keyed by originalTag |  |  | 待对照 |
| 2076 | `clash.test.mjs:263` | test | assert cf-vless server_name — cdn.example.com from Host |  |  | 待对照 |
| 2077 | `clash.test.mjs:264` | test | assert cf-vless-sni server_name — explicit sni.example.com wins |  |  | 待对照 |
| 2078 | `clash.test.mjs:265` | test | assert cf-vmess-h2 server_name — h2.example.com |  |  | 待对照 |
| 2079 | `clash.test.mjs:266` | test | assert cf-trojan server_name — tj.example.com from Host |  |  | 待对照 |
| 2080 | `clash.test.mjs:267` | test | assert plain-vless server_name — undefined when no Host |  |  | 待对照 |
| 2081 | `client-build.mjs:4` | import | CHAIN_SOURCE_LABEL, CHAIN_SUBSCRIPTION_ID, chainNodes — from ./chain-proxy.mjs |  |  | 待对照 |
| 2082 | `client-build.mjs:5` | import | CLIENT_CACHE_FILE, CLIENT_FAKEIP_V4, CLIENT_RULESET_DIR, toClientTemplate — from ./client-config.mjs |  |  | 待对照 |
| 2083 | `client-build.mjs:6` | import | buildConfigDetailed — from ./config.mjs |  |  | 待对照 |
| 2084 | `client-build.mjs:7` | import | nodeDirectSources — from ./direct-hosts.mjs |  |  | 待对照 |
| 2085 | `client-build.mjs:8` | import | FAKEIP_V6, applyProxyUpstreamRoutes, dnsFakeIpEnabled — from ./dns.mjs |  |  | 待对照 |
| 2086 | `client-build.mjs:9` | import | flipFlagMap, flipFlagStates — from ./flip.mjs |  |  | 待对照 |
| 2087 | `client-build.mjs:10` | import | activeNodesOf — from ./node-pool.mjs |  |  | 待对照 |
| 2088 | `client-build.mjs:11` | import | entryModePlan, nativeBypassPlan, normalizeRouting, policyClasses, policyOutboundOptions — from ./routing-model.mjs |  |  | 待对照 |
| 2089 | `client-build.mjs:12` | import | rulesetKind — from ./ruleset-tags.mjs |  |  | 待对照 |
| 2090 | `client-build.mjs:13` | import | normalizeAutoUpdate — from ./subscription-schedule.mjs |  |  | 待对照 |
| 2091 | `client-build.mjs:14` | import | builtinTags, emitUserGroups — from ./user-groups.mjs |  |  | 待对照 |
| 2092 | `client-build.mjs:18` | export | ENGINE_VERSION — constant 2 (bundle.source shape / algorithm version used by App) |  |  | 待对照 |
| 2093 | `client-build.mjs:23` | export | buildConfigFromParts — (profile, nodes, groups, subscriptions, clashSecret, geoDir, rulesetDir, cacheFilePath, selections, tlsCert, systemDns, localSubnets, directHostCidrs, ruleLists, nativeBypass, dnsFilter, inlineDirectHosts) → {config, failover, dnsRuleOwners, directHosts} |  |  | 待对照 |
| 2094 | `client-build.mjs:24` | field | params — profile, nodes, groups, subscriptions, clashSecret, geoDir, rulesetDir, cacheFilePath, selections, tlsCert |  |  | 待对照 |
| 2095 | `client-build.mjs:25` | default | param defaults — subscriptions=[], systemDns=[], localSubnets=[], directHostCidrs=[], ruleLists={}, dnsFilter=null, inlineDirectHosts=false |  |  | 待对照 |
| 2096 | `client-build.mjs:27` | field | destructure buildConfigDetailed — { config, dnsRuleOwners, directHosts, failover } |  |  | 待对照 |
| 2097 | `client-build.mjs:32` | branch | tlsCert ? — conditional spread of tlsCert |  |  | 待对照 |
| 2098 | `client-build.mjs:36` | field | profile — {...profile, clashApiSecret: clashSecret} |  |  | 待对照 |
| 2099 | `client-build.mjs:49` | branch | for (config.route?.rule_set \|\| []) — rewrite local rule set paths under geoDir |  |  | 待对照 |
| 2100 | `client-build.mjs:50` | field | entry.path — `${geoDir}/${entry.tag}.srs` only when rulesetKind(entry.tag) |  |  | 待对照 |
| 2101 | `client-build.mjs:52` | default | return — { config, failover, dnsRuleOwners, directHosts } |  |  | 待对照 |
| 2102 | `client-build.mjs:57` | export | viewGroups — ({groups,outboundTags,failover}) → group view list with lanes |  |  | 待对照 |
| 2103 | `client-build.mjs:58` | field | lanesOf — Map failover tag → lanes |  |  | 待对照 |
| 2104 | `client-build.mjs:59` | function | laneView — pick id,name,icon,mode,ref,members,valid |  |  | 待对照 |
| 2105 | `client-build.mjs:61` | branch | filter groups — skip builtin kind, disabled, or tag not in outboundTags |  |  | 待对照 |
| 2106 | `client-build.mjs:62` | branch | map groups — to {tag,name,icon,type,...} |  |  | 待对照 |
| 2107 | `client-build.mjs:64` | branch | if g.type === 'failover' — include lanes from lanesOf |  |  | 待对照 |
| 2108 | `client-build.mjs:70` | export | viewSubscriptions — ({subscriptions,nodes,profile,outboundTags}) → subscription view list |  |  | 待对照 |
| 2109 | `client-build.mjs:71` | function | count — finite positive number else 0 |  |  | 待对照 |
| 2110 | `client-build.mjs:72` | constant | all — nodes + chainNodes(profile) |  |  | 待对照 |
| 2111 | `client-build.mjs:73` | function | tagsOf — tags of nodes of subscription present in outboundTags |  |  | 待对照 |
| 2112 | `client-build.mjs:74` | branch | map subscriptions — (subscriptions\|\|[]).map |  |  | 待对照 |
| 2113 | `client-build.mjs:75` | constant | autoUpdate — normalizeAutoUpdate(s.autoUpdate) |  |  | 待对照 |
| 2114 | `client-build.mjs:79` | default | enabled — s.enabled !== false |  |  | 待对照 |
| 2115 | `client-build.mjs:84` | default | expire — count(usage.expire)*1000 (s to ms) |  |  | 待对照 |
| 2116 | `client-build.mjs:86` | branch | autoUpdate ? — conditional autoUpdate field |  |  | 待对照 |
| 2117 | `client-build.mjs:89` | constant | chained — tagsOf(CHAIN_SUBSCRIPTION_ID) |  |  | 待对照 |
| 2118 | `client-build.mjs:90` | branch | if (chained.length) — append chain subscription pseudo entry |  |  | 待对照 |
| 2119 | `client-build.mjs:93` | default | return out — subscription view array |  |  | 待对照 |
| 2120 | `client-build.mjs:103` | export | buildClientConfig — ({source,nodes}) → {config, flags, ruleSets, ruleFiles, failover, directTag, view} |  |  | 待对照 |
| 2121 | `client-build.mjs:104` | default | profile — source.profile \|\| {} |  |  | 待对照 |
| 2122 | `client-build.mjs:105` | default | groups — source.groups \|\| [] |  |  | 待对照 |
| 2123 | `client-build.mjs:106` | default | subscriptions — source.subscriptions \|\| [] |  |  | 待对照 |
| 2124 | `client-build.mjs:107` | default | selections — source.selections \|\| {} |  |  | 待对照 |
| 2125 | `client-build.mjs:108` | field | active — activeNodesOf(nodes\|\|[], subscriptions) |  |  | 待对照 |
| 2126 | `client-build.mjs:109` | field | buildConfigFromParts — destructure config, failover, directHosts |  |  | 待对照 |
| 2127 | `client-build.mjs:115` | default | clashSecret — '' (clash API stripped in client template) |  |  | 待对照 |
| 2128 | `client-build.mjs:117` | field | ruleLists — source.ruleLists \|\| {} |  |  | 待对照 |
| 2129 | `client-build.mjs:118` | constant | geoDir — CLIENT_RULESET_DIR |  |  | 待对照 |
| 2130 | `client-build.mjs:119` | constant | rulesetDir — CLIENT_RULESET_DIR |  |  | 待对照 |
| 2131 | `client-build.mjs:120` | constant | cacheFilePath — CLIENT_CACHE_FILE |  |  | 待对照 |
| 2132 | `client-build.mjs:121` | default | nativeBypass — { enabled: false, sets: [] } |  |  | 待对照 |
| 2133 | `client-build.mjs:124` | default | inlineDirectHosts — false (reference rule set files) |  |  | 待对照 |
| 2134 | `client-build.mjs:126` | constant | builtin — builtinTags(groups) |  |  | 待对照 |
| 2135 | `client-build.mjs:129` | function | applyProxyUpstreamRoutes — apply source.upstreamRoutes with builtin |  |  | 待对照 |
| 2136 | `client-build.mjs:130` | field | publicTags — emitUserGroups(groups, active, {}).publicTags |  |  | 待对照 |
| 2137 | `client-build.mjs:131` | constant | members — policyOutboundOptions(publicTags, builtin) |  |  | 待对照 |
| 2138 | `client-build.mjs:132` | constant | conf — normalizeRouting(profile.routing) |  |  | 待对照 |
| 2139 | `client-build.mjs:134` | constant | flagState — flipFlagStates(conf, policyClasses(...)) |  |  | 待对照 |
| 2140 | `client-build.mjs:135` | constant | flagSelectors — Object.fromEntries([...flipFlagMap(conf)].map([name,tag]→[tag,name])) |  |  | 待对照 |
| 2141 | `client-build.mjs:136` | constant | template — toClientTemplate(config, {selections, flagState, flagSelectors}) |  |  | 待对照 |
| 2142 | `client-build.mjs:137` | constant | outboundTags — Set of template.config.outbounds tags |  |  | 待对照 |
| 2143 | `client-build.mjs:139` | default | return config — template.config |  |  | 待对照 |
| 2144 | `client-build.mjs:140` | default | return flags — template.flags |  |  | 待对照 |
| 2145 | `client-build.mjs:141` | default | return ruleSets — template.ruleSets |  |  | 待对照 |
| 2146 | `client-build.mjs:142` | default | return ruleFiles — directHosts ? nodeDirectSources(directHosts) : {} |  |  | 待对照 |
| 2147 | `client-build.mjs:144` | default | return directTag — builtin.direct |  |  | 待对照 |
| 2148 | `client-build.mjs:146` | field | view.subscriptions — viewSubscriptions({subscriptions,nodes:nodes\|\|[],profile,outboundTags}) |  |  | 待对照 |
| 2149 | `client-build.mjs:147` | field | view.groups — viewGroups({groups,outboundTags,failover}) |  |  | 待对照 |
| 2150 | `client-build.mjs:166` | export | clientEntryPlan — ({source,selections,nodes}) → {entry, bypass, fakeIpRanges} for App local direct bypass |  |  | 待对照 |
| 2151 | `client-build.mjs:167` | default | profile — source.profile \|\| {} |  |  | 待对照 |
| 2152 | `client-build.mjs:168` | default | groups — source.groups \|\| [] |  |  | 待对照 |
| 2153 | `client-build.mjs:169` | field | active — activeNodesOf(nodes \|\| source.nodes \|\| [], source.subscriptions \|\| []) |  |  | 待对照 |
| 2154 | `client-build.mjs:170` | constant | builtin — builtinTags(groups) |  |  | 待对照 |
| 2155 | `client-build.mjs:171` | field | publicTags — emitUserGroups(groups, active, {}) |  |  | 待对照 |
| 2156 | `client-build.mjs:172` | constant | fakeIp — dnsFakeIpEnabled(profile) |  |  | 待对照 |
| 2157 | `client-build.mjs:173` | field | options — members, builtin, selections, clientRoutes [], fakeIp, dnsMode hijack, enabled true |  |  | 待对照 |
| 2158 | `client-build.mjs:176` | default | options.selections — selections \|\| {} |  |  | 待对照 |
| 2159 | `client-build.mjs:177` | default | options.clientRoutes — [] (App has no terminal routing) |  |  | 待对照 |
| 2160 | `client-build.mjs:179` | default | options.dnsMode — 'hijack' |  |  | 待对照 |
| 2161 | `client-build.mjs:180` | default | options.enabled — true |  |  | 待对照 |
| 2162 | `client-build.mjs:183` | default | entry — entryModePlan(profile.routing, options) |  |  | 待对照 |
| 2163 | `client-build.mjs:184` | default | bypass — nativeBypassPlan(profile.routing, options) |  |  | 待对照 |
| 2164 | `client-build.mjs:185` | default | fakeIpRanges — fakeIp ? [CLIENT_FAKEIP_V4, FAKEIP_V6] : [] |  |  | 待对照 |
| 2165 | `client-config.mjs:7` | import | isFlipBypassTag, isFlipNeedTag, isFlipTag — from ./flip.mjs |  |  | 待对照 |
| 2166 | `client-config.mjs:8` | import | isNodeDirectTag — from ./direct-hosts.mjs |  |  | 待对照 |
| 2167 | `client-config.mjs:11` | export | CLIENT_FAKEIP_V4 — constant '198.18.0.0/16' (no overlap with router 198.19/16) |  |  | 待对照 |
| 2168 | `client-config.mjs:13` | export | CLIENT_RULESET_DIR — 'rulesets' |  |  | 待对照 |
| 2169 | `client-config.mjs:14` | export | CLIENT_FLIP_DIR — 'flip' |  |  | 待对照 |
| 2170 | `client-config.mjs:15` | export | CLIENT_CACHE_FILE — 'cache.db' |  |  | 待对照 |
| 2171 | `client-config.mjs:18` | export | clientProfilePatch — (profile={}) → shallow patch overriding router-only features |  |  | 待对照 |
| 2172 | `client-config.mjs:19` | constant | dns — profile.dns \|\| {} |  |  | 待对照 |
| 2173 | `client-config.mjs:22` | default | clientRoutes — [] (no LAN terminals on phone) |  |  | 待对照 |
| 2174 | `client-config.mjs:23` | default | servers — [] |  |  | 待对照 |
| 2175 | `client-config.mjs:24` | default | directBypass — false |  |  | 待对照 |
| 2176 | `client-config.mjs:26` | default | ipv6 — false |  |  | 待对照 |
| 2177 | `client-config.mjs:28` | default | tun — {...profile.tun, autoRedirect:false} no nft on phone |  |  | 待对照 |
| 2178 | `client-config.mjs:29` | field | dns — spread profile dns with overrides below |  |  | 待对照 |
| 2179 | `client-config.mjs:32` | default | dns.mode — 'hijack' (no dnsmasq/off on phone) |  |  | 待对照 |
| 2180 | `client-config.mjs:34` | default | dns.rewrite — enabled:false, rules default [] |  |  | 待对照 |
| 2181 | `client-config.mjs:35` | default | dns.filter — enabled:false |  |  | 待对照 |
| 2182 | `client-config.mjs:45` | export | toClientTemplate — (config, {selections={},flagState={},flagSelectors={}}={}) → {config, flags, ruleSets} |  |  | 待对照 |
| 2183 | `client-config.mjs:46` | constant | out — structuredClone(config) |  |  | 待对照 |
| 2184 | `client-config.mjs:47` | file-write | out.inbounds — delete inbounds (client builds own) |  |  | 待对照 |
| 2185 | `client-config.mjs:48` | file-write | out.experimental — delete experimental |  |  | 待对照 |
| 2186 | `client-config.mjs:49` | file-write | out.log — delete log |  |  | 待对照 |
| 2187 | `client-config.mjs:51` | branch | for out.outbounds — apply selections as selector defaults |  |  | 待对照 |
| 2188 | `client-config.mjs:52` | constant | chosen — selections[outbound.tag] |  |  | 待对照 |
| 2189 | `client-config.mjs:53` | branch | if selector && includes(chosen) — outbound.default = chosen |  |  | 待对照 |
| 2190 | `client-config.mjs:58` | constant | dns — out.dns \|\| {} |  |  | 待对照 |
| 2191 | `client-config.mjs:59` | branch | dns.servers.map — rewrite direct server and fakeip range |  |  | 待对照 |
| 2192 | `client-config.mjs:60` | branch | if tag === 'dns-direct' — replace with {type:'local', tag:'dns-direct'} |  |  | 待对照 |
| 2193 | `client-config.mjs:61` | branch | if type === 'fakeip' — inet4_range = CLIENT_FAKEIP_V4 |  |  | 待对照 |
| 2194 | `client-config.mjs:62` | default | return server — unchanged server |  |  | 待对照 |
| 2195 | `client-config.mjs:65` | constant | route — out.route \|\| {} |  |  | 待对照 |
| 2196 | `client-config.mjs:66` | default | route.auto_detect_interface — true |  |  | 待对照 |
| 2197 | `client-config.mjs:68` | constant | routerInbounds — Set of config.inbounds tags |  |  | 待对照 |
| 2198 | `client-config.mjs:69` | branch | if Array.isArray(route.rules) — drop rules scoped only to router inbounds |  |  | 待对照 |
| 2199 | `client-config.mjs:70` | branch | filter rules — remove rule whose inbound list is all router inbounds and not invert |  |  | 待对照 |
| 2200 | `client-config.mjs:72` | constant | flags — [] |  |  | 待对照 |
| 2201 | `client-config.mjs:73` | constant | ruleSets — [] |  |  | 待对照 |
| 2202 | `client-config.mjs:74` | branch | for route.rule_set — rewrite paths / collect flags and rule sets |  |  | 待对照 |
| 2203 | `client-config.mjs:75` | branch | if isFlipBypassTag \|\| isFlipNeedTag — throw client must not contain entry dynamic sets |  |  | 待对照 |
| 2204 | `client-config.mjs:79` | branch | if isFlipTag — path flip/<tag>.json and push flag |  |  | 待对照 |
| 2205 | `client-config.mjs:80` | field | entry.path — `${CLIENT_FLIP_DIR}/${entry.tag}.json` |  |  | 待对照 |
| 2206 | `client-config.mjs:81` | field | flags.push — {tag, selector: flagSelectors[tag]\|\|'', on: Boolean(flagState[tag])} |  |  | 待对照 |
| 2207 | `client-config.mjs:82` | branch | else if isNodeDirectTag — path rulesets/<tag>.json written by App |  |  | 待对照 |
| 2208 | `client-config.mjs:84` | field | entry.path — `${CLIENT_RULESET_DIR}/${entry.tag}.json` |  |  | 待对照 |
| 2209 | `client-config.mjs:85` | branch | else if entry.type === 'local' — ruleset .srs path and collect tag |  |  | 待对照 |
| 2210 | `client-config.mjs:86` | field | entry.path — `${CLIENT_RULESET_DIR}/${entry.tag}.srs` |  |  | 待对照 |
| 2211 | `client-config.mjs:87` | field | ruleSets.push — entry.tag |  |  | 待对照 |
| 2212 | `client-config.mjs:90` | default | return — { config: out, flags, ruleSets } |  |  | 待对照 |
| 2213 | `client-routes.mjs:6` | import | net — import net from node:net |  |  | 待对照 |
| 2214 | `client-routes.mjs:11` | function | isIpv4 — net.isIPv4(s) |  |  | 待对照 |
| 2215 | `client-routes.mjs:12` | function | isIpv6 — net.isIPv6(s) && !s.includes('%') (zone ids rejected) |  |  | 待对照 |
| 2216 | `client-routes.mjs:13` | export | isIpLiteral — isIpv4 \|\| isIpv6 |  |  | 待对照 |
| 2217 | `client-routes.mjs:16` | export | normalizeCidr — raw → canonical CIDR string or empty string |  |  | 待对照 |
| 2218 | `client-routes.mjs:17` | constant | s — String(raw\|\|'').trim() |  |  | 待对照 |
| 2219 | `client-routes.mjs:18` | branch | if (!s) — return '' |  |  | 待对照 |
| 2220 | `client-routes.mjs:19` | field | addr/prefix/rest — s.split('/') |  |  | 待对照 |
| 2221 | `client-routes.mjs:20` | branch | if (rest.length) — return '' multiple slashes |  |  | 待对照 |
| 2222 | `client-routes.mjs:21` | branch | if (isIpv4(addr)) — IPv4 branch |  |  | 待对照 |
| 2223 | `client-routes.mjs:22` | branch | if prefix undefined — return addr/32 |  |  | 待对照 |
| 2224 | `client-routes.mjs:23` | constant | n — Number(prefix) |  |  | 待对照 |
| 2225 | `client-routes.mjs:24` | default | return v4 cidr — digits only and 0..32 else '' |  |  | 待对照 |
| 2226 | `client-routes.mjs:26` | branch | if (isIpv6(addr)) — IPv6 branch |  |  | 待对照 |
| 2227 | `client-routes.mjs:27` | branch | if prefix undefined — return addr/128 |  |  | 待对照 |
| 2228 | `client-routes.mjs:28` | constant | n — Number(prefix) |  |  | 待对照 |
| 2229 | `client-routes.mjs:29` | default | return v6 cidr — digits only and 0..128 else '' |  |  | 待对照 |
| 2230 | `client-routes.mjs:31` | default | return '' — not an IP |  |  | 待对照 |
| 2231 | `client-routes.mjs:34` | export | isIpOrCidr — normalizeCidr(raw) !== '' |  |  | 待对照 |
| 2232 | `client-routes.mjs:36` | export | normalizeMac — trim/lowercase/dash→colon then validate 6 hex groups |  |  | 待对照 |
| 2233 | `client-routes.mjs:37` | constant | s — String(raw\|\|'').trim().toLowerCase().replace(/-/g,':') |  |  | 待对照 |
| 2234 | `client-routes.mjs:38` | default | return — regex ^([0-9a-f]{2}:){5}[0-9a-f]{2}$ ? s : '' |  |  | 待对照 |
| 2235 | `client-routes.mjs:40` | export | isMac — normalizeMac(raw) !== '' |  |  | 待对照 |
| 2236 | `client-routes.mjs:44` | export | clientMatch — match field 'ip'\|'mac', legacy inference from bypass/admit+macs |  |  | 待对照 |
| 2237 | `client-routes.mjs:45` | branch | if match ip or mac — return r.match |  |  | 待对照 |
| 2238 | `client-routes.mjs:46` | default | legacy inference — bypass/admit with macs → 'mac', else 'ip' |  |  | 待对照 |
| 2239 | `client-routes.mjs:48` | function | cleanSources — dedupe normalized CIDRs of r.sources |  |  | 待对照 |
| 2240 | `client-routes.mjs:49` | function | cleanMacs — dedupe normalized MACs of r.macs |  |  | 待对照 |
| 2241 | `client-routes.mjs:56` | export | normalizeClientRoutes — (list,{directTag}) → enabled valid routes with sources/macs |  |  | 待对照 |
| 2242 | `client-routes.mjs:57` | branch | if (!Array.isArray(list)) — return [] |  |  | 待对照 |
| 2243 | `client-routes.mjs:58` | constant | out — [] |  |  | 待对照 |
| 2244 | `client-routes.mjs:59` | branch | for (const r of list) — per route |  |  | 待对照 |
| 2245 | `client-routes.mjs:60` | branch | if !r / not object / enabled false — continue |  |  | 待对照 |
| 2246 | `client-routes.mjs:62` | branch | if (r.admit === true) — continue: admit is entry whitelist not routing |  |  | 待对照 |
| 2247 | `client-routes.mjs:63` | constant | match — clientMatch(r) |  |  | 待对照 |
| 2248 | `client-routes.mjs:64` | constant | bypass — r.bypass === true |  |  | 待对照 |
| 2249 | `client-routes.mjs:65` | default | outbound — bypass → directTag \|\| trimmed r.outbound \|\| 'direct'; else trimmed r.outbound |  |  | 待对照 |
| 2250 | `client-routes.mjs:68` | branch | if (!outbound) — continue no outbound |  |  | 待对照 |
| 2251 | `client-routes.mjs:69` | constant | base — {id,name,match,outbound, bypass:true when bypass} |  |  | 待对照 |
| 2252 | `client-routes.mjs:70` | branch | if (match === 'mac') — mac route push {sources:[], macs} |  |  | 待对照 |
| 2253 | `client-routes.mjs:72` | branch | if (macs.length) — push mac entry |  |  | 待对照 |
| 2254 | `client-routes.mjs:73` | branch | else (ip) — ip route with sources |  |  | 待对照 |
| 2255 | `client-routes.mjs:75` | branch | if (sources.length) — push ip entry |  |  | 待对照 |
| 2256 | `client-routes.mjs:78` | default | return out — normalized routes |  |  | 待对照 |
| 2257 | `client-routes.mjs:82` | export | clientSourceMatch — route → sing-box source condition or null |  |  | 待对照 |
| 2258 | `client-routes.mjs:83` | branch | if (!cr) — return null |  |  | 待对照 |
| 2259 | `client-routes.mjs:84` | default | mac match — {source_mac_address: cr.macs} or null |  |  | 待对照 |
| 2260 | `client-routes.mjs:85` | default | ip match — {source_ip_cidr: cr.sources} or null |  |  | 待对照 |
| 2261 | `client-routes.mjs:89` | function | collectSources — (list,flag) → {ips, macs} deduped for bypass/admit |  |  | 待对照 |
| 2262 | `client-routes.mjs:90` | constant | ips — [] |  |  | 待对照 |
| 2263 | `client-routes.mjs:91` | constant | macs — [] |  |  | 待对照 |
| 2264 | `client-routes.mjs:92` | branch | for list — iterate rules |  |  | 待对照 |
| 2265 | `client-routes.mjs:93` | branch | if !r / not object / disabled / flag not true — continue |  |  | 待对照 |
| 2266 | `client-routes.mjs:94` | branch | if clientMatch mac — macs.push(cleanMacs) |  |  | 待对照 |
| 2267 | `client-routes.mjs:95` | branch | else — ips.push(cleanSources) |  |  | 待对照 |
| 2268 | `client-routes.mjs:97` | default | return — deduped {ips, macs} |  |  | 待对照 |
| 2269 | `client-routes.mjs:103` | export | bypassSources — collectSources(list,'bypass') not-into-kernel terminals |  |  | 待对照 |
| 2270 | `client-routes.mjs:107` | export | isDirectClientRoute — not bypass and outbound === directTag |  |  | 待对照 |
| 2271 | `client-routes.mjs:110` | export | isProxyClientRoute — not bypass, outbound set and not direct/block |  |  | 待对照 |
| 2272 | `client-routes.mjs:125` | export | terminalDnsRedirected — (cr,{dnsMode,autoRedirect,directBypass,splitDns,directTag,blockTag}) → per-terminal DNS sent to kernel? |  |  | 待对照 |
| 2273 | `client-routes.mjs:126` | branch | if !cr \|\| !autoRedirect \|\| !splitDns — return false |  |  | 待对照 |
| 2274 | `client-routes.mjs:127` | branch | if dnsMode not dnsmasq/hijack — return false |  |  | 待对照 |
| 2275 | `client-routes.mjs:128` | branch | if (cr.bypass === true) — return true |  |  | 待对照 |
| 2276 | `client-routes.mjs:129` | branch | if dnsMode !== 'dnsmasq' — return false (hijack non-bypass not redirected) |  |  | 待对照 |
| 2277 | `client-routes.mjs:130` | branch | if isProxyClientRoute — return true |  |  | 待对照 |
| 2278 | `client-routes.mjs:131` | default | return — directBypass !== false && isDirectClientRoute |  |  | 待对照 |
| 2279 | `client-routes.mjs:138` | export | terminalDnsLocalOnly — cr.bypass === true (only queries to router itself) |  |  | 待对照 |
| 2280 | `client-routes.mjs:142` | export | terminalDnsSources — (list,options) → {ips,macs,localIps,localMacs} deduped |  |  | 待对照 |
| 2281 | `client-routes.mjs:143` | constant | out — {ips:[],macs:[],localIps:[],localMacs:[]} |  |  | 待对照 |
| 2282 | `client-routes.mjs:144` | branch | for list — iterate normalized routes |  |  | 待对照 |
| 2283 | `client-routes.mjs:145` | branch | if !terminalDnsRedirected — continue |  |  | 待对照 |
| 2284 | `client-routes.mjs:146` | constant | local — terminalDnsLocalOnly(cr) |  |  | 待对照 |
| 2285 | `client-routes.mjs:147` | branch | if match mac — push localMacs or macs |  |  | 待对照 |
| 2286 | `client-routes.mjs:148` | branch | else — push localIps or ips |  |  | 待对照 |
| 2287 | `client-routes.mjs:150` | default | return — Object.fromEntries dedupe of the four lists |  |  | 待对照 |
| 2288 | `client-routes.mjs:157` | export | admitDnsDirect — (list,{dnsMode,autoRedirect,splitDns}) → admit list needs direct DNS inbound |  |  | 待对照 |
| 2289 | `client-routes.mjs:158` | default | return — autoRedirect && splitDns && mode dnsmasq\|hijack && admitSources(list).ips.length>0 |  |  | 待对照 |
| 2290 | `client-routes.mjs:165` | export | admitSources — collectSources(list,'admit') whitelist terminals |  |  | 待对照 |
| 2291 | `client-routes.mjs:174` | export | notShareInbound — (tags) → {inbound:[...tags], invert:true} |  |  | 待对照 |
| 2292 | `client-routes.mjs:175` | export | isNotShareInbound — (sub) → true when inverted share-* only inbound condition |  |  | 待对照 |
| 2293 | `client-routes.mjs:176` | default | isNotShareInbound checks — invert true, inbound non-empty all share-*, exactly 2 keys |  |  | 待对照 |
| 2294 | `client-routes.mjs:177` | function | hasSourceCondition — rule has own source_ip_cidr or source_mac_address |  |  | 待对照 |
| 2295 | `client-routes.mjs:181` | constant | SHARE_GUARD_CONDITION_KEYS — Set of condition keys split out when wrapping a plain rule into logical AND |  |  | 待对照 |
| 2296 | `client-routes.mjs:185` | export | guardTerminalRules — (rules,shareTags) → rules with 'inbound not share' AND condition appended |  |  | 待对照 |
| 2297 | `client-routes.mjs:186` | constant | tags — filtered non-empty string share tags |  |  | 待对照 |
| 2298 | `client-routes.mjs:187` | branch | if !Array rules or no tags — return rules unchanged |  |  | 待对照 |
| 2299 | `client-routes.mjs:188` | branch | rules.map — per rule transform |  |  | 待对照 |
| 2300 | `client-routes.mjs:189` | branch | if !rule or not object — return rule |  |  | 待对照 |
| 2301 | `client-routes.mjs:190` | branch | if rule.type === 'logical' — append guard to existing logical AND |  |  | 待对照 |
| 2302 | `client-routes.mjs:191` | branch | if mode!=='and' or no rules or no source condition — return rule untouched |  |  | 待对照 |
| 2303 | `client-routes.mjs:192` | default | return — {...rule, rules:[...rule.rules, notShareInbound(tags)]} |  |  | 待对照 |
| 2304 | `client-routes.mjs:194` | branch | if !hasSourceCondition(rule) — return rule untouched |  |  | 待对照 |
| 2305 | `client-routes.mjs:195` | constant | cond — condition-only object |  |  | 待对照 |
| 2306 | `client-routes.mjs:196` | constant | tail — action keys object |  |  | 待对照 |
| 2307 | `client-routes.mjs:197` | branch | for Object.entries(rule) — split keys by SHARE_GUARD_CONDITION_KEYS |  |  | 待对照 |
| 2308 | `client-routes.mjs:198` | default | return — {type:'logical', mode:'and', rules:[cond, notShareInbound], ...tail} |  |  | 待对照 |
| 2309 | `client-routes.mjs:204` | export | withoutShareGuard — rule → remove share-inbound guard for display/attribution |  |  | 待对照 |
| 2310 | `client-routes.mjs:205` | branch | if not logical and with guard — return rule |  |  | 待对照 |
| 2311 | `client-routes.mjs:206` | constant | rest — rules without guard subs |  |  | 待对照 |
| 2312 | `client-routes.mjs:207` | constant | tail — rule minus type/mode/rules |  |  | 待对照 |
| 2313 | `client-routes.mjs:208` | branch | void _t/_m/_r — intentional unused destructured fields (lines 208-210) |  |  | 待对照 |
| 2314 | `client-routes.mjs:211` | branch | if rest.length===1 && non-logical — merge back into plain rule {...rest[0], ...tail} |  |  | 待对照 |
| 2315 | `client-routes.mjs:212` | default | return — {...rule, rules: rest} still logical |  |  | 待对照 |
| 2316 | `client-routes.mjs:216` | constant | SHARE_GUARD_TEXT — regex matching ' && !(inbound=share-…)' in kernel rule text |  |  | 待对照 |
| 2317 | `client-routes.mjs:217` | export | stripShareGuardText — (text) → text without share guard clause |  |  | 待对照 |
| 2318 | `client-routes.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 2319 | `client-routes.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 2320 | `client-routes.test.mjs:3` | import | admitDnsDirect, guardTerminalRules, isDirectClientRoute, isIpOrCidr, isNotShareInbound, normalizeCidr, normalizeClientRoutes, stripShareGuardText, terminalDnsLocalOnly, terminalDnsRedirected, terminalDnsSources, withoutShareGuard — from ./client-routes.mjs |  |  | 待对照 |
| 2321 | `client-routes.test.mjs:4` | import | flattenFlipRule — from ./flip.mjs |  |  | 待对照 |
| 2322 | `client-routes.test.mjs:6` | test | normalizeCidr:裸 IPv4/IPv6 补前缀,网段原样,非法返回空 — canonicalization |  |  | 待对照 |
| 2323 | `client-routes.test.mjs:7` | test | assert bare v4 — 10.0.0.209 → /32 |  |  | 待对照 |
| 2324 | `client-routes.test.mjs:8` | test | assert trimmed cidr — ' 10.0.0.0/24 ' → 10.0.0.0/24 |  |  | 待对照 |
| 2325 | `client-routes.test.mjs:9` | test | assert bare v6 — fd00::1 → /128 |  |  | 待对照 |
| 2326 | `client-routes.test.mjs:10` | test | assert v6 cidr — fd00::/64 unchanged |  |  | 待对照 |
| 2327 | `client-routes.test.mjs:11` | branch | for bad values — '' 10.0.0.256 /33 abc double slash fd00::/129 all '' |  |  | 待对照 |
| 2328 | `client-routes.test.mjs:12` | test | assert isIpOrCidr — 192.168.1.5 true, 192.168.1 false |  |  | 待对照 |
| 2329 | `client-routes.test.mjs:15` | test | normalizeClientRoutes:停用的、来源全非法的、没出口的都丢掉 — filtering |  |  | 待对照 |
| 2330 | `client-routes.test.mjs:16` | constant | list — a valid ip, b disabled, c all-bad sources, d empty outbound |  |  | 待对照 |
| 2331 | `client-routes.test.mjs:22` | test | assert normalized list — only a with /32 + /24 sources |  |  | 待对照 |
| 2332 | `client-routes.test.mjs:23` | test | assert null input — [] |  |  | 待对照 |
| 2333 | `client-routes.test.mjs:26` | test | IPv6 校验交给 node:net（审核 B6） — too few groups, >ffff, >8 groups, zone id, v4-mapped accepted |  |  | 待对照 |
| 2334 | `client-routes.test.mjs:27` | branch | for bad list — 1:2:3, 12345::1, 9-group, fe80::1%eth0, :::1, /129, 256.1.1.1 |  |  | 待对照 |
| 2335 | `client-routes.test.mjs:28` | test | assert normalizeCidr bad — empty string |  |  | 待对照 |
| 2336 | `client-routes.test.mjs:29` | test | assert isIpOrCidr bad — false |  |  | 待对照 |
| 2337 | `client-routes.test.mjs:31` | test | assert v6 bare — 2001:db8::10/128 |  |  | 待对照 |
| 2338 | `client-routes.test.mjs:32` | test | assert v6 cidr — 2001:db8:1234::/48 |  |  | 待对照 |
| 2339 | `client-routes.test.mjs:33` | test | assert v4-mapped — ::ffff:192.168.1.1/128 |  |  | 待对照 |
| 2340 | `client-routes.test.mjs:36` | test | 不进内核（bypass）:MAC 归一、去重、丢掉非法;出站写成内置直连 tag — legacy bypass by MAC |  |  | 待对照 |
| 2341 | `client-routes.test.mjs:37` | import | normalizeClientRoutes, normalizeMac, isMac — dynamic import ./client-routes.mjs |  |  | 待对照 |
| 2342 | `client-routes.test.mjs:38` | test | assert mac normalize — AA-BB-.. → aa:bb:.. |  |  | 待对照 |
| 2343 | `client-routes.test.mjs:39` | test | assert short mac — '' |  |  | 待对照 |
| 2344 | `client-routes.test.mjs:40` | test | assert isMac — true |  |  | 待对照 |
| 2345 | `client-routes.test.mjs:41` | field | out — normalizeClientRoutes([sw bypass+mixed mac, tv ip, x bad mac], {directTag:直连}) |  |  | 待对照 |
| 2346 | `client-routes.test.mjs:42` | field | route sw — bypass true macs incl duplicates and bad |  |  | 待对照 |
| 2347 | `client-routes.test.mjs:43` | field | route tv — sources 10.0.0.8 outbound 香港-自动 |  |  | 待对照 |
| 2348 | `client-routes.test.mjs:44` | field | route x — bypass with only invalid mac |  |  | 待对照 |
| 2349 | `client-routes.test.mjs:45` | field | options.directTag — 直连 |  |  | 待对照 |
| 2350 | `client-routes.test.mjs:47` | test | assert bypass result — sw match mac outbound 直连 sources [], tv ip /32 |  |  | 待对照 |
| 2351 | `client-routes.test.mjs:53` | test | 终端按 IP / 按 MAC 二选一;来源条件分 source_ip_cidr / source_mac_address — clientMatch and source match |  |  | 待对照 |
| 2352 | `client-routes.test.mjs:54` | import | clientMatch, clientSourceMatch, bypassSources, admitSources — dynamic import |  |  | 待对照 |
| 2353 | `client-routes.test.mjs:55` | test | assert legacy bypass → mac — macs present |  |  | 待对照 |
| 2354 | `client-routes.test.mjs:56` | test | assert legacy admit → mac — macs present |  |  | 待对照 |
| 2355 | `client-routes.test.mjs:57` | test | assert bypass ip only — ip |  |  | 待对照 |
| 2356 | `client-routes.test.mjs:58` | test | assert explicit match ip wins — ip even with macs |  |  | 待对照 |
| 2357 | `client-routes.test.mjs:59` | field | tvMac, pcIp — normalizeClientRoutes match mac / match ip |  |  | 待对照 |
| 2358 | `client-routes.test.mjs:63` | test | assert clientSourceMatch mac — {source_mac_address:[aa:bb:cc:00:00:01]} |  |  | 待对照 |
| 2359 | `client-routes.test.mjs:64` | test | assert clientSourceMatch ip — {source_ip_cidr:[10.0.0.20/32]} |  |  | 待对照 |
| 2360 | `client-routes.test.mjs:65` | test | assert bypass outbound direct — 直连 |  |  | 待对照 |
| 2361 | `client-routes.test.mjs:66` | constant | list — b1/b2 bypass, a1/a2 admit, a3 disabled admit |  |  | 待对照 |
| 2362 | `client-routes.test.mjs:73` | test | assert bypassSources — ips two, macs one |  |  | 待对照 |
| 2363 | `client-routes.test.mjs:74` | test | assert admitSources — ips one, macs one (disabled excluded) |  |  | 待对照 |
| 2364 | `client-routes.test.mjs:77` | test | 哪些终端的解析由内核按终端答 — bypass both modes; direct only dnsmasq+first-packet bypass |  |  | 待对照 |
| 2365 | `client-routes.test.mjs:78` | field | list — normalize direct 192.168.3.18, bypass mac, proxy 192.168.3.40 |  |  | 待对照 |
| 2366 | `client-routes.test.mjs:83` | field | direct, bypass, proxy — destructure list |  |  | 待对照 |
| 2367 | `client-routes.test.mjs:84` | test | assert isDirectClientRoute direct — true |  |  | 待对照 |
| 2368 | `client-routes.test.mjs:85` | test | assert isDirectClientRoute bypass — false (entry marked, not first-packet) |  |  | 待对照 |
| 2369 | `client-routes.test.mjs:86` | test | assert isDirectClientRoute proxy — false |  |  | 待对照 |
| 2370 | `client-routes.test.mjs:87` | constant | on — {dnsMode:dnsmasq, autoRedirect:true, directBypass:true, splitDns:true, directTag:直连, blockTag:拒绝} |  |  | 待对照 |
| 2371 | `client-routes.test.mjs:89` | test | assert dnsmasq all true — [true,true,true] |  |  | 待对照 |
| 2372 | `client-routes.test.mjs:90` | test | assert hijack — [false,true,false] |  |  | 待对照 |
| 2373 | `client-routes.test.mjs:91` | test | assert directBypass false — [false,true,true] |  |  | 待对照 |
| 2374 | `client-routes.test.mjs:92` | test | assert reject terminal — false (answered by domain rules) |  |  | 待对照 |
| 2375 | `client-routes.test.mjs:93` | test | assert autoRedirect false — all false |  |  | 待对照 |
| 2376 | `client-routes.test.mjs:94` | test | assert splitDns false — all false |  |  | 待对照 |
| 2377 | `client-routes.test.mjs:95` | test | assert dnsMode off — all false |  |  | 待对照 |
| 2378 | `client-routes.test.mjs:97` | test | assert terminalDnsLocalOnly — [false,true,false] |  |  | 待对照 |
| 2379 | `client-routes.test.mjs:98` | test | assert terminalDnsSources dnsmasq — ips direct+proxy, localMacs bypass mac |  |  | 待对照 |
| 2380 | `client-routes.test.mjs:99` | test | assert terminalDnsSources hijack — only localMacs |  |  | 待对照 |
| 2381 | `client-routes.test.mjs:102` | test | 只让这些终端进内核:名单里有按 IP 的才转名单外终端查询 — admitDnsDirect branches |  |  | 待对照 |
| 2382 | `client-routes.test.mjs:103` | constant | ipList — [{sources:192.168.2.10, admit, match ip}] |  |  | 待对照 |
| 2383 | `client-routes.test.mjs:104` | constant | macList — [{macs:aa:bb.., admit, match mac}] |  |  | 待对照 |
| 2384 | `client-routes.test.mjs:105` | constant | on — {dnsMode:dnsmasq, autoRedirect:true, splitDns:true} |  |  | 待对照 |
| 2385 | `client-routes.test.mjs:106` | test | assert ipList dnsmasq true — true |  |  | 待对照 |
| 2386 | `client-routes.test.mjs:107` | test | assert ipList hijack true — true |  |  | 待对照 |
| 2387 | `client-routes.test.mjs:108` | test | assert macList false — no IP admits → tun native include |  |  | 待对照 |
| 2388 | `client-routes.test.mjs:109` | test | assert autoRedirect false — false |  |  | 待对照 |
| 2389 | `client-routes.test.mjs:110` | test | assert splitDns false — false |  |  | 待对照 |
| 2390 | `client-routes.test.mjs:111` | test | assert dnsMode off — false |  |  | 待对照 |
| 2391 | `client-routes.test.mjs:112` | test | assert empty list — false |  |  | 待对照 |
| 2392 | `client-routes.test.mjs:115` | test | guardTerminalRules:带来源条件的规则挂入站不是共享网络 — plain→logical split, logical append, others untouched |  |  | 待对照 |
| 2393 | `client-routes.test.mjs:116` | constant | rules — plain ip rule, mac+dns rule, logical ip_version reject, plain domain rule, logical rule_set rule |  |  | 待对照 |
| 2394 | `client-routes.test.mjs:123` | test | assert no share tags identity — guardTerminalRules(rules,[]) === rules |  |  | 待对照 |
| 2395 | `client-routes.test.mjs:124` | field | out — guardTerminalRules(rules, ['share-home','share-lan']) |  |  | 待对照 |
| 2396 | `client-routes.test.mjs:125` | constant | guard — {inbound:[share-home,share-lan], invert:true} |  |  | 待对照 |
| 2397 | `client-routes.test.mjs:126` | test | assert plain ip wrapped — logical and with cond + guard, outbound in tail |  |  | 待对照 |
| 2398 | `client-routes.test.mjs:127` | test | assert split conditions — mac+domain_suffix in one cond, server in tail |  |  | 待对照 |
| 2399 | `client-routes.test.mjs:128` | test | assert logical appended — guard as last sub-rule |  |  | 待对照 |
| 2400 | `client-routes.test.mjs:129` | test | assert action preserved — reject |  |  | 待对照 |
| 2401 | `client-routes.test.mjs:130` | test | assert domain rule untouched — out[3] === rules[3] |  |  | 待对照 |
| 2402 | `client-routes.test.mjs:131` | test | assert logical non-source untouched — out[4] === rules[4] |  |  | 待对照 |
| 2403 | `client-routes.test.mjs:132` | test | assert isNotShareInbound — guard recognized |  |  | 待对照 |
| 2404 | `client-routes.test.mjs:133` | test | assert other inbound invert — dns-in invert false |  |  | 待对照 |
| 2405 | `client-routes.test.mjs:135` | branch | out.forEach — withoutShareGuard(r) deepEqual original for every rule |  |  | 待对照 |
| 2406 | `client-routes.test.mjs:136` | test | assert flattenFlipRule — flattenFlipRule(out[0],{}) equals rules[0] |  |  | 待对照 |
| 2407 | `client-routes.test.mjs:139` | test | stripShareGuardText:去掉规则原文里的共享网络条件 — single and multi inbound forms |  |  | 待对照 |
| 2408 | `client-routes.test.mjs:141` | test | assert single inbound strip — !(inbound=share-lan) removed, route(直连) kept |  |  | 待对照 |
| 2409 | `client-routes.test.mjs:142` | test | assert multi inbound strip — !(inbound=[share-home share-lan]) removed |  |  | 待对照 |
| 2410 | `client-routes.test.mjs:143` | test | assert other inbound untouched — dns-in clause kept |  |  | 待对照 |
| 2411 | `client-routes.test.mjs:144` | test | assert empty text — '' → '' |  |  | 待对照 |
| 2412 | `codec.mjs:1` | constant | BASE64_CHARS — regex ^[A-Za-z0-9+/_-]*={0,2}$ (std and url-safe alphabet) |  |  | 待对照 |
| 2413 | `codec.mjs:3` | export | isProbablyBase64 — (text) → boolean heuristic for base64 payload |  |  | 待对照 |
| 2414 | `codec.mjs:4` | branch | if typeof !== 'string' — return false |  |  | 待对照 |
| 2415 | `codec.mjs:5` | constant | compact — text.replace(/\s+/g,'') |  |  | 待对照 |
| 2416 | `codec.mjs:6` | default | return — compact.length > 0 && BASE64_CHARS.test(compact) |  |  | 待对照 |
| 2417 | `codec.mjs:9` | export | decodeBase64 — (text) → utf8 string, accepts url-safe and unpadded |  |  | 待对照 |
| 2418 | `codec.mjs:10` | branch | if typeof !== 'string' — throw decodeBase64 expects a string |  |  | 待对照 |
| 2419 | `codec.mjs:11` | field | s — strip whitespace, '-'→'+', '_'→'/' |  |  | 待对照 |
| 2420 | `codec.mjs:12` | constant | pad — s.length % 4 |  |  | 待对照 |
| 2421 | `codec.mjs:13` | branch | if (pad === 2) — append '==' |  |  | 待对照 |
| 2422 | `codec.mjs:14` | branch | else if (pad === 3) — append '=' |  |  | 待对照 |
| 2423 | `codec.mjs:15` | branch | else if (pad === 1) — throw invalid base64 length |  |  | 待对照 |
| 2424 | `codec.mjs:16` | default | return — Buffer.from(s,'base64').toString('utf8') |  |  | 待对照 |
| 2425 | `codec.mjs:19` | export | parseUri — (uri) → {scheme,userinfo,host,port,query,fragment} |  |  | 待对照 |
| 2426 | `codec.mjs:20` | branch | if typeof !== 'string' — throw parseUri expects a string |  |  | 待对照 |
| 2427 | `codec.mjs:21` | constant | schemeMatch — regex ^([a-zA-Z][a-zA-Z0-9+.-]*):\/\/ |  |  | 待对照 |
| 2428 | `codec.mjs:22` | branch | if (!schemeMatch) — throw not a uri |  |  | 待对照 |
| 2429 | `codec.mjs:23` | constant | scheme — lowercased scheme |  |  | 待对照 |
| 2430 | `codec.mjs:24` | constant | rest — uri after scheme:// |  |  | 待对照 |
| 2431 | `codec.mjs:26` | constant | fragment — '' |  |  | 待对照 |
| 2432 | `codec.mjs:27` | constant | hashIdx — rest.indexOf('#') |  |  | 待对照 |
| 2433 | `codec.mjs:28` | branch | if (hashIdx >= 0) — split fragment, decodeURIComponent |  |  | 待对照 |
| 2434 | `codec.mjs:29` | field | fragment — decodeURIComponent(rest.slice(hashIdx+1)) |  |  | 待对照 |
| 2435 | `codec.mjs:30` | field | rest — truncated before '#' |  |  | 待对照 |
| 2436 | `codec.mjs:33` | default | query — new URLSearchParams() |  |  | 待对照 |
| 2437 | `codec.mjs:34` | constant | qIdx — rest.indexOf('?') |  |  | 待对照 |
| 2438 | `codec.mjs:35` | branch | if (qIdx >= 0) — parse query string, truncate rest |  |  | 待对照 |
| 2439 | `codec.mjs:36` | field | query — new URLSearchParams(rest.slice(qIdx+1)) |  |  | 待对照 |
| 2440 | `codec.mjs:37` | field | rest — truncated before '?' |  |  | 待对照 |
| 2441 | `codec.mjs:41` | constant | authority — rest without path |  |  | 待对照 |
| 2442 | `codec.mjs:42` | constant | slashIdx — rest.indexOf('/') |  |  | 待对照 |
| 2443 | `codec.mjs:43` | branch | if (slashIdx >= 0) — authority = rest before first slash |  |  | 待对照 |
| 2444 | `codec.mjs:45` | constant | userinfo — '' |  |  | 待对照 |
| 2445 | `codec.mjs:46` | constant | atIdx — authority.lastIndexOf('@') |  |  | 待对照 |
| 2446 | `codec.mjs:47` | branch | if (atIdx >= 0) — split userinfo / remainder |  |  | 待对照 |
| 2447 | `codec.mjs:48` | field | userinfo — authority before last @ (raw, not decoded) |  |  | 待对照 |
| 2448 | `codec.mjs:52` | constant | host — '' |  |  | 待对照 |
| 2449 | `codec.mjs:53` | default | port — null |  |  | 待对照 |
| 2450 | `codec.mjs:54` | branch | if authority startsWith '[' — bracketed IPv6 host |  |  | 待对照 |
| 2451 | `codec.mjs:55` | constant | close — authority.indexOf(']') |  |  | 待对照 |
| 2452 | `codec.mjs:56` | field | host — authority.slice(1, close) |  |  | 待对照 |
| 2453 | `codec.mjs:57` | constant | after — text after ']' |  |  | 待对照 |
| 2454 | `codec.mjs:58` | branch | if after startsWith ':' — port = parseInt(after.slice(1)) |  |  | 待对照 |
| 2455 | `codec.mjs:59` | branch | else (non bracket) — split on last colon |  |  | 待对照 |
| 2456 | `codec.mjs:60` | constant | colon — authority.lastIndexOf(':') |  |  | 待对照 |
| 2457 | `codec.mjs:61` | branch | if (colon >= 0) — host and numeric port |  |  | 待对照 |
| 2458 | `codec.mjs:64` | branch | else — host = authority, port stays null |  |  | 待对照 |
| 2459 | `codec.mjs:68` | branch | if port !== null && !Number.isInteger(port) — invalid port → null |  |  | 待对照 |
| 2460 | `codec.mjs:70` | default | return — { schema fields } |  |  | 待对照 |
| 2461 | `codec.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 2462 | `codec.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 2463 | `codec.test.mjs:3` | import | decodeBase64, isProbablyBase64, parseUri — from ./codec.mjs |  |  | 待对照 |
| 2464 | `codec.test.mjs:5` | test | decodeBase64 标准 + URL-safe + 缺 padding — three encodings |  |  | 待对照 |
| 2465 | `codec.test.mjs:6` | test | assert padded — aGVsbG8= → hello |  |  | 待对照 |
| 2466 | `codec.test.mjs:7` | test | assert unpadded — aGVsbG8 → hello |  |  | 待对照 |
| 2467 | `codec.test.mjs:8` | test | assert url-safe — YT9iPWM_ZA → a?b=c?d |  |  | 待对照 |
| 2468 | `codec.test.mjs:11` | test | decodeBase64 UTF-8 中文 — multibyte utf8 |  |  | 待对照 |
| 2469 | `codec.test.mjs:13` | test | assert chinese — 576O5Zu9 → 美国 |  |  | 待对照 |
| 2470 | `codec.test.mjs:16` | test | isProbablyBase64 — positive and negative cases |  |  | 待对照 |
| 2471 | `codec.test.mjs:17` | test | assert base64 true — aGVsbG8gd29ybGQ= true |  |  | 待对照 |
| 2472 | `codec.test.mjs:18` | test | assert yaml false — contains ':' space newline |  |  | 待对照 |
| 2473 | `codec.test.mjs:19` | test | assert uri false — ss://abc false |  |  | 待对照 |
| 2474 | `codec.test.mjs:22` | test | parseUri 基本 — vless uri with userinfo, query, chinese fragment |  |  | 待对照 |
| 2475 | `codec.test.mjs:23` | constant | u — parseUri(vless://uuid@a.com:443?type=ws&sni=b.com#美国-01) |  |  | 待对照 |
| 2476 | `codec.test.mjs:24` | test | assert scheme — vless |  |  | 待对照 |
| 2477 | `codec.test.mjs:25` | test | assert userinfo — uuid |  |  | 待对照 |
| 2478 | `codec.test.mjs:26` | test | assert host — a.com |  |  | 待对照 |
| 2479 | `codec.test.mjs:27` | test | assert port — 443 |  |  | 待对照 |
| 2480 | `codec.test.mjs:28` | test | assert query type — ws |  |  | 待对照 |
| 2481 | `codec.test.mjs:29` | test | assert fragment — 美国-01 |  |  | 待对照 |
| 2482 | `codec.test.mjs:32` | test | parseUri IPv6 主机剥括号 — bracketed host |  |  | 待对照 |
| 2483 | `codec.test.mjs:33` | constant | u — parseUri(trojan://pw@[2001:db8::1]:8443#x) |  |  | 待对照 |
| 2484 | `codec.test.mjs:34` | test | assert ipv6 host — 2001:db8::1 without brackets |  |  | 待对照 |
| 2485 | `codec.test.mjs:35` | test | assert ipv6 port — 8443 |  |  | 待对照 |
| 2486 | `codec.test.mjs:38` | test | parseUri userinfo 带冒号（tuic uuid:password） — colon preserved |  |  | 待对照 |
| 2487 | `codec.test.mjs:39` | constant | u — parseUri(tuic://uuid-x:pass-y@h.com:443?alpn=h3#t) |  |  | 待对照 |
| 2488 | `codec.test.mjs:40` | test | assert userinfo colon — uuid-x:pass-y |  |  | 待对照 |
| 2489 | `config.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 2490 | `config.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 2491 | `config.test.mjs:3` | import | FLIP_FALLBACK_TAG, andRule, flipFlagTag — from ./flip.mjs |  |  | 待对照 |
| 2492 | `config.test.mjs:4` | import | buildConfig, buildConfigDetailed — from ./config.mjs |  |  | 待对照 |
| 2493 | `config.test.mjs:5` | import | createNode — from ./node-model.mjs |  |  | 待对照 |
| 2494 | `config.test.mjs:6` | import | cidrContains — from ../system/local-subnets.mjs |  |  | 待对照 |
| 2495 | `config.test.mjs:7` | import | fakeIpCachePath — from ./dns.mjs |  |  | 待对照 |
| 2496 | `config.test.mjs:8` | import | noDomainGuard, splitNoDomainGuard — from ./routing-model.mjs |  |  | 待对照 |
| 2497 | `config.test.mjs:10` | constant | nodes — [美国-01 shadowsocks a.com:8388, WG-01 wireguard wg.com:51820] |  |  | 待对照 |
| 2498 | `config.test.mjs:11` | field | node 美国-01 — createNode shadowsocks fields method/password source clash |  |  | 待对照 |
| 2499 | `config.test.mjs:12` | field | node WG-01 — createNode wireguard keys local_address 10.0.0.2/32 |  |  | 待对照 |
| 2500 | `config.test.mjs:14` | constant | regionGroups — [{name:美国,type:urltest,nodeTags:[美国-01]}] |  |  | 待对照 |
| 2501 | `config.test.mjs:15` | constant | profile — base profile for most cases |  |  | 待对照 |
| 2502 | `config.test.mjs:16` | default | profile.ipv6 — true |  |  | 待对照 |
| 2503 | `config.test.mjs:17` | field | profile.dns — split direct 223.5.5.5 proxy 1.1.1.1 |  |  | 待对照 |
| 2504 | `config.test.mjs:18` | field | profile.routing — proxyTag PROXY categories [] directRulesets geosite-cn adBlock false fallback PROXY |  |  | 待对照 |
| 2505 | `config.test.mjs:19` | field | profile.rulesetDir — /data/rulesets |  |  | 待对照 |
| 2506 | `config.test.mjs:20` | field | profile.clashApiSecret — s3cr3t |  |  | 待对照 |
| 2507 | `config.test.mjs:23` | test | buildConfig 顶层结构 — log/inbounds/experimental/outbounds baseline |  |  | 待对照 |
| 2508 | `config.test.mjs:24` | export | buildConfig — nodes/regionGroups/profile |  |  | 待对照 |
| 2509 | `config.test.mjs:25` | test | assert log.level — warn |  |  | 待对照 |
| 2510 | `config.test.mjs:26` | test | assert inbound[0].type — tun |  |  | 待对照 |
| 2511 | `config.test.mjs:27` | test | assert tun address count — 2 (v4+v6) |  |  | 待对照 |
| 2512 | `config.test.mjs:28` | test | assert clash api controller — 127.0.0.1:9095 |  |  | 待对照 |
| 2513 | `config.test.mjs:29` | test | assert clash api secret — s3cr3t |  |  | 待对照 |
| 2514 | `config.test.mjs:31` | test | assert wireguard endpoint — WG-01 in endpoints |  |  | 待对照 |
| 2515 | `config.test.mjs:32` | test | assert no wireguard outbound — WG-01 absent from outbounds |  |  | 待对照 |
| 2516 | `config.test.mjs:34` | test | assert builtin direct — tag 直连 type direct |  |  | 待对照 |
| 2517 | `config.test.mjs:35` | test | assert fallback selector — tag 其他 type selector |  |  | 待对照 |
| 2518 | `config.test.mjs:36` | test | assert retired tags absent — no PROXY or 美国 outbound |  |  | 待对照 |
| 2519 | `config.test.mjs:37` | test | assert node outbound — 美国-01 shadowsocks |  |  | 待对照 |
| 2520 | `config.test.mjs:40` | test | ipv6 关:tun address 仅 v4 — single stack |  |  | 待对照 |
| 2521 | `config.test.mjs:41` | export | buildConfig — profile.ipv6 false |  |  | 待对照 |
| 2522 | `config.test.mjs:42` | test | assert address count 1 — v4 only |  |  | 待对照 |
| 2523 | `config.test.mjs:43` | test | assert dns strategy — ipv4_only |  |  | 待对照 |
| 2524 | `config.test.mjs:46` | test | 兜底改名后 route.final、DNS 和 selector 同名（GitHub #46） — fallbackName consistency |  |  | 待对照 |
| 2525 | `config.test.mjs:47` | branch | for fallbackName — [漏网之鱼, Fallback] |  |  | 待对照 |
| 2526 | `config.test.mjs:48` | export | buildConfig — routing fallbackName + fallbackDefault direct |  |  | 待对照 |
| 2527 | `config.test.mjs:52` | constant | fallback — outbound named fallbackName |  |  | 待对照 |
| 2528 | `config.test.mjs:53` | test | assert fallback selector — type selector |  |  | 待对照 |
| 2529 | `config.test.mjs:54` | test | assert route.final — equals fallbackName |  |  | 待对照 |
| 2530 | `config.test.mjs:55` | test | assert dns-proxy detour — equals fallbackName |  |  | 待对照 |
| 2531 | `config.test.mjs:56` | test | assert no 其他 — no 其他 outbound |  |  | 待对照 |
| 2532 | `config.test.mjs:60` | test | 每条策略生成一个同名 selector — members follow outbound tab choices |  |  | 待对照 |
| 2533 | `config.test.mjs:61` | export | buildConfig — userGroups + policy p1 谷歌 |  |  | 待对照 |
| 2534 | `config.test.mjs:64` | field | userGroups — 香港-自动 urltest dynamic |  |  | 待对照 |
| 2535 | `config.test.mjs:69` | field | routing.regionMode — CN |  |  | 待对照 |
| 2536 | `config.test.mjs:70` | field | routing.policies — p1 谷歌 rulesets geosite-google default 香港-自动 |  |  | 待对照 |
| 2537 | `config.test.mjs:74` | field | sel — outbound 谷歌 |  |  | 待对照 |
| 2538 | `config.test.mjs:75` | test | assert selector object — selector, outbounds 直连/香港-自动/拒绝, default 香港-自动 |  |  | 待对照 |
| 2539 | `config.test.mjs:82` | test | assert block outbound — 拒绝 type block present |  |  | 待对照 |
| 2540 | `config.test.mjs:83` | field | rule — route rule outbound 谷歌 |  |  | 待对照 |
| 2541 | `config.test.mjs:84` | test | assert rule_set — [geosite-google] |  |  | 待对照 |
| 2542 | `config.test.mjs:87` | test | 站点集 default 不在成员表时落第一个成员 — invalid default fallback |  |  | 待对照 |
| 2543 | `config.test.mjs:88` | export | buildConfig — default 并不存在的组 |  |  | 待对照 |
| 2544 | `config.test.mjs:95` | field | policies[0].default — 并不存在的组 |  |  | 待对照 |
| 2545 | `config.test.mjs:99` | field | sel — outbound 谷歌 |  |  | 待对照 |
| 2546 | `config.test.mjs:100` | test | assert default — sel.outbounds[0] |  |  | 待对照 |
| 2547 | `config.test.mjs:103` | test | 停用拒绝:不生成 block 出站 — builtin-block disabled |  |  | 待对照 |
| 2548 | `config.test.mjs:107` | field | userGroups — builtin-block 拒绝 enabled false |  |  | 待对照 |
| 2549 | `config.test.mjs:112` | field | policies — p1 谷歌 rulesets geosite-google |  |  | 待对照 |
| 2550 | `config.test.mjs:116` | test | assert no block — no type block outbound |  |  | 待对照 |
| 2551 | `config.test.mjs:117` | test | assert selector members — [直连] |  |  | 待对照 |
| 2552 | `config.test.mjs:120` | test | 内置直连改名后规则和空组占位跟着新名字 — builtin-direct rename |  |  | 待对照 |
| 2553 | `config.test.mjs:124` | field | userGroups — builtin-direct 国内直出 + 空组 selector |  |  | 待对照 |
| 2554 | `config.test.mjs:126` | field | 空组 — selector static members [] |  |  | 待对照 |
| 2555 | `config.test.mjs:128` | field | profile.routing — policies [] |  |  | 待对照 |
| 2556 | `config.test.mjs:130` | test | assert renamed direct — type direct tag 国内直出 |  |  | 待对照 |
| 2557 | `config.test.mjs:131` | test | assert old name gone — no tag direct |  |  | 待对照 |
| 2558 | `config.test.mjs:132` | test | assert private rule — ip_is_private true outbound 国内直出 |  |  | 待对照 |
| 2559 | `config.test.mjs:133` | test | assert empty group members — [国内直出] |  |  | 待对照 |
| 2560 | `config.test.mjs:136` | test | tun:私网/链路本地/组播排除,UDP 60s — route_exclude_address |  |  | 待对照 |
| 2561 | `config.test.mjs:137` | export | buildConfig — ipv6 false c4 |  |  | 待对照 |
| 2562 | `config.test.mjs:138` | field | ex4 — inbounds[0].route_exclude_address |  |  | 待对照 |
| 2563 | `config.test.mjs:139` | branch | for private prefixes — 10/8,100.64/10,169.254/16,192.168/16,224/4 included |  |  | 待对照 |
| 2564 | `config.test.mjs:141` | test | assert 172.16.0.0/12 not excluded — tun subnet carved out |  |  | 待对照 |
| 2565 | `config.test.mjs:142` | test | assert carved halves — 172.16.0.0/15 and 172.19.0.4/30 present |  |  | 待对照 |
| 2566 | `config.test.mjs:143` | test | assert udp_timeout — 60s |  |  | 待对照 |
| 2567 | `config.test.mjs:144` | export | buildConfig — ipv6 true c6 |  |  | 待对照 |
| 2568 | `config.test.mjs:145` | field | ex6 — route_exclude_address |  |  | 待对照 |
| 2569 | `config.test.mjs:146` | test | assert fc00::/7 carved — absent |  |  | 待对照 |
| 2570 | `config.test.mjs:147` | test | assert fe80::/10 present — link local excluded |  |  | 待对照 |
| 2571 | `config.test.mjs:148` | import | cidrContains — dynamic import ../system/local-subnets.mjs |  |  | 待对照 |
| 2572 | `config.test.mjs:149` | test | assert tun v6 subnet not excluded — fdfe:dcba:9876::2 not covered |  |  | 待对照 |
| 2573 | `config.test.mjs:150` | test | assert other v6 private excluded — fd00::1 covered |  |  | 待对照 |
| 2574 | `config.test.mjs:153` | test | 本机接口网段从排除表挖出（auto_redirect） — LAN DNS still hijacked |  |  | 待对照 |
| 2575 | `config.test.mjs:154` | import | cidrContains — dynamic import |  |  | 待对照 |
| 2576 | `config.test.mjs:156` | export | buildConfig — tun autoRedirect true, localSubnets 192.168.3/24 172.17/16 172.19/30 |  |  | 待对照 |
| 2577 | `config.test.mjs:157` | field | ex — route_exclude_address |  |  | 待对照 |
| 2578 | `config.test.mjs:158` | test | assert LAN not excluded — 192.168.3.1 |  |  | 待对照 |
| 2579 | `config.test.mjs:159` | test | assert tun gateway not excluded — 172.19.0.2 |  |  | 待对照 |
| 2580 | `config.test.mjs:160` | test | assert other private excluded — 10.0.0.9 |  |  | 待对照 |
| 2581 | `config.test.mjs:161` | test | assert same-/16 other excluded — 192.168.9.9 |  |  | 待对照 |
| 2582 | `config.test.mjs:164` | test | 没有 auto_redirect 时本机网段整段排除 — avoid router packet drop / host lost |  |  | 待对照 |
| 2583 | `config.test.mjs:165` | import | cidrContains — dynamic import |  |  | 待对照 |
| 2584 | `config.test.mjs:166` | constant | subnets — 192.168.3/24 172.17/16 172.19/30 |  |  | 待对照 |
| 2585 | `config.test.mjs:167` | export | buildConfig — dns mode off, tun autoRedirect true |  |  | 待对照 |
| 2586 | `config.test.mjs:168` | test | assert auto_redirect undefined — off mode |  |  | 待对照 |
| 2587 | `config.test.mjs:169` | test | assert LAN excluded — 192.168.3.1 |  |  | 待对照 |
| 2588 | `config.test.mjs:170` | test | assert tun gateway carved — 172.19.0.2 not excluded |  |  | 待对照 |
| 2589 | `config.test.mjs:171` | export | buildConfig — tun autoRedirect false |  |  | 待对照 |
| 2590 | `config.test.mjs:172` | test | assert LAN excluded when redirect off — 192.168.3.1 |  |  | 待对照 |
| 2591 | `config.test.mjs:173` | export | buildConfig — tun autoRedirect true hijack |  |  | 待对照 |
| 2592 | `config.test.mjs:174` | test | assert auto_redirect true — set |  |  | 待对照 |
| 2593 | `config.test.mjs:175` | test | assert LAN carved — only with auto_redirect |  |  | 待对照 |
| 2594 | `config.test.mjs:178` | test | tun.autoRedirect 默认关闭,可开启 — default value |  |  | 待对照 |
| 2595 | `config.test.mjs:179` | export | buildConfig — default profile |  |  | 待对照 |
| 2596 | `config.test.mjs:180` | test | assert undefined by default — auto_redirect |  |  | 待对照 |
| 2597 | `config.test.mjs:181` | export | buildConfig — tun autoRedirect true |  |  | 待对照 |
| 2598 | `config.test.mjs:182` | test | assert enabled — auto_redirect true |  |  | 待对照 |
| 2599 | `config.test.mjs:185` | test | dns.mode=hijack 全局 hijack-dns;dns-in 三种模式都有 — default mode |  |  | 待对照 |
| 2600 | `config.test.mjs:186` | export | buildConfig — default profile |  |  | 待对照 |
| 2601 | `config.test.mjs:187` | test | assert global hijack — action hijack-dns protocol dns |  |  | 待对照 |
| 2602 | `config.test.mjs:188` | field | dnsIn — inbound tag dns-in |  |  | 待对照 |
| 2603 | `config.test.mjs:189` | test | assert dns-in object — type direct listen :: port 7853 |  |  | 待对照 |
| 2604 | `config.test.mjs:192` | test | dns.mode=off 只劫持 dns-in 自己 — no rewriting, no auto_redirect |  |  | 待对照 |
| 2605 | `config.test.mjs:193` | export | buildConfig — mode off with autoRedirect true |  |  | 待对照 |
| 2606 | `config.test.mjs:194` | constant | hijacks — route rules action hijack-dns |  |  | 待对照 |
| 2607 | `config.test.mjs:195` | test | assert only inbound hijack — inbound dns-in only |  |  | 待对照 |
| 2608 | `config.test.mjs:196` | test | assert dns-in listen — 0.0.0.0 or :: |  |  | 待对照 |
| 2609 | `config.test.mjs:197` | test | assert auto_redirect undefined — off mode suppresses |  |  | 待对照 |
| 2610 | `config.test.mjs:198` | test | assert auto_route true — still true |  |  | 待对照 |
| 2611 | `config.test.mjs:199` | test | assert no dnsmasq outbound — hijack/off mode |  |  | 待对照 |
| 2612 | `config.test.mjs:202` | test | dns.mode=dnsmasq:hijack 仅限 dns-in,DNS 入站 7853 — no self loop |  |  | 待对照 |
| 2613 | `config.test.mjs:203` | export | buildConfig — mode dnsmasq |  |  | 待对照 |
| 2614 | `config.test.mjs:204` | field | hijack — route rule action hijack-dns |  |  | 待对照 |
| 2615 | `config.test.mjs:205` | test | assert hijack exists — present |  |  | 待对照 |
| 2616 | `config.test.mjs:206` | test | assert hijack inbound — [dns-in] |  |  | 待对照 |
| 2617 | `config.test.mjs:207` | test | assert no protocol — no global protocol dns |  |  | 待对照 |
| 2618 | `config.test.mjs:208` | field | dnsIn — inbound type direct |  |  | 待对照 |
| 2619 | `config.test.mjs:209` | test | assert listen — 0.0.0.0 or :: |  |  | 待对照 |
| 2620 | `config.test.mjs:210` | test | assert listen_port — 7853 |  |  | 待对照 |
| 2621 | `config.test.mjs:213` | test | directForNodes 默认开 — node/subscription hosts to direct rules |  |  | 待对照 |
| 2622 | `config.test.mjs:214` | import | collectDirectHosts — dynamic import ./direct-hosts.mjs |  |  | 待对照 |
| 2623 | `config.test.mjs:215` | field | hosts — collectDirectHosts(nodes domain/IP, subscriptions) |  |  | 待对照 |
| 2624 | `config.test.mjs:219` | test | assert hosts — domains node+sub example.com, cidrs 5.6.7.8/32 |  |  | 待对照 |
| 2625 | `config.test.mjs:222` | test | 订阅多地址时每个主机名都直连 — urls array plus legacy url |  |  | 待对照 |
| 2626 | `config.test.mjs:223` | import | collectDirectHosts — dynamic import |  |  | 待对照 |
| 2627 | `config.test.mjs:224` | field | hosts — collectDirectHosts([], subs with urls) |  |  | 待对照 |
| 2628 | `config.test.mjs:228` | test | assert domains — a,b,old example.com |  |  | 待对照 |
| 2629 | `config.test.mjs:231` | test | directHostCidrs 并进直连规则集,配置只引用两份规则集 — dedupe, no IP in rules, switch off removes |  |  | 待对照 |
| 2630 | `config.test.mjs:232` | export | buildConfigDetailed — directHostCidrs with duplicates + v6 |  |  | 待对照 |
| 2631 | `config.test.mjs:233` | field | rule — route rule outbound 直连 with rule_set obnode-direct |  |  | 待对照 |
| 2632 | `config.test.mjs:234` | test | assert rule — rule_set obnode-direct + obnode-direct-ip, outbound 直连 |  |  | 待对照 |
| 2633 | `config.test.mjs:235` | test | assert IP not inlined — 38.47.107.167 absent from rules JSON |  |  | 待对照 |
| 2634 | `config.test.mjs:236` | test | assert rule_set entries — obnode-direct.json and obnode-direct-ip.json format source |  |  | 待对照 |
| 2635 | `config.test.mjs:240` | test | assert DNS bypass by domain set — rule_set obnode-direct server dns-direct |  |  | 待对照 |
| 2636 | `config.test.mjs:241` | test | assert directHosts.cidrs — includes 38.47.107.167/32 |  |  | 待对照 |
| 2637 | `config.test.mjs:242` | test | assert dedupe — only one entry |  |  | 待对照 |
| 2638 | `config.test.mjs:243` | export | buildConfigDetailed — directForNodes false |  |  | 待对照 |
| 2639 | `config.test.mjs:244` | test | assert directHosts null — switch off |  |  | 待对照 |
| 2640 | `config.test.mjs:245` | test | assert no obnode-direct — config JSON clean |  |  | 待对照 |
| 2641 | `config.test.mjs:247` | export | buildConfig — inlineDirectHosts true |  |  | 待对照 |
| 2642 | `config.test.mjs:248` | field | inlineRule — route rule 直连 with domain list |  |  | 待对照 |
| 2643 | `config.test.mjs:249` | test | assert inline ip_cidr — includes 38.47.107.167/32 |  |  | 待对照 |
| 2644 | `config.test.mjs:250` | test | assert no rule set ref — no obnode-direct |  |  | 待对照 |
| 2645 | `config.test.mjs:253` | test | aligned 内联写法条数和部署一致 — empty placeholder rule |  |  | 待对照 |
| 2646 | `config.test.mjs:254` | constant | empty — profile with directForNodes true |  |  | 待对照 |
| 2647 | `config.test.mjs:255` | constant | deployed — buildConfig nodes [] regionGroups [] |  |  | 待对照 |
| 2648 | `config.test.mjs:256` | constant | aligned — inlineDirectHosts aligned |  |  | 待对照 |
| 2649 | `config.test.mjs:257` | test | assert route rule count — aligned equals deployed |  |  | 待对照 |
| 2650 | `config.test.mjs:258` | test | assert dns rule count — aligned equals deployed |  |  | 待对照 |
| 2651 | `config.test.mjs:259` | test | assert placeholder domain — obnode-direct.invalid present |  |  | 待对照 |
| 2652 | `config.test.mjs:260` | constant | phone — inlineDirectHosts true |  |  | 待对照 |
| 2653 | `config.test.mjs:261` | test | assert phone clean — no obnode-direct |  |  | 待对照 |
| 2654 | `config.test.mjs:264` | test | 节点站点直连不收 Cloudflare 共享地址（#304） — CF nodes direct by domain only |  |  | 待对照 |
| 2655 | `config.test.mjs:265` | constant | cfNodes — nodes + 优选-01 server 104.18.32.47 |  |  | 待对照 |
| 2656 | `config.test.mjs:266` | export | buildConfigDetailed — directHostCidrs includes CF ranges |  |  | 待对照 |
| 2657 | `config.test.mjs:267` | test | assert normal IP kept — 38.47.107.167/32 included |  |  | 待对照 |
| 2658 | `config.test.mjs:268` | branch | for cf ranges — 104.18.32.47/32, 172.67.1.2/32, 2606:4700::6810:1/128 |  |  | 待对照 |
| 2659 | `config.test.mjs:269` | test | assert CF not in cidrs — not direct by IP |  |  | 待对照 |
| 2660 | `config.test.mjs:270` | test | assert CF not in bypass rules — absent from first-packet bypass |  |  | 待对照 |
| 2661 | `config.test.mjs:274` | test | 防回环:目标 tun 网段直接拒绝且排在 ip_is_private 前 — rule order |  |  | 待对照 |
| 2662 | `config.test.mjs:275` | export | buildConfig — default profile |  |  | 待对照 |
| 2663 | `config.test.mjs:276` | constant | i — index of ip_cidr reject rule |  |  | 待对照 |
| 2664 | `config.test.mjs:277` | constant | j — index of ip_is_private rule |  |  | 待对照 |
| 2665 | `config.test.mjs:278` | test | assert order — i and j found, i < j |  |  | 待对照 |
| 2666 | `config.test.mjs:279` | test | assert reject cidr — includes 172.19.0.0/30 |  |  | 待对照 |
| 2667 | `config.test.mjs:280` | export | buildConfig — ipv6 true |  |  | 待对照 |
| 2668 | `config.test.mjs:281` | field | r6 — reject rule |  |  | 待对照 |
| 2669 | `config.test.mjs:282` | test | assert v6 cidr — 172.19.0.0/30 + fdfe:dcba:9876::/126 |  |  | 待对照 |
| 2670 | `config.test.mjs:285` | test | dnsmasq 模式多一个绑定 lo 的直连出站 — dnsmasq outbound + override_address rule |  |  | 待对照 |
| 2671 | `config.test.mjs:286` | export | buildConfig — mode dnsmasq |  |  | 待对照 |
| 2672 | `config.test.mjs:287` | field | ob — outbound tag dnsmasq |  |  | 待对照 |
| 2673 | `config.test.mjs:288` | test | assert dnsmasq outbound — type direct bind_interface lo |  |  | 待对照 |
| 2674 | `config.test.mjs:289` | constant | back — index of rule override_address 127.0.0.1 |  |  | 待对照 |
| 2675 | `config.test.mjs:290` | constant | reject — index of ip_cidr reject |  |  | 待对照 |
| 2676 | `config.test.mjs:291` | test | assert order — back >= 0 and back < reject |  |  | 待对照 |
| 2677 | `config.test.mjs:292` | test | assert outbound — dnsmasq |  |  | 待对照 |
| 2678 | `config.test.mjs:293` | export | buildConfig — hijack default |  |  | 待对照 |
| 2679 | `config.test.mjs:294` | test | assert no dnsmasq outbound — hijack mode |  |  | 待对照 |
| 2680 | `config.test.mjs:295` | test | assert no override_address — hijack mode |  |  | 待对照 |
| 2681 | `config.test.mjs:298` | test | 出站 tag 撞名直接报错 — human error instead of kernel duplicate tag FATAL |  |  | 待对照 |
| 2682 | `config.test.mjs:300` | constant | twin — second node tagged 美国-01 |  |  | 待对照 |
| 2683 | `config.test.mjs:301` | test | assert throws duplicate node — match 出站名称重复 美国-01 |  |  | 待对照 |
| 2684 | `config.test.mjs:302` | constant | policyClash — policy named 美国-01 |  |  | 待对照 |
| 2685 | `config.test.mjs:303` | test | assert throws policy clash — same error message |  |  | 待对照 |
| 2686 | `config.test.mjs:306` | test | dns-in 监听地址随 ipv6 双栈/单栈 — :: vs 0.0.0.0 |  |  | 待对照 |
| 2687 | `config.test.mjs:307` | field | on — ipv6 true dns-in |  |  | 待对照 |
| 2688 | `config.test.mjs:308` | field | off — ipv6 false dns-in |  |  | 待对照 |
| 2689 | `config.test.mjs:309` | test | assert dual stack — :: |  |  | 待对照 |
| 2690 | `config.test.mjs:310` | test | assert v4 only — 0.0.0.0 |  |  | 待对照 |
| 2691 | `config.test.mjs:313` | test | DNS 规则不引用含 IP 的规则集 — geoip and -ip tags never in DNS rules |  |  | 待对照 |
| 2692 | `config.test.mjs:314` | constant | tag — fnv1a hash tag for rule url list |  |  | 待对照 |
| 2693 | `config.test.mjs:315` | export | buildConfig — ruleLists tag domain+ip, policies p1/p2/p3 |  |  | 待对照 |
| 2694 | `config.test.mjs:319` | field | ruleLists — {[tag]:{domain:true,ip:true}} |  |  | 待对照 |
| 2695 | `config.test.mjs:326` | field | policy p1 Netflix — rulesets geosite-netflix + geoip-netflix |  |  | 待对照 |
| 2696 | `config.test.mjs:327` | field | policy p2 Speed — ruleUrls [https://x.test/Check.list] |  |  | 待对照 |
| 2697 | `config.test.mjs:328` | field | policy p3 国内 — rulesets geosite-cn + geoip-cn default 直连 |  |  | 待对照 |
| 2698 | `config.test.mjs:334` | function | tagsOf — recursive collect rule_set incl logical children |  |  | 待对照 |
| 2699 | `config.test.mjs:335` | constant | dnsTags — all dns rule tags except obflip- |  |  | 待对照 |
| 2700 | `config.test.mjs:336` | test | assert dnsTags nonempty — length > 0 |  |  | 待对照 |
| 2701 | `config.test.mjs:337` | test | assert dnsTags no IP sets — no geoip- prefix or -ip suffix |  |  | 待对照 |
| 2702 | `config.test.mjs:339` | function | partsOf — rules by outbound to [rule_set, noDomain] |  |  | 待对照 |
| 2703 | `config.test.mjs:340` | test | assert Netflix parts — geosite (false) + geoip (true) |  |  | 待对照 |
| 2704 | `config.test.mjs:341` | test | assert Speed parts — [tag] false + [tag-ip] true |  |  | 待对照 |
| 2705 | `config.test.mjs:342` | test | assert 国内 dns-direct — only [geosite-cn] |  |  | 待对照 |
| 2706 | `config.test.mjs:346` | constant | subnets — [192.168.1.0/24] first-layer section |  |  | 待对照 |
| 2707 | `config.test.mjs:347` | constant | firstLayerGroups — 香港-自动 urltest dynamic |  |  | 待对照 |
| 2708 | `config.test.mjs:348` | function | firstLayerProfile(over) — dnsmasq + autoRedirect + 国内 policy, spread over |  |  | 待对照 |
| 2709 | `config.test.mjs:350` | default | firstLayerProfile.ipv6 — true |  |  | 待对照 |
| 2710 | `config.test.mjs:351` | default | firstLayerProfile.dns — split dnsmasq direct 223.5.5.5 proxy 1.1.1.1 |  |  | 待对照 |
| 2711 | `config.test.mjs:352` | default | firstLayerProfile.tun — autoRedirect true |  |  | 待对照 |
| 2712 | `config.test.mjs:353` | default | firstLayerProfile.routing — fallbackDefault direct, one 国内 policy |  |  | 待对照 |
| 2713 | `config.test.mjs:357` | test | 前置自定义分流送节点的私网段要从排除表挖出（审核 B5） — custom ipCidr rules |  |  | 待对照 |
| 2714 | `config.test.mjs:358` | export | buildConfig — custom 10.77/16 and fd77::/48 to node; 10.88 direct; 10.99 missing outbound |  |  | 待对照 |
| 2715 | `config.test.mjs:367` | field | ex — route_exclude_address |  |  | 待对照 |
| 2716 | `config.test.mjs:368` | test | assert 10.77 carved — not excluded |  |  | 待对照 |
| 2717 | `config.test.mjs:369` | test | assert fd77 carved — not excluded |  |  | 待对照 |
| 2718 | `config.test.mjs:370` | test | assert direct private kept — 10.88 excluded |  |  | 待对照 |
| 2719 | `config.test.mjs:371` | test | assert missing outbound kept — 10.99 excluded |  |  | 待对照 |
| 2720 | `config.test.mjs:372` | test | assert other 10/8 kept — 10.1.0.1 excluded |  |  | 待对照 |
| 2721 | `config.test.mjs:374` | test | assert IP row guarded — noDomain + ip_cidr 10.77 + outbound |  |  | 待对照 |
| 2722 | `config.test.mjs:377` | test | dnsmasq 模式不再挖本机网段（审核 A2） — hijack still carves |  |  | 待对照 |
| 2723 | `config.test.mjs:378` | export | buildConfig — firstLayerProfile dnsmasq |  |  | 待对照 |
| 2724 | `config.test.mjs:379` | test | assert auto_redirect — true |  |  | 待对照 |
| 2725 | `config.test.mjs:380` | test | assert LAN excluded — 192.168.1.1 |  |  | 待对照 |
| 2726 | `config.test.mjs:381` | export | buildConfig — mode hijack |  |  | 待对照 |
| 2727 | `config.test.mjs:382` | test | assert LAN carved in hijack — 192.168.1.1 not excluded |  |  | 待对照 |
| 2728 | `config.test.mjs:384` | branch | for both configs — tun subnet 172.19.0.2 carved in both modes |  |  | 待对照 |
| 2729 | `config.test.mjs:387` | test | 原生旁路·nft:静态候选表,配置不随类别变 — dynamic bypass set per geoip |  |  | 待对照 |
| 2730 | `config.test.mjs:388` | function | build(over,selections) — buildConfig with first-layer profile |  |  | 待对照 |
| 2731 | `config.test.mjs:389` | constant | variants — 4 variants: default, custom rule, clientRoute, selection flip |  |  | 待对照 |
| 2732 | `config.test.mjs:395` | branch | for variants — same static sets across variants |  |  | 待对照 |
| 2733 | `config.test.mjs:396` | test | assert route_exclude_address_set — [obflip-byp-geoip-cn] |  |  | 待对照 |
| 2734 | `config.test.mjs:397` | field | entry — rule_set obflip-byp-geoip-cn |  |  | 待对照 |
| 2735 | `config.test.mjs:398` | test | assert format binary — binary |  |  | 待对照 |
| 2736 | `config.test.mjs:399` | test | assert path — /flip/obflip-byp-geoip-cn.srs |  |  | 待对照 |
| 2737 | `config.test.mjs:400` | test | assert original set — geoip-cn still registered |  |  | 待对照 |
| 2738 | `config.test.mjs:401` | test | assert 国内 rules — [geosite-cn] and [geoip-cn] |  |  | 待对照 |
| 2739 | `config.test.mjs:403` | test | assert route_address_set — obflip-need-all/fakeip/cidr/geoip-cn |  |  | 待对照 |
| 2740 | `config.test.mjs:404` | branch | for route_address_set — each need set registered as local binary srs |  |  | 待对照 |
| 2741 | `config.test.mjs:406` | test | assert need set entry — type local format binary path /flip/tag.srs |  |  | 待对照 |
| 2742 | `config.test.mjs:411` | test | 原生旁路·纯 tun:静态写法,条件不满足不写（审核 A1） — route_exclude_address_set geoip-cn |  |  | 待对照 |
| 2743 | `config.test.mjs:412` | function | pure(over) — firstLayerProfile with autoRedirect false |  |  | 待对照 |
| 2744 | `config.test.mjs:413` | function | build(prof,selections) — buildConfig with profile |  |  | 待对照 |
| 2745 | `config.test.mjs:414` | field | on — build(pure()) |  |  | 待对照 |
| 2746 | `config.test.mjs:415` | test | assert exclude set — [geoip-cn] |  |  | 待对照 |
| 2747 | `config.test.mjs:416` | test | assert no whitelist side — route_address_set undefined |  |  | 待对照 |
| 2748 | `config.test.mjs:417` | test | assert geoip-cn registered — rule_set present |  |  | 待对照 |
| 2749 | `config.test.mjs:418` | test | assert no obflip-byp — pure tun builds no dynamic set |  |  | 待对照 |
| 2750 | `config.test.mjs:420` | test | assert custom rule suppresses — undefined |  |  | 待对照 |
| 2751 | `config.test.mjs:422` | test | assert proxy client route suppresses — undefined |  |  | 待对照 |
| 2752 | `config.test.mjs:423` | test | assert direct client route allowed — [geoip-cn] |  |  | 待对照 |
| 2753 | `config.test.mjs:425` | test | assert selection flip suppresses — undefined |  |  | 待对照 |
| 2754 | `config.test.mjs:429` | test | 纯 tun + 裁剪集合:裁剪的引用 obflip-byp 文件（GitHub #225） — trimmed vs whole |  |  | 待对照 |
| 2755 | `config.test.mjs:430` | constant | pure — firstLayerProfile autoRedirect false |  |  | 待对照 |
| 2756 | `config.test.mjs:431` | function | build(nativeBypass) — buildConfig with nativeBypass |  |  | 待对照 |
| 2757 | `config.test.mjs:432` | constant | trimmed — nativeBypass trimmed geoip-cn cidrs 1.0.1.0/24 |  |  | 待对照 |
| 2758 | `config.test.mjs:433` | test | assert trimmed set — [obflip-byp-geoip-cn] |  |  | 待对照 |
| 2759 | `config.test.mjs:434` | field | entry — rule_set obflip-byp-geoip-cn |  |  | 待对照 |
| 2760 | `config.test.mjs:435` | test | assert entry local binary — path /flip/obflip-byp-geoip-cn.srs |  |  | 待对照 |
| 2761 | `config.test.mjs:436` | test | assert no whitelist — route_address_set undefined |  |  | 待对照 |
| 2762 | `config.test.mjs:437` | constant | whole — nativeBypass trimmed {} untrimmed |  |  | 待对照 |
| 2763 | `config.test.mjs:438` | test | assert whole set — [geoip-cn] direct reference |  |  | 待对照 |
| 2764 | `config.test.mjs:439` | test | assert no obflip-byp entry — absent |  |  | 待对照 |
| 2765 | `config.test.mjs:442` | test | 例外挖洞不挖本机网段/tun/回环/链路本地（复审 R6a） — 10/8 to node keeps LAN 10.0.0.0/24 |  |  | 待对照 |
| 2766 | `config.test.mjs:443` | branch | for autoRedirect — [false,true] |  |  | 待对照 |
| 2767 | `config.test.mjs:444` | export | buildConfig — localSubnets 10.0.0.0/24 custom 10.0.0.0/8 to node |  |  | 待对照 |
| 2768 | `config.test.mjs:448` | field | ex — route_exclude_address |  |  | 待对照 |
| 2769 | `config.test.mjs:449` | test | assert LAN terminal excluded — 10.0.0.209 |  |  | 待对照 |
| 2770 | `config.test.mjs:450` | test | assert tun carved — 172.19.0.2 not excluded |  |  | 待对照 |
| 2771 | `config.test.mjs:451` | test | assert 10.77 carved — not excluded |  |  | 待对照 |
| 2772 | `config.test.mjs:452` | test | assert rule exists — ip_cidr 10.0.0.0/8 |  |  | 待对照 |
| 2773 | `config.test.mjs:456` | test | 例外规则比排除段大也要挖（复审 R6b） — 10.0.0.0/7 overlaps 10/8 |  |  | 待对照 |
| 2774 | `config.test.mjs:457` | export | buildConfig — custom 10.0.0.0/7 to node, localSubnets 192.168.3/24 |  |  | 待对照 |
| 2775 | `config.test.mjs:461` | field | ex — route_exclude_address |  |  | 待对照 |
| 2776 | `config.test.mjs:462` | test | assert 10.77 carved — not excluded |  |  | 待对照 |
| 2777 | `config.test.mjs:463` | test | assert LAN excluded — 192.168.3.9 |  |  | 待对照 |
| 2778 | `config.test.mjs:464` | test | assert other private excluded — 172.20.0.1 |  |  | 待对照 |
| 2779 | `config.test.mjs:467` | test | FakeIP 原型:cache_file + v6 占位段挖出 + 部署结论优先 — store_fakeip, fc00::/18 carving, nativeBypass given |  |  | 待对照 |
| 2780 | `config.test.mjs:468` | export | buildConfig — fakeIpForProxy true |  |  | 待对照 |
| 2781 | `config.test.mjs:469` | test | assert store_fakeip — true |  |  | 待对照 |
| 2782 | `config.test.mjs:470` | test | assert fakeip server — dns.servers has type fakeip |  |  | 待对照 |
| 2783 | `config.test.mjs:471` | field | ex6 — route_exclude_address |  |  | 待对照 |
| 2784 | `config.test.mjs:472` | test | assert 198.19 inside tun — 198.19.0.1 not excluded |  |  | 待对照 |
| 2785 | `config.test.mjs:473` | test | assert fc00::1 carved — not excluded |  |  | 待对照 |
| 2786 | `config.test.mjs:474` | test | assert fd00::1 excluded — rest of fc00::/7 remains |  |  | 待对照 |
| 2787 | `config.test.mjs:475` | export | buildConfig — fakeip off |  |  | 待对照 |
| 2788 | `config.test.mjs:476` | test | assert store_fakeip false — default |  |  | 待对照 |
| 2789 | `config.test.mjs:477` | test | assert fc00::1 excluded — no carving |  |  | 待对照 |
| 2790 | `config.test.mjs:480` | export | buildConfig — nativeBypass sets geoip-cn,geoip-hk, pure tun |  |  | 待对照 |
| 2791 | `config.test.mjs:481` | test | assert given sets — [geoip-cn, geoip-hk] |  |  | 待对照 |
| 2792 | `config.test.mjs:482` | export | buildConfig — nativeBypass disabled |  |  | 待对照 |
| 2793 | `config.test.mjs:483` | test | assert undefined — empty sets do not write field |  |  | 待对照 |
| 2794 | `config.test.mjs:486` | test | FakeIP 换池使用独立缓存并保留手动选择 — cache path switch |  |  | 待对照 |
| 2795 | `config.test.mjs:487` | constant | args — nodes [], cacheFilePath /tmp/custom-cache.db, fakeIpForProxy true, selections 其他 to 拒绝 |  |  | 待对照 |
| 2796 | `config.test.mjs:488` | field | on — buildConfig(args) |  |  | 待对照 |
| 2797 | `config.test.mjs:489` | test | assert cache path — fakeIpCachePath(args.cacheFilePath) |  |  | 待对照 |
| 2798 | `config.test.mjs:490` | test | assert path marker — /198_19_0_0_16/ |  |  | 待对照 |
| 2799 | `config.test.mjs:491` | test | assert path differs — not equal raw path |  |  | 待对照 |
| 2800 | `config.test.mjs:492` | test | assert selection kept — 其他 default 拒绝 |  |  | 待对照 |
| 2801 | `config.test.mjs:493` | field | invalid — selection to deleted node |  |  | 待对照 |
| 2802 | `config.test.mjs:494` | test | assert invalid falls back — 直连 |  |  | 待对照 |
| 2803 | `config.test.mjs:495` | field | off — fakeIpForProxy false |  |  | 待对照 |
| 2804 | `config.test.mjs:496` | test | assert plain cache path — equals args.cacheFilePath |  |  | 待对照 |
| 2805 | `config.test.mjs:499` | test | IPv6 分层:ipv6Proxy=ipv4 时站点集前恒定 v6 拒绝,DNS 代理支只解析 A — independent of selection |  |  | 待对照 |
| 2806 | `config.test.mjs:500` | function | p(over) — firstLayerProfile ipv6 true ipv6Proxy ipv4 with Google/国内 policies |  |  | 待对照 |
| 2807 | `config.test.mjs:502` | field | policies — Google 香港-自动, 国内 direct |  |  | 待对照 |
| 2808 | `config.test.mjs:508` | constant | G — flipFlagTag({id:'g'}) |  |  | 待对照 |
| 2809 | `config.test.mjs:509` | constant | CN — flipFlagTag({id:'cn'}) |  |  | 待对照 |
| 2810 | `config.test.mjs:510` | constant | split — buildConfig profile p() |  |  | 待对照 |
| 2811 | `config.test.mjs:511` | constant | g — index of Google outbound rule |  |  | 待对照 |
| 2812 | `config.test.mjs:512` | test | assert v6 reject before Google — andRule geosite-google + flag + ip_version 6 reject |  |  | 待对照 |
| 2813 | `config.test.mjs:514` | test | assert IP pair — v6 reject with noDomain guard then Google outbound |  |  | 待对照 |
| 2814 | `config.test.mjs:519` | constant | cn — index of 国内 rule |  |  | 待对照 |
| 2815 | `config.test.mjs:520` | test | assert 国内 v6 reject — own CN flag |  |  | 待对照 |
| 2816 | `config.test.mjs:521` | test | assert fallback v6 reject — last rule FLIP_FALLBACK_TAG + ip_version 6 |  |  | 待对照 |
| 2817 | `config.test.mjs:522` | test | assert no bare v6 reject — no rule with ip_version 6 without flag |  |  | 待对照 |
| 2818 | `config.test.mjs:523` | constant | gi — dns-proxy rule index for Google |  |  | 待对照 |
| 2819 | `config.test.mjs:524` | test | assert AAAA predefined NOERROR — rule before proxy rule |  |  | 待对照 |
| 2820 | `config.test.mjs:525` | test | assert dns proxy rule — geosite-google + flag to dns-proxy |  |  | 待对照 |
| 2821 | `config.test.mjs:526` | test | assert dns direct rule — rule_set geosite-google server dns-direct |  |  | 待对照 |
| 2822 | `config.test.mjs:527` | test | assert strategy — prefer_ipv4 |  |  | 待对照 |
| 2823 | `config.test.mjs:528` | test | assert tun v6 address — address includes colon |  |  | 待对照 |
| 2824 | `config.test.mjs:530` | export | buildConfig — selections flipped Google to 直连, 国内 to 香港-自动 |  |  | 待对照 |
| 2825 | `config.test.mjs:531` | test | assert route rules unchanged — deepEqual split.route.rules |  |  | 待对照 |
| 2826 | `config.test.mjs:532` | test | assert dns rules unchanged — deepEqual split.dns.rules |  |  | 待对照 |
| 2827 | `config.test.mjs:534` | export | buildConfig — ipv6Proxy node |  |  | 待对照 |
| 2828 | `config.test.mjs:535` | test | assert no ip_version — no v6 reject pair |  |  | 待对照 |
| 2829 | `config.test.mjs:536` | export | buildConfig — ipv6 false |  |  | 待对照 |
| 2830 | `config.test.mjs:537` | test | assert no ip_version — ipv6 off |  |  | 待对照 |
| 2831 | `config.test.mjs:538` | test | assert strategy ipv4_only — ipv6 off |  |  | 待对照 |
| 2832 | `config.test.mjs:539` | test | assert no v6 address — tun address v4 only |  |  | 待对照 |
| 2833 | `config.test.mjs:542` | test | tun v6 排除表（T6）:组播段保留,auto_redirect 挖全 1 地址 — ff00::/8 handling |  |  | 待对照 |
| 2834 | `config.test.mjs:543` | export | buildConfig — ipv6 true autoRedirect true |  |  | 待对照 |
| 2835 | `config.test.mjs:544` | field | ex6 — v6 entries of route_exclude_address |  |  | 待对照 |
| 2836 | `config.test.mjs:546` | test | assert ff3e covered — first half multicast |  |  | 待对照 |
| 2837 | `config.test.mjs:547` | test | assert ffbe covered — second half multicast |  |  | 待对照 |
| 2838 | `config.test.mjs:548` | test | assert max-1 covered — ffff:...:fffe |  |  | 待对照 |
| 2839 | `config.test.mjs:550` | test | assert all-ones not excluded — ffff:...:ffff |  |  | 待对照 |
| 2840 | `config.test.mjs:551` | test | assert ff00::/8 not literal — split for nft range encoding |  |  | 待对照 |
| 2841 | `config.test.mjs:552` | test | assert fe80 present — entry starts with fe80:: |  |  | 待对照 |
| 2842 | `config.test.mjs:554` | export | buildConfig — pure tun autoRedirect false |  |  | 待对照 |
| 2843 | `config.test.mjs:555` | field | pure6 — v6 entries |  |  | 待对照 |
| 2844 | `config.test.mjs:556` | test | assert ff00::/8 intact — pure tun |  |  | 待对照 |
| 2845 | `config.test.mjs:557` | test | assert auto_redirect undefined — pure tun |  |  | 待对照 |
| 2846 | `config.test.mjs:559` | branch | for on,pure — 224.0.0.0/4 present in both |  |  | 待对照 |
| 2847 | `config.test.mjs:562` | test | 第四轮 T4:DNS 禁用模式不让直连集合越过域名代理集合 — pure tun plan check |  |  | 待对照 |
| 2848 | `config.test.mjs:565` | field | p — pure tun, dns mode off + fakeIpForProxy, domain policy then geoip-cn direct |  |  | 待对照 |
| 2849 | `config.test.mjs:568` | field | policies — a domain strategy example.test, b 后置直连 geoip-cn |  |  | 待对照 |
| 2850 | `config.test.mjs:573` | export | buildConfig — profile p |  |  | 待对照 |
| 2851 | `config.test.mjs:574` | test | assert no bypass — route_exclude_address_set undefined |  |  | 待对照 |
| 2852 | `config.test.mjs:576` | export | buildConfig — same config with dnsmasq |  |  | 待对照 |
| 2853 | `config.test.mjs:577` | test | assert geoip-cn allowed — [geoip-cn] |  |  | 待对照 |
| 2854 | `config.test.mjs:579` | export | buildConfig — dnsmasq without fakeIp |  |  | 待对照 |
| 2855 | `config.test.mjs:580` | test | assert blocked — undefined |  |  | 待对照 |
| 2856 | `config.test.mjs:583` | test | 预解析不进正式配置:无 resolve 动作 — rules order and dns servers |  |  | 待对照 |
| 2857 | `config.test.mjs:584` | field | p — firstLayerProfile with Google/电报/国内 policies |  |  | 待对照 |
| 2858 | `config.test.mjs:591` | branch | for profile — [p, fakeIp variant] |  |  | 待对照 |
| 2859 | `config.test.mjs:592` | export | buildConfig — firstLayerGroups + subnets |  |  | 待对照 |
| 2860 | `config.test.mjs:593` | test | assert no resolve action — route.rules |  |  | 待对照 |
| 2861 | `config.test.mjs:595` | test | assert rule order — Google, 电报, 国内, 国内 excluding obnode-direct |  |  | 待对照 |
| 2862 | `config.test.mjs:597` | test | assert single proxy resolver — [dns-proxy] for dns proxy/policy tags |  |  | 待对照 |
| 2863 | `config.test.mjs:601` | test | sing-box 1.14 tun dns_mode — hijack + dns_address, disabled otherwise |  |  | 待对照 |
| 2864 | `config.test.mjs:602` | function | tun(over) — buildConfig(...).inbounds[0] |  |  | 待对照 |
| 2865 | `config.test.mjs:603` | field | dm — dnsmasq + autoRedirect |  |  | 待对照 |
| 2866 | `config.test.mjs:604` | test | assert dns_mode hijack — dnsmasq |  |  | 待对照 |
| 2867 | `config.test.mjs:605` | test | assert dns_address — [172.19.0.2] |  |  | 待对照 |
| 2868 | `config.test.mjs:606` | field | hj — ipv6 true hijack |  |  | 待对照 |
| 2869 | `config.test.mjs:607` | test | assert hijack — dns_mode |  |  | 待对照 |
| 2870 | `config.test.mjs:608` | test | assert dual dns_address — 172.19.0.2 + fdfe:dcba:9876::2 |  |  | 待对照 |
| 2871 | `config.test.mjs:609` | field | off — mode off autoRedirect true |  |  | 待对照 |
| 2872 | `config.test.mjs:610` | test | assert disabled — dns_mode |  |  | 待对照 |
| 2873 | `config.test.mjs:611` | test | assert no dns_address — undefined |  |  | 待对照 |
| 2874 | `config.test.mjs:612` | test | assert no auto_redirect — off mode |  |  | 待对照 |
| 2875 | `config.test.mjs:613` | field | pure — autoRedirect false hijack |  |  | 待对照 |
| 2876 | `config.test.mjs:614` | test | assert disabled — dns_mode |  |  | 待对照 |
| 2877 | `config.test.mjs:615` | test | assert no dns_address — undefined |  |  | 待对照 |
| 2878 | `config.test.mjs:618` | test | IPv6 ipv6Proxy=bypass:tun 无 v6 地址/不劫 v6/不插 v6 拒绝 — native v6 untouched |  |  | 待对照 |
| 2879 | `config.test.mjs:619` | field | p — firstLayerProfile ipv6 true ipv6Proxy bypass, Google policy, fallback proxy |  |  | 待对照 |
| 2880 | `config.test.mjs:623` | export | buildConfig — profile p |  |  | 待对照 |
| 2881 | `config.test.mjs:624` | constant | tun — inbounds[0] |  |  | 待对照 |
| 2882 | `config.test.mjs:625` | test | assert v4-only address — [172.19.0.1/30] |  |  | 待对照 |
| 2883 | `config.test.mjs:626` | test | assert no v6 exclude — no colon entries |  |  | 待对照 |
| 2884 | `config.test.mjs:627` | test | assert dns_address — [172.19.0.2] |  |  | 待对照 |
| 2885 | `config.test.mjs:628` | test | assert no v6 reject — no ip_version 6 rule |  |  | 待对照 |
| 2886 | `config.test.mjs:629` | test | assert strategy — prefer_ipv4 keeps AAAA |  |  | 待对照 |
| 2887 | `config.test.mjs:631` | test | assert no AAAA predefined — no v6 reject DNS rule |  |  | 待对照 |
| 2888 | `config.test.mjs:633` | test | assert v4-only loop reject — ip_cidr 172.19.0.0/30 action reject |  |  | 待对照 |
| 2889 | `config.test.mjs:634` | export | buildConfig — bypass + fakeip |  |  | 待对照 |
| 2890 | `config.test.mjs:635` | test | assert no inet6_range — fakeip server v4 only |  |  | 待对照 |
| 2891 | `config.test.mjs:640` | test | IPv6 bypass 不生成严格路由拒绝（GitHub #47） — strict_route matrix |  |  | 待对照 |
| 2892 | `config.test.mjs:641` | branch | for mode — dnsmasq/hijack/off |  |  | 待对照 |
| 2893 | `config.test.mjs:642` | branch | for autoRedirect — [true,false] |  |  | 待对照 |
| 2894 | `config.test.mjs:643` | branch | for ipv6 — [true,false] |  |  | 待对照 |
| 2895 | `config.test.mjs:644` | branch | for ipv6Proxy — bypass/ipv4/node |  |  | 待对照 |
| 2896 | `config.test.mjs:645` | field | p — firstLayerProfile matrix combination |  |  | 待对照 |
| 2897 | `config.test.mjs:649` | export | buildConfig — per combination |  |  | 待对照 |
| 2898 | `config.test.mjs:650` | default | bypass — ipv6 && ipv6Proxy === bypass |  |  | 待对照 |
| 2899 | `config.test.mjs:651` | test | assert strict_route — !bypass |  |  | 待对照 |
| 2900 | `config.test.mjs:652` | branch | if (bypass) — v4-only assertions |  |  | 待对照 |
| 2901 | `config.test.mjs:653` | test | assert address — [172.19.0.1/30] |  |  | 待对照 |
| 2902 | `config.test.mjs:654` | test | assert no v6 reject — route.rules |  |  | 待对照 |
| 2903 | `config.test.mjs:655` | test | assert strategy — prefer_ipv4 |  |  | 待对照 |
| 2904 | `config.test.mjs:663` | test | 终端不进内核（GitHub #39）:tun exclude_mac_address — dedupe, off/none absent, direct fallback rule |  |  | 待对照 |
| 2905 | `config.test.mjs:664` | constant | routes — sw mac AA-BB.., ps two macs incl duplicate, tv proxy |  |  | 待对照 |
| 2906 | `config.test.mjs:665` | field | route sw — bypass macs AA:BB:CC:DD:EE:FF |  |  | 待对照 |
| 2907 | `config.test.mjs:666` | field | route ps — bypass macs duplicate + 00:15:5d:03:0a:28 |  |  | 待对照 |
| 2908 | `config.test.mjs:667` | field | route tv — outbound 香港-自动 |  |  | 待对照 |
| 2909 | `config.test.mjs:669` | export | buildConfig — autoRedirect true clientRoutes |  |  | 待对照 |
| 2910 | `config.test.mjs:670` | test | assert exclude_mac_address — aa:bb:cc:dd:ee:ff + 00:15:5d:03:0a:28 |  |  | 待对照 |
| 2911 | `config.test.mjs:671` | constant | direct — tag of direct outbound |  |  | 待对照 |
| 2912 | `config.test.mjs:673` | test | assert direct fallback rule — source_mac_address + outbound direct |  |  | 待对照 |
| 2913 | `config.test.mjs:674` | export | buildConfig — autoRedirect false |  |  | 待对照 |
| 2914 | `config.test.mjs:675` | test | assert exclude undefined — pure tun |  |  | 待对照 |
| 2915 | `config.test.mjs:676` | export | buildConfig — only proxy route |  |  | 待对照 |
| 2916 | `config.test.mjs:677` | test | assert exclude undefined — no bypass terminals |  |  | 待对照 |
| 2917 | `config.test.mjs:680` | test | 终端分流按 MAC:路由/DNS 写 source_mac_address;按 IP 白名单交 nft — match mac tab |  |  | 待对照 |
| 2918 | `config.test.mjs:681` | constant | tv — match mac aa:bb:cc:00:00:09 to 香港-自动 |  |  | 待对照 |
| 2919 | `config.test.mjs:682` | export | buildConfig — autoRedirect true hijack clientRoutes [tv] |  |  | 待对照 |
| 2920 | `config.test.mjs:683` | test | assert route by mac — source_mac_address + outbound |  |  | 待对照 |
| 2921 | `config.test.mjs:684` | test | assert no ip route — no source_ip_cidr |  |  | 待对照 |
| 2922 | `config.test.mjs:685` | test | assert dns by mac — hijack DNS rule source_mac_address |  |  | 待对照 |
| 2923 | `config.test.mjs:686` | constant | mixed — pc admit ip + ph admit mac |  |  | 待对照 |
| 2924 | `config.test.mjs:690` | export | buildConfig — mixed admit list |  |  | 待对照 |
| 2925 | `config.test.mjs:691` | test | assert no include_mac — IP admits hand to nft |  |  | 待对照 |
| 2926 | `config.test.mjs:692` | export | buildConfig — ip bypass route |  |  | 待对照 |
| 2927 | `config.test.mjs:693` | test | assert no exclude_mac — ip bypass not tun exclude |  |  | 待对照 |
| 2928 | `config.test.mjs:694` | test | assert ip direct rule — source_ip_cidr 10.0.0.9/32 |  |  | 待对照 |
| 2929 | `config.test.mjs:697` | test | 只让这些终端进内核（GitHub #187）:tun include_mac_address — dedupe, disabled ignored, no routing rules |  |  | 待对照 |
| 2930 | `config.test.mjs:698` | constant | routes — pc admit mac AA-BB.., ph two macs, old disabled |  |  | 待对照 |
| 2931 | `config.test.mjs:703` | export | buildConfig — autoRedirect true admit routes |  |  | 待对照 |
| 2932 | `config.test.mjs:704` | test | assert include_mac_address — aa:bb:cc:00:00:01 + aa:bb:cc:00:00:02 |  |  | 待对照 |
| 2933 | `config.test.mjs:705` | test | assert no source rules — no source_ip_cidr route rules |  |  | 待对照 |
| 2934 | `config.test.mjs:706` | test | assert no dns source rules — 10.0.0.20 absent from dns rules |  |  | 待对照 |
| 2935 | `config.test.mjs:707` | export | buildConfig — autoRedirect false |  |  | 待对照 |
| 2936 | `config.test.mjs:708` | test | assert include undefined — pure tun |  |  | 待对照 |
| 2937 | `config.test.mjs:709` | export | buildConfig — only disabled admit |  |  | 待对照 |
| 2938 | `config.test.mjs:710` | test | assert include undefined — disabled ignored |  |  | 待对照 |
| 2939 | `config.test.mjs:713` | test | 节点专用解析器（GitHub #136）:outbound domain_resolver + DoH server — subscription nodeDns |  |  | 待对照 |
| 2940 | `config.test.mjs:714` | constant | doh — node AT-01 server hk.airport.example |  |  | 待对照 |
| 2941 | `config.test.mjs:715` | constant | byIp — node AT-02 server 203.0.113.7 |  |  | 待对照 |
| 2942 | `config.test.mjs:716` | export | buildConfig — nodes with subscriptionId air/other, subscriptions nodeDns |  |  | 待对照 |
| 2943 | `config.test.mjs:719` | field | subscriptions — air nodeDns url https://dns.airport.example:2096/private bootstrap 223.5.5.5 |  |  | 待对照 |
| 2944 | `config.test.mjs:721` | function | out(tag) — find outbound |  |  | 待对照 |
| 2945 | `config.test.mjs:722` | test | assert AT-01 resolver — dns-sub-air |  |  | 待对照 |
| 2946 | `config.test.mjs:723` | test | assert IP server none — AT-02 undefined |  |  | 待对照 |
| 2947 | `config.test.mjs:724` | test | assert other sub none — 美国-01 undefined |  |  | 待对照 |
| 2948 | `config.test.mjs:725` | field | doh1 — dns server dns-sub-air |  |  | 待对照 |
| 2949 | `config.test.mjs:726` | test | assert DoH server — type https server dns.airport.example port 2096 path /private domain_resolver dns-sub-air-bootstrap |  |  | 待对照 |
| 2950 | `config.test.mjs:727` | test | assert bootstrap server — 223.5.5.5 |  |  | 待对照 |
| 2951 | `config.test.mjs:728` | test | assert not in dns.rules — dns-sub- absent |  |  | 待对照 |
| 2952 | `config.test.mjs:732` | test | TUN 参数（#236 #239）:stack 默认 mixed,mtu 只在设了时写 — tun options |  |  | 待对照 |
| 2953 | `config.test.mjs:733` | import | buildConfig — dynamic import ./config.mjs |  |  | 待对照 |
| 2954 | `config.test.mjs:734` | constant | base — ipv6 false dns mode hijack routing policies [] |  |  | 待对照 |
| 2955 | `config.test.mjs:735` | function | tunOf(profile) — buildConfig with empty nodes/groups, return tun inbound |  |  | 待对照 |
| 2956 | `config.test.mjs:736` | constant | def — tunOf(base) |  |  | 待对照 |
| 2957 | `config.test.mjs:737` | test | assert default stack — mixed |  |  | 待对照 |
| 2958 | `config.test.mjs:738` | test | assert no mtu key — mtu not in def |  |  | 待对照 |
| 2959 | `config.test.mjs:739` | constant | g — tunOf with stack gvisor mtu 1500 |  |  | 待对照 |
| 2960 | `config.test.mjs:740` | test | assert gvisor — stack |  |  | 待对照 |
| 2961 | `config.test.mjs:741` | test | assert mtu — 1500 |  |  | 待对照 |
| 2962 | `config.test.mjs:743` | test | assert unknown stack fallback — lwip to mixed |  |  | 待对照 |
| 2963 | `countries.mjs:6` | export | COUNTRY_CATALOG — Object.freeze([...]) 52 country entries (lines 7-58), each {code,name,keywords}; same data as src/constant/countries.ts |  |  | 待对照 |
| 2964 | `countries.mjs:7` | constant | HK entry — {code:'HK',name:'香港',keywords:[hk,hong,香港,hong kong,hongkong,深港]} |  |  | 待对照 |
| 2965 | `countries.mjs:12` | constant | US entry — {code:'US',name:'美国',keywords:[us,united,美国,美國,united states,america,...]} |  |  | 待对照 |
| 2966 | `countries.mjs:22` | constant | MY/TH/ID entries — Malaysia, Thailand, Indonesia added for fallback beyond subscription dictionaries |  |  | 待对照 |
| 2967 | `countries.mjs:28` | constant | CN entry — {code:'CN',name:'中国',keywords:[cn,china,中国,中國,回国,back to china]} |  |  | 待对照 |
| 2968 | `countries.mjs:58` | constant | NZ entry (last) — {code:'NZ',name:'新西兰',keywords:[nz,new,新西兰,紐西蘭,new zealand,奥克兰]} |  |  | 待对照 |
| 2969 | `countries.mjs:65` | constant | AMBIGUOUS — Set of ambiguous keywords removed in fallback dict: in no at it be my id so to on of or as is am an by do go if me up united south new saudi (lines 65-68) |  |  | 待对照 |
| 2970 | `countries.mjs:69` | export | FALLBACK_REGION_DICT — Object.freeze(mapped filtered catalog) used by rename.mjs region fallback |  |  | 待对照 |
| 2971 | `countries.mjs:70` | function | map catalog — per country {code,name,keywords filtered by AMBIGUOUS} |  |  | 待对照 |
| 2972 | `countries.mjs:71` | branch | filter keywords.length > 0 — drop countries whose keywords are all ambiguous |  |  | 待对照 |
| 2973 | `countries.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 2974 | `countries.test.mjs:2` | import | readFileSync — node:fs |  |  | 待对照 |
| 2975 | `countries.test.mjs:3` | import | test — node:test |  |  | 待对照 |
| 2976 | `countries.test.mjs:4` | import | fileURLToPath — node:url |  |  | 待对照 |
| 2977 | `countries.test.mjs:5` | import | COUNTRY_CATALOG, FALLBACK_REGION_DICT — from ./countries.mjs |  |  | 待对照 |
| 2978 | `countries.test.mjs:6` | import | matchRegion — from ./rename.mjs |  |  | 待对照 |
| 2979 | `countries.test.mjs:10` | test | 服务端国家目录和前端 src/constant/countries.ts 逐条一致 — parity of code/zh name/keywords with frontend file |  |  | 待对照 |
| 2980 | `countries.test.mjs:11` | file-read | countries.ts — readFileSync(../../src/constant/countries.ts) |  |  | 待对照 |
| 2981 | `countries.test.mjs:12` | constant | rows — regex parse {code, zh, tw, en, keywords} rows from TS source |  |  | 待对照 |
| 2982 | `countries.test.mjs:13` | function | map rows — code/name(zh)/keywords split, trim, strip quotes, filter Boolean |  |  | 待对照 |
| 2983 | `countries.test.mjs:14` | test | assert row count — rows.length >= 50 else regex likely stale |  |  | 待对照 |
| 2984 | `countries.test.mjs:15` | test | assert catalog parity — deepEqual COUNTRY_CATALOG mapped to {code,name,keywords} vs rows |  |  | 待对照 |
| 2985 | `countries.test.mjs:18` | test | 兜底词典去掉了会撞英文单词的短码和泛词 — fallback dict keyword filtering |  |  | 待对照 |
| 2986 | `countries.test.mjs:19` | constant | by — Object.fromEntries(code → keywords) |  |  | 待对照 |
| 2987 | `countries.test.mjs:20` | test | assert IN — no 'in', keeps 'india' |  |  | 待对照 |
| 2988 | `countries.test.mjs:21` | test | assert NZ — no 'new', keeps 'new zealand' |  |  | 待对照 |
| 2989 | `countries.test.mjs:22` | test | assert MY — no 'my', keeps malaysia/马来西亚 |  |  | 待对照 |
| 2990 | `countries.test.mjs:23` | test | assert HK — keeps 'hk' |  |  | 待对照 |
| 2991 | `countries.test.mjs:25` | test | assert matchRegion Malaysia — '🇲🇾 Malaysia 01' → MY |  |  | 待对照 |
| 2992 | `countries.test.mjs:26` | test | assert matchRegion IPLC in HK — → HK (ambiguous 'in' removed) |  |  | 待对照 |
| 2993 | `countries.test.mjs:27` | test | assert matchRegion New York — null (not NZ) |  |  | 待对照 |
| 2994 | `dictionaries.mjs:1` | export | DEFAULT_REGION_DICT — default region dictionary array, 9 entries lines 2-12 (US/HK/JP/SG/TW/KR/GB/DE + CN last) |  |  | 待对照 |
| 2995 | `dictionaries.mjs:2` | constant | US — {code:'US',name:'美国',keywords:[us,united states,america,美国,美國,洛杉矶,...]} |  |  | 待对照 |
| 2996 | `dictionaries.mjs:3` | constant | HK — {code:'HK',name:'香港',keywords:[hk,hong kong,hongkong,香港,深港]} |  |  | 待对照 |
| 2997 | `dictionaries.mjs:4` | constant | JP — {code:'JP',name:'日本',keywords:[jp,japan,日本,东京,東京,大阪]} |  |  | 待对照 |
| 2998 | `dictionaries.mjs:5` | constant | SG — {code:'SG',name:'新加坡',keywords:[sg,singapore,新加坡,狮城,獅城]} |  |  | 待对照 |
| 2999 | `dictionaries.mjs:6` | constant | TW — {code:'TW',name:'台湾',keywords:[tw,taiwan,台湾,台灣,臺灣,台北]} |  |  | 待对照 |
| 3000 | `dictionaries.mjs:7` | constant | KR — {code:'KR',name:'韩国',keywords:[kr,korea,韩国,韓國,首尔,首爾]} |  |  | 待对照 |
| 3001 | `dictionaries.mjs:8` | constant | GB — {code:'GB',name:'英国',keywords:[uk,gb,united kingdom,britain,英国,英國,伦敦,倫敦]} |  |  | 待对照 |
| 3002 | `dictionaries.mjs:9` | constant | DE — {code:'DE',name:'德国',keywords:[de,germany,德国,德國,法兰克福,法蘭克福]} |  |  | 待对照 |
| 3003 | `dictionaries.mjs:11` | constant | CN — {code:'CN',name:'中国',keywords:[cn,china,中国,中國,回国,回國,back to china]}; placed last so region words win |  |  | 待对照 |
| 3004 | `dictionaries.mjs:17` | export | DEFAULT_FEATURE_KEYWORDS — flat keyword list ['iepl','iplc','ipv6','专线','家宽','2x']; matched keyword (uppercased) is written into node name |  |  | 待对照 |
| 3005 | `dictionaries.mjs:22` | export | DEFAULT_EXCLUDE_KEYWORDS — ['官网','工单','客服'] conservative defaults for filtering ad/announcement entries |  |  | 待对照 |
| 3006 | `direct-hosts.mjs:4` | import | cidrsOverlap — 从 ./cidr.mjs 导入 CIDR 重叠判断 |  |  | 待对照 |
| 3007 | `direct-hosts.mjs:10` | export | SHARED_CDN_CIDRS — 导出 Object.freeze 的 Cloudflare 地址段数组 |  |  | 待对照 |
| 3008 | `direct-hosts.mjs:11` | constant | SHARED_CDN_CIDRS 内容 — 15 个 IPv4 段（173.245.48.0/20 … 131.0.72.0/22） |  |  | 待对照 |
| 3009 | `direct-hosts.mjs:14` | constant | SHARED_CDN_CIDRS IPv6 — 7 个 IPv6 段（2400:cb00::/32 … 2c0f:f248::/32） |  |  | 待对照 |
| 3010 | `direct-hosts.mjs:16` | export | isSharedCdnCidr — 判断 cidr 是否与任一共享 CDN 段重叠 |  |  | 待对照 |
| 3011 | `direct-hosts.mjs:17` | function | isIpv4 — 正则判断 IPv4 字面量 |  |  | 待对照 |
| 3012 | `direct-hosts.mjs:18` | function | isIpv6 — 含冒号且字符集为 IPv6 允许字符 |  |  | 待对照 |
| 3013 | `direct-hosts.mjs:20` | export | collectDirectHosts — 从节点与订阅收集直连域名与 CIDR |  |  | 待对照 |
| 3014 | `direct-hosts.mjs:21` | field | domains — Set 收集域名 |  |  | 待对照 |
| 3015 | `direct-hosts.mjs:22` | field | cidrs — Set 收集 IP 段 |  |  | 待对照 |
| 3016 | `direct-hosts.mjs:23` | function | add — 内部添加函数：规整 host 后分流到 cidrs/domains |  |  | 待对照 |
| 3017 | `direct-hosts.mjs:24` | branch | host 归一化 — trim + 小写 + 去掉首尾方括号 |  |  | 待对照 |
| 3018 | `direct-hosts.mjs:25` | branch | 空值/localhost — 空串或 localhost 直接跳过 |  |  | 待对照 |
| 3019 | `direct-hosts.mjs:26` | branch | IPv4 分支 — 加入 cidrs 并补 /32 |  |  | 待对照 |
| 3020 | `direct-hosts.mjs:27` | branch | IPv6 分支 — 加入 cidrs 并补 /128 |  |  | 待对照 |
| 3021 | `direct-hosts.mjs:28` | branch | 域名分支 — 仅接受 [a-z0-9.-]+ 且含点的域名 |  |  | 待对照 |
| 3022 | `direct-hosts.mjs:30` | branch | 遍历 nodes — 对每个节点的 server 调用 add |  |  | 待对照 |
| 3023 | `direct-hosts.mjs:31` | branch | 遍历 subscriptions — 对每条订阅的地址调用 add |  |  | 待对照 |
| 3024 | `direct-hosts.mjs:33` | default | urls — 有 urls 数组则用，否则回退为 [url]（老记录只有 url） |  |  | 待对照 |
| 3025 | `direct-hosts.mjs:34` | branch | 遍历 urls — 逐条解析订阅地址 |  |  | 待对照 |
| 3026 | `direct-hosts.mjs:36` | branch | 空 url — 非字符串或空串跳过 |  |  | 待对照 |
| 3027 | `direct-hosts.mjs:37` | branch | URL 解析 — try 中取 new URL(url).hostname，非法 URL 静默跳过 |  |  | 待对照 |
| 3028 | `direct-hosts.mjs:40` | function | collectDirectHosts 返回 — 返回 { domains: [...], cidrs: [...] } |  |  | 待对照 |
| 3029 | `direct-hosts.mjs:46` | export | NODE_DIRECT_DOMAIN_TAG — 常量 obnode-direct |  |  | 待对照 |
| 3030 | `direct-hosts.mjs:47` | export | NODE_DIRECT_IP_TAG — 常量 obnode-direct-ip |  |  | 待对照 |
| 3031 | `direct-hosts.mjs:48` | export | isNodeDirectTag — 判断 tag 是否为两个节点直连规则集之一 |  |  | 待对照 |
| 3032 | `direct-hosts.mjs:50` | default | NODE_DIRECT_PLACEHOLDER — 冻结占位：domain obnode-direct.invalid、cidr 192.0.2.255/32 |  |  | 待对照 |
| 3033 | `direct-hosts.mjs:51` | export | nodeDirectFile — 规则集文件路径 ${rulesetDir}/${tag}.json |  |  | 待对照 |
| 3034 | `direct-hosts.mjs:53` | export | nodeDirectRuleSets — 生成两条 local/source 规则集条目 |  |  | 待对照 |
| 3035 | `direct-hosts.mjs:54` | field | rule_set 条目字段 — type local、tag、format source、path=nodeDirectFile(...) |  |  | 待对照 |
| 3036 | `direct-hosts.mjs:56` | export | nodeDirectSources — 生成两份 source 规则集内容 |  |  | 待对照 |
| 3037 | `direct-hosts.mjs:57` | default | domains 兜底 — 非数组时按空数组处理 |  |  | 待对照 |
| 3038 | `direct-hosts.mjs:58` | default | cidrs 兜底 — 非数组时按空数组处理 |  |  | 待对照 |
| 3039 | `direct-hosts.mjs:60` | field | NODE_DIRECT_DOMAIN_TAG source — version 3，无域名时 rules 为空数组 |  |  | 待对照 |
| 3040 | `direct-hosts.mjs:61` | field | NODE_DIRECT_IP_TAG source — version 3，无地址时 rules 为空数组 |  |  | 待对照 |
| 3041 | `dns-filter.test.mjs:1` | import | test — node:test |  |  | 待对照 |
| 3042 | `dns-filter.test.mjs:2` | import | assert — node:assert/strict |  |  | 待对照 |
| 3043 | `dns-filter.test.mjs:3` | import | createHash — node:crypto，用于核对 contentKey |  |  | 待对照 |
| 3044 | `dns-filter.test.mjs:4` | import | dns-filter.mjs 导出 — buildFilterConfig、chunkRules、contentKey、DNS_FILTER_DEFAULT、DNS_FILTER_SET_ENTRIES、ruleHasRegex、filterForwardPlan、filterKey、filterSettings、parseDnsFilter、validateDnsFilter |  |  | 待对照 |
| 3045 | `dns-filter.test.mjs:6` | test | 默认关闭/空列表/转发仅在启用时变化 — 断言默认 enabled=false、autoUpdate 默认 false、列表默认 anti-ad.net 地址、filterSettings 合并与 filterForwardPlan 分支、validateDnsFilter 通过 |  |  | 待对照 |
| 3046 | `dns-filter.test.mjs:19` | test | DNS 语法保留 allow/important/dnstype/denyallow/通配/精确主机 — count=6、unsupported=2，检查 allow 后缀、blockImportant、query_type 与 invert |  |  | 待对照 |
| 3047 | `dns-filter.test.mjs:29` | test | 异常全局化与用户放行高于 important — 检查 rules[0]/rules[1] 的 rule_set 顺序与 NXDOMAIN，以及未准备 artifact 时抛错 |  |  | 待对照 |
| 3048 | `dns-filter.test.mjs:40` | test | 校验 ID/URL scheme/重复列表/域名边界 — 四类非法输入与 autoUpdate enabled/days 非法值都应返回错误 |  |  | 待对照 |
| 3049 | `dns-filter.test.mjs:48` | test | 大规则集按条目分块；保留附加条件；正则透传逻辑规则 — 断言 DNS_FILTER_SET_ENTRIES=25000、chunkRules 各分块条目数与内容、ruleHasRegex |  |  | 待对照 |
| 3050 | `dns-filter.test.mjs:74` | test | contentKey 按正文哈希；filterKey 对字符串不展开成索引键 — sha256 前 16 位、2MB 正文 500ms 内、字符串与对象键不同 |  |  | 待对照 |
| 3051 | `dns-names.mjs:1` | import | domainToASCII — node:url，用于非 ASCII 域名转 punycode |  |  | 待对照 |
| 3052 | `dns-names.mjs:7` | constant | DNS_LABEL — 标签正则：不以 - 开头结尾，1-63 位字母数字与 - |  |  | 待对照 |
| 3053 | `dns-names.mjs:8` | export | dnsmasqSafeDomain — 把用户输入归一成可写进 dnsmasq server=/域名/ 的域名，不可写返回 null |  |  | 待对照 |
| 3054 | `dns-names.mjs:9` | branch | 归一化 — trim、小写、去掉前导 *.、前导点、末尾点 |  |  | 待对照 |
| 3055 | `dns-names.mjs:10` | branch | 空或超长 — 空串或长度 >253 返回 null |  |  | 待对照 |
| 3056 | `dns-names.mjs:11` | branch | 非 ASCII 分支 — 含 \x21-\x7e 以外字符时走 IDNA |  |  | 待对照 |
| 3057 | `dns-names.mjs:12` | function | domainToASCII — IDNA 转 punycode |  |  | 待对照 |
| 3058 | `dns-names.mjs:13` | branch | 转换失败 — domainToASCII 返回空则 null |  |  | 待对照 |
| 3059 | `dns-names.mjs:16` | branch | split('.') — 按点拆分标签 |  |  | 待对照 |
| 3060 | `dns-names.mjs:17` | branch | 标签校验 — 任一标签不匹配 DNS_LABEL 则返回 null |  |  | 待对照 |
| 3061 | `dns-names.mjs:18` | function | dnsmasqSafeDomain 返回 — 返回规整后的域名 |  |  | 待对照 |
| 3062 | `dns-rewrite.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 3063 | `dns-rewrite.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 3064 | `dns-rewrite.test.mjs:3` | import | dns-rewrite.mjs 导出 — DNS_REWRITE_DEFAULTS、DNS_REWRITE_TAG、ensureDnsRewriteDefaults、matchRewrite、normalizeDnsRewrite、normalizeDomain、restoreDefaultRules、rewriteDnsRules、rewriteDnsServer、rewriteForwardDomains、validateDnsRewrite |  |  | 待对照 |
| 3065 | `dns-rewrite.test.mjs:7` | import | buildDns — 从 ./dns.mjs 导入 |  |  | 待对照 |
| 3066 | `dns-rewrite.test.mjs:8` | import | dnsmasqForwardPlan — 从 ./routing-model.mjs 导入 |  |  | 待对照 |
| 3067 | `dns-rewrite.test.mjs:9` | import | createStore — 从 ../store/openbox-store.mjs 导入 |  |  | 待对照 |
| 3068 | `dns-rewrite.test.mjs:11` | function | rulesOf — 把规则列表包进 rewrite.initialized 后归一化取 rules |  |  | 待对照 |
| 3069 | `dns-rewrite.test.mjs:13` | test | normalizeDomain 归一化规则 — 小写、去末尾点、allowWildcard 保留 *.、非法字符与中间 * 返回空 |  |  | 待对照 |
| 3070 | `dns-rewrite.test.mjs:22` | test | validateDnsRewrite 源/目标/地址/重复/二选一 — 合法定义返回空串，各类非法定义返回对应中文错误 |  |  | 待对照 |
| 3071 | `dns-rewrite.test.mjs:43` | test | matchRewrite 匹配优先级 — 精确优先、泛域名只匹配子域并按标签边界、最长后缀胜出、停用不参与 |  |  | 待对照 |
| 3072 | `dns-rewrite.test.mjs:60` | test | 生成重写规则/转发名单/服务器 — 精确进 domain、泛域名进 domain_suffix（带前导点）、停用不输出、rewriteDnsServer 固定 127.0.0.1:7854 |  |  | 待对照 |
| 3073 | `dns-rewrite.test.mjs:75` | test | buildDns 中重写规则排最前 — dnsmasq/hijack/不分流模式均置顶，无规则或 disabled 时不加服务器与规则 |  |  | 待对照 |
| 3074 | `dns-rewrite.test.mjs:97` | test | dnsmasqForwardPlan 含重写域名 — 全直连时 none，有重写域名变 domains，并与走代理名单合并 |  |  | 待对照 |
| 3075 | `dns-rewrite.test.mjs:112` | function | memStore — 用 Map 构造 store 桩 |  |  | 待对照 |
| 3076 | `dns-rewrite.test.mjs:117` | test | ensureDnsRewriteDefaults 补默认两条 — 未初始化补默认并记 initialized；再调用返回 false；清空/改过不回填；已有同源用户规则时只补缺的 |  |  | 待对照 |
| 3077 | `dns-rewrite.test.mjs:146` | test | restoreDefaultRules 只重置/补回默认项 — 自定义规则保留，被改过的默认项重置，同源自定义规则让默认项让位 |  |  | 待对照 |
| 3078 | `dns-upstream.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 3079 | `dns-upstream.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 3080 | `dns-upstream.test.mjs:3` | import | dns-upstream.mjs 导出 — DNS_PROTOCOLS、dnsPortOr、dnsProtocolOr、dnsServerEntry、isValidDnsPort、isValidDnsUpstream、normalizeDnsUpstream |  |  | 待对照 |
| 3081 | `dns-upstream.test.mjs:5` | test | isValidDnsUpstream 只认 IPv4/IPv6 — 合法裸地址通过；域名、协议、端口、路径、空白、未指定地址、非字符串均失败 |  |  | 待对照 |
| 3082 | `dns-upstream.test.mjs:14` | test | 协议与 server 条目形状 — DNS_PROTOCOLS 仅 udp/tcp，未知协议兜底，端口非 53 才写 server_port |  |  | 待对照 |
| 3083 | `dns-upstream.test.mjs:31` | test | normalizeDnsUpstream 老档案归一 — DoH/DoT 折成主机 IP、域名折空、方括号 v6 去括号、空白去空白 |  |  | 待对照 |
| 3084 | `dns.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 3085 | `dns.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 3086 | `dns.test.mjs:3` | import | dns.mjs 导出 — buildDns as rawBuildDns、buildDnsWithResolvers、directResolverServers、dnsPolicyClasses、ipv6ProxyMode、FAKEIP_V4、HTTPS_RR_RULE、applyProxyUpstreamRoutes、isProxyResolverTag |  |  | 待对照 |
| 3087 | `dns.test.mjs:4` | import | flip.mjs 导出 — FLIP_FALLBACK_TAG、flattenFlipRule、flipFlagMap、flipFlagOfRule |  |  | 待对照 |
| 3088 | `dns.test.mjs:5` | import | routing-model.mjs — DEFAULT_BUILTIN、normalizeRouting |  |  | 待对照 |
| 3089 | `dns.test.mjs:6` | import | client-routes.mjs — normalizeClientRoutes |  |  | 待对照 |
| 3090 | `dns.test.mjs:10` | function | isHttpsRule — 识别 HTTPS/SVCB 回空的 predefined 规则 |  |  | 待对照 |
| 3091 | `dns.test.mjs:17` | function | effectiveView — 按当前类别展开开关，得到内核此刻生效的 DNS 视图 |  |  | 待对照 |
| 3092 | `dns.test.mjs:19` | branch | rules 非数组 — 直接返回 dns 原对象 |  |  | 待对照 |
| 3093 | `dns.test.mjs:20` | function | conf — normalizeRouting(profile.routing) |  |  | 待对照 |
| 3094 | `dns.test.mjs:22` | branch | 遍历 flipFlagMap — 为每个开关计算 state[tag] |  |  | 待对照 |
| 3095 | `dns.test.mjs:23` | branch | 兜底/策略判定 — 兜底看 resolvers.fallback 是否 dns-proxy；策略看不是 dns-direct |  |  | 待对照 |
| 3096 | `dns.test.mjs:25` | function | matchOf — 去掉 server 字段后序列化用于比较条件 |  |  | 待对照 |
| 3097 | `dns.test.mjs:28` | branch | 遍历 dns.rules — 逐条展开或保留 |  |  | 待对照 |
| 3098 | `dns.test.mjs:29` | branch | flipFlagOfRule 命中 — 进入开关规则处理 |  |  | 待对照 |
| 3099 | `dns.test.mjs:31` | branch | 展平结果为 null — continue 跳过 |  |  | 待对照 |
| 3100 | `dns.test.mjs:33` | branch | shadowed — 有 server 且无 query_type 时记录将被覆盖的匹配条件 |  |  | 待对照 |
| 3101 | `dns.test.mjs:36` | branch | 兜底开关规则集 — 单条 rule_set 等于 FLIP_FALLBACK_TAG 时跳过 |  |  | 待对照 |
| 3102 | `dns.test.mjs:37` | branch | 去掉被覆盖的直连支 — 匹配 shadowed 且 server 为 dns-direct 时丢弃 |  |  | 待对照 |
| 3103 | `dns.test.mjs:40` | function | effectiveView 返回 — 返回 dns 副本与 final（dns-proxy / dns-direct） |  |  | 待对照 |
| 3104 | `dns.test.mjs:42` | function | buildDns — 测试用包装：先 effectiveView，再滤掉 HTTPS 规则 |  |  | 待对照 |
| 3105 | `dns.test.mjs:44` | branch | 过滤 HTTPS 规则 — rules 为数组时 filter(!isHttpsRule) |  |  | 待对照 |
| 3106 | `dns.test.mjs:47` | import | local-subnets.mjs — cidrContains、cidrsOverlap |  |  | 待对照 |
| 3107 | `dns.test.mjs:55` | constant | base — 测试基准档案：ipv6 true、dns split/dnsmasq、routing fallbackDefault proxy |  |  | 待对照 |
| 3108 | `dns.test.mjs:62` | function | withRouting — 合并 routing 与覆盖字段 |  |  | 待对照 |
| 3109 | `dns.test.mjs:129` | constant | GROUPS — groupTags direct/所有-自动/block |  |  | 待对照 |
| 3110 | `dns.test.mjs:49` | test | FakeIP 使用保留段且不与默认池重叠 — FAKEIP_V4 在 198.18.0.0/15 内，与 198.18.0.0/16、198.15.0.0/16 不重叠 |  |  | 待对照 |
| 3111 | `dns.test.mjs:64` | test | hijack 模式直连侧用上游 DNS — dns-direct 用 223.5.5.5 或系统首台；dns-local 只服务本地主机名 |  |  | 待对照 |
| 3112 | `dns.test.mjs:74` | test | off 模式无 local — dns-direct 用系统上游，无 local 服务器与 dns-local 规则 |  |  | 待对照 |
| 3113 | `dns.test.mjs:81` | test | hijack 读不到系统上游按地区退回 — 国内 223.5.5.5、国外 1.1.1.1 |  |  | 待对照 |
| 3114 | `dns.test.mjs:87` | test | dnsmasq 模式不用 local — 填了 IP 用 IP，direct=wan 用系统上游 |  |  | 待对照 |
| 3115 | `dns.test.mjs:94` | test | dnsmasq 读不到系统上游用随包默认 — servers[0].server 为 223.5.5.5 |  |  | 待对照 |
| 3116 | `dns.test.mjs:99` | test | 上游 DNS 在两侧做主/备 — directExtras 中 wan 展开为系统首台，与主上游重复的去重 |  |  | 待对照 |
| 3117 | `dns.test.mjs:108` | test | 代理侧用上游 DNS — 系统上游首台、不写 detour、UDP 53；读不到退 1.1.1.1；备用带 detour 其他 |  |  | 待对照 |
| 3118 | `dns.test.mjs:116` | test | directResolverServers 生成 — 主+备用、非 53 写 ip:port、wan 展开全部系统上游、读不到按地区退回 |  |  | 待对照 |
| 3119 | `dns.test.mjs:131` | test | 兜底走代理时日期用代理侧解析 — dns-proxy 为 1.1.1.1 tcp detour 其他，final dns-proxy |  |  | 待对照 |
| 3120 | `dns.test.mjs:139` | test | 兜底直连时 final 回本地 — final 为 dns-direct |  |  | 待对照 |
| 3121 | `dns.test.mjs:144` | test | 走代理站点集共用一组解析器 — servers 仅 dns-direct/dns-proxy；规则集与手写域名拆成相邻两条 |  |  | 待对照 |
| 3122 | `dns.test.mjs:157` | test | 走直连站点集此刻本地解析但保留代理支 — 生效视图用 dns-direct，原始结构第一条是 obflip 开关支 |  |  | 待对照 |
| 3123 | `dns.test.mjs:169` | test | default 空时按成员表第一项 — 规则为 dns-direct geosite-x |  |  | 待对照 |
| 3124 | `dns.test.mjs:174` | test | 内核当前选择优先于档案默认 — selections 决定谷歌走代理、中国直连，final 代理 |  |  | 待对照 |
| 3125 | `dns.test.mjs:189` | test | geoip 规则集不进 DNS 规则 — 只保留 geosite-netflix 一条 |  |  | 待对照 |
| 3126 | `dns.test.mjs:199` | test | 只有 geoip 的站点集不生成规则 — rules 空、servers 2 台 |  |  | 待对照 |
| 3127 | `dns.test.mjs:208` | test | 规则集链接只引用域名那份 — domain+ip 引用 tag，ip-only 无规则，无形状表按老样子引用 |  |  | 待对照 |
| 3128 | `dns.test.mjs:220` | test | 只有 IP 条件的站点集不进 DNS — rules 空、servers 2 台 |  |  | 待对照 |
| 3129 | `dns.test.mjs:226` | test | 分流 DNS 关闭只剩直连通道 — servers 1 台、final dns-direct、无 rules |  |  | 待对照 |
| 3130 | `dns.test.mjs:233` | test | reverse_mapping 恒开 — 分流与非分流都为 true |  |  | 待对照 |
| 3131 | `dns.test.mjs:238` | test | ipv6 关时 strategy=ipv4_only — buildDns ipv6 false |  |  | 待对照 |
| 3132 | `dns.test.mjs:243` | test | 无节点组时兜底代理落回直连 — final dns-direct |  |  | 待对照 |
| 3133 | `dns.test.mjs:248` | test | dnsPolicyClasses 类别表 — 默认类别与 selections 覆盖后的映射，纯 IP 站点集不出现 |  |  | 待对照 |
| 3134 | `dns.test.mjs:267` | test | 前置自定义分流走代理交代理侧解析器 — 三条域名规则都指向 dns-proxy，不新开解析器 |  |  | 待对照 |
| 3135 | `dns.test.mjs:289` | test | 前置自定义分流直连行走直连侧 — 无 dns-custom 服务器，规则 server 为 dns-direct |  |  | 待对照 |
| 3136 | `dns.test.mjs:298` | test | 前置自定义仅 IP/geoip/port 行不进 DNS — 无 dns-custom、无 ip_cidr/port/port_range 规则 |  |  | 待对照 |
| 3137 | `dns.test.mjs:316` | test | DNS 规则顺序与连接侧一致 — custom < directHosts < source_ip_cidr < 站点集，且无按规则集 reject |  |  | 待对照 |
| 3138 | `dns.test.mjs:333` | test | 前置自定义拒绝行解析也拒 — 规则 { domain, action: reject } |  |  | 待对照 |
| 3139 | `dns.test.mjs:338` | test | 终端分流（劫持）按出口解析 — 直连终端用 dns-terminal-direct，代理/节点用 dns-proxy，block 用 reject，未知出口丢弃 |  |  | 待对照 |
| 3140 | `dns.test.mjs:372` | test | 终端分流（dnsmasq）不生成来源规则 — 无 source_ip_cidr，independent_cache undefined |  |  | 待对照 |
| 3141 | `dns.test.mjs:378` | test | dnsmasq 终端规则顺序与本地主机名回交 — bypass < custom < direct/proxy 终端 < 站点集；dns-local 规则按来源成对出现 |  |  | 待对照 |
| 3142 | `dns.test.mjs:427` | test | 劫持模式 bypass 终端排在前置分流前 — bypassAt < customAt < directAt，bypass 用 dns-terminal-direct |  |  | 待对照 |
| 3143 | `dns.test.mjs:439` | test | 名单外终端专用入站 — inbound dns-in-direct 指向 dns-terminal-direct，本地主机名交回 dns-local |  |  | 待对照 |
| 3144 | `dns.test.mjs:457` | test | FakeIP 原型（dns.fakeIpForProxy） — fakeip 服务器段、A/AAAA 占位规则在真解析器前、拒绝行不变、兜底占位、关 IPv6 不给 v6 段 |  |  | 待对照 |
| 3145 | `dns.test.mjs:493` | test | FakeIP 指定终端走代理先占位 — source_ip_cidr 规则 query_type A/AAAA，下一条 dns-proxy |  |  | 待对照 |
| 3146 | `dns.test.mjs:504` | test | IPv6 代理降为 IPv4 — 走代理前插 AAAA 回空 predefined，final 代理，FakeIP 不给 v6 段 |  |  | 待对照 |
| 3147 | `dns.test.mjs:542` | test | ipv6ProxyMode 取值 — off/node/ipv4/bypass 四态；bypass 双栈不回空 AAAA |  |  | 待对照 |
| 3148 | `dns.test.mjs:553` | test | IPv6 bypass + FakeIP — 占位只管 A，AAAA 交真实解析器；node 模式 A/AAAA 都占位；ipv4 模式 AAAA 回空 |  |  | 待对照 |
| 3149 | `dns.test.mjs:570` | test | 直连侧协议 — 按 directProtocol 出 udp/tcp；未填或未知按 udp；上游 DNS 用 UDP |  |  | 待对照 |
| 3150 | `dns.test.mjs:580` | test | 代理侧协议 — 所有代理侧规则共用 dns-proxy，按 proxyProtocol 出，默认 tcp |  |  | 待对照 |
| 3151 | `dns.test.mjs:598` | test | 域名/DoH 上游地址不进配置 — 直连退 223.5.5.5，代理退 1.1.1.1 |  |  | 待对照 |
| 3152 | `dns.test.mjs:604` | test | 上游端口只在改动时写 — directPort 5353 写出，wan 固定 53，默认无 server_port |  |  | 待对照 |
| 3153 | `dns.test.mjs:616` | test | HTTPS/SVCB 回空规则位置 — 排在 dns-local 之后、站点集之前；全直连不加；仅 IP 站点集时只剩该条与兜底支 |  |  | 待对照 |
| 3154 | `dns.test.mjs:630` | test | 代理 DNS 备用上游并发竞速 — evaluate/respond 成对且 tag 唯一、只认 NOERROR、备用与主解析器同 detour、同地址备用忽略 |  |  | 待对照 |
| 3155 | `dns.test.mjs:663` | test | buildDnsWithResolvers 的 ruleOwners — custom/policy 分段覆盖全部规则、无缝隙、可定位直连解析器 |  |  | 待对照 |
| 3156 | `dns.test.mjs:684` | test | applyProxyUpstreamRoutes 写 detour — 站点集/兜底写 selectors、直连不写 detour、拒绝写内置拒绝、判断失败保持兜底 |  |  | 待对照 |
| 3157 | `dns.test.mjs:703` | test | isProxyResolverTag 识别规则 — dns-proxy/dns-policy-N/dns-custom-N/dns-client-N 为真，direct/fakeip/local/rewrite 为假 |  |  | 待对照 |
| 3158 | `duration.mjs:2` | export | parseDuration — 解析 sing-box 时长写法，返回毫秒，解析不出返回 0 |  |  | 待对照 |
| 3159 | `duration.mjs:3` | branch | 数字输入 — 有限数字按秒乘 1000 返回 |  |  | 待对照 |
| 3160 | `duration.mjs:4` | default | text — String(raw\|\|'').trim() |  |  | 待对照 |
| 3161 | `duration.mjs:5` | branch | 空串 — 返回 0 |  |  | 待对照 |
| 3162 | `duration.mjs:6` | branch | 纯数字字符串 — 按秒乘 1000 |  |  | 待对照 |
| 3163 | `duration.mjs:9` | branch | matchAll — 匹配 (数字)(ms\|h\|m\|s) 组合 |  |  | 待对照 |
| 3164 | `duration.mjs:12` | branch | 单位换算 — h*3600000、m*60000、s*1000、其余（ms）原值 |  |  | 待对照 |
| 3165 | `duration.mjs:14` | default | 兜底返回 — 没有匹配到任何单位时返回 0 |  |  | 待对照 |
| 3166 | `emit-endpoint.mjs:3` | function | withPrefix — 给裸 IP 补 /32 或 /128 前缀 |  |  | 待对照 |
| 3167 | `emit-endpoint.mjs:5` | branch | 空或已带前缀 — 空串或含 / 原样返回 |  |  | 待对照 |
| 3168 | `emit-endpoint.mjs:6` | branch | 按地址族补前缀 — 含冒号补 /128，否则 /32 |  |  | 待对照 |
| 3169 | `emit-endpoint.mjs:9` | export | emitEndpoint — 把节点生成为 sing-box wireguard endpoint |  |  | 待对照 |
| 3170 | `emit-endpoint.mjs:10` | branch | 类型校验 — 非 wireguard 抛错 |  |  | 待对照 |
| 3171 | `emit-endpoint.mjs:11` | field | f — 取 node.fields |  |  | 待对照 |
| 3172 | `emit-endpoint.mjs:12` | field | peer — address=node.server、port=node.server_port、public_key=peer_public_key |  |  | 待对照 |
| 3173 | `emit-endpoint.mjs:16` | default | allowed_ips — 固定 0.0.0.0/0 与 ::/0 |  |  | 待对照 |
| 3174 | `emit-endpoint.mjs:18` | branch | pre_shared_key — 存在才写入 peer |  |  | 待对照 |
| 3175 | `emit-endpoint.mjs:19` | field | endpoint 输出 — type wireguard、tag、system false |  |  | 待对照 |
| 3176 | `emit-endpoint.mjs:23` | field | address — local_address 数组逐项 withPrefix |  |  | 待对照 |
| 3177 | `emit-endpoint.mjs:24` | field | private_key — f.private_key 原样写入 |  |  | 待对照 |
| 3178 | `emit-endpoint.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 3179 | `emit-endpoint.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 3180 | `emit-endpoint.test.mjs:3` | import | emitEndpoint — 从 ./emit-endpoint.mjs 导入 |  |  | 待对照 |
| 3181 | `emit-endpoint.test.mjs:4` | import | createNode — 从 ./node-model.mjs 导入 |  |  | 待对照 |
| 3182 | `emit-endpoint.test.mjs:6` | test | wireguard endpoint emit — 字段完整时应输出 type/tag/system/address/private_key/peers |  |  | 待对照 |
| 3183 | `emit-endpoint.test.mjs:14` | test | pre_shared_key 透传 — peers[0].pre_shared_key 为 psk |  |  | 待对照 |
| 3184 | `emit-endpoint.test.mjs:19` | test | 非 wireguard 抛错 — trojan 节点调用 emitEndpoint 抛 /wireguard/ |  |  | 待对照 |
| 3185 | `emit-outbound.mjs:1` | import | node-fields.mjs 归一化函数 — normalizeHopInterval、normalizeHopPorts、normalizeRealityShortId、normalizeUtlsFingerprint、normalizeVlessFlow |  |  | 待对照 |
| 3186 | `emit-outbound.mjs:8` | export | TRANSPORT_TYPES — 合法传输类型集合 ws/http/grpc/httpupgrade/quic |  |  | 待对照 |
| 3187 | `emit-outbound.mjs:10` | function | hostList — 把 host 字符串或数组整理成去空白非空列表 |  |  | 待对照 |
| 3188 | `emit-outbound.mjs:11` | branch | null/undefined — 返回 undefined |  |  | 待对照 |
| 3189 | `emit-outbound.mjs:12` | branch | 拆分与 trim — 数组直接用，字符串按逗号拆，逐项 trim 并过滤空值 |  |  | 待对照 |
| 3190 | `emit-outbound.mjs:13` | default | 空列表 — 没有有效项时返回 undefined |  |  | 待对照 |
| 3191 | `emit-outbound.mjs:15` | function | headersWithoutHost — 去掉 Host（大小写不敏感）后的 headers |  |  | 待对照 |
| 3192 | `emit-outbound.mjs:16` | branch | 非对象 — 返回 undefined |  |  | 待对照 |
| 3193 | `emit-outbound.mjs:17` | branch | 过滤 host — Object.entries 过滤 key 小写为 host |  |  | 待对照 |
| 3194 | `emit-outbound.mjs:18` | default | 剩余为空 — 返回 undefined |  |  | 待对照 |
| 3195 | `emit-outbound.mjs:20` | function | hostFromHeaders — 从 headers 取 Host 或 host |  |  | 待对照 |
| 3196 | `emit-outbound.mjs:22` | export | buildTransport — 按传输类型只输出 sing-box 1.13 合法字段 |  |  | 待对照 |
| 3197 | `emit-outbound.mjs:23` | branch | 无传输/tcp — 返回 undefined |  |  | 待对照 |
| 3198 | `emit-outbound.mjs:24` | branch | switch(t.type) — 按类型分派 ws/http/grpc/httpupgrade/quic |  |  | 待对照 |
| 3199 | `emit-outbound.mjs:25` | branch | ws 分支 — 构造 { type: ws } |  |  | 待对照 |
| 3200 | `emit-outbound.mjs:29` | branch | early data 正则 — path 里 ?ed=N 的形式 |  |  | 待对照 |
| 3201 | `emit-outbound.mjs:30` | branch | 匹配到 ed — 剥离 query 并写 max_early_data 与 header 名 |  |  | 待对照 |
| 3202 | `emit-outbound.mjs:33` | default | early_data_header_name — 固定 Sec-WebSocket-Protocol |  |  | 待对照 |
| 3203 | `emit-outbound.mjs:35` | branch | path — 非空才写 |  |  | 待对照 |
| 3204 | `emit-outbound.mjs:36` | branch | headers — 有键才写 |  |  | 待对照 |
| 3205 | `emit-outbound.mjs:37` | branch | max_early_data 直传 — t.max_early_data 存在时写入 |  |  | 待对照 |
| 3206 | `emit-outbound.mjs:38` | branch | early_data_header_name 直传 — 存在时写入 |  |  | 待对照 |
| 3207 | `emit-outbound.mjs:41` | branch | http 分支 — 构造 { type: http } |  |  | 待对照 |
| 3208 | `emit-outbound.mjs:43` | branch | host — t.host 或 headers.Host 经 hostList |  |  | 待对照 |
| 3209 | `emit-outbound.mjs:45` | branch | path — 非空才写 |  |  | 待对照 |
| 3210 | `emit-outbound.mjs:46` | branch | method — 非空才写 |  |  | 待对照 |
| 3211 | `emit-outbound.mjs:47` | branch | headers — 去掉 Host 后非空才写 |  |  | 待对照 |
| 3212 | `emit-outbound.mjs:51` | branch | grpc 分支 — 构造 { type: grpc } |  |  | 待对照 |
| 3213 | `emit-outbound.mjs:54` | default | service_name — t.service_name 或 t.path（v2rayN 写法） |  |  | 待对照 |
| 3214 | `emit-outbound.mjs:55` | branch | 去前导斜杠 — replace(/^\/+/, '') |  |  | 待对照 |
| 3215 | `emit-outbound.mjs:58` | branch | httpupgrade 分支 — 构造 { type: httpupgrade } |  |  | 待对照 |
| 3216 | `emit-outbound.mjs:60` | branch | 单 host — t.host 或 headers.Host |  |  | 待对照 |
| 3217 | `emit-outbound.mjs:61` | branch | host 规范化 — 数组取第一项再转字符串 |  |  | 待对照 |
| 3218 | `emit-outbound.mjs:62` | branch | path — 非空才写 |  |  | 待对照 |
| 3219 | `emit-outbound.mjs:63` | branch | headers — 去掉 Host 后非空才写 |  |  | 待对照 |
| 3220 | `emit-outbound.mjs:67` | branch | quic 分支 — 仅返回 { type: quic } |  |  | 待对照 |
| 3221 | `emit-outbound.mjs:69` | default | 未知传输类型 — 返回 undefined（按 tcp 处理，兜底老记录） |  |  | 待对照 |
| 3222 | `emit-outbound.mjs:90` | export | buildTls — 生成 tls 块，含 REALITY 与 uTLS 约束 |  |  | 待对照 |
| 3223 | `emit-outbound.mjs:91` | branch | 未启用 TLS — 返回 undefined |  |  | 待对照 |
| 3224 | `emit-outbound.mjs:93` | branch | server_name — 存在才写 |  |  | 待对照 |
| 3225 | `emit-outbound.mjs:94` | branch | alpn — http1 传输强制只留 http/1.1 |  |  | 待对照 |
| 3226 | `emit-outbound.mjs:95` | branch | REALITY 分支 — tls.reality.enabled 时进入 |  |  | 待对照 |
| 3227 | `emit-outbound.mjs:97` | branch | public_key — 存在才写 |  |  | 待对照 |
| 3228 | `emit-outbound.mjs:99` | function | normalizeRealityShortId — 归一 short_id，过滤 null 这类老值 |  |  | 待对照 |
| 3229 | `emit-outbound.mjs:100` | branch | short_id — 非 undefined 才写 |  |  | 待对照 |
| 3230 | `emit-outbound.mjs:102` | default | reality utls 强制 — reality 硬约束必须带 utls |  |  | 待对照 |
| 3231 | `emit-outbound.mjs:103` | default | fingerprint 兜底 — normalize 结果为空时用 chrome |  |  | 待对照 |
| 3232 | `emit-outbound.mjs:107` | branch | 非 QUIC 的 utls — 未 QUIC 且 utls.enabled 时写 utls |  |  | 待对照 |
| 3233 | `emit-outbound.mjs:110` | default | insecure — 恒为 true（REALITY 分支除外） |  |  | 待对照 |
| 3234 | `emit-outbound.mjs:114` | function | base — 公共字段 tag/server/server_port |  |  | 待对照 |
| 3235 | `emit-outbound.mjs:115` | function | withTransport — buildTransport 有结果才挂 transport |  |  | 待对照 |
| 3236 | `emit-outbound.mjs:116` | constant | HTTP1_TRANSPORTS — ws 与 httpupgrade 需要 http/1.1 |  |  | 待对照 |
| 3237 | `emit-outbound.mjs:118` | function | withTls — 按已生成的传输类型决定是否 http1 限 alpn |  |  | 待对照 |
| 3238 | `emit-outbound.mjs:123` | constant | QUIC — { quic: true } 选项 |  |  | 待对照 |
| 3239 | `emit-outbound.mjs:125` | constant | EMITTERS — 按节点类型分派的出站生成器表 |  |  | 待对照 |
| 3240 | `emit-outbound.mjs:126` | function | EMITTERS.shadowsocks — method/password |  |  | 待对照 |
| 3241 | `emit-outbound.mjs:128` | branch | plugin — 存在才写 plugin |  |  | 待对照 |
| 3242 | `emit-outbound.mjs:130` | branch | plugin_opts — 存在才写 |  |  | 待对照 |
| 3243 | `emit-outbound.mjs:134` | function | EMITTERS.vmess — uuid、alter_id 默认 0、security 默认 auto |  |  | 待对照 |
| 3244 | `emit-outbound.mjs:135` | function | EMITTERS.vless — uuid，flow 归一后写入 |  |  | 待对照 |
| 3245 | `emit-outbound.mjs:138` | function | normalizeVlessFlow — 老 flow（如 -udp443）归一 |  |  | 待对照 |
| 3246 | `emit-outbound.mjs:139` | branch | flow — 非空才写 |  |  | 待对照 |
| 3247 | `emit-outbound.mjs:142` | function | EMITTERS.trojan — password + transport + tls |  |  | 待对照 |
| 3248 | `emit-outbound.mjs:143` | function | EMITTERS.anytls — password + tls，无 transport |  |  | 待对照 |
| 3249 | `emit-outbound.mjs:144` | function | EMITTERS.hysteria2 — password + tls(QUIC)，处理 obfs 与端口跳跃 |  |  | 待对照 |
| 3250 | `emit-outbound.mjs:145` | function | withTls(...QUIC) — QUIC 出站不写 utls |  |  | 待对照 |
| 3251 | `emit-outbound.mjs:146` | branch | obfs — 存在才写 |  |  | 待对照 |
| 3252 | `emit-outbound.mjs:148` | function | normalizeHopPorts — 归一 server_ports |  |  | 待对照 |
| 3253 | `emit-outbound.mjs:149` | branch | server_ports — 非空才写 |  |  | 待对照 |
| 3254 | `emit-outbound.mjs:151` | branch | hop_interval — 归一后非空才写 |  |  | 待对照 |
| 3255 | `emit-outbound.mjs:157` | branch | disable_chrome_parrot — 两种字段名任一为 true 才写 |  |  | 待对照 |
| 3256 | `emit-outbound.mjs:162` | function | EMITTERS.socks — 只写版本与账号密码 |  |  | 待对照 |
| 3257 | `emit-outbound.mjs:164` | default | version — 缺省 5，非 5 才写 |  |  | 待对照 |
| 3258 | `emit-outbound.mjs:165` | branch | username — 存在才写 |  |  | 待对照 |
| 3259 | `emit-outbound.mjs:166` | branch | password — 存在才写 |  |  | 待对照 |
| 3260 | `emit-outbound.mjs:170` | function | EMITTERS.http — 住宅代理 http，账号密码 + withTls |  |  | 待对照 |
| 3261 | `emit-outbound.mjs:176` | function | EMITTERS.tuic — uuid/password + congestion_control + tls(QUIC) |  |  | 待对照 |
| 3262 | `emit-outbound.mjs:178` | branch | congestion_control — 存在才写 |  |  | 待对照 |
| 3263 | `emit-outbound.mjs:183` | export | emitOutbound — 统一入口：选生成器、写 detour |  |  | 待对照 |
| 3264 | `emit-outbound.mjs:184` | branch | wireguard — 抛错要求用 emitEndpoint |  |  | 待对照 |
| 3265 | `emit-outbound.mjs:185` | function | emitter 查找 — EMITTERS[node.type] |  |  | 待对照 |
| 3266 | `emit-outbound.mjs:186` | branch | 无生成器 — 抛错 no outbound emitter |  |  | 待对照 |
| 3267 | `emit-outbound.mjs:190` | branch | detour — node.detour 为非空字符串时写入 out.detour |  |  | 待对照 |
| 3268 | `emit-outbound.mjs:191` | field | out — 返回生成的出站对象 |  |  | 待对照 |
| 3269 | `emit-outbound.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 3270 | `emit-outbound.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 3271 | `emit-outbound.test.mjs:3` | import | emitOutbound — 从 ./emit-outbound.mjs 导入 |  |  | 待对照 |
| 3272 | `emit-outbound.test.mjs:4` | import | createNode — 从 ./node-model.mjs 导入 |  |  | 待对照 |
| 3273 | `emit-outbound.test.mjs:5` | import | parseShareLink — 从 ./sharelink.mjs 导入 |  |  | 待对照 |
| 3274 | `emit-outbound.test.mjs:7` | test | shadowsocks emit — 基础字段与 plugin/plugin_opts 透传 |  |  | 待对照 |
| 3275 | `emit-outbound.test.mjs:14` | test | vmess emit 带 ws + tls — type/uuid/alter_id/security，transport 与 tls.insecure |  |  | 待对照 |
| 3276 | `emit-outbound.test.mjs:23` | test | ws/httpupgrade + TLS 的 alpn 限 http/1.1 — 3x-ui 链接 alpn=h2,http/1.1,h3 被改，grpc/TCP+tls/trojan 对应断言 |  |  | 待对照 |
| 3277 | `emit-outbound.test.mjs:42` | test | QUIC 出站不写 utls — hysteria2/tuic 无 utls，非 QUIC 的 vless 仍写 |  |  | 待对照 |
| 3278 | `emit-outbound.test.mjs:53` | test | 证书校验一律跳过 — trojan 无 insecure 也写 true；REALITY 不写 insecure |  |  | 待对照 |
| 3279 | `emit-outbound.test.mjs:60` | test | vless reality 强制补 utls — flow 透传、reality public_key、utls.enabled 与 chrome 指纹 |  |  | 待对照 |
| 3280 | `emit-outbound.test.mjs:69` | test | hysteria2 obfs / tuic emit — obfs 对象、congestion_control、alpn h3 |  |  | 待对照 |
| 3281 | `emit-outbound.test.mjs:77` | test | wireguard 走 emitOutbound 抛错 — 抛 /endpoint/ |  |  | 待对照 |
| 3282 | `emit-outbound.test.mjs:82` | test | socks emit 只出版本/账号/密码 — 无 tls/transport，匿名不写空字段，version 5 不写 |  |  | 待对照 |
| 3283 | `emit-outbound.test.mjs:97` | test | 老节点 short_id null 与 flow -udp443 归一 — short_id 不写、flow 变 vision、direct flow 丢弃 |  |  | 待对照 |
| 3284 | `emit-outbound.test.mjs:107` | test | 旧 unsafe 指纹归一为 chrome — tls.utls.fingerprint 为 chrome |  |  | 待对照 |
| 3285 | `emit-outbound.test.mjs:113` | test | hysteria2 端口跳跃三种来源 — Clash ports、链接 mport、端口位范围 → server_ports/hop_interval；写坏的不带 |  |  | 待对照 |
| 3286 | `emit-transport.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 3287 | `emit-transport.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 3288 | `emit-transport.test.mjs:3` | import | buildTransport — 从 ./emit-outbound.mjs 导入 |  |  | 待对照 |
| 3289 | `emit-transport.test.mjs:4` | import | emitEndpoint — 从 ./emit-endpoint.mjs 导入 |  |  | 待对照 |
| 3290 | `emit-transport.test.mjs:6` | test | grpc 只输出 service_name — path 里的 serviceName 去前导 /，headers 忽略 |  |  | 待对照 |
| 3291 | `emit-transport.test.mjs:11` | test | http 的 host 列表与 headers 归并 — headers.Host 逗号拆成数组，其它 header 保留 |  |  | 待对照 |
| 3292 | `emit-transport.test.mjs:18` | test | ws 保留 path/headers 并拆 early data — ?ed=2048 拆成 max_early_data 与 header 名 |  |  | 待对照 |
| 3293 | `emit-transport.test.mjs:25` | test | httpupgrade 单 host；quic 无字段；tcp/xhttp 不输出 — undefined 断言 |  |  | 待对照 |
| 3294 | `emit-transport.test.mjs:32` | test | emitEndpoint 裸 IP 补前缀 — 10.0.0.2→/32、fd00::2→/128、已带前缀不动 |  |  | 待对照 |
| 3295 | `failover-core.mjs:10` | import | test-url.mjs — kernelTestUrl、normalizeExpectedStatus |  |  | 待对照 |
| 3296 | `failover-core.mjs:13` | constant | RECHECK_DELAY_MS — 10000ms，当前页签不通后复查间隔 |  |  | 待对照 |
| 3297 | `failover-core.mjs:18` | constant | REJECT_RETRY_MS — 60000ms，兜底拒绝状态下的复查间隔 |  |  | 待对照 |
| 3298 | `failover-core.mjs:20` | export | laneRole — index 0 为 primary，其余 backup-N |  |  | 待对照 |
| 3299 | `failover-core.mjs:21` | function | sameOrder — 两个数组长度与逐项相同 |  |  | 待对照 |
| 3300 | `failover-core.mjs:23` | export | freshLane — 由页签定义生成初始运行状态 |  |  | 待对照 |
| 3301 | `failover-core.mjs:24` | field | lane 基本字段 — id/name/index/mode/ref/subTag |  |  | 待对照 |
| 3302 | `failover-core.mjs:26` | default | health 初值 — mode empty 为 down，其余 unknown；failStreak 0、upSince/kernelNow/confirmed 为 null |  |  | 待对照 |
| 3303 | `failover-core.mjs:31` | export | initFailoverState — 由定义 + 上一份状态 + 落盘关联初始化组状态 |  |  | 待对照 |
| 3304 | `failover-core.mjs:33` | branch | lanes 初始化 — def.lanes 非数组按空数组，逐项 freshLane |  |  | 待对照 |
| 3305 | `failover-core.mjs:35` | branch | hintLane（prev） — 上一份 currentLaneId 仍存在则沿用 |  |  | 待对照 |
| 3306 | `failover-core.mjs:36` | default | hintLane（saved） — 否则用落盘 laneId，再否则 null |  |  | 待对照 |
| 3307 | `failover-core.mjs:41` | field | order — 当前页签 id 顺序 |  |  | 待对照 |
| 3308 | `failover-core.mjs:42` | default | prevOrder — prev.laneOrder 或 saved.laneOrder，老记录为 null |  |  | 待对照 |
| 3309 | `failover-core.mjs:43` | default | carried — 继承 prev/saved 的 reorder 待办 |  |  | 待对照 |
| 3310 | `failover-core.mjs:44` | branch | reorder 规整 — 对象则取 since/reason/evaluated，否则 null |  |  | 待对照 |
| 3311 | `failover-core.mjs:45` | branch | 顺序变化 — prevOrder 与 order 不同（或将相同视为变）时重建待办 |  |  | 待对照 |
| 3312 | `failover-core.mjs:46` | field | reorder 重建 — { since: now, reason: priority-changed, evaluated: false } |  |  | 待对照 |
| 3313 | `failover-core.mjs:47` | command | 日志 — 记录页签顺序变化的 [failover] 日志 |  |  | 待对照 |
| 3314 | `failover-core.mjs:48` | branch | 无顺序信息 — 有 saved 且无 reorder 时记为 order-unknown 待办 |  |  | 待对照 |
| 3315 | `failover-core.mjs:49` | field | reorder order-unknown — reason 为 order-unknown、evaluated false |  |  | 待对照 |
| 3316 | `failover-core.mjs:51` | field | state 主体 — id/tag/rejectTag/settings 等运行状态 |  |  | 待对照 |
| 3317 | `failover-core.mjs:52` | default | rejectTag/settings — 缺省为空串与空对象 |  |  | 待对照 |
| 3318 | `failover-core.mjs:53` | field | lanes/laneOrder/reorder — 写入 state |  |  | 待对照 |
| 3319 | `failover-core.mjs:55` | default | currentLaneId/currentSince — hintLane 与 prev/saved 时刻，仅作提示 |  |  | 待对照 |
| 3320 | `failover-core.mjs:56` | default | lastSwitch — prev 或 saved 的 lastSwitch |  |  | 待对照 |
| 3321 | `failover-core.mjs:57` | default | status/paused 等 — status pending、paused 空串、lastRoundAt/nextRoundAt/lastRoundId 0、lastRoundResult 空 |  |  | 待对照 |
| 3322 | `failover-core.mjs:58` | default | primaryUpSince/nodes 等 — primaryUpSince null、nodes {}、inFlight false、lastError 空 |  |  | 待对照 |
| 3323 | `failover-core.mjs:60` | function | initFailoverState 返回 — 返回 { state, logs } |  |  | 待对照 |
| 3324 | `failover-core.mjs:64` | export | persistedOf — 需要落盘的字段：laneId/at/lastSwitch/laneOrder/reorder |  |  | 待对照 |
| 3325 | `failover-core.mjs:66` | export | laneById — 按 id 找页签，找不到 null |  |  | 待对照 |
| 3326 | `failover-core.mjs:68` | export | laneForNow — 内核当前选择对应哪个页签 |  |  | 待对照 |
| 3327 | `failover-core.mjs:69` | branch | 无 now 或为拒绝 — 返回 null |  |  | 待对照 |
| 3328 | `failover-core.mjs:71` | branch | 记录的当前页签引用匹配 — hinted.ref === kernelNow 时返回 hinted |  |  | 待对照 |
| 3329 | `failover-core.mjs:72` | branch | 按顺序找 ref — state.lanes.find(ref === kernelNow) |  |  | 待对照 |
| 3330 | `failover-core.mjs:75` | function | nowOf — 取 proxies[tag].now 字符串，否则空串 |  |  | 待对照 |
| 3331 | `failover-core.mjs:79` | export | recheckTargets — 复查轮要测的节点 |  |  | 待对照 |
| 3332 | `failover-core.mjs:81` | branch | 无当前页签或空页签 — 返回空数组 |  |  | 待对照 |
| 3333 | `failover-core.mjs:82` | branch | selector 页签 — 只看用户选中且有效的那个节点 |  |  | 待对照 |
| 3334 | `failover-core.mjs:84` | branch | picked 有效性 — 有效返回 [picked]，否则空 |  |  | 待对照 |
| 3335 | `failover-core.mjs:86` | branch | 其他页签 — 返回全部有效节点 |  |  | 待对照 |
| 3336 | `failover-core.mjs:91` | export | rejectTargets — 兜底拒绝时每个页签强制测一个候选 |  |  | 待对照 |
| 3337 | `failover-core.mjs:93` | branch | 遍历 lanes — 逐页签收集候选 |  |  | 待对照 |
| 3338 | `failover-core.mjs:94` | branch | 空页签或无有效节点 — 跳过 |  |  | 待对照 |
| 3339 | `failover-core.mjs:95` | function | picked — 有 subTag 时读子组当前选中 |  |  | 待对照 |
| 3340 | `failover-core.mjs:96` | branch | 候选选择 — picked 有效用 picked，否则第一个有效节点 |  |  | 待对照 |
| 3341 | `failover-core.mjs:112` | export | roundPlan — 一轮之前的探测计划 |  |  | 待对照 |
| 3342 | `failover-core.mjs:115` | branch | 父组缺失 — 返回 { skip: parent-missing } |  |  | 待对照 |
| 3343 | `failover-core.mjs:117` | branch | 引用不匹配 — 页签 ref 不在父组 all 或缺 proxies 条目时 skip kernel-mismatch |  |  | 待对照 |
| 3344 | `failover-core.mjs:118` | branch | 拒绝出站缺失 — rejectTag 不在父组时 kernel-mismatch |  |  | 待对照 |
| 3345 | `failover-core.mjs:119` | function | url — kernelTestUrl(s.testUrl \|\| '') |  |  | 待对照 |
| 3346 | `failover-core.mjs:120` | default | intervalMs — Number(s.intervalMs) 或默认 300000 |  |  | 待对照 |
| 3347 | `failover-core.mjs:121` | branch | recheckRound — state.recheckPending 为真 |  |  | 待对照 |
| 3348 | `failover-core.mjs:122` | branch | inReject — nowOf(proxies, tag) 等于 rejectTag |  |  | 待对照 |
| 3349 | `failover-core.mjs:123` | default | manualAt — state.manualRecheckAt 或 0 |  |  | 待对照 |
| 3350 | `failover-core.mjs:124` | field | forced — 复查轮节点 + 拒绝轮候选节点集合 |  |  | 待对照 |
| 3351 | `failover-core.mjs:126` | branch | candidatesOnly — 拒绝态、非手动、距上次整组盘点不足间隔时只测候选 |  |  | 待对照 |
| 3352 | `failover-core.mjs:127` | field | state.planFull — 本轮是否整组盘点 |  |  | 待对照 |
| 3353 | `failover-core.mjs:128` | branch | tags — 候选轮用 forced，否则全部有效节点去重 |  |  | 待对照 |
| 3354 | `failover-core.mjs:130` | branch | 手动重测项 — 非 forced 的节点 force true、since manualAt、priority interactive |  |  | 待对照 |
| 3355 | `failover-core.mjs:131` | branch | force — 是否在 forced 集合内 |  |  | 待对照 |
| 3356 | `failover-core.mjs:133` | branch | since — forced 时取该节点失败时刻或 lastRoundAt，否则 0 |  |  | 待对照 |
| 3357 | `failover-core.mjs:136` | branch | 复查轮的 critical 优先级 — 非强制且 recheckRound 时 priority critical |  |  | 待对照 |
| 3358 | `failover-core.mjs:137` | field | probe 项 — { tag, force, since } |  |  | 待对照 |
| 3359 | `failover-core.mjs:140` | default | expected — normalizeExpectedStatus 结果或空串（不限） |  |  | 待对照 |
| 3360 | `failover-core.mjs:141` | field | roundPlan 返回 — url、expected（非空才带）、timeoutMs 默认 5000、intervalMs、recheckRound、probes |  |  | 待对照 |
| 3361 | `failover-core.mjs:145` | export | recordProbes — 把本轮结果写入 state.nodes，附 round id |  |  | 待对照 |
| 3362 | `failover-core.mjs:149` | function | okNodesOf — 页签有效节点中本轮通过的 |  |  | 待对照 |
| 3363 | `failover-core.mjs:153` | export | laneObservation — 该页签这轮要读内核什么 |  |  | 待对照 |
| 3364 | `failover-core.mjs:154` | branch | 不读 — 无测速地址、空页签或单节点返回 null |  |  | 待对照 |
| 3365 | `failover-core.mjs:155` | branch | selector — 返回 { subTag, reselect: false } |  |  | 待对照 |
| 3366 | `failover-core.mjs:156` | branch | 多节点有通过 — 返回 reselect true，否则 null |  |  | 待对照 |
| 3367 | `failover-core.mjs:159` | export | needsLatestHistory — 内核选中节点不在通过列表时需要读最新历史 |  |  | 待对照 |
| 3368 | `failover-core.mjs:163` | export | assessLane — 判定页签健康并写回 lane |  |  | 待对照 |
| 3369 | `failover-core.mjs:166` | branch | 空页签 — health down，返回 null |  |  | 待对照 |
| 3370 | `failover-core.mjs:167` | branch | 无测速地址 — health unknown |  |  | 待对照 |
| 3371 | `failover-core.mjs:168` | field | rs — 有效节点对应的结果数组 |  |  | 待对照 |
| 3372 | `failover-core.mjs:170` | branch | allFailed — 有结果且全部 ok === false |  |  | 待对照 |
| 3373 | `failover-core.mjs:171` | branch | single 页签 — 有通过 up、全失败 down、否则 unknown |  |  | 待对照 |
| 3374 | `failover-core.mjs:176` | branch | selector 页签 — 只看用户选中节点结果 |  |  | 待对照 |
| 3375 | `failover-core.mjs:180` | field | lane.confirmed — kernelNow 存在即为 true |  |  | 待对照 |
| 3376 | `failover-core.mjs:181` | branch | selector health — 结果 ok true/false 分别 up/down，否则 unknown |  |  | 待对照 |
| 3377 | `failover-core.mjs:184` | branch | 多节点无通过 — 全失败 down，否则 unknown |  |  | 待对照 |
| 3378 | `failover-core.mjs:186` | field | lane.kernelNow — observed.now 或 null |  |  | 待对照 |
| 3379 | `failover-core.mjs:190` | branch | kernelFresh 计算 — 内核选中不在通过列表时判断历史是否新鲜 |  |  | 待对照 |
| 3380 | `failover-core.mjs:193` | function | Date.parse — 解析历史时间 |  |  | 待对照 |
| 3381 | `failover-core.mjs:196` | branch | 新鲜判定 — 历史时间不早于本轮开始前 1 秒，或晚于本轮失败时刻 |  |  | 待对照 |
| 3382 | `failover-core.mjs:198` | field | lane.confirmed — kernelNow 在通过列表或 kernelFresh |  |  | 待对照 |
| 3383 | `failover-core.mjs:199` | branch | lane.health — confirmed 为 up，否则 unknown |  |  | 待对照 |
| 3384 | `failover-core.mjs:200` | command | 日志 — 未确认时输出 [failover] 页签说明 |  |  | 待对照 |
| 3385 | `failover-core.mjs:203` | function | unknownAbove — 是否有比给定页签更靠前的未知页签 |  |  | 待对照 |
| 3386 | `failover-core.mjs:204` | function | settleReorder — 落定重排待办：清空并记日志 |  |  | 待对照 |
| 3387 | `failover-core.mjs:206` | command | 日志 — 输出按页签顺序重选已落定 |  |  | 待对照 |
| 3388 | `failover-core.mjs:210` | function | settleIfDone — 当前已是新顺序第一个通过页签时落定或标记已判断 |  |  | 待对照 |
| 3389 | `failover-core.mjs:211` | branch | 无待办 — 直接返回 |  |  | 待对照 |
| 3390 | `failover-core.mjs:213` | branch | 当前页签非 up — 返回 |  |  | 待对照 |
| 3391 | `failover-core.mjs:214` | branch | preferred — 第一个 up 页签 |  |  | 待对照 |
| 3392 | `failover-core.mjs:215` | branch | 不是当前或上面有未知 — 返回 |  |  | 待对照 |
| 3393 | `failover-core.mjs:216` | branch | nothingAbove — 上方只有空页签或没有更靠前页签 |  |  | 待对照 |
| 3394 | `failover-core.mjs:217` | branch | 落定或标记 — priority-changed 才真落定，order-unknown 记 evaluated |  |  | 待对照 |
| 3395 | `failover-core.mjs:223` | export | decideRound — 根据健康与顺序决定是否切换 |  |  | 待对照 |
| 3396 | `failover-core.mjs:226` | default | restorePrimary — settings.restorePrimary 非 false 即开 |  |  | 待对照 |
| 3397 | `failover-core.mjs:227` | default | holdMs — recoveryHoldMs 或 0 |  |  | 待对照 |
| 3398 | `failover-core.mjs:228` | field | current — laneForNow(state, parentNow) |  |  | 待对照 |
| 3399 | `failover-core.mjs:229` | branch | 同步当前页签 — current.id 与记录不同则更新 currentLaneId |  |  | 待对照 |
| 3400 | `failover-core.mjs:233` | branch | 无当前页签 — currentLaneId 置 null |  |  | 待对照 |
| 3401 | `failover-core.mjs:237` | branch | upSince — up 时延续，否则清空（未知与失败都打断） |  |  | 待对照 |
| 3402 | `failover-core.mjs:239` | branch | failStreak — down 累加、up 归零、unknown 不变 |  |  | 待对照 |
| 3403 | `failover-core.mjs:243` | branch | primaryUpSince — 主用 up 时延续，否则清空 |  |  | 待对照 |
| 3404 | `failover-core.mjs:246` | function | firstUp — 除指定 id 外第一个 up 页签 |  |  | 待对照 |
| 3405 | `failover-core.mjs:247` | branch | anyUnknown — 是否存在 unknown 页签 |  |  | 待对照 |
| 3406 | `failover-core.mjs:259` | branch | 有待办且当前页签存在 — 按新顺序选目标 |  |  | 待对照 |
| 3407 | `failover-core.mjs:262` | branch | preferred 即当前 — 调用 settleIfDone |  |  | 待对照 |
| 3408 | `failover-core.mjs:264` | branch | 首次 priority-changed — 直接目标 preferred，reason priority-changed，reorderMove true |  |  | 待对照 |
| 3409 | `failover-core.mjs:266` | branch | preferred 是主用 — 关着恢复后切回则落定，否则标记 evaluated |  |  | 待对照 |
| 3410 | `failover-core.mjs:269` | branch | 备用恢复 — 未判断或已连续通过满 holdMs 则切，否则标记 evaluated |  |  | 待对照 |
| 3411 | `failover-core.mjs:272` | field | state.reorder.evaluated — 标记已判断 |  |  | 待对照 |
| 3412 | `failover-core.mjs:279` | branch | 当前页签 up — 恢复后切回：主用 up 且满 holdMs 时切回 |  |  | 待对照 |
| 3413 | `failover-core.mjs:283` | branch | 当前页签 down 且复查轮 — 换到第一个通过页签 |  |  | 待对照 |
| 3414 | `failover-core.mjs:286` | branch | 全部失败 — 无候选且无 unknown 时切兜底拒绝，reason all-failed |  |  | 待对照 |
| 3415 | `failover-core.mjs:288` | branch | 无当前页签 — 选第一个 up 页签 |  |  | 待对照 |
| 3416 | `failover-core.mjs:290` | branch | 初始恢复 — reason 为 recovered（父组在拒绝）或 initial；全失败切拒绝 |  |  | 待对照 |
| 3417 | `failover-core.mjs:292` | field | decision — currentId/target/reason/reorderMove/recheckRound |  |  | 待对照 |
| 3418 | `failover-core.mjs:297` | function | decideRound 返回 — 返回 { decision, logs } |  |  | 待对照 |
| 3419 | `failover-core.mjs:301` | export | needsSwitch — 目标 ref 存在且与父组当前不同才需要切 |  |  | 待对照 |
| 3420 | `failover-core.mjs:305` | export | finishRound — 收尾：应用切换结果、更新状态、返回摘要 |  |  | 待对照 |
| 3421 | `failover-core.mjs:310` | branch | 切换成功 — outcome.now 为字符串时更新关联 |  |  | 待对照 |
| 3422 | `failover-core.mjs:311` | field | from — { laneId, ref: parentNow } |  |  | 待对照 |
| 3423 | `failover-core.mjs:313` | field | currentSince — 更新为 at |  |  | 待对照 |
| 3424 | `failover-core.mjs:314` | field | lastSwitch — { at, from, to, reason } |  |  | 待对照 |
| 3425 | `failover-core.mjs:317` | branch | reorderMove 且待办存在 — 标记 evaluated |  |  | 待对照 |
| 3426 | `failover-core.mjs:318` | command | 日志 — 记录 from → to 切换 |  |  | 待对照 |
| 3427 | `failover-core.mjs:319` | branch | 切换失败 — outcome.error 时保留状态、记录 lastError |  |  | 待对照 |
| 3428 | `failover-core.mjs:322` | command | 日志 — 记录切换失败原因 |  |  | 待对照 |
| 3429 | `failover-core.mjs:323` | branch | 同一出站只改关联 — target.ref 即 parentNow 时只挪 currentLaneId |  |  | 待对照 |
| 3430 | `failover-core.mjs:328` | command | 日志 — 记录关联改到页签、出站不变 |  |  | 待对照 |
| 3431 | `failover-core.mjs:332` | branch | moved — 是否已切换或目标出站与当前相同 |  |  | 待对照 |
| 3432 | `failover-core.mjs:333` | field | recheckPending — 当前页签 down 或复查轮仍 unknown 时置真 |  |  | 待对照 |
| 3433 | `failover-core.mjs:334` | function | settleIfDone — 收尾时再判定重排是否落定 |  |  | 待对照 |
| 3434 | `failover-core.mjs:338` | branch | status 映射 — kernelSel 为 rejectTag 或无当前页签→reject；up→ok/backup；down→failing；否则 unknown |  |  | 待对照 |
| 3435 | `failover-core.mjs:341` | field | lastRoundAt — 本轮开始时刻 |  |  | 待对照 |
| 3436 | `failover-core.mjs:343` | branch | lastFullRoundAt — planFull 非 false 时更新为 startedAt |  |  | 待对照 |
| 3437 | `failover-core.mjs:344` | field | lastRoundResult — switched 原因或 kept |  |  | 待对照 |
| 3438 | `failover-core.mjs:346` | branch | unconfirmed — 存在 confirmed === false 的页签 |  |  | 待对照 |
| 3439 | `failover-core.mjs:347` | function | finishRound 返回 — result（switched/unconfirmed/recheck/status/lanes）与 logs |  |  | 待对照 |
| 3440 | `failover-core.mjs:351` | export | roundIntervalOf — 间隔下限 5000，默认 300000 |  |  | 待对照 |
| 3441 | `failover-core.mjs:352` | export | nextRoundDelay — 根据本轮摘要计算下一轮延迟 |  |  | 待对照 |
| 3442 | `failover-core.mjs:354` | branch | skip — min(10000, intervalMs) |  |  | 待对照 |
| 3443 | `failover-core.mjs:355` | branch | recheck — min(RECHECK_DELAY_MS, intervalMs) |  |  | 待对照 |
| 3444 | `failover-core.mjs:356` | branch | unconfirmed — min(10000, intervalMs) |  |  | 待对照 |
| 3445 | `failover-core.mjs:357` | branch | reject — min(REJECT_RETRY_MS, intervalMs) |  |  | 待对照 |
| 3446 | `failover-core.mjs:358` | default | 正常间隔 — 返回 intervalMs |  |  | 待对照 |
| 3447 | `flip.mjs:1` | import | createHash — node:crypto，用于开关 tag |  |  | 待对照 |
| 3448 | `flip.mjs:2` | import | withoutShareGuard — 从 ./client-routes.mjs 导入 |  |  | 待对照 |
| 3449 | `flip.mjs:17` | export | FLIP_TAG_PREFIX — 常量 obflip- |  |  | 待对照 |
| 3450 | `flip.mjs:18` | export | FLIP_FALLBACK_TAG — 常量 obflip-fallback |  |  | 待对照 |
| 3451 | `flip.mjs:19` | export | FLIP_BYPASS_PREFIX — 常量 obflip-byp- |  |  | 待对照 |
| 3452 | `flip.mjs:20` | export | FLIP_DIR_NAME — 常量 flip |  |  | 待对照 |
| 3453 | `flip.mjs:22` | export | isFlipTag — 字符串且以 obflip- 开头 |  |  | 待对照 |
| 3454 | `flip.mjs:23` | export | isFlipBypassTag — 字符串且以 obflip-byp- 开头 |  |  | 待对照 |
| 3455 | `flip.mjs:27` | export | flipFlagTag — 按站点集 id（或 name）sha256 前 12 位十六进制生成 tag |  |  | 待对照 |
| 3456 | `flip.mjs:28` | export | flipBypassTag — 旁路 tag：obflip-byp-<geoTag> |  |  | 待对照 |
| 3457 | `flip.mjs:34` | export | FLIP_NEED_PREFIX — 常量 obflip-need- |  |  | 待对照 |
| 3458 | `flip.mjs:35` | export | flipNeedTag — 入内核白名单 tag：obflip-need-<geoTag> |  |  | 待对照 |
| 3459 | `flip.mjs:36` | export | FLIP_NEED_ALL — obflip-need-all |  |  | 待对照 |
| 3460 | `flip.mjs:37` | export | FLIP_NEED_FAKEIP — obflip-need-fakeip |  |  | 待对照 |
| 3461 | `flip.mjs:38` | export | FLIP_NEED_CIDR — obflip-need-cidr |  |  | 待对照 |
| 3462 | `flip.mjs:39` | export | FLIP_NEED_FIXED — 三份固定 tag 数组 |  |  | 待对照 |
| 3463 | `flip.mjs:40` | export | isFlipNeedTag — 字符串且以 obflip-need- 开头 |  |  | 待对照 |
| 3464 | `flip.mjs:43` | export | flipFlagMap — 名称 → 开关 tag 的 Map |  |  | 待对照 |
| 3465 | `flip.mjs:45` | branch | activePolicies 遍历 — 每个生效站点集写入 name→flipFlagTag |  |  | 待对照 |
| 3466 | `flip.mjs:46` | branch | 兜底 — 兜底名称映射到 FLIP_FALLBACK_TAG |  |  | 待对照 |
| 3467 | `flip.mjs:52` | export | FLIP_FLAG_ON — source 文件内容：network tcp/udp 命中一切 |  |  | 待对照 |
| 3468 | `flip.mjs:53` | export | FLIP_FLAG_OFF — source 文件内容：永远不会命中的 obflip-off.invalid |  |  | 待对照 |
| 3469 | `flip.mjs:54` | export | flipFlagContent — on 为真返回 ON，否则 OFF |  |  | 待对照 |
| 3470 | `flip.mjs:59` | constant | FLIP_BYPASS_PLACEHOLDER — 占位地址 192.0.2.255/32 与 2001:db8:ffff::ffff/128 |  |  | 待对照 |
| 3471 | `flip.mjs:60` | export | flipPlaceholderSource — 生成含占位 ip_cidr 的 source 内容 |  |  | 待对照 |
| 3472 | `flip.mjs:63` | constant | FLIP_PLACEHOLDER_SRS_BASE64 — 内嵌编译后的占位 .srs 字节（46 字节） |  |  | 待对照 |
| 3473 | `flip.mjs:66` | export | andRule — 构造 logical/and 规则，过滤空子规则后附 tail |  |  | 待对照 |
| 3474 | `flip.mjs:72` | export | flipFlagOfRule — 找出规则内唯一的开关 tag |  |  | 待对照 |
| 3475 | `flip.mjs:73` | branch | 非 logical/and — 返回空串 |  |  | 待对照 |
| 3476 | `flip.mjs:76` | branch | 单个开关子规则 — rule_set 长度为 1、是 flip tag 非 bypass、且只有该键时返回 tag |  |  | 待对照 |
| 3477 | `flip.mjs:80` | export | flattenFlipRule — 按开关状态展平规则，OFF 返回 null |  |  | 待对照 |
| 3478 | `flip.mjs:82` | function | withoutShareGuard — 先去掉终端分流的共享网络守卫 |  |  | 待对照 |
| 3479 | `flip.mjs:84` | branch | isOn — flipState 为 true 或该 tag 为真 |  |  | 待对照 |
| 3480 | `flip.mjs:85` | branch | flag — flipFlagOfRule(rule) |  |  | 待对照 |
| 3481 | `flip.mjs:86` | branch | 无开关 — 处理兜底单条规则或原样返回 |  |  | 待对照 |
| 3482 | `flip.mjs:89` | branch | 兜底单条 { rule_set: [tag] } — 非 logical、单个 flip tag 时按开关决定 |  |  | 待对照 |
| 3483 | `flip.mjs:90` | branch | 开关 OFF — 返回 null |  |  | 待对照 |
| 3484 | `flip.mjs:97` | branch | 带开关规则 OFF — 返回 null |  |  | 待对照 |
| 3485 | `flip.mjs:98` | field | tail — 拆出 type/mode/rules 之外的动作字段 |  |  | 待对照 |
| 3486 | `flip.mjs:102` | branch | 合并子规则 — 跳过开关子规则，其余 Object.assign |  |  | 待对照 |
| 3487 | `flip.mjs:106` | function | flattenFlipRule 返回 — 合并后的普通规则 + tail |  |  | 待对照 |
| 3488 | `flip.mjs:110` | export | flipFlagStates — 按类别表计算每个开关状态 |  |  | 待对照 |
| 3489 | `flip.mjs:112` | branch | 非直连即 ON — classes 中没有该名称时为 false，否则 classes[name] !== direct |  |  | 待对照 |
| 3490 | `flip.mjs:117` | export | flipBypassCandidates — 所有站点集引用的 geoip-* 集合，去重保序 |  |  | 待对照 |
| 3491 | `flip.mjs:120` | branch | geoip 过滤 — /^geoip-/ 的 ruleset 加入 Set |  |  | 待对照 |
| 3492 | `flip.mjs:122` | function | flipBypassCandidates 返回 — 返回候选数组 |  |  | 待对照 |
| 3493 | `flip.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 3494 | `flip.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 3495 | `flip.test.mjs:3` | import | buildConfig — 从 ./config.mjs 导入 |  |  | 待对照 |
| 3496 | `flip.test.mjs:4` | import | createNode — 从 ./node-model.mjs 导入 |  |  | 待对照 |
| 3497 | `flip.test.mjs:5` | import | routing-model.mjs — noDomainGuard、normalizeRouting、splitNoDomainGuard |  |  | 待对照 |
| 3498 | `flip.test.mjs:6` | import | flip.mjs 导出 — FLIP_FALLBACK_TAG、andRule、flattenFlipRule、flipBypassCandidates、flipFlagMap、flipFlagStates、flipFlagTag、isFlipTag |  |  | 待对照 |
| 3499 | `flip.test.mjs:8` | constant | nodes — 单个 shadowsocks 测试节点 |  |  | 待对照 |
| 3500 | `flip.test.mjs:9` | constant | groups — 香港-自动 urltest 组 |  |  | 待对照 |
| 3501 | `flip.test.mjs:10` | constant | routing — 三个站点集：Google/国内/纯IP，fallbackDefault direct |  |  | 待对照 |
| 3502 | `flip.test.mjs:18` | function | profileOf — 构造测试档案 |  |  | 待对照 |
| 3503 | `flip.test.mjs:25` | function | build — 调用 buildConfig，rulesetDir 固定 /opt/open-box/data/rulesets |  |  | 待对照 |
| 3504 | `flip.test.mjs:26` | constant | conf — normalizeRouting(routing) |  |  | 待对照 |
| 3505 | `flip.test.mjs:27` | constant | G — Google 的开关 tag |  |  | 待对照 |
| 3506 | `flip.test.mjs:28` | constant | CN — 国内的开关 tag |  |  | 待对照 |
| 3507 | `flip.test.mjs:29` | constant | IP — 纯IP 的开关 tag |  |  | 待对照 |
| 3508 | `flip.test.mjs:31` | test | 开关 tag 生成与映射 — 按 id 取值、改名调序不变、兜底固定、flipFlagStates 与 bypass 候选 |  |  | 待对照 |
| 3509 | `flip.test.mjs:45` | test | 热切换是唯一结构 — 裸档案/带老开关键/FakeIP 档案都生成成对规则与兜底开关规则集，final 指直连 |  |  | 待对照 |
| 3510 | `flip.test.mjs:56` | test | 热切换 + FakeIP 规则顺序 — 占位规则与 AAAA 回空挂开关、排在真实解析器前，dns/route/inbounds 与选择无关 |  |  | 待对照 |
| 3511 | `flip.test.mjs:85` | test | 生成配置与此刻选择无关 — 不同 selections 下 dns/route/inbounds 逐字节相同 |  |  | 待对照 |
| 3512 | `flip.test.mjs:93` | test | 热切换 DNS 规则成对 — 每个域名站点集两支都写、代理侧只有一组解析器、兜底成对、final 直连 |  |  | 待对照 |
| 3513 | `flip.test.mjs:126` | test | 热切换路由规则 — 站点集出口前插挂开关的拒绝、兜底两条挂兜底开关、终端分流按出口处理、开关规则集路径 |  |  | 待对照 |
| 3514 | `flip.test.mjs:161` | test | 入口旁路动态集 — 有 nft 重定向时每个 geoip 一份 binary 动态集；纯 tun 无 obflip-byp- |  |  | 待对照 |
| 3515 | `flip.test.mjs:175` | test | flattenFlipRule 行为 — OFF 跳过、ON 展平、兜底单条按开关、不含开关规则原样 |  |  | 待对照 |
| 3516 | `flip.test.mjs:190` | test | 档案不含切换重启键 — DEFAULT_PROFILE 无 restartOnFlip；老键读取即删并回写；配置仍生成热切换结构 |  |  | 待对照 |
| 3517 | `groups.mjs:1` | import | FALLBACK_TAG — 从 ./routing-model.mjs 导入兜底站点集 tag 常量 |  |  | 待对照 |
| 3518 | `groups.mjs:6` | constant | UNKNOWN_REGION_GROUP — 模块级常量，值为「其他地区」，避开兜底站点集出站 tag「其他」 |  |  | 待对照 |
| 3519 | `groups.mjs:8` | export | groupNodesByRegion — 导出函数 groupNodesByRegion(nodes, options = {})，按地区首段聚合节点成组，返回 { groups } |  |  | 待对照 |
| 3520 | `groups.mjs:8` | function | groupNodesByRegion — 函数体 8-28 行 |  |  | 待对照 |
| 3521 | `groups.mjs:9` | default | groupType — options.groupType 缺省为 'urltest' |  |  | 待对照 |
| 3522 | `groups.mjs:12` | branch | for (const node of nodes) — 遍历入参节点 |  |  | 待对照 |
| 3523 | `groups.mjs:15` | field | region — 按 ' \| ' 取最后一段再按 '-' 取首段，剥离订阅名前缀 |  |  | 待对照 |
| 3524 | `groups.mjs:16` | branch | if (!byRegion.has(region)) — 首次出现的地区建数组并压入 order |  |  | 待对照 |
| 3525 | `groups.mjs:22` | branch | order.map — 按出现顺序生成组对象 { name, type, nodeTags } |  |  | 待对照 |
| 3526 | `groups.mjs:23` | branch | region === FALLBACK_TAG ? UNKNOWN_REGION_GROUP : region — 兜底地区改名为「其他地区」，节点名不动 |  |  | 待对照 |
| 3527 | `groups.mjs:27` | branch | return { groups } — 返回组数组 |  |  | 待对照 |
| 3528 | `groups.mjs:30` | export | buildProxyGroupModel — 导出函数 buildProxyGroupModel(nodes, options = {}) |  |  | 待对照 |
| 3529 | `groups.mjs:30` | function | buildProxyGroupModel — 函数体 30-33 行 |  |  | 待对照 |
| 3530 | `groups.mjs:32` | branch | return { regionGroups, allGroupTags } — 返回区域组与全部组名（用于站点集出站引用） |  |  | 待对照 |
| 3531 | `groups.test.mjs:1` | import | node:assert/strict — 测试断言 |  |  | 待对照 |
| 3532 | `groups.test.mjs:2` | import | node:test — 测试运行器 |  |  | 待对照 |
| 3533 | `groups.test.mjs:3` | import | groupNodesByRegion, buildProxyGroupModel — 从 ./groups.mjs 导入被测函数 |  |  | 待对照 |
| 3534 | `groups.test.mjs:4` | import | createNode — 从 ./node-model.mjs 导入 createNode 构造测试节点 |  |  | 待对照 |
| 3535 | `groups.test.mjs:6` | function | mk — 测试辅助：用 createNode 造 trojan 节点（a.com:443，带 password 与 tls） |  |  | 待对照 |
| 3536 | `groups.test.mjs:8` | test | groupNodesByRegion 按区域首段聚合,默认 urltest — 断言默认 groupType 为 urltest 且 nodeTags 按输入顺序聚合 |  |  | 待对照 |
| 3537 | `groups.test.mjs:16` | test | groupNodesByRegion 支持 select 组类型 — 断言 groupType: 'select' 透传到组对象 |  |  | 待对照 |
| 3538 | `groups.test.mjs:21` | test | buildProxyGroupModel 汇总所有区域组名 — 断言 allGroupTags 与 regionGroups 长度 |  |  | 待对照 |
| 3539 | `groups.test.mjs:27` | test | 空输入 — 空数组输入返回 groups: [] |  |  | 待对照 |
| 3540 | `groups.test.mjs:31` | test | 带订阅名前缀的节点仍按地区分组 — 「破晓 \| 香港-01」「备用 \| 香港-01」归为同一组香港，共 2 个节点 |  |  | 待对照 |
| 3541 | `groups.test.mjs:42` | test | 认不出国别的节点分到「其他地区」组 — tag 为「其他-01」「破晓 \| 其他-02」归组「其他地区」，避免与兜底站点集出站 tag 冲突 |  |  | 待对照 |
| 3542 | `hot-swap.mjs:4` | constant | GROUP_TYPES — Set(['selector','urltest'])，判定出站是否为组 |  |  | 待对照 |
| 3543 | `hot-swap.mjs:5` | function | isGroup — 对象 type 属于 GROUP_TYPES 且 outbounds 为数组 |  |  | 待对照 |
| 3544 | `hot-swap.mjs:8` | export | canonical — 导出函数 canonical(value)，键排序后的 JSON 字符串，用于跨版本配置比较 |  |  | 待对照 |
| 3545 | `hot-swap.mjs:9` | branch | Array.isArray(value) — 数组递归序列化 |  |  | 待对照 |
| 3546 | `hot-swap.mjs:10` | branch | value && typeof value === 'object' — 对象按键排序并过滤 undefined 值后序列化 |  |  | 待对照 |
| 3547 | `hot-swap.mjs:13` | branch | JSON.stringify(value === undefined ? null : value) — 标量分支，undefined 记作 null |  |  | 待对照 |
| 3548 | `hot-swap.mjs:18` | function | outboundKey — selector 出站比较键：剔除 default 字段后再 canonical |  |  | 待对照 |
| 3549 | `hot-swap.mjs:19` | branch | o.type === 'selector' — selector 忽略 default 差异，避免误重建组 |  |  | 待对照 |
| 3550 | `hot-swap.mjs:23` | function | entriesOf — 把 config.outbounds 与 config.endpoints 合成 tag → { kind, value } 的 Map |  |  | 待对照 |
| 3551 | `hot-swap.mjs:25` | branch | for (const o of config.outbounds \|\| []) — 登记 kind=outbound |  |  | 待对照 |
| 3552 | `hot-swap.mjs:26` | branch | for (const e of config.endpoints \|\| []) — 登记 kind=endpoint |  |  | 待对照 |
| 3553 | `hot-swap.mjs:29` | function | dependenciesOf — 组的成员 outbounds 加 detour 组成依赖列表 |  |  | 待对照 |
| 3554 | `hot-swap.mjs:34` | export | planOutboundUpdate — 导出函数 planOutboundUpdate(deployed, fresh)，算出在线替换出站/endpoint 的计划或 { error } |  |  | 待对照 |
| 3555 | `hot-swap.mjs:37` | branch | kindChanged — 同名 tag 在 endpoint 与普通出站之间变类型则无法在线换 |  |  | 待对照 |
| 3556 | `hot-swap.mjs:38` | branch | if (kindChanged.length) return { error } — 返回「出站类型在 endpoint 和普通出站之间变了」错误 |  |  | 待对照 |
| 3557 | `hot-swap.mjs:39` | branch | changed — 新增或 outboundKey 不同的 tag 集合 |  |  | 待对照 |
| 3558 | `hot-swap.mjs:40` | branch | removed — 旧配置有、新配置没有的 tag |  |  | 待对照 |
| 3559 | `hot-swap.mjs:42` | constant | touched — changed 与 removed 的并集，作为级联重建起点 |  |  | 待对照 |
| 3560 | `hot-swap.mjs:43` | branch | for (let grew = true; grew;) — 级联扩散：成员被换/删的组一起重建 |  |  | 待对照 |
| 3561 | `hot-swap.mjs:46` | branch | if (touched.has(tag) \|\| !isGroup(a.value)) continue — 已处理或非组则跳过 |  |  | 待对照 |
| 3562 | `hot-swap.mjs:47` | branch | a.value.outbounds.some((m) => touched.has(m)) — 组内成员被触及则加入 changed 并置 grew |  |  | 待对照 |
| 3563 | `hot-swap.mjs:57` | function | visit — DFS 拓扑排序，按依赖先建，同时检测环 |  |  | 待对照 |
| 3564 | `hot-swap.mjs:58` | branch | state === 'done' — 已排序节点直接返回 null |  |  | 待对照 |
| 3565 | `hot-swap.mjs:59` | branch | state === 'visiting' — 回到访问中的节点即依赖成环，返回环路径 |  |  | 待对照 |
| 3566 | `hot-swap.mjs:61` | branch | for (const dep of dependenciesOf(...)) — 只对本次也要建的依赖递归 |  |  | 待对照 |
| 3567 | `hot-swap.mjs:67` | branch | order.push(tag) — 后序写入创建顺序 |  |  | 待对照 |
| 3568 | `hot-swap.mjs:70` | branch | for (const tag of changed) — 逐 tag 建序 |  |  | 待对照 |
| 3569 | `hot-swap.mjs:72` | branch | if (cycle) return { error } — 返回「出站依赖成环」错误 |  |  | 待对照 |
| 3570 | `hot-swap.mjs:75` | branch | for (const tag of order) — 校验 endpoint 是否依赖本次也要建的出站 |  |  | 待对照 |
| 3571 | `hot-swap.mjs:78` | branch | if (dep) return { error } — 返回「endpoint 依赖这次也要替换的出站」错误 |  |  | 待对照 |
| 3572 | `hot-swap.mjs:84` | function | visitRemove — 删除顺序：被依赖的组成员先删 |  |  | 待对照 |
| 3573 | `hot-swap.mjs:88` | branch | removedSet.has(other) && dependenciesOf(...).includes(tag) — 递归先处理引用该 tag 的待删组 |  |  | 待对照 |
| 3574 | `hot-swap.mjs:92` | branch | for (const tag of removed) visitRemove(tag) — 生成 removeOrder |  |  | 待对照 |
| 3575 | `hot-swap.mjs:93` | branch | return { endpoints, outbounds, remove, created, replaced } — 成功时返回完整定义与 tag 列表（endpoints/outbounds 按依赖序） |  |  | 待对照 |
| 3576 | `hot-swap.mjs:103` | export | withOutbounds — 导出函数 withOutbounds(deployed, fresh)：替换出站/endpoint，其余顶层键原样保留 |  |  | 待对照 |
| 3577 | `hot-swap.mjs:105` | branch | for (const key of Object.keys(deployed)) — 按旧配置键序拷贝 |  |  | 待对照 |
| 3578 | `hot-swap.mjs:109` | default | out.outbounds = fresh.outbounds \|\| [] — 旧配置无 outbounds 时补空数组 |  |  | 待对照 |
| 3579 | `hot-swap.mjs:110` | branch | Array.isArray(fresh.endpoints) && fresh.endpoints.length — 有 endpoint 才写入 |  |  | 待对照 |
| 3580 | `hot-swap.mjs:115` | export | configRestartKeys — 导出函数 configRestartKeys(deployed, fresh)：返回出站/endpoint 以外发生变化的顶层键 |  |  | 待对照 |
| 3581 | `hot-swap.mjs:117` | branch | filter(key !== 'outbounds' && key !== 'endpoints' && canonical 不同) — 排除可热换的两段，其余差异即需重启 |  |  | 待对照 |
| 3582 | `hot-swap.mjs:128` | export | swapPlan — 导出函数 swapPlan({ running, next } = {})：App 本机刷新订阅的热切换计划，返回 { ok: true, ... } 或 { ok: false, reason } |  |  | 待对照 |
| 3583 | `hot-swap.mjs:129` | default | before — running.config 缺省为 {} |  |  | 待对照 |
| 3584 | `hot-swap.mjs:130` | default | after — next.config 缺省为 {} |  |  | 待对照 |
| 3585 | `hot-swap.mjs:132` | branch | if (keys.length) return { ok: false, reason } — 出站以外配置变了只能重启内核 |  |  | 待对照 |
| 3586 | `hot-swap.mjs:134` | branch | if (plan.error) return { ok: false, reason } — 转发 planOutboundUpdate 的错误 |  |  | 待对照 |
| 3587 | `hot-swap.mjs:135` | default | filesBefore — running.ruleFiles 缺省为 {} |  |  | 待对照 |
| 3588 | `hot-swap.mjs:136` | default | filesAfter — next.ruleFiles 缺省为 {} |  |  | 待对照 |
| 3589 | `hot-swap.mjs:138` | branch | writeFiles — 内容变化的规则集文件 tag（内核回成功后再写） |  |  | 待对照 |
| 3590 | `hot-swap.mjs:139` | branch | return { ok: true, endpoints, outbounds, remove, created, replaced, writeFiles } — 成功返回 tag 列表，供 PUT /openbox/outbounds 按序取定义 |  |  | 待对照 |
| 3591 | `icon-index.mjs:5` | import | fs — node:fs，用于读取 resources/icons.json.gz |  |  | 待对照 |
| 3592 | `icon-index.mjs:6` | import | zlib — node:zlib，gunzip 解压索引 |  |  | 待对照 |
| 3593 | `icon-index.mjs:7` | import | fileURLToPath — node:url，把 import.meta.url 转成路径 |  |  | 待对照 |
| 3594 | `icon-index.mjs:9` | constant | ICON_INDEX_FILE — 随包图标索引路径 ../resources/icons.json.gz |  |  | 待对照 |
| 3595 | `icon-index.mjs:12` | export | normalizeIconCode — 导出函数 normalizeIconCode(code)：国家码大写，globe:/misc:/brand: 前缀与 id 小写 |  |  | 待对照 |
| 3596 | `icon-index.mjs:14` | branch | if (!value) return '' — 空值返回空串 |  |  | 待对照 |
| 3597 | `icon-index.mjs:15` | branch | /^(globe\|misc\|brand):(.+)$/i — 带前缀的代码拆分后统一小写 |  |  | 待对照 |
| 3598 | `icon-index.mjs:16` | branch | prefixed ? ... : value.toUpperCase() — 无前缀按国家代码大写 |  |  | 待对照 |
| 3599 | `icon-index.mjs:20` | export | loadIconIndex — 导出函数 loadIconIndex(file = ICON_INDEX_FILE)：读 gz 并 JSON.parse，读不到返回 {} |  |  | 待对照 |
| 3600 | `icon-index.mjs:21` | branch | try { ... } catch { return {} } — 文件缺失/损坏时静默降级为空索引，不让同步失败 |  |  | 待对照 |
| 3601 | `icon-index.mjs:23` | branch | index && typeof index === 'object' ? index : {} — 非对象结果也降级为空索引 |  |  | 待对照 |
| 3602 | `icon-index.mjs:30` | export | iconsFor — 导出函数 iconsFor(codes, index = loadIconIndex())：按代码取 SVG 原文，未命中的代码不出现 |  |  | 待对照 |
| 3603 | `icon-index.mjs:32` | branch | for (const code of codes) — 逐代码规范化后查表 |  |  | 待对照 |
| 3604 | `icon-index.mjs:34` | branch | if (key && typeof index[key] === 'string') — 仅收录字符串值，重复代码自然去重 |  |  | 待对照 |
| 3605 | `icon-index.test.mjs:1` | import | node:assert/strict — 测试断言 |  |  | 待对照 |
| 3606 | `icon-index.test.mjs:2` | import | node:fs — 读取随包索引文件做字节比对 |  |  | 待对照 |
| 3607 | `icon-index.test.mjs:3` | import | node:test — 测试运行器 |  |  | 待对照 |
| 3608 | `icon-index.test.mjs:4` | import | buildIconIndex, encodeIconIndex — 从 ../../scripts/gen-icon-index.mjs 导入索引生成逻辑 |  |  | 待对照 |
| 3609 | `icon-index.test.mjs:5` | import | ICON_INDEX_FILE, iconsFor, loadIconIndex, normalizeIconCode — 从 ./icon-index.mjs 导入被测函数 |  |  | 待对照 |
| 3610 | `icon-index.test.mjs:7` | test | 随包的图标索引和前端图标源文件一致 — 现场生成索引与 resources/icons.json.gz 字节比较，过期即失败 |  |  | 待对照 |
| 3611 | `icon-index.test.mjs:12` | test | 四类图标都在,键的写法和前端一致 — 断言 HK、globe:earth-meridians、misc:pin、brand:google 均为 <svg 开头，brand:huggingface 用品牌色填充 |  |  | 待对照 |
| 3612 | `icon-index.test.mjs:22` | test | 按代码取:写法不分大小写,只回用到的,不认识的没有 — normalizeIconCode 大小写归一；iconsFor 去重并过滤未知代码；索引不存在时返回 {} |  |  | 待对照 |
| 3613 | `mrs.mjs:29` | constant | MRS_MAGIC — [0x4d,0x52,0x53,0x01] 即 "MRS\x01" |  |  | 待对照 |
| 3614 | `mrs.mjs:30` | constant | MRS_BEHAVIOR — { domain: 0, ipcidr: 1, classical: 2 }，classical 没有二进制体 |  |  | 待对照 |
| 3615 | `mrs.mjs:32` | export | looksLikeZstd — 导出函数 looksLikeZstd(buf)：判断 zstd 魔数 28 b5 2f fd |  |  | 待对照 |
| 3616 | `mrs.mjs:35` | export | looksLikeMrs — 导出函数 looksLikeMrs(buf)：判断是否以 MRS\x01 开头 |  |  | 待对照 |
| 3617 | `mrs.mjs:39` | function | class Reader — 顺序读取器，所有多字节数按大端解析 |  |  | 待对照 |
| 3618 | `mrs.mjs:40` | function | Reader.constructor — 保存 buf 并把 pos 置 0 |  |  | 待对照 |
| 3619 | `mrs.mjs:44` | function | Reader.bytes — 取 n 字节并推进 pos |  |  | 待对照 |
| 3620 | `mrs.mjs:45` | branch | if (n < 0 \|\| this.pos + n > this.buf.length) throw — 越界抛「.mrs 文件不完整」 |  |  | 待对照 |
| 3621 | `mrs.mjs:50` | function | Reader.u8 — 读 1 字节 |  |  | 待对照 |
| 3622 | `mrs.mjs:54` | function | Reader.i64 — 读 int64BE，超 2^53 视为文件损坏 |  |  | 待对照 |
| 3623 | `mrs.mjs:59` | branch | if (!Number.isSafeInteger(v) \|\| v < 0) throw — 长度不合法抛错 |  |  | 待对照 |
| 3624 | `mrs.mjs:68` | function | bitAt — 按位取位：uint64 大端存放、word 内从最低位数起，越界当 0 |  |  | 待对照 |
| 3625 | `mrs.mjs:70` | branch | if (idx >= bytes.length) return 0 — leaves 表只长到最后一个叶子，越界即 0 |  |  | 待对照 |
| 3626 | `mrs.mjs:74` | constant | POPCNT — 256 项字节 popcount 表，避免逐位统计 |  |  | 待对照 |
| 3627 | `mrs.mjs:75` | branch | for (let i = 1; i < 256; i++) — 递推填充 POPCNT |  |  | 待对照 |
| 3628 | `mrs.mjs:79` | function | buildRank — 每个 word 之前 1 的个数的前缀表（rank 预计算，避免平方级） |  |  | 待对照 |
| 3629 | `mrs.mjs:91` | function | rankInWord — 一个 word 内 [0,bits) 的 1 的个数 |  |  | 待对照 |
| 3630 | `mrs.mjs:101` | function | rank1 — 位图 [0,i) 内 1 的个数 = 前缀表 + 字内 rank |  |  | 待对照 |
| 3631 | `mrs.mjs:107` | function | select1 — 第 i 个 1（从 0 数）所在的位，二分查前缀表后再字内扫描 |  |  | 待对照 |
| 3632 | `mrs.mjs:116` | branch | if (word < 0) throw — 位图损坏 |  |  | 待对照 |
| 3633 | `mrs.mjs:133` | branch | throw new Error('.mrs 位图损坏') — 扫描未命中同样视为损坏 |  |  | 待对照 |
| 3634 | `mrs.mjs:137` | function | domainSetKeys — succinct trie 遍历，回调输出所有 key（倒序存储） |  |  | 待对照 |
| 3635 | `mrs.mjs:141` | branch | if (bitAt(leaves, nodeId)) onKey(key) — 叶子节点产出一条域名 |  |  | 待对照 |
| 3636 | `mrs.mjs:143` | branch | if (bitAt(bitmapBytes, bmIdx)) return — bitmap 位为 1 表示无子节点，回溯 |  |  | 待对照 |
| 3637 | `mrs.mjs:145` | branch | traverse(nextNodeId, select1(...) + 1) — 递归进入子节点，key 压入 labels[bmIdx - nodeId] |  |  | 待对照 |
| 3638 | `mrs.mjs:147` | branch | key.pop() — 回溯时弹出当前标签 |  |  | 待对照 |
| 3639 | `mrs.mjs:154` | function | readDomainSet — 读 domain 体：版本 + leaves 位图 + labelBitmap + labels |  |  | 待对照 |
| 3640 | `mrs.mjs:155` | branch | if (r.u8() !== 1) throw — 域名表版本不是 1 报错 |  |  | 待对照 |
| 3641 | `mrs.mjs:163` | constant | decoder — TextDecoder 解码 labels 字节 |  |  | 待对照 |
| 3642 | `mrs.mjs:167` | branch | for (let i = 0; i < key.length; i++) buf[i] = key[key.length-1-i] — 倒序还原域名 |  |  | 待对照 |
| 3643 | `mrs.mjs:168` | branch | out.push(decoder.decode(buf)) — 收集解出的域名 |  |  | 待对照 |
| 3644 | `mrs.mjs:173` | function | ipFromBytes — 16 字节转 IP；::ffff: 形式判为 IPv4 |  |  | 待对照 |
| 3645 | `mrs.mjs:182` | function | ipToString — IP 转字符串；IPv6 压缩最长连续 0 段 |  |  | 待对照 |
| 3646 | `mrs.mjs:188` | branch | for (let i = 0; i < 8; i++) — 寻找最长连续 0 段 |  |  | 待对照 |
| 3647 | `mrs.mjs:198` | branch | if (bestLen < 2) return hex.join(':') — 不足两段不压缩 |  |  | 待对照 |
| 3648 | `mrs.mjs:202` | function | ipToBigInt — IP → BigInt（v4 按 8 位、v6 按 16 位累加） |  |  | 待对照 |
| 3649 | `mrs.mjs:209` | function | bigIntToIp — BigInt → { v4, parts } |  |  | 待对照 |
| 3650 | `mrs.mjs:217` | function | rangeToCidrs — 起止地址区间拆成最少的 CIDR 前缀 |  |  | 待对照 |
| 3651 | `mrs.mjs:223` | branch | while (start <= end) — 逐块对齐切分 |  |  | 待对照 |
| 3652 | `mrs.mjs:228` | branch | if (start % block !== 0n \|\| start + block - 1n > end) break — 找最大对齐块 |  |  | 待对照 |
| 3653 | `mrs.mjs:233` | branch | if (out.length > 100000) break — 病态输入护栏 |  |  | 待对照 |
| 3654 | `mrs.mjs:238` | function | readIpCidrSet — 读 ipcidr 体：版本 + 区间条数，每段 16+16 字节 |  |  | 待对照 |
| 3655 | `mrs.mjs:239` | branch | if (r.u8() !== 1) throw — IP 表版本不是 1 报错 |  |  | 待对照 |
| 3656 | `mrs.mjs:242` | branch | for (let i = 0; i < count; i++) — 逐区间展开成 CIDR |  |  | 待对照 |
| 3657 | `mrs.mjs:252` | export | decodeMrs — 导出函数 decodeMrs(payload)：解码已 zstd 解压的 .mrs，返回 { behavior, count, parsed } |  |  | 待对照 |
| 3658 | `mrs.mjs:254` | branch | if (!looksLikeMrs(buf)) throw — 魔数不对报错 |  |  | 待对照 |
| 3659 | `mrs.mjs:256` | branch | r.bytes(4) — 跳过魔数 |  |  | 待对照 |
| 3660 | `mrs.mjs:257` | field | behavior — 1 字节 behavior（domain/ipcidr/classical） |  |  | 待对照 |
| 3661 | `mrs.mjs:258` | field | count — int64 条数，仅用于核对 |  |  | 待对照 |
| 3662 | `mrs.mjs:259` | field | extra — 预留段长度 |  |  | 待对照 |
| 3663 | `mrs.mjs:260` | branch | if (extra > 0) r.bytes(extra) — 跳过预留段 |  |  | 待对照 |
| 3664 | `mrs.mjs:262` | default | out — 五个字段默认空数组：domain / domain_suffix / domain_keyword / domain_regex / ip_cidr |  |  | 待对照 |
| 3665 | `mrs.mjs:263` | branch | behavior === MRS_BEHAVIOR.domain — 域名表分支 |  |  | 待对照 |
| 3666 | `mrs.mjs:269` | branch | if (key.startsWith('+.')) suffixes.add(key.slice(2)) — 先收集后缀集合用于去重 |  |  | 待对照 |
| 3667 | `mrs.mjs:272` | branch | out.domain_suffix.push(key.slice(2)) — +.example.com 归 domain_suffix |  |  | 待对照 |
| 3668 | `mrs.mjs:275` | branch | key.includes('*') — 含 * 的 key 转成单层通配正则放入 domain_regex |  |  | 待对照 |
| 3669 | `mrs.mjs:277` | branch | else if (!suffixes.has(key)) out.domain.push(key) — 精确项与后缀重复时丢弃 |  |  | 待对照 |
| 3670 | `mrs.mjs:280` | branch | behavior === MRS_BEHAVIOR.ipcidr — IP 表分支 |  |  | 待对照 |
| 3671 | `mrs.mjs:283` | branch | else throw — classical 类型无可用名单，报错 |  |  | 待对照 |
| 3672 | `mrs.mjs:285` | branch | return { behavior, count, parsed: out } — 返回解码结果 |  |  | 待对照 |
| 3673 | `mrs.test.mjs:1` | import | node:assert/strict — 测试断言 |  |  | 待对照 |
| 3674 | `mrs.test.mjs:2` | import | node:test — 测试运行器 |  |  | 待对照 |
| 3675 | `mrs.test.mjs:3` | import | readFileSync — node:fs，读取 fixtures 下的 .mrs |  |  | 待对照 |
| 3676 | `mrs.test.mjs:4` | import | zstdDecompressSync — node:zlib，测试里先解压得到 MRS 字节 |  |  | 待对照 |
| 3677 | `mrs.test.mjs:5` | import | decodeMrs, looksLikeMrs, looksLikeZstd — 从 ./mrs.mjs 导入被测函数 |  |  | 待对照 |
| 3678 | `mrs.test.mjs:9` | function | fixture — 读取 ./fixtures/<name>.mrs（meta-rules-dat 真实样本，336 字节）并 zstd 解压 |  |  | 待对照 |
| 3679 | `mrs.test.mjs:12` | test | domain 类型:+.x 归后缀,只写精确名的归 domain — geosite-tesla：behavior=0、count=11，domain 为空，含 tesla.com 等后缀 |  |  | 待对照 |
| 3680 | `mrs.test.mjs:24` | test | ipcidr 类型:起止地址还原成 CIDR,v4 v6 都要对 — geoip-telegram：behavior=1、count=12，含 149.154.160.0/20、91.108.4.0/22、2a0a:f280::/32 |  |  | 待对照 |
| 3681 | `mrs.test.mjs:36` | test | 认得出 zstd 和 MRS 的魔数 — 压缩态只认 zstd，解压后才是 MRS；普通文本两者皆 false |  |  | 待对照 |
| 3682 | `mrs.test.mjs:44` | test | 不是 .mrs、或者是 classical 的,报错说清楚 — 普通文本抛「不是 .mrs」；behavior=2 抛 classical 错误 |  |  | 待对照 |
| 3683 | `mrs.test.mjs:50` | test | 文件被截断时报错,不吐出半份名单 — 截掉末尾 20 字节后 decodeMrs 抛「不完整」 |  |  | 待对照 |
| 3684 | `name-guard.mjs:6` | import | chainNodes — 从 ./chain-proxy.mjs 导入，取链式代理出站 |  |  | 待对照 |
| 3685 | `name-guard.mjs:7` | import | normalizeRouting — 从 ./routing-model.mjs 导入，归一站点集与兜底 |  |  | 待对照 |
| 3686 | `name-guard.mjs:8` | import | normalizeGroups — 从 ./user-groups.mjs 导入，归一节点组/内置出口 |  |  | 待对照 |
| 3687 | `name-guard.mjs:12` | export | outboundNameOwners — 导出函数 outboundNameOwners({...})：列出每个出站名的使用者 { name, kind, label } |  |  | 待对照 |
| 3688 | `name-guard.mjs:13` | field | subName — 订阅 id → 名称 Map，用于节点标签文案 |  |  | 待对照 |
| 3689 | `name-guard.mjs:15` | branch | for (const n of nodes) — 节点登记为 kind=node，带订阅名 label |  |  | 待对照 |
| 3690 | `name-guard.mjs:16` | branch | if (!n \|\| !n.tag) continue — 跳过空节点/空 tag |  |  | 待对照 |
| 3691 | `name-guard.mjs:20` | branch | for (const n of chainNodes({ chainProxies })) — 链式代理登记 kind=chain |  |  | 待对照 |
| 3692 | `name-guard.mjs:21` | branch | for (const g of normalizeGroups(groups)) — 节点组登记；g.kind 存在则为 builtin（内置出口），否则 group |  |  | 待对照 |
| 3693 | `name-guard.mjs:22` | branch | const conf = normalizeRouting(routing) — 归一站点集配置 |  |  | 待对照 |
| 3694 | `name-guard.mjs:23` | branch | for (const p of conf.policies) — 站点集登记 kind=policy（停用的也算） |  |  | 待对照 |
| 3695 | `name-guard.mjs:24` | branch | owners.push(conf.fallback) — 兜底站点集也占一个名字 |  |  | 待对照 |
| 3696 | `name-guard.mjs:29` | export | findNameConflicts — 导出函数 findNameConflicts(owners)：按名字归组，返回 [{ name, owners }] |  |  | 待对照 |
| 3697 | `name-guard.mjs:32` | branch | if (!byName.has(o.name)) byName.set(o.name, []) — 按名字聚合同名使用者 |  |  | 待对照 |
| 3698 | `name-guard.mjs:37` | branch | if (list.length < 2) continue — 只有一个使用者不算撞名 |  |  | 待对照 |
| 3699 | `name-guard.mjs:38` | branch | if (list.every((o) => o.kind === 'node')) continue — 节点与节点重名自动加 -2，不算冲突 |  |  | 待对照 |
| 3700 | `name-guard.mjs:45` | export | describeNameConflict — 导出函数 describeNameConflict({ name, owners })：生成撞名说明文案 |  |  | 待对照 |
| 3701 | `name-guard.mjs:46` | branch | [...new Set(owners.map(o => o.label))] — 同类多者只出现一次 |  |  | 待对照 |
| 3702 | `name-guard.mjs:47` | branch | labels.length > 1 ? ... : '两个${labels[0]}同名' — 多类与同类的两种文案 |  |  | 待对照 |
| 3703 | `name-guard.mjs:53` | export | subscriptionNameError — 导出函数 subscriptionNameError({ nodes, subscriptions, groups, routing, chainProxies, subscriptionIds, action = 'refresh' })：能存回 null，否则回一句话 |  |  | 待对照 |
| 3704 | `name-guard.mjs:54` | constant | ids — 本次涉及的订阅 id 集合 |  |  | 待对照 |
| 3705 | `name-guard.mjs:55` | branch | findNameConflicts(outboundNameOwners(...)) — 复用全量使用者列表找冲突 |  |  | 待对照 |
| 3706 | `name-guard.mjs:57` | branch | const mine = nodes.find(...) — 只处理本次订阅的节点 |  |  | 待对照 |
| 3707 | `name-guard.mjs:58` | branch | if (!mine) continue — 冲突不涉及本次订阅则跳过 |  |  | 待对照 |
| 3708 | `name-guard.mjs:59` | branch | const others = ...filter(o => o.kind !== 'node') — 只看非节点类对手（节点间靠 -2 自动去重） |  |  | 待对照 |
| 3709 | `name-guard.mjs:60` | branch | if (!others.length) continue — 没有非节点对手则不算错 |  |  | 待对照 |
| 3710 | `name-guard.mjs:62` | branch | const subLabel = ... — 拼「订阅「X」」或「订阅」 |  |  | 待对照 |
| 3711 | `name-guard.mjs:64` | branch | action === 'save' ? ... : ... — save 与 refresh 两种错误文案（refresh 说明本次更新没保存、旧节点照用） |  |  | 待对照 |
| 3712 | `name-guard.mjs:68` | default | return null — 无冲突返回 null |  |  | 待对照 |
| 3713 | `name-guard.mjs:72` | export | refreshNameError — 导出函数 refreshNameError(input)：订阅刷新（手动/定时/App 本机）场景，固定 action=refresh |  |  | 待对照 |
| 3714 | `name-guard.mjs:76` | export | saveNameError — 导出函数 saveNameError(input, kinds)：保存节点组/站点集/链式代理前，只查本次保存的那几类 |  |  | 待对照 |
| 3715 | `name-guard.mjs:77` | branch | findNameConflicts(...).find(c => c.owners.some(o => kinds.includes(o.kind))) — 命中本次保存类别的冲突 |  |  | 待对照 |
| 3716 | `name-guard.mjs:78` | branch | conflict ? `...不能保存。请换一个名字` : null — 有冲突则拒绝保存 |  |  | 待对照 |
| 3717 | `name-guard.test.mjs:1` | import | node:assert/strict — 测试断言 |  |  | 待对照 |
| 3718 | `name-guard.test.mjs:2` | import | node:test — 测试运行器 |  |  | 待对照 |
| 3719 | `name-guard.test.mjs:3` | import | describeNameConflict, findNameConflicts, outboundNameOwners, refreshNameError, saveNameError, subscriptionNameError — 从 ./name-guard.mjs 导入被测函数 |  |  | 待对照 |
| 3720 | `name-guard.test.mjs:5` | constant | groups — 测试夹具：香港-自动（urltest）、停用的组（enabled: false） |  |  | 待对照 |
| 3721 | `name-guard.test.mjs:6` | constant | routing — 测试夹具：站点集 AI、停用站点集（enabled: false） |  |  | 待对照 |
| 3722 | `name-guard.test.mjs:7` | constant | subscriptions — 测试夹具：订阅 a=甲、b=乙 |  |  | 待对照 |
| 3723 | `name-guard.test.mjs:8` | constant | chainProxies — 测试夹具：链式代理 链-美国 |  |  | 待对照 |
| 3724 | `name-guard.test.mjs:10` | test | 谁在用这个名字 — 节点带订阅名 label、链式代理、节点组、2 个内置出口、站点集含兜底「其他」，停用的也算 |  |  | 待对照 |
| 3725 | `name-guard.test.mjs:23` | test | 撞名:节点和节点之间不算,别的组合都算 — 同 tag HK 两个节点不报，AI/链-美国 报冲突；describeNameConflict 两种文案 |  |  | 待对照 |
| 3726 | `name-guard.test.mjs:34` | test | 刷新订阅能不能存 — 撞节点组给出完整提示；撞兜底「其他」报和站点集同名；别的订阅历史冲突不拦本次刷新 |  |  | 待对照 |
| 3727 | `name-guard.test.mjs:46` | test | 新建 / 改订阅的说法;保存前按这次存的那一类查 — save 文案、saveNameError 按 kinds 过滤，历史冲突不拦本次保存 |  |  | 待对照 |
| 3728 | `node-dns.test.mjs:1` | import | node:assert/strict — 测试断言 |  |  | 待对照 |
| 3729 | `node-dns.test.mjs:2` | import | node:test — 测试运行器 |  |  | 待对照 |
| 3730 | `node-dns.test.mjs:3` | import | nodeDnsServers, normalizeNodeDns, planNodeDns, validateNodeDns, withNodeResolver — 从 ./node-dns.mjs 导入被测函数 |  |  | 待对照 |
| 3731 | `node-dns.test.mjs:5` | test | validateNodeDns:只收 https DoH — 空/null/空 url 返回 null；域名 DoH 缺 bootstrap 报错；http/tls/带用户信息一律拒；bootstrap 必须是 IP；非对象报 must be an object |  |  | 待对照 |
| 3732 | `node-dns.test.mjs:20` | test | nodeDnsServers:域名 DoH 一台 + bootstrap 一台 — tag 形如 dns-sub-<id>，域名 DoH 带 server_port/path/domain_resolver；IP 形态不带 bootstrap；端口路径默认时不写；id 里空格斜杠转下划线 |  |  | 待对照 |
| 3733 | `node-dns.test.mjs:33` | test | planNodeDns / withNodeResolver — 停用订阅不进 bySubscription/servers；服务器是域名才加 domain_resolver，IP 或无解析器 tag 时不加；normalizeNodeDns 去空白并丢空 bootstrap |  |  | 待对照 |
| 3734 | `node-fields.mjs:4` | constant | VLESS_FLOW_VISION — 'xtls-rprx-vision'，sing-box 唯一支持的 vless flow |  |  | 待对照 |
| 3735 | `node-fields.mjs:10` | export | normalizeHopPorts — 导出函数 normalizeHopPorts(value)：hysteria2 端口跳跃归一成 server_ports 的 a:b 形式 |  |  | 待对照 |
| 3736 | `node-fields.mjs:11` | branch | Array.isArray(value) ? value : String(value).split(...) — 数组或按逗号/分号/空白切分的字符串 |  |  | 待对照 |
| 3737 | `node-fields.mjs:15` | branch | if (!m) return [] — 有看不懂的段就整个丢弃（回空数组，按单端口连） |  |  | 待对照 |
| 3738 | `node-fields.mjs:18` | branch | if (a < 1 \|\| b > 65535 \|\| a > b) return [] — 端口越界或倒序同样整段丢弃 |  |  | 待对照 |
| 3739 | `node-fields.mjs:21` | branch | if (out.length === 1 && a === b) return [] — 只有一个端口不算跳跃 |  |  | 待对照 |
| 3740 | `node-fields.mjs:25` | export | normalizeHopInterval — 导出函数 normalizeHopInterval(value)：跳跃间隔转带单位时长，内核默认 30 秒 |  |  | 待对照 |
| 3741 | `node-fields.mjs:26` | default | value 为空时返回 '' — undefined/null/'' 不写，用内核默认 |  |  | 待对照 |
| 3742 | `node-fields.mjs:28` | branch | /^\d+$/ → Number(text) >= 5 ? `${n}s` : '' — 纯数字按秒，官方下限 5 秒 |  |  | 待对照 |
| 3743 | `node-fields.mjs:29` | branch | /^\d+(ms\|s\|m\|h)$/ ? text : '' — 已带单位的原样保留，其它写法丢弃 |  |  | 待对照 |
| 3744 | `node-fields.mjs:34` | export | normalizeVlessFlow — 导出函数 normalizeVlessFlow(flow)：只认 xtls-rprx-vision，-udp443 变体归一，废弃 flow 丢弃 |  |  | 待对照 |
| 3745 | `node-fields.mjs:36` | branch | if (!v \|\| v === 'none') return undefined — 空或 none 不写 |  |  | 待对照 |
| 3746 | `node-fields.mjs:37` | branch | if (v.startsWith(VLESS_FLOW_VISION)) return VLESS_FLOW_VISION — 含 -udp443 后缀的变体归一为 vision |  |  | 待对照 |
| 3747 | `node-fields.mjs:38` | branch | return undefined — xtls-rprx-direct / origin 等废弃 flow 丢弃 |  |  | 待对照 |
| 3748 | `node-fields.mjs:47` | export | normalizeUtlsFingerprint — 导出函数 normalizeUtlsFingerprint(fingerprint)：sing-box 1.14 不接受 unsafe，仅把 unsafe 归一为 chrome |  |  | 待对照 |
| 3749 | `node-fields.mjs:48` | branch | if (fingerprint === undefined \|\| null) return fingerprint — 未设置原样返回 |  |  | 待对照 |
| 3750 | `node-fields.mjs:49` | branch | === 'unsafe' ? 'chrome' : fingerprint — 大小写/空白无关地判 unsafe，其它值不动 |  |  | 待对照 |
| 3751 | `node-fields.mjs:54` | export | normalizeRealityShortId — 导出函数 normalizeRealityShortId(v)：十六进制最长 16 位，空/null/字符串 null/非法一律不写 |  |  | 待对照 |
| 3752 | `node-fields.mjs:55` | branch | if (v === undefined \|\| v === null) return undefined — 未设置不写 |  |  | 待对照 |
| 3753 | `node-fields.mjs:57` | branch | if (!s \|\| s === 'null' \|\| s === 'undefined') return undefined — Clash 订阅里 short-id: null 被 String 化的情形（GitHub #19） |  |  | 待对照 |
| 3754 | `node-fields.mjs:58` | branch | /^[0-9a-fA-F]{1,16}$/ ? s : undefined — 非十六进制或超 16 位丢弃 |  |  | 待对照 |
| 3755 | `node-fields.mjs:63` | constant | PLUGIN_ALIASES — SS 插件别名表：obfs/simple-obfs→obfs-local，v2ray-plugin 原样 |  |  | 待对照 |
| 3756 | `node-fields.mjs:65` | export | UnsupportedPluginError — 导出错误类，code='unsupported-plugin'，detail 为插件名 |  |  | 待对照 |
| 3757 | `node-fields.mjs:66` | function | UnsupportedPluginError.constructor — message 为 ss plugin unsupported: <plugin> |  |  | 待对照 |
| 3758 | `node-fields.mjs:68` | field | this.code — 'unsupported-plugin' |  |  | 待对照 |
| 3759 | `node-fields.mjs:69` | field | this.detail — 原始插件名 |  |  | 待对照 |
| 3760 | `node-fields.mjs:74` | export | clashSsPlugin — 导出函数 clashSsPlugin(plugin, opts)：Clash 写法转 sing-box 的 plugin/plugin_opts |  |  | 待对照 |
| 3761 | `node-fields.mjs:76` | branch | if (!name) throw new UnsupportedPluginError — 内核没有的插件（shadow-tls/restls）抛出 |  |  | 待对照 |
| 3762 | `node-fields.mjs:78` | branch | if (name === 'obfs-local') — obfs 分支：obfs=<mode 或 http>，可选 obfs-host |  |  | 待对照 |
| 3763 | `node-fields.mjs:83` | branch | v2ray-plugin 分支 — mode 缺省 websocket，可选 host/path/tls/mux=0 |  |  | 待对照 |
| 3764 | `node-fields.mjs:87` | default | if (o.mux === false \|\| o.mux === 0) parts.push('mux=0') — mux 关闭才写 |  |  | 待对照 |
| 3765 | `node-fields.mjs:92` | export | sip003Plugin — 导出函数 sip003Plugin(text)：ss:// 的 plugin= 参数（第一段插件名，其余为 plugin_opts） |  |  | 待对照 |
| 3766 | `node-fields.mjs:94` | branch | if (!raw) return undefined — 空串不生成插件 |  |  | 待对照 |
| 3767 | `node-fields.mjs:97` | branch | if (!name) throw new UnsupportedPluginError — 未知插件名抛出 |  |  | 待对照 |
| 3768 | `node-fields.mjs:98` | branch | return { plugin: name, plugin_opts: rest.join(';') } — 其余段去空白、去空项后拼回 plugin_opts |  |  | 待对照 |
| 3769 | `node-fields.test.mjs:1` | import | node:assert/strict — 测试断言 |  |  | 待对照 |
| 3770 | `node-fields.test.mjs:2` | import | node:test — 测试运行器 |  |  | 待对照 |
| 3771 | `node-fields.test.mjs:3` | import | UnsupportedPluginError, clashSsPlugin, normalizeRealityShortId, normalizeUtlsFingerprint, normalizeVlessFlow, sip003Plugin — 从 ./node-fields.mjs 导入被测函数 |  |  | 待对照 |
| 3772 | `node-fields.test.mjs:5` | test | sing-box 1.14 不接受 Clash 的 unsafe 指纹,仅归一为 chrome — unsafe/大小写空白变体归一为 chrome，其它指纹与 undefined 原样 |  |  | 待对照 |
| 3773 | `node-fields.test.mjs:13` | test | normalizeVlessFlow 只认 xtls-rprx-vision — -udp443 变体归一；direct/none/空/null 全部 undefined（GitHub #23） |  |  | 待对照 |
| 3774 | `node-fields.test.mjs:24` | test | normalizeRealityShortId:十六进制最长 16 位 — 合法十六进制保留；null/undefined/'null'/空/非十六进制/17 位均 undefined（GitHub #19） |  |  | 待对照 |
| 3775 | `node-fields.test.mjs:36` | test | clashSsPlugin:obfs / v2ray-plugin 按 SIP003 写法 — obfs 默认 http、simple-obfs 别名；v2ray-plugin 拼 mode/host/path/tls/mux=0；shadow-tls/restls 抛 UnsupportedPluginError（GitHub #21） |  |  | 待对照 |
| 3776 | `node-fields.test.mjs:46` | test | sip003Plugin:ss:// 的 plugin= 参数 — 第一段插件名、其余原样为 plugin_opts；空/null undefined；shadow-tls 抛错 |  |  | 待对照 |
| 3777 | `node-model.mjs:1` | constant | NODE_TYPES — Object.freeze 的十种协议：shadowsocks/vmess/vless/trojan/hysteria2/tuic/wireguard/anytls/socks/http |  |  | 待对照 |
| 3778 | `node-model.mjs:5` | export | isNodeType — 导出函数 isNodeType(value)：判断是否在 NODE_TYPES 内 |  |  | 待对照 |
| 3779 | `node-model.mjs:11` | function | nodeName — 节点名兜底逻辑，名称按机场原文保留，不校验字符集 |  |  | 待对照 |
| 3780 | `node-model.mjs:12` | branch | typeof value === 'string' && value.length > 0 — 非空字符串原样返回 |  |  | 待对照 |
| 3781 | `node-model.mjs:13` | branch | number/boolean/bigint — 标量转 String 保留 |  |  | 待对照 |
| 3782 | `node-model.mjs:14` | default | return fallback — 空值用 server:port 兜底 |  |  | 待对照 |
| 3783 | `node-model.mjs:17` | export | createNode — 导出函数 createNode(input)：校验并构造节点对象，函数体 17-39 |  |  | 待对照 |
| 3784 | `node-model.mjs:18` | branch | if (!input \|\| typeof input !== 'object') throw — 入参必须是对象 |  |  | 待对照 |
| 3785 | `node-model.mjs:20` | branch | if (!type \|\| !isNodeType(type)) throw — 协议类型非法报错 |  |  | 待对照 |
| 3786 | `node-model.mjs:21` | branch | if (!server \|\| typeof server !== 'string') throw — server 必须是字符串 |  |  | 待对照 |
| 3787 | `node-model.mjs:22` | field | port — server_port 用 parseInt 归一为整数 |  |  | 待对照 |
| 3788 | `node-model.mjs:23` | branch | if (!Number.isInteger(port) \|\| port <= 0 \|\| port > 65535) throw — 端口非法报错 |  |  | 待对照 |
| 3789 | `node-model.mjs:26` | branch | if (source !== 'clash' && 'sharelink' && 'singbox') throw — 来源只允许 clash/sharelink/singbox |  |  | 待对照 |
| 3790 | `node-model.mjs:30` | field | 返回对象 — { tag, originalTag, type, server, server_port, fields, source } |  |  | 待对照 |
| 3791 | `node-model.mjs:32` | default | originalTag — 缺省等于 tag |  |  | 待对照 |
| 3792 | `node-model.mjs:36` | field | fields — 非对象 fields 归一为 {}，并过 checkedFields 校验 |  |  | 待对照 |
| 3793 | `node-model.mjs:44` | function | invalidField — 构造带 code='invalid-field' 与 detail 的错误，供「跳过」记录 |  |  | 待对照 |
| 3794 | `node-model.mjs:48` | constant | REALITY_PUBLIC_KEY — /^[A-Za-z0-9_-]{43}$/，base64url 32 字节 |  |  | 待对照 |
| 3795 | `node-model.mjs:49` | export | normalizeRealityPublicKey — 导出函数：标准 base64（+/ 和末尾 =）转 base64url，不符合 43 位返回 null |  |  | 待对照 |
| 3796 | `node-model.mjs:51` | branch | return REALITY_PUBLIC_KEY.test(key) ? key : null — 合格返回归一后的 key，否则 null |  |  | 待对照 |
| 3797 | `node-model.mjs:54` | function | checkedFields — 建节点时挡掉内核会整体起不来的字段错误（GitHub #518） |  |  | 待对照 |
| 3798 | `node-model.mjs:56` | branch | reality 判定 — TLS 未关闭、reality.enabled 为真才校验 |  |  | 待对照 |
| 3799 | `node-model.mjs:57` | branch | if (!reality) return fields — 非 reality 节点原样返回 |  |  | 待对照 |
| 3800 | `node-model.mjs:58` | branch | if (!reality.public_key) throw invalidField('missing reality public_key') — 缺公钥即 invalid-field |  |  | 待对照 |
| 3801 | `node-model.mjs:60` | branch | if (!key) throw invalidField('invalid reality public_key') — 公钥格式坏即 invalid-field |  |  | 待对照 |
| 3802 | `node-model.mjs:61` | branch | key === reality.public_key ? fields : { ...归一 } — 需要时返回把 public_key 换成 base64url 的浅拷贝 |  |  | 待对照 |
| 3803 | `node-model.test.mjs:1` | import | node:assert/strict — 测试断言 |  |  | 待对照 |
| 3804 | `node-model.test.mjs:2` | import | node:test — 测试运行器 |  |  | 待对照 |
| 3805 | `node-model.test.mjs:3` | import | createNode, NODE_TYPES, isNodeType, normalizeRealityPublicKey — 从 ./node-model.mjs 导入被测函数 |  |  | 待对照 |
| 3806 | `node-model.test.mjs:5` | test | createNode 规范化端口为整数并回填 originalTag — '443' → 443；originalTag 缺省等于 tag；fields 缺省 {} |  |  | 待对照 |
| 3807 | `node-model.test.mjs:12` | test | createNode 保留显式 originalTag 与 fields — 显式 originalTag 与 uuid 字段原样保留 |  |  | 待对照 |
| 3808 | `node-model.test.mjs:18` | test | createNode 不校验节点名称 — 含特殊字符的名称原样保留；数字/布尔 tag 转字符串 |  |  | 待对照 |
| 3809 | `node-model.test.mjs:29` | test | createNode 缺 server 抛错 — 抛 /server/ |  |  | 待对照 |
| 3810 | `node-model.test.mjs:33` | test | createNode 非法端口抛错 — server_port 'abc' 抛 /port/ |  |  | 待对照 |
| 3811 | `node-model.test.mjs:37` | test | NODE_TYPES 覆盖十协议,isNodeType 判定 — 十种协议齐全；http/anytls/socks 为 true；ssh 为 false |  |  | 待对照 |
| 3812 | `node-model.test.mjs:51` | test | REALITY 公钥校验（GitHub #518） — 合法 base64url 保留；标准 base64 转 base64url；坏/缺公钥抛 code='invalid-field'；TLS 关闭不校验；空串归一为 null |  |  | 待对照 |
| 3813 | `node-pool.mjs:7` | export | dedupeNodeTags — 导出函数 dedupeNodeTags(nodes)：按输入顺序保证 tag 全局唯一，重复追加 -2/-3 |  |  | 待对照 |
| 3814 | `node-pool.mjs:11` | branch | if (!used.has(tag)) — 首次出现原样返回（同引用，不拷贝） |  |  | 待对照 |
| 3815 | `node-pool.mjs:15` | default | let seq = 2 — 重复 tag 从 -2 起编号 |  |  | 待对照 |
| 3816 | `node-pool.mjs:17` | branch | while (used.has(candidate)) — 候选后缀也被占用则继续递增，避免二次撞车 |  |  | 待对照 |
| 3817 | `node-pool.mjs:22` | branch | return { ...node, tag: candidate } — 重名节点返回改了 tag 的浅拷贝 |  |  | 待对照 |
| 3818 | `node-pool.mjs:29` | export | activeNodesOf — 导出函数 activeNodesOf(nodes, subscriptions)：过滤停用订阅的节点（GitHub #40），节点池本身不动 |  |  | 待对照 |
| 3819 | `node-pool.mjs:30` | field | disabled — enabled === false 的订阅 id 集合 |  |  | 待对照 |
| 3820 | `node-pool.mjs:31` | default | if (!disabled.size) return nodes \|\| [] — 无停用订阅直接返回原数组 |  |  | 待对照 |
| 3821 | `node-pool.mjs:32` | branch | filter((n) => !n \|\| !disabled.has(n.subscriptionId)) — 无 subscriptionId 的节点保留 |  |  | 待对照 |
| 3822 | `node-pool.mjs:38` | export | orderNodesBySubscriptions — 导出函数：按订阅记录顺序重排节点，同订阅内顺序不变，未知订阅排最后 |  |  | 待对照 |
| 3823 | `node-pool.mjs:42` | branch | for (const node of nodes) — 按 subscriptionId 分组 |  |  | 待对照 |
| 3824 | `node-pool.mjs:43` | branch | if (!known.has(node.subscriptionId)) { orphans.push(node); continue } — 不属于任何已知订阅的节点归入 orphans |  |  | 待对照 |
| 3825 | `node-pool.mjs:47` | branch | return [...subscriptionsInOrder.flatMap(...), ...orphans] — 拼接重排结果 |  |  | 待对照 |
| 3826 | `node-pool.mjs:50` | export | rebuildNodePool — 导出函数 rebuildNodePool(existingNodes, subscriptionsInOrder, subscriptionId, newNodesForSub)：把某订阅的新节点并入全局池再整体去重 |  |  | 待对照 |
| 3827 | `node-pool.mjs:53` | branch | if (node.subscriptionId === subscriptionId) continue — 目标订阅的旧节点剔除 |  |  | 待对照 |
| 3828 | `node-pool.mjs:59` | branch | if (sub.id === subscriptionId) — 目标订阅位置换成新节点，其余订阅保持原位 |  |  | 待对照 |
| 3829 | `node-pool.mjs:65` | branch | return dedupeNodeTags(merged) — 合并后整体去重 |  |  | 待对照 |
| 3830 | `node-pool.mjs:70` | export | replaceSubscriptionNodes — 导出函数 replaceSubscriptionNodes(nodes, subscriptionsInOrder, replacements)：按给定顺序逐条替换（App 本机刷新），结果等同路由器逐条刷新 |  |  | 待对照 |
| 3831 | `rename.mjs:1` | export | DEFAULT_REGION_DICT/DEFAULT_FEATURE_KEYWORDS/DEFAULT_EXCLUDE_KEYWORDS — re-export 自 ./dictionaries.mjs，对外暴露三个默认词典 |  |  | 待对照 |
| 3832 | `rename.mjs:2` | import | DEFAULT_REGION_DICT as REGIONS, DEFAULT_FEATURE_KEYWORDS as FEATURES, DEFAULT_EXCLUDE_KEYWORDS as EXCLUDES — 从 ./dictionaries.mjs 导入并重命名三个默认词典 |  |  | 待对照 |
| 3833 | `rename.mjs:7` | import | FALLBACK_REGION_DICT — 从 ./countries.mjs 导入内置全部国家目录，作为订阅词典未命中时的兜底 |  |  | 待对照 |
| 3834 | `rename.mjs:12` | constant | SHORT_ASCII_CODE — 正则 /^[a-z]{2,3}$/i，判定纯 ASCII 2~3 位短码需 token 边界匹配 |  |  | 待对照 |
| 3835 | `rename.mjs:21` | constant | REGIONAL_INDICATOR_PAIR — 正则 /[\u{1F1E6}-\u{1F1FF}]{2}/gu，成对国旗 emoji 的区域指示符 |  |  | 待对照 |
| 3836 | `rename.mjs:22` | export | normalizeForMatch — 导出箭头函数：国旗转 ASCII 字母并补空格保 token 边界，再 toLowerCase |  |  | 待对照 |
| 3837 | `rename.mjs:23` | default | normalizeForMatch:text — 入参空值兜底 String(text \|\| '')，null/undefined 归一为空串 |  |  | 待对照 |
| 3838 | `rename.mjs:24` | function | REPLACE_CALLBACK(flag) — replace 回调：区域指示符逐个减 0x1f1e6 加 97 还原为 a-z，两侧补空格 |  |  | 待对照 |
| 3839 | `rename.mjs:31` | export | keywordMatches — 导出函数：单个关键词对已归一化文本做匹配，与动态组共用同一套语义 |  |  | 待对照 |
| 3840 | `rename.mjs:33` | branch | !needle — 关键词为空/全空白时直接返回 false |  |  | 待对照 |
| 3841 | `rename.mjs:34` | branch | SHORT_ASCII_CODE.test(needle) — 短码走 token 边界正则，否则走 includes |  |  | 待对照 |
| 3842 | `rename.mjs:37` | branch | tail — needle==='cn' 时追加 (?!2(?![0-9])) 例外，使 cn2 线路不算中国；其余为空串 |  |  | 待对照 |
| 3843 | `rename.mjs:38` | constant | boundary — 动态构造 new RegExp('(^\|[^a-z])'+needle+tail+'([^a-z]\|$)','i') |  |  | 待对照 |
| 3844 | `rename.mjs:39` | branch | boundary.test(lower) — 短码命中立即返回 true |  |  | 待对照 |
| 3845 | `rename.mjs:41` | default | lower.includes(needle) — 非短码（CJK/城市名/emoji）走 includes 子串匹配 |  |  | 待对照 |
| 3846 | `rename.mjs:44` | export | matchRegion — 导出函数：按词典顺序遍历 region.keywords，返回首个命中的 {code,name} |  |  | 待对照 |
| 3847 | `rename.mjs:46` | branch | for (const region of dict) — 外层按词典顺序遍历，顺序即优先级 |  |  | 待对照 |
| 3848 | `rename.mjs:47` | branch | for (const kw of region.keywords) — 内层按关键词顺序遍历 |  |  | 待对照 |
| 3849 | `rename.mjs:48` | branch | keywordMatches(lower, kw) — 命中即返回 {code: region.code, name: region.name} |  |  | 待对照 |
| 3850 | `rename.mjs:51` | default | matchRegion:null — 全部未命中的默认返回 null |  |  | 待对照 |
| 3851 | `rename.mjs:56` | export | toFeatureKeywords — 导出函数：兼容旧档案两层 featureDict，扁平化为关键词字符串数组 |  |  | 待对照 |
| 3852 | `rename.mjs:57` | branch | !Array.isArray(input) — 非数组输入默认返回 [] |  |  | 待对照 |
| 3853 | `rename.mjs:60` | branch | typeof item === 'string' — 字符串项：trim 非空才 push |  |  | 待对照 |
| 3854 | `rename.mjs:62` | branch | item && Array.isArray(item.keywords) — 旧结构 {label, keywords}：把 keywords 逐项 trim 后 push |  |  | 待对照 |
| 3855 | `rename.mjs:66` | default | toFeatureKeywords:out — 返回扁平关键词数组 |  |  | 待对照 |
| 3856 | `rename.mjs:72` | export | extractFeatures — 导出函数：返回节点名命中的特征关键词（大写、去重、按关键词表顺序） |  |  | 待对照 |
| 3857 | `rename.mjs:77` | branch | !needle \|\| !lower.includes(needle) — 空关键词或未命中则 continue |  |  | 待对照 |
| 3858 | `rename.mjs:78` | branch | shown — 命中的关键词统一转大写作为展示值 |  |  | 待对照 |
| 3859 | `rename.mjs:79` | branch | !hits.includes(shown) — 去重：同名特征只登记一次，避免 IPLC-IPLC |  |  | 待对照 |
| 3860 | `rename.mjs:81` | default | extractFeatures:hits — 无命中时返回空数组 |  |  | 待对照 |
| 3861 | `rename.mjs:84` | function | applyTemplate — 内部函数：模板替换 {feature}/{region}/{seq}，替换值用函数形式避免 $& 特殊字符 |  |  | 待对照 |
| 3862 | `rename.mjs:89` | branch | if (feature) — 有特征时直接替换 {feature} |  |  | 待对照 |
| 3863 | `rename.mjs:90` | branch | out.replace('{feature}', () => feature) — 函数形式替换，防止 feature 中的 $& / $1 被当作替换模式 |  |  | 待对照 |
| 3864 | `rename.mjs:91` | branch | else — 无特征时连同紧邻的一个分隔符一起移除 {feature} |  |  | 待对照 |
| 3865 | `rename.mjs:94` | branch | if (a && b) return a — 两侧都有分隔符时合并为一个（保留 a），否则整段删除 |  |  | 待对照 |
| 3866 | `rename.mjs:98` | default | {region}/{seq} — 再依次替换 {region} 与 {seq}，同样使用函数形式 |  |  | 待对照 |
| 3867 | `rename.mjs:104` | export | isExcludedName — 导出函数：原名命中任一过滤关键词即整条丢弃 |  |  | 待对照 |
| 3868 | `rename.mjs:105` | default | keywords — 非数组关键词表默认按 [] 处理 |  |  | 待对照 |
| 3869 | `rename.mjs:106` | branch | !list.length — 空关键词表直接返回 false |  |  | 待对照 |
| 3870 | `rename.mjs:108` | branch | list.some(kw => ... keywordMatches) — 任一词非空且命中则返回 true，复用 keywordMatches 的 token 边界 |  |  | 待对照 |
| 3871 | `rename.mjs:120` | export | excludeNodes — 导出函数：改名/预览前统一过滤，返回 kept/excluded/disabled 三类 |  |  | 待对照 |
| 3872 | `rename.mjs:121` | default | keywords — options.excludeKeywords 缺省取 EXCLUDES |  |  | 待对照 |
| 3873 | `rename.mjs:122` | default | disabledSet — options.disabled 非数组时按 [] 构造 Set |  |  | 待对照 |
| 3874 | `rename.mjs:126` | branch | for (const node of nodes) — 逐节点分类 |  |  | 待对照 |
| 3875 | `rename.mjs:127` | branch | disabledSet.has(node.originalTag) — 命中手动禁用名单 -> disabled |  |  | 待对照 |
| 3876 | `rename.mjs:128` | branch | else if isExcludedName — 命中规则过滤关键词 -> excluded |  |  | 待对照 |
| 3877 | `rename.mjs:129` | branch | else — 其余进入 kept |  |  | 待对照 |
| 3878 | `rename.mjs:131` | default | {kept, excluded, disabled} — 返回三分类结果 |  |  | 待对照 |
| 3879 | `rename.mjs:135` | export | subscriptionRenameOptions — 导出函数：前缀始终由当前订阅名派生，忽略旧档案 prefix 文本 |  |  | 待对照 |
| 3880 | `rename.mjs:136` | default | raw — options 非对象时置为 undefined |  |  | 待对照 |
| 3881 | `rename.mjs:137` | field | prefix — 剔除档案中保存的 prefix 字段（Object.entries 过滤 key !== 'prefix'） |  |  | 待对照 |
| 3882 | `rename.mjs:138` | branch | base.usePrefix && name.trim() — 启用前缀且订阅名非空才写入 prefix: name.trim() |  |  | 待对照 |
| 3883 | `rename.mjs:141` | default | {base, effective} — 返回原始 base 与生效 effective 两份选项 |  |  | 待对照 |
| 3884 | `rename.mjs:144` | export | renameNodes — 导出主函数：按地区/特征/序号生成 tag，写回 regionCode/regionName 并排序 |  |  | 待对照 |
| 3885 | `rename.mjs:147` | default | enabled — options.enabled !== false，默认启用改名 |  |  | 待对照 |
| 3886 | `rename.mjs:148` | default | regionDict — 缺省取内置 REGIONS 词典 |  |  | 待对照 |
| 3887 | `rename.mjs:151` | default | featureDict — 优先 featureKeywords，其次旧 featureDict，最后 FEATURES |  |  | 待对照 |
| 3888 | `rename.mjs:152` | default | template — 缺省模板 '{region}-{feature}-{seq}' |  |  | 待对照 |
| 3889 | `rename.mjs:153` | default | unknownLabel — 未识别地区缺省标签 '其他' |  |  | 待对照 |
| 3890 | `rename.mjs:154` | default | seqPad — 序号补零宽度缺省 2（seqPad ?? 2） |  |  | 待对照 |
| 3891 | `rename.mjs:157` | field | overrides — options.overrides 作为 originalTag -> 手工名映射，非对象时置 {} |  |  | 待对照 |
| 3892 | `rename.mjs:162` | field | prefix — options.prefix 仅接受字符串并 trim，其余为空串 |  |  | 待对照 |
| 3893 | `rename.mjs:163` | constant | counters — Map 记录 regionName\|keyFeature 分组序号 |  |  | 待对照 |
| 3894 | `rename.mjs:165` | branch | nodes.map — 逐节点计算新 tag 与 regionRank |  |  | 待对照 |
| 3895 | `rename.mjs:169` | branch | own — 先用订阅自己的地区词典匹配（用户可改、可排序） |  |  | 待对照 |
| 3896 | `rename.mjs:170` | default | region — 未命中则回退 FALLBACK_REGION_DICT 全部国家目录 |  |  | 待对照 |
| 3897 | `rename.mjs:171` | field | features — extractFeatures(originalTag, featureDict) 取命中特征 |  |  | 待对照 |
| 3898 | `rename.mjs:176` | default | regionName — 未命中地区使用 unknownLabel，不再把原名塞进 feature 位 |  |  | 待对照 |
| 3899 | `rename.mjs:177` | constant | featureStr — 特征以 '-' 拼接，无特征为空串 |  |  | 待对照 |
| 3900 | `rename.mjs:179` | constant | keyFeature — 序号分组只看首个命中特征（features[0] \|\| ''） |  |  | 待对照 |
| 3901 | `rename.mjs:180` | field | override — overrides[originalTag] 为字符串才 trim 采用，否则空串 |  |  | 待对照 |
| 3902 | `rename.mjs:182` | branch | if (override) — 有手工改名则直接使用 override，不消耗序号 |  |  | 待对照 |
| 3903 | `rename.mjs:184` | branch | else if (!enabled) — 改名关闭时保留 node.originalTag |  |  | 待对照 |
| 3904 | `rename.mjs:186` | branch | else — 按 regionName\|keyFeature 分组递增序号并套模板 |  |  | 待对照 |
| 3905 | `rename.mjs:187` | field | key — 序号分组键 regionName\|keyFeature |  |  | 待对照 |
| 3906 | `rename.mjs:190` | default | String(next).padStart(seqPad,'0') — 序号按 seqPad 补零后传入模板 |  |  | 待对照 |
| 3907 | `rename.mjs:194` | branch | prefix && !tag.startsWith(prefix + ' \| ') — 加订阅名前缀，已带同前缀则跳过避免重复 |  |  | 待对照 |
| 3908 | `rename.mjs:198` | field | regionCode — 命中地区代码大写写入节点 regionCode（ISO 3166-1 alpha-2） |  |  | 待对照 |
| 3909 | `rename.mjs:200` | field | regionName — 识别出的地区名写回节点，供节点组按关键词选成员 |  |  | 待对照 |
| 3910 | `rename.mjs:203` | branch | regionRank — own 命中取词典下标；兜底目录命中取 dict.length + 目录下标；未识别 -1 |  |  | 待对照 |
| 3911 | `rename.mjs:206` | field | {tag, regionCode, regionName} — 返回 {...node, tag, regionCode, regionName} 与临时 regionRank |  |  | 待对照 |
| 3912 | `rename.mjs:210` | branch | if (!enabled) — 不改名时按订阅原始顺序返回，不排序 |  |  | 待对照 |
| 3913 | `rename.mjs:218` | constant | index — 排序前记录原始下标，用于稳定排序保持组内次序 |  |  | 待对照 |
| 3914 | `rename.mjs:220` | branch | ra/rb — regionRank<0 视为 POSITIVE_INFINITY，未识别地区垫底 |  |  | 待对照 |
| 3915 | `rename.mjs:222` | default | ra - rb \|\| a.index - b.index — 先按地区顺序、再按原下标返回，保证序号连续 |  |  | 待对照 |
| 3916 | `rename.mjs:229` | export | previewRename — 导出函数：用 originalTag 配对生成预览行，不按下标索引避免错位 |  |  | 待对照 |
| 3917 | `rename.mjs:231` | field | originalTag — 预览行输出原节点名 |  |  | 待对照 |
| 3918 | `rename.mjs:232` | field | newTag — 预览行输出新节点名 n.tag |  |  | 待对照 |
| 3919 | `rename.mjs:233` | default | regionCode — 预览行输出 regionCode，缺省为空串 |  |  | 待对照 |
| 3920 | `rename.test.mjs:1` | import | assert — node:assert/strict 断言库 |  |  | 待对照 |
| 3921 | `rename.test.mjs:2` | import | test — node:test 测试运行器 |  |  | 待对照 |
| 3922 | `rename.test.mjs:3` | import | rename.mjs 导出 — 导入 DEFAULT_REGION_DICT / DEFAULT_FEATURE_KEYWORDS / matchRegion / extractFeatures / renameNodes / previewRename / excludeNodes / isExcludedName |  |  | 待对照 |
| 3923 | `rename.test.mjs:4` | import | createNode — 从 ./node-model.mjs 导入节点构造函数 |  |  | 待对照 |
| 3924 | `rename.test.mjs:6` | constant | mk — 测试辅助：createNode 构造 trojan 节点（tag/type/server/server_port/fields/source=sharelink） |  |  | 待对照 |
| 3925 | `rename.test.mjs:8` | test | matchRegion 覆盖缩写/中文/城市/emoji — 断言 US-CA-01/洛杉矶/回国/Back to China/CN01 归中国、CN2 GIA 为 null、HK01、🇺🇸 premium、香港 IEPL、unknown-place 为 null |  |  | 待对照 |
| 3926 | `rename.test.mjs:23` | test | matchRegion 短 ASCII 码需 token 边界（修复4） — Russia/Sweden/Ukraine/Australia 均不误配为 US；既有 US/洛杉矶/🇺🇸/香港 断言不回归 |  |  | 待对照 |
| 3927 | `rename.test.mjs:35` | test | extractFeatures 返回命中关键词（转大写）去重 — US-IEPL-2x -> ['IEPL','2X']；'普通节点' -> [] |  |  | 待对照 |
| 3928 | `rename.test.mjs:41` | test | 词典结构完整 — DEFAULT_REGION_DICT 至少 8 项，且每项 code/name/keywords 非空 |  |  | 待对照 |
| 3929 | `rename.test.mjs:48` | test | renameNodes 模板 + 序号 + 特征省略 — 断言 美国-IEPL-2X-01 / 美国-IEPL-02 / 美国-01，序号按区域+首个特征分组 |  |  | 待对照 |
| 3930 | `rename.test.mjs:57` | test | 关键词 iplc,ipv6 全命中 -> 美国-IPLC-IPV6-01 — featureKeywords 自定义两项时按顺序拼接 |  |  | 待对照 |
| 3931 | `rename.test.mjs:62` | test | 旧档案两层 featureDict 仍能读 — featureDict [{label:'专线',keywords:['iepl','iplc']}] 扁平化后输出 香港-IEPL-01 |  |  | 待对照 |
| 3932 | `rename.test.mjs:69` | test | 序号按 区域+特征 独立递增 — 香港01/香港02/日本01 -> 香港-01/香港-02/日本-01 |  |  | 待对照 |
| 3933 | `rename.test.mjs:74` | test | 未命中区域归到「其他」并正常编号 — 火星基地/月球基地/🇦🇶南极 -> 其他-01/02/03，不再把原名塞进 feature 位 |  |  | 待对照 |
| 3934 | `rename.test.mjs:83` | test | 兜底国家目录：马来西亚/泰国/印尼不再是「其他」 — 断言 tag 与 regionCode 为 MY/TH/ID，火星基地 -> 其他-01 且 code 为空 |  |  | 待对照 |
| 3935 | `rename.test.mjs:90` | test | 兜底仅在用户词典未命中时用 — 用户词典给出 大马(MY)，排序 大马-01 在 泰国-01 之前 |  |  | 待对照 |
| 3936 | `rename.test.mjs:97` | test | 兜底目录避开撞词的短码与泛词 — 'IPLC in HK' -> 香港-IPLC-01，'New York'/'Back to Home' -> 其他 |  |  | 待对照 |
| 3937 | `rename.test.mjs:102` | test | renameNodes 不改原对象 — 调用前后 input[0].tag 保持不变 |  |  | 待对照 |
| 3938 | `rename.test.mjs:109` | test | previewRename 原名→新名 — US-01 -> {originalTag:'US-01',newTag:'美国-01',regionCode:'US'} |  |  | 待对照 |
| 3939 | `rename.test.mjs:114` | test | applyTemplate 元字符 $&/$1 不被误解析（修复7） — unknownLabel 'A$&B' -> A$&B-01；featureKeywords ['$1'] -> 香港-$1-01 |  |  | 待对照 |
| 3940 | `rename.test.mjs:129` | test | 国旗 emoji 还原成国家代码 — 🇭🇰香港 01 与仅 🇭🇰 01 均命中 {code:'HK',name:'香港'} |  |  | 待对照 |
| 3941 | `rename.test.mjs:136` | test | 两个国旗连写不粘连 — 🇭🇰🇨🇳 01 仍命中 hk |  |  | 待对照 |
| 3942 | `rename.test.mjs:141` | test | 老词典残留国旗关键词仍有效 — keywords ['🇭🇰'] 命中 🇭🇰 01；纯 '香港 01' 返回 null |  |  | 待对照 |
| 3943 | `rename.test.mjs:147` | test | 短码 token 边界保护未削弱 — Russia/Australia 为 null，US-Premium 命中 |  |  | 待对照 |
| 3944 | `rename.test.mjs:154` | test | 默认词典不含无法输入的国旗字符 — 遍历 DEFAULT_REGION_DICT 所有关键词，断言不含 U+1F1E6-U+1F1FF |  |  | 待对照 |
| 3945 | `rename.test.mjs:167` | test | 命中过滤关键词的条目整条剔除 — 官网/工单公告被剔除，kept 保留 香港/美国 两条，excluded 长度 2 |  |  | 待对照 |
| 3946 | `rename.test.mjs:179` | test | 过滤发生在改名之前 — 过滤后改名输出 香港-01/香港-02，序号不为被过滤项留号 |  |  | 待对照 |
| 3947 | `rename.test.mjs:185` | test | 自定义过滤词覆盖默认值 — excludeKeywords ['测试'] 时默认「官网」不生效，kept 保留 官网 通知 |  |  | 待对照 |
| 3948 | `rename.test.mjs:192` | test | 过滤词为空数组时不过滤 — kept.length 为 2 |  |  | 待对照 |
| 3949 | `rename.test.mjs:197` | test | 纯 ASCII 短过滤词受 token 边界保护 — VIP-US-01 命中 vip；Advipsory 不命中 |  |  | 待对照 |
| 3950 | `rename.test.mjs:205` | test | 节点按地区词典顺序排列，未识别垫底 — 香港组在前、美国组次之、其他最后，组内序号连续 |  |  | 待对照 |
| 3951 | `rename.test.mjs:219` | test | 调换词典顺序节点顺序跟着变 — hkFirst 输出 香港-01/美国-01；usFirst 输出 美国-01/香港-01 |  |  | 待对照 |
| 3952 | `rename.test.mjs:230` | test | 组内保持订阅原始次序，序号连续 — 美国-01/美国-02/香港-01/香港-02/香港-03 |  |  | 待对照 |
| 3953 | `rename.test.mjs:237` | test | previewRename 按 originalTag 配对不错位 — 重排后行序为 香港01 -> 香港-01(HK)、火星01 -> 其他-01('') |  |  | 待对照 |
| 3954 | `rename.test.mjs:248` | test | overrides 按原名覆盖节点名 — 香港02 -> 我的香港，其余仍为 香港-01 |  |  | 待对照 |
| 3955 | `rename.test.mjs:253` | test | 改过名的节点不消耗序号 — 输出 香港-01/我的香港/香港-02，不跳号 |  |  | 待对照 |
| 3956 | `rename.test.mjs:259` | test | 空/纯空白 override 视为未设 — overrides {'香港01':'   '} 仍输出 香港-01 |  |  | 待对照 |
| 3957 | `rename.test.mjs:264` | test | override 不影响排序 — 香港01 改 ZZZ 仍按香港地区位次排在 美国-01 之后 |  |  | 待对照 |
| 3958 | `rename.test.mjs:272` | test | 禁用节点不导入且与被过滤分开报 — kept=[香港01]，excluded=[官网 通知]，disabled=[香港02] |  |  | 待对照 |
| 3959 | `rename.test.mjs:280` | test | 禁用优先于过滤 — 同时命中两者时 excluded 0 条、disabled 1 条 |  |  | 待对照 |
| 3960 | `rename.test.mjs:286` | test | 禁用节点不占序号 — 禁用 香港02 后改名输出 香港-01/香港-02 |  |  | 待对照 |
| 3961 | `rename.test.mjs:294` | test | prefix 加在模板名前，格式「前缀 \| 名字」 — 破晓 \| 香港-01 / 破晓 \| 香港-02 |  |  | 待对照 |
| 3962 | `rename.test.mjs:299` | test | 手工改名同样加前缀 — 破晓 \| 我的香港 与 破晓 \| 香港-01 |  |  | 待对照 |
| 3963 | `rename.test.mjs:306` | test | 手工名已带前缀不再叠加 — override '破晓 \| 我的香港' 保持单层前缀 |  |  | 待对照 |
| 3964 | `rename.test.mjs:314` | test | 前缀空串/纯空白不加任何东西 — prefix '   ' 与 {} 均输出 香港-01 |  |  | 待对照 |
| 3965 | `rename.test.mjs:319` | test | 前缀不影响地区识别与排序 — prefix 'P' 后按地区排序输出 P \| 美国-01 / P \| 香港-01 |  |  | 待对照 |
| 3966 | `rename.test.mjs:327` | test | 命中地区带国家代码，未命中为空 — 香港-01/HK、美国-01/US（小写 us 归一为大写）、其他-01/'' |  |  | 待对照 |
| 3967 | `rename.test.mjs:339` | test | previewRename 一并给出国家代码 — 日本01 -> 日本-01/JP |  |  | 待对照 |
| 3968 | `rename.test.mjs:346` | test | 手工改名节点同样带国别 — override '我的节点' 仍带 regionCode HK |  |  | 待对照 |
| 3969 | `rename.test.mjs:352` | test | enabled=false 保留原名/不排序，前缀与手工名照常，地区仍识别 — 断言 tag 为 机场 \| 原名、regionCode US/HK/''、regionName 美国/香港/''；开启时改名并排序 |  |  | 待对照 |
| 3970 | `routing-model.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 3971 | `routing-model.test.mjs:2` | import | listTagForUrl — 从 ./rule-list.mjs 导入规则集链接标签生成 |  |  | 待对照 |
| 3972 | `routing-model.test.mjs:3` | import | test — node:test |  |  | 待对照 |
| 3973 | `routing-model.test.mjs:4` | import | routing-model.mjs 导出 — 导入 CUSTOM_POLICY_NAME/FALLBACK_TAG/collectRuleListUrls/customPolicyActive/customRuleTag/dnsmasqForwardDomains/effectiveOutbound/normalizeRouting/policyOutboundOptions/migrateStoredRouting/LEGACY_ROUTING_KEYS/parsePortSpec/dnsmasqForwardPlan/nativeBypassPlan/entryModePlan/policyClasses/bypassPlanKey/DIRECT_BYPASS_OFF_REASON/isIpRuleSetTag/noDomainGuard/policyRouteMatches/splitNoDomainGuard/stripNoDomainGuardText |  |  | 待对照 |
| 3974 | `routing-model.test.mjs:30` | constant | GROUPS — 测试用成员组 ['所有-自动','香港-自动'] |  |  | 待对照 |
| 3975 | `routing-model.test.mjs:34` | test | 没有任何条件的站点集被丢掉 — policies 只有 name 时 normalizeRouting 结果为空数组 |  |  | 待对照 |
| 3976 | `routing-model.test.mjs:38` | test | 叫「其他」的站点集被丢掉 — 与 FALLBACK_TAG 重名的站点集被剔除，避免内核两个同名出站 |  |  | 待对照 |
| 3977 | `routing-model.test.mjs:43` | test | 兜底站点集永远存在 — 名字 FALLBACK_TAG、图标 globe:earth-meridians、default 取 fallbackDefault 'direct' |  |  | 待对照 |
| 3978 | `routing-model.test.mjs:50` | test | 成员表按节点管理顺序，停用内置出站被去掉，空表回落直连 — policyOutboundOptions 原样返回；direct/block 停用时只剩 GROUPS；空表返回 ['direct']；改名后 effectiveOutbound 换算成 国内直出/拦截 |  |  | 待对照 |
| 3979 | `routing-model.test.mjs:62` | test | effectiveOutbound：成员里有就用它，否则按占位/第一项 — 不存在组回落 direct；''->direct；'proxy'->第一个节点组；无组时 'proxy'->direct |  |  | 待对照 |
| 3980 | `routing-model.test.mjs:75` | test | 地区档案：选中条按动作拆成站点集，catchAll 变兜底默认 — 中国大陆·直连/direct/[geosite-cn]/[example.cn]；fallback.default 为 proxy |  |  | 待对照 |
| 3981 | `routing-model.test.mjs:94` | test | 已存 fallbackDefault 不再重复迁移地区 — policies 为空，fallback.default 保持 direct |  |  | 待对照 |
| 3982 | `routing-model.test.mjs:105` | test | 没有地区数据不凭空长站点集 — normalizeRouting({policies:[]}).policies 为 [] |  |  | 待对照 |
| 3983 | `routing-model.test.mjs:109` | test | 更老档案：categories 变站点集，非中国的始终直连规则集单独成组 — geosite-google->香港-自动；始终直连/direct/[geosite-private]；fallback 'PROXY' 参与迁移 |  |  | 待对照 |
| 3984 | `routing-model.test.mjs:124` | test | store 补出的空 policies 不该挡住迁移 — policies: [] 加 categories 时仍迁出 1 个站点集 |  |  | 待对照 |
| 3985 | `routing-model.test.mjs:133` | test | 已是新模型时不迁移老字段 — 有 policies 时 categories 被忽略，只剩 谷歌 |  |  | 待对照 |
| 3986 | `routing-model.test.mjs:143` | constant | MEMBERS — 测试用出站成员 ['direct', ...GROUPS, 'block'] |  |  | 待对照 |
| 3987 | `routing-model.test.mjs:144` | function | forward — 测试辅助箭头函数：dnsmasqForwardDomains(routing, MEMBERS) |  |  | 待对照 |
| 3988 | `routing-model.test.mjs:146` | test | 兜底直连 + 代理集合仅域名 → 可逐条转发 — 转发域名按排序输出 example.com/google.com |  |  | 待对照 |
| 3989 | `routing-model.test.mjs:159` | test | 代理集合用规则集或关键词则无法逐条转发 — rulesets 或 domainKeyword 时返回 [] |  |  | 待对照 |
| 3990 | `routing-model.test.mjs:170` | test | 兜底走代理时一律全局转发 — fallbackDefault 'proxy' 时返回 [] |  |  | 待对照 |
| 3991 | `routing-model.test.mjs:177` | test | 全都直连时一个域名都不转发（审核 B2） — dnsmasqForwardPlan.mode 为 'none'，domains 为空；旧接口回空数组 |  |  | 待对照 |
| 3992 | `routing-model.test.mjs:185` | test | 转发计划区分 none/domains/all 并给原因（审核 B1 B2） — 自定义分流域名行与直连/ipCidr/port 行过滤；关键词 -> all；ruleUrls 进 expand；IDNA 中文域名 xn--fiq228c.example；非法域名 -> all「写不进 dnsmasq」；兜底代理 -> all |  |  | 待对照 |
| 3993 | `routing-model.test.mjs:221` | test | 原生旁路计划：直连站点集的 geoip 集合进入口旁路 — enabled/sets geoip-cn,geoip-private/pending/fakeIp；无 FakeIP 时因 谷歌按域名 关闭；selections 切换关闭；custom 域名行、clientRoutes 代理终端关闭；客户端直连不影响；无 geoip 关闭 |  |  | 待对照 |
| 3994 | `routing-model.test.mjs:255` | test | 原生旁路·真实 IP 基准（第四轮） — 较早纯 IP 代理站点集 -> pending against（name/geoip/cidrs）；block 出口同理；域名条件遍历均挡；兜底代理挡；FakeIP 下放行；custom ipCidr/geoip 核对、域名挡、port/ruleUrl 不开；selections 切换；顺序反转直接成立 |  |  | 待对照 |
| 3995 | `routing-model.test.mjs:301` | test | 原生旁路·规则集链接(#302) 在 FakeIP 下改为核对 IP 部分 — pending.against lists=listTagForUrl(url)；bypassPlanKey 随名单变化；无 FakeIP 整条挡；custom ruleUrl 行同理 |  |  | 待对照 |
| 3996 | `routing-model.test.mjs:321` | test | policyClasses / bypassPlanKey 指纹（T2/T3） — policyClasses 输出各站点集与兜底类别；selections 改变分类；pending against 数量变化导致指纹不同；指纹忽略数组顺序与 reason |  |  | 待对照 |
| 3997 | `routing-model.test.mjs:340` | test | 停用站点集留在 policies 但不进 activePolicies — policies 保留 A(true)/B(false)；与兜底重名的 C 被剔；fallbackName 默认/fallbackIcon brand:google 生效 |  |  | 待对照 |
| 3998 | `routing-model.test.mjs:358` | test | dnsmasqForwardDomains 按内核此刻选择判断 — 默认仅 google.com；selections 切到 微软；兜底切代理回空；resolveSelectionLeaf 顺链下钻到 直连 |  |  | 待对照 |
| 3999 | `routing-model.test.mjs:379` | test | 前置自定义分流：默认值、生效条件、坏行丢弃 — 空 custom 名 CUSTOM_POLICY_NAME、rules 空、inactive；出口空/值空/未知类型/非 URL/端口越界均丢弃；enabled:false 不生效 |  |  | 待对照 |
| 4000 | `routing-model.test.mjs:402` | test | customRuleTag：一行引用的规则集名 — geosite->geosite-cn、geoip->geoip-cn、ruleset 原名、domainSuffix 为空串 |  |  | 待对照 |
| 4001 | `routing-model.test.mjs:409` | test | 自定义分流规则集链接进入待下载名单 — collectRuleListUrls 含 https://example.com/list.txt |  |  | 待对照 |
| 4002 | `routing-model.test.mjs:414` | test | parsePortSpec：单端口/范围/逗号空格分隔，越界反向非数字判错 — 51820 -> {port:[51820]}；1000-2000 -> port_range ['1000:2000']；80-80 合并；末尾逗号容忍；''/0/65536/2000-1000/abc/80-/1-2-3 返回 null |  |  | 待对照 |
| 4003 | `routing-model.test.mjs:425` | test | 原生旁路遵守站点集顺序（复审 R2） — 前代理后直连同集合 -> pending 1 且关闭；block 在前关闭；域名在前关闭；FakeIP 下两个直连集合放行；纯 IP 代理夹中间时后者进 pending |  |  | 待对照 |
| 4004 | `routing-model.test.mjs:468` | test | 转发计划把要拒绝的域名也交给内核（复审 R7） — block 出口域名 ads.example 进 domains；拒绝关键词 -> all 且 reason 含「要拒绝的」 |  |  | 待对照 |
| 4005 | `routing-model.test.mjs:481` | test | 原生旁路 + FakeIP 隔离试验开关（T4） — FakeIP 下较早域名站点集不挡且 reason 含「FakeIP 试验开着」；dnsMode off 时 fakeIp 置 false 且挡；带 IP 条件仍 pending；port 行不开；代理终端关闭 |  |  | 待对照 |
| 4006 | `routing-model.test.mjs:509` | test | migrateStoredRouting：无老字段原样返回，有则翻译后删除 — clean 时 changed=false 且原对象返回；legacy 迁移出 谷歌/中国大陆·直连、fallbackDefault proxy、LEGACY_ROUTING_KEYS 全删；二次迁移只删不翻；只有开关字段时不写 policies |  |  | 待对照 |
| 4007 | `routing-model.test.mjs:537` | test | routingFingerprint：默认出口不算，规则/名字/顺序算 — 切 default 后指纹相同；换顺序/加规则/改名指纹不同 |  |  | 待对照 |
| 4008 | `routing-model.test.mjs:547` | test | entryModePlan：兜底直连 + FakeIP -> 白名单 — needSets geoip-google,geoip-tor；needCidrs 203.0.113.0/24；custom ipCidr/geoip 入名单；port/ruleUrl 退回黑名单并给原因；FakeIP/DNS 禁用/兜底代理/代理终端各前提；selections 使 geoip-cn/private 入名单 |  |  | 待对照 |
| 4009 | `routing-model.test.mjs:575` | test | entryModePlan.directAnswer(#307) — 黑名单+FakeIP 经内核时开；无 FakeIP/DNS 禁用/直连不进内核关闭/终端代理/前置按端口代理均 false；终端直连、端口直连不影响 |  |  | 待对照 |
| 4010 | `routing-model.test.mjs:591` | test | 后端设置「直连不进内核」关掉：入口黑名单且不旁路 — 开启时 whitelist 且旁路 enabled；enabled:false 时 reason 等于 DIRECT_BYPASS_OFF_REASON，sets 为空 |  |  | 待对照 |
| 4011 | `routing-model.test.mjs:606` | test | 规则备注(#238)：notes 按「类型:值」存、去空白截 60 字 — normalizeNotes 过滤空值/非字符串；超长截 60；非对象返回 {}；normalizeRouting 保留 notes；备注不影响 routingFingerprint；custom 行 note trim，空为 undefined |  |  | 待对照 |
| 4012 | `routing-model.test.mjs:620` | test | 域名/IP 条件分两份；规则集按类型分；拆「连接没有域名」前提 — isIpRuleSetTag 识别 geoip-/list-ip；policyRouteMatches 返回 domain/ip 两段；splitNoDomainGuard 对 guarded/withFlag/plain 三种输入 |  |  | 待对照 |
| 4013 | `routing-model.test.mjs:640` | test | stripNoDomainGuardText：去掉 domain_regex 前提改成标记 — 两段实测原文去前提后输出无标记规则；无前提原样返回；undefined -> {rule:'',noDomain:false} |  |  | 待对照 |
| 4014 | `routing.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 4015 | `routing.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 4016 | `routing.test.mjs:3` | import | buildRoute — 从 ./routing.mjs 导入被替换测目标 |  |  | 待对照 |
| 4017 | `routing.test.mjs:4` | import | FLIP_FALLBACK_TAG, andRule, flipFlagTag — 从 ./flip.mjs 导入翻转开关标签与规则组合工具 |  |  | 待对照 |
| 4018 | `routing.test.mjs:5` | import | noDomainGuard — 从 ./routing-model.mjs 导入「连接没有域名」前提 |  |  | 待对照 |
| 4019 | `routing.test.mjs:7` | constant | RULESET_DIR — 测试用规则集目录 '/data/rulesets' |  |  | 待对照 |
| 4020 | `routing.test.mjs:8` | function | build — 测试辅助箭头函数：buildRoute(routing, RULESET_DIR, options) |  |  | 待对照 |
| 4021 | `routing.test.mjs:10` | function | policy — 构造站点集 {id:'p1',name:'谷歌',rulesets:['geosite-google'],...over} |  |  | 待对照 |
| 4022 | `routing.test.mjs:12` | function | ipOnly — 构造「只管没有域名的连接」的 IP 规则：andRule([match, noDomainGuard()], {outbound}) |  |  | 待对照 |
| 4023 | `routing.test.mjs:16` | constant | P — 固定前缀规则条数 5（sniff + 两条 DNS 劫持 + 内网直连 + NTP 直连） |  |  | 待对照 |
| 4024 | `routing.test.mjs:17` | test | 固定前缀规则（GitHub #550 / #156） — 前 5 条为 sniff、protocol dns 劫持、inbound dns-in 劫持、ip_is_private 直连、UDP 123 直连；auto_detect_interface=true，default_domain_resolver=dns-direct |  |  | 待对照 |
| 4025 | `routing.test.mjs:30` | test | 没有站点集时全部流量落到兜底「其他」 — rules.slice(P) 为空，route.final 为 其他 |  |  | 待对照 |
| 4026 | `routing.test.mjs:36` | test | 站点集按顺序生成规则，出站为同名 selector — geosite-google->谷歌、geosite-microsoft->微软，顺序保持 |  |  | 待对照 |
| 4027 | `routing.test.mjs:46` | test | 规则集链接按形状表引用域名/IP 两份 .srs 并登记 — FNV-1a 计算 list- tag；domain+ip 时域名一份、IP 一份带 noDomainGuard；仅 ip 形状只出 ip 规则；无形状表按老样子引用一份 |  |  | 待对照 |
| 4028 | `routing.test.mjs:60` | test | 站点集五类条件：域名在前、IP 在后且只管无域名连接 — 规则集/手写域名一条，IP 段与 geoip 各一条 ipOnly；domain_regex 校验字母域名与 IP 字面量；rulesetTags 含两个集合 |  |  | 待对照 |
| 4029 | `routing.test.mjs:87` | test | 没有任何规则的站点集被丢掉 — 空条件规则在内核等于全部命中，故不输出规则 |  |  | 待对照 |
| 4030 | `routing.test.mjs:92` | test | 名叫「其他」的站点集被丢掉 — 与兜底保留名重名时不生成规则，final 仍为 其他 |  |  | 待对照 |
| 4031 | `routing.test.mjs:98` | test | dnsmasq 模式：tun 网段:53 交回本机 dnsmasq — hijack-dns(inbound dns-in)、ip_cidr tun 段+port 53 route 到 dnsmasq/override_address 127.0.0.1、随后 reject；hijack 模式无 override_address |  |  | 待对照 |
| 4032 | `routing.test.mjs:111` | test | dnsMode=off 只劫持 dns-in 自身查询 — 仅 inbound dns-in 劫持，无 protocol dns 规则、无回交规则 |  |  | 待对照 |
| 4033 | `routing.test.mjs:118` | test | dnsMode=hijack：dns-in 一律劫持（GitHub #550） — 两条 hijack-dns；inbound 规则排在内网直连前；dnsDirectInbound 时合并为 [dns-in,dns-in-direct] |  |  | 待对照 |
| 4034 | `routing.test.mjs:128` | test | dnsMode=dnsmasq 只劫持 dns-in 避免自环 — rules[1] 为 inbound dns-in 劫持，且无 protocol dns |  |  | 待对照 |
| 4035 | `routing.test.mjs:136` | test | 地区档案：选中地区按动作拆站点集接在用户站点集后 — geosite-cn 与 geoip-cn 各成规则，出站 中国大陆·直连，final 仍为 其他 |  |  | 待对照 |
| 4036 | `routing.test.mjs:159` | test | 一条地区里直连+代理规则拆成两个站点集 — 日本·直连 与 日本·代理 两条规则 |  |  | 待对照 |
| 4037 | `routing.test.mjs:179` | test | 有 fallbackDefault 的档案不再翻译地区 — 只输出用户站点集 geosite-google |  |  | 待对照 |
| 4038 | `routing.test.mjs:189` | test | 更老档案：categories 变成站点集 — geosite-netflix 出站为同名站点集 |  |  | 待对照 |
| 4039 | `routing.test.mjs:199` | test | 始终直连里非中国规则集变成默认直连站点集 — 存在 outbound 为 始终直连 的规则 |  |  | 待对照 |
| 4040 | `routing.test.mjs:204` | test | 订阅/节点站点直连紧跟私网与 NTP 规则 — directHosts.domains 进 domain、cidrs 进 ip_cidr，出站 directTag 直连，其后才是站点集 |  |  | 待对照 |
| 4041 | `routing.test.mjs:214` | test | 终端分流：来源网段走指定出口，出口不存在则丢弃 — source_ip_cidr 规则位于直连站点之后、站点集之前；不存在的组只留 1 条 |  |  | 待对照 |
| 4042 | `routing.test.mjs:232` | constant | customRules — 构造 { custom: { rules } } 的辅助函数 |  |  | 待对照 |
| 4043 | `routing.test.mjs:233` | function | R — 构造前置自定义行 {type:'domainSuffix',value:'openai.com',outbound:'VW \| 香港-01',...over} |  |  | 待对照 |
| 4044 | `routing.test.mjs:235` | test | 每行各走各的出口，按行先后进配置 — 两条 domain_suffix 规则分别指向 香港-01 / 美国-01 |  |  | 待对照 |
| 4045 | `routing.test.mjs:247` | test | 前置自定义分流优先级最高（仅 tun 防回环在前） — 顺序断言 loop < 自定义 < ip_is_private < directHosts < clientRoutes < 站点集 |  |  | 待对照 |
| 4046 | `routing.test.mjs:271` | test | NTP 直连排在前置自定义之后（GitHub #156） — port 123 自定义行可覆盖 NTP 直连规则 |  |  | 待对照 |
| 4047 | `routing.test.mjs:278` | test | 前置自定义排在 ip_is_private 之前 — ipCidr 行生成 ipOnly(logical) 且早于私网直连；域名行同样在前 |  |  | 待对照 |
| 4048 | `routing.test.mjs:290` | test | 四种条件映射内核字段；geosite/规则集链接进 rule_set 并登记 — domain/domainKeyword/ipCidr/geoip/ruleset/geosite/port 期望输出；port_range 1000:2000；ruleUrl 双份登记 |  |  | 待对照 |
| 4049 | `routing.test.mjs:318` | test | direct / block 占位换算内置出站当时名字 — direct->直连、block->拒绝 |  |  | 待对照 |
| 4050 | `routing.test.mjs:327` | test | 出口不在配置里的行跳过 — kernel outbound not found 会起不来，仅保留 ok.com 行 |  |  | 待对照 |
| 4051 | `routing.test.mjs:335` | test | 停用或没有行时整块不出规则 — custom.enabled false 与 rules 为空均无 domain_suffix 规则 |  |  | 待对照 |
| 4052 | `routing.test.mjs:341` | test | 值或出口空着的行归一化时丢弃 — 仅 value 与 outbound 都有的行保留 |  |  | 待对照 |
| 4053 | `routing.test.mjs:351` | test | IPv6 分层：代理 v6 降为 IPv4 拒绝 — 前置自定义代理行前插 domain+ip_version6 reject；终端分流前插 source_ip_cidr+v6 reject；站点集每条规则前插带 flipFlagTag 开关的 v6 拒绝；兜底收尾一条 FLIP_FALLBACK_TAG；未开启时无 ip_version |  |  | 待对照 |
| 4054 | `routing.test.mjs:389` | test | 屏蔽 QUIC(#163) — 代理规则前插 UDP 443 reject；站点集恒定插带开关的 QUIC 拒绝；端口规则不叠 443；兜底收尾；与 v6 拒绝叠加顺序 v6->QUIC->规则 |  |  | 待对照 |
| 4055 | `routing.test.mjs:427` | test | IP 只管 IP、域名只管域名（2026-09-26 用户反馈） — custom ipCidr 行带 noDomainGuard 且 QUIC 拒绝同带前提；内置私网直连不带前提；站点集 geosite/geoip 拆分同理 |  |  | 待对照 |
| 4056 | `routing.test.mjs:454` | test | 预解析（第五轮任务 4）：仅当前面存在按目标 IP 判的规则时给后面的域名规则插 resolve — resolve 规则顺序与各自 server（dns-custom-0/dns-client-0/dns-policy-0/dns-direct/dns-proxy）；resolve 排在分流规则前；仅 IP 规则后的域名站点集预解析；无 IP 规则或未给 resolvers 时不插 |  |  | 待对照 |
| 4057 | `routing.test.mjs:502` | test | 终端分流「直连」首包预判 bypass 规则排在 sniff 前 — bypass 挂 ip_cidr/rule_set/port 取反条件；mac 终端用 source_mac_address；代理终端不进；bypass 终端不进内核；规则集在 rule_set 声明 |  |  | 待对照 |
| 4058 | `routing.test.mjs:544` | test | 首包预判未开或无直连终端时不写 bypass — 仅在有直连终端/节点地址且 preMatchBypass 时生成，否则第一条是 sniff；无自定义分流时只挂 port 53 取反 |  |  | 待对照 |
| 4059 | `routing.test.mjs:553` | test | 订阅与节点直连地址首包预判，排在直连终端前 — 节点 cidr bypass 在终端 bypass 之前；仅节点地址时也写；只有域名或未开预判时不写 |  |  | 待对照 |
| 4060 | `routing.test.mjs:577` | test | dnsmasq 模式：名单外终端直连 DNS 入站同样劫持 — inbound 合并 [dns-in,dns-in-direct]；未配置时只有 [dns-in] |  |  | 待对照 |
| 4061 | `rule-list.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 4062 | `rule-list.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 4063 | `rule-list.test.mjs:3` | import | rule-list.mjs 导出 — 导入 listTagForUrl / parseRuleList / ruleListToSource / ruleListIsEmpty / isRuleListTag |  |  | 待对照 |
| 4064 | `rule-list.test.mjs:5` | test | listTagForUrl：同一网址恒同名，可作文件名与 tag — 格式 ^list-[0-9a-f]{8}$；同 URL 相同、不同 URL 不同；isRuleListTag 通过；空串返回 '' |  |  | 待对照 |
| 4065 | `rule-list.test.mjs:14` | test | parseRuleList：Clash 行与裸名单混吃，未知类型整行跳过 — payload 列表项与 DOMAIN/DOMAIN-SUFFIX/DOMAIN-KEYWORD/IP-CIDR/IP-CIDR6 解析；PROCESS-NAME/RULE-SET/MATCH/中文说明跳过；+.wildcard、.leading-dot、bare-domain 归 domain_suffix；裸 IP 补 /32 |  |  | 待对照 |
| 4066 | `rule-list.test.mjs:38` | test | parseRuleList：重复只留一条，空名单可识别 — a.com 与 A.com 视为两条（大小写不同）；仅注释的名单 ruleListIsEmpty 为 true |  |  | 待对照 |
| 4067 | `rule-list.test.mjs:44` | test | ruleListToSource：一条 headless rule，字段之间是「或」 — version 3；rules 为 [{domain_suffix,ip_cidr}]；空名单 rules 为空 |  |  | 待对照 |
| 4068 | `rule-owner.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 4069 | `rule-owner.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 4070 | `rule-owner.test.mjs:3` | import | connectionOwner, findKernelRule, parseKernelRuleText, ruleOwner — 从 ./rule-owner.mjs 导入四个被测函数 |  |  | 待对照 |
| 4071 | `rule-owner.test.mjs:5` | constant | builtin — 内置出站映射 { direct: '直连', block: '拒绝' } |  |  | 待对照 |
| 4072 | `rule-owner.test.mjs:6` | constant | routing — 测试档案：fallbackDefault direct、custom 两条行、两个站点集（国外/国内） |  |  | 待对照 |
| 4073 | `rule-owner.test.mjs:14` | constant | rules — 测试用已生成路由规则表（sniff/hijack/route-options/自定义/私网/节点/终端/site 规则） |  |  | 待对照 |
| 4074 | `rule-owner.test.mjs:26` | test | parseKernelRuleText：单值/列表/截断/动作与出口 — 单值 domain_suffix 与 outbound/action；domain=[...] 截断标记 true；rule_set 多值；reject 动作；全角括号 route（国外）也认；空串 items.size 为 0 |  |  | 待对照 |
| 4075 | `rule-owner.test.mjs:44` | test | findKernelRule：按内容对回配置条目，出口须一致 — baidu.com -> index 3；截断 domain -> 5；rule_set -> 7；ip_is_private -> 4；出口不同或条件项缺失返回 -1；RuleSet(...) 返回 -1 |  |  | 待对照 |
| 4076 | `rule-owner.test.mjs:56` | test | ruleOwner：站点集/前置自定义/内置规则分类 — 站点集->policy 国外；自定义行->custom 前置自定义；私网->builtin private；UDP 123 直连->ntp，其它出口->other；节点直连（含 obnode-direct 规则集）->nodes；终端分流->clients；hijack 规则->kernel；null 入参返回 null |  |  | 待对照 |
| 4077 | `rule-owner.test.mjs:73` | test | connectionOwner：链路根是站点集则直接归它，否则按规则原文比对 — chains[0] 为 国外 -> policy；baidu.com 规则带 index 3；ip_is_private 带 index 4；NTP 规则 index=rules.length；对不上或空 rule 返回 null |  |  | 待对照 |
| 4078 | `rule-owner.test.mjs:82` | test | 终端分流规则带「入站不是共享网络」时去掉该条件再比对 — findKernelRule 匹配 logical 终端规则 index 1；connectionOwner 归 builtin clients 且带 index |  |  | 待对照 |
| 4079 | `server-info.mjs:1` | field | serverInfo 档案结构 — 注释：档案字段 serverInfo:{ name, icon, iconSvg, region }，App 节点卡片/本地分流卡片整张显示 |  |  | 待对照 |
| 4080 | `server-info.mjs:3` | default | name — 空 = 'Open-Box'（默认名称不带版本号） |  |  | 待对照 |
| 4081 | `server-info.mjs:4` | default | icon — 图标代码（国家代码 / globe:* / brand:* / misc:*），空 = App 画 Open-Box 标志 |  |  | 待对照 |
| 4082 | `server-info.mjs:5` | field | iconSvg — 保存时存下的图标 SVG 原文，随包图标索引没有时才用 |  |  | 待对照 |
| 4083 | `server-info.mjs:6` | default | region — 两位大写国家代码，空 = 按出口 IP 自动判定（detectEgressCountry） |  |  | 待对照 |
| 4084 | `server-info.mjs:7` | constant | KEYS — 允许的字段白名单 ['name','icon','iconSvg','region'] |  |  | 待对照 |
| 4085 | `server-info.mjs:8` | export | SERVER_INFO_NAME_MAX — 导出常量：名称最大长度 40 |  |  | 待对照 |
| 4086 | `server-info.mjs:10` | constant | MAX_ICON_SVG — 图标 SVG 原文上限 64*1024 字节 |  |  | 待对照 |
| 4087 | `server-info.mjs:12` | function | isString — 内部箭头函数 typeof v === 'string' |  |  | 待对照 |
| 4088 | `server-info.mjs:13` | function | text — 内部箭头函数：字符串 trim，否则空串 |  |  | 待对照 |
| 4089 | `server-info.mjs:15` | export | validateServerInfo — 导出函数：校验 serverInfo，返回错误文案或 null |  |  | 待对照 |
| 4090 | `server-info.mjs:16` | branch | !value \|\| typeof value !== 'object' \|\| Array.isArray(value) — 非对象/数组返回 'serverInfo must be an object' |  |  | 待对照 |
| 4091 | `server-info.mjs:17` | branch | !KEYS.includes(key) — 未知字段返回 'serverInfo.<key> is not allowed' |  |  | 待对照 |
| 4092 | `server-info.mjs:18` | branch | 'name' in value — name 必须是字符串且 trim 后长度 <= 40 |  |  | 待对照 |
| 4093 | `server-info.mjs:21` | branch | 'icon' in value — icon 必须匹配 /^[A-Za-z0-9:._-]{0,80}$/ |  |  | 待对照 |
| 4094 | `server-info.mjs:22` | branch | 'iconSvg' in value — iconSvg 长度 <= 64KB 且为空或以 '<svg' 开头 |  |  | 待对照 |
| 4095 | `server-info.mjs:25` | branch | 'region' in value — region 必须匹配 /^([A-Z]{2})?$/（大写两位或空） |  |  | 待对照 |
| 4096 | `server-info.mjs:26` | default | validateServerInfo:null — 校验通过返回 null |  |  | 待对照 |
| 4097 | `server-info.mjs:30` | export | normalizeServerInfo — 导出函数：按 KEYS 取给定字段，iconSvg 原样、其余 trim，未给字段不带 |  |  | 待对照 |
| 4098 | `server-info.mjs:33` | export | DEFAULT_SERVER_NAME — 导出常量默认名称 'Open-Box'（不带版本号，避免配置包指纹随升级变化） |  |  | 待对照 |
| 4099 | `server-info.mjs:37` | export | serverInfoView — 导出函数：生成发给 App 的视图（name/icon/iconSvg/region/regionSvg/regionAuto） |  |  | 待对照 |
| 4100 | `server-info.mjs:38` | default | s — serverInfo 非对象时按 {} 处理 |  |  | 待对照 |
| 4101 | `server-info.mjs:40` | default | region — 自选地区优先，否则用自动判定的 detectedRegion 并转大写 |  |  | 待对照 |
| 4102 | `server-info.mjs:42` | default | name — 名称为空时回落到 DEFAULT_SERVER_NAME |  |  | 待对照 |
| 4103 | `server-info.mjs:44` | branch | iconSvg — 有 icon 时先 iconSvgFor(icon)，取不到再用保存的 s.iconSvg；无 icon 为空串 |  |  | 待对照 |
| 4104 | `server-info.mjs:46` | field | regionSvg — 按地区代码从图标索引取国旗 SVG（App 不自带国旗） |  |  | 待对照 |
| 4105 | `server-info.mjs:47` | field | regionAuto — !text(s.region)：未自选地区即标记为自动判定 |  |  | 待对照 |
| 4106 | `server-info.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 4107 | `server-info.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 4108 | `server-info.test.mjs:3` | import | DEFAULT_SERVER_NAME, normalizeServerInfo, serverInfoView — 从 ./server-info.mjs 导入被测导出 |  |  | 待对照 |
| 4109 | `server-info.test.mjs:5` | test | 默认名称就是「Open-Box」不带版本号 — DEFAULT_SERVER_NAME === 'Open-Box'（用户 2026-10-06） |  |  | 待对照 |
| 4110 | `server-info.test.mjs:9` | test | 发给 App 的路由器标识：空名称换默认、地区自动判定、图标 SVG 先查索引 — serverInfo undefined 时全默认且 regionAuto true；name trim 为 家里、region CN 且 regionSvg 来自索引、regionAuto true；icon brand:x 取索引 SVG 覆盖保存值、自选 HK 时 regionAuto false；索引取不到时回落保存的 iconSvg |  |  | 待对照 |
| 4111 | `server-info.test.mjs:24` | test | 存之前去首尾空白，图标 SVG 原样，未给字段不带 — name ' a ' -> 'a'；iconSvg 原样保留空格；缺失 icon 字段不出现 |  |  | 待对照 |
| 4112 | `servers.mjs:1` | field | profile.servers — 注释：共享网络入站存于档案 profile.servers，转为 sing-box 入站 |  |  | 待对照 |
| 4113 | `servers.mjs:5` | constant | 入站 tag 规则 — tag 固定 share-<id>，与 tun-in/panel-in/dns-in 不撞 |  |  | 待对照 |
| 4114 | `servers.mjs:11` | import | panelPort — 从 ../system/panel-port.mjs 导入面板实际监听端口 |  |  | 待对照 |
| 4115 | `servers.mjs:13` | export | SERVER_PROTOCOLS — 导出常量协议白名单 ['shadowsocks','vless','tuic','hysteria2','mixed'] |  |  | 待对照 |
| 4116 | `servers.mjs:14` | export | SS_METHODS — 导出常量 SS 加密方法 ['aes-256-gcm','aes-128-gcm','chacha20-ietf-poly1305','2022-blake3-aes-256-gcm'] |  |  | 待对照 |
| 4117 | `servers.mjs:15` | export | TLS_SERVER_NAME — 导出常量自签证书服务器名 'open-box.local' |  |  | 待对照 |
| 4118 | `servers.mjs:18` | export | RESERVED_PORTS — 导出常量保留端口集合 {panelPort(),9095,7853,7891,53,22,80,443} |  |  | 待对照 |
| 4119 | `servers.mjs:20` | export | serverTag — 导出箭头函数：入站 tag = share-<id> |  |  | 待对照 |
| 4120 | `servers.mjs:22` | export | serverNeedsTls — 导出箭头函数：tuic/hysteria2 或 vless 且 tls===true 需要 TLS |  |  | 待对照 |
| 4121 | `servers.mjs:25` | export | serverFirewallProto — 导出函数：防火墙放行协议 |  |  | 待对照 |
| 4122 | `servers.mjs:26` | branch | shadowsocks — 返回 'tcp udp'（同时有 TCP/UDP） |  |  | 待对照 |
| 4123 | `servers.mjs:27` | branch | vless \|\| mixed — 返回 'tcp'（仅 TCP） |  |  | 待对照 |
| 4124 | `servers.mjs:28` | default | 其他协议 — 返回 'udp'（TUIC/HY2 是 QUIC） |  |  | 待对照 |
| 4125 | `servers.mjs:32` | export | serverWanExposed — 导出箭头函数：除 mixed 外都在 WAN 放行（mixed 仅局域网） |  |  | 待对照 |
| 4126 | `servers.mjs:34` | export | enabledServers — 导出箭头函数：过滤非数组、空项与 enabled===false |  |  | 待对照 |
| 4127 | `servers.mjs:36` | export | buildServerInbounds — 导出函数：把启用的服务器档案转成 sing-box 入站数组，入参 {certPath,keyPath} |  |  | 待对照 |
| 4128 | `servers.mjs:37` | function | tls — 内部箭头函数：构造 {enabled:true,server_name,certificate_path,key_path} |  |  | 待对照 |
| 4129 | `servers.mjs:39` | field | base — 公共字段 {tag: serverTag(s), listen:'::', listen_port: s.port} |  |  | 待对照 |
| 4130 | `servers.mjs:40` | branch | switch (s.protocol) — 按协议分发入站模板 |  |  | 待对照 |
| 4131 | `servers.mjs:41` | branch | case 'shadowsocks' — type shadowsocks + method/password |  |  | 待对照 |
| 4132 | `servers.mjs:43` | branch | case 'vless' — type vless + users[{uuid}]，tls===true 时附加 tls |  |  | 待对照 |
| 4133 | `servers.mjs:45` | branch | s.tls === true — VLESS 仅在显式开启时加 TLS 块 |  |  | 待对照 |
| 4134 | `servers.mjs:48` | branch | case 'tuic' — type tuic + users[{uuid,password}] + congestion_control bbr + tls alpn h3 |  |  | 待对照 |
| 4135 | `servers.mjs:52` | default | congestion_control — TUIC 固定拥塞控制 bbr |  |  | 待对照 |
| 4136 | `servers.mjs:55` | branch | case 'hysteria2' — type hysteria2 + users[{password}] + tls alpn h3 |  |  | 待对照 |
| 4137 | `servers.mjs:57` | branch | s.obfs — 填了 obfs 时附加 salamander 混淆 |  |  | 待对照 |
| 4138 | `servers.mjs:60` | branch | case 'mixed' — type mixed（SOCKS5+HTTP 同端口） |  |  | 待对照 |
| 4139 | `servers.mjs:63` | branch | s.username — 填用户名才加 users[{username,password}]，否则不认证 |  |  | 待对照 |
| 4140 | `servers.mjs:66` | default | default — 未知协议返回 null，随后被 filter(Boolean) 丢弃 |  |  | 待对照 |
| 4141 | `servers.mjs:69` | default | filter(Boolean) — 剔除未知协议产生的 null |  |  | 待对照 |
| 4142 | `servers.mjs:72` | export | configNeedsTlsKeypair — 导出箭头函数：inbounds 中存在带 tls.certificate_path 的入站即需要自签证书 |  |  | 待对照 |
| 4143 | `servers.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 4144 | `servers.test.mjs:2` | import | test — node:test |  |  | 待对照 |
| 4145 | `servers.test.mjs:3` | import | buildServerInbounds, configNeedsTlsKeypair, serverFirewallProto, serverWanExposed — 从 ./servers.mjs 导入被测导出 |  |  | 待对照 |
| 4146 | `servers.test.mjs:5` | constant | tls — 测试证书路径 {certPath:'/c.crt',keyPath:'/c.key'} |  |  | 待对照 |
| 4147 | `servers.test.mjs:7` | test | 四种协议各自的入站；停用不出；TUIC/HY2 自签 TLS，VLESS 按开关 — tag 依次 share-a..share-e（f 停用被过滤）；SS 字段完整；VLESS tls:true 带 certificate_path、tls:false 无 tls；TUIC alpn h3 + congestion_control bbr；HY2 obfs salamander；configNeedsTlsKeypair 判定；防火墙协议 tcp udp / tcp / udp |  |  | 待对照 |
| 4148 | `servers.test.mjs:31` | test | mixed：SOCKS5+HTTP 同端口，填用户名才认证，只走 TCP，不在 WAN 放行 — 无认证入站仅基础字段；有 username 时 users=[{username,password}]；不需要 TLS keypair；firewallProto 'tcp'；serverWanExposed mixed=false、shadowsocks=true |  |  | 待对照 |
| 4149 | `share-regions.mjs:1` | field | shareRegions — 注释：档案字段 shareRegions，未存/空数组 = 使用默认三组（中国大陆/港澳/其他） |  |  | 待对照 |
| 4150 | `share-regions.mjs:2` | file-write | defaults/share-share-regions-default.json — 默认值与 clients/core/regions-default.json 为同一份拷贝（测试核对一字不差） |  |  | 待对照 |
| 4151 | `share-regions.mjs:14` | import | createHash — node:crypto，用于地区分流版本指纹 |  |  | 待对照 |
| 4152 | `share-regions.mjs:15` | import | fs — node:fs，读取默认地区分流 JSON |  |  | 待对照 |
| 4153 | `share-regions.mjs:16` | import | normalizeCidr — 从 ./client-routes.mjs 导入 CIDR 规范化 |  |  | 待对照 |
| 4154 | `share-regions.mjs:17` | import | listTagForUrl — 从 ./rule-list.mjs 导入规则集链接 tag 生成 |  |  | 待对照 |
| 4155 | `share-regions.mjs:18` | import | dns-upstream.mjs 导出 — 导入 DEFAULT_DNS_PORT/MAX_DNS_EXTRAS/WAN_UPSTREAM/isDnsProtocol/isValidDnsPort/isValidDnsUpstream/isWanUpstream/regionDnsDefaults |  |  | 待对照 |
| 4156 | `share-regions.mjs:22` | export | SHARE_REGIONS_DEFAULT_FILE — 导出常量：默认 JSON 的 URL（../defaults/share-regions-default.json 相对 import.meta.url） |  |  | 待对照 |
| 4157 | `share-regions.mjs:25` | export | SHARE_REGION_RULE_TYPES — 导出常量（冻结）：geosite/geoip/domain/domainSuffix/domainKeyword/ipcidr/ruleUrl |  |  | 待对照 |
| 4158 | `share-regions.mjs:27` | export | SHARE_REGION_LEGACY_RULE_TYPES — 导出常量（冻结）：老 App 只认 geosite/geoip/domain/domainSuffix/ipcidr |  |  | 待对照 |
| 4159 | `share-regions.mjs:29` | export | SHARE_REGION_ACTIONS — 导出常量（冻结）：['direct','proxy'] |  |  | 待对照 |
| 4160 | `share-regions.mjs:30` | export | SHARE_GROUP_NAME_MAX — 导出常量：组名最大 30 字 |  |  | 待对照 |
| 4161 | `share-regions.mjs:31` | export | SHARE_GROUP_DESCRIPTION_MAX — 导出常量：组说明最大 120 字 |  |  | 待对照 |
| 4162 | `share-regions.mjs:32` | constant | LEGACY_NAME_LOCALES — 老多语种名称取值顺序 ['zh-CN','zh-TW','en'] |  |  | 待对照 |
| 4163 | `share-regions.mjs:33` | constant | MAX_GROUPS — 最多 12 组 |  |  | 待对照 |
| 4164 | `share-regions.mjs:34` | constant | MAX_RULES — 每组最多 200 条规则 |  |  | 待对照 |
| 4165 | `share-regions.mjs:35` | constant | GEO_NAME — 正则 /^[a-z0-9!@._-]{1,80}$/：geosite/geoip 名单名 |  |  | 待对照 |
| 4166 | `share-regions.mjs:36` | constant | DOMAIN — 正则 /^[A-Za-z0-9*_.-]{1,253}$/：域名类规则值 |  |  | 待对照 |
| 4167 | `share-regions.mjs:38` | constant | RULE_URL — 正则 /^https?:\/\/\S+$/i：规则集链接 |  |  | 待对照 |
| 4168 | `share-regions.mjs:39` | constant | RULE_URL_MAX — 规则集链接最长 2048 |  |  | 待对照 |
| 4169 | `share-regions.mjs:40` | constant | SIDES — DNS 两侧 ['direct','proxy'] |  |  | 待对照 |
| 4170 | `share-regions.mjs:42` | function | isPlainObject — 内部箭头函数：非 null 非数组的 object |  |  | 待对照 |
| 4171 | `share-regions.mjs:52` | export | shareGroupInCn — 导出函数：判断该组是否面向中国大陆（outside 组取反） |  |  | 待对照 |
| 4172 | `share-regions.mjs:53` | constant | listed — regions 中包含 'CN' |  |  | 待对照 |
| 4173 | `share-regions.mjs:54` | branch | regionMatch === 'outside' — 「之外」的组未列中国才算在中国大陆使用，故取反 |  |  | 待对照 |
| 4174 | `share-regions.mjs:56` | export | shareGroupDnsDefaults — 导出函数：按 cn/intl 取 regionDnsDefaults 的 DNS 默认值 |  |  | 待对照 |
| 4175 | `share-regions.mjs:59` | function | upstreamOf — 内部函数：系统 DNS 记号为固定 UDP 53；其余 trim 并用 fallbackProtocol/DEFAULT_DNS_PORT 补默认 |  |  | 待对照 |
| 4176 | `share-regions.mjs:60` | branch | isWanUpstream(server) — wan 记号 -> {server: WAN_UPSTREAM, protocol:'udp', port: 53} |  |  | 待对照 |
| 4177 | `share-regions.mjs:61` | branch | else — 普通上游：protocol ?? fallbackProtocol，port ?? DEFAULT_DNS_PORT |  |  | 待对照 |
| 4178 | `share-regions.mjs:62` | constant | FALLBACK_PROTOCOL — 两侧默认协议 { direct:'udp', proxy:'tcp' } |  |  | 待对照 |
| 4179 | `share-regions.mjs:65` | function | normalizeShareGroupDns — 内部函数：补齐/换算一组 DNS（含老写法 directResolver），只整理形状不校验 |  |  | 待对照 |
| 4180 | `share-regions.mjs:67` | branch | !isPlainObject(dns) — 未给 dns 时直接返回默认值 |  |  | 待对照 |
| 4181 | `share-regions.mjs:68` | branch | !SIDES.some(side => side in dns) — 老写法 { directResolver } 分支 |  |  | 待对照 |
| 4182 | `share-regions.mjs:70` | field | directResolver — 读取老字段 directResolver 并 trim |  |  | 待对照 |
| 4183 | `share-regions.mjs:71` | branch | resolver ? — 有值则替换 direct 为 udp/53，否则用默认 |  |  | 待对照 |
| 4184 | `share-regions.mjs:74` | branch | for (const side of SIDES) — 分别整理 direct / proxy 两侧 |  |  | 待对照 |
| 4185 | `share-regions.mjs:75` | branch | typeof dns[side] === 'string' && trim — 写了主上游则经 upstreamOf 归一 |  |  | 待对照 |
| 4186 | `share-regions.mjs:77` | default | head — 未写主上游时回落默认 server/protocol/port |  |  | 待对照 |
| 4187 | `share-regions.mjs:78` | branch | extras — 备用上游取数组，过滤非对象/空 server 后逐条 upstreamOf |  |  | 待对照 |
| 4188 | `share-regions.mjs:81` | field | side/directProtocol/directPort/directExtras — 写回 {side, sideProtocol, sidePort, sideExtras} 四个字段 |  |  | 待对照 |
| 4189 | `share-regions.mjs:86` | function | legacyName — 内部函数：多语种 name 按 zh-CN→zh-TW→en→任意非空取第一个 |  |  | 待对照 |
| 4190 | `share-regions.mjs:87` | branch | LEGACY_NAME_LOCALES.map(...).find — 按固定语种顺序取非空字符串 |  |  | 待对照 |
| 4191 | `share-regions.mjs:88` | default | Object.values(name).find — 固定语种都没有时取任意非空值 |  |  | 待对照 |
| 4192 | `share-regions.mjs:89` | default | legacyName:'' — 都取不到返回空串 |  |  | 待对照 |
| 4193 | `share-regions.mjs:93` | export | normalizeShareGroup — 导出函数：把一组整理成当前形状（老写法换算） |  |  | 待对照 |
| 4194 | `share-regions.mjs:94` | branch | !isPlainObject(g) — 非对象原样返回，由校验拦截 |  |  | 待对照 |
| 4195 | `share-regions.mjs:96` | field | id — 组 id 原样保留 |  |  | 待对照 |
| 4196 | `share-regions.mjs:97` | branch | name — 字符串 trim；对象走 legacyName；其余空串 |  |  | 待对照 |
| 4197 | `share-regions.mjs:98` | field | description — 字符串 trim，否则空串 |  |  | 待对照 |
| 4198 | `share-regions.mjs:99` | field | regions — 国家代码数组原样保留 |  |  | 待对照 |
| 4199 | `share-regions.mjs:100` | branch | regionMatch === 'outside' — 仅 outside 时写入 regionMatch 字段 |  |  | 待对照 |
| 4200 | `share-regions.mjs:101` | branch | default === true — 仅 true 时写入 default 字段 |  |  | 待对照 |
| 4201 | `share-regions.mjs:102` | field | rules — 规则数组原样保留 |  |  | 待对照 |
| 4202 | `share-regions.mjs:103` | field | catchAll — 规则都未命中时的动作原样保留 |  |  | 待对照 |
| 4203 | `share-regions.mjs:104` | field | dns — 经 normalizeShareGroupDns 补齐，inCn 由 shareGroupInCn 判定 |  |  | 待对照 |
| 4204 | `share-regions.mjs:108` | constant | DEFAULT_SHARE_REGIONS — 启动时 fs.readFileSync 读取默认 JSON 并逐组 normalizeShareGroup，Object.freeze |  |  | 待对照 |
| 4205 | `share-regions.mjs:111` | export | effectiveShareRegions — 导出函数：profile.shareRegions 非空则用之，否则默认三组，均 normalize |  |  | 待对照 |
| 4206 | `share-regions.mjs:115` | export | shareRegionsVersion — 导出函数：sha256(JSON) 取前 16 位作为客户端重拉指纹 |  |  | 待对照 |
| 4207 | `share-regions.mjs:118` | function | shareGroupDnsError — 内部函数：一组 DNS 校验，返回英文错误或 null |  |  | 待对照 |
| 4208 | `share-regions.mjs:120` | branch | for (const side of SIDES) — 两侧分别校验 |  |  | 待对照 |
| 4209 | `share-regions.mjs:122` | branch | extras.length > MAX_DNS_EXTRAS — 备用上游超限报错 |  |  | 待对照 |
| 4210 | `share-regions.mjs:125` | branch | isWanUpstream(e.server) — 系统 DNS 记号跳过 IP/协议/端口校验 |  |  | 待对照 |
| 4211 | `share-regions.mjs:126` | branch | !isValidDnsUpstream — 必须是 IP 或系统 DNS 记号 |  |  | 待对照 |
| 4212 | `share-regions.mjs:127` | branch | !isDnsProtocol — 协议必须是 udp 或 tcp |  |  | 待对照 |
| 4213 | `share-regions.mjs:128` | branch | !isValidDnsPort — 端口必须 1-65535 |  |  | 待对照 |
| 4214 | `share-regions.mjs:131` | branch | new Set(keys).size !== keys.length — 同一侧上游重复报错 |  |  | 待对照 |
| 4215 | `share-regions.mjs:133` | branch | shareGroupInCn(g) && proxy 侧含 wan — 中国大陆组的代理侧不得使用系统 DNS（境外域名被污染） |  |  | 待对照 |
| 4216 | `share-regions.mjs:136` | default | shareGroupDnsError:null — 无问题返回 null |  |  | 待对照 |
| 4217 | `share-regions.mjs:141` | export | validateShareRegions — 导出函数：校验 shareRegions，返回英文错误或 null |  |  | 待对照 |
| 4218 | `share-regions.mjs:142` | branch | !Array.isArray(input) — 非数组报错 |  |  | 待对照 |
| 4219 | `share-regions.mjs:143` | branch | input.length > MAX_GROUPS — 超过 12 组报错 |  |  | 待对照 |
| 4220 | `share-regions.mjs:144` | branch | !input.length — 空数组合法（回到默认三组） |  |  | 待对照 |
| 4221 | `share-regions.mjs:145` | branch | some(g => !isPlainObject(g)) — 条目必须是对象 |  |  | 待对照 |
| 4222 | `share-regions.mjs:146` | branch | 'default' in g && typeof !== boolean — default 必须是布尔 |  |  | 待对照 |
| 4223 | `share-regions.mjs:147` | branch | regionMatch 值校验 — 只能是 inside 或 outside |  |  | 待对照 |
| 4224 | `share-regions.mjs:153` | branch | id 格式 — 必须匹配 /^[a-z0-9_-]{1,32}$/ |  |  | 待对照 |
| 4225 | `share-regions.mjs:154` | branch | ids.has(g.id) — id 重复报错 |  |  | 待对照 |
| 4226 | `share-regions.mjs:156` | branch | !g.name — 组名必填 |  |  | 待对照 |
| 4227 | `share-regions.mjs:157` | branch | g.name.length > 30 — 组名超长报错 |  |  | 待对照 |
| 4228 | `share-regions.mjs:158` | branch | description 超长 — 说明超过 120 字报错 |  |  | 待对照 |
| 4229 | `share-regions.mjs:159` | branch | regions 校验 — 必须是 ISO 3166-1 alpha-2 两位大写代码数组 |  |  | 待对照 |
| 4230 | `share-regions.mjs:162` | branch | regionMatch === 'outside' — outside 组必须至少列一个地区 |  |  | 待对照 |
| 4231 | `share-regions.mjs:164` | branch | else — inside 组：同一地区不得归两组 |  |  | 待对照 |
| 4232 | `share-regions.mjs:167` | branch | claimed.has(r) — 地区归属冲突报错（同地区在两个 inside 组） |  |  | 待对照 |
| 4233 | `share-regions.mjs:171` | branch | g.default === true — 统计默认组数量 |  |  | 待对照 |
| 4234 | `share-regions.mjs:172` | branch | catchAll 不在 SHARE_REGION_ACTIONS — catchAll 必须是 direct 或 proxy |  |  | 待对照 |
| 4235 | `share-regions.mjs:174` | branch | dnsError — DNS 校验失败即返回其错误 |  |  | 待对照 |
| 4236 | `share-regions.mjs:175` | branch | rules 非数组或超过 200 — 规则数量校验 |  |  | 待对照 |
| 4237 | `share-regions.mjs:177` | branch | rules 条目非对象 — 每条规则必须是对象 |  |  | 待对照 |
| 4238 | `share-regions.mjs:178` | branch | SHARE_REGION_RULE_TYPES.includes(r.type) — 规则类型必须白名单内 |  |  | 待对照 |
| 4239 | `share-regions.mjs:179` | branch | SHARE_REGION_ACTIONS.includes(r.action) — 规则动作必须 direct 或 proxy |  |  | 待对照 |
| 4240 | `share-regions.mjs:181` | branch | ok（按类型选正则） — geosite/geoip 用 GEO_NAME；ipcidr 用 normalizeCidr 非空；ruleUrl 用 RULE_URL 且 <=2048；其余用 DOMAIN |  |  | 待对照 |
| 4241 | `share-regions.mjs:185` | branch | !ok — 规则值不合法报错 |  |  | 待对照 |
| 4242 | `share-regions.mjs:188` | branch | defaults !== 1 — 必须恰好一个默认组（无地区命中时使用） |  |  | 待对照 |
| 4243 | `share-regions.mjs:189` | default | validateShareRegions:null — 校验通过返回 null |  |  | 待对照 |
| 4244 | `share-regions.mjs:193` | export | collectShareRegionRuleUrls — 导出函数：收集地区组引用的规则集链接（去重） |  |  | 待对照 |
| 4245 | `share-regions.mjs:195` | branch | for (const g of groups) — groups 非数组按空处理 |  |  | 待对照 |
| 4246 | `share-regions.mjs:196` | branch | for (const r of g.rules) — 遍历每条规则 |  |  | 待对照 |
| 4247 | `share-regions.mjs:197` | branch | r.type === 'ruleUrl' — 取 trim 后的 URL，其余类型为空串 |  |  | 待对照 |
| 4248 | `share-regions.mjs:198` | branch | !seen.has(url) — 按 URL 去重，tag 由 listTagForUrl 生成 |  |  | 待对照 |
| 4249 | `share-regions.mjs:201` | default | {url,tag,optional:true} — 返回列表，optional:true（拉不到不让路由器部署失败） |  |  | 待对照 |
| 4250 | `share-regions.mjs:206` | export | shareRegionsForClient — 导出函数：发给 App 的组配置，默认 rulesVersion=1、setsFor=()=>[] |  |  | 待对照 |
| 4251 | `share-regions.mjs:209` | branch | rulesVersion >= 2 \|\| LEGACY 类型 — 新 App 保留全部类型；老 App 只留五种老类型 |  |  | 待对照 |
| 4252 | `share-regions.mjs:210` | branch | r.type === 'ruleUrl' — 给规则集链接补 sets（路由器编好的 .srs 清单） |  |  | 待对照 |
| 4253 | `share-regions.mjs:214` | function | cidrKey — 内部函数：IPv4 网段归一化键（掩码对齐），其它按 normalizeCidr |  |  | 待对照 |
| 4254 | `share-regions.mjs:217` | branch | !m — 非 IPv4 直接返回 normalizeCidr 结果 |  |  | 待对照 |
| 4255 | `share-regions.mjs:219` | default | mask — bits 为 0 时掩码为 0，否则 (0xffffffff << (32-bits)) >>> 0 |  |  | 待对照 |
| 4256 | `share-regions.mjs:220` | constant | net — IP 与掩码按位与得到网络地址 |  |  | 待对照 |
| 4257 | `share-regions.mjs:221` | default | cidrKey 输出 — 格式化为 a.b.c.d/bits |  |  | 待对照 |
| 4258 | `share-regions.mjs:228` | export | withHomeLanRules — 导出函数：给每组最前面自动加「局域网网段 -> 回路由器」规则，不写档案 |  |  | 待对照 |
| 4259 | `share-regions.mjs:229` | constant | lan — subnets 经 cidrKey 去重并过滤空值 |  |  | 待对照 |
| 4260 | `share-regions.mjs:230` | branch | !lan.length — 没有局域网网段时原样返回 |  |  | 待对照 |
| 4261 | `share-regions.mjs:232` | field | rules — 组规则数组，非数组按空处理 |  |  | 待对照 |
| 4262 | `share-regions.mjs:233` | constant | written — 该组已写过的 ipcidr 网段集合（cidrKey） |  |  | 待对照 |
| 4263 | `share-regions.mjs:234` | branch | auto — 仅加入未写过的网段，动作为 proxy（回路由器） |  |  | 待对照 |
| 4264 | `share-regions.mjs:235` | default | auto.length ? — 有自动规则则前置合并，否则返回原组 |  |  | 待对照 |
| 4265 | `share-regions.test.mjs:1` | import | assert — node:assert/strict |  |  | 待对照 |
| 4266 | `share-regions.test.mjs:2` | import | fs — node:fs，用于比对默认 JSON 与判断 clients/ 是否存在 |  |  | 待对照 |
| 4267 | `share-regions.test.mjs:3` | import | test — node:test |  |  | 待对照 |
| 4268 | `share-regions.test.mjs:4` | import | share-regions.mjs 导出 — 导入 DEFAULT_SHARE_REGIONS/SHARE_REGIONS_DEFAULT_FILE/collectShareRegionRuleUrls/effectiveShareRegions/normalizeShareGroup/shareRegionsForClient/shareRegionsVersion/validateShareRegions/withHomeLanRules |  |  | 待对照 |
| 4269 | `share-regions.test.mjs:8` | import | listTagForUrl — 从 ./rule-list.mjs 导入规则集链接 tag |  |  | 待对照 |
| 4270 | `share-regions.test.mjs:12` | constant | CLIENTS_DEFAULT — 客户端默认文件 URL：../../../clients/core/regions-default.json |  |  | 待对照 |
| 4271 | `share-regions.test.mjs:13` | test | panel default share regions are an exact copy of the clients default — skip 条件为 clients/ 不存在；读取两份文件逐字比较；DEFAULT_SHARE_REGIONS 的 id 为 ['cn','hkmo','other'] |  |  | 待对照 |
| 4272 | `share-regions.test.mjs:19` | test | default groups pass validation; empty list means back to defaults — 默认组校验为 null；[] 合法；effectiveShareRegions 空档案/空数组回默认；自定义非空时原样返回；版本指纹不同 |  |  | 待对照 |
| 4273 | `share-regions.test.mjs:29` | test | validation rejects malformed groups — 20 种非法输入（非数组/两个或零个默认/重复 id/地区冲突/小写地区/坏 catchAll/坏 resolver/坏 DNS/端口 70000/备用超限/重复上游/大陆代理侧系统 DNS/描述超长/default 非布尔/坏规则类型/坏 CIDR/坏 geo 名/空名/空白名/名字超长）均报错；裸 CIDR 10.1.2.3 归一后合法 |  |  | 待对照 |
| 4274 | `share-regions.test.mjs:58` | test | 一组：名字字符串 + 说明；DNS 与路由器 DNS 上游同形状 — cn 名称 中国大陆 且有 description；cn.dns 为 wan/udp/53 + 1.1.1.1 tcp/53；hkmo/other 代理侧 wan；非大陆组可加备用上游并通过校验 |  |  | 待对照 |
| 4275 | `share-regions.test.mjs:70` | test | 老写法照收：多语种名字与 directResolver 换算 — zh-TW 命中 中國大陸；description ''；directResolver 223.5.5.5 变 direct/udp/53；regions 空时 proxy 默认 wan；老写法与 outside 组一起通过校验；effective 名称 Else |  |  | 待对照 |
| 4276 | `share-regions.test.mjs:82` | test | 「在这些地区之外」：至少一个地区，可列别组地区 — regions [CN,HK,MO]+outside 通过且有 regionMatch；inside 组无 regionMatch 字段；仅 HK 的 outside 组报 cannot use the system DNS 且 dns.proxy 1.1.1.1；空 regions 报 needs at least one region；regionMatch 'except' 报错 |  |  | 待对照 |
| 4277 | `share-regions.test.mjs:105` | test | 域名关键词、规则集链接：能存，格式不对拦下 — domainKeyword openai 与 https 规则集链接通过；含空格关键词、ftp 链接、超 2048 长度链接报 invalid |  |  | 待对照 |
| 4278 | `share-regions.test.mjs:120` | test | 默认值照正式路由器：中国大陆组前五条走代理 — 前 5 条为 browserleaks 三域名与 googleapis.cn/google.cn 的 domainSuffix proxy；第 6 条 geosite cn direct |  |  | 待对照 |
| 4279 | `share-regions.test.mjs:127` | test | 发给 App：老 App 删新类型，rules=2 全给并带 sets，链接去重收集 — 默认 rulesVersion 只留 geosite；v2 保留四种类型且 ruleUrl 带 sets；非 ruleUrl 无 sets 字段；collectShareRegionRuleUrls 返回 [{url,tag,optional:true}]，默认组为空 |  |  | 待对照 |
| 4280 | `share-regions.test.mjs:146` | test | withHomeLanRules：每组最前带局域网网段 -> 回路由器 — 两条网段去重后前置 proxy 规则；档案原规则不变且无 ipcidr；已写 192.168.5.9/24 的组只补 10.0.0.0/24；空数组/undefined 原样返回；结果通过 validateShareRegions |  |  | 待对照 |
| 4281 | `sharelink.mjs:1` | import | createNode — 从 ./node-model.mjs 导入节点构造函数 |  |  | 待对照 |
| 4282 | `sharelink.mjs:2` | import | node-fields 归一化工具 — 导入 normalizeHopInterval/normalizeHopPorts/normalizeRealityShortId/normalizeUtlsFingerprint/normalizeVlessFlow/sip003Plugin |  |  | 待对照 |
| 4283 | `sharelink.mjs:3` | import | decodeBase64, parseUri — 从 ./codec.mjs 导入 base64 解码与 URI 解析 |  |  | 待对照 |
| 4284 | `sharelink.mjs:5` | export | SHARELINK_SCHEMES — 导出常量：支持的协议前缀 ['ss','vmess','vless','trojan','hysteria2','tuic','anytls','socks','socks5'] |  |  | 待对照 |
| 4285 | `sharelink.mjs:8` | function | safeDecode — 内部函数：decodeURIComponent 失败时回退原值 |  |  | 待对照 |
| 4286 | `sharelink.mjs:9` | branch | try decodeURIComponent — 正常解码 |  |  | 待对照 |
| 4287 | `sharelink.mjs:11` | branch | catch — 非法 % 序列时返回原串，不抛异常 |  |  | 待对照 |
| 4288 | `sharelink.mjs:17` | function | isPrintable — 内部箭头函数：不含控制字符即视为可打印（校验 base64 解码结果是文本凭据） |  |  | 待对照 |
| 4289 | `sharelink.mjs:20` | function | splitHostPort — 内部函数：拆 host:port，支持 [IPv6]:port |  |  | 待对照 |
| 4290 | `sharelink.mjs:21` | branch | hostport.startsWith('[') — IPv6 分支：取 ']' 前的 host，其后 ':' 后的 port |  |  | 待对照 |
| 4291 | `sharelink.mjs:28` | branch | lastIndexOf(':') — 非括号分支：按最后一个冒号拆分 |  |  | 待对照 |
| 4292 | `sharelink.mjs:29` | default | colon < 0 — 无冒号时 port 为空串 |  |  | 待对照 |
| 4293 | `sharelink.mjs:33` | function | parseSs — 内部函数：解析 ss://（SIP002 或整体 base64），返回节点或 null |  |  | 待对照 |
| 4294 | `sharelink.mjs:37` | branch | hashIdx >= 0 — 截出 # 后的节点名并 decodeURIComponent |  |  | 待对照 |
| 4295 | `sharelink.mjs:45` | branch | qIdx >= 0 — 解析 ?plugin= 参数 |  |  | 待对照 |
| 4296 | `sharelink.mjs:48` | command | sip003Plugin — 调用 sip003Plugin 换算插件字段；内核不支持的插件会抛 unsupported-plugin |  |  | 待对照 |
| 4297 | `sharelink.mjs:50` | branch | err.code === 'unsupported-plugin' — 不支持的插件向上抛（订阅记为跳过并说明） |  |  | 待对照 |
| 4298 | `sharelink.mjs:51` | default | 其他解析错误 — 返回 null 视为认不出 |  |  | 待对照 |
| 4299 | `sharelink.mjs:57` | branch | rest.includes('@') — SIP002 形态 userinfo@host:port |  |  | 待对照 |
| 4300 | `sharelink.mjs:66` | branch | plain.includes(':') — userinfo 含冒号当明文（SS-2022 可能 percent-encoded） |  |  | 待对照 |
| 4301 | `sharelink.mjs:68` | branch | else — 否则按 base64 解码 |  |  | 待对照 |
| 4302 | `sharelink.mjs:70` | branch | !decoded.includes(':') \|\| !isPrintable(decoded) — 解码结果不含冒号或非文本时返回 null |  |  | 待对照 |
| 4303 | `sharelink.mjs:77` | branch | else — 旧格式 base64(method:password@host:port) |  |  | 待对照 |
| 4304 | `sharelink.mjs:88` | export | createNode(ss) — 生成 type shadowsocks 节点，fields {method,password,...plugin}，source 'sharelink' |  |  | 待对照 |
| 4305 | `sharelink.mjs:94` | function | parseVmess — 内部函数：解析 vmess://（base64 JSON） |  |  | 待对照 |
| 4306 | `sharelink.mjs:95` | command | JSON.parse(decodeBase64(...)) — 解码 base64 并解析 JSON 配置 |  |  | 待对照 |
| 4307 | `sharelink.mjs:96` | default | net — conf.net 缺省 'tcp' |  |  | 待对照 |
| 4308 | `sharelink.mjs:97` | branch | net === 'h2' — h2 归一为 http |  |  | 待对照 |
| 4309 | `sharelink.mjs:100` | default | alter_id — conf.aid 缺省 0 |  |  | 待对照 |
| 4310 | `sharelink.mjs:101` | default | security — conf.scy 缺省 'auto' |  |  | 待对照 |
| 4311 | `sharelink.mjs:104` | branch | !SUPPORTED_TRANSPORTS.has(net) — kcp/xhttp/splithttp 等抛 unsupported transport |  |  | 待对照 |
| 4312 | `sharelink.mjs:105` | branch | net !== 'tcp' — 非 tcp 时构造 transport |  |  | 待对照 |
| 4313 | `sharelink.mjs:107` | branch | net === 'grpc' — grpc 的 serviceName 来自 conf.path（去前导斜杠） |  |  | 待对照 |
| 4314 | `sharelink.mjs:110` | branch | else — 其他传输：path 与 host 头 |  |  | 待对照 |
| 4315 | `sharelink.mjs:116` | branch | conf.tls === 'tls' \|\| 'reality' — 开启 TLS 块 |  |  | 待对照 |
| 4316 | `sharelink.mjs:119` | default | sni — sni 缺省用 ws/h2 的 host，再退空串 |  |  | 待对照 |
| 4317 | `sharelink.mjs:120` | branch | if (sni) — 有 sni 才写 server_name |  |  | 待对照 |
| 4318 | `sharelink.mjs:122` | export | createNode(vmess) — 生成 type vmess 节点，tag conf.ps，server conf.add，port conf.port |  |  | 待对照 |
| 4319 | `sharelink.mjs:128` | constant | SUPPORTED_TRANSPORTS — Set ['tcp','ws','http','grpc','httpupgrade','quic'] |  |  | 待对照 |
| 4320 | `sharelink.mjs:130` | function | buildTransportFromQuery — 内部函数：按 query 构造 transport（tcp/缺省返回 undefined） |  |  | 待对照 |
| 4321 | `sharelink.mjs:132` | default | !type \|\| type === 'tcp' — 无 type 或 tcp 返回 undefined |  |  | 待对照 |
| 4322 | `sharelink.mjs:133` | branch | type === 'h2' — h2 归一为 http |  |  | 待对照 |
| 4323 | `sharelink.mjs:135` | branch | !SUPPORTED_TRANSPORTS.has(type) — 不支持的传输抛 unsupported transport |  |  | 待对照 |
| 4324 | `sharelink.mjs:138` | branch | path — 有 path 才写 transport.path |  |  | 待对照 |
| 4325 | `sharelink.mjs:140` | branch | host — 有 host 才写 headers.Host |  |  | 待对照 |
| 4326 | `sharelink.mjs:142` | branch | serviceName — 有 serviceName 才写 transport.service_name |  |  | 待对照 |
| 4327 | `sharelink.mjs:147` | function | sniFallback — 内部箭头函数：SNI 兜底顺序 ws/h2 的 Host 头 → 服务器地址 |  |  | 待对照 |
| 4328 | `sharelink.mjs:149` | function | buildTlsFromQuery — 内部函数：按 query 构造 tls（含 alpn/insecure/utls/reality） |  |  | 待对照 |
| 4329 | `sharelink.mjs:151` | default | security — 不是 tls/reality/xtls 时返回 undefined |  |  | 待对照 |
| 4330 | `sharelink.mjs:153` | default | sni — query.sni 优先，否则 fallbackSni |  |  | 待对照 |
| 4331 | `sharelink.mjs:156` | branch | alpn — 逗号分隔拆分并 trim/filter 后写入 tls.alpn |  |  | 待对照 |
| 4332 | `sharelink.mjs:157` | branch | allowInsecure/insecure 为 1 或 true — 设置 tls.insecure = true |  |  | 待对照 |
| 4333 | `sharelink.mjs:159` | branch | fp — 设置 tls.utls = {enabled:true, fingerprint: normalizeUtlsFingerprint(fp)} |  |  | 待对照 |
| 4334 | `sharelink.mjs:160` | branch | security === 'reality' — 写入 tls.reality 块 |  |  | 待对照 |
| 4335 | `sharelink.mjs:163` | branch | pbk — 有公钥才写 reality.public_key |  |  | 待对照 |
| 4336 | `sharelink.mjs:165` | branch | sid !== undefined — normalizeRealityShortId 有结果才写 reality.short_id |  |  | 待对照 |
| 4337 | `sharelink.mjs:166` | default | !tls.utls — reality 必须 utls，缺省补 chrome |  |  | 待对照 |
| 4338 | `sharelink.mjs:171` | function | parseVless — 内部函数：解析 vless:// |  |  | 待对照 |
| 4339 | `sharelink.mjs:173` | field | uuid — u.userinfo 经 safeDecode 作为 uuid |  |  | 待对照 |
| 4340 | `sharelink.mjs:174` | branch | flow — normalizeVlessFlow 有值才写 fields.flow |  |  | 待对照 |
| 4341 | `sharelink.mjs:176` | branch | transport — 有传输层才写 fields.transport |  |  | 待对照 |
| 4342 | `sharelink.mjs:179` | default | tls fallback — sni 兜底 sniFallback(transport, u.host) |  |  | 待对照 |
| 4343 | `sharelink.mjs:181` | export | createNode(vless) — 生成 type vless 节点，server u.host、port u.port |  |  | 待对照 |
| 4344 | `sharelink.mjs:184` | function | parseTrojan — 内部函数：解析 trojan:// |  |  | 待对照 |
| 4345 | `sharelink.mjs:186` | field | password — u.userinfo 经 safeDecode 作为 password |  |  | 待对照 |
| 4346 | `sharelink.mjs:188` | branch | transport — 有传输层才写 fields.transport |  |  | 待对照 |
| 4347 | `sharelink.mjs:190` | default | security — 缺省视为 tls，以保留 insecure/reality/utls 字段 |  |  | 待对照 |
| 4348 | `sharelink.mjs:192` | default | tls — buildTlsFromQuery 无结果时回落 {enabled:true, server_name: fallback} |  |  | 待对照 |
| 4349 | `sharelink.mjs:194` | export | createNode(trojan) — 生成 type trojan 节点 |  |  | 待对照 |
| 4350 | `sharelink.mjs:201` | function | parseAnytls — 内部函数：解析 anytls://（与 trojan 同构，强制 TLS） |  |  | 待对照 |
| 4351 | `sharelink.mjs:203` | field | password — u.userinfo 经 safeDecode 作为 password |  |  | 待对照 |
| 4352 | `sharelink.mjs:204` | default | security — 缺省视为 tls，避免丢掉 insecure/sni/alpn/fp |  |  | 待对照 |
| 4353 | `sharelink.mjs:205` | default | tls — 无结果时回落 {enabled:true, server_name: u.host} |  |  | 待对照 |
| 4354 | `sharelink.mjs:206` | export | createNode(anytls) — 生成 type anytls 节点 |  |  | 待对照 |
| 4355 | `sharelink.mjs:214` | function | parseHysteria2 — 内部函数：解析 hysteria2://（含端口跳跃两种写法） |  |  | 待对照 |
| 4356 | `sharelink.mjs:218` | constant | authorityPorts — 正则匹配 host:20000-40000 / host:443,20000-40000 形式的端口跳跃 |  |  | 待对照 |
| 4357 | `sharelink.mjs:219` | branch | if (authorityPorts) — 摘出 hopSpec 并把端口替换为第一个端口，供 parseUri 解析 |  |  | 待对照 |
| 4358 | `sharelink.mjs:225` | default | server_ports — normalizeHopPorts(mport \|\| hopSpec) |  |  | 待对照 |
| 4359 | `sharelink.mjs:226` | branch | server_ports.length — 有跳跃端口才写 server_ports 与 hop_interval |  |  | 待对照 |
| 4360 | `sharelink.mjs:229` | branch | hop_interval — hop-interval/hopInterval/hop_interval 任一有值即写入 |  |  | 待对照 |
| 4361 | `sharelink.mjs:231` | default | security — 缺省视为 tls |  |  | 待对照 |
| 4362 | `sharelink.mjs:232` | default | tls — 无结果时回落 {enabled:true, server_name: u.host} |  |  | 待对照 |
| 4363 | `sharelink.mjs:234` | branch | obfs — 有 obfs 才写 {type, password?} |  |  | 待对照 |
| 4364 | `sharelink.mjs:237` | branch | op（obfs-password） — 有混淆密码才写 fields.obfs.password |  |  | 待对照 |
| 4365 | `sharelink.mjs:239` | export | createNode(hysteria2) — 生成 type hysteria2 节点 |  |  | 待对照 |
| 4366 | `sharelink.mjs:242` | function | parseTuic — 内部函数：解析 tuic://（先 split ':' 再逐段 decode） |  |  | 待对照 |
| 4367 | `sharelink.mjs:245` | field | ci — userinfo 首个冒号位置 |  |  | 待对照 |
| 4368 | `sharelink.mjs:247` | field | uuid — 冒号前为 uuid，无冒号时整段为 uuid |  |  | 待对照 |
| 4369 | `sharelink.mjs:248` | default | password — 冒号后为 password，无冒号时为空串 |  |  | 待对照 |
| 4370 | `sharelink.mjs:250` | branch | congestion_control — 有查询参数才写 fields.congestion_control |  |  | 待对照 |
| 4371 | `sharelink.mjs:252` | default | security — 缺省视为 tls |  |  | 待对照 |
| 4372 | `sharelink.mjs:253` | default | tls — 无结果时回落 {enabled:true, server_name: u.host} |  |  | 待对照 |
| 4373 | `sharelink.mjs:254` | export | createNode(tuic) — 生成 type tuic 节点 |  |  | 待对照 |
| 4374 | `sharelink.mjs:263` | function | parseSocks — 内部函数：解析 socks/socks4/socks4a/socks5/socks5h（含 base64 两种写法），只取版本与账号密码 |  |  | 待对照 |
| 4375 | `sharelink.mjs:264` | field | rest — 取 :// 之后的正文 |  |  | 待对照 |
| 4376 | `sharelink.mjs:267` | branch | hashIdx >= 0 — 截出 #fragment 作为节点名 |  |  | 待对照 |
| 4377 | `sharelink.mjs:271` | branch | qIdx >= 0 — 丢弃查询串（sni/fp 等一律忽略） |  |  | 待对照 |
| 4378 | `sharelink.mjs:276` | branch | rest.includes('@') — 带 userinfo 的写法 |  |  | 待对照 |
| 4379 | `sharelink.mjs:281` | branch | plain.includes(':') — 明文含冒号直接用 |  |  | 待对照 |
| 4380 | `sharelink.mjs:283` | branch | else — 尝试 base64(user:pass) |  |  | 待对照 |
| 4381 | `sharelink.mjs:288` | branch | !rest.includes(':') — 无冒号（且无 @）才可能整体 base64（base64 字母表无冒号） |  |  | 待对照 |
| 4382 | `sharelink.mjs:291` | branch | !isPrintable(decoded) — 解码非文本时返回 null |  |  | 待对照 |
| 4383 | `sharelink.mjs:293` | branch | at >= 0 — base64 内含 @ 时拆 userinfo 与 hostport，否则 creeds 为空 |  |  | 待对照 |
| 4384 | `sharelink.mjs:297` | constant | [server, port] — splitHostPort(hostport) |  |  | 待对照 |
| 4385 | `sharelink.mjs:299` | branch | if (creds) — 有凭据才写 username/password |  |  | 待对照 |
| 4386 | `sharelink.mjs:301` | field | username — 冒号前为用户名，无冒号时整段为用户名 |  |  | 待对照 |
| 4387 | `sharelink.mjs:302` | branch | ci >= 0 — 冒号后为 password |  |  | 待对照 |
| 4388 | `sharelink.mjs:305` | default | version — 内核默认 5，只有 4/4a 才写 fields.version |  |  | 待对照 |
| 4389 | `sharelink.mjs:306` | export | createNode(socks) — 生成 type socks 节点 |  |  | 待对照 |
| 4390 | `sharelink.mjs:312` | export | parseHttpProxyLink — 导出函数：解析 http(s):// 代理账号（仅链式代理用，不进分享链接分发） |  |  | 待对照 |
| 4391 | `sharelink.mjs:313` | command | REGEX http(s) — /^(https?):\/\/(.*)$/i 匹配并 trim 输入 |  |  | 待对照 |
| 4392 | `sharelink.mjs:314` | branch | !m — 不匹配返回 null |  |  | 待对照 |
| 4393 | `sharelink.mjs:318` | branch | hashIdx >= 0 — 截出 #fragment 作为节点名 |  |  | 待对照 |
| 4394 | `sharelink.mjs:322` | branch | rest.replace(/[/?].*$/,'') — 截断路径与查询串 |  |  | 待对照 |
| 4395 | `sharelink.mjs:326` | branch | at >= 0 — 拆 creds 与 hostport |  |  | 待对照 |
| 4396 | `sharelink.mjs:332` | branch | if (creds) — 有凭据才写 username/password |  |  | 待对照 |
| 4397 | `sharelink.mjs:337` | branch | m[1] === 'https' — https 时写 fields.tls = {enabled:true, server_name: server} |  |  | 待对照 |
| 4398 | `sharelink.mjs:338` | export | createNode(http) — 生成 type http 节点 |  |  | 待对照 |
| 4399 | `sharelink.mjs:341` | function | parseShareLinkStrict — 内部函数：按前缀分发到各协议解析器 |  |  | 待对照 |
| 4400 | `sharelink.mjs:342` | branch | ss:// — -> parseSs |  |  | 待对照 |
| 4401 | `sharelink.mjs:343` | branch | vmess:// — -> parseVmess |  |  | 待对照 |
| 4402 | `sharelink.mjs:344` | branch | vless:// — -> parseVless |  |  | 待对照 |
| 4403 | `sharelink.mjs:345` | branch | trojan:// — -> parseTrojan |  |  | 待对照 |
| 4404 | `sharelink.mjs:346` | branch | hysteria2:// — -> parseHysteria2 |  |  | 待对照 |
| 4405 | `sharelink.mjs:347` | branch | hy2:// — 重写为 hysteria2:// 后交给 parseHysteria2 |  |  | 待对照 |
| 4406 | `sharelink.mjs:348` | branch | tuic:// — -> parseTuic |  |  | 待对照 |
| 4407 | `sharelink.mjs:349` | branch | anytls:// — -> parseAnytls |  |  | 待对照 |
| 4408 | `sharelink.mjs:351` | branch | socks5:// — -> parseSocks(uri,'5') |  |  | 待对照 |
| 4409 | `sharelink.mjs:352` | branch | socks5h:// — -> parseSocks(uri,'5')（socks5h 是 curl 写法，出站无区别） |  |  | 待对照 |
| 4410 | `sharelink.mjs:353` | branch | socks4a:// — -> parseSocks(uri,'4a') |  |  | 待对照 |
| 4411 | `sharelink.mjs:354` | branch | socks4:// — -> parseSocks(uri,'4') |  |  | 待对照 |
| 4412 | `sharelink.mjs:355` | branch | socks:// — -> parseSocks(uri,'5') |  |  | 待对照 |
| 4413 | `sharelink.mjs:356` | default | 未知前缀 — 返回 null |  |  | 待对照 |
| 4414 | `sharelink.mjs:359` | export | parseShareLink — 导出函数：非字符串返回 null，异常一律吞掉返回 null |  |  | 待对照 |
| 4415 | `sharelink.mjs:360` | branch | typeof uri !== 'string' — 非字符串返回 null |  |  | 待对照 |
| 4416 | `sharelink.mjs:363` | branch | catch — 解析异常返回 null |  |  | 待对照 |
| 4417 | `sharelink.mjs:369` | constant | SHARELINK_TYPES — 前缀 -> 节点类型映射（ss/vmess/vless/trojan/hysteria2/hy2/tuic/anytls/socks*） |  |  | 待对照 |
| 4418 | `sharelink.mjs:377` | export | parseShareLinkDetailed — 导出函数：逐行解析订阅时用，返回 {node} 或 {skip:{type,reason,detail}} |  |  | 待对照 |
| 4419 | `sharelink.mjs:378` | command | REGEX scheme — /^([a-z][a-z0-9+.-]*):\/\//i 提取 scheme |  |  | 待对照 |
| 4420 | `sharelink.mjs:380` | default | type — SHARELINK_TYPES[scheme] 或原 scheme |  |  | 待对照 |
| 4421 | `sharelink.mjs:381` | branch | !SHARELINK_TYPES[scheme] — 未知协议 -> skip unsupported-type（无 scheme 记 invalid） |  |  | 待对照 |
| 4422 | `sharelink.mjs:384` | branch | node ? — 解析结果为 null 时 skip invalid |  |  | 待对照 |
| 4423 | `sharelink.mjs:387` | branch | err.code === 'unsupported-plugin' — skip unsupported-plugin，detail 取 err.detail 或 message |  |  | 待对照 |
| 4424 | `sharelink.mjs:388` | branch | /^unsupported transport:/ — skip unsupported-transport |  |  | 待对照 |
| 4425 | `sharelink.mjs:390` | branch | err.code === 'invalid-field' — 内核会拒收的字段 -> skip invalid 并带 detail |  |  | 待对照 |
| 4426 | `sharelink.mjs:391` | default | 其他异常 — skip invalid |  |  | 待对照 |
| 4427 | `sharelink.test.mjs:5` | test | test#1 — share-link parsing case |  |  | 待对照 |
| 4428 | `sharelink.test.mjs:17` | test | test#2 — share-link parsing case |  |  | 待对照 |
| 4429 | `sharelink.test.mjs:27` | test | test#3 — share-link parsing case |  |  | 待对照 |
| 4430 | `sharelink.test.mjs:45` | test | test#4 — share-link parsing case |  |  | 待对照 |
| 4431 | `sharelink.test.mjs:52` | test | test#5 — share-link parsing case |  |  | 待对照 |
| 4432 | `sharelink.test.mjs:66` | test | test#6 — share-link parsing case |  |  | 待对照 |
| 4433 | `sharelink.test.mjs:74` | test | test#7 — share-link parsing case |  |  | 待对照 |
| 4434 | `sharelink.test.mjs:85` | test | test#8 — share-link parsing case |  |  | 待对照 |
| 4435 | `sharelink.test.mjs:98` | test | test#9 — share-link parsing case |  |  | 待对照 |
| 4436 | `sharelink.test.mjs:118` | test | test#10 — share-link parsing case |  |  | 待对照 |
| 4437 | `sharelink.test.mjs:123` | test | test#11 — share-link parsing case |  |  | 待对照 |
| 4438 | `sharelink.test.mjs:129` | test | test#12 — share-link parsing case |  |  | 待对照 |
| 4439 | `sharelink.test.mjs:138` | test | test#13 — share-link parsing case |  |  | 待对照 |
| 4440 | `sharelink.test.mjs:145` | test | test#14 — share-link parsing case |  |  | 待对照 |
| 4441 | `sharelink.test.mjs:154` | test | test#15 — share-link parsing case |  |  | 待对照 |
| 4442 | `sharelink.test.mjs:159` | test | test#16 — share-link parsing case |  |  | 待对照 |
| 4443 | `sharelink.test.mjs:164` | test | test#17 — share-link parsing case |  |  | 待对照 |
| 4444 | `sharelink.test.mjs:170` | test | test#18 — share-link parsing case |  |  | 待对照 |
| 4445 | `sharelink.test.mjs:180` | test | test#19 — share-link parsing case |  |  | 待对照 |
| 4446 | `sharelink.test.mjs:185` | test | test#20 — share-link parsing case |  |  | 待对照 |
| 4447 | `sharelink.test.mjs:194` | test | test#21 — share-link parsing case |  |  | 待对照 |
| 4448 | `sharelink.test.mjs:206` | test | test#22 — share-link parsing case |  |  | 待对照 |
| 4449 | `sharelink.test.mjs:215` | test | test#23 — share-link parsing case |  |  | 待对照 |
| 4450 | `sharelink.test.mjs:223` | test | test#24 — share-link parsing case |  |  | 待对照 |
| 4451 | `sharelink.test.mjs:232` | test | test#25 — share-link parsing case |  |  | 待对照 |
| 4452 | `sharelink.test.mjs:238` | test | test#26 — share-link parsing case |  |  | 待对照 |
| 4453 | `sharelink.test.mjs:245` | test | test#27 — share-link parsing case |  |  | 待对照 |
| 4454 | `sharelink.test.mjs:252` | test | test#28 — share-link parsing case |  |  | 待对照 |
| 4455 | `sharelink.test.mjs:265` | test | test#29 — share-link parsing case |  |  | 待对照 |
| 4456 | `sharelink.test.mjs:276` | test | test#30 — share-link parsing case |  |  | 待对照 |
| 4457 | `singbox-in.mjs:1` | import | node-model import — imports createNode, NODE_TYPES |  |  | 待对照 |
| 4458 | `singbox-in.mjs:4` | constant | NON_NODE_TYPES — ignored non-node types |  |  | 待对照 |
| 4459 | `singbox-in.mjs:6` | export | parseSingboxOutbounds — parse sing-box JSON to nodes/skipped |  |  | 待对照 |
| 4460 | `singbox-in.mjs:11` | branch | JSON.parse — parse failure returns empty |  |  | 待对照 |
| 4461 | `singbox-in.mjs:15` | branch | outbounds array — missing outbounds -> [] |  |  | 待对照 |
| 4462 | `singbox-in.mjs:16` | branch | outbound loop — iterate outbounds |  |  | 待对照 |
| 4463 | `singbox-in.mjs:17` | branch | invalid object — skip non-object |  |  | 待对照 |
| 4464 | `singbox-in.mjs:18` | branch | non-node type — skip selector/urltest/direct/block/dns |  |  | 待对照 |
| 4465 | `singbox-in.mjs:19` | branch | unknown type — push skipped unknown type |  |  | 待对照 |
| 4466 | `singbox-in.mjs:23` | field | destructure outbound — type/tag/server/server_port + fields |  |  | 待对照 |
| 4467 | `singbox-in.mjs:25` | branch | createNode — create node with source singbox |  |  | 待对照 |
| 4468 | `singbox-in.mjs:28` | branch | invalid node — skipped invalid with detail |  |  | 待对照 |
| 4469 | `singbox-in.mjs:31` | branch | endpoints array — missing endpoints -> [] |  |  | 待对照 |
| 4470 | `singbox-in.mjs:32` | branch | endpoint loop — iterate endpoints |  |  | 待对照 |
| 4471 | `singbox-in.mjs:33` | branch | wireguard endpoint — only wireguard endpoints |  |  | 待对照 |
| 4472 | `singbox-in.mjs:34` | field | peer — first peer |  |  | 待对照 |
| 4473 | `singbox-in.mjs:37` | field | wireguard node — tag/address/port/private_key/public_key/local_address/psk |  |  | 待对照 |
| 4474 | `singbox-in.mjs:47` | branch | invalid endpoint — skipped invalid |  |  | 待对照 |
| 4475 | `singbox-in.mjs:50` | branch | return — {nodes, skipped} |  |  | 待对照 |
| 4476 | `singbox-in.test.mjs:1` | import | assert — import assert from 'node:assert/strict' |  |  | 待对照 |
| 4477 | `singbox-in.test.mjs:2` | import | test — import test from 'node:test' |  |  | 待对照 |
| 4478 | `singbox-in.test.mjs:3` | import | parseSingboxOutbounds — import { parseSingboxOutbounds } from './singbox-in.mjs' |  |  | 待对照 |
| 4479 | `singbox-in.test.mjs:5` | constant | doc — JSON fixture：outbounds 含 shadowsocks(SS-US)、vless(VL)、selector(PROXY)、direct(direct)、ssh(SSH) |  |  | 待对照 |
| 4480 | `singbox-in.test.mjs:16` | test | parseSingboxOutbounds 只取代理节点 — test 用例：只取代理节点，忽略 selector/direct，未知代理计入 skipped |  |  | 待对照 |
| 4481 | `singbox-in.test.mjs:17` | test | parseSingboxOutbounds(doc) — 解构返回 { nodes, skipped } 作为后续断言输入 |  |  | 待对照 |
| 4482 | `singbox-in.test.mjs:18` | test | nodes.originalTag — 断言节点集合排序后为 ['SS-US','VL']（过滤分支：排除 selector/direct/ssh） |  |  | 待对照 |
| 4483 | `singbox-in.test.mjs:19` | test | nodes.fields.method — 断言 SS-US 的 fields.method 透传为 'aes-256-gcm' |  |  | 待对照 |
| 4484 | `singbox-in.test.mjs:20` | test | skipped — 断言 skipped 深等于 [{name:'SSH',type:'ssh'}] |  |  | 待对照 |
| 4485 | `singbox-in.test.mjs:23` | test | 从 endpoints 采 wireguard — test 用例：endpoints 中的 wireguard 也被采集成节点 |  |  | 待对照 |
| 4486 | `singbox-in.test.mjs:24` | constant | doc — JSON fixture：endpoints 含 wireguard(WG)，outbounds 含 shadowsocks(SS) |  |  | 待对照 |
| 4487 | `singbox-in.test.mjs:28` | test | parseSingboxOutbounds(doc) — 调用解析并取 nodes |  |  | 待对照 |
| 4488 | `singbox-in.test.mjs:30` | test | wg.type — 断言 wireguard 类型为 'wireguard' |  |  | 待对照 |
| 4489 | `singbox-in.test.mjs:31` | test | wg.server — 断言 server 取 peers[0].address = 'wg.com' |  |  | 待对照 |
| 4490 | `singbox-in.test.mjs:32` | test | wg.server_port — 断言 server_port 取 peers[0].port = 51820 |  |  | 待对照 |
| 4491 | `singbox-in.test.mjs:33` | test | wg.fields.private_key — 断言 fields.private_key 透传 'PRIV=' |  |  | 待对照 |
| 4492 | `singbox-in.test.mjs:34` | test | wg.fields.peer_public_key — 断言 fields.peer_public_key 取 peers[0].public_key |  |  | 待对照 |
| 4493 | `singbox-in.test.mjs:35` | test | wg.fields.local_address — 断言 fields.local_address 深等于 ['10.0.0.2/32'] |  |  | 待对照 |
| 4494 | `subscription-fetch.mjs:4` | import | parseSubscription — import { parseSubscription } from './subscription.mjs' |  |  | 待对照 |
| 4495 | `subscription-fetch.mjs:5` | import | excludeNodes, previewRename, renameNodes, subscriptionRenameOptions — import { excludeNodes, previewRename, renameNodes, subscriptionRenameOptions } from './rename.mjs' |  |  | 待对照 |
| 4496 | `subscription-fetch.mjs:15` | export | SUBSCRIPTION_USER_AGENTS — export const，Object.freeze 的 UA 尝试顺序数组（Clash 类在前、sing-box 次之、Open-Box 最后） |  |  | 待对照 |
| 4497 | `subscription-fetch.mjs:16` | constant | SUBSCRIPTION_USER_AGENTS[0] — 'clash-verge/v2.0.0' |  |  | 待对照 |
| 4498 | `subscription-fetch.mjs:17` | constant | SUBSCRIPTION_USER_AGENTS[1] — 'ClashMetaForAndroid/2.11.0' |  |  | 待对照 |
| 4499 | `subscription-fetch.mjs:18` | constant | SUBSCRIPTION_USER_AGENTS[2] — 'mihomo/1.19.0' |  |  | 待对照 |
| 4500 | `subscription-fetch.mjs:19` | constant | SUBSCRIPTION_USER_AGENTS[3] — 'clash-verge-rev/2.3.0' |  |  | 待对照 |
| 4501 | `subscription-fetch.mjs:20` | constant | SUBSCRIPTION_USER_AGENTS[4] — 'sing-box/1.14.0' |  |  | 待对照 |
| 4502 | `subscription-fetch.mjs:21` | constant | SUBSCRIPTION_USER_AGENTS[5] — 'Open-Box/1.0'（自有 UA，放在最后） |  |  | 待对照 |
| 4503 | `subscription-fetch.mjs:24` | constant | SUBSCRIPTION_FETCH_TIMEOUT_MS — 默认超时 15000 ms |  |  | 待对照 |
| 4504 | `subscription-fetch.mjs:25` | constant | MAX_SUBSCRIPTION_RESPONSE_BYTES — 响应体上限 5 * 1024 * 1024 字节 |  |  | 待对照 |
| 4505 | `subscription-fetch.mjs:26` | constant | MAX_SUBSCRIPTION_REDIRECTS — 最大跳转数 3 |  |  | 待对照 |
| 4506 | `subscription-fetch.mjs:30` | function | normalizeUrls — export const 箭头函数 (urls, url)：数组非空优先，否则字符串 url 包成单元素数组，空则 []（默认值分支 line 31） |  |  | 待对照 |
| 4507 | `subscription-fetch.mjs:32` | branch | normalizeUrls 归一化 — Set 去重 + filter 只留 string + trim + filter(Boolean) 去空，保留原顺序 |  |  | 待对照 |
| 4508 | `subscription-fetch.mjs:36` | function | subscriptionUrls — export const 箭头函数 (sub)：优先 sub.urls 非空数组，否则 sub.url 包数组，均无则 [] |  |  | 待对照 |
| 4509 | `subscription-fetch.mjs:43` | function | describeEmptyResult — export const 箭头函数 ({ format, skipped })，零节点时生成原因文案 |  |  | 待对照 |
| 4510 | `subscription-fetch.mjs:44` | branch | format === 'unknown' — 格式无法识别，返回提示确认填的是订阅链接而非机场网页地址 |  |  | 待对照 |
| 4511 | `subscription-fetch.mjs:48` | default | skipped — skipped 缺省回退 [] |  |  | 待对照 |
| 4512 | `subscription-fetch.mjs:49` | branch | list.length — 有跳过记录时按「协议 + 原因」分组统计 |  |  | 待对照 |
| 4513 | `subscription-fetch.mjs:52` | constant | groups — Map 累加 label → count |  |  | 待对照 |
| 4514 | `subscription-fetch.mjs:53` | branch | for (const s of list) — 遍历 skipped 记录，groups.set(label, 旧值\|\|0 + 1) |  |  | 待对照 |
| 4515 | `subscription-fetch.mjs:57` | branch | parts — 拼接为 `${count} 个 ${label}` 并用、连接 |  |  | 待对照 |
| 4516 | `subscription-fetch.mjs:58` | branch | 返回「节点都用不了」文案 — `订阅解析成功（${format} 格式）,但节点都用不了:...` |  |  | 待对照 |
| 4517 | `subscription-fetch.mjs:60` | default | describeEmptyResult 兜底 — `订阅解析成功（${format} 格式）,但里面一个节点都没有。` |  |  | 待对照 |
| 4518 | `subscription-fetch.mjs:64` | function | skippedLabel — 模块内 const 箭头函数 ({ type, reason, detail })，把 skipped 记录翻成中文标签 |  |  | 待对照 |
| 4519 | `subscription-fetch.mjs:65` | default | name — type 缺省回退 '认不出的行' |  |  | 待对照 |
| 4520 | `subscription-fetch.mjs:66` | branch | reason === 'unsupported-transport' — 去掉前缀 unsupported transport: 并转大写，输出「XX 传输,内核没有这种传输」 |  |  | 待对照 |
| 4521 | `subscription-fetch.mjs:70` | branch | reason === 'unsupported-plugin' — 输出「XX 插件不支持」 |  |  | 待对照 |
| 4522 | `subscription-fetch.mjs:71` | branch | reason === 'invalid' — 输出「链接或字段写法不对」 |  |  | 待对照 |
| 4523 | `subscription-fetch.mjs:72` | default | skippedLabel 兜底 — 输出「不支持这种协议」 |  |  | 待对照 |
| 4524 | `subscription-fetch.mjs:77` | constant | LINK_INVALID_STATUSES — Set([401, 403, 404, 410])，视为订阅链接失效的状态码 |  |  | 待对照 |
| 4525 | `subscription-fetch.mjs:78` | export | describeRejection — export const (statuses, tried)：全部尝试被状态码拒时的说明文案 |  |  | 待对照 |
| 4526 | `subscription-fetch.mjs:80` | branch | statuses[0] === 429 — 首次请求即 429 → 返回「订阅服务器限流了(HTTP 429...)」 |  |  | 待对照 |
| 4527 | `subscription-fetch.mjs:81` | branch | codes — 去重、剔除 429、升序排序得到状态码列表 |  |  | 待对照 |
| 4528 | `subscription-fetch.mjs:82` | constant | codeText — `HTTP ${codes.join(' / ')}` |  |  | 待对照 |
| 4529 | `subscription-fetch.mjs:83` | branch | codes.every(LINK_INVALID_STATUSES.has) — 全部为 401/403/404/410 → 「订阅链接被机场拒绝」，提示换新链接 |  |  | 待对照 |
| 4530 | `subscription-fetch.mjs:86` | branch | codes.every(c >= 500) — 全部 5xx → 「订阅服务器出错)，稍后再试」 |  |  | 待对照 |
| 4531 | `subscription-fetch.mjs:87` | default | describeRejection 兜底 — 其它状态码 → 「订阅服务器拒绝了请求(...)，请联系机场」 |  |  | 待对照 |
| 4532 | `subscription-fetch.mjs:96` | export | newAttemptState — export const 返回初始过程状态 { statuses: [], rejected: [], firstParsed: null, transportError: '' } |  |  | 待对照 |
| 4533 | `subscription-fetch.mjs:103` | export | evaluateAttempt — export const (state, { userAgent, status, body, usage = null, error = '' }) → { action, state, part? } |  |  | 待对照 |
| 4534 | `subscription-fetch.mjs:104` | constant | next — 复制 state，statuses / rejected 浅拷贝成新数组 |  |  | 待对照 |
| 4535 | `subscription-fetch.mjs:105` | branch | if (error) — 传输层错误 → 记录 transportError 与 rejected「UA → error」，action 'stop' |  |  | 待对照 |
| 4536 | `subscription-fetch.mjs:110` | branch | !(status >= 200 && status < 300) — 非 2xx → rejected 记录「UA → HTTP status」，statuses 追加状态码 |  |  | 待对照 |
| 4537 | `subscription-fetch.mjs:114` | branch | status === 429 ? 'stop' : 'next' — 429 直接停，其它状态码换下一个 UA |  |  | 待对照 |
| 4538 | `subscription-fetch.mjs:116` | branch | parseSubscription(body \|\| '') — 2xx 时解析响应体（缺省 ''） |  |  | 待对照 |
| 4539 | `subscription-fetch.mjs:117` | branch | parsed.nodes.length — 解析出节点 → action 'accept'，part = {...parsed, usage} |  |  | 待对照 |
| 4540 | `subscription-fetch.mjs:118` | branch | if (!next.firstParsed) — 解析成功但零节点时记录首个 firstParsed（报错时优先） |  |  | 待对照 |
| 4541 | `subscription-fetch.mjs:119` | default | evaluateAttempt 无节点 — action 'next' 表示换下一个 UA |  |  | 待对照 |
| 4542 | `subscription-fetch.mjs:123` | export | attemptsTried — export const (state)：按 rejected 明细去掉 curl 前缀、切 ' → ' 取 UA，Set 去重计数 |  |  | 待对照 |
| 4543 | `subscription-fetch.mjs:126` | export | attemptFailure — export const (state)：一个地址试完后没拿到节点的报错优先级 |  |  | 待对照 |
| 4544 | `subscription-fetch.mjs:127` | branch | if (state.firstParsed) — 优先 describeEmptyResult(firstParsed) |  |  | 待对照 |
| 4545 | `subscription-fetch.mjs:128` | branch | if (state.transportError) — 次优先返回传输层错误原文 |  |  | 待对照 |
| 4546 | `subscription-fetch.mjs:129` | default | describeRejection — 兜底按状态码描述（含 attemptsTried 计数） |  |  | 待对照 |
| 4547 | `subscription-fetch.mjs:138` | export | finishSubscription — export const ({ parts, renameOptions, name })：多地址/单地址统一收尾（过滤 → 改名 → 预览） |  |  | 待对照 |
| 4548 | `subscription-fetch.mjs:139` | constant | base / opts — subscriptionRenameOptions(renameOptions, name) 归一化，base 进持久化、effective 用于改名 |  |  | 待对照 |
| 4549 | `subscription-fetch.mjs:140` | branch | parts.length === 1 — 单地址直接取 parts[0]，否则 mergeParts(parts) 合并 |  |  | 待对照 |
| 4550 | `subscription-fetch.mjs:141` | branch | excludeNodes — 在改名之前按 opts（缺省 {}）过滤 kept/excluded/disabled |  |  | 待对照 |
| 4551 | `subscription-fetch.mjs:143` | function | renameNodes — 对 kept 执行改名得到 renamed |  |  | 待对照 |
| 4552 | `subscription-fetch.mjs:148` | function | previewRename — 对 kept 生成改名预览表 |  |  | 待对照 |
| 4553 | `subscription-fetch.mjs:151` | default | usage — parsed.usage 缺省回退 null（粘贴内容无 subscription-userinfo） |  |  | 待对照 |
| 4554 | `subscription-fetch.mjs:155` | function | mergeParts — 模块内 const 箭头函数 (parts)：按地址顺序拼接节点并去重（镜像地址同节点只留一份） |  |  | 待对照 |
| 4555 | `subscription-fetch.mjs:156` | constant | seen — Set 存放 JSON.stringify(node) 去重键 |  |  | 待对照 |
| 4556 | `subscription-fetch.mjs:158` | branch | for (const part of parts) — 外层遍历每个地址的 part |  |  | 待对照 |
| 4557 | `subscription-fetch.mjs:159` | branch | for (const node of part.nodes) — 内层遍历节点 |  |  | 待对照 |
| 4558 | `subscription-fetch.mjs:161` | branch | if (seen.has(key)) continue — 重复节点跳过 |  |  | 待对照 |
| 4559 | `subscription-fetch.mjs:166` | constant | formats — 各 part format 去重后用 + 连接 |  |  | 待对照 |
| 4560 | `subscription-fetch.mjs:167` | default | mergeParts 返回 — { nodes, skipped: flatMap, format: formats.join('+'), usage: 首个非空 usage 或 null } |  |  | 待对照 |
| 4561 | `subscription-fetch.mjs:171` | export | refreshedFields — export const (resolved, now)：刷新成功后订阅记录要更新的字段（now 为毫秒） |  |  | 待对照 |
| 4562 | `subscription-fetch.mjs:172` | field | format — 写入 resolved.format |  |  | 待对照 |
| 4563 | `subscription-fetch.mjs:173` | field | nodeCount — 写入 resolved.renamed.length |  |  | 待对照 |
| 4564 | `subscription-fetch.mjs:174` | default | renameOptions — resolved.renameOptions 缺省回退 {} |  |  | 待对照 |
| 4565 | `subscription-fetch.mjs:175` | field | updatedAt — 写入 now |  |  | 待对照 |
| 4566 | `subscription-fetch.mjs:176` | branch | ...(resolved.usage ? ... : {}) — 有 usage 时附加 { ...usage, at: now }，否则不带该字段 |  |  | 待对照 |
| 4567 | `subscription-schedule.mjs:8` | export | normalizeAutoUpdate — export const (raw)：把定期更新计划归一化，关掉/不合法返回 null |  |  | 待对照 |
| 4568 | `subscription-schedule.mjs:9` | branch | !raw \|\| typeof raw !== 'object' \|\| raw.enabled !== true — 非对象或 enabled 非 true → 返回 null |  |  | 待对照 |
| 4569 | `subscription-schedule.mjs:10` | branch | raw.mode === 'hours' — 按小时模式分支：hours 取 1~23 整数 |  |  | 待对照 |
| 4570 | `subscription-schedule.mjs:11` | default | hours — Math.round(Number(raw.hours)) \|\| 6，clamp 到 1~23（缺省 6 小时） |  |  | 待对照 |
| 4571 | `subscription-schedule.mjs:12` | branch | 返回 { enabled: true, mode: 'hours', hours } — 按小时计划输出 |  |  | 待对照 |
| 4572 | `subscription-schedule.mjs:14` | default | days — Math.round(Number(raw.days)) \|\| 1，clamp 到 1~30（缺省 1 天） |  |  | 待对照 |
| 4573 | `subscription-schedule.mjs:15` | default | hour — Math.round(Number(raw.hour)) \|\| 0，clamp 到 0~23（缺省 0 点） |  |  | 待对照 |
| 4574 | `subscription-schedule.mjs:16` | branch | 返回 { enabled: true, days, hour } — 按天计划输出 |  |  | 待对照 |
| 4575 | `subscription-schedule.mjs:20` | constant | DAY_MS — 24 * 3600 * 1000 |  |  | 待对照 |
| 4576 | `subscription-schedule.mjs:21` | constant | HOUR_MS — 3600 * 1000 |  |  | 待对照 |
| 4577 | `subscription-schedule.mjs:23` | function | toMs — const 箭头函数：undefined/null/'' → null；number 原样；其它 Date.parse(String(value))（坏值 NaN） |  |  | 待对照 |
| 4578 | `subscription-schedule.mjs:28` | export | subscriptionDue — export const ({ plan, enabled, updatedAt, lastAt, lastDay, now, hour, today }) → { due, lastDay } |  |  | 待对照 |
| 4579 | `subscription-schedule.mjs:30` | branch | enabled === false \|\| !plan \|\| plan.enabled !== true — 停用或无有效计划 → { due: false, lastDay } |  |  | 待对照 |
| 4580 | `subscription-schedule.mjs:31` | constant | last — 上次拉取时间经 toMs(lastAt) 归一 |  |  | 待对照 |
| 4581 | `subscription-schedule.mjs:32` | branch | plan.mode === 'hours' — 按小时计划：只看离上次够不够 |  |  | 待对照 |
| 4582 | `subscription-schedule.mjs:33` | default | hours — Number(plan.hours) \|\| 6，至少 1 小时 |  |  | 待对照 |
| 4583 | `subscription-schedule.mjs:34` | branch | since — 有 lastAt 用 lastAt，否则回退 updatedAt（Number），都没有则 null |  |  | 待对照 |
| 4584 | `subscription-schedule.mjs:35` | branch | due 计算 — now - since < hours*HOUR_MS - 60*1000 时不到点（留 1 分钟余量），否则 due |  |  | 待对照 |
| 4585 | `subscription-schedule.mjs:37` | branch | plan.hour !== hour \|\| lastDay === today — 小时不对或今天已看 → { due: false, lastDay } |  |  | 待对照 |
| 4586 | `subscription-schedule.mjs:38` | default | days — Number(plan.days) \|\| 1，至少 1 天 |  |  | 待对照 |
| 4587 | `subscription-schedule.mjs:39` | branch | due 计算（按天） — last 为 null 或 now - last >= (days - 0.5) * DAY_MS；到点即把 lastDay 记成 today |  |  | 待对照 |
| 4588 | `subscription-schedule.mjs:43` | export | subscriptionSettled — export const ({ plan, ok, lastAt, now, today })：拉完后记录 lastDay/lastAt |  |  | 待对照 |
| 4589 | `subscription-schedule.mjs:44` | field | lastDay — 始终写 today |  |  | 待对照 |
| 4590 | `subscription-schedule.mjs:45` | branch | ok \|\| plan.mode === 'hours' — 成功或按小时模式（失败也记）写 now，否则保留 lastAt；按天失败不动 |  |  | 待对照 |
| 4591 | `subscription-share-names.mjs:1` | import | YAML — import YAML from 'yaml' |  |  | 待对照 |
| 4592 | `subscription-share-names.mjs:2` | import | decodeBase64 — import { decodeBase64 } from './codec.mjs' |  |  | 待对照 |
| 4593 | `subscription-share-names.mjs:3` | import | parseShareLink — import { parseShareLink } from './sharelink.mjs' |  |  | 待对照 |
| 4594 | `subscription-share-names.mjs:4` | import | parseClashProxies — import { parseClashProxies } from './clash.mjs' |  |  | 待对照 |
| 4595 | `subscription-share-names.mjs:5` | import | parseSingboxOutbounds — import { parseSingboxOutbounds } from './singbox-in.mjs' |  |  | 待对照 |
| 4596 | `subscription-share-names.mjs:6` | import | detectSubscriptionFormat — import { detectSubscriptionFormat } from './subscription.mjs' |  |  | 待对照 |
| 4597 | `subscription-share-names.mjs:7` | import | excludeNodes, renameNodes, subscriptionRenameOptions — import { excludeNodes, renameNodes, subscriptionRenameOptions } from './rename.mjs' |  |  | 待对照 |
| 4598 | `subscription-share-names.mjs:9` | function | nodeKey — const 箭头函数：JSON.stringify([originalTag, type, server, server_port]) 作为节点去重键 |  |  | 待对照 |
| 4599 | `subscription-share-names.mjs:12` | function | renameLink — const (line, name)：只改分享链接名称，保留原始协议字段 |  |  | 待对照 |
| 4600 | `subscription-share-names.mjs:13` | branch | line.startsWith('vmess://') — vmess 分享链接分支：base64 解码 JSON 后改 ps |  |  | 待对照 |
| 4601 | `subscription-share-names.mjs:14` | branch | JSON.parse(decodeBase64(...)) — 去掉 vmess:// 前缀后 base64 解码并解析 |  |  | 待对照 |
| 4602 | `subscription-share-names.mjs:15` | field | config.ps — 写入新的节点名 ps |  |  | 待对照 |
| 4603 | `subscription-share-names.mjs:16` | branch | 返回 vmess:// + base64 — 重新编码为 vmess://<base64(JSON)> |  |  | 待对照 |
| 4604 | `subscription-share-names.mjs:18` | default | 通用分享链接改名 — 截断 # 之后内容（line.split('#', 1)[0]）并追加 #<encodeURIComponent(name)> |  |  | 待对照 |
| 4605 | `subscription-share-names.mjs:21` | function | renameSingboxReferences — const 递归函数 (value, names)：改写 sing-box 文档中的 outbound/detour/default/outbounds 引用 |  |  | 待对照 |
| 4606 | `subscription-share-names.mjs:22` | branch | !value \|\| typeof value !== 'object' — 非对象直接返回（递归终止） |  |  | 待对照 |
| 4607 | `subscription-share-names.mjs:23` | branch | for (const [key, item] of Object.entries(value)) — 遍历对象所有键 |  |  | 待对照 |
| 4608 | `subscription-share-names.mjs:24` | branch | ['outbound','detour','default'].includes(key) && typeof item === 'string' — 引用字段命中则 names.get(item) ?? item 替换 |  |  | 待对照 |
| 4609 | `subscription-share-names.mjs:26` | branch | key === 'outbounds' && Array.isArray(item) — outbounds 数组：先映射字符串引用，再逐项递归 |  |  | 待对照 |
| 4610 | `subscription-share-names.mjs:29` | default | 递归其它字段 — else 分支 renameSingboxReferences(item, names) |  |  | 待对照 |
| 4611 | `subscription-share-names.mjs:35` | function | renameClashReferences — const (doc, names)：改写 Clash proxy-groups、dialer-proxy、rules、sub-rules 中的节点引用 |  |  | 待对照 |
| 4612 | `subscription-share-names.mjs:36` | branch | for (const group of doc['proxy-groups'] \|\| []) — 遍历代理组（缺省 []） |  |  | 待对照 |
| 4613 | `subscription-share-names.mjs:37` | branch | Array.isArray(group.proxies) — group.proxies 逐项替换为 names 映射后的名称 |  |  | 待对照 |
| 4614 | `subscription-share-names.mjs:39` | branch | for (const proxy of doc.proxies) — 遍历 proxies |  |  | 待对照 |
| 4615 | `subscription-share-names.mjs:40` | branch | names.has(proxy['dialer-proxy']) — dialer-proxy 命中则替换 |  |  | 待对照 |
| 4616 | `subscription-share-names.mjs:42` | function | renameRule — const (rule)：按逗号拆分规则，改写最后（或倒数第二，若末项为 no-resolve）字段 |  |  | 待对照 |
| 4617 | `subscription-share-names.mjs:43` | branch | typeof rule !== 'string' — 非字符串规则原样返回 |  |  | 待对照 |
| 4618 | `subscription-share-names.mjs:45` | branch | index — fields.length - (末项 === 'no-resolve' ? 2 : 1) |  |  | 待对照 |
| 4619 | `subscription-share-names.mjs:46` | branch | index > 0 && names.has(fields[index]) — 命中的目标节点名替换 |  |  | 待对照 |
| 4620 | `subscription-share-names.mjs:49` | branch | Array.isArray(doc.rules) — rules 数组逐项 renameRule |  |  | 待对照 |
| 4621 | `subscription-share-names.mjs:50` | branch | for (const [name, rules] of Object.entries(doc['sub-rules'] \|\| {})) — 遍历 sub-rules（缺省 {}） |  |  | 待对照 |
| 4622 | `subscription-share-names.mjs:51` | branch | Array.isArray(rules) — 子规则数组逐项 renameRule |  |  | 待对照 |
| 4623 | `subscription-share-names.mjs:55` | export | applySubscriptionShareNames — export const (content, subscription, storedNodes = [])：按面板命名规则改写订阅原文里的节点名称，保留协议字段 |  |  | 待对照 |
| 4624 | `subscription-share-names.mjs:56` | constant | entries — 收集 { node, setName }（node 带 shareIndex） |  |  | 待对照 |
| 4625 | `subscription-share-names.mjs:57` | constant | render — 按格式延迟绑定的原文渲染函数 |  |  | 待对照 |
| 4626 | `subscription-share-names.mjs:58` | constant | references — Map：原名称 → 新名称，供 singbox/clash 引用改写 |  |  | 待对照 |
| 4627 | `subscription-share-names.mjs:59` | function | add — const (node, setName)：node 存在时 push { node: {...node, shareIndex: entries.length}, setName } |  |  | 待对照 |
| 4628 | `subscription-share-names.mjs:62` | branch | detectSubscriptionFormat(content) — 识别订阅格式，决定分支 |  |  | 待对照 |
| 4629 | `subscription-share-names.mjs:63` | branch | format === 'sharelink' — 分享链接分支：按行解析 |  |  | 待对照 |
| 4630 | `subscription-share-names.mjs:64` | branch | content.split(/\r?\n/) — 按行拆分（兼容 CRLF） |  |  | 待对照 |
| 4631 | `subscription-share-names.mjs:65` | branch | lines.forEach — 逐行处理，index 用于回写 |  |  | 待对照 |
| 4632 | `subscription-share-names.mjs:67` | branch | add(parseShareLink(line), setName) — 解析分享链接；setName 用 renameLink 就地改写 lines[index] |  |  | 待对照 |
| 4633 | `subscription-share-names.mjs:69` | default | render（sharelink） — lines.join('\n') 输出 |  |  | 待对照 |
| 4634 | `subscription-share-names.mjs:70` | branch | format === 'clash' — Clash YAML 分支 |  |  | 待对照 |
| 4635 | `subscription-share-names.mjs:71` | branch | YAML.parse(content) — 解析为 doc |  |  | 待对照 |
| 4636 | `subscription-share-names.mjs:72` | branch | for (const proxy of doc.proxies \|\| []) — 逐个 proxy 解析成节点（缺省 []） |  |  | 待对照 |
| 4637 | `subscription-share-names.mjs:73` | branch | parseClashProxies(YAML.stringify({proxies:[proxy]})).nodes[0] — 单 proxy 重新序列化解析得到节点 |  |  | 待对照 |
| 4638 | `subscription-share-names.mjs:74` | field | proxy.name — setName 就地改写 proxy.name |  |  | 待对照 |
| 4639 | `subscription-share-names.mjs:76` | default | render（clash） — renameClashReferences(doc, references) 后 YAML.stringify |  |  | 待对照 |
| 4640 | `subscription-share-names.mjs:77` | branch | format === 'singbox' — sing-box JSON 分支 |  |  | 待对照 |
| 4641 | `subscription-share-names.mjs:78` | branch | JSON.parse(content) — 解析为 doc |  |  | 待对照 |
| 4642 | `subscription-share-names.mjs:79` | branch | for (const key of ['outbounds','endpoints']) — 同时处理 outbounds 与 endpoints 两组 |  |  | 待对照 |
| 4643 | `subscription-share-names.mjs:80` | branch | for (const outbound of doc[key] \|\| []) — 逐个 outbound（缺省 []） |  |  | 待对照 |
| 4644 | `subscription-share-names.mjs:81` | branch | parseSingboxOutbounds(JSON.stringify({[key]:[outbound]})) — 单条重新序列化解析得到节点 |  |  | 待对照 |
| 4645 | `subscription-share-names.mjs:82` | field | outbound.tag — setName 就地改写 tag |  |  | 待对照 |
| 4646 | `subscription-share-names.mjs:85` | default | render（singbox） — renameSingboxReferences 后 JSON.stringify(doc, null, 2) |  |  | 待对照 |
| 4647 | `subscription-share-names.mjs:86` | default | 其它格式 — else return content（原样返回，不修改） |  |  | 待对照 |
| 4648 | `subscription-share-names.mjs:90` | default | renameOptions — subscriptionRenameOptions(subscription.renameOptions ?? { enabled: false }, subscription.name) |  |  | 待对照 |
| 4649 | `subscription-share-names.mjs:91` | branch | excludeNodes — 用 effective 过滤 entries 节点得到 kept |  |  | 待对照 |
| 4650 | `subscription-share-names.mjs:92` | constant | keptIndices — Set(kept 的 shareIndex) |  |  | 待对照 |
| 4651 | `subscription-share-names.mjs:93` | constant | remaining — 未被过滤的条目节点，参与统一编号以保持已导入节点编号稳定 |  |  | 待对照 |
| 4652 | `subscription-share-names.mjs:94` | branch | generated — renameNodes([...kept, ...remaining], effective) 生成 shareIndex → tag 的 Map |  |  | 待对照 |
| 4653 | `subscription-share-names.mjs:95` | constant | saved — Map：nodeKey → 面板已存 tag 队列 |  |  | 待对照 |
| 4654 | `subscription-share-names.mjs:96` | branch | for (const node of storedNodes) — 遍历已存节点 |  |  | 待对照 |
| 4655 | `subscription-share-names.mjs:97` | branch | node.subscriptionId !== subscription.id — 非本订阅节点 continue 跳过 |  |  | 待对照 |
| 4656 | `subscription-share-names.mjs:99` | branch | if (!saved.has(key)) — 首次出现初始化空数组 |  |  | 待对照 |
| 4657 | `subscription-share-names.mjs:100` | branch | saved.get(key).push(node.tag) — 按出现顺序排入已存 tag |  |  | 待对照 |
| 4658 | `subscription-share-names.mjs:102` | constant | changed — 标记是否有名称改动，初始 false |  |  | 待对照 |
| 4659 | `subscription-share-names.mjs:103` | branch | for (const { node, setName } of entries) — 逐条比对并改名 |  |  | 待对照 |
| 4660 | `subscription-share-names.mjs:105` | branch | name 解析 — saved.get(nodeKey)?.shift() ?? generated.get(shareIndex) ?? node.originalTag |  |  | 待对照 |
| 4661 | `subscription-share-names.mjs:106` | branch | if (name === node.originalTag) continue — 名称未变则跳过 |  |  | 待对照 |
| 4662 | `subscription-share-names.mjs:107` | function | setName(name) — 按格式回写原文名称 |  |  | 待对照 |
| 4663 | `subscription-share-names.mjs:108` | branch | if (!references.has(node.originalTag)) — 记录原名称 → 新名称映射 |  |  | 待对照 |
| 4664 | `subscription-share-names.mjs:109` | branch | changed = true — 标记有改动 |  |  | 待对照 |
| 4665 | `subscription-share-names.mjs:111` | default | 返回值 — 有改动返回 render()，否则原样返回 content |  |  | 待对照 |
| 4666 | `subscription-share-names.mjs:116` | export | toClashProxy — export const (node)：把通用节点转换为最小 Clash/Mihomo proxy 对象 |  |  | 待对照 |
| 4667 | `subscription-share-names.mjs:117` | default | fields — node.fields 缺省回退 {} |  |  | 待对照 |
| 4668 | `subscription-share-names.mjs:118` | branch | type 映射 — shadowsocks→ss、socks→socks5，其它原样 |  |  | 待对照 |
| 4669 | `subscription-share-names.mjs:119` | field | proxy 基础字段 — { name: node.tag, type, server, port: node.server_port } |  |  | 待对照 |
| 4670 | `subscription-share-names.mjs:120` | constant | copy — ['password','uuid','flow','username','obfs'] 直接透传字段 |  |  | 待对照 |
| 4671 | `subscription-share-names.mjs:121` | branch | for (const key of copy) — fields[key] !== undefined 时写入 proxy[key] |  |  | 待对照 |
| 4672 | `subscription-share-names.mjs:122` | branch | node.type === 'shadowsocks' && fields.method — method 写入 proxy.cipher |  |  | 待对照 |
| 4673 | `subscription-share-names.mjs:123` | branch | node.type === 'vmess' — vmess 分支 |  |  | 待对照 |
| 4674 | `subscription-share-names.mjs:124` | default | proxy.cipher — fields.security 缺省 'auto' |  |  | 待对照 |
| 4675 | `subscription-share-names.mjs:125` | default | proxy.alterId — parseInt(fields.alter_id ?? 0) 或 0 |  |  | 待对照 |
| 4676 | `subscription-share-names.mjs:127` | branch | node.type === 'wireguard' — wireguard 分支 |  |  | 待对照 |
| 4677 | `subscription-share-names.mjs:128` | field | proxy['private-key'] — fields.private_key 存在时写入 |  |  | 待对照 |
| 4678 | `subscription-share-names.mjs:129` | field | proxy['public-key'] — fields.peer_public_key 存在时写入 |  |  | 待对照 |
| 4679 | `subscription-share-names.mjs:130` | branch | address — local_address 为数组取第一个，否则原值 |  |  | 待对照 |
| 4680 | `subscription-share-names.mjs:131` | field | proxy.ip — 去掉 /掩码 后缀后写入 ip |  |  | 待对照 |
| 4681 | `subscription-share-names.mjs:133` | branch | if (fields.plugin) — 插件分支 |  |  | 待对照 |
| 4682 | `subscription-share-names.mjs:134` | branch | proxy.plugin — obfs-local 映射为 obfs |  |  | 待对照 |
| 4683 | `subscription-share-names.mjs:135` | branch | plugin_opts 解析 — 按 ; 与 = 拆分并 trim，过滤空键 |  |  | 待对照 |
| 4684 | `subscription-share-names.mjs:136` | branch | Object.keys(opts).length — 有内容才写 proxy['plugin-opts'] |  |  | 待对照 |
| 4685 | `subscription-share-names.mjs:138` | branch | if (fields.tls) — TLS 分支 |  |  | 待对照 |
| 4686 | `subscription-share-names.mjs:139` | default | proxy.tls — fields.tls.enabled !== false（缺省 true） |  |  | 待对照 |
| 4687 | `subscription-share-names.mjs:140` | field | proxy.servername — fields.tls.server_name 存在时写入 |  |  | 待对照 |
| 4688 | `subscription-share-names.mjs:141` | field | proxy['skip-cert-verify'] — tls.insecure 为真时写 true |  |  | 待对照 |
| 4689 | `subscription-share-names.mjs:142` | field | proxy['client-fingerprint'] — tls.utls.fingerprint 存在时写入 |  |  | 待对照 |
| 4690 | `subscription-share-names.mjs:143` | field | proxy['reality-opts'] — tls.reality.public_key 存在时写 public-key，short_id 存在时附 short-id |  |  | 待对照 |
| 4691 | `subscription-share-names.mjs:145` | constant | transport — fields.transport |  |  | 待对照 |
| 4692 | `subscription-share-names.mjs:146` | branch | if (transport) — 传输层分支 |  |  | 待对照 |
| 4693 | `subscription-share-names.mjs:147` | branch | proxy.network — http 映射为 h2，其它用 transport.type |  |  | 待对照 |
| 4694 | `subscription-share-names.mjs:148` | field | proxy['ws-opts'] — ws：path 与 headers 存在时写入 |  |  | 待对照 |
| 4695 | `subscription-share-names.mjs:149` | field | proxy['grpc-opts'] — grpc 且有 service_name 时写 grpc-service-name |  |  | 待对照 |
| 4696 | `subscription-share-names.mjs:150` | field | proxy['http-opts'] — http：path 包成数组，Host 包成 headers.Host 数组 |  |  | 待对照 |
| 4697 | `subscription-share-names.mjs:152` | branch | fields.obfs?.type — 写 proxy.obfs，有 password 时写 obfs-password |  |  | 待对照 |
| 4698 | `subscription-share-names.mjs:153` | default | return proxy — 返回组装好的 Clash proxy 对象 |  |  | 待对照 |
| 4699 | `subscription-share-names.test.mjs:1` | import | assert — import assert from 'node:assert/strict' |  |  | 待对照 |
| 4700 | `subscription-share-names.test.mjs:2` | import | test — import test from 'node:test' |  |  | 待对照 |
| 4701 | `subscription-share-names.test.mjs:3` | import | YAML — import YAML from 'yaml' |  |  | 待对照 |
| 4702 | `subscription-share-names.test.mjs:4` | import | applySubscriptionShareNames — import { applySubscriptionShareNames } from './subscription-share-names.mjs' |  |  | 待对照 |
| 4703 | `subscription-share-names.test.mjs:5` | import | parseSubscription — import { parseSubscription } from './subscription.mjs' |  |  | 待对照 |
| 4704 | `subscription-share-names.test.mjs:6` | import | resolveNodes — import { resolveNodes } from '../api/subscriptions.mjs'（用路由器同一套命名做基准） |  |  | 待对照 |
| 4705 | `subscription-share-names.test.mjs:8` | function | link — const 辅助：生成 anytls 分享链接（可带 host、自定义参数 custom=keep%2Fme） |  |  | 待对照 |
| 4706 | `subscription-share-names.test.mjs:9` | function | names — const 辅助：parseSubscription(text).nodes.map(node => node.tag) |  |  | 待对照 |
| 4707 | `subscription-share-names.test.mjs:11` | test | shares use the same automatic names... — test 用例：分享与导入使用相同自动命名/手工覆盖/前缀 |  |  | 待对照 |
| 4708 | `subscription-share-names.test.mjs:12` | constant | content — 4 条分享链接：香港A、日本A、香港B、香港C |  |  | 待对照 |
| 4709 | `subscription-share-names.test.mjs:13` | constant | sub — 订阅 fixture：id 'one'、name '机场'、renameOptions(enabled/usePrefix/prefix/template/seqPad/overrides) |  |  | 待对照 |
| 4710 | `subscription-share-names.test.mjs:17` | test | resolveNodes — 以路由器 resolveNodes 计算基准名称（content, undefined, renameOptions） |  |  | 待对照 |
| 4711 | `subscription-share-names.test.mjs:18` | test | expected — originalTag → tag 的 Map |  |  | 待对照 |
| 4712 | `subscription-share-names.test.mjs:20` | test | assert.deepEqual(names(output), expected) — 断言分享输出名称与导入结果一一对应 |  |  | 待对照 |
| 4713 | `subscription-share-names.test.mjs:21` | test | assert 具体名称 — ['机场 \| 香港-001','机场 \| 日本-001','机场 \| 家里 $&','机场 \| 香港-002'] |  |  | 待对照 |
| 4714 | `subscription-share-names.test.mjs:22` | test | assert 连接部分不变 — 逐行比较 '#' 之前内容，确认只改名称 |  |  | 待对照 |
| 4715 | `subscription-share-names.test.mjs:25` | test | unconfigured or disabled renaming preserves originals... — test 用例：未配置/关闭改名时原样返回，手工名与前缀仍生效 |  |  | 待对照 |
| 4716 | `subscription-share-names.test.mjs:26` | constant | content — 2 条链接：🇭🇰香港01、原名 & 中文 |  |  | 待对照 |
| 4717 | `subscription-share-names.test.mjs:27` | branch | for (const renameOptions of [undefined, null, { enabled: false }]) — 三种关闭/缺省 renameOptions 逐一验证 |  |  | 待对照 |
| 4718 | `subscription-share-names.test.mjs:28` | test | assert.equal(..., content) — 断言返回原文不变 |  |  | 待对照 |
| 4719 | `subscription-share-names.test.mjs:30` | test | output — enabled:false + usePrefix + overrides，仍应套前缀与手工名 |  |  | 待对照 |
| 4720 | `subscription-share-names.test.mjs:33` | test | assert names(output) — 断言 ['自建 \| 家宽','自建 \| 原名 & 中文'] |  |  | 待对照 |
| 4721 | `subscription-share-names.test.mjs:36` | test | existing nodes use their final panel names... — test 用例：已导入节点用面板最终名，不跨订阅取名 |  |  | 待对照 |
| 4722 | `subscription-share-names.test.mjs:37` | constant | content — 同 tag 香港A 的两条链接（host 不同） |  |  | 待对照 |
| 4723 | `subscription-share-names.test.mjs:39` | constant | saved — storedNodes：另一订阅的同名节点 + 本订阅两节点（含顺序颠倒） |  |  | 待对照 |
| 4724 | `subscription-share-names.test.mjs:44` | test | assert names(...) — 断言结果 ['面板中的名字','香港-01-2'] |  |  | 待对照 |
| 4725 | `subscription-share-names.test.mjs:48` | test | other shared entries follow rename rules... — test 用例：其余分享条目遵循改名规则且不打乱已导入序号 |  |  | 待对照 |
| 4726 | `subscription-share-names.test.mjs:49` | constant | content — 香港A/B/C/D 四条链接 |  |  | 待对照 |
| 4727 | `subscription-share-names.test.mjs:50` | test | applySubscriptionShareNames — renameOptions: enabled + excludeKeywords(香港A) + disabled(香港B) |  |  | 待对照 |
| 4728 | `subscription-share-names.test.mjs:53` | test | assert names(output) — 断言 ['香港-03','香港-04','香港-01','香港-02'] |  |  | 待对照 |
| 4729 | `subscription-share-names.test.mjs:56` | test | VMess updates the base64 JSON ps... — test 用例：VMess 只改 base64 JSON 的 ps，保留连接与扩展字段 |  |  | 待对照 |
| 4730 | `subscription-share-names.test.mjs:57` | constant | config — vmess 配置：v/ps/add/port/id/aid/net/tls/host/path/custom |  |  | 待对照 |
| 4731 | `subscription-share-names.test.mjs:58` | constant | content — vmess:// + base64(JSON) |  |  | 待对照 |
| 4732 | `subscription-share-names.test.mjs:59` | test | output — 调用 applySubscriptionShareNames（enabled:true） |  |  | 待对照 |
| 4733 | `subscription-share-names.test.mjs:60` | test | assert 解码结果 — 断言 {...config, ps:'香港-01'} 完全一致 |  |  | 待对照 |
| 4734 | `subscription-share-names.test.mjs:63` | test | Clash names and group, dialer and rule references... — test 用例：Clash 名称、组、dialer-proxy、规则引用同步改且不改凭据 |  |  | 待对照 |
| 4735 | `subscription-share-names.test.mjs:64` | constant | proxy — ss proxy：含 dialer-proxy 与 custom-options |  |  | 待对照 |
| 4736 | `subscription-share-names.test.mjs:65` | constant | doc — Clash 文档：proxies + proxy-groups + rules（含 no-resolve 规则） |  |  | 待对照 |
| 4737 | `subscription-share-names.test.mjs:67` | test | output — YAML.stringify → applySubscriptionShareNames → YAML.parse |  |  | 待对照 |
| 4738 | `subscription-share-names.test.mjs:68` | test | assert output.proxies — 名称与 dialer-proxy 均改为 '机场 \| 香港-01' |  |  | 待对照 |
| 4739 | `subscription-share-names.test.mjs:69` | test | assert proxy-groups[0].proxies — 组内引用改名，DIRECT 保留 |  |  | 待对照 |
| 4740 | `subscription-share-names.test.mjs:70` | test | assert output.rules — DOMAIN / IP-CIDR(+no-resolve) 引用改名，MATCH,手动 不动 |  |  | 待对照 |
| 4741 | `subscription-share-names.test.mjs:73` | test | sing-box node tags, selector defaults, detours... — test 用例：sing-box tag、selector default、detour、route 引用一致 |  |  | 待对照 |
| 4742 | `subscription-share-names.test.mjs:74` | constant | proxy — anytls outbound：tag 香港A + custom 字段 |  |  | 待对照 |
| 4743 | `subscription-share-names.test.mjs:75` | constant | doc — outbounds：anytls + selector(outbounds/default) + direct(detour)；route.rules 引用 |  |  | 待对照 |
| 4744 | `subscription-share-names.test.mjs:77` | test | output — JSON.stringify → applySubscriptionShareNames → JSON.parse |  |  | 待对照 |
| 4745 | `subscription-share-names.test.mjs:78` | test | assert outbounds[0] — tag 改为 '香港-01'，其余字段保留 |  |  | 待对照 |
| 4746 | `subscription-share-names.test.mjs:79` | test | assert outbounds[1] — selector 的 outbounds 与 default 改为 '香港-01' |  |  | 待对照 |
| 4747 | `subscription-share-names.test.mjs:80` | test | assert detour — direct 的 detour 改为 '香港-01' |  |  | 待对照 |
| 4748 | `subscription-share-names.test.mjs:81` | test | assert route.rules[0].outbound — route 规则 outbound 改为 '香港-01' |  |  | 待对照 |
| 4749 | `subscription-userinfo.mjs:5` | constant | FIELDS — ['upload','download','total','expire'] 允许解析的四个字段 |  |  | 待对照 |
| 4750 | `subscription-userinfo.mjs:7` | export | parseSubscriptionUserinfo — export const (header)：解析 subscription-userinfo 头，只解析不猜，缺的字段为 null |  |  | 待对照 |
| 4751 | `subscription-userinfo.mjs:8` | default | text — 非字符串 header 当 '' 处理 |  |  | 待对照 |
| 4752 | `subscription-userinfo.mjs:9` | branch | if (!text.trim()) — 空/纯空白 → 返回 null |  |  | 待对照 |
| 4753 | `subscription-userinfo.mjs:10` | default | out — 初始 { upload: null, download: null, total: null, expire: null } |  |  | 待对照 |
| 4754 | `subscription-userinfo.mjs:11` | constant | seen — 标记是否解析到至少一个合法字段，初始 false |  |  | 待对照 |
| 4755 | `subscription-userinfo.mjs:12` | branch | for (const part of text.split(';')) — 按 ; 分段遍历 |  |  | 待对照 |
| 4756 | `subscription-userinfo.mjs:13` | branch | const i = part.indexOf('=') — 定位键值分隔符 |  |  | 待对照 |
| 4757 | `subscription-userinfo.mjs:14` | branch | if (i <= 0) continue — 无键或空键跳过 |  |  | 待对照 |
| 4758 | `subscription-userinfo.mjs:15` | branch | key — 键 trim 后转小写 |  |  | 待对照 |
| 4759 | `subscription-userinfo.mjs:16` | branch | if (!FIELDS.includes(key)) continue — 非四个已知字段跳过 |  |  | 待对照 |
| 4760 | `subscription-userinfo.mjs:17` | branch | value — Number(值 trim) |  |  | 待对照 |
| 4761 | `subscription-userinfo.mjs:18` | branch | if (!Number.isFinite(value) \|\| value < 0) continue — 非有限数或负数跳过 |  |  | 待对照 |
| 4762 | `subscription-userinfo.mjs:20` | branch | value === 0 && (key === 'total' \|\| key === 'expire') — total=0 / expire=0 视为没给，跳过 |  |  | 待对照 |
| 4763 | `subscription-userinfo.mjs:21` | field | out[key] — 取整后写入对应字段（Math.floor） |  |  | 待对照 |
| 4764 | `subscription-userinfo.mjs:22` | branch | seen = true — 标记已有合法字段 |  |  | 待对照 |
| 4765 | `subscription-userinfo.mjs:24` | default | 返回值 — seen 为真返回 out，否则 null |  |  | 待对照 |
| 4766 | `subscription-userinfo.mjs:28` | export | userinfoFromHeaders — export const (headers)：从 fetch Response 的 headers.get 或普通对象取 subscription-userinfo |  |  | 待对照 |
| 4767 | `subscription-userinfo.mjs:29` | branch | if (!headers) — 无 headers → null |  |  | 待对照 |
| 4768 | `subscription-userinfo.mjs:30` | branch | typeof headers.get === 'function' — Headers 对象：headers.get('subscription-userinfo') 后解析 |  |  | 待对照 |
| 4769 | `subscription-userinfo.mjs:31` | branch | Object.keys(headers).find(...) — 普通对象：不区分大小写查找键（缺省不中则 null） |  |  | 待对照 |
| 4770 | `subscription-userinfo.mjs:32` | default | 普通对象分支返回 — 命中键则 parseSubscriptionUserinfo(headers[key])，否则 null |  |  | 待对照 |
| 4771 | `subscription-userinfo.test.mjs:1` | import | assert — import assert from 'node:assert/strict' |  |  | 待对照 |
| 4772 | `subscription-userinfo.test.mjs:2` | import | test — import test from 'node:test' |  |  | 待对照 |
| 4773 | `subscription-userinfo.test.mjs:3` | import | parseSubscriptionUserinfo, userinfoFromHeaders — import from './subscription-userinfo.mjs' |  |  | 待对照 |
| 4774 | `subscription-userinfo.test.mjs:5` | test | subscription-userinfo:四项都在、缺项、乱值、空头 — test 用例：完整头、缺项、非法值、空头 |  |  | 待对照 |
| 4775 | `subscription-userinfo.test.mjs:6` | test | 四项齐全 — 断言 upload=123/download=456/total=107374182400/expire=1735660800 |  |  | 待对照 |
| 4776 | `subscription-userinfo.test.mjs:7` | test | 缺项 + 大小写 — 'Upload=1;download=2' → total/expire 为 null |  |  | 待对照 |
| 4777 | `subscription-userinfo.test.mjs:8` | test | 乱值 — upload=abc 与 total=-5 → null；expire=1.9e9 → 1900000000（取整） |  |  | 待对照 |
| 4778 | `subscription-userinfo.test.mjs:9` | test | 无已知字段 — 'foo=1' → null |  |  | 待对照 |
| 4779 | `subscription-userinfo.test.mjs:10` | test | 全 0 — upload/download 保留 0，total/expire=0 视为没给 → null（避免显示 1970-01-01） |  |  | 待对照 |
| 4780 | `subscription-userinfo.test.mjs:11` | test | 空字符串 — '' → null |  |  | 待对照 |
| 4781 | `subscription-userinfo.test.mjs:12` | test | undefined — parseSubscriptionUserinfo(undefined) → null |  |  | 待对照 |
| 4782 | `subscription-userinfo.test.mjs:15` | test | 从 Response 的 headers.get 或普通对象里取 — test 用例：userinfoFromHeaders 两条分支 |  |  | 待对照 |
| 4783 | `subscription-userinfo.test.mjs:16` | test | headers.get 分支 — 模拟 Headers.get → { upload:1, download:2, total:3, expire:null } |  |  | 待对照 |
| 4784 | `subscription-userinfo.test.mjs:17` | test | 普通对象 + 大小写键 — {'Subscription-Userinfo':'download=9'} → download 9，其余 null |  |  | 待对照 |
| 4785 | `subscription-userinfo.test.mjs:18` | test | headers.get 返回 null — userinfoFromHeaders(...) → null |  |  | 待对照 |
| 4786 | `subscription-userinfo.test.mjs:19` | test | headers 为 null — userinfoFromHeaders(null) → null |  |  | 待对照 |
| 4787 | `subscription.mjs:1` | import | decodeBase64, isProbablyBase64 — import from './codec.mjs' |  |  | 待对照 |
| 4788 | `subscription.mjs:2` | import | parseShareLinkDetailed — import { parseShareLinkDetailed } from './sharelink.mjs' |  |  | 待对照 |
| 4789 | `subscription.mjs:3` | import | parseClashProxies — import { parseClashProxies } from './clash.mjs' |  |  | 待对照 |
| 4790 | `subscription.mjs:4` | import | parseSingboxOutbounds — import { parseSingboxOutbounds } from './singbox-in.mjs' |  |  | 待对照 |
| 4791 | `subscription.mjs:6` | constant | SHARELINK_PREFIX — 正则 /^(ss\|ssr\|vmess\|vless\|trojan\|hysteria2\|hy2\|tuic\|anytls\|socks5h\|socks5\|socks4a\|socks4\|socks):\/\// 识别分享链接协议前缀 |  |  | 待对照 |
| 4792 | `subscription.mjs:8` | export | detectSubscriptionFormat — export const (text)：返回 'singbox' \| 'clash' \| 'sharelink' \| 'unknown' |  |  | 待对照 |
| 4793 | `subscription.mjs:9` | default | trimmed — String(text \|\| '') 后 trim |  |  | 待对照 |
| 4794 | `subscription.mjs:10` | branch | if (!trimmed) — 空内容 → 'unknown' |  |  | 待对照 |
| 4795 | `subscription.mjs:11` | branch | trimmed.startsWith('{') \|\| trimmed.startsWith('[') — 疑似 JSON，尝试解析判断 sing-box |  |  | 待对照 |
| 4796 | `subscription.mjs:13` | branch | JSON.parse(trimmed) — 解析 JSON 文档 |  |  | 待对照 |
| 4797 | `subscription.mjs:14` | branch | doc && Array.isArray(doc.outbounds) — 含 outbounds 数组 → 'singbox' |  |  | 待对照 |
| 4798 | `subscription.mjs:15` | branch | catch { /* not json */ } — 非 JSON 时忽略，继续后续判断 |  |  | 待对照 |
| 4799 | `subscription.mjs:17` | branch | proxies 正则 — 行首/换行后出现 proxies: → 'clash' |  |  | 待对照 |
| 4800 | `subscription.mjs:19` | branch | firstLine — 取第一条非空且非 # 或 // 注释的行（与 parseSharelinkLines 的跳过规则一致），无则 '' |  |  | 待对照 |
| 4801 | `subscription.mjs:22` | branch | SHARELINK_PREFIX.test(firstLine) — 命中分享链接前缀 → 'sharelink' |  |  | 待对照 |
| 4802 | `subscription.mjs:23` | default | detectSubscriptionFormat 兜底 — 返回 'unknown' |  |  | 待对照 |
| 4803 | `subscription.mjs:27` | function | shareLinkName — const (line)：跳过链接在提示里的名字，优先 #节点名，否则链接开头 |  |  | 待对照 |
| 4804 | `subscription.mjs:28` | constant | hash — line.lastIndexOf('#') |  |  | 待对照 |
| 4805 | `subscription.mjs:29` | branch | hash > 0 && hash < line.length - 1 — 有非空锚点名称时尝试解码 |  |  | 待对照 |
| 4806 | `subscription.mjs:31` | branch | decodeURIComponent(line.slice(hash + 1)).trim() — 解码并 trim 名称 |  |  | 待对照 |
| 4807 | `subscription.mjs:32` | branch | if (name) — 非空名称截断到 80 字符返回 |  |  | 待对照 |
| 4808 | `subscription.mjs:33` | branch | catch { /* 转义写坏了 */ } — 解码失败回退链接开头 |  |  | 待对照 |
| 4809 | `subscription.mjs:35` | default | shareLinkName 兜底 — line.slice(0, 40) |  |  | 待对照 |
| 4810 | `subscription.mjs:38` | function | parseSharelinkLines — const (text)：逐行解析分享链接，返回 { nodes, skipped } |  |  | 待对照 |
| 4811 | `subscription.mjs:39` | constant | nodes — 解析成功的节点数组 |  |  | 待对照 |
| 4812 | `subscription.mjs:40` | constant | skipped — 跳过记录数组 |  |  | 待对照 |
| 4813 | `subscription.mjs:41` | branch | for (const rawLine of text.split(/\r?\n/)) — 按行遍历 |  |  | 待对照 |
| 4814 | `subscription.mjs:43` | branch | if (!line \|\| line.startsWith('#') \|\| line.startsWith('//')) continue — 空行与注释行跳过 |  |  | 待对照 |
| 4815 | `subscription.mjs:45` | branch | parseShareLinkDetailed(line) — 逐条详细解析 |  |  | 待对照 |
| 4816 | `subscription.mjs:46` | branch | if (result.node) — 成功则 push 节点 |  |  | 待对照 |
| 4817 | `subscription.mjs:47` | branch | else skipped.push — 失败则记 { name: shareLinkName(line), ...result.skip }（协议 + 原因） |  |  | 待对照 |
| 4818 | `subscription.mjs:49` | default | parseSharelinkLines 返回 — { nodes, skipped } |  |  | 待对照 |
| 4819 | `subscription.mjs:52` | export | parseSubscription — export const (text)：统一解析入口，返回 { nodes, skipped, format } |  |  | 待对照 |
| 4820 | `subscription.mjs:53` | constant | content — String(text \|\| '') |  |  | 待对照 |
| 4821 | `subscription.mjs:56` | branch | isProbablyBase64(trimmed) && !SHARELINK_PREFIX.test(trimmed) && !trimmed.startsWith('{') — 疑似 base64 信封：先解包一层 |  |  | 待对照 |
| 4822 | `subscription.mjs:58` | branch | decodeBase64(trimmed) — base64 解码 |  |  | 待对照 |
| 4823 | `subscription.mjs:59` | branch | decoded && detectSubscriptionFormat(decoded) !== 'unknown' — 解码结果格式可识别才替换 content |  |  | 待对照 |
| 4824 | `subscription.mjs:60` | branch | catch { /* keep original */ } — 解码失败保留原文 |  |  | 待对照 |
| 4825 | `subscription.mjs:62` | branch | detectSubscriptionFormat(content) — 按内容识别格式 |  |  | 待对照 |
| 4826 | `subscription.mjs:63` | branch | format === 'clash' — 返回 {...parseClashProxies(content), format} |  |  | 待对照 |
| 4827 | `subscription.mjs:64` | branch | format === 'singbox' — 返回 {...parseSingboxOutbounds(content), format} |  |  | 待对照 |
| 4828 | `subscription.mjs:65` | branch | format === 'sharelink' — 返回 {...parseSharelinkLines(content), format} |  |  | 待对照 |
| 4829 | `subscription.mjs:66` | default | parseSubscription 兜底 — { nodes: [], skipped: [], format: 'unknown' } |  |  | 待对照 |
| 4830 | `subscription.test.mjs:1` | import | assert — import assert from 'node:assert/strict' |  |  | 待对照 |
| 4831 | `subscription.test.mjs:2` | import | test — import test from 'node:test' |  |  | 待对照 |
| 4832 | `subscription.test.mjs:3` | import | detectSubscriptionFormat, parseSubscription — import from './subscription.mjs' |  |  | 待对照 |
| 4833 | `subscription.test.mjs:4` | import | describeEmptyResult — import { describeEmptyResult } from './subscription-fetch.mjs' |  |  | 待对照 |
| 4834 | `subscription.test.mjs:6` | test | detectSubscriptionFormat — test 用例：clash / singbox / sharelink 三种识别 |  |  | 待对照 |
| 4835 | `subscription.test.mjs:7` | test | clash 识别 — 'proxies:\n  - name: a...' → 'clash' |  |  | 待对照 |
| 4836 | `subscription.test.mjs:8` | test | singbox 识别 — '{"outbounds":[]}' → 'singbox' |  |  | 待对照 |
| 4837 | `subscription.test.mjs:9` | test | sharelink 识别 — 'ss://abc#x\nvmess://def' → 'sharelink' |  |  | 待对照 |
| 4838 | `subscription.test.mjs:12` | test | parseSubscription base64 信封解包 + sharelink 按行 — test 用例：整体 base64 信封解包后按行解析 |  |  | 待对照 |
| 4839 | `subscription.test.mjs:13` | constant | raw — ss:// 明文链接 + vmess:// base64(JSON) 两行 |  |  | 待对照 |
| 4840 | `subscription.test.mjs:15` | constant | envelope — raw 再整体 base64 编码 |  |  | 待对照 |
| 4841 | `subscription.test.mjs:16` | test | parseSubscription(envelope) — 解析信封 |  |  | 待对照 |
| 4842 | `subscription.test.mjs:17` | test | assert format — 断言 'sharelink' |  |  | 待对照 |
| 4843 | `subscription.test.mjs:18` | test | assert nodes — 断言 originalTag 排序为 ['HK','US'] |  |  | 待对照 |
| 4844 | `subscription.test.mjs:21` | test | parseSubscription 直接 Clash 文本 — test 用例：直接 Clash YAML |  |  | 待对照 |
| 4845 | `subscription.test.mjs:22` | test | parseSubscription(...) — 单条 ss proxy 的 Clash 文本 |  |  | 待对照 |
| 4846 | `subscription.test.mjs:23` | test | assert format — 断言 'clash' |  |  | 待对照 |
| 4847 | `subscription.test.mjs:24` | test | assert originalTag — 断言 nodes[0].originalTag === 'A' |  |  | 待对照 |
| 4848 | `subscription.test.mjs:27` | test | parseSubscription 无法识别的 sharelink 行计入 skipped — test 用例：坏行计入 skipped |  |  | 待对照 |
| 4849 | `subscription.test.mjs:28` | test | parseSubscription(...) — 一条 ss 链接 + 'garbage-line' |  |  | 待对照 |
| 4850 | `subscription.test.mjs:29` | test | assert format — 断言 'sharelink' |  |  | 待对照 |
| 4851 | `subscription.test.mjs:30` | test | assert nodes.length — 断言 1 |  |  | 待对照 |
| 4852 | `subscription.test.mjs:31` | test | assert skipped.length — 断言 1 |  |  | 待对照 |
| 4853 | `subscription.test.mjs:34` | test | 首行为注释时仍识别 sharelink（修复8） — test 用例：首行 # remark 时格式识别与解析 |  |  | 待对照 |
| 4854 | `subscription.test.mjs:35` | constant | text — '# remark\nss://...#HK' |  |  | 待对照 |
| 4855 | `subscription.test.mjs:36` | test | assert detectSubscriptionFormat — 断言 'sharelink' |  |  | 待对照 |
| 4856 | `subscription.test.mjs:37` | test | parseSubscription(text) — 解析注释开头的文本 |  |  | 待对照 |
| 4857 | `subscription.test.mjs:38` | test | assert format — 断言 'sharelink' |  |  | 待对照 |
| 4858 | `subscription.test.mjs:39` | test | assert nodes.length — 断言 1 |  |  | 待对照 |
| 4859 | `subscription.test.mjs:44` | test | 分享链接解析不了的记下协议和原因,提示里写明 — test 用例：xhttp/kcp 传输、ssr、shadow-tls 插件、trojan 空链接 |  |  | 待对照 |
| 4860 | `subscription.test.mjs:45` | constant | vmessKcp — vmess:// base64(JSON net:'kcp') |  |  | 待对照 |
| 4861 | `subscription.test.mjs:46` | constant | text — 6 行：2 条 vless xhttp、vmess kcp、ssr、ss+shadow-tls 插件、trojan://（空） |  |  | 待对照 |
| 4862 | `subscription.test.mjs:54` | test | parsed — parseSubscription(text) |  |  | 待对照 |
| 4863 | `subscription.test.mjs:55` | test | assert format — 断言 'sharelink' |  |  | 待对照 |
| 4864 | `subscription.test.mjs:56` | test | assert nodes.length — 断言 0 |  |  | 待对照 |
| 4865 | `subscription.test.mjs:57` | test | assert skipped 明细 — [type,reason,detail] 六条：vless xhttp×2、vmess kcp、ssr unsupported-type、ss unsupported-plugin shadow-tls、trojan invalid |  |  | 待对照 |
| 4866 | `subscription.test.mjs:65` | test | assert describeEmptyResult(parsed) — 断言按「协议 + 原因」分组的文案：2 个 vless（XHTTP 传输…）、1 个 vmess（KCP…）、1 个 ssr（不支持这种协议）、1 个 ss（shadow-tls 插件不支持）、1 个 trojan（链接或字段写法不对） |  |  | 待对照 |
| 4867 | `subscription.test.mjs:72` | test | Clash 订阅里 XHTTP 传输的 vless 全被跳过时... — test 用例：Clash 中 3 条 vless network:xhttp |  |  | 待对照 |
| 4868 | `subscription.test.mjs:73` | constant | yaml — proxies 3 条 vless（V1/V2/V3，network: xhttp） |  |  | 待对照 |
| 4869 | `subscription.test.mjs:74` | test | parsed — parseSubscription(yaml) |  |  | 待对照 |
| 4870 | `subscription.test.mjs:75` | test | assert nodes.length — 断言 0 |  |  | 待对照 |
| 4871 | `subscription.test.mjs:76` | test | assert describeEmptyResult — 断言 '订阅解析成功（clash 格式）,但节点都用不了:3 个 vless（XHTTP 传输,内核没有这种传输）。' |  |  | 待对照 |
| 4872 | `subscription.test.mjs:79` | test | REALITY 公钥写坏的节点... — test 用例：三种订阅格式都记 invalid 跳过，好节点照收 |  |  | 待对照 |
| 4873 | `subscription.test.mjs:80` | constant | yaml — Clash：good（合法 43 字符公钥）+ bad（dfsdfI） |  |  | 待对照 |
| 4874 | `subscription.test.mjs:84` | test | clash — parseSubscription(yaml) |  |  | 待对照 |
| 4875 | `subscription.test.mjs:85` | test | assert clash.nodes — 断言只保留 ['good'] |  |  | 待对照 |
| 4876 | `subscription.test.mjs:86` | test | assert clash.skipped — 断言 [{name:'bad',type:'vless',reason:'invalid',detail:'invalid reality public_key'}] |  |  | 待对照 |
| 4877 | `subscription.test.mjs:88` | constant | links — 两条 vless 分享链接：pbk 合法(good) / pbk=111(bad) |  |  | 待对照 |
| 4878 | `subscription.test.mjs:92` | test | share — parseSubscription(links) |  |  | 待对照 |
| 4879 | `subscription.test.mjs:93` | test | assert share.nodes — 断言 ['good'] |  |  | 待对照 |
| 4880 | `subscription.test.mjs:94` | test | assert share.skipped — 断言同 invalid reality public_key，且跳过链接用 # 后名称 'bad' |  |  | 待对照 |
| 4881 | `subscription.test.mjs:96` | constant | json — sing-box：good 带 reality.public_key，bad 缺 public_key |  |  | 待对照 |
| 4882 | `subscription.test.mjs:100` | test | sb — parseSubscription(json) |  |  | 待对照 |
| 4883 | `subscription.test.mjs:101` | test | assert sb.nodes — 断言 ['good'] |  |  | 待对照 |
| 4884 | `subscription.test.mjs:102` | test | assert sb.skipped — 断言 invalid + detail 'missing reality public_key' |  |  | 待对照 |
| 4885 | `test-url.mjs:2` | export | DEFAULT_TEST_URL — export const 默认测速地址 'http://www.gstatic.com/generate_204'（HTTP） |  |  | 待对照 |
| 4886 | `test-url.mjs:3` | export | DEFAULT_DIRECT_TEST_URL — export const 直连默认测速地址 'http://connectivitycheck.platform.hicloud.com/generate_204' |  |  | 待对照 |
| 4887 | `test-url.mjs:6` | export | kernelTestUrl — export const (raw)：字符串则 trim，否则 ''；不替换用户指定的地址或协议 |  |  | 待对照 |
| 4888 | `test-url.mjs:9` | export | ensureTestUrlDefaults — export const (store)：只迁移旧版内置默认值，自定义地址保持不变；返回是否改动 |  |  | 待对照 |
| 4889 | `test-url.mjs:10` | default | profile — store.getProfile() 缺省回退 {} |  |  | 待对照 |
| 4890 | `test-url.mjs:11` | constant | patch — 待写入的 profile 补丁对象 |  |  | 待对照 |
| 4891 | `test-url.mjs:12` | branch | profile.testUrl === 'https://www.gstatic.com/generate_204' — 旧内置 HTTPS 默认值 → patch.testUrl = DEFAULT_TEST_URL |  |  | 待对照 |
| 4892 | `test-url.mjs:13` | branch | directTestUrl 属于旧内置值列表 — 命中 'https://connectivitycheck.platform.hicloud.com/generate_204' 或 'http://www.msftconnecttest.com/connecttest.txt' → patch.directTestUrl = DEFAULT_DIRECT_TEST_URL |  |  | 待对照 |
| 4893 | `test-url.mjs:16` | branch | if (!Object.keys(patch).length) — 无需迁移 → 返回 false |  |  | 待对照 |
| 4894 | `test-url.mjs:17` | file-write | store.setProfile(patch) — 通过 store.setProfile 持久化 profile 补丁（间接写入存储） |  |  | 待对照 |
| 4895 | `test-url.mjs:18` | default | ensureTestUrlDefaults 返回 — 迁移后返回 true |  |  | 待对照 |
| 4896 | `test-url.mjs:25` | export | normalizeExpectedStatus — export const (raw)：把「可接受状态码」归一化成 '200/204' 形式，不限返回 ''，写法不对返回 null |  |  | 待对照 |
| 4897 | `test-url.mjs:26` | default | raw 未给 — undefined / null → ''（不限） |  |  | 待对照 |
| 4898 | `test-url.mjs:27` | branch | typeof raw !== 'string' — 非字符串 → null |  |  | 待对照 |
| 4899 | `test-url.mjs:28` | constant | text — raw.trim() |  |  | 待对照 |
| 4900 | `test-url.mjs:29` | branch | !text \|\| text === '*' — 空或 '*' → ''（什么应答都算通） |  |  | 待对照 |
| 4901 | `test-url.mjs:30` | branch | parts — 按 / 或 , 拆分、trim、去空 |  |  | 待对照 |
| 4902 | `test-url.mjs:31` | branch | if (!parts.length) — 拆不出有效段 → null |  |  | 待对照 |
| 4903 | `test-url.mjs:33` | branch | for (const part of parts) — 逐段解析状态码或范围 |  |  | 待对照 |
| 4904 | `test-url.mjs:34` | branch | /^(\d{3})(?:\s*-\s*(\d{3}))?$/ — 匹配 3 位码或 from-to 范围 |  |  | 待对照 |
| 4905 | `test-url.mjs:35` | branch | if (!m) — 格式不符 → null |  |  | 待对照 |
| 4906 | `test-url.mjs:36` | constant | from — Number(m[1]) |  |  | 待对照 |
| 4907 | `test-url.mjs:37` | default | to — 无结束码时等于 from |  |  | 待对照 |
| 4908 | `test-url.mjs:38` | branch | from < 100 \|\| to > 599 \|\| to < from — 越界/倒置 → null |  |  | 待对照 |
| 4909 | `test-url.mjs:39` | branch | out.push — 单码写 String(from)，范围写 `${from}-${to}` |  |  | 待对照 |
| 4910 | `test-url.mjs:41` | default | normalizeExpectedStatus 返回 — out.join('/') |  |  | 待对照 |
| 4911 | `test-url.mjs:45` | export | probeKeyUrl — export const (url, expected)：有 expected 时拼 '${url} expected=${expected}'，否则 url（去重键，同内核 urltest.ProbeLink） |  |  | 待对照 |
| 4912 | `test-url.mjs:47` | export | expectedQuery — export const (expected)：不限期不带；否则 '&expected=' + encodeURIComponent(expected)（Clash API 测速参数） |  |  | 待对照 |
| 4913 | `test-url.test.mjs:1` | import | assert — import assert from 'node:assert/strict' |  |  | 待对照 |
| 4914 | `test-url.test.mjs:2` | import | test — import test from 'node:test' |  |  | 待对照 |
| 4915 | `test-url.test.mjs:3` | import | DEFAULT_DIRECT_TEST_URL, DEFAULT_TEST_URL, ensureTestUrlDefaults, expectedQuery, kernelTestUrl, normalizeExpectedStatus, probeKeyUrl — import from './test-url.mjs' |  |  | 待对照 |
| 4916 | `test-url.test.mjs:4` | import | createStore — import { createStore } from '../store/openbox-store.mjs' |  |  | 待对照 |
| 4917 | `test-url.test.mjs:6` | function | memStore — const 内存 store 工厂：Map 模拟 get/set/del |  |  | 待对照 |
| 4918 | `test-url.test.mjs:8` | test | createStore 适配器 — get 不存在返回 null；set 写 Map；del 删除 |  |  | 待对照 |
| 4919 | `test-url.test.mjs:11` | test | kernelTestUrl 保留用户指定的协议、主机、端口、路径和参数 — test 用例：只 trim，不替换检测地址 |  |  | 待对照 |
| 4920 | `test-url.test.mjs:12` | branch | for (const url of [...]) — 4 个不同协议/主机/端口的地址逐一验证前后空白被裁掉 |  |  | 待对照 |
| 4921 | `test-url.test.mjs:15` | test | assert kernelTestUrl(` ${url} `) — 断言 trim 后与原文一致 |  |  | 待对照 |
| 4922 | `test-url.test.mjs:16` | test | 空字符串 — kernelTestUrl('') === '' |  |  | 待对照 |
| 4923 | `test-url.test.mjs:17` | test | undefined — kernelTestUrl(undefined) === '' |  |  | 待对照 |
| 4924 | `test-url.test.mjs:18` | test | 非 URL 文本 — 'not a url' 原样保留 |  |  | 待对照 |
| 4925 | `test-url.test.mjs:19` | test | 默认地址前缀 — 断言 DEFAULT_TEST_URL 与 DEFAULT_DIRECT_TEST_URL 均为 http:// |  |  | 待对照 |
| 4926 | `test-url.test.mjs:22` | test | 新档案默认 HTTP；旧版内置 HTTPS 默认迁移为 HTTP，重复启动不再写入 — test 用例：ensureTestUrlDefaults 首次 false、旧值迁移 true、再跑 false |  |  | 待对照 |
| 4927 | `test-url.test.mjs:23` | test | fresh — 全新 memStore |  |  | 待对照 |
| 4928 | `test-url.test.mjs:24` | test | assert ensureTestUrlDefaults(fresh) === false — 新档案无需迁移 |  |  | 待对照 |
| 4929 | `test-url.test.mjs:25` | test | fresh testUrl — 断言等于 DEFAULT_TEST_URL |  |  | 待对照 |
| 4930 | `test-url.test.mjs:26` | test | fresh directTestUrl — 断言等于 DEFAULT_DIRECT_TEST_URL |  |  | 待对照 |
| 4931 | `test-url.test.mjs:27` | test | old — 另一个 memStore |  |  | 待对照 |
| 4932 | `test-url.test.mjs:28` | test | old.setProfile(旧默认值) — 写入 https://www.gstatic.com/generate_204 与 hicloud https 旧值 |  |  | 待对照 |
| 4933 | `test-url.test.mjs:29` | test | assert ensureTestUrlDefaults(old) === true — 旧值被迁移，返回 true |  |  | 待对照 |
| 4934 | `test-url.test.mjs:30` | test | old testUrl — 断言迁移为 DEFAULT_TEST_URL |  |  | 待对照 |
| 4935 | `test-url.test.mjs:31` | test | old directTestUrl — 断言迁移为 DEFAULT_DIRECT_TEST_URL |  |  | 待对照 |
| 4936 | `test-url.test.mjs:32` | test | 重复调用 — 再次 ensureTestUrlDefaults(old) 返回 false（不再写入） |  |  | 待对照 |
| 4937 | `test-url.test.mjs:35` | test | 保留自定义 HTTP 和 HTTPS 地址；兼容早期直连默认值 — test 用例：自定义地址不动，msftconnecttest 旧默认迁移 |  |  | 待对照 |
| 4938 | `test-url.test.mjs:36` | test | custom — memStore |  |  | 待对照 |
| 4939 | `test-url.test.mjs:37` | test | custom.setProfile — 自定义 testUrl=http://cp.cloudflare.com/generate_204、directTestUrl=https://example.com/204 |  |  | 待对照 |
| 4940 | `test-url.test.mjs:38` | test | assert false — 自定义地址不触发迁移 |  |  | 待对照 |
| 4941 | `test-url.test.mjs:39` | test | assert custom testUrl — 保持自定义值 |  |  | 待对照 |
| 4942 | `test-url.test.mjs:40` | test | assert custom directTestUrl — 保持自定义值 |  |  | 待对照 |
| 4943 | `test-url.test.mjs:41` | test | custom.setProfile(早期直连默认值) — 写入 http://www.msftconnecttest.com/connecttest.txt |  |  | 待对照 |
| 4944 | `test-url.test.mjs:42` | test | assert true — 早期默认值被识别并迁移 |  |  | 待对照 |
| 4945 | `test-url.test.mjs:43` | test | assert directTestUrl — 迁移为 DEFAULT_DIRECT_TEST_URL |  |  | 待对照 |
| 4946 | `test-url.test.mjs:47` | test | 可接受状态码:规范写法和内核一致,写法不对回 null — test 用例：normalizeExpectedStatus、probeKeyUrl、expectedQuery |  |  | 待对照 |
| 4947 | `test-url.test.mjs:48` | branch | for (const [raw, want] of [...]) — 合法写法表：undefined/null/''/'*' → ''；'204'、'200/204'、'200-299/302'、' 200 - 399 , 418 ' → '200-399/418'；'200-200' → '200'；'100-599'；'200-299,,302' → '200-299/302' |  |  | 待对照 |
| 4948 | `test-url.test.mjs:52` | test | assert normalizeExpectedStatus(raw) — 逐项断言归一化结果 |  |  | 待对照 |
| 4949 | `test-url.test.mjs:53` | branch | for (const raw of ['abc','99','600','300-200','/',',','200-','-200','!200','0200','2OO',204,{}]) — 非法写法表（含非字符串 204/{}） |  |  | 待对照 |
| 4950 | `test-url.test.mjs:54` | test | assert null — 断言全部返回 null |  |  | 待对照 |
| 4951 | `test-url.test.mjs:57` | test | probeKeyUrl 不限 — probeKeyUrl('http://a.test/','') === 'http://a.test/' |  |  | 待对照 |
| 4952 | `test-url.test.mjs:58` | test | probeKeyUrl 限定 — → 'http://a.test/ expected=200-399' |  |  | 待对照 |
| 4953 | `test-url.test.mjs:59` | test | expectedQuery 空 — expectedQuery('') === '' |  |  | 待对照 |
| 4954 | `test-url.test.mjs:60` | test | expectedQuery 编码 — → '&expected=200-399%2F204' |  |  | 待对照 |
| 4955 | `user-groups.mjs:19` | import | keywordMatches, normalizeForMatch — import from './rename.mjs' |  |  | 待对照 |
| 4956 | `user-groups.mjs:20` | import | parseDuration — import { parseDuration } from './duration.mjs' |  |  | 待对照 |
| 4957 | `user-groups.mjs:24` | export | GROUP_TYPES — export const Object.freeze(['urltest','selector','failover']) |  |  | 待对照 |
| 4958 | `user-groups.mjs:28` | export | FAILOVER_INTERNAL_PREFIX — 内部出站 tag 前缀 '__fo:' |  |  | 待对照 |
| 4959 | `user-groups.mjs:29` | export | FAILOVER_REJECT_TAG — '__fo:reject'（内置拒绝停用时的兜底出站 tag） |  |  | 待对照 |
| 4960 | `user-groups.mjs:30` | function | isInternalTag — export const (tag)：字符串且以 FAILOVER_INTERNAL_PREFIX 开头 |  |  | 待对照 |
| 4961 | `user-groups.mjs:32` | export | laneSubTag — export const (groupId, laneId)：'__fo:' + groupId + ':' + laneId，页签子组 tag 由稳定 id 派生 |  |  | 待对照 |
| 4962 | `user-groups.mjs:34` | constant | FAILOVER_MAX_LANES — 主备页签上限 3（主用 + 备用 1 + 备用 2） |  |  | 待对照 |
| 4963 | `user-groups.mjs:35` | export | FAILOVER_DEFAULTS — export const Object.freeze 的故障转移默认参数 |  |  | 待对照 |
| 4964 | `user-groups.mjs:36` | default | FAILOVER_DEFAULTS.interval — '300s' |  |  | 待对照 |
| 4965 | `user-groups.mjs:37` | default | FAILOVER_DEFAULTS.tolerance — 100（毫秒） |  |  | 待对照 |
| 4966 | `user-groups.mjs:38` | default | FAILOVER_DEFAULTS.timeoutMs — 5000 |  |  | 待对照 |
| 4967 | `user-groups.mjs:39` | default | FAILOVER_DEFAULTS.failureThreshold — 2 |  |  | 待对照 |
| 4968 | `user-groups.mjs:40` | default | FAILOVER_DEFAULTS.restorePrimary — true（主用恢复后切回） |  |  | 待对照 |
| 4969 | `user-groups.mjs:41` | default | FAILOVER_DEFAULTS.recoveryHoldMs — 60_000 |  |  | 待对照 |
| 4970 | `user-groups.mjs:44` | export | FAILOVER_LIMITS — export const Object.freeze 的检测参数合法范围（API 写入校验 + 归一化回落） |  |  | 待对照 |
| 4971 | `user-groups.mjs:45` | constant | FAILOVER_LIMITS.intervalMs — [5_000, 24 * 3600_000] |  |  | 待对照 |
| 4972 | `user-groups.mjs:46` | constant | FAILOVER_LIMITS.tolerance — [0, 60_000] |  |  | 待对照 |
| 4973 | `user-groups.mjs:47` | constant | FAILOVER_LIMITS.timeoutMs — [1_000, 60_000] |  |  | 待对照 |
| 4974 | `user-groups.mjs:48` | constant | FAILOVER_LIMITS.failureThreshold — [1, 20] |  |  | 待对照 |
| 4975 | `user-groups.mjs:49` | constant | FAILOVER_LIMITS.recoveryHoldMs — [0, 24 * 3600_000] |  |  | 待对照 |
| 4976 | `user-groups.mjs:57` | export | GROUP_MODES — export const Object.freeze(['static','dynamic']) |  |  | 待对照 |
| 4977 | `user-groups.mjs:64` | export | BUILTIN_IDS — Object.freeze({ direct: 'builtin-direct', block: 'builtin-block' }) |  |  | 待对照 |
| 4978 | `user-groups.mjs:65` | export | BUILTIN_KINDS — Object.freeze(['direct', 'block']) |  |  | 待对照 |
| 4979 | `user-groups.mjs:67` | export | builtinDefaults — export const ()=> 两个内置出站默认定义（直连 / 拒绝） |  |  | 待对照 |
| 4980 | `user-groups.mjs:68` | default | builtin direct — { id:'builtin-direct', kind:'direct', name:'直连', type:'selector', mode:'static', icon:'misc:dart', keywords:[], members:[], enabled:true } |  |  | 待对照 |
| 4981 | `user-groups.mjs:69` | default | builtin block — { id:'builtin-block', kind:'block', name:'拒绝', type:'selector', mode:'static', icon:'misc:cross', keywords:[], members:[], enabled:true } |  |  | 待对照 |
| 4982 | `user-groups.mjs:73` | export | DEFAULT_TEST_URL — 再导出 './test-url.mjs' 的 DEFAULT_TEST_URL（给老引用方） |  |  | 待对照 |
| 4983 | `user-groups.mjs:74` | import | DEFAULT_TEST_URL, normalizeExpectedStatus — import from './test-url.mjs'（模块内使用） |  |  | 待对照 |
| 4984 | `user-groups.mjs:77` | constant | DEFAULT_INTERVAL — '300s'（自动择优组默认 300 秒测一次） |  |  | 待对照 |
| 4985 | `user-groups.mjs:78` | constant | DEFAULT_TOLERANCE — 100（默认容差 ms） |  |  | 待对照 |
| 4986 | `user-groups.mjs:86` | constant | DEFAULT_IDLE_TIMEOUT — '12h'（组空闲多久停止健康检查） |  |  | 待对照 |
| 4987 | `user-groups.mjs:90` | export | idleTimeoutFor — export const (idleTimeout, interval)：保证 interval ≤ idle_timeout，否则用 interval |  |  | 待对照 |
| 4988 | `user-groups.mjs:91` | default | idle — idleTimeout 缺省回退 DEFAULT_IDLE_TIMEOUT |  |  | 待对照 |
| 4989 | `user-groups.mjs:92` | constant | idleMs — parseDuration(idle) |  |  | 待对照 |
| 4990 | `user-groups.mjs:93` | constant | intervalMs — parseDuration(interval) |  |  | 待对照 |
| 4991 | `user-groups.mjs:94` | branch | intervalMs > 0 && idleMs > 0 && intervalMs > idleMs — 间隔大于空闲超时时返回 interval，否则 idle |  |  | 待对照 |
| 4992 | `user-groups.mjs:99` | export | defaultGroups — export const ()=> 开箱即用的组：直连 + 所有-自动 + 所有-手动 + 拒绝 |  |  | 待对照 |
| 4993 | `user-groups.mjs:100` | default | builtinDefaults()[0] — 内置直连放最前 |  |  | 待对照 |
| 4994 | `user-groups.mjs:102` | default | all-auto — id 'all-auto'、name '所有-自动'、type 'urltest' |  |  | 待对照 |
| 4995 | `user-groups.mjs:104` | field | all-auto.type — 'urltest' |  |  | 待对照 |
| 4996 | `user-groups.mjs:107` | field | all-auto.icon — 'globe:earth-asia'（跨地区组默认地球图标） |  |  | 待对照 |
| 4997 | `user-groups.mjs:108` | field | all-auto.mode — 'dynamic' |  |  | 待对照 |
| 4998 | `user-groups.mjs:111` | field | all-auto.interval — DEFAULT_INTERVAL（'300s'） |  |  | 待对照 |
| 4999 | `user-groups.mjs:112` | field | all-auto.tolerance — DEFAULT_TOLERANCE（100） |  |  | 待对照 |
| 5000 | `user-groups.mjs:113` | field | all-auto.idleTimeout — DEFAULT_IDLE_TIMEOUT（'12h'） |  |  | 待对照 |
| 5001 | `user-groups.mjs:116` | default | all-manual — id 'all-manual'、name '所有-手动'、type 'selector'、mode 'dynamic'、icon 'globe:earth-meridians' |  |  | 待对照 |
| 5002 | `user-groups.mjs:124` | default | builtinDefaults()[1] — 内置拒绝放最后 |  |  | 待对照 |
| 5003 | `user-groups.mjs:127` | function | isNonEmptyString — const (v)：typeof string 且 trim 后非空 |  |  | 待对照 |
| 5004 | `user-groups.mjs:132` | function | normalizeIcon — const (raw)：图标值归一化（国家码大写、globe/brand/misc 小写） |  |  | 待对照 |
| 5005 | `user-groups.mjs:133` | branch | if (!isNonEmptyString(raw)) — 非法/空 → '' |  |  | 待对照 |
| 5006 | `user-groups.mjs:134` | constant | v — raw.trim() |  |  | 待对照 |
| 5007 | `user-groups.mjs:138` | branch | /^(globe\|brand\|misc):/i.test(v) — 非国家图标统一小写（GLOBE:ASIA → globe:asia） |  |  | 待对照 |
| 5008 | `user-groups.mjs:139` | default | 国家码 — 两位字母 → 大写（hk → HK），其它原样返回 |  |  | 待对照 |
| 5009 | `user-groups.mjs:145` | constant | ICON_SCALE_LIMIT — 图标缩放限幅 ±20（前端 IconScaleInput.vue 同值） |  |  | 待对照 |
| 5010 | `user-groups.mjs:146` | export | normalizeIconScale — export const (v)：Number 后取整并 clamp 到 ±ICON_SCALE_LIMIT |  |  | 待对照 |
| 5011 | `user-groups.mjs:148` | branch | if (!Number.isFinite(n)) — 非有限数 → 0 |  |  | 待对照 |
| 5012 | `user-groups.mjs:149` | default | clamp — Math.max(-20, Math.min(20, Math.round(n))) |  |  | 待对照 |
| 5013 | `user-groups.mjs:152` | function | inRange — const (v, [lo, hi], fallback)：有限且落在区间内取 Math.floor，否则 fallback |  |  | 待对照 |
| 5014 | `user-groups.mjs:154` | branch | Number.isFinite(n) && n >= lo && n <= hi — 合法 → Math.floor(n)，否则 fallback |  |  | 待对照 |
| 5015 | `user-groups.mjs:161` | export | normalizeLanes — export const (raw)：主备页签归一化（最多 3 个、id 稳定、members 去重） |  |  | 待对照 |
| 5016 | `user-groups.mjs:162` | constant | seen — 已用 lane id 集合 |  |  | 待对照 |
| 5017 | `user-groups.mjs:163` | branch | (Array.isArray(raw) ? raw : []).slice(0, FAILOVER_MAX_LANES) — 非数组按 []，只取前 3 个页签 |  |  | 待对照 |
| 5018 | `user-groups.mjs:164` | default | id — 非空字符串 id 则 trim，否则 `lane-${i + 1}` |  |  | 待对照 |
| 5019 | `user-groups.mjs:165` | branch | while (seen.has(id)) id = `${id}~` — 重复 id 追加 ~ 直到唯一 |  |  | 待对照 |
| 5020 | `user-groups.mjs:167` | constant | members — 页签成员数组（先建空数组） |  |  | 待对照 |
| 5021 | `user-groups.mjs:168` | branch | for (const m of lane.members \|\| []) — 非数组成员回退 [] |  |  | 待对照 |
| 5022 | `user-groups.mjs:169` | branch | if (isNonEmptyString(m) && !members.includes(m.trim())) — 去空、页签内去重后 push |  |  | 待对照 |
| 5023 | `user-groups.mjs:171` | default | lane 返回形状 — { id, name, icon, members, ...(manual === true ? { manual: true } : {}) }，name/icon 缺省 '' |  |  | 待对照 |
| 5024 | `user-groups.mjs:177` | export | normalizeGroup — export const (raw, index = 0)：把外部组定义收敛成内部形状，非法字段回落默认 |  |  | 待对照 |
| 5025 | `user-groups.mjs:178` | default | type — GROUP_TYPES 包含则用原值，否则 'selector' |  |  | 待对照 |
| 5026 | `user-groups.mjs:181` | default | mode — failover → 'static'；否则 GROUP_MODES 包含用原值；allNodes === true → 'dynamic'；否则 'static' |  |  | 待对照 |
| 5027 | `user-groups.mjs:183` | default | id — 非空 id trim，否则 `group-${index}` |  |  | 待对照 |
| 5028 | `user-groups.mjs:184` | default | name — 非空 name trim，否则 `分组-${index + 1}` |  |  | 待对照 |
| 5029 | `user-groups.mjs:188` | default | enabled — raw?.enabled !== false（默认启用） |  |  | 待对照 |
| 5030 | `user-groups.mjs:192` | field | icon — normalizeIcon(raw?.icon) |  |  | 待对照 |
| 5031 | `user-groups.mjs:193` | field | iconScale — normalizeIconScale(raw?.iconScale) |  |  | 待对照 |
| 5032 | `user-groups.mjs:194` | default | keywords — 数组则 filter(isNonEmptyString).map(trim)，否则 [] |  |  | 待对照 |
| 5033 | `user-groups.mjs:195` | default | members — 数组则 filter(isNonEmptyString).map(trim)，否则 [] |  |  | 待对照 |
| 5034 | `user-groups.mjs:197` | branch | type === 'urltest' — urltest 组补充测速相关字段 |  |  | 待对照 |
| 5035 | `user-groups.mjs:199` | default | group.testUrl — 非空 trim，缺省 ''（用档案全局地址） |  |  | 待对照 |
| 5036 | `user-groups.mjs:201` | default | group.expectedStatus — normalizeExpectedStatus(raw) ?? ''（写法不对当没写） |  |  | 待对照 |
| 5037 | `user-groups.mjs:202` | default | group.interval — 非空 trim，缺省 DEFAULT_INTERVAL |  |  | 待对照 |
| 5038 | `user-groups.mjs:204` | default | group.tolerance — 有限且 >= 0 取 Math.floor，否则 DEFAULT_TOLERANCE |  |  | 待对照 |
| 5039 | `user-groups.mjs:205` | default | group.idleTimeout — 非空 trim，缺省 DEFAULT_IDLE_TIMEOUT |  |  | 待对照 |
| 5040 | `user-groups.mjs:207` | branch | type === 'failover' — 故障转移组字段归一化（只用 lanes） |  |  | 待对照 |
| 5041 | `user-groups.mjs:209` | field | group.keywords — 固定清空为 [] |  |  | 待对照 |
| 5042 | `user-groups.mjs:210` | field | group.members — 固定清空为 [] |  |  | 待对照 |
| 5043 | `user-groups.mjs:211` | field | group.lanes — normalizeLanes(raw?.lanes) |  |  | 待对照 |
| 5044 | `user-groups.mjs:212` | default | group.testUrl — 非空 trim，缺省 '' |  |  | 待对照 |
| 5045 | `user-groups.mjs:213` | default | group.expectedStatus — normalizeExpectedStatus(raw) ?? '' |  |  | 待对照 |
| 5046 | `user-groups.mjs:214` | default | interval — 非空 trim，缺省 '' |  |  | 待对照 |
| 5047 | `user-groups.mjs:216` | branch | intervalMs 在 FAILOVER_LIMITS.intervalMs 内 — 合法用 interval，否则 FAILOVER_DEFAULTS.interval |  |  | 待对照 |
| 5048 | `user-groups.mjs:217` | field | group.tolerance — inRange(raw.tolerance, [0,60000], 默认 100) |  |  | 待对照 |
| 5049 | `user-groups.mjs:218` | default | fo — raw.failover 为对象则用，否则 {} |  |  | 待对照 |
| 5050 | `user-groups.mjs:219` | field | group.failover — 归一化的故障转移参数对象 |  |  | 待对照 |
| 5051 | `user-groups.mjs:220` | field | failover.timeoutMs — inRange → [1000,60000]，默认 5000 |  |  | 待对照 |
| 5052 | `user-groups.mjs:221` | field | failover.failureThreshold — inRange → [1,20]，默认 2 |  |  | 待对照 |
| 5053 | `user-groups.mjs:222` | default | failover.restorePrimary — fo.restorePrimary !== false（默认 true） |  |  | 待对照 |
| 5054 | `user-groups.mjs:223` | field | failover.recoveryHoldMs — inRange → [0,86400000]，默认 60000 |  |  | 待对照 |
| 5055 | `user-groups.mjs:226` | default | normalizeGroup 返回 — 归一化后的 group 对象 |  |  | 待对照 |
| 5056 | `user-groups.mjs:236` | function | withKind — const (g)：只按固定 id 判定内置 kind，并强制 selector/static、清空 keywords/members |  |  | 待对照 |
| 5057 | `user-groups.mjs:237` | branch | BUILTIN_IDS 中按 id 找 kind — Object.entries(BUILTIN_IDS).find(([, id]) => id === g.id)?. [0] |  |  | 待对照 |
| 5058 | `user-groups.mjs:238` | branch | if (!kind) return g — 非内置组原样返回 |  |  | 待对照 |
| 5059 | `user-groups.mjs:239` | constant | fresh — builtinDefaults().find(b => b.kind === kind) |  |  | 待对照 |
| 5060 | `user-groups.mjs:240` | default | icon — g.icon \|\| fresh.icon（空图标才补默认） |  |  | 待对照 |
| 5061 | `user-groups.mjs:241` | default | withKind 返回 — { ...g, kind, icon, type:'selector', mode:'static', keywords:[], members:[] } |  |  | 待对照 |
| 5062 | `user-groups.mjs:246` | export | normalizeGroups — export const (list)：归一化列表并补齐两个内置出站（直连最前、拒绝最后） |  |  | 待对照 |
| 5063 | `user-groups.mjs:247` | branch | (Array.isArray(list) ? list : []).map(...) — 逐项 normalizeGroup 后再 withKind |  |  | 待对照 |
| 5064 | `user-groups.mjs:248` | constant | [direct, block] — builtinDefaults() 解构 |  |  | 待对照 |
| 5065 | `user-groups.mjs:249` | function | has — const (b) => normalized.some(g => g.id === b.id) |  |  | 待对照 |
| 5066 | `user-groups.mjs:250` | branch | 返回拼接列表 — 缺直连则前置、缺拒绝则后置 |  |  | 待对照 |
| 5067 | `user-groups.mjs:254` | export | builtinTags — export const (groups)：返回内置出站当前名称与启用状态 |  |  | 待对照 |
| 5068 | `user-groups.mjs:255` | constant | normalized — normalizeGroups(groups) |  |  | 待对照 |
| 5069 | `user-groups.mjs:256` | branch | direct = normalized.find(kind==='direct') — 取内置直连 |  |  | 待对照 |
| 5070 | `user-groups.mjs:257` | branch | block = normalized.find(kind==='block') — 取内置拒绝 |  |  | 待对照 |
| 5071 | `user-groups.mjs:258` | default | builtinTags 返回 — { direct: name, block: name, directEnabled, blockEnabled } |  |  | 待对照 |
| 5072 | `user-groups.mjs:276` | function | resolveMembers — const (group, nodeTags, groupNameSet, matchText = new Map(), dynamicTags = nodeTags)：解析组成员 |  |  | 待对照 |
| 5073 | `user-groups.mjs:277` | constant | nodeTagSet — Set(nodeTags) |  |  | 待对照 |
| 5074 | `user-groups.mjs:278` | branch | group.mode === 'dynamic' — 动态组按关键词现挑节点 |  |  | 待对照 |
| 5075 | `user-groups.mjs:279` | branch | if (!group.keywords.length) — 无关键词 → 全部动态节点 [...dynamicTags] |  |  | 待对照 |
| 5076 | `user-groups.mjs:280` | branch | dynamicTags.filter(...) — 按关键词过滤：matchText 或 normalizeForMatch(tag) 后 keywordMatches |  |  | 待对照 |
| 5077 | `user-groups.mjs:285` | constant | seen — 静态成员去重 Set |  |  | 待对照 |
| 5078 | `user-groups.mjs:287` | branch | for (const m of group.members) — 遍历显式成员 |  |  | 待对照 |
| 5079 | `user-groups.mjs:288` | branch | if (seen.has(m)) continue — 重复成员跳过（sing-box 不去重） |  |  | 待对照 |
| 5080 | `user-groups.mjs:289` | branch | if (m === group.name) continue — 自引用跳过 |  |  | 待对照 |
| 5081 | `user-groups.mjs:290` | branch | if (!nodeTagSet.has(m) && !groupNameSet.has(m)) continue — 悬空引用跳过（check 不拦） |  |  | 待对照 |
| 5082 | `user-groups.mjs:294` | default | resolveMembers 返回 — 过滤后的成员名数组 out |  |  | 待对照 |
| 5083 | `user-groups.mjs:300` | function | dropCycles — const (groups)：按依赖顺序接纳组，丢弃成环的组 |  |  | 待对照 |
| 5084 | `user-groups.mjs:303` | constant | allGroupNames — Set(groups.map(g => g.name)) |  |  | 待对照 |
| 5085 | `user-groups.mjs:304` | constant | accepted — 已接纳组数组 |  |  | 待对照 |
| 5086 | `user-groups.mjs:305` | constant | acceptedNames — 已接纳组名 Set |  |  | 待对照 |
| 5087 | `user-groups.mjs:306` | constant | pending — 待接纳组副本 |  |  | 待对照 |
| 5088 | `user-groups.mjs:308` | branch | while (progressed && pending.length) — 只要本轮有进展就继续 |  |  | 待对照 |
| 5089 | `user-groups.mjs:310` | branch | for (let i = 0; i < pending.length; i++) — 逐组尝试接纳 |  |  | 待对照 |
| 5090 | `user-groups.mjs:314` | branch | g.mode === 'dynamic' \|\| g.type === 'failover' — 动态组与故障转移无组依赖（[]），否则取引用其它组的成员 |  |  | 待对照 |
| 5091 | `user-groups.mjs:317` | branch | groupDeps.some(d => !acceptedNames.has(d)) — 依赖未接纳则本轮跳过 |  |  | 待对照 |
| 5092 | `user-groups.mjs:318` | branch | accepted.push(g) — 接纳组并从 pending 删除（splice + i--），progressed = true |  |  | 待对照 |
| 5093 | `user-groups.mjs:326` | default | dropCycles 返回 — accepted；仍在 pending 的即环，整组丢弃 |  |  | 待对照 |
| 5094 | `user-groups.mjs:331` | export | emitUserGroups — export const (groups, nodes, options = {})：生成 sing-box 出站，返回 outbounds/dropped/placeholders/builtin/internalTags/publicTags/failover |  |  | 待对照 |
| 5095 | `user-groups.mjs:332` | default | testUrl — options.testUrl \|\| DEFAULT_TEST_URL |  |  | 待对照 |
| 5096 | `user-groups.mjs:335` | default | expectedDefault — normalizeExpectedStatus(options.expectedStatus) ?? '' |  |  | 待对照 |
| 5097 | `user-groups.mjs:336` | function | expectedOf — const (g) => g.expectedStatus \|\| expectedDefault |  |  | 待对照 |
| 5098 | `user-groups.mjs:337` | branch | withExpected(outbound, g) — 有期望状态码时附加 expected_status 字段，否则原样 |  |  | 待对照 |
| 5099 | `user-groups.mjs:338` | constant | normalized — normalizeGroups(groups) |  |  | 待对照 |
| 5100 | `user-groups.mjs:341` | constant | nodeTags — (nodes \|\| []).map(n => n.tag)，保持节点原顺序 |  |  | 待对照 |
| 5101 | `user-groups.mjs:342` | constant | dynamicNodeTags — 排除链式代理节点（n.chain）后的 tag 列表 |  |  | 待对照 |
| 5102 | `user-groups.mjs:343` | constant | matchText — Map: tag → normalizeForMatch(`${regionName} ${tag}`) |  |  | 待对照 |
| 5103 | `user-groups.mjs:345` | constant | builtin — builtinTags(normalized) |  |  | 待对照 |
| 5104 | `user-groups.mjs:348` | branch | active = normalized.filter(g => g.enabled \|\| g.kind === 'direct') — 停用组不进配置，直连例外 |  |  | 待对照 |
| 5105 | `user-groups.mjs:349` | branch | withoutCycles = dropCycles(active.filter(g => !g.kind)) — 只对用户组去环 |  |  | 待对照 |
| 5106 | `user-groups.mjs:350` | constant | droppedByCycle — 用户组中未通过去环的组 |  |  | 待对照 |
| 5107 | `user-groups.mjs:352` | constant | groupNameSet — Set(withoutCycles.map(g => g.name)) |  |  | 待对照 |
| 5108 | `user-groups.mjs:356` | branch | memberNameSet — groupNameSet + 启用的内置直连 / 拒绝名（停用的不认） |  |  | 待对照 |
| 5109 | `user-groups.mjs:361` | constant | outbounds — 输出出站数组 |  |  | 待对照 |
| 5110 | `user-groups.mjs:362` | constant | dropped — droppedByCycle.map(g => ({ name: g.name, reason: 'cycle' })) |  |  | 待对照 |
| 5111 | `user-groups.mjs:365` | constant | placeholderTag — builtin.direct（空组成员挂直连占位） |  |  | 待对照 |
| 5112 | `user-groups.mjs:366` | constant | placeholders — 被挂占位的组名数组 |  |  | 待对照 |
| 5113 | `user-groups.mjs:369` | constant | internal — Set：内部出站 tag（页签子组 / 兜底拒绝） |  |  | 待对照 |
| 5114 | `user-groups.mjs:370` | constant | failover — 故障转移运行映射数组 |  |  | 待对照 |
| 5115 | `user-groups.mjs:371` | constant | nodeTagSet — Set(nodeTags) |  |  | 待对照 |
| 5116 | `user-groups.mjs:372` | constant | usedTags — Set([...nodeTags, ...normalized.map(g => g.name)]) |  |  | 待对照 |
| 5117 | `user-groups.mjs:374` | branch | rejectTag — 内置拒绝启用则用其名，否则 FAILOVER_REJECT_TAG |  |  | 待对照 |
| 5118 | `user-groups.mjs:375` | function | emitFailover — const (g)：生成故障转移的内部页签子组与父 selector，并记录运行映射 |  |  | 待对照 |
| 5119 | `user-groups.mjs:376` | constant | lanes — 页签运行描述数组 |  |  | 待对照 |
| 5120 | `user-groups.mjs:377` | constant | refs — 父 selector 的成员引用数组 |  |  | 待对照 |
| 5121 | `user-groups.mjs:378` | branch | g.lanes.forEach((lane, index) => ...) — 逐个页签处理 |  |  | 待对照 |
| 5122 | `user-groups.mjs:380` | constant | valid — lane.members.filter(m => nodeTagSet.has(m))，只认真实节点 |  |  | 待对照 |
| 5123 | `user-groups.mjs:381` | branch | if (!valid.length) — mode 'empty'：不生成出站，仅记录页签（ref/subTag 为 null） |  |  | 待对照 |
| 5124 | `user-groups.mjs:385` | branch | if (valid.length === 1) — mode 'single'：ref 指向该节点，subTag 为 null |  |  | 待对照 |
| 5125 | `user-groups.mjs:390` | branch | subTag 生成 — laneSubTag(g.id, lane.id)，与已用 tag 冲突时追加 ~ |  |  | 待对照 |
| 5126 | `user-groups.mjs:393` | branch | internal.add(subTag) — 内部子组 tag 记入 internal |  |  | 待对照 |
| 5127 | `user-groups.mjs:396` | branch | if (lane.manual === true) — 手动页签：内部 selector，default 第一个节点 |  |  | 待对照 |
| 5128 | `user-groups.mjs:398` | branch | lanes.push(mode 'selector') — 记录页签 ref = subTag |  |  | 待对照 |
| 5129 | `user-groups.mjs:403` | branch | outbounds.push(withExpected(urltest ...)) — 内部 urltest 子组，共用父组检测参数 |  |  | 待对照 |
| 5130 | `user-groups.mjs:405` | default | urltest 字段 — url: g.testUrl \|\| testUrl，interval: g.interval \|\| FAILOVER_DEFAULTS.interval，tolerance: g.tolerance ?? 100 |  |  | 待对照 |
| 5131 | `user-groups.mjs:406` | default | idle_timeout — idleTimeoutFor(DEFAULT_IDLE_TIMEOUT, g.interval \|\| FAILOVER_DEFAULTS.interval) |  |  | 待对照 |
| 5132 | `user-groups.mjs:408` | branch | lanes.push(mode 'urltest') — 记录页签 ref = subTag |  |  | 待对照 |
| 5133 | `user-groups.mjs:412` | constant | memberTags — [...new Set(refs)]，父 selector 成员去重 |  |  | 待对照 |
| 5134 | `user-groups.mjs:413` | branch | rejectTag === FAILOVER_REJECT_TAG && 尚未写过 — 补一个内部 block 出站 __fo:reject |  |  | 待对照 |
| 5135 | `user-groups.mjs:415` | branch | internal.add(FAILOVER_REJECT_TAG) — 兜底拒绝记入内部 tag |  |  | 待对照 |
| 5136 | `user-groups.mjs:418` | branch | outbounds.push(父 selector) — type selector, tag = g.name |  |  | 待对照 |
| 5137 | `user-groups.mjs:420` | field | outbounds: [...memberTags, rejectTag] — 父组候选 = 页签引用 + 兜底拒绝 |  |  | 待对照 |
| 5138 | `user-groups.mjs:421` | default | default — memberTags[0] \|\| rejectTag |  |  | 待对照 |
| 5139 | `user-groups.mjs:423` | field | interrupt_exist_connections — true：主备切换时让旧连接重建 |  |  | 待对照 |
| 5140 | `user-groups.mjs:425` | constant | intervalMs — parseDuration(g.interval \|\| FAILOVER_DEFAULTS.interval) |  |  | 待对照 |
| 5141 | `user-groups.mjs:426` | branch | failover.push(...) — 运行映射：{ id, tag, lanes, rejectTag, settings } |  |  | 待对照 |
| 5142 | `user-groups.mjs:429` | field | settings.interval/intervalMs/tolerance — interval 默认 300s、intervalMs 计算值、tolerance 默认 100 |  |  | 待对照 |
| 5143 | `user-groups.mjs:430` | field | settings.testUrl/expectedStatus/failover — testUrl 默认全局；有期望状态码才带 expectedStatus；failover 参数缺省 FAILOVER_DEFAULTS |  |  | 待对照 |
| 5144 | `user-groups.mjs:436` | branch | for (const g of active) — 按列表顺序输出出站 |  |  | 待对照 |
| 5145 | `user-groups.mjs:437` | branch | if (g.kind === 'direct') — 输出 { type:'direct', tag:g.name } 后 continue |  |  | 待对照 |
| 5146 | `user-groups.mjs:438` | branch | if (g.kind === 'block') — 输出 { type:'block', tag:g.name } 后 continue |  |  | 待对照 |
| 5147 | `user-groups.mjs:439` | branch | if (!withoutCycles.includes(g)) continue — 成环组跳过 |  |  | 待对照 |
| 5148 | `user-groups.mjs:440` | branch | if (g.type === 'failover') — 走 emitFailover 后 continue |  |  | 待对照 |
| 5149 | `user-groups.mjs:441` | function | resolveMembers(...) — 静态/动态解析成员（matchText、dynamicNodeTags） |  |  | 待对照 |
| 5150 | `user-groups.mjs:442` | branch | if (!members.length) — 空组成员挂直连占位 |  |  | 待对照 |
| 5151 | `user-groups.mjs:449` | default | members = [placeholderTag] — 空组用内置直连占位，避免内核 missing tags FATAL |  |  | 待对照 |
| 5152 | `user-groups.mjs:450` | branch | placeholders.push(g.name) — 记录占位组名 |  |  | 待对照 |
| 5153 | `user-groups.mjs:452` | branch | if (g.type === 'urltest') — 输出 urltest 出站 |  |  | 待对照 |
| 5154 | `user-groups.mjs:457` | default | url — g.testUrl \|\| testUrl |  |  | 待对照 |
| 5155 | `user-groups.mjs:458` | default | interval — g.interval \|\| DEFAULT_INTERVAL |  |  | 待对照 |
| 5156 | `user-groups.mjs:459` | default | tolerance — g.tolerance ?? DEFAULT_TOLERANCE |  |  | 待对照 |
| 5157 | `user-groups.mjs:460` | default | idle_timeout — idleTimeoutFor(g.idleTimeout, g.interval \|\| DEFAULT_INTERVAL) |  |  | 待对照 |
| 5158 | `user-groups.mjs:462` | default | selector 出站 — else 输出 { type:'selector', tag:g.name, outbounds:members } |  |  | 待对照 |
| 5159 | `user-groups.mjs:469` | constant | publicTags — outbounds 中非 internal 的 tag 列表（内置 + 用户父组） |  |  | 待对照 |
| 5160 | `user-groups.mjs:470` | default | emitUserGroups 返回 — { outbounds, dropped, placeholders, builtin, internalTags, publicTags, failover } |  |  | 待对照 |
| 5161 | `user-groups.test.mjs:1` | import | assert — import assert from 'node:assert/strict' |  |  | 待对照 |
| 5162 | `user-groups.test.mjs:2` | import | test — import test from 'node:test' |  |  | 待对照 |
| 5163 | `user-groups.test.mjs:3` | import | BUILTIN_IDS, builtinTags, emitUserGroups, defaultGroups, normalizeGroup, normalizeGroups, GROUP_TYPES, FAILOVER_REJECT_TAG, isInternalTag — import from './user-groups.mjs' |  |  | 待对照 |
| 5164 | `user-groups.test.mjs:5` | constant | nodes — ['香港-01','香港-02','美国-01'] 映射成 { tag } 节点 |  |  | 待对照 |
| 5165 | `user-groups.test.mjs:8` | function | userOnly — const：过滤掉 type 为 direct / block 的内置出站 |  |  | 待对照 |
| 5166 | `user-groups.test.mjs:9` | function | emitUser — const (groups, ns)：调用 emitUserGroups 并只保留用户组出站 |  |  | 待对照 |
| 5167 | `user-groups.test.mjs:10` | test | emitUserGroups(groups, ns) — 实际生成配置后再过滤 |  |  | 待对照 |
| 5168 | `user-groups.test.mjs:14` | test | 组类型:内核只有 urltest / selector,failover 是应用层类型 — test 用例：GROUP_TYPES |  |  | 待对照 |
| 5169 | `user-groups.test.mjs:15` | test | assert GROUP_TYPES — 断言 ['urltest','selector','failover'] |  |  | 待对照 |
| 5170 | `user-groups.test.mjs:18` | function | failoverGroup — const (over = {})：故障转移组 fixture 工厂 |  |  | 待对照 |
| 5171 | `user-groups.test.mjs:19` | constant | fixture.id/name/type — id 'fo1'、name '主备'、type 'failover' |  |  | 待对照 |
| 5172 | `user-groups.test.mjs:20` | constant | fixture.lanes — A（主用，1 个节点）、B（2 个节点）两个页签 |  |  | 待对照 |
| 5173 | `user-groups.test.mjs:24` | default | ...over — 允许用例覆盖任意字段 |  |  | 待对照 |
| 5174 | `user-groups.test.mjs:27` | test | 故障转移:归一化后固定静态、members/keywords 清空、lanes 去重补 id、参数越界回默认 — test 用例：normalizeGroup 对 failover 的归一化 |  |  | 待对照 |
| 5175 | `user-groups.test.mjs:28` | test | normalizeGroup({...}) — 输入 mode dynamic、members/keywords、interval '1s'、tolerance -5 |  |  | 待对照 |
| 5176 | `user-groups.test.mjs:29` | test | over 参数 — mode:'dynamic'、members:['x']、keywords:['y']、interval:'1s'、tolerance:-5 |  |  | 待对照 |
| 5177 | `user-groups.test.mjs:30` | test | failover 参数 — timeoutMs 999999、failureThreshold 0、restorePrimary false、recoveryHoldMs 'abc' |  |  | 待对照 |
| 5178 | `user-groups.test.mjs:31` | test | lanes 输入 — A 含重复/空串/数字 3；第 2 个页签无 id；第 3 个 id 重复 'A'、name 带空格 |  |  | 待对照 |
| 5179 | `user-groups.test.mjs:37` | test | assert type/mode — type 'failover'、mode 'static' |  |  | 待对照 |
| 5180 | `user-groups.test.mjs:39` | test | assert members/keywords 清空 — 均为 [] |  |  | 待对照 |
| 5181 | `user-groups.test.mjs:41` | test | assert lanes — ['香港-01'] / id 补 lane-2 / 重复 id 'A' → 'A~'、name trim 为 '备' |  |  | 待对照 |
| 5182 | `user-groups.test.mjs:46` | test | assert interval/tolerance — 越界 interval '1s' → '300s'；tolerance -5 → 100 |  |  | 待对照 |
| 5183 | `user-groups.test.mjs:48` | test | assert failover — { timeoutMs:5000, failureThreshold:2, restorePrimary:false, recoveryHoldMs:60000 } |  |  | 待对照 |
| 5184 | `user-groups.test.mjs:50` | test | many — 5 个页签的组 → 只保留前 3 个 |  |  | 待对照 |
| 5185 | `user-groups.test.mjs:51` | test | assert lanes ids — 断言 ['L1','L2','L3'] |  |  | 待对照 |
| 5186 | `user-groups.test.mjs:54` | test | 故障转移:单节点页签直接引用节点,多节点页签生成内部 urltest 子组... — test 用例：父 selector、默认主用、末位兜底拒绝 |  |  | 待对照 |
| 5187 | `user-groups.test.mjs:55` | test | emitUser([...defaultGroups(), failoverGroup()], nodes) — 解构 outbounds/failover/internalTags/publicTags |  |  | 待对照 |
| 5188 | `user-groups.test.mjs:56` | test | parent — 按 tag '主备' 找父组出站 |  |  | 待对照 |
| 5189 | `user-groups.test.mjs:57` | test | sub — 按 type urltest + isInternalTag 找内部子组 |  |  | 待对照 |
| 5190 | `user-groups.test.mjs:58` | test | assert sub 存在 — 多节点页签应生成内部 urltest 子组 |  |  | 待对照 |
| 5191 | `user-groups.test.mjs:59` | test | assert sub.tag — '__fo:fo1:B' |  |  | 待对照 |
| 5192 | `user-groups.test.mjs:60` | test | assert sub.outbounds — ['香港-02','美国-01'] |  |  | 待对照 |
| 5193 | `user-groups.test.mjs:61` | test | assert sub.interval/tolerance — '300s' / 100 |  |  | 待对照 |
| 5194 | `user-groups.test.mjs:63` | test | assert sub.idle_timeout — '12h' |  |  | 待对照 |
| 5195 | `user-groups.test.mjs:64` | test | assert parent — { type:'selector', tag:'主备', outbounds:['香港-01','__fo:fo1:B','拒绝'], default:'香港-01', interrupt_exist_connections:true } |  |  | 待对照 |
| 5196 | `user-groups.test.mjs:68` | test | assert 子组在父组之前 — outbounds.indexOf(sub) < indexOf(parent) |  |  | 待对照 |
| 5197 | `user-groups.test.mjs:69` | test | assert internalTags — ['__fo:fo1:B'] |  |  | 待对照 |
| 5198 | `user-groups.test.mjs:70` | test | assert internalTags 不在 publicTags — publicTags 不含 '__fo:fo1:B' |  |  | 待对照 |
| 5199 | `user-groups.test.mjs:71` | test | assert publicTags 含父组 — publicTags 含 '主备' |  |  | 待对照 |
| 5200 | `user-groups.test.mjs:72` | test | assert failover 映射 — 长度 1、tag '主备'、rejectTag '拒绝' |  |  | 待对照 |
| 5201 | `user-groups.test.mjs:75` | test | assert lanes 映射 — [['A','single','香港-01'],['B','urltest','__fo:fo1:B']] |  |  | 待对照 |
| 5202 | `user-groups.test.mjs:76` | test | assert settings.intervalMs — 300000 |  |  | 待对照 |
| 5203 | `user-groups.test.mjs:77` | test | assert settings.failureThreshold — 2（默认值透传） |  |  | 待对照 |
| 5204 | `user-groups.test.mjs:80` | test | 故障转移·手动选择的页签(#188) — test 用例：多节点页签生成内部 selector，mode=selector |  |  | 待对照 |
| 5205 | `user-groups.test.mjs:81` | test | g — failoverGroup() 后把 B 页签改为 manual:true |  |  | 待对照 |
| 5206 | `user-groups.test.mjs:83` | test | emitUser([...defaultGroups(), g], nodes) — 解构 outbounds/failover |  |  | 待对照 |
| 5207 | `user-groups.test.mjs:85` | test | assert sub — { type:'selector', tag:'__fo:fo1:B', outbounds:['香港-02','美国-01'], default:'香港-02' } |  |  | 待对照 |
| 5208 | `user-groups.test.mjs:86` | test | assert lanes mode — [['A','single','香港-01'],['B','selector','__fo:fo1:B']] |  |  | 待对照 |
| 5209 | `user-groups.test.mjs:89` | test | 故障转移:失效节点不算有效成员;页签全空的组只剩兜底拒绝... — test 用例：失效节点、全空组、内置拒绝停用时用内部 block |  |  | 待对照 |
| 5210 | `user-groups.test.mjs:91` | test | 停用内置拒绝 — defaultGroups() 中 id === BUILTIN_IDS.block 的改为 enabled:false |  |  | 待对照 |
| 5211 | `user-groups.test.mjs:92` | test | failoverGroup 失效成员 — A: ['已删节点','香港-01']；B: ['也删了'] |  |  | 待对照 |
| 5212 | `user-groups.test.mjs:96` | test | fo2 全空 — id 'fo2'、name '全空'、唯一成员 '无' |  |  | 待对照 |
| 5213 | `user-groups.test.mjs:98` | test | emitUserGroups(groups, nodes) — 解构 outbounds/failover/placeholders/internalTags（未过滤内置出站） |  |  | 待对照 |
| 5214 | `user-groups.test.mjs:100` | test | assert parent.outbounds/default — ['香港-01', FAILOVER_REJECT_TAG]，default '香港-01' |  |  | 待对照 |
| 5215 | `user-groups.test.mjs:102` | test | assert lanes valid — [['single',['香港-01']],['empty',[]]] |  |  | 待对照 |
| 5216 | `user-groups.test.mjs:104` | test | assert 全空组 outbounds/default — [FAILOVER_REJECT_TAG] 且 default 同为兜底拒绝 |  |  | 待对照 |
| 5217 | `user-groups.test.mjs:106` | test | assert 兜底拒绝出站唯一 — tag === FAILOVER_REJECT_TAG 的出站只有 1 个 |  |  | 待对照 |
| 5218 | `user-groups.test.mjs:107` | test | assert 兜底拒绝类型 — type 'block' |  |  | 待对照 |
| 5219 | `user-groups.test.mjs:108` | test | assert internalTags 含兜底 — internalTags.includes(FAILOVER_REJECT_TAG) |  |  | 待对照 |
| 5220 | `user-groups.test.mjs:109` | test | assert 故障转移不用占位 — placeholders 不含 '全空' |  |  | 待对照 |
| 5221 | `user-groups.test.mjs:110` | test | assert 停用拒绝不进配置 — outbounds 不含 tag '拒绝' |  |  | 待对照 |
| 5222 | `user-groups.test.mjs:113` | test | 故障转移:两个单节点页签引用同一节点父组去重;页签只引用节点 — test 用例：单节点重复 + 页签写组名视为无效 |  |  | 待对照 |
| 5223 | `user-groups.test.mjs:114` | test | emitUser(...) — A/B 都引用 香港-01，C 引用组名 '所有-自动' |  |  | 待对照 |
| 5224 | `user-groups.test.mjs:120` | test | assert parent.outbounds — ['香港-01','拒绝']（去重，C 无效被丢） |  |  | 待对照 |
| 5225 | `user-groups.test.mjs:121` | test | assert lanes mode — ['single','single','empty'] |  |  | 待对照 |
| 5226 | `user-groups.test.mjs:124` | test | 故障转移:别的组可以把故障转移父组当成员,但拿不到内部子组 — test 用例：静态组成员 ['主备','__fo:fo1:B'] |  |  | 待对照 |
| 5227 | `user-groups.test.mjs:125` | test | groups — defaultGroups + failoverGroup + 手动组 |  |  | 待对照 |
| 5228 | `user-groups.test.mjs:127` | test | assert 手动组成员 — 只剩 ['主备'] |  |  | 待对照 |
| 5229 | `user-groups.test.mjs:130` | test | 默认两个组:所有-自动（urltest）与 所有-手动（selector）,成员都是全部节点 — test 用例：defaultGroups 生成 |  |  | 待对照 |
| 5230 | `user-groups.test.mjs:131` | test | emitUser(defaultGroups(), nodes) — 解构 outbounds/dropped |  |  | 待对照 |
| 5231 | `user-groups.test.mjs:132` | test | assert dropped — 长度 0 |  |  | 待对照 |
| 5232 | `user-groups.test.mjs:133` | test | assert 组顺序与类型 — [['所有-自动','urltest'],['所有-手动','selector']] |  |  | 待对照 |
| 5233 | `user-groups.test.mjs:137` | test | assert 自动组成员 — ['香港-01','香港-02','美国-01']（保持节点顺序） |  |  | 待对照 |
| 5234 | `user-groups.test.mjs:138` | test | assert interval/tolerance — '300s' / 100 |  |  | 待对照 |
| 5235 | `user-groups.test.mjs:141` | test | assert selector 无测速字段 — interval、tolerance 均为 undefined |  |  | 待对照 |
| 5236 | `user-groups.test.mjs:145` | test | allNodes 是动态的:节点变了,组的成员跟着变 — test 用例：节点列表变化即成员变化 |  |  | 待对照 |
| 5237 | `user-groups.test.mjs:146` | test | before — 3 个节点时的自动组成员 |  |  | 待对照 |
| 5238 | `user-groups.test.mjs:147` | test | after — 只有 '新节点' 时的自动组成员 |  |  | 待对照 |
| 5239 | `user-groups.test.mjs:148` | test | assert before.length — 3 |  |  | 待对照 |
| 5240 | `user-groups.test.mjs:149` | test | assert after — ['新节点'] |  |  | 待对照 |
| 5241 | `user-groups.test.mjs:153` | test | 成员为空的组挂 direct 占位:照样写进配置,但不能是空 outbounds — test 用例：空 selector 组 |  |  | 待对照 |
| 5242 | `user-groups.test.mjs:154` | test | emitUser([{id:'g',name:'空组',type:'selector',members:[]}], nodes) — 解构 outbounds/dropped/placeholders |  |  | 待对照 |
| 5243 | `user-groups.test.mjs:157` | test | assert outbounds — [{ type:'selector', tag:'空组', outbounds:['直连'] }] |  |  | 待对照 |
| 5244 | `user-groups.test.mjs:158` | test | assert dropped/placeholders — dropped []，placeholders ['空组'] |  |  | 待对照 |
| 5245 | `user-groups.test.mjs:162` | test | 悬空成员被剔除,但不连累整个组 — test 用例：成员含不存在的节点 |  |  | 待对照 |
| 5246 | `user-groups.test.mjs:166` | test | assert outbounds[0].outbounds — ['香港-01'] |  |  | 待对照 |
| 5247 | `user-groups.test.mjs:169` | test | 静态组能选内置的直连 / 拒绝(#539) — test 用例：按改名后的名字认，停用的不认，旧名当悬空 |  |  | 待对照 |
| 5248 | `user-groups.test.mjs:170` | function | groups(directEnabled, blockEnabled) — const：构造 DIRECT/拒绝 内置 + 节点选择 selector + 自动 urltest |  |  | 待对照 |
| 5249 | `user-groups.test.mjs:176` | function | pick — const (outbounds, tag) => 对应出站的 outbounds |  |  | 待对照 |
| 5250 | `user-groups.test.mjs:177` | test | emitUserGroups(groups(true,true), nodes) — 两者启用 |  |  | 待对照 |
| 5251 | `user-groups.test.mjs:178` | test | assert 节点选择/自动成员 — ['DIRECT','香港-01','拒绝'] / ['DIRECT','美国-01'] |  |  | 待对照 |
| 5252 | `user-groups.test.mjs:180` | test | emitUserGroups(groups(false,false), nodes) — 两者停用 |  |  | 待对照 |
| 5253 | `user-groups.test.mjs:181` | test | assert 停用后成员 — ['香港-01'] / ['美国-01'] |  |  | 待对照 |
| 5254 | `user-groups.test.mjs:184` | test | 旧名字（'直连'） — 改名后旧名按悬空引用剔除 |  |  | 待对照 |
| 5255 | `user-groups.test.mjs:185` | test | assert G 成员 — ['香港-01'] |  |  | 待对照 |
| 5256 | `user-groups.test.mjs:188` | test | 自引用成员被剔除 — test 用例：members ['G','美国-01'] |  |  | 待对照 |
| 5257 | `user-groups.test.mjs:192` | test | assert 成员 — ['美国-01'] |  |  | 待对照 |
| 5258 | `user-groups.test.mjs:195` | test | 两个组互相引用 → 整对丢弃 — test 用例：A→B、B→A 成环 |  |  | 待对照 |
| 5259 | `user-groups.test.mjs:196` | test | emitUser([...], nodes) — 两个 selector 互相引用 |  |  | 待对照 |
| 5260 | `user-groups.test.mjs:200` | test | assert outbounds 为空 — length 0 |  |  | 待对照 |
| 5261 | `user-groups.test.mjs:201` | test | assert dropped — 两个 reason 'cycle' |  |  | 待对照 |
| 5262 | `user-groups.test.mjs:204` | test | 组可以引用别的组（非环）,按依赖顺序都能生成 — test 用例：上层→下层→节点 |  |  | 待对照 |
| 5263 | `user-groups.test.mjs:209` | test | assert 非环 — dropped 0，出站 tag 排序后 ['上层','下层'] |  |  | 待对照 |
| 5264 | `user-groups.test.mjs:213` | test | 重复成员去重（sing-box 自己不去重） — test 用例：members 两次 '香港-01' |  |  | 待对照 |
| 5265 | `user-groups.test.mjs:217` | test | assert 去重 — ['香港-01'] |  |  | 待对照 |
| 5266 | `user-groups.test.mjs:220` | test | normalizeGroup:非法类型回落 selector,非法容差回落默认值 — test 用例：type 'fallback'、tolerance -5 / 'abc' |  |  | 待对照 |
| 5267 | `user-groups.test.mjs:221` | test | g — normalizeGroup({ name:'X', type:'fallback', tolerance:-5 }) |  |  | 待对照 |
| 5268 | `user-groups.test.mjs:222` | test | assert 非法类型 — type 'selector'，且无 tolerance 字段 |  |  | 待对照 |
| 5269 | `user-groups.test.mjs:224` | test | u — normalizeGroup({ name:'Y', type:'urltest', tolerance:'abc' }) |  |  | 待对照 |
| 5270 | `user-groups.test.mjs:225` | test | assert 默认值 — tolerance 100、interval '300s' |  |  | 待对照 |
| 5271 | `user-groups.test.mjs:231` | function | nodesOf — const (...tags) => tags.map(tag => ({ tag })) |  |  | 待对照 |
| 5272 | `user-groups.test.mjs:233` | test | 动态组按关键词从当前节点里挑成员 — test 用例：keywords ['香港'] |  |  | 待对照 |
| 5273 | `user-groups.test.mjs:238` | test | assert 成员 — ['破晓 \| 香港-01','备用 \| 香港-02'] |  |  | 待对照 |
| 5274 | `user-groups.test.mjs:241` | test | 动态组不带关键词 = 全部节点 — test 用例：keywords [] |  |  | 待对照 |
| 5275 | `user-groups.test.mjs:246` | test | assert 成员 — ['A','B'] |  |  | 待对照 |
| 5276 | `user-groups.test.mjs:249` | test | 动态组只认节点,不会把同名命中的别的组吸进来 — test 用例：两个动态组互相不引用 |  |  | 待对照 |
| 5277 | `user-groups.test.mjs:251` | test | groups — 香港-自动（urltest）+ 香港-手动（selector），均 keywords ['香港'] |  |  | 待对照 |
| 5278 | `user-groups.test.mjs:257` | test | assert outbounds 成员 — [['香港-01'],['香港-01']] |  |  | 待对照 |
| 5279 | `user-groups.test.mjs:260` | test | 关键词匹配与地区词典同一套规则:国旗 emoji 能被 hk 命中 — test 用例：keywords ['hk'] 命中 '🇭🇰香港 01' |  |  | 待对照 |
| 5280 | `user-groups.test.mjs:265` | test | assert 成员 — ['🇭🇰香港 01'] |  |  | 待对照 |
| 5281 | `user-groups.test.mjs:268` | test | 动态组一个都没命中也照样写进配置,挂 direct 占位 — test 用例：keywords ['火星'] 无命中 |  |  | 待对照 |
| 5282 | `user-groups.test.mjs:271` | test | emitUser(...) — 组名 '火星'，节点仅 香港-01 |  |  | 待对照 |
| 5283 | `user-groups.test.mjs:275` | test | assert outbounds — [{ type:'selector', tag:'火星', outbounds:['直连'] }]；dropped []、placeholders ['火星'] |  |  | 待对照 |
| 5284 | `user-groups.test.mjs:280` | test | 老记录的 allNodes:true 迁移成"不带关键词的动态组" — test 用例：allNodes true |  |  | 待对照 |
| 5285 | `user-groups.test.mjs:281` | test | normalizeGroup — { id:'x', name:'所有', type:'selector', allNodes:true } |  |  | 待对照 |
| 5286 | `user-groups.test.mjs:282` | test | assert mode/keywords — 'dynamic' 且 keywords [] |  |  | 待对照 |
| 5287 | `user-groups.test.mjs:284` | test | assert 成员 — ['A','B'] |  |  | 待对照 |
| 5288 | `user-groups.test.mjs:288` | test | 没写 mode 的老记录默认是静态组 — test 用例：members ['A'] |  |  | 待对照 |
| 5289 | `user-groups.test.mjs:290` | test | assert mode — 'static' |  |  | 待对照 |
| 5290 | `user-groups.test.mjs:292` | test | assert 成员 — ['A'] |  |  | 待对照 |
| 5291 | `user-groups.test.mjs:295` | test | 图标存国家代码并统一成大写;不写就是空 — test 用例：'hk' → 'HK'，缺省 '' |  |  | 待对照 |
| 5292 | `user-groups.test.mjs:300` | test | 地球图标统一成小写,不能跟着国家代码转大写 — test 用例：globe/brand 前缀值统一小写 |  |  | 待对照 |
| 5293 | `user-groups.test.mjs:302` | test | assert globe:asia — 小写原样保留 |  |  | 待对照 |
| 5294 | `user-groups.test.mjs:303` | test | assert GLOBE:EARTH-ASIA — → 'globe:earth-asia' |  |  | 待对照 |
| 5295 | `user-groups.test.mjs:305` | test | assert brand — brand:netflix 保留，BRAND:Netflix → brand:netflix |  |  | 待对照 |
| 5296 | `user-groups.test.mjs:309` | test | 图标不进 sing-box 出站:那边没有这个字段 — test 用例：带 icon 的组生成出站 |  |  | 待对照 |
| 5297 | `user-groups.test.mjs:314` | test | assert 无 icon — 断言 'icon' in outbound 为 false |  |  | 待对照 |
| 5298 | `user-groups.test.mjs:317` | test | 默认列表:直连、拒绝两个内置出站在前,两个默认组自带地球图标 — test 用例：defaultGroups 名称与图标 |  |  | 待对照 |
| 5299 | `user-groups.test.mjs:318` | test | assert 默认列表 — [['直连','misc:dart'],['所有-自动','globe:earth-asia'],['所有-手动','globe:earth-meridians'],['拒绝','misc:cross']] |  |  | 待对照 |
| 5300 | `user-groups.test.mjs:326` | test | 内置出站永远在列表里（直连最前、拒绝最后） — test 用例：normalizeGroups 补齐与保序 |  |  | 待对照 |
| 5301 | `user-groups.test.mjs:327` | test | fresh — 只给一个普通组 G |  |  | 待对照 |
| 5302 | `user-groups.test.mjs:328` | test | assert fresh 顺序 — ['direct','G','block'] |  |  | 待对照 |
| 5303 | `user-groups.test.mjs:329` | test | reordered — G + block + direct 显式顺序 |  |  | 待对照 |
| 5304 | `user-groups.test.mjs:334` | test | assert 保留用户顺序 — ['G','block','direct'] |  |  | 待对照 |
| 5305 | `user-groups.test.mjs:337` | test | kind 只认固定 id:普通组冒充 direct 不生效 — test 用例：id 'x' 带 kind 'direct' |  |  | 待对照 |
| 5306 | `user-groups.test.mjs:339` | test | assert kind — undefined |  |  | 待对照 |
| 5307 | `user-groups.test.mjs:342` | test | 内置出站按名字出 tag:改名之后内核里的出站就叫那个名 — test 用例：直连改名 '国内直出'、拒绝改名 '拦截' |  |  | 待对照 |
| 5308 | `user-groups.test.mjs:343` | test | emitUserGroups([...], nodes) — 解构 outbounds/builtin |  |  | 待对照 |
| 5309 | `user-groups.test.mjs:348` | test | assert 前两个出站 — [{type:'direct',tag:'国内直出'},{type:'block',tag:'拦截'}] |  |  | 待对照 |
| 5310 | `user-groups.test.mjs:349` | test | assert builtin.direct — '国内直出' |  |  | 待对照 |
| 5311 | `user-groups.test.mjs:351` | test | assert 空组占位 — 空组 outbounds 为 ['国内直出']（跟随直连现名） |  |  | 待对照 |
| 5312 | `user-groups.test.mjs:354` | test | 停用的组不进配置;停用的拒绝也不进;停用的直连仍然要在 — test 用例：builtin 与普通组分别停用 |  |  | 待对照 |
| 5313 | `user-groups.test.mjs:355` | test | emitUserGroups([...], nodes) — 直连/拒绝/A 停用，B 启用 |  |  | 待对照 |
| 5314 | `user-groups.test.mjs:361` | test | assert 输出 tags — ['直连','B'] |  |  | 待对照 |
| 5315 | `user-groups.test.mjs:362` | test | assert builtin 启用位 — directEnabled false、blockEnabled false |  |  | 待对照 |
| 5316 | `user-groups.test.mjs:364` | test | assert builtinTags([]) — { direct:'直连', block:'拒绝', directEnabled:true, blockEnabled:true } |  |  | 待对照 |
| 5317 | `user-groups.test.mjs:367` | test | 内置出站的图标:用户存了什么就用什么,只有空的才补默认 — test 用例：misc:direct / misc:reject / brand:google / '' |  |  | 待对照 |
| 5318 | `user-groups.test.mjs:369` | test | assert misc:direct 保留 — direct.icon === 'misc:direct' |  |  | 待对照 |
| 5319 | `user-groups.test.mjs:371` | test | assert misc:reject 保留 — block 组 icon === 'misc:reject' |  |  | 待对照 |
| 5320 | `user-groups.test.mjs:373` | test | assert brand:google 保留 — custom.icon === 'brand:google' |  |  | 待对照 |
| 5321 | `user-groups.test.mjs:375` | test | assert 空图标补默认 — empty.icon === 'misc:dart' |  |  | 待对照 |
| 5322 | `user-groups.test.mjs:378` | test | url-test 组的测速地址:组里填了用组的,没填用档案全局,都没有才默认 — test 用例：组 testUrl 与 options.testUrl 优先级 |  |  | 待对照 |
| 5323 | `user-groups.test.mjs:379` | test | groups — A 带 testUrl 'http://a.test/204'，B 不带 |  |  | 待对照 |
| 5324 | `user-groups.test.mjs:383` | test | withGlobal — emitUserGroups(..., { testUrl:'http://global.test/204' }) |  |  | 待对照 |
| 5325 | `user-groups.test.mjs:384` | test | assert url 优先级 — ['http://a.test/204','http://global.test/204'] |  |  | 待对照 |
| 5326 | `user-groups.test.mjs:385` | test | noGlobal — 不传 options.testUrl |  |  | 待对照 |
| 5327 | `user-groups.test.mjs:386` | test | assert 默认地址 — 'http://www.gstatic.com/generate_204' |  |  | 待对照 |
| 5328 | `user-groups.test.mjs:391` | test | 可接受状态码:组的优先、没写用全局;都没写不出现 expected_status — test 用例：urltest / selector / 故障转移的 expected_status 与运行映射 |  |  | 待对照 |
| 5329 | `user-groups.test.mjs:392` | test | groups — A expectedStatus ' 204 , 200-299 '、B 无、C selector 带 '204'、fo1 '200-399'、fo2 无 |  |  | 待对照 |
| 5330 | `user-groups.test.mjs:399` | test | plain — emitUserGroups(groups, nodes, {}) |  |  | 待对照 |
| 5331 | `user-groups.test.mjs:400` | function | byTag — const (r, tag) => r.outbounds.find(...) |  |  | 待对照 |
| 5332 | `user-groups.test.mjs:401` | test | assert A.expected_status — '204/200-299'（归一化） |  |  | 待对照 |
| 5333 | `user-groups.test.mjs:402` | test | assert B 无 expected_status — 组和全局都没写 |  |  | 待对照 |
| 5334 | `user-groups.test.mjs:403` | test | assert C 无 expected_status — selector 不测速 |  |  | 待对照 |
| 5335 | `user-groups.test.mjs:404` | test | assert 内部子组 expected_status — '__fo:fo1:B' → '200-399'；'__fo:fo2:B' 无 |  |  | 待对照 |
| 5336 | `user-groups.test.mjs:406` | test | assert failover.settings.expectedStatus — fo1 '200-399'；fo2 无该字段 |  |  | 待对照 |
| 5337 | `user-groups.test.mjs:409` | test | global — emitUserGroups(..., { expectedStatus:'200-399' }) |  |  | 待对照 |
| 5338 | `user-groups.test.mjs:410` | test | assert 组优先 — A 仍 '204/200-299'；B 得 '200-399'；内部子组与 settings 也带 |  |  | 待对照 |
| 5339 | `user-groups.test.mjs:415` | test | assert 全局 '*' — 等同没写，B 无 expected_status |  |  | 待对照 |
| 5340 | `user-groups.test.mjs:417` | test | assert 非法写法 — normalizeGroup expectedStatus 'abc' → ''；'*' → '' |  |  | 待对照 |
| 5341 | `user-groups.test.mjs:421` | test | 自动择优组带 idle_timeout — test 用例：默认 12h，组自定义 idleTimeout 优先 |  |  | 待对照 |
| 5342 | `user-groups.test.mjs:422` | test | emitUserGroups — urltest 静态组，成员 A/B |  |  | 待对照 |
| 5343 | `user-groups.test.mjs:427` | test | assert 默认值 — type urltest、interval '300s'、tolerance 100、idle_timeout '12h' |  |  | 待对照 |
| 5344 | `user-groups.test.mjs:432` | test | custom — 组 idleTimeout '2h' |  |  | 待对照 |
| 5345 | `user-groups.test.mjs:436` | test | assert custom idle_timeout — '2h' |  |  | 待对照 |
| 5346 | `user-groups.test.mjs:439` | test | 图标缩放:整数、限在 ±20,缺省 0 — test 用例：normalizeIconScale 与 normalizeGroup.iconScale |  |  | 待对照 |
| 5347 | `user-groups.test.mjs:440` | test | await import('./user-groups.mjs') — 动态导入 normalizeGroup / normalizeIconScale |  |  | 待对照 |
| 5348 | `user-groups.test.mjs:441` | test | assert iconScale 用例 — undefined→0、'2'→2、-1.6→-2、99→20、-99→-20、20→20、组内 -3→-3、缺省 0 |  |  | 待对照 |
| 5349 | `user-groups.test.mjs:451` | test | interval 比 idle_timeout 长时 idle_timeout 抬到和 interval 一样 — test 用例：idleTimeoutFor 与出站字段 |  |  | 待对照 |
| 5350 | `user-groups.test.mjs:452` | test | await import — 动态导入 emitUserGroups / idleTimeoutFor |  |  | 待对照 |
| 5351 | `user-groups.test.mjs:453` | test | assert idleTimeoutFor 用例 — ('12h','5m')→'12h'、('12h','1440m')→'1440m'、('12h','12h')→'12h'、('2h','3h')→'3h'、(undefined,'30m')→'12h' |  |  | 待对照 |
| 5352 | `user-groups.test.mjs:458` | test | nodes — [{ tag:'A' }] |  |  | 待对照 |
| 5353 | `user-groups.test.mjs:459` | test | emitUserGroups — urltest 组 interval '1440m' |  |  | 待对照 |
| 5354 | `user-groups.test.mjs:461` | test | assert interval/idle_timeout — 均为 '1440m' |  |  | 待对照 |
| 5355 | `user-groups.test.mjs:465` | test | 动态组按关键词选成员时把识别出的地区名也算上 — test 用例：regionName '美国' 命中 US-01 |  |  | 待对照 |
| 5356 | `user-groups.test.mjs:466` | constant | ns — [{tag:'US-01',regionName:'美国'},{tag:'HK-01',regionName:'香港'},{tag:'Tokyo Node',regionName:''}] |  |  | 待对照 |
| 5357 | `user-groups.test.mjs:467` | test | groups — '美国-自动' urltest dynamic keywords ['美国'] |  |  | 待对照 |
| 5358 | `user-groups.test.mjs:469` | test | assert 成员 — ['US-01'] |  |  | 待对照 |
