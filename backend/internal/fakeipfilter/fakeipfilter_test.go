package fakeipfilter

import (
	"fmt"
	"strings"
	"testing"
)

func lines(s string) []string { return strings.Split(s, "\n") }

func TestParseValidLines(t *testing.T) {
	res := Parse(lines(`# 注释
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
	res := Parse([]string{`DOMAIN-REGEX,^a{2,3}\.example$,real-ip`})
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
	if r := Parse([]string{`DOMAIN-REGEX,^a{2,3}$`}); len(r.Errors) != 1 {
		t.Fatalf("缺动作应报错: %v", r)
	}
	// 正则大小写敏感,不转小写。
	if r := Parse([]string{`DOMAIN-REGEX,^Ab$,fake-ip`}); r.Entries[0].Value != "^Ab$" {
		t.Fatalf("正则被改了: %q", r.Entries[0].Value)
	}
}

func TestParseRejects(t *testing.T) {
	cases := map[string]string{
		"DOMAIN,example.com":                  "格式",
		"DOMAIN,example.com,block":            "动作",
		"DOMAIN,,real-ip":                     "为空",
		"MATCH,real-ip":                       "格式",
		"MATCH,x,real-ip":                     "MATCH",
		"GEOSITE,private,real-ip":             "GEOSITE",
		"DOMAIN-WILDCARD,*.x.com,real-ip":     "DOMAIN-WILDCARD",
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
		res := Parse([]string{in})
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
	res := Parse(lines("DOMAIN,a.com,real-ip\n# x\n\nDOMAIN,b.com,nope"))
	if len(res.Errors) != 1 || res.Errors[0].Line != 4 {
		t.Fatalf("errors = %v", res.Errors)
	}
	if got := res.Errors[0].String(); !strings.HasPrefix(got, "第 4 行:") {
		t.Fatalf("String = %q", got)
	}
}

func TestParseDedupKeepsFirst(t *testing.T) {
	res := Parse(lines("DOMAIN-SUFFIX,a.com,real-ip\nDOMAIN,a.com,real-ip\nDOMAIN-SUFFIX,A.com,fake-ip"))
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
	if r := Parse([]string{long}); len(r.Errors) != 1 || !strings.Contains(r.Errors[0].Message, "字节") {
		t.Fatalf("超长行应报错: %v", r.Errors)
	}
	var many []string
	for i := 0; i < MaxLines; i++ {
		many = append(many, fmt.Sprintf("DOMAIN,h%d.com,real-ip", i))
	}
	if r := Parse(many); len(r.Errors) != 0 || len(r.Entries) != MaxLines {
		t.Fatalf("恰好 %d 行应通过: %v", MaxLines, r.Errors)
	}
	many = append(many, "DOMAIN,over.com,real-ip")
	if r := Parse(many); len(r.Errors) != 1 || r.Errors[0].Line != MaxLines+1 {
		t.Fatalf("超过上限应报错: %v", r.Errors)
	}
}

func TestParseOrderIsPreserved(t *testing.T) {
	// 用户行序不排序:rule 模式先到先得,可以混用 fake-ip 和 real-ip。
	res := Parse(lines("DOMAIN-SUFFIX,z.com,fake-ip\nDOMAIN-SUFFIX,a.com,real-ip\nDOMAIN-SUFFIX,m.com,fake-ip"))
	got := res.Entries[0].Value + res.Entries[1].Value + res.Entries[2].Value
	if got != "z.coma.comm.com" {
		t.Fatalf("顺序被改了: %s", got)
	}
}
