package mihomo

import (
	"reflect"
	"testing"
)

// 自研写出来的 YAML(MarshalYAML)必须能被 ParseYAML 原样读回:嵌套映射、列表里的映射项、
// 首键是对象的列表项、空集合、需要加引号的标量、中文与特殊字符。
func TestParseYAMLRoundTripsMarshalYAML(t *testing.T) {
	o := NewOrdered()
	o.Set("mixed-port", 7890)
	o.Set("allow-lan", true)
	o.Set("secret", "")
	o.Set("external-controller", "127.0.0.1:9095")
	dns := NewOrdered()
	dns.Set("enable", true)
	dns.Set("nameserver", []any{"https://1.1.1.1/dns-query", "tls://8.8.8.8"})
	dns.Set("fake-ip-filter", []any{"+.lan", "time.*.com", "Mijia Cloud"})
	dns.Set("hosts", map[string]any{"a.lan": "10.0.0.1"})
	o.Set("dns", dns)
	g1 := NewOrdered()
	g1.Set("name", "国内: 直连 #1")
	g1.Set("type", "select")
	g1.Set("proxies", []any{"DIRECT", "no-resolve", "0x2024", "1.1.1.1"})
	g2 := NewOrdered()
	g2.Set("name", "空")
	g2.Set("proxies", []any{})
	g2.Set("opts", NewOrdered())
	o.Set("proxy-groups", []any{g1, g2})
	o.Set("rules", []any{"DOMAIN,a.com,DIRECT", "AND,((NETWORK,udp),(DST-PORT,443)),REJECT", "MATCH,国内: 直连 #1"})
	raw, err := MarshalYAML(o)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseYAML(raw)
	if err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	if got["mixed-port"] != float64(7890) || got["allow-lan"] != true || got["secret"] != "" || got["external-controller"] != "127.0.0.1:9095" {
		t.Fatalf("标量: %v", got)
	}
	d := got["dns"].(map[string]any)
	if !reflect.DeepEqual(d["fake-ip-filter"], []any{"+.lan", "time.*.com", "Mijia Cloud"}) || d["hosts"].(map[string]any)["a.lan"] != "10.0.0.1" {
		t.Fatalf("dns: %v", d)
	}
	pg := got["proxy-groups"].([]any)
	if pg[0].(map[string]any)["name"] != "国内: 直连 #1" ||
		!reflect.DeepEqual(pg[0].(map[string]any)["proxies"], []any{"DIRECT", "no-resolve", "0x2024", "1.1.1.1"}) {
		t.Fatalf("组: %v", pg[0])
	}
	if len(pg[1].(map[string]any)["proxies"].([]any)) != 0 || len(pg[1].(map[string]any)["opts"].(map[string]any)) != 0 {
		t.Fatalf("空集合: %v", pg[1])
	}
	if r := got["rules"].([]any); len(r) != 3 || r[2] != "MATCH,国内: 直连 #1" {
		t.Fatalf("rules: %v", r)
	}
}
