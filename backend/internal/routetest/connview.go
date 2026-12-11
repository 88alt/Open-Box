package routetest

import "github.com/timeflysoon/Open-Box/backend/internal/singbox"

// ConnView 是内核连接表里一条连接,按前端要的样子整理后的视图(route-test 的 exit 和 terminal-test 的 kernel 共用)。
type ConnView struct {
	Chains        []string // 路由选中的在前、最终出口在后(Clash API 给的顺序是反的)
	Rule          string
	RulePayload   string
	DestinationIP string
	Host          string
	NoDomain      bool // 命中的是只管没有域名的连接的 IP 规则,见 noDomainRule / mihomoRuleText
	ViaProxy      bool // 最终出口不是 direct 类型的出站
}

// ViewConfig 是整理一条连接时与内核有关的上下文。两个内核的 Clash API 形状一样,写法不一样:
//   - sing-box 的 rule 本身就是一句能看的说明(`rule_set=[...] => route(...)`),rulePayload 为空;
//     mihomo 的 rule 只有类型名(RuleSet / Domain / AND),内容在 rulePayload 里,见 mihomoRuleText;
//   - 内置出站:mihomo 固定叫 DIRECT / REJECT,而配置里(和 sing-box 那边)用的是用户给的名字。
//
// 界面只该看到一句能读懂的话、一个说得出的名字,这些差别在这里抹平。
type ViewConfig struct {
	Mihomo bool   // 内核是 mihomo
	Direct string // 内置直连在配置里的名字(DIRECT 换成它);空 = 原样
	Block  string // 内置拒绝在配置里的名字(REJECT 换成它);空 = 原样
}

// chainName 把内核链路里的内置出站点换成配置里的名字。
func (c ViewConfig) chainName(tag string) string {
	if c.Mihomo {
		switch tag {
		case "DIRECT":
			if c.Direct != "" {
				return c.Direct
			}
		case "REJECT", "REJECT-DROP":
			if c.Block != "" {
				return c.Block
			}
		}
	}
	return tag
}

// ViewOf 整理一条连接。连接没有链(还没选出口)返回 false。direct 是配置里所有 direct 出站的名字。
func ViewOf(c *singbox.KernelConn, direct []string, cfg ViewConfig) (ConnView, bool) {
	if c == nil || len(c.Chains) == 0 {
		return ConnView{}, false
	}
	chains := make([]string, 0, len(c.Chains))
	for i := len(c.Chains) - 1; i >= 0; i-- {
		chains = append(chains, cfg.chainName(c.Chains[i]))
	}
	rule, noDomain := stripRuleGuards(c.Rule)
	if cfg.Mihomo {
		rule, noDomain = mihomoRuleText(c.Rule, c.RulePayload)
		// 上游的 mihomo 配置给 IP 类条件套了「连接没有域名才算命中」那层 AND,规则原文里因此带着那段前提;
		// 我们的配置用 no-resolve 达到同样的效果(见 core 的 mihomo_rules.go),原文里没有那段。
		// 界面上的说明要一致:命中 IP 类规则、这条连接又没有域名时,同样算「只管没有域名的连接」。
		if !noDomain && c.Host == "" {
			noDomain = mihomoIPKind(c.Rule, c.RulePayload)
		}
	}
	dest := c.DestIP
	if dest == "" {
		dest = c.RemoteDestIP // mihomo 走 fake-ip 时真地址只记在这里
	}
	return ConnView{
		Chains: chains, Rule: rule, RulePayload: c.RulePayload, DestinationIP: dest, Host: c.Host,
		NoDomain: noDomain,
		// 判「出口是不是直连」要用内核原来的名字:direct 是配置里的 direct 出站名(mihomo 下就是 DIRECT)
		ViaProxy: !contains(direct, c.Chains[0]),
	}, true
}
