// Package fakeipfilter 解析、校验「不进 FakeIP 的域名」(档案 dns.fakeIpFilter)里用户写的 rule 模式条目。
//
// 条目就是 mihomo 官方 rule 模式 fake-ip-filter 的写法,原样写进配置,不做自动转换:
//
//	DOMAIN-SUFFIX,example.com,real-ip
//	DOMAIN-KEYWORD,stun,real-ip
//	DOMAIN-REGEX,^a{2,3}\.example$,real-ip
//	RULE-SET,my-list,real-ip
//
// 格式是「类型,值,动作」,动作只能是 fake-ip / real-ip。以 # 开头的行是注释,空行忽略。
//
// 切分规则(重要):类型取第一个逗号之前,动作取【最后一个】逗号之后,中间整体是值。
// 不能用 SplitN(行, ",", 3):DOMAIN-REGEX 的值里合法地含逗号(如 ^a{2,3}$),
// SplitN 会把正则从第二个逗号处截断,校验通过却渲染出内核看不懂的规则,内核起不来。
//
// 本包只依赖标准库,档案校验(profile)与配置渲染(mihomo)共用同一份口径。
package fakeipfilter

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	// MaxLines 是条目(含注释、空行)的上限。rule 模式是线性匹配,再多没有意义,界面也难维护。
	MaxLines = 200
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
)

// Entry 是一条通过校验的规则(类型大写、动作小写、域名类的值已转小写)。
type Entry struct {
	Line   int // 在用户输入里的行号(从 1 起),给提示用
	Type   string
	Value  string
	Action string
}

// String 返回写进 fake-ip-filter 的那一行。
func (e Entry) String() string { return e.Type + "," + e.Value + "," + e.Action }

// Issue 是定位到某一行的问题或提示。
type Issue struct {
	Line    int
	Message string
}

func (i Issue) String() string { return fmt.Sprintf("第 %d 行:%s", i.Line, i.Message) }

// Result 是 Parse 的结果。
type Result struct {
	Entries    []Entry // 去重后的有效条目,保持用户的行序
	Errors     []Issue // 写错的行:有任何一条就不该保存
	Duplicates []Issue // 与更早的行重复、已去掉的行(只是提示)
}

var ruleSetTagRe = regexp.MustCompile(`^[A-Za-z0-9._!@-]+$`)

// Parse 解析并校验用户输入的每一行。lines 是文本框按行切开的结果。
// 它不检查 RULE-SET 是否已注册(那取决于本次装配用到的规则集,渲染时才知道)。
func Parse(lines []string) Result {
	var res Result
	if len(lines) > MaxLines {
		res.Errors = append(res.Errors, Issue{Line: MaxLines + 1, Message: fmt.Sprintf("最多 %d 行(含注释与空行)", MaxLines)})
		lines = lines[:MaxLines]
	}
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
	return res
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
