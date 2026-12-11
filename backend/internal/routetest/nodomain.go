package routetest

import (
	"regexp"
	"strings"
)

// 内核连接记录里的规则原文(sing-box 的 rule.String())给界面看之前要摘掉两段实现细节。
// 两段都与上游 engine/routing-model.mjs、engine/client-routes.mjs 同一口径:
//
//	&& !(domain_regex=^[^:]*[a-z][^:]*$)        这条规则只管「连接里没有域名」的情况
//	&& !(inbound=share-…)                      终端分流规则里「入站不是共享网络」的前提
//
// 前者摘掉后要把 noDomain 标出来,界面写一句「这条规则只管没有域名的连接」;后者直接丢掉,一个字都不显示。
const domainPresentRegex = "^[^:]*[a-z][^:]*$"

// noDomainGuardText 是「连接有域名」那个条件取反后的写法:配置里是
// {"domain_regex":["^[^:]*[a-z][^:]*$"],"invert":true},内核渲染成 `!(domain_regex=…)`。
const noDomainGuardText = " && !(domain_regex=" + domainPresentRegex + ")"

// shareGuardText 是终端分流里「入站不是共享网络」的条件(多条入站时内核写成 inbound=[…])。
var shareGuardText = regexp.MustCompile(` && !\(inbound=(?:\[share-[^\]]*\]|share-[^\s)]+)\)`)

// stripRuleGuards 摘掉上面两段前提,返回给界面看的规则原文与 noDomain 标记。
func stripRuleGuards(rule string) (text string, noDomain bool) {
	text = shareGuardText.ReplaceAllString(rule, "")
	if strings.Contains(text, noDomainGuardText) {
		text = strings.ReplaceAll(text, noDomainGuardText, "")
		noDomain = true
	}
	return text, noDomain
}
