package routetest

import (
	"context"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/dnsdecide"
	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
	"github.com/timeflysoon/Open-Box/backend/internal/routedecide"
)

// 自研装配写的缩进式 YAML(含列表里的映射项、AND 嵌套、provider 载荷),读回翻译后做一次真实预测。
const mihomoYAML = `mixed-port: 7890
proxies:
  - name: "节点A"
    type: ss
    server: "1.2.3.4"
proxy-groups:
  - name: "国内直连"
    type: select
    proxies:
      - DIRECT
  - name: "代理"
    type: select
    proxies:
      - "节点A"
rule-providers:
  cn-domain:
    type: file
    behavior: domain
    format: yaml
    path: "./rules/cn-domain.yaml"
  cn-ip:
    type: file
    behavior: ipcidr
    format: yaml
    path: "./rules/cn-ip.yaml"
rules:
  - "DOMAIN,hc.local,DIRECT"
  - "IN-NAME,share-1,REJECT"
  - "AND,((IP-CIDR6,::/0,no-resolve),(DOMAIN-SUFFIX,v6only.test)),REJECT"
  - "AND,((NETWORK,udp),(DST-PORT,443)),REJECT"
  - "DOMAIN-SUFFIX,baidu.com,国内直连"
  - "RULE-SET,cn-domain,国内直连"
  - "RULE-SET,cn-ip,国内直连,no-resolve"
  - "MATCH,代理"
`

func mihomoFixture(t *testing.T) (dir, home string) { return mihomoFixtureWith(t, mihomoYAML) }

func mihomoFixtureWith(t *testing.T, yaml string) (dir, home string) {
	dir, home = t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mihomo.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	// config.json 故意放一份过期的 sing-box 配置:mihomo 下绝不能读它
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"route":{"final":"STALE"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	rules := filepath.Join(home, "rules")
	_ = os.MkdirAll(rules, 0o755)
	_ = os.WriteFile(filepath.Join(rules, "cn-domain.yaml"), []byte("payload:\n  - \"+.qq.com\"\n  - exact.cn\n  - '*.wild.cn'\n"), 0o600)
	_ = os.WriteFile(filepath.Join(rules, "cn-ip.yaml"), []byte("payload:\n  - 10.9.0.0/16\n"), 0o600)
	return dir, home
}

func predict(t *testing.T, dir, home string, tg routedecide.Target) *routedecide.Decision {
	t.Helper()
	cfg, err := ReadDeployedConfigFor(dir, home, func() (string, error) { return "mihomo", nil })
	if err != nil {
		t.Fatal(err)
	}
	v, err := routedecide.FromConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	sets := (&dnsdecide.FileSets{}).Bind(dnsdecide.SetDefsFromConfig(cfg))
	return routedecide.Decide(context.Background(), v, sets, tg)
}

func TestMihomoRoutePrediction(t *testing.T) {
	dir, home := mihomoFixture(t)
	// action 只在规则自己写了 action 时才给(上游 v0.1.511 的 matched 里没有这个键):mihomo 的
	// DOMAIN / RULE-SET 规则翻译过来都不带 action,只有拒绝规则才写 action:"reject"
	cases := []struct {
		name   string
		target routedecide.Target
		out    string
		action string
	}{
		{"后缀规则", routedecide.Target{Domain: "www.baidu.com"}, "国内直连", ""},
		{"精确规则", routedecide.Target{Domain: "hc.local"}, "DIRECT", ""},
		{"provider +. 后缀", routedecide.Target{Domain: "im.qq.com"}, "国内直连", ""},
		{"provider 精确", routedecide.Target{Domain: "exact.cn"}, "国内直连", ""},
		{"provider 单层通配", routedecide.Target{Domain: "a.wild.cn"}, "国内直连", ""},
		{"都没命中走 MATCH", routedecide.Target{Domain: "www.google.com"}, "代理", ""},
		{"IP 规则集", routedecide.Target{IP: netip.MustParseAddr("10.9.1.1")}, "国内直连", ""},
	}
	for _, c := range cases {
		d := predict(t, dir, home, c.target)
		if c.name == "都没命中走 MATCH" {
			if d.MatchError != "" || d.Index != nil {
				t.Errorf("%s: %+v", c.name, d)
			}
			continue
		}
		if d.MatchError != "" || d.Outbound != c.out || d.Action != c.action {
			t.Errorf("%s: %+v", c.name, d)
		}
	}
}

// mrs(二进制)规则集读不开:预测必须停在它上面报「没能检查」,不能当成没命中悄悄往下走。
func TestMihomoUnreadableSetStopsPrediction(t *testing.T) {
	y := strings.Replace(mihomoYAML, "  - \"MATCH,代理\"\n", "  - \"RULE-SET,geo-bin,国内直连\"\n  - \"GEOIP,CN,国内直连\"\n  - \"MATCH,代理\"\n", 1)
	y = strings.Replace(y, "rules:\n", "  geo-bin:\n    type: file\n    behavior: domain\n    format: mrs\n    path: \"./rules/geo.mrs\"\nrules:\n", 1)
	dir, home := mihomoFixtureWith(t, y)
	d := predict(t, dir, home, routedecide.Target{Domain: "www.google.com", DestIP: netip.MustParseAddr("8.8.8.8")})
	if d.MatchError == "" {
		t.Fatalf("应当停在 geo-bin / GEOIP 上: %+v", d)
	}
}

func TestMihomoNeverReadsStaleSingBoxConfig(t *testing.T) {
	dir, home := mihomoFixture(t)
	cfg, err := ReadDeployedConfigFor(dir, home, func() (string, error) { return "mihomo", nil })
	if err != nil {
		t.Fatal(err)
	}
	if f, _ := cfg["route"].(map[string]any)["final"].(string); f != "代理" {
		t.Fatalf("final = %q", f)
	}
	// sing-box 内核仍读 config.json,行为不变
	old, err := ReadDeployedConfigFor(dir, home, func() (string, error) { return "sing-box", nil })
	if err != nil || old["route"].(map[string]any)["final"] != "STALE" {
		t.Fatalf("%v %v", old, err)
	}
}

func TestLogicalRulesTranslate(t *testing.T) {
	dir, home := mihomoFixture(t)
	// 查询类型只能在 AND 里判:v6only.test 先撞上 IP-CIDR6 那条(缺 destIp / ipVersion),记成前提而不是直接命中
	d := predict(t, dir, home, routedecide.Target{Domain: "v6only.test"})
	if d.MatchError != "" || len(d.Assumed) == 0 {
		t.Fatalf("%+v", d)
	}
}

func TestParseYAMLShapes(t *testing.T) {
	m, err := mihomo.ParseYAML([]byte(mihomoYAML))
	if err != nil {
		t.Fatal(err)
	}
	pg := m["proxy-groups"].([]any)
	if len(pg) != 2 || pg[0].(map[string]any)["name"] != "国内直连" || pg[1].(map[string]any)["proxies"].([]any)[0] != "节点A" {
		t.Fatalf("%v", pg)
	}
	if m["mixed-port"] != float64(7890) {
		t.Fatalf("%v", m["mixed-port"])
	}
	// 上游写法:单行 JSON、与键同缩进的列表、行尾注释
	j, err := mihomo.ParseYAML([]byte(`{"rules":["MATCH,DIRECT"]}`))
	if err != nil || j["rules"].([]any)[0] != "MATCH,DIRECT" {
		t.Fatal(j, err)
	}
	y, err := mihomo.ParseYAML([]byte("rules:\n- DOMAIN,a.com,DIRECT # 注释\n- MATCH,DIRECT\nempty: []\nobj: {}\n"))
	if err != nil || len(y["rules"].([]any)) != 2 || y["rules"].([]any)[0] != "DOMAIN,a.com,DIRECT" {
		t.Fatal(y, err)
	}
	if _, err := mihomo.ParseYAML([]byte("a: &x 1\n")); err == nil {
		t.Fatal("锚点应当报错")
	}
}
