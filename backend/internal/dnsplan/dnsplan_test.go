package dnsplan

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// 逐条对照上游 system/dns-forward.test.mjs 的断言(第四轮 T1 / U1)。

func TestRegexForwardSuffixesOnlyProvesCoverage(t *testing.T) {
	cases := []struct {
		re   string
		want []string
	}{
		// 复审的两个漏转发用例:分支两边都要;`.*example\.com$` 也匹配 notexample.com,dnsmasq 按标签盖不住 → 不转
		{`^foo\.com$|^bar\.net$`, []string{"foo.com", "bar.net"}},
		{`^.*example\.com$`, nil},
		// 真实规则集里的形状
		{`^chatgpt-async-webps-prod-\S+-\d+\.webpubsub\.azure\.com$`, []string{"webpubsub.azure.com"}},
		{`^r+[0-9]+(---|\.)sn-(2x3|ni5|j5o)\w{5}\.googlevideo\.com$`, []string{"googlevideo.com"}},
		{`(^|\.)dualstack\.ichnaea-web-.+\.amazonaws\.com$`, []string{"amazonaws.com"}},
		// 末尾分组 / 可选子表达式:按每个选项分叉
		{`^.*\.example\.(com|net)$`, []string{"example.com", "example.net"}},
		{`^(?:www\.)?example\.com$`, []string{"www.example.com", "example.com"}},
		{`^a(b|c\.)d\.com$`, []string{"abd.com", "ac.d.com"}},
		// 转义字面
		{`^foo\-bar\.com$`, []string{"foo-bar.com"}},
		// 没锚定结尾 / 量词作用在尾巴上 / 只剩 TLD / 开头没锚又不带点 → 证明不了
		{`^ads?\.example\.com`, nil},
		{`^api\.example\.com+$`, nil},
		{`^[a-z]+\.com$`, nil},
		{`example\.com$`, nil},
		// 一个分支转不了,整条都不转(不能只转能转的那半)
		{`^foo\.com$|^.*bar\.net$`, nil},
		// 嵌套分组、命名组 / 标志、反向引用:不解析,一律不支持
		{`^((a|b)\.)?example\.com$`, nil},
		{`(?i)^example\.com$`, nil},
	}
	for _, c := range cases {
		got := RegexForwardSuffixes(c.re)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("RegexForwardSuffixes(%q) = %v,上游期望 %v", c.re, got, c.want)
		}
	}
	// 旧接口保留:单后缀行为不变
	if got := RegexLiteralSuffix(`^r+[0-9]+\.googlevideo\.com$`); got != "googlevideo.com" {
		t.Errorf("RegexLiteralSuffix = %q", got)
	}
	if got := RegexLiteralSuffix(`^[a-z]+\.com$`); got != "" {
		t.Errorf("RegexLiteralSuffix 应为空,得到 %q", got)
	}
}

func TestRuleSetToForwardEntries(t *testing.T) {
	r := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{
		"domain":        []any{"yt3.googleusercontent.com"},
		"domain_suffix": []any{"youtube.com", ".ggpht.com", "youtube"},
		"domain_regex":  []any{`^r+[0-9]+\.googlevideo\.com$`},
	}}})
	if r.Unsupported != "" {
		t.Fatalf("不该不支持:%s", r.Unsupported)
	}
	want := []string{"*.ggpht.com", "googlevideo.com", "youtube", "youtube.com", "yt3.googleusercontent.com"}
	got := append([]string{}, r.Entries...)
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("entries = %v,上游期望 %v", got, want)
	}
	wantSup := []system.SupersetItem{{Regex: `^r+[0-9]+\.googlevideo\.com$`, Suffix: "googlevideo.com"}}
	if !reflect.DeepEqual(r.Superset, wantSup) {
		t.Errorf("superset = %v,上游期望 %v", r.Superset, wantSup)
	}
	// 单条目内核会写成裸字符串而不是数组
	if e := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"domain_suffix": "a.com"}}}); !reflect.DeepEqual(e.Entries, []string{"a.com"}) {
		t.Errorf("单条目 entries = %v", e.Entries)
	}
	if u := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"domain_keyword": []any{"1drv", "onedrive"}}}}).Unsupported; !strings.Contains(u, "关键词") {
		t.Errorf("关键词应不支持:%q", u)
	}
	if u := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"type": "logical", "mode": "and", "rules": []any{}}}}).Unsupported; !strings.Contains(u, "逻辑") {
		t.Errorf("逻辑规则应不支持:%q", u)
	}
	if u := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"domain_suffix": []any{"a.com"}, "invert": true}}}).Unsupported; !strings.Contains(u, "取反") {
		t.Errorf("取反应不支持:%q", u)
	}
	if u := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"domain_regex": []any{`^.*example\.com$`}}}}).Unsupported; !strings.Contains(u, "正则") {
		t.Errorf("证明不了的正则应不支持:%q", u)
	}
	// 分支:两边都进名单,超集记录逐条
	branch := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"domain_regex": []any{`^foo\.com$|^bar\.net$`}}}})
	gotBranch := append([]string{}, branch.Entries...)
	sort.Strings(gotBranch)
	if !reflect.DeepEqual(gotBranch, []string{"bar.net", "foo.com"}) || len(branch.Superset) != 2 {
		t.Errorf("分支 entries = %v superset = %v", gotBranch, branch.Superset)
	}
	// IP 条件解析阶段用不上,忽略
	if e := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"ip_cidr": []any{"1.0.0.0/8"}, "domain_suffix": []any{"a.com"}}}}); !reflect.DeepEqual(e.Entries, []string{"a.com"}) {
		t.Errorf("IP 条件应被忽略:%v", e.Entries)
	}
}

// newExpander 造一个「.srs 存在、decompile 写出给定 JSON」的展开器。
func newExpander(t *testing.T, docs map[string]any) *Expander {
	t.Helper()
	dir := t.TempDir()
	dataDir := filepath.Join(dir, "data")
	geoDir := filepath.Join(dir, "geo")
	if err := os.MkdirAll(geoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for tag := range docs {
		if err := os.WriteFile(filepath.Join(geoDir, tag+".srs"), []byte("srs"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &Expander{
		SingBox: "sing-box",
		DataDir: dataDir,
		RuleSetPath: func(tag string) (string, error) {
			return filepath.Join(geoDir, tag+".srs"), nil
		},
		Decompile: func(_ context.Context, _ string, out string) error {
			tag := strings.TrimSuffix(filepath.Base(out), ".dns-forward.json")
			doc, ok := docs[tag]
			if !ok {
				return os.ErrNotExist
			}
			raw, err := json.Marshal(doc)
			if err != nil {
				return err
			}
			return os.WriteFile(out, raw, 0o644)
		},
	}
}

func TestExpandDnsForward(t *testing.T) {
	plan := system.TakeoverPlan{
		Mode: "domains", Domains: []string{"api.example.com"}, Reason: "",
		Expand: []system.ExpandItem{
			{Tag: "geosite-youtube", Owner: "站点集「Youtube」"},
			{Tag: "geosite-category-ai-!cn", Owner: "站点集「AI」"},
		},
	}
	e := newExpander(t, map[string]any{
		"geosite-youtube": map[string]any{"rules": []any{map[string]any{"domain_suffix": []any{"youtube.com", "googlevideo.com"}}}},
		"geosite-category-ai-!cn": map[string]any{"rules": []any{map[string]any{
			"domain_suffix": []any{"openai.com"},
			"domain_regex":  []any{`^chatgpt-\S+\.webpubsub\.azure\.com$`},
		}}},
	})
	r := e.Expand(context.Background(), plan)
	if r.Mode != "domains" {
		t.Fatalf("mode = %s(%s)", r.Mode, r.Reason)
	}
	got := append([]string{}, r.Domains...)
	sort.Strings(got)
	want := []string{"api.example.com", "googlevideo.com", "openai.com", "webpubsub.azure.com", "youtube.com"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("domains = %v,上游期望 %v", got, want)
	}
	wantExpanded := []system.ExpandedItem{{Tag: "geosite-youtube", Count: 2}, {Tag: "geosite-category-ai-!cn", Count: 2}}
	if !reflect.DeepEqual(r.Expanded, wantExpanded) {
		t.Errorf("expanded = %v", r.Expanded)
	}
	wantSup := []system.SupersetItem{{Tag: "geosite-category-ai-!cn", Regex: `^chatgpt-\S+\.webpubsub\.azure\.com$`, Suffix: "webpubsub.azure.com"}}
	if !reflect.DeepEqual(r.Superset, wantSup) {
		t.Errorf("superset = %v", r.Superset)
	}
	if len(r.Expand) != 0 {
		t.Errorf("展开后 expand 应清空:%v", r.Expand)
	}

	// 关键词:整份降成 all,并说明是谁
	kw := newExpander(t, map[string]any{
		"geosite-microsoft": map[string]any{"rules": []any{map[string]any{"domain_keyword": []any{"onedrive"}}}},
	})
	got2 := kw.Expand(context.Background(), system.TakeoverPlan{
		Mode: "domains", Domains: []string{},
		Expand: []system.ExpandItem{{Tag: "geosite-microsoft", Owner: "站点集「微软」"}},
	})
	if got2.Mode != "all" || !strings.Contains(got2.Reason, "站点集「微软」的规则集「geosite-microsoft」含域名关键词") {
		t.Errorf("关键词应降级 all:%s / %s", got2.Mode, got2.Reason)
	}

	// 文件缺失
	missing := newExpander(t, nil)
	got3 := missing.Expand(context.Background(), system.TakeoverPlan{
		Mode: "domains", Domains: []string{},
		Expand: []system.ExpandItem{{Tag: "geosite-x", Owner: "站点集「X」"}},
	})
	if got3.Mode != "all" || !strings.Contains(got3.Reason, "本地没有这份规则集文件") {
		t.Errorf("缺失应降级 all:%s / %s", got3.Mode, got3.Reason)
	}

	// 不是 domains / 没有要展开的:原样
	if got := e.Expand(context.Background(), system.TakeoverPlan{Mode: "all", Domains: []string{}, Reason: "x"}); got.Mode != "all" || got.Reason != "x" {
		t.Errorf("all 应原样:%+v", got)
	}
	if got := e.Expand(context.Background(), system.TakeoverPlan{Mode: "none", Domains: []string{}}); got.Mode != "none" {
		t.Errorf("none 应原样:%+v", got)
	}
}

func TestForwardConfText(t *testing.T) {
	want := "# Open-Box:走代理的域名交给内核解析（127.0.0.1#7853）,其余由路由器原有上游解析。由 Open-Box 生成,勿手改\n" +
		"server=/*.ggpht.com/127.0.0.1#7853\nserver=/youtube.com/127.0.0.1#7853\n"
	if got := ForwardConfText([]string{"youtube.com", "*.ggpht.com", "youtube.com"}, "127.0.0.1#7853"); got != want {
		t.Errorf("forwardConfText =\n%q\n上游期望\n%q", got, want)
	}
}

func TestRegexBudgets(t *testing.T) {
	// 复审 U1 的输入:22 个独立二选一分组,理论 2^22 条尾巴;尾巴 ".example.com" 已到标签边界 → 直接得超集,不枚举
	heavy := "^" + strings.Repeat("(a|b)", 22) + `\.example\.com$`
	if got := RegexForwardSuffixes(heavy); !reflect.DeepEqual(got, []string{"example.com"}) {
		t.Errorf("heavy = %v,上游期望 [example.com]", got)
	}
	// 没有边界可停的组合:算到要分叉的条数超预算就终止
	unbounded := "^" + strings.Repeat("(a|b)", 22) + `x\.example\.com$`
	if d := RegexForwardSuffixesDetail(unbounded); d.Suffixes != nil || d.Reason != "budget" {
		t.Errorf("unbounded = %+v,上游期望 {nil, budget}", d)
	}
	// 预算内的组合照常展开(3 组 × 2 = 8 条,可选分组 ×2 = 8 条)
	small := `^(a|b)(c|d)(e|f)x\.example\.com$`
	if got := RegexForwardSuffixesDetail(small).Suffixes; len(got) != 8 {
		t.Errorf("small 应有 8 条,得到 %d", len(got))
	}
	optional := `^(?:www\.)?(a|b)(c|d)x\.example\.com$`
	if got := RegexForwardSuffixesDetail(optional).Suffixes; len(got) != 8 {
		t.Errorf("optional 应有 8 条,得到 %d", len(got))
	}
	// 重复分支不重复计条目
	if got := RegexForwardSuffixes(`^(a|a)x\.example\.com$`); !reflect.DeepEqual(got, []string{"ax.example.com"}) {
		t.Errorf("重复分支 = %v", got)
	}
	// 规则集:超预算的正则整份降级,原因说明是预算;多条正则累计超过上限也降级
	if u := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"domain_regex": []any{unbounded}}}}).Unsupported; !strings.Contains(u, "超过预算") {
		t.Errorf("应报预算:%q", u)
	}
	n := (RulesetRegexEntryBudget+7)/8 + 1
	many := make([]any, 0, n)
	for i := 0; i < n; i++ {
		many = append(many, `^(a|b)(c|d)(e|f)x`+itoa(i)+`\.example\.com$`)
	}
	if u := RuleSetToForwardEntries(map[string]any{"rules": []any{map[string]any{"domain_regex": many}}}).Unsupported; !strings.Contains(u, "累计超过预算") {
		t.Errorf("应报累计预算:%q", u)
	}
	if RegexTailBudgetTails > 256 {
		t.Errorf("预算不应超过 256")
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}

func TestFilterForwardPlan(t *testing.T) {
	plan := system.TakeoverPlan{Mode: "domains", Domains: []string{"a.com"}}
	if got := Filter(map[string]any{}, plan); got.Mode != "domains" {
		t.Errorf("没开过滤应原样:%+v", got)
	}
	got := Filter(map[string]any{"dns": map[string]any{"filter": map[string]any{"enabled": true}}}, plan)
	if got.Mode != "all" || !strings.Contains(got.Reason, "域名过滤已开启") || len(got.Domains) != 0 {
		t.Errorf("开了过滤应一律 all:%+v", got)
	}
}
