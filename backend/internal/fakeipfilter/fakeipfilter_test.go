package fakeipfilter

import (
	"fmt"
	"strings"
	"testing"
)

func lines(s string) []string { return strings.Split(s, "\n") }

func TestParseValidLines(t *testing.T) {
	res := Parse(ModeRule, lines(`# 注释
DOMAIN-SUFFIX,Example.COM.,real-ip

DOMAIN,www.example.com,REAL-IP
DOMAIN-KEYWORD,STUN,real-ip
RULE-SET,geosite-cn,fake-ip
  domain-suffix , a.b , fake-ip `))
	if len(res.Errors) != 0 || len(res.Duplicates) != 0 {
		t.Fatalf("不该有错误: %v / %v", res.Errors, res.Duplicates)
	}
	want := []string{
		"DOMAIN-SUFFIX,example.com,real-ip",
		"DOMAIN,www.example.com,real-ip",
		"DOMAIN-KEYWORD,stun,real-ip",
		"RULE-SET,geosite-cn,fake-ip",
		"DOMAIN-SUFFIX,a.b,fake-ip",
	}
	var got []string
	for _, e := range res.Entries {
		got = append(got, e.String())
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
	if res.Entries[0].Line != 2 || res.Entries[4].Line != 7 {
		t.Errorf("行号 = %d / %d", res.Entries[0].Line, res.Entries[4].Line)
	}
}

// DOMAIN-REGEX 的值里合法地含逗号。若按 SplitN(行, ",", 3) 切,会把值从第二个逗号处截断。
func TestParseRegexWithCommaKeepsWholeValue(t *testing.T) {
	res := Parse(ModeRule, []string{`DOMAIN-REGEX,^a{2,3}\.example$,real-ip`})
	if len(res.Errors) != 0 || len(res.Entries) != 1 {
		t.Fatalf("errors=%v entries=%v", res.Errors, res.Entries)
	}
	e := res.Entries[0]
	if e.Value != `^a{2,3}\.example$` || e.Action != ActionRealIP {
		t.Fatalf("value=%q action=%q", e.Value, e.Action)
	}
	if e.String() != `DOMAIN-REGEX,^a{2,3}\.example$,real-ip` {
		t.Fatalf("渲染 = %q", e.String())
	}
	// 缺动作时,最后一段会落进动作位,必须报错而不是悄悄通过。
	if r := Parse(ModeRule, []string{`DOMAIN-REGEX,^a{2,3}$`}); len(r.Errors) != 1 {
		t.Fatalf("缺动作应报错: %v", r)
	}
	// 正则大小写敏感,不转小写。
	if r := Parse(ModeRule, []string{`DOMAIN-REGEX,^Ab$,fake-ip`}); r.Entries[0].Value != "^Ab$" {
		t.Fatalf("正则被改了: %q", r.Entries[0].Value)
	}
}

func TestParseRejects(t *testing.T) {
	cases := map[string]string{
		"DOMAIN,example.com":       "格式",
		"DOMAIN,example.com,block": "动作",
		"DOMAIN,,real-ip":          "为空",
		"MATCH,real-ip":            "格式",
		"MATCH,x,real-ip":          "MATCH",
		// DOMAIN-WILDCARD 已放开(见 TestDomainWildcardAccepted);GEOSITE 仍拒绝,
		// 这里改成校验它们各自的非法形态。
		"GEOSITE,private,real-ip":             "GEOSITE",
		"DOMAIN-WILDCARD,***,real-ip":         "只有通配符",
		"IP-CIDR,1.1.1.0/24,real-ip":          "IP 类",
		"GEOIP,cn,real-ip":                    "IP 类",
		"FOO,x,real-ip":                       "不支持的类型",
		",x,real-ip":                          "类型不能为空",
		"DOMAIN-SUFFIX,*.example.com,real-ip": "不要写",
		"DOMAIN-SUFFIX,+.example.com,real-ip": "不要写",
		"DOMAIN-SUFFIX,.example.com,real-ip":  "不要写",
		"DOMAIN,bad host.com,real-ip":         "不合法",
		"DOMAIN,-a.com,real-ip":               "不合法",
		"DOMAIN-REGEX,(unclosed,real-ip":      "无法编译",
		"RULE-SET,../x,real-ip":               "规则集名",
		"RULE-SET,a b,real-ip":                "规则集名",
		"DOMAIN-KEYWORD,a b,real-ip":          "关键字",
	}
	for in, wantSub := range cases {
		res := Parse(ModeRule, []string{in})
		if len(res.Errors) != 1 || len(res.Entries) != 0 {
			t.Errorf("%q: errors=%v entries=%v", in, res.Errors, res.Entries)
			continue
		}
		if !strings.Contains(res.Errors[0].Message, wantSub) {
			t.Errorf("%q: 提示 %q 不含 %q", in, res.Errors[0].Message, wantSub)
		}
		if res.Errors[0].Line != 1 {
			t.Errorf("%q: 行号 = %d", in, res.Errors[0].Line)
		}
	}
}

func TestParseReportsLineNumbers(t *testing.T) {
	res := Parse(ModeRule, lines("DOMAIN,a.com,real-ip\n# x\n\nDOMAIN,b.com,nope"))
	if len(res.Errors) != 1 || res.Errors[0].Line != 4 {
		t.Fatalf("errors = %v", res.Errors)
	}
	if got := res.Errors[0].String(); !strings.HasPrefix(got, "第 4 行:") {
		t.Fatalf("String = %q", got)
	}
}

func TestParseDedupKeepsFirst(t *testing.T) {
	res := Parse(ModeRule, lines("DOMAIN-SUFFIX,a.com,real-ip\nDOMAIN,a.com,real-ip\nDOMAIN-SUFFIX,A.com,fake-ip"))
	if len(res.Entries) != 2 {
		t.Fatalf("entries = %v", res.Entries)
	}
	if res.Entries[0].String() != "DOMAIN-SUFFIX,a.com,real-ip" {
		t.Fatalf("应保留第一次出现: %v", res.Entries[0])
	}
	if len(res.Duplicates) != 1 || res.Duplicates[0].Line != 3 || !strings.Contains(res.Duplicates[0].Message, "第 1 行") {
		t.Fatalf("dups = %v", res.Duplicates)
	}
}

func TestParseLimits(t *testing.T) {
	long := "DOMAIN-KEYWORD," + strings.Repeat("a", MaxLineBytes) + ",real-ip"
	if r := Parse(ModeRule, []string{long}); len(r.Errors) != 1 || !strings.Contains(r.Errors[0].Message, "字节") {
		t.Fatalf("超长行应报错: %v", r.Errors)
	}
	var many []string
	for i := 0; i < MaxLines; i++ {
		many = append(many, fmt.Sprintf("DOMAIN,h%d.com,real-ip", i))
	}
	if r := Parse(ModeRule, many); len(r.Errors) != 0 || len(r.Entries) != MaxLines {
		t.Fatalf("恰好 %d 行应通过: %v", MaxLines, r.Errors)
	}
	many = append(many, "DOMAIN,over.com,real-ip")
	if r := Parse(ModeRule, many); len(r.Errors) != 1 || r.Errors[0].Line != MaxLines+1 {
		t.Fatalf("超过上限应报错: %v", r.Errors)
	}
}

func TestParseOrderIsPreserved(t *testing.T) {
	// 用户行序不排序:rule 模式先到先得,可以混用 fake-ip 和 real-ip。
	res := Parse(ModeRule, lines("DOMAIN-SUFFIX,z.com,fake-ip\nDOMAIN-SUFFIX,a.com,real-ip\nDOMAIN-SUFFIX,m.com,fake-ip"))
	got := res.Entries[0].Value + res.Entries[1].Value + res.Entries[2].Value
	if got != "z.coma.comm.com" {
		t.Fatalf("顺序被改了: %s", got)
	}
}

// DOMAIN-WILDCARD 现在可用:它把 blacklist 语法里的通配写法保住语义转到 rule 模式。
func TestDomainWildcardAccepted(t *testing.T) {
	for _, v := range []string{"*.lan", "time.*.com", "PDC._msDCS.*.*", "*.*.xboxlive.com", "a?c.com"} {
		res := Parse(ModeRule, []string{"DOMAIN-WILDCARD," + v + ",real-ip"})
		if len(res.Errors) > 0 {
			t.Errorf("%q 应被接受:%v", v, res.Errors)
		}
	}
}

// 只有通配符的值没有意义,要拒绝。
func TestDomainWildcardRejectsOnlyWildcards(t *testing.T) {
	res := Parse(ModeRule, []string{"DOMAIN-WILDCARD,***,real-ip"})
	if len(res.Errors) == 0 {
		t.Error("只有通配符的值应被拒绝")
	}
}

// 通配值里的逗号 / 空白要拒绝。
func TestDomainWildcardRejectsBadChars(t *testing.T) {
	for _, v := range []string{"a b.com", "a,b.com"} {
		res := Parse(ModeRule, []string{"DOMAIN-WILDCARD," + v + ",real-ip"})
		if len(res.Errors) == 0 {
			t.Errorf("%q 应被拒绝", v)
		}
	}
}

// GEOSITE 现在可用(渲染时兜底:未注册则跳过并警告)。
// GEOSITE 不收:mihomo 读它自己的 geosite.dat,而本仓库随包的是 .srs 规则集(geosite-<分类>),
// 两套数据不通用;内核找不到 geosite.dat 会直接起不来。
func TestGeositeRejected(t *testing.T) {
	res := Parse(ModeRule, []string{"GEOSITE,private,real-ip"})
	if len(res.Errors) == 0 {
		t.Fatal("GEOSITE 应被拒绝")
	}
	msg := res.Errors[0].Message
	if !strings.Contains(msg, "RULE-SET") || !strings.Contains(msg, "geosite-private") {
		t.Errorf("提示应引导改成 RULE-SET,geosite-private,实际:%v", msg)
	}
}

// ---- 三模式(blacklist / whitelist / rule)----
// 背景:维护者要求像 OpenClash 那样可选模式,默认 blacklist,可以原样粘 OpenClash 的名单
// (不转换);rule 模式保留,转换器只对 rule 模式有效。

func TestNormalizeMode(t *testing.T) {
	cases := map[string]string{
		"":          ModeRule,
		"rule":      ModeRule,
		"RULE":      ModeRule,
		" Rule ":    ModeRule,
		"blacklist": ModeBlacklist,
		"BlackList": ModeBlacklist,
		"whitelist": ModeWhitelist,
		"WHITELIST": ModeWhitelist,
		"whatever":  ModeRule,
	}
	for in, want := range cases {
		if got := NormalizeMode(in); got != want {
			t.Errorf("NormalizeMode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestModeOfDefaultsToRule(t *testing.T) {
	// 档案里没有 mode 字段(老档案)时,解析层按 rule,避免已有的 rule 条目突然校验不过。
	if got := ModeOf(nil); got != ModeRule {
		t.Errorf("ModeOf(nil) = %q, want %q", got, ModeRule)
	}
	if got := ModeOf(map[string]any{"enabled": true}); got != ModeRule {
		t.Errorf("缺 mode 应为 rule,实际 %q", got)
	}
	if got := ModeOf(map[string]any{"mode": "whitelist"}); got != ModeWhitelist {
		t.Errorf("应为 whitelist,实际 %q", got)
	}
}

// blacklist / whitelist 收的是「域名写法」:一行一个,不带动作。
// 维护者原话:输入就是没有转换的数据(OpenClash 里那种 +.x / *.x / x)。
func TestParseDomainMarkers(t *testing.T) {
	for _, mode := range []string{ModeBlacklist, ModeWhitelist} {
		res := Parse(mode, lines(`# OpenClash 默认列表
+.lan
+.local
time.*.com
*.xboxlive.com
PDC._msDCS.*.*
example.com
+ .wrong`))
		if len(res.Errors) != 1 {
			t.Fatalf("%s: 应只有「+ .wrong」报错,实际 %v", mode, res.Errors)
		}
		if res.Mode != mode {
			t.Errorf("Mode = %q, want %q", res.Mode, mode)
		}
		got := res.Lines()
		want := []string{"+.lan", "+.local", "time.*.com", "*.xboxlive.com", "pdc._msdcs.*.*", "example.com"}
		if len(got) != len(want) {
			t.Fatalf("%s: got %v want %v", mode, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: 第 %d 条 = %q, want %q", mode, i+1, got[i], want[i])
			}
		}
	}
}

// 名单模式里域名不能带空格:「Mijia Cloud」应写成 Mijia.Cloud,前者必须报错并点明原因。
func TestDomainMarkersRejectSpaces(t *testing.T) {
	for _, mode := range []string{ModeBlacklist, ModeWhitelist} {
		res := Parse(mode, lines("Mijia Cloud\nMijia.Cloud"))
		if len(res.Errors) != 1 || res.Errors[0].Line != 1 {
			t.Fatalf("%s: 应只有第 1 行报错,实际 %v", mode, res.Errors)
		}
		if !strings.Contains(res.Errors[0].Message, "空格") {
			t.Errorf("%s: 提示应点明是空格问题,实际:%v", mode, res.Errors[0].Message)
		}
		if got := res.Lines(); len(got) != 1 || got[0] != "mijia.cloud" {
			t.Errorf("%s: Mijia.Cloud 应被收下,实际 %v", mode, got)
		}
	}
}

// 裸 * 在集合模式必须放行:官方 OpenClash 名单里就有这一行,用途是让 nas / router 这类
// 单标签主机名拿真实 IP(内核域名树里 * 只占一个标签,不跨点,所以不会匹配所有域名)。
// 一行非法就整份存不进去,所以这条放行是「能不能用官方名单」的前提。
func TestBareStarInCollectionModes(t *testing.T) {
	for _, mode := range []string{ModeBlacklist, ModeWhitelist} {
		res := Parse(mode, lines("*\n*.lan\nexample.com"))
		if len(res.Errors) != 0 {
			t.Errorf("%s: 不该报错: %v", mode, res.Errors)
		}
		got := res.Lines()
		if len(got) != 3 || got[0] != "*" {
			t.Errorf("%s: 三条都要收下且顺序不变,实际 %v", mode, got)
		}
	}
}

// 只含通配符的其它写法仍然拒绝:别把 * 的放行扩大成「只含通配符都行」。
func TestWildcardOnlyStillRejected(t *testing.T) {
	for _, line := range []string{"*.*", "+.*", "+", "*."} {
		res := Parse(ModeBlacklist, lines(line))
		if len(res.Errors) != 1 {
			t.Errorf("%q 应被拒,实际 markers=%v errors=%v", line, res.Markers, res.Errors)
		}
	}
}

// 规则模式的 DOMAIN-WILDCARD,* 仍然禁止:那是 glob、* 可跨点,会匹配所有域名。
func TestBareStarRejectedInRuleMode(t *testing.T) {
	res := Parse(ModeRule, lines("DOMAIN-WILDCARD,*,real-ip"))
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0].Message, "只有通配符") {
		t.Fatalf("应报「值不能只有通配符」,实际 %v", res.Errors)
	}
}

// 名单模式绝不能收 rule 写法:否则用户以为写了动作会生效,而 blacklist 下内核会把整串当域名。
func TestDomainMarkersRejectRuleSyntax(t *testing.T) {
	res := Parse(ModeBlacklist, lines("DOMAIN-SUFFIX,ssyou.online,real-ip"))
	if len(res.Errors) != 1 {
		t.Fatalf("应报错,实际 %v", res.Errors)
	}
	if !strings.Contains(res.Errors[0].Message, "规则模式") {
		t.Errorf("提示应引导切到规则模式,实际:%v", res.Errors[0].Message)
	}
}

// 反过来:rule 模式也不该把「+.lan」当域名收下(它不是三段式)。
func TestRuleModeRejectsMarker(t *testing.T) {
	res := Parse(ModeRule, lines("+.lan"))
	if len(res.Errors) != 1 {
		t.Fatalf("rule 模式下 +.lan 应报错,实际 %v", res.Errors)
	}
}

func TestDomainMarkersDedupAndLimits(t *testing.T) {
	res := Parse(ModeBlacklist, lines("+.lan\n+.LAN\nlan"))
	if len(res.Markers) != 2 {
		t.Errorf("+.lan 与 +.LAN 应去重(大小写不敏感),lan 是另一条;实际 %d 条", len(res.Markers))
	}
	long := strings.Repeat("a", MaxLineBytes+1)
	if r := Parse(ModeBlacklist, []string{long}); len(r.Errors) != 1 || !strings.Contains(r.Errors[0].Message, "字节") {
		t.Errorf("超长行应报错,实际 %v", r.Errors)
	}
	if r := Parse(ModeBlacklist, lines("...")); len(r.Errors) != 1 {
		t.Errorf("只有符号没有字母数字应报错,实际 %v", r.Errors)
	}
}
