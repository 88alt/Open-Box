package singbox

import (
	"context"
	"net/netip"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/routedecide"
)

// FixProxyDetour 按目标分流给代理侧 DNS 上游写 detour(对齐上游 v0.1.511 的
// api/dns-upstream-route.mjs + engine/dns.mjs 的 applyProxyUpstreamRoutes):
//
//   - 命中内置直连 → 删掉 detour(不写就是走默认出站,默认出站正是直连);
//   - 命中拒绝 → detour 写内置拒绝;
//   - 其余(站点集 / 兜底的 selector / 前置自定义那一行)→ detour 写命中的出口;
//   - 判不出来(规则集读不到等)→ 保留 core 给的兜底,记一条 warning。
//
// 只看「此刻的规则」,不看节点选择:detour 指向的是选择器 tag,组里换节点不影响它。
func FixProxyDetour(ctx context.Context, cfg map[string]any, sets routedecide.Sets) (warnings []string) {
	view, err := routedecide.FromConfig(cfg)
	if err != nil {
		return []string{"dns-proxy detour 未判定:" + err.Error()}
	}
	directTag, blockTag := builtinTagsOf(cfg)
	dns, _ := cfg["dns"].(map[string]any)
	if dns == nil {
		return nil
	}
	servers, _ := dns["servers"].([]any)
	for _, item := range servers {
		s, _ := item.(map[string]any)
		if s == nil {
			continue
		}
		tag, _ := s["tag"].(string)
		if tag != "dns-proxy" && !strings.HasPrefix(tag, "dns-proxy__") {
			continue
		}
		raw, _ := s["server"].(string)
		var target routedecide.Target
		if ip, err := netip.ParseAddr(strings.TrimSpace(raw)); err == nil {
			target = routedecide.Target{IP: ip.Unmap()}
		} else if raw != "" {
			target = routedecide.Target{Domain: strings.ToLower(strings.TrimSuffix(strings.TrimSpace(raw), "."))}
		} else {
			continue
		}
		d := routedecide.Decide(ctx, view, sets, target)
		if d.MatchError != "" {
			warnings = append(warnings, "dns-proxy detour 未判定("+raw+"):"+d.MatchError)
			continue
		}
		switch {
		case d.Action == "reject" || d.Outbound == blockTag:
			s["detour"] = blockTag
		case d.Outbound == "":
			// 没有结论:保留 core 的兜底,不猜
		case d.Outbound == directTag:
			delete(s, "detour")
		default:
			s["detour"] = d.Outbound
		}
	}
	return warnings
}

// builtinTagsOf:从 outbounds 的类型反推内置直连 / 拒绝的 tag。
func builtinTagsOf(cfg map[string]any) (direct, block string) {
	list, _ := cfg["outbounds"].([]any)
	for _, item := range list {
		o, _ := item.(map[string]any)
		if o == nil {
			continue
		}
		t, _ := o["type"].(string)
		tag, _ := o["tag"].(string)
		switch t {
		case "direct":
			if tag != "" && tag != "dnsmasq" {
				direct = tag
			}
		case "block":
			block = tag
		}
	}
	return direct, block
}
