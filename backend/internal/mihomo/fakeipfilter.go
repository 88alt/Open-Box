package mihomo

import (
	"fmt"

	"github.com/timeflysoon/Open-Box/backend/internal/fakeipfilter"
)

// userFakeIPFilter 把档案里的「不进 FakeIP 的域名」(dns.fakeIpFilter = {enabled, entries})渲染成
// fake-ip-filter 的行,原样写入,不排序、不改动(rule 模式先到先得,用户可能混用 fake-ip 与 real-ip)。
//
// 它在 fake-ip-filter 里的位置:DNS 重写(real-ip)→ 本地主机名 → 【这里】→ 按分流自动推出的条目 → MATCH。
// 所以用户的行压得过自动条目,但盖不过 DNS 重写与本地主机名。
//
// 渲染时的安全网:引用了没注册的规则集、或 ipcidr 类规则集的行会被跳过并给出警告,而不是让内核起不来
// (rule 模式下写错一行内核就起不来)。保存时已校验过格式,这里的格式错误只会出现在手改档案的情况下,
// 同样跳过并警告。跳过不静默:警告会一路带到装配结果(BuildResult.Warnings)。
//
// kinds 是本次装配注册的规则集(名 → domain / ipcidr);providers 是 DNS 段自己写的 provider。
func userFakeIPFilter(dns map[string]any, kinds map[string]string, providers map[string]Provider) (lines, warnings []string) {
	raw, _ := dns["fakeIpFilter"].(map[string]any)
	if raw == nil || !isTrue(raw["enabled"]) {
		return nil, nil
	}
	var input []string
	for _, item := range rawArray(raw["entries"]) {
		s, _ := item.(string)
		input = append(input, s)
	}
	res := fakeipfilter.Parse(input)
	for _, issue := range res.Errors {
		warnings = append(warnings, fmt.Sprintf("不进 FakeIP 的域名 %s,已跳过", issue))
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
	return lines, warnings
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
