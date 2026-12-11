package penetration

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
)

// firstLayer 是部署时写进 config.meta.json 的那一层判定,响应原样回传(上游 v0.1.511 就是这么做的:
// 响应里的 firstLayer 与 config.meta.json.firstLayer 逐字段相等,2026-12-11 在 .5 真机上核过)。
// 以前这里自己按已部署配置和档案推算 9 个键,和部署时写下的那份不是一回事,两边对不上。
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

// MetaFirstLayer 把 <configDir>/config.meta.json 里的 firstLayer 原样回传。
// 没有部署记录、元数据读不懂、或里面没有 firstLayer 时返回 nil(响应不带这个字段);
// 老部署的元数据缺键时原样返回,不补、不报错。
func MetaFirstLayer(configDir string) func(context.Context) map[string]any {
	return func(context.Context) map[string]any {
		raw, err := os.ReadFile(filepath.Join(configDir, "config.meta.json"))
		if err != nil {
			return nil
		}
		var doc struct {
			FirstLayer map[string]any `json:"firstLayer"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil
		}
		return doc.FirstLayer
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
