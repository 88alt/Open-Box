package mihomo

import (
	"fmt"

	"github.com/timeflysoon/Open-Box/backend/internal/fakeipfilter"
)

// userFakeIPFilter 把档案里的「不进 FakeIP 的域名」(dns.fakeIpFilter = {enabled, mode, entries})
// 整理成 fake-ip-filter 的内容。
//
// **三种模式的语义完全不同,不能互相翻译**:
//
//	blacklist / whitelist 是「集合」语义:整份名单只有一个方向,与顺序无关。
//	rule 是「规则表」语义:每行自带动作,先到先得。
//
// 所以 blacklist 必须真的让内核按 blacklist 跑。把 +.x 翻成 DOMAIN-SUFFIX,x,real-ip 再塞进 rule
// 是错的:那会引入顺序,还会和本模块按分流自动推出来的条目互相抢先,结果和黑名单不等价。
//
// 各模式返回的 (filterMode, lines):
//
//	blacklist → ("blacklist", [用户名单原样])           命中 = 不返回 fake-ip
//	whitelist → ("whitelist", [用户名单原样])           命中 = 返回 fake-ip
//	rule      → ("rule",      [用户条目 + 自动条目 + MATCH])
//
// **blacklist / whitelist 下不写自动条目**:自动条目本来就是 rule 语法,塞进集合模式会被内核
// 当成域名(多字段直接报错),而且集合语义里也没有「按出口决定方向」这回事。
// 这是有意的取舍:用户选了集合模式,就是只要一张名单,不再按分流自动决定方向。
func userFakeIPFilter(dns map[string]any, kinds map[string]string, providers map[string]Provider) (mode string, lines, warnings []string) {
	raw, _ := dns["fakeIpFilter"].(map[string]any)
	if raw == nil || !isTrue(raw["enabled"]) {
		return "", nil, nil
	}
	// 集合模式只有在用户**显式选了**并且填了东西时才生效。
	// 否则(老档案没有 mode 字段、或名单为空)一律按 rule:那样渲染结果与加这个功能之前完全一样,
	// 系统自动条目照旧,不会因为升级引入行为变化。
	want := fakeipfilter.ModeOf(raw)
	var input []string
	for _, item := range rawArray(raw["entries"]) {
		s, _ := item.(string)
		input = append(input, s)
	}
	res := fakeipfilter.Parse(want, input)
	for _, issue := range res.Errors {
		warnings = append(warnings, fmt.Sprintf("不进 FakeIP 的域名 %s,已跳过", issue))
	}
	if want != fakeipfilter.ModeRule && len(res.Markers) > 0 {
		// 集合模式:名单原样交给内核,不做任何翻译,也不掺入自动条目。
		return want, res.Lines(), warnings
	}
	// rule 模式(含「选了集合模式但一行都没填」):按规则表渲染。
	// 选了集合模式却没填名单时退回 rule 并保留自动条目,这样分流联动的能力不会因为
	// 一个空名单而整个丢掉。
	if want != fakeipfilter.ModeRule {
		res = fakeipfilter.Parse(fakeipfilter.ModeRule, input)
	}
	for _, e := range res.Entries {
		if e.Type == fakeipfilter.TypeRuleSet {
			if why := ruleSetUnusable(e.Value, kinds, providers); why != "" {
				warnings = append(warnings, fmt.Sprintf("不进 FakeIP 的域名 第 %d 行已跳过:规则集 %s %s", e.Line, e.Value, why))
				continue
			}
		}
		lines = append(lines, e.String())
	}
	return fakeipfilter.ModeRule, lines, warnings
}

// ruleSetUnusable 判断一个规则集能不能出现在 fake-ip-filter 里:必须已注册,且不能是 ipcidr 类型。
// 能用返回空串,不能用返回原因。
func ruleSetUnusable(tag string, kinds map[string]string, providers map[string]Provider) string {
	switch kinds[tag] {
	case "domain":
		return ""
	case "ipcidr":
		return "是 IP 类型,不能用在 fake-ip-filter 里"
	}
	if p, ok := providers[tag]; ok {
		if p.Behavior == "ipcidr" {
			return "是 IP 类型,不能用在 fake-ip-filter 里"
		}
		return ""
	}
	return "没有注册(只有被站点集或自定义分流用到的规则集才会写进配置)"
}
