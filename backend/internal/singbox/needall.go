package singbox

import "encoding/json"

// needAllSourceFor 生成 obflip-need-all 的内容,规则与上游 v0.1.462/511 的
// system/flip-files.mjs 一致:
//
//   - whitelist 模式:入口默认放行,need-all 只有 v6 的占位 ::/0(真正进内核的网段在
//     各 need-<geoip> 里,走代理/拒绝的集合写 full);
//   - blacklist 模式:need-all = 0.0.0.0/0 + ::/0(默认全部进内核)。
func needAllSourceFor(whitelist bool) ([]byte, error) {
	cidrs := []string{"0.0.0.0/0", "::/0"}
	if whitelist {
		cidrs = []string{"::/0"}
	}
	return json.Marshal(map[string]any{
		"version": ruleSetSourceVersion,
		"rules":   []any{map[string]any{"ip_cidr": cidrs}},
	})
}
