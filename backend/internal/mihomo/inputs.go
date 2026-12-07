package mihomo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// IPv6Mode 是档案里 ipv6 / ipv6Proxy 合成的模式:off(没开 ipv6)、ipv4(IPv6 流量不走代理、只走 IPv4)、
// bypass(IPv6 直连)、node(IPv6 也交给节点)。
func IPv6Mode(profile map[string]any) string {
	if on, _ := profile["ipv6"].(bool); !on {
		return "off"
	}
	switch p, _ := profile["ipv6Proxy"].(string); p {
	case "ipv4":
		return "ipv4"
	case "bypass":
		return "bypass"
	}
	return "node"
}

// Tun 是档案 tun 里 Mihomo 用得到的三项(取值不合格一律退回默认)。
type Tun struct {
	Stack  string // mixed / gvisor / system,默认 mixed
	MTU    int    // 0 = 内核默认,否则 1280~65535
	TCPMSS int    // 0 = 不钳制,否则 536~65495
}

// TunOf 读档案的 tun。
func TunOf(profile map[string]any) Tun {
	t := Tun{Stack: "mixed"}
	m, _ := profile["tun"].(map[string]any)
	if m == nil {
		return t
	}
	switch s, _ := m["stack"].(string); s {
	case "mixed", "gvisor", "system":
		t.Stack = s
	}
	if n, ok := intOf(m["mtu"]); ok && (n == 0 || (n >= 1280 && n <= 65535)) {
		t.MTU = n
	}
	if n, ok := intOf(m["tcpMss"]); ok && (n == 0 || (n >= 536 && n <= 65495)) {
		t.TCPMSS = n
	}
	return t
}

// intOf 只认整数(JSON 解出来是 float64,也可能直接是 int)。
func intOf(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		if n == float64(int(n)) {
			return int(n), true
		}
	}
	return 0, false
}

var (
	looseIPv4 = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
	looseIPv6 = regexp.MustCompile(`(?i)^[0-9a-f:.]+$`)
	hostChars = regexp.MustCompile(`^[a-z0-9.-]+$`)
)

// Hosts 是节点和订阅要「直连解析」的主机:域名和 IP 段(IPv4 写 /32,IPv6 写 /128)。
type Hosts struct {
	Domains []string
	CIDRs   []string
}

// HostsOf 收集节点服务器(跳过链式节点)和订阅(各个启用的地址、官网地址)里的主机。
// 去掉首尾空白、小写、去掉方括号和末尾的点;localhost、空、不像域名(没有点)的丢掉。
//
// 订阅上的三个开关都在这儿生效(没设置或不是 false 都按开):
//   - directWebsite:关了,官网(account.url / 识别出来的 apiOrigin)不进直连;
//   - directSubscription:关了,订阅链接的主机不进直连;
//   - directNodes:关了,它名下节点的服务器地址不进直连。
//
// 口径必须与 sing-box 一侧 core/internal/directhosts.Collect 一致——两个内核直连的域名不一样,
// 就是同一个开关在两个内核下行为不同。
func HostsOf(nodes, subs []map[string]any) Hosts {
	domains, cidrs := map[string]bool{}, map[string]bool{}
	var dOrder, cOrder []string
	add := func(raw string) {
		h := strings.ToLower(strings.TrimSpace(raw))
		h = strings.TrimPrefix(h, "[")
		h = strings.TrimSuffix(h, "]")
		h = strings.TrimSuffix(h, ".")
		if h == "" || h == "localhost" {
			return
		}
		switch {
		case looseIPv4.MatchString(h):
			if c := h + "/32"; !cidrs[c] {
				cidrs[c] = true
				cOrder = append(cOrder, c)
			}
		case strings.Contains(h, ":") && looseIPv6.MatchString(h):
			if c := h + "/128"; !cidrs[c] {
				cidrs[c] = true
				cOrder = append(cOrder, c)
			}
		case hostChars.MatchString(h) && strings.Contains(h, "."):
			if !domains[h] {
				domains[h] = true
				dOrder = append(dOrder, h)
			}
		}
	}
	// 各订阅的开关先收成 id 集合,后面的节点 / 链接 / 官网三段分别按它过滤。
	// 老记录里没有这些键 = 开;只有明确写 false 才算关(与 subs.directFlag 的存法一致)。
	noWebsite, noDirectSub, noDirectNodes := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, s := range subs {
		if s == nil {
			continue
		}
		id, _ := s["id"].(string)
		if id == "" {
			continue
		}
		if s["directWebsite"] == false {
			noWebsite[id] = true
		}
		if s["directSubscription"] == false {
			noDirectSub[id] = true
		}
		if s["directNodes"] == false {
			noDirectNodes[id] = true
		}
	}
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if chain, _ := n["chain"].(bool); chain {
			continue
		}
		if id, _ := n["subscriptionId"].(string); id != "" && noDirectNodes[id] {
			continue
		}
		if s, ok := n["server"].(string); ok {
			add(s)
		}
	}
	for _, s := range subs {
		if s == nil {
			continue
		}
		id, _ := s["id"].(string)
		var urls []any
		if !noDirectSub[id] {
			if entries, ok := s["urlEntries"].([]any); ok {
				for _, e := range entries {
					if m, _ := e.(map[string]any); m != nil && m["enabled"] == true {
						urls = append(urls, m["url"])
					}
				}
			} else if list, ok := s["urls"].([]any); ok && len(list) > 0 {
				urls = list
			} else {
				urls = []any{s["url"]}
			}
		}
		// 官网:登录来源才知道站点地址,没登录过就没有 account,自然什么都不加
		if acc, _ := s["account"].(map[string]any); acc != nil && !noWebsite[id] {
			urls = append(urls, acc["url"], acc["apiOrigin"])
		}
		for _, u := range urls {
			raw, _ := u.(string)
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			if pu, err := url.Parse(raw); err == nil && (pu.Scheme == "http" || pu.Scheme == "https") && pu.Host != "" {
				add(pu.Hostname())
			}
		}
	}
	return Hosts{Domains: dOrder, CIDRs: cOrder}
}

// 参与输入指纹的档案键:改了其中任何一个,Mihomo 的配置就得重新生成。
// 注意没有 businessPreference(业务优选整体不做,见 HANDOFF 第五节 C)。
var fingerprintKeys = []string{
	"ipv6", "ipv6Proxy", "directBypass", "directForNodes", "bypassPorts", "bypassPortsMode", "bypassPortsWhitelist",
	"tun", "dns", "routing", "rejectQuic", "clientRoutes", "servers", "testUrl", "testExpectedStatus",
	"chainProxies", "nodeScoreWeights",
}

// Fingerprint 是 Mihomo 一侧的「输入指纹」:档案里影响配置的那些键、节点、用户分组、订阅主机、各订阅的节点 DNS 的摘要。
// 启动 Mihomo 成功时写进 mihomo.inputs,之后当前指纹和它不一样就是「配置改了、内核还没用上」(待重启)。
// 键序、空白不影响结果;档案里没写的键和写成 null 的键是两回事。
func Fingerprint(profile map[string]any, nodes, groups any, subs []map[string]any, valid func(map[string]any) error) string {
	x := map[string]any{}
	for _, k := range fingerprintKeys {
		if v, ok := profile[k]; ok {
			x[k] = v
		}
	}
	if ports := SniffPorts(profile); len(ports) > 0 {
		x["mihomoTlsSniffPorts"] = ports
	}
	hosts := HostsOf(nil, subs)
	nd := NodeDNSOf(subs, valid)
	pairs := make([]any, 0, len(nd))
	for _, n := range nd {
		item := map[string]any{"nameserver": n.Nameserver}
		if n.HasBootstrap {
			item["bootstrap"] = n.Bootstrap
		}
		pairs = append(pairs, []any{n.ID, item})
	}
	b, _ := json.Marshal([]any{x, nodes, groups, map[string]any{"domains": nonNil(hosts.Domains), "cidrs": nonNil(hosts.CIDRs)}, pairs})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	sort.Strings(s)
	return s
}
