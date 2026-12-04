package singbox

import (
	"net/url"
	"strconv"
	"strings"
)

// coreNodeDNS 把面板存的节点 DNS({url:"tls://host[:port]", bootstrap})改写成 core 认的 DoT 写法
// {protocol:"tls", server, port?, bootstrap}。core 对没写 protocol 的 url 一律按 DoH 校验,tls:// 会被当成坏地址、
// 整条节点 DNS 被悄悄丢掉;所以在交给 core 之前由这里转一次。
// https:// 原样不动;tcp:// / udp:// core 本来就不生成解析器,也原样不动(不改写、不报错)。
func coreNodeDNS(nd map[string]any) map[string]any {
	raw, _ := nd["url"].(string)
	raw = strings.TrimSpace(raw)
	if len(raw) < 6 || !strings.EqualFold(raw[:6], "tls://") {
		return nd
	}
	if p, _ := nd["protocol"].(string); strings.TrimSpace(p) != "" {
		return nd // 已经是 core 的写法
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return nd
	}
	out := map[string]any{"protocol": "tls", "server": u.Hostname()}
	if ps := u.Port(); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil {
			out["port"] = float64(n)
		}
	}
	if bs, ok := nd["bootstrap"].(string); ok {
		out["bootstrap"] = bs
	}
	return out
}

// subsForCore 返回订阅列表的副本,其中每条订阅的 nodeDns 已按 coreNodeDNS 改写;不改传入的 map。
func subsForCore(list []any) []any {
	out := make([]any, len(list))
	for i, v := range list {
		m, ok := v.(map[string]any)
		if !ok {
			out[i] = v
			continue
		}
		nd, ok := m["nodeDns"].(map[string]any)
		if !ok {
			out[i] = v
			continue
		}
		cp := make(map[string]any, len(m))
		for k, x := range m {
			cp[k] = x
		}
		cp["nodeDns"] = coreNodeDNS(nd)
		out[i] = cp
	}
	return out
}
