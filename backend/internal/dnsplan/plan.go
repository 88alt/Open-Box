// Package dnsplan 是 DNS 转发名单的三步:计划 → 展开 →(交给 system.DNSTakeover)应用。
//
// 对齐上游 v0.1.462 的 Node 明文后端:
//   - 计划:engine/routing-model.mjs 的 dnsmasqForwardPlan(由 core 的 forwardPlan 实现,本包只负责调用),
//     再过 engine/dns-filter.mjs 的 filterForwardPlan(域名过滤开着就一律 all);
//   - 展开:system/dns-forward.mjs 的 expandDnsForward——把计划里「要交给内核解析」的规则集
//     (geosite / 规则集链接的域名那份)解码成 dnsmasq 能写的域名,和手写的域名合成最终名单;
//     任何一份展不开(关键词 / 逻辑 / 抠不出后缀的正则 / 文件缺失)整份计划降成 all 并说明是谁。
//
// 为什么不能省掉展开:少转发一份名单 = 那些域名走代理却在原上游解析(拿到污染 / fake-ip 的地址),
// 比全量交给内核更糟。
package dnsplan

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// Call 调 core 的一个方法,返回 value 的原始 JSON。
type Call func(ctx context.Context, method string, args ...any) (json.RawMessage, error)

// Forward 调 core 的 forwardPlan(routing, members, builtin, selections, extra)。
//
// extra 只带 rewriteDomains(上游 applyDnsForwardNow 传的就是这一项):DNS 重写的源域名在 dnsmasq 转发模式下
// 也要进转发名单,不然在原上游就被正常解析了。
func Forward(ctx context.Context, call Call, routing any, members []string, builtin any, selections map[string]any, rewriteDomains []string) (system.TakeoverPlan, error) {
	if selections == nil {
		selections = map[string]any{}
	}
	if rewriteDomains == nil {
		rewriteDomains = []string{}
	}
	raw, err := call(ctx, "forwardPlan", routing, members, builtin, selections, map[string]any{"rewriteDomains": rewriteDomains})
	if err != nil {
		return system.TakeoverPlan{}, err
	}
	var p system.TakeoverPlan
	if err := json.Unmarshal(raw, &p); err != nil {
		return system.TakeoverPlan{}, fmt.Errorf("core: 解析 forwardPlan 的返回值失败: %w", err)
	}
	return p, nil
}

// Filter 对应上游 filterForwardPlan:域名过滤开着时 DNS 查询统一交给内核检查,通过后仍按原 DNS 策略解析,
// dnsmasq 这边就没有「按名单转发」这回事了。
func Filter(profile map[string]any, plan system.TakeoverPlan) system.TakeoverPlan {
	dns, _ := profile["dns"].(map[string]any)
	f, _ := dns["filter"].(map[string]any)
	if on, _ := f["enabled"].(bool); !on {
		return plan
	}
	return system.TakeoverPlan{
		Mode:    "all",
		Domains: []string{},
		Expand:  []system.ExpandItem{},
		Reason:  "域名过滤已开启:DNS 查询统一交给内核检查,通过后仍按原 DNS 策略解析",
	}
}

// RuleSetEntries 是 ruleSetToForwardEntries 的返回。
type RuleSetEntries struct {
	// Entries 是 dnsmasq 条目(带 `*.` 前缀表示只匹配子域)。
	Entries []string
	// Superset 记「正则只能按字面后缀整段交给内核」的那些条目。
	Superset []system.SupersetItem
	// Unsupported 非空表示这份规则集表达不了(整份降级),文案直接给用户看。
	Unsupported string
}

// RuleSetToForwardEntries 一份解码后的规则集 → dnsmasq 条目(上游 ruleSetToForwardEntries)。
//
// 对照关系(dnsmasq 手册 --server:/x/ 按整段标签匹配 x 和 *.x,更具体的优先;/*.x/ 只匹配子域):
//   - domain_suffix "x"    → /x/       sing-box 不带点的后缀同样匹配 x 本身和 *.x,语义一致
//   - domain_suffix ".x"   → /*.x/     只匹配子域
//   - domain "x"           → /x/       dnsmasq 没有「只匹配 x 本身」的写法,子域会一并交给内核——
//     内核的 DNS 规则会再精确判一次,不命中的落到内核的直连解析器(WAN 上游),不是路由器原来的解析链:
//     这是明确的超集兼容
//   - domain_regex         → 能证明「原正则的匹配集合 ⊆ 某几个后缀的覆盖范围」时把这些后缀整段交给内核
//     (超集,内核里再按正则判);证明不了 → 只能 all
//   - domain_keyword       → 表达不了 → all
//   - ip_cidr 等 IP 条件   → 解析阶段用不上,忽略
//   - 逻辑规则 / invert    → 表达不了 → all
func RuleSetToForwardEntries(doc any) RuleSetEntries {
	out := RuleSetEntries{}
	entries := newStringSet()
	var regexEntries int
	rules, _ := ruleList(doc, "rules")
	for _, rule := range rules {
		m, ok := rule.(map[string]any)
		if !ok {
			continue
		}
		if typ, _ := m["type"].(string); typ == "logical" {
			return RuleSetEntries{Unsupported: "含逻辑 / 取反规则"}
		}
		if jsTruthy(m["rules"]) || jsTruthy(m["invert"]) {
			return RuleSetEntries{Unsupported: "含逻辑 / 取反规则"}
		}
		if kw := listOf(m["domain_keyword"]); len(kw) > 0 {
			names := make([]string, 0, 3)
			for i, v := range kw {
				if i == 3 {
					break
				}
				names = append(names, fmt.Sprint(v))
			}
			return RuleSetEntries{Unsupported: "含域名关键词（" + strings.Join(names, ", ") + "）"}
		}
		for _, d := range listOf(m["domain"]) {
			if safe, ok := system.DnsmasqSafeDomain(fmt.Sprint(d)); ok {
				entries.add(safe)
			}
		}
		for _, d := range listOf(m["domain_suffix"]) {
			raw := fmt.Sprint(d)
			safe, ok := system.DnsmasqSafeDomain(raw)
			if !ok {
				continue
			}
			if strings.HasPrefix(raw, ".") {
				entries.add("*." + safe)
			} else {
				entries.add(safe)
			}
		}
		for _, re := range listOf(m["domain_regex"]) {
			src := fmt.Sprint(re)
			detail := RegexForwardSuffixesDetail(src)
			if detail.Suffixes == nil {
				head := src
				if len([]rune(head)) > 60 {
					head = string([]rune(head)[:60])
				}
				if detail.Reason == "budget" {
					return RuleSetEntries{Unsupported: fmt.Sprintf("含分支组合超过预算（%d 条）的正则（%s）", RegexTailBudgetTails, head)}
				}
				return RuleSetEntries{Unsupported: "含无法证明安全转换的正则（" + head + "）"}
			}
			regexEntries += len(detail.Suffixes)
			if regexEntries > RulesetRegexEntryBudget {
				return RuleSetEntries{Unsupported: fmt.Sprintf("正则展开的条目累计超过预算（%d）", RulesetRegexEntryBudget)}
			}
			for _, suffix := range detail.Suffixes {
				entries.add(suffix)
				out.Superset = append(out.Superset, system.SupersetItem{Regex: src, Suffix: suffix})
			}
		}
	}
	out.Entries = entries.values()
	return out
}

// Expander 把计划展开成最终名单所需的外部能力(上游 expandDnsForward 的 ctx / paths)。
type Expander struct {
	// SingBox 是内核可执行文件(规则集用它 decompile)。
	SingBox string
	// DataDir 是放临时解码结果的地方(上游 <dataDir>/tmp)。
	DataDir string
	// RuleSetPath 给出规则集名对应的 .srs 路径(上游 system/rulesets.mjs 的 rulesetPath)。
	RuleSetPath func(tag string) (string, error)
	// Decompile 把 .srs 还原成源文件 JSON 写到 out(上游 decodeRuleSetJson 里的 exec)。
	Decompile func(ctx context.Context, srs, out string) error
}

// Expand 把计划展开成最终名单(上游 expandDnsForward)。plan.mode 不是 domains、或没有要展开的规则集,
// 原样返回(expand / expanded / superset 清空)。任何一份规则集展不开 → 整个计划降成 all,原因写明。
func (e *Expander) Expand(ctx context.Context, plan system.TakeoverPlan) system.TakeoverPlan {
	if plan.Mode != "domains" || len(plan.Expand) == 0 {
		plan.Expand = []system.ExpandItem{}
		plan.Expanded = []system.ExpandedItem{}
		plan.Superset = []system.SupersetItem{}
		return plan
	}
	domains := newStringSet()
	for _, d := range plan.Domains {
		domains.add(d)
	}
	expanded := []system.ExpandedItem{}
	superset := []system.SupersetItem{}
	seen := map[string]bool{}
	for _, item := range plan.Expand {
		if seen[item.Tag] {
			continue
		}
		seen[item.Tag] = true
		doc, errMsg := e.decode(ctx, item.Tag)
		if errMsg != "" {
			return system.TakeoverPlan{
				Mode: "all", Domains: []string{}, Expand: []system.ExpandItem{},
				Expanded: expanded, Superset: superset,
				Reason: item.Owner + "的规则集「" + item.Tag + "」" + errMsg + ",dnsmasq 名单展不开",
			}
		}
		r := RuleSetToForwardEntries(doc)
		if r.Unsupported != "" {
			return system.TakeoverPlan{
				Mode: "all", Domains: []string{}, Expand: []system.ExpandItem{},
				Expanded: expanded, Superset: superset,
				Reason: item.Owner + "的规则集「" + item.Tag + "」" + r.Unsupported + ",dnsmasq 展不开",
			}
		}
		for _, entry := range r.Entries {
			domains.add(entry)
		}
		for _, s := range r.Superset {
			superset = append(superset, system.SupersetItem{Tag: item.Tag, Regex: s.Regex, Suffix: s.Suffix})
		}
		expanded = append(expanded, system.ExpandedItem{Tag: item.Tag, Count: len(r.Entries)})
	}
	return system.TakeoverPlan{
		Mode: "domains", Domains: domains.values(), Expand: []system.ExpandItem{},
		Expanded: expanded, Superset: superset, Reason: "",
	}
}

// decode 解码一份 .srs;失败返回给用户看的原因(上游 decodeRuleSetJson 的 error 字段)。
func (e *Expander) decode(ctx context.Context, tag string) (any, string) {
	srs, err := e.RuleSetPath(tag)
	if err != nil {
		return nil, "本地没有这份规则集文件"
	}
	if _, err := os.Stat(srs); err != nil {
		return nil, "本地没有这份规则集文件"
	}
	tmpDir := filepath.Join(e.DataDir, "tmp")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return nil, "解码失败:建临时目录失败"
	}
	jsonPath := filepath.Join(tmpDir, tag+".dns-forward.json")
	defer os.Remove(jsonPath) // 临时文件,删不掉不影响
	if e.Decompile == nil {
		return nil, "解码失败:没有可用的规则集解码器"
	}
	if err := e.Decompile(ctx, srs, jsonPath); err != nil {
		return nil, "解码失败:" + err.Error()
	}
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, "解码结果读不出来:" + err.Error()
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, "解码结果读不出来:" + err.Error()
	}
	return doc, ""
}

// SingBoxDecompiler 用 sing-box 可执行文件把 .srs 还原成源文件 JSON
// (上游 decodeRuleSetJson 里的 exec)。失败时把内核原话带上(上游:解码失败:<stderr>,没有就 exit <code>)。
func SingBoxDecompiler(exe string) func(ctx context.Context, srs, out string) error {
	return func(ctx context.Context, srs, out string) error {
		ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, "rule-set", "decompile", "--output", out, srs)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		cmd.WaitDelay = 2 * time.Second
		if err := cmd.Run(); err != nil {
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				return errors.New(msg)
			}
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return fmt.Errorf("exit %d", ee.ExitCode())
			}
			return err
		}
		return nil
	}
}

// ForwardConfText 是 dnsmasq 转发文件的正文:一行一条,`*.x` 的写法照搬
// (dnsmasq 用同样的记法表示只匹配子域)。system.DNSTakeover 写文件时用的是它自己那一份,
// 这里只给展开层的单测与将来的调用方用,两者的口径必须一致。
func ForwardConfText(domains []string, upstream string) string {
	seen := map[string]bool{}
	list := make([]string, 0, len(domains))
	for _, d := range domains {
		if !seen[d] {
			seen[d] = true
			list = append(list, d)
		}
	}
	sort.Strings(list)
	lines := []string{"# Open-Box:走代理的域名交给内核解析（" + upstream + "）,其余由路由器原有上游解析。由 Open-Box 生成,勿手改"}
	for _, d := range list {
		lines = append(lines, "server=/"+d+"/"+upstream)
	}
	return strings.Join(lines, "\n") + "\n"
}

// ---- 小工具 ----

// stringSet 保插入顺序的去重集合(上游用 Set,展开后的名单顺序按第一次出现)。
type stringSet struct {
	seen map[string]bool
	list []string
}

func newStringSet() *stringSet { return &stringSet{seen: map[string]bool{}} }

func (s *stringSet) add(v string) {
	if s.seen[v] {
		return
	}
	s.seen[v] = true
	s.list = append(s.list, v)
}

func (s *stringSet) values() []string { return s.list }

// jsTruthy 对应上游的 `rule.rules || rule.invert` 这种真值判断(空数组在 JS 里也是真)。
func jsTruthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != ""
	}
	return true
}

// listOf 对应上游的 list:数组原样,单值包成一项,undefined / null 是空。
func listOf(v any) []any {
	switch x := v.(type) {
	case nil:
		return nil
	case []any:
		return x
	default:
		return []any{v}
	}
}

func ruleList(doc any, key string) ([]any, bool) {
	m, ok := doc.(map[string]any)
	if !ok {
		return nil, false
	}
	v, ok := m[key]
	if !ok {
		return nil, false
	}
	return listOf(v), true
}
