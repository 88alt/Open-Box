package system

// 部署元数据(config.meta.json)里记的 DNS 转发判定 —— 对齐上游 v0.1.462 system/deploy.mjs 的
// dnsForwardMeta(dnsMode, dnsForward, dnsPlanned),写进同一份元数据的 firstLayer。
//
// 上游的元数据是一大份(dnsMode / dnsFilter / dnsPolicyMembers / routingHash / flip / firstLayer …),
// main 只写服务脚本要的那几项;这里补的是 firstLayer 里 DNS 转发这一段,它是「这次部署时怎么定的」的记录:
//
//   - openwrt/initd/openbox 开机重放 dnsmasq 接管时要看它:状态文件不在、而元数据写着
//     `"dnsForward": "none"` 就什么都不动(上游脚本第 198 行,以前 main 的元数据里没有这个键,这一条永远不成立);
//   - terminal-test / penetration 的 firstLayer 按它说「DNS 怎么分」(上游 api/terminal-test.mjs、
//     api/penetration.mjs 都是读 config.meta.json 的 firstLayer,不是此刻推算);
//   - 诊断包带上整份元数据(上游 api/diagnostics.mjs 的 kernel.configMeta)。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
)

// ForwardMeta 是 firstLayer 里 DNS 转发这一段(上游 dnsForwardMeta 的产物)。
type ForwardMeta struct {
	// DNSMode 是部署时的 dns.mode(上游 firstLayer.dnsMode)。
	DNSMode string
	// Forward 是实际执行的形态:none / domains / all(上游 dnsForward)。
	Forward string
	// Reason 是为什么是这个形态(上游 dnsForwardReason;domains 形态通常是空串)。
	Reason string
	// Planned 是计划阶段(规则集还没展开)的形态(上游 dnsForwardPlanned)。
	Planned string
	// Domains 是转发名单的条数(上游 dnsForwardDomains)。
	Domains int
	// Expanded 记每份规则集展开出了多少条,写成 "tag:count"(上游 dnsForwardExpanded)。
	Expanded []string
	// Superset 记「正则只能按字面后缀整段交给内核」的超集条目,写成 "tag:suffix"(上游 dnsForwardSuperset)。
	Superset []string
}

// DNSForwardMeta 对应上游 dnsForwardMeta(dnsMode, dnsForward, dnsPlanned)。
//
// applied 是实际执行的那份(展开之后、接管应用时若降级则取接管给的有效形态),planned 是展开之前的那份。
// 非 dnsmasq 模式不看这两份计划:hijack → all(内核自己劫持,dnsmasq 不参与转发),其它 → none。
func DNSForwardMeta(mode string, applied, planned TakeoverPlan) map[string]any {
	forward, reason, plannedMode := PlanNone, "", PlanNone
	switch mode {
	case "dnsmasq":
		forward, reason, plannedMode = applied.Mode, applied.Reason, planned.Mode
		if forward == "" {
			forward = PlanAll // 接管拿到空形态时按全量转发算(applyLocked 的同一个默认)
		}
		if plannedMode == "" {
			plannedMode = forward
		}
	case "hijack":
		forward, plannedMode = PlanAll, PlanAll
	}
	domains := 0
	if mode == "dnsmasq" && forward == PlanDomains {
		domains = len(applied.Domains)
	}
	expanded := []string{}
	for _, x := range applied.Expanded {
		expanded = append(expanded, x.Tag+":"+strconv.Itoa(x.Count))
	}
	superset := []string{}
	for _, x := range applied.Superset {
		superset = append(superset, x.Tag+":"+x.Suffix)
	}
	return map[string]any{
		"dnsForward":         forward,
		"dnsForwardReason":   reason,
		"dnsForwardPlanned":  plannedMode,
		"dnsForwardDomains":  domains,
		"dnsForwardExpanded": expanded,
		"dnsForwardSuperset": superset,
	}
}

// ReadForwardMeta 读 <configDir>/config.meta.json 里 firstLayer 记下的 DNS 转发判定。
// 没有元数据(还没部署过 / 老版本升上来的)、读不懂、或者里面没有 firstLayer,都返回 ok=false ——
// 调用方据此退回「按此刻的现状推算」,不猜。
func ReadForwardMeta(configDir string) (ForwardMeta, bool) {
	raw, err := os.ReadFile(filepath.Join(configDir, initdMetaFile))
	if err != nil {
		return ForwardMeta{}, false
	}
	var doc struct {
		FirstLayer *struct {
			DNSMode            string   `json:"dnsMode"`
			DNSForward         string   `json:"dnsForward"`
			DNSForwardReason   string   `json:"dnsForwardReason"`
			DNSForwardPlanned  string   `json:"dnsForwardPlanned"`
			DNSForwardDomains  int      `json:"dnsForwardDomains"`
			DNSForwardExpanded []string `json:"dnsForwardExpanded"`
			DNSForwardSuperset []string `json:"dnsForwardSuperset"`
		} `json:"firstLayer"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil || doc.FirstLayer == nil {
		return ForwardMeta{}, false
	}
	fl := doc.FirstLayer
	if fl.DNSMode == "" || fl.DNSForward == "" {
		return ForwardMeta{}, false
	}
	return ForwardMeta{
		DNSMode:  fl.DNSMode,
		Forward:  fl.DNSForward,
		Reason:   fl.DNSForwardReason,
		Planned:  fl.DNSForwardPlanned,
		Domains:  fl.DNSForwardDomains,
		Expanded: fl.DNSForwardExpanded,
		Superset: fl.DNSForwardSuperset,
	}, true
}
