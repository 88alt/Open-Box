// Package fakeipfilter 解析、校验「不进 FakeIP 的域名」(档案 dns.fakeIpFilter)里的条目。
//
// 三种模式(与 OpenClash 的 Fake-IP-Filter-Mode 对齐),由档案里的 mode 字段决定:
//
//	rule      —「类型,值,动作」三段式,每行自带 fake-ip / real-ip,可以混写、顺序有意义。
//	            这是默认值,也是 Open-Box 自动条目唯一装得下的模式。
//	blacklist — 只写域名,支持 mihomo 的域名通配写法(+.x / *.x / .x / x)。命中 → 不返回 fake-ip。
//	whitelist — 同上,但方向相反:命中 → 返回 fake-ip,其余不返回。
//
// 注意 blacklist / whitelist 只表达一个方向,也不能逐行指定动作;要混写就用 rule。
// 三者的语法互不通用:rule 写法放进 blacklist 会被内核当普通域名(多字段直接报错或不生效),
// 反之亦然,所以保存时必须按各自的语法校验,不能混着收。
package fakeipfilter

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	// MaxLines 是条目(含注释、空行)的上限。rule 模式是线性匹配,再多没有意义,界面也难维护。
	MaxLines = 500
	// MaxLineBytes 是单行的上限。
	MaxLineBytes = 256

	ActionFakeIP = "fake-ip"
	ActionRealIP = "real-ip"

	TypeDomain        = "DOMAIN"
	TypeDomainSuffix  = "DOMAIN-SUFFIX"
	TypeDomainKeyword = "DOMAIN-KEYWORD"
	TypeDomainRegex   = "DOMAIN-REGEX"
	// DOMAIN-WILDCARD:glob 匹配(* 匹配零或多个字符、可跨点,? 匹配一个字符)。
	// 这是把 blacklist 语法里的 *.x / time.*.com 转到 rule 模式时唯一能保住通配语义的类型。
	TypeDomainWildcard = "DOMAIN-WILDCARD"
	// GEOSITE:引用 geosite 分类。能否用取决于随包数据,渲染时按「未注册则跳过并警告」处理。
	TypeGeosite = "GEOSITE"
	TypeRuleSet = "RULE-SET"

	// ModeRule 是逐行带动作的规则模式(默认)。
	ModeRule = "rule"
	// ModeBlacklist 是「名单内不返回 fake-ip」的兼容模式。
	ModeBlacklist = "blacklist"
	// ModeWhitelist 是「只有名单内返回 fake-ip」的兼容模式。
	ModeWhitelist = "whitelist"
)

// NormalizeMode 把界面上传上来的 mode 规整成三个合法值之一;空值按 rule(档案是新建的、或老档案没这个字段)。
func NormalizeMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ModeBlacklist:
		return ModeBlacklist
	case ModeWhitelist:
		return ModeWhitelist
	default:
		return ModeRule
	}
}

// ModeOf 取档案里 dns.fakeIpFilter.mode(缺省 rule)。
func ModeOf(fakeIPFilter map[string]any) string {
	if fakeIPFilter == nil {
		return ModeRule
	}
	s, _ := fakeIPFilter["mode"].(string)
	return NormalizeMode(s)
}

// Entry 是一条通过校验的规则(类型大写、动作小写、域名类的值已转小写)。
// blacklist / whitelist 模式下 Action 是空的,渲染时不写动作。
type Entry struct {
	Line   int // 在用户输入里的行号(从 1 起),给提示用
	Type   string
	Value  string
	Action string
}

// String 返回写进 fake-ip-filter 的那一行。
func (e Entry) String() string {
	if e.Action == "" {
		return e.Type + "," + e.Value
	}
	return e.Type + "," + e.Value + "," + e.Action
}

// Marker 返回 blacklist / whitelist 模式下的「域名通配」原始写法(mihomo 语法:+.x / *.x / x)。
// 这种写法不能拆成「类型,值」,渲染时按原样写回。
type Marker struct {
	Line int
	Raw  string
}

func (m Marker) String() string { return m.Raw }

// Issue 是定位到某一行的问题或提示。
type Issue struct {
	Line    int
	Message string
}

func (i Issue) String() string { return fmt.Sprintf("第 %d 行:%s", i.Line, i.Message) }

// Result 是 Parse 的结果。
type Result struct {
	Mode       string
	Entries    []Entry  // rule 模式:去重后的有效条目,保持用户的行序
	Markers    []Marker // blacklist / whitelist 模式:域名通配写法,保持行序
	Errors     []Issue  // 写错的行:有任何一条就不该保存
	Duplicates []Issue  // 与更早的行重复、已去掉的行(只是提示)
}

// Lines 返回最终要写进 fake-ip-filter 的行(不含收尾的 MATCH),保持用户顺序。
func (r Result) Lines() []string {
	out := make([]string, 0, len(r.Entries)+len(r.Markers))
	if r.Mode == ModeRule {
		for _, e := range r.Entries {
			out = append(out, e.String())
		}
		return out
	}
	for _, m := range r.Markers {
		out = append(out, m.String())
	}
	return out
}

var ruleSetTagRe = regexp.MustCompile(`^[A-Za-z0-9._!@-]+$`)

// domainMarkerRe 是 blacklist / whitelist 模式下允许的域名写法:
//
//	x.com       精确域名(内核按 trie 解释,等于「x.com 及其子域」)
//	+.x.com     含自身与所有子域
//	.x.com      所有子域(不含自身)
//	*.x.com     Clash 语义:只匹配一级子域
//	time.*.com  中间通配
//	*.stun.*.*  混合通配
//
// 只收「像域名」的写法:必须含字母数字,不能有空白与逗号(含逗号就是想写 rule 语法)。
// 空格一律不收:「Mijia Cloud」这类带空格的名字不是域名,应写成 Mijia.Cloud。
var domainMarkerRe = regexp.MustCompile(`^[A-Za-z0-9_*+.\-]+$`)

// Parse 按 mode 解析并校验用户输入的每一行。lines 是文本框按行切开的结果。
// 它不检查 RULE-SET 是否已注册(那取决于本次装配用到的规则集,渲染时才知道)。
func Parse(mode string, lines []string) Result {
	res := Result{Mode: NormalizeMode(mode)}
	if len(lines) > MaxLines {
		res.Errors = append(res.Errors, Issue{Line: MaxLines + 1, Message: fmt.Sprintf("最多 %d 行(含注释与空行)", MaxLines)})
		lines = lines[:MaxLines]
	}
	if res.Mode == ModeRule {
		res.parseRule(lines)
	} else {
		res.parseDomainMarkers(lines)
	}
	return res
}

func (res *Result) parseRule(lines []string) {
	first := map[string]int{} // 类型+值 → 第一次出现的行号
	for i, raw := range lines {
		lineNo := i + 1
		if len(raw) > MaxLineBytes {
			res.Errors = append(res.Errors, Issue{Line: lineNo, Message: fmt.Sprintf("单行最多 %d 字节", MaxLineBytes)})
			continue
		}
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		e, err := parseLine(line)
		if err != nil {
			res.Errors = append(res.Errors, Issue{Line: lineNo, Message: err.Error()})
			continue
		}
		e.Line = lineNo
		// 去重按「类型+值」:rule 模式先到先得,同一个目标后面再写一行(哪怕动作不同)永远排不上。
		key := e.Type + "\x00" + e.Value
		if at, dup := first[key]; dup {
			res.Duplicates = append(res.Duplicates, Issue{Line: lineNo, Message: fmt.Sprintf("与第 %d 行重复,已去重(保留第 %d 行)", at, at)})
			continue
		}
		first[key] = lineNo
		res.Entries = append(res.Entries, e)
	}
}

// parseDomainMarkers 处理 blacklist / whitelist:每行就是一个域名写法,不带动作。
// 这里刻意不接受 rule 写法——含逗号的行直接报错并提示改用「规则模式」,
// 免得用户以为写了动作会生效(blacklist 下内核会把整串当域名,静默不命中)。
func (res *Result) parseDomainMarkers(lines []string) {
	seen := map[string]int{}
	for i, raw := range lines {
		lineNo := i + 1
		if len(raw) > MaxLineBytes {
			res.Errors = append(res.Errors, Issue{Line: lineNo, Message: fmt.Sprintf("单行最多 %d 字节", MaxLineBytes)})
			continue
		}
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, ",") {
			res.Errors = append(res.Errors, Issue{Line: lineNo, Message: "这一行像是「类型,值,动作」的规则写法;当前是域名名单模式,改成「规则模式」才能写动作"})
			continue
		}
		if strings.ContainsAny(line, " \t") {
			res.Errors = append(res.Errors, Issue{Line: lineNo, Message: "域名中不能含空格,请用 . 连接(如 Mijia Cloud 应写成 Mijia.Cloud)"})
			continue
		}
		if !domainMarkerRe.MatchString(line) {
			res.Errors = append(res.Errors, Issue{Line: lineNo, Message: "域名只能含字母、数字、_ - . 和通配符 * +"})
			continue
		}
		lower := strings.ToLower(line)
		// 裸 * 在集合模式单独放行:内核域名树里 * 只占一个标签,所以它只命中不带点的
		// 单标签主机名(nas / router / localhost),正是 OpenClash 官方名单那一行的用途。
		// 它和 rule 模式的 DOMAIN-WILDCARD,* 完全不是一回事:后者是 glob、* 可跨点,
		// 会匹配所有域名(validateWildcard 那边继续拒绝)。`*.*` / `+.*` 这类仍然拒绝。
		if lower != "*" && !hasDomainChar(lower) {
			res.Errors = append(res.Errors, Issue{Line: lineNo, Message: "至少要有一个字母或数字"})
			continue
		}
		if at, dup := seen[lower]; dup {
			res.Duplicates = append(res.Duplicates, Issue{Line: lineNo, Message: fmt.Sprintf("与第 %d 行重复,已去重(保留第 %d 行)", at, at)})
			continue
		}
		seen[lower] = lineNo
		res.Markers = append(res.Markers, Marker{Line: lineNo, Raw: lower})
	}
}

// hasDomainChar 判断去掉通配符后还剩不剩字母数字。
func hasDomainChar(s string) bool {
	return strings.TrimSpace(strings.NewReplacer("+", "", "*", "", ".", "", "-", "", "_", "").Replace(s)) != ""
}

func parseLine(line string) (Entry, error) {
	first := strings.Index(line, ",")
	last := strings.LastIndex(line, ",")
	if first < 0 || first == last {
		return Entry{}, fmt.Errorf("格式应为「类型,值,动作」,例如 DOMAIN-SUFFIX,example.com,real-ip")
	}
	typ := strings.ToUpper(strings.TrimSpace(line[:first]))
	value := strings.TrimSpace(line[first+1 : last])
	action := strings.ToLower(strings.TrimSpace(line[last+1:]))

	switch action {
	case ActionFakeIP, ActionRealIP:
	default:
		return Entry{}, fmt.Errorf("动作只能是 fake-ip 或 real-ip,不能是 %q", strings.TrimSpace(line[last+1:]))
	}
	if value == "" {
		return Entry{}, fmt.Errorf("值不能为空")
	}

	switch typ {
	case TypeDomain, TypeDomainSuffix:
		host, err := normalizeHost(value)
		if err != nil {
			return Entry{}, err
		}
		return Entry{Type: typ, Value: host, Action: action}, nil
	case TypeDomainKeyword:
		if strings.ContainsAny(value, ", \t") {
			return Entry{}, fmt.Errorf("关键字不能含逗号或空白")
		}
		return Entry{Type: typ, Value: strings.ToLower(value), Action: action}, nil
	case TypeDomainRegex:
		// 值里的逗号是正则的一部分;正则大小写敏感,不转小写。
		if _, err := regexp.Compile(value); err != nil {
			return Entry{}, fmt.Errorf("正则无法编译: %v", err)
		}
		return Entry{Type: typ, Value: value, Action: action}, nil
	case TypeRuleSet:
		if !ruleSetTagRe.MatchString(value) || strings.Contains(value, "..") {
			return Entry{}, fmt.Errorf("规则集名只能含字母、数字和 ._!@-")
		}
		return Entry{Type: typ, Value: value, Action: action}, nil
	case "MATCH":
		return Entry{}, fmt.Errorf("不能写 MATCH(收尾的 MATCH 由系统生成)")
	case TypeDomainWildcard:
		// glob 语义:* 匹配零或多个字符(可跨点),? 匹配一个字符。
		// 值原样保留——改写成别的类型会改变匹配范围。
		if err := validateWildcard(value); err != nil {
			return Entry{}, err
		}
		return Entry{Type: typ, Value: strings.ToLower(value), Action: action}, nil
	case TypeGeosite:
		// 不收 GEOSITE:mihomo 的 GEOSITE 规则读的是它自己的 geosite.dat,
		// 而 Open-Box 随包的是 .srs 规则集(命名 geosite-<分类>),两套数据不通用。
		// 找不到 geosite.dat 时内核会直接起不来,所以这里拒绝,让用户改写成 RULE-SET。
		return Entry{}, fmt.Errorf("不支持 GEOSITE(内核读的是 geosite.dat,本仓库随包的是 .srs 规则集);请改用 RULE-SET,geosite-%s", value)
	case "":
		return Entry{}, fmt.Errorf("类型不能为空")
	}
	if strings.HasPrefix(typ, "IP-") || strings.HasPrefix(typ, "SRC-IP") || typ == "GEOIP" {
		return Entry{}, fmt.Errorf("不支持 IP 类规则(%s),fake-ip-filter 只匹配域名", typ)
	}
	return Entry{}, fmt.Errorf("不支持的类型 %q;可用:DOMAIN / DOMAIN-SUFFIX / DOMAIN-KEYWORD / DOMAIN-REGEX / DOMAIN-WILDCARD / RULE-SET", typ)
}

// normalizeHost:去空白、转小写、去末尾的点;标签只认字母数字和 _ -(不能以 - 开头 / 结尾)。
// 通配写法(*.x、+.x、.x)在 rule 模式里含义不同,一律不收,免得悄悄改变语义:
// 要匹配 x 及其所有子域请写 DOMAIN-SUFFIX,x。
func normalizeHost(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimRight(s, ".")
	if s == "" || len(s) > 253 {
		return "", fmt.Errorf("域名为空或过长")
	}
	if strings.ContainsAny(s, "*+") || strings.HasPrefix(s, ".") {
		return "", fmt.Errorf("域名里不要写 *、+. 或开头的点;要匹配 x 及所有子域请用 DOMAIN-SUFFIX,x")
	}
	for _, label := range strings.Split(s, ".") {
		if !validLabel(label) {
			return "", fmt.Errorf("域名 %q 不合法", raw)
		}
	}
	return s, nil
}

func validLabel(label string) bool {
	if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for i := 0; i < len(label); i++ {
		c := label[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

// validateWildcard 校验 DOMAIN-WILDCARD 的值:至少要有一个非通配字符,不能有空白或逗号。
func validateWildcard(value string) error {
	if strings.ContainsAny(value, " ,	") {
		return fmt.Errorf("值不能含逗号或空白")
	}
	if strings.TrimSpace(strings.NewReplacer("*", "", "?", "").Replace(value)) == "" {
		return fmt.Errorf("值不能只有通配符")
	}
	return nil
}

// ---- 按模式分开存的名单(entriesByMode)----
//
// 三种模式的输入语法互不相同:集合模式是「一行一个域名」,规则模式是「类型,值,动作」。
// 同一份内容在另一种模式下必然整片报错(把 180 行域名丢进 rule 校验会得到 180 条错误),
// 所以每种模式各存各的名单,切模式时互不影响。
//
// 档案结构(dns.fakeIpFilter):
//
//	enabled   总开关
//	mode      当前模式
//	entries   旧版的单一名单。**仅用于迁移**:新写入一律走 entriesByMode,
//	          读到它时按「当时的 mode」搬进 entriesByMode 对应那格,然后不再使用。
//	entriesByMode  { "blacklist": [...], "whitelist": [...], "rule": [...] }
//
// 之所以保留 entries 的读路径:老档案里只有这一份,直接忽略会让用户以为名单丢了。

// EntriesKey 是 entriesByMode 在档案里的键名。
const EntriesKey = "entriesByMode"

// EntriesFor 取某个模式自己的名单。
// 优先读 entriesByMode[mode];没有再回落到旧的 entries(仅当 mode 与档案里的当前模式一致时,
// 那份旧名单本来就是这个模式在用的),其余情况返回空。
func EntriesFor(fakeIPFilter map[string]any, mode string) []string {
	if fakeIPFilter == nil {
		return nil
	}
	mode = NormalizeMode(mode)
	if byMode, ok := fakeIPFilter[EntriesKey].(map[string]any); ok {
		// 非空才算「该模式已有名单」。默认值给的是三格空数组,若只看键存在,
		// 老档案的 entries 会被整个挡掉。
		switch list := byMode[mode].(type) {
		case []any:
			if len(list) > 0 {
				return toStrings(list)
			}
		case []string:
			if len(list) > 0 {
				return list
			}
		}
	}
	// 旧档案:只有一份 entries。它属于档案当前的 mode。
	if NormalizeMode(ModeOf(fakeIPFilter)) == mode {
		if list, ok := fakeIPFilter["entries"].([]any); ok {
			return toStrings(list)
		}
		if list, ok := fakeIPFilter["entries"].([]string); ok {
			return list
		}
	}
	return nil
}

// HasPerModeEntries 报告档案是否已经是「按模式分开存」的结构。
func HasPerModeEntries(fakeIPFilter map[string]any) bool {
	if fakeIPFilter == nil {
		return false
	}
	_, ok := fakeIPFilter[EntriesKey].(map[string]any)
	return ok
}

func toStrings(list []any) []string {
	out := make([]string, 0, len(list))
	for _, it := range list {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
