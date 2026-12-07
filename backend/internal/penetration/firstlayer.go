package penetration

import (
	"context"
	"os"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
)

// FirstLayer 对应前端 OpenboxPenetrationResult.firstLayer:这一层的状态来自「已部署配置」和档案,
// 不是本次查询的观测。对齐官方 dist 的字段,拿不到的部分留空 / false,不猜。
type FirstLayer struct {
	DNSMode             string       `json:"dnsMode"`
	DNSForward          string       `json:"dnsForward"`
	DNSForwardReason    string       `json:"dnsForwardReason"`
	NativeBypass        NativeBypass `json:"nativeBypass"`
	DNSSourceRules      bool         `json:"dnsSourceRules"`
	EntryMode           EntryMode    `json:"entryMode"`
	DirectIPBypassCount int          `json:"directIpBypassCount,omitempty"`
	FakeIP              *bool        `json:"fakeIp,omitempty"`
	IPv6                string       `json:"ipv6,omitempty"`
}

// NativeBypass 是入口原生旁路(落在名单里的地址不进内核)。
type NativeBypass struct {
	Enabled bool     `json:"enabled"`
	Sets    []string `json:"sets"`
	Reason  string   `json:"reason"`
	Via     string   `json:"via,omitempty"`
}

// EntryMode 是入口默认走法(上游 entryModePlan):blacklist 默认进内核、名单里的放行;
// whitelist 默认放行、只有必须进内核的集合 / 网段进内核。由 core 的 entryPlan 算出来(见 entrymode.go),
// 拿不到时退回 blacklist 并写明原因。
type EntryMode struct {
	Mode         string   `json:"mode"`
	NeedSets     []string `json:"needSets,omitempty"`
	NeedCidrs    int      `json:"needCidrs,omitempty"`
	Reason       string   `json:"reason,omitempty"`
	DirectAnswer bool     `json:"directAnswer,omitempty"`
}

// NewFirstLayer 把已部署配置、档案和 DNS 转发判定接成 Service.FirstLayer。
// config 用 routetest.ReadDeployedConfigFor,两个内核都返回推算形状。
//
// forward 给出「这次部署时 DNS 转发是怎么定的」(plan / reason,上游读 config.meta.json 的
// firstLayer.dnsForward / dnsForwardReason);拿不到(老部署没有部署记录、接管没生效)时 ok=false,
// 这时只能按现状说「拿不准」,不猜。
func NewFirstLayer(
	config func() (map[string]any, error),
	profile func(context.Context) (map[string]any, error),
	mode func(context.Context) (string, error),
	forward func(context.Context) (plan, reason string, ok bool),
	entryPlan func(context.Context) (*EntryMode, bool),
) func(context.Context) *FirstLayer {
	return func(ctx context.Context) *FirstLayer {
		cfg, err := config()
		if err != nil || cfg == nil {
			return nil
		}
		p, err := profile(ctx)
		if err != nil || p == nil {
			return nil
		}
		m, err := mode(ctx)
		if err != nil || m == "" {
			m = mihomo.DNSModeOf(p)
		}
		if m == "" {
			return nil
		}
		out := &FirstLayer{DNSMode: m, NativeBypass: nativeBypassOf(cfg, p)}
		// 入口默认走法:能拿到 core 的 entryPlan 就按它(白名单 / 黑名单,和部署时同一份口径);
		// 拿不到时只敢说黑名单,名单沿用已部署配置里的入口旁路集合。
		out.EntryMode = EntryMode{Mode: EntryModeBlacklist, NeedSets: out.NativeBypass.Sets, Reason: out.NativeBypass.Reason}
		if entryPlan != nil {
			if em, ok := entryPlan(ctx); ok && em != nil {
				out.EntryMode = *em
			}
		}
		out.DNSSourceRules, out.DirectIPBypassCount = dnsSourceRulesOf(cfg), directIPRulesOf(cfg)
		out.IPv6 = mihomo.IPv6Mode(p)
		if f := mihomo.FakeIPForProxy(p); f {
			out.FakeIP = &f
		}
		if m != "dnsmasq" {
			out.DNSForward, out.DNSForwardReason = "none", "dns.mode 不是 dnsmasq"
		} else if forward != nil {
			if p, why, ok := forward(ctx); ok {
				out.DNSForward, out.DNSForwardReason = p, why
			} else {
				out.DNSForwardReason = "dnsmasq 接管没有生效(或 dnsmasq 还有别的全局上游),查询不一定交给内核"
			}
		}
		return out
	}
}

// nativeBypassOf 从已部署的 tun 入站读入口旁路集合。sing-box 配置写的是
// route_exclude_address_set;obflip-byp- 前缀是 core 为热切换裁剪出来的名字,还原成原名。
//
// 只看「配置里有没有这个键」会误报:auto_redirect 下这些集合由后端在部署时填真实网段,
// 老部署里只有一个占位地址(192.0.2.255),直连目标其实照样进内核。这里再确认集合文件
// 确实有内容(占位 .srs 只有一百多字节,真实 geoip 集合是几 MB),才敢说旁路生效。
func nativeBypassOf(cfg map[string]any, profile map[string]any) NativeBypass {
	sets, via, skipped := nativeBypassSets(cfg)
	reason := "已部署配置里没有入口旁路名单"
	switch {
	case len(sets) > 0:
		reason = "入口旁路名单取自已部署配置"
	case skipped > 0:
		reason = "入口旁路集合还是空占位,直连目标仍会进内核(重新部署后填充)"
	}
	if off, ok := profile["directBypass"].(bool); ok && !off {
		reason = "设置里关闭了直连不进内核"
	}
	return NativeBypass{Enabled: len(sets) > 0, Sets: sets, Reason: reason, Via: via}
}

// NativeBypassSets 给出入口旁路名单(和 FirstLayer.NativeBypass 同一口径),给 terminal-test 的
// firstLayer 用。上游两个接口读的是同一份部署记录(api/penetration.mjs 与 api/terminal-test.mjs
// 都取 config.meta.json 的 firstLayer.nativeBypass),所以「规则路由」和「真实路由」两页必须说同一件事;
// 这里合成一处,避免两边各算一套出现不一致。
func NativeBypassSets(cfg map[string]any) (bool, []string) {
	sets, _, _ := nativeBypassSets(cfg)
	return len(sets) > 0, sets
}

// flipBypassPrefix 是 core 为热切换裁剪出来的旁路集合名字前缀(core 的 routing.FlipBypassTag)。
const flipBypassPrefix = "obflip-byp-"

// nativeBypassSets 是入口旁路名单的唯一实现:按已部署 tun 入站的 route_exclude_address_set 顺序列出
// 确实装着内容的集合,obflip-byp- 前缀还原成原名。via 是名单从哪来(route = 热切换裁剪名,nft = 原名),
// skipped 是因为还是空占位被跳过的条数(用来说清「为什么没开」)。
func nativeBypassSets(cfg map[string]any) (sets []string, via string, skipped int) {
	sets = []string{}
	ins, _ := cfg["inbounds"].([]any)
	for _, e := range ins {
		m, _ := e.(map[string]any)
		if m == nil || m["type"] != "tun" {
			continue
		}
		list, _ := m["route_exclude_address_set"].([]any)
		for _, x := range list {
			s, ok := x.(string)
			if !ok || s == "" {
				continue
			}
			// 名字先还原再查内容:热切换裁剪过的集合在配置里的登记名可能是 obflip-byp-<原名>
			// (标签和引用一起改名),也可能只有引用带前缀(登记还是原名)。两种都查,哪个有内容算哪个,
			// 两个都没有才算空占位——只查带前缀的那一个会把正常名单判成空的。
			name, prefixed := s, false
			if rest, cut := strings.CutPrefix(s, flipBypassPrefix); cut && rest != "" {
				name, prefixed = rest, true
			}
			if !setHasContent(cfg, s) && !(prefixed && setHasContent(cfg, name)) {
				skipped++
				continue
			}
			if prefixed {
				via = "route"
			}
			sets = append(sets, name)
		}
		break
	}
	if via == "" && len(sets) > 0 {
		via = "nft"
	}
	return sets, via, skipped
}

// placeholderSRSBytes 是「空占位」与「真实网段」的大致分界。占位集合只有 192.0.2.255
// 和 2001:db8:ffff::ffff 两条,编译后一百多字节;最小的真实 geoip 集合也远大于这个值。
const placeholderSRSBytes = 1024

// setHasContent 判断 cfg 里这个 tag 对应的本地 .srs 是否已经填了真实内容。
// 配置里没有这个 tag(不是本地文件)、文件不存在、或只是一个占位,都按「没有内容」算。
func setHasContent(cfg map[string]any, tag string) bool {
	route, _ := cfg["route"].(map[string]any)
	list, _ := route["rule_set"].([]any)
	for _, o := range list {
		m, _ := o.(map[string]any)
		if m == nil || m["tag"] != tag {
			continue
		}
		if m[mihomo.FilledSetKey] == true {
			return true
		}
		path, _ := m["path"].(string)
		if path == "" {
			return false
		}
		st, err := os.Stat(path)
		return err == nil && st.Size() > placeholderSRSBytes
	}
	return false
}

func dnsSourceRulesOf(cfg map[string]any) bool {
	dns, _ := cfg["dns"].(map[string]any)
	rules, _ := dns["rules"].([]any)
	return len(rules) > 0
}

// directIPRulesOf 数走直连出站的 IP 规则:入口旁路没开时,这些地址也要先进内核才放行。
func directIPRulesOf(cfg map[string]any) int {
	direct := map[string]bool{}
	outs, _ := cfg["outbounds"].([]any)
	for _, e := range outs {
		m, _ := e.(map[string]any)
		if m == nil {
			continue
		}
		tag, _ := m["tag"].(string)
		typ, _ := m["type"].(string)
		if tag != "" && (typ == "direct" || strings.EqualFold(typ, "direct")) {
			direct[tag] = true
		}
	}
	route, _ := cfg["route"].(map[string]any)
	rules, _ := route["rules"].([]any)
	n := 0
	for _, e := range rules {
		m, _ := e.(map[string]any)
		if m == nil {
			continue
		}
		_, hasCIDR := m["ip_cidr"]
		if !hasCIDR && m["ip_is_private"] != true {
			continue
		}
		out, _ := m["outbound"].(string)
		if direct[out] || m["action"] == "reject" {
			n++
		}
	}
	return n
}
