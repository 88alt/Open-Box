package singbox

// sing-box 内核的入口 nft（etc/entry-bypass.nft）由 GenerateEntryNft 注入。
//
// 两个内核的入口方向不同：mihomo 是 tun 全收 + 入口 nft 给不该进内核的流量打放行位；
// sing-box 的 auto_redirect 由内核自己建 `table inet sing-box`，它的 prerouting 链
// （priority dstnat+1 = -99）在每条 exclude 规则最前面先测放行位 0x02000000，带位就 return。
// 后端只要在更早的 mangle-10（-160）把位打上，内核就不会再把包拉进去 —— 这与上游服务脚本
// 的假设一致（openwrt/initd/openbox 对 sing-box 无条件加载 etc/entry-bypass.nft）。
//
// 规则正文与 mihomo 共用同一份实现（internal/mihomo/entrynft.go，逐字对上游 mu），
// 但 mihomo 包反过来依赖 singbox（deployer.go 用的是这里的 Built/ListedBuilder），
// 直接 import 会成环。所以这里只留一个函数值，由 main 注入 mihomo 的实现。
//
// 输入里没有直连段：sing-box 的直连段由 tun 的 route_exclude_address_set（obflip-byp-*.srs）
// 负责，在 nft 里再重复一份只会白占内存；终端 DNS 也由 tun 的 dns_mode=hijack 接管。

// EntryNftFunc 生成入口 nft 正文（不含 table 外壳）。空串 = 这份配置不需要入口规则。
// nil = 没有接（预览、单元测试这类不落盘的路径），生成结果里 Entry 为空。
type EntryNftFunc func(profile, config map[string]any, lanIfaces []string, directAnswered bool) (string, error)
