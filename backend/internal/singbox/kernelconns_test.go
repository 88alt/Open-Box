package singbox

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const connsJSON = `{"downloadTotal":5000,"uploadTotal":1234,"memory":1,"connections":[
 {"id":"a","upload":10,"download":20,"chains":["节点A","其他"],"metadata":{"sourceIP":"192.168.1.5","host":"example.com","destinationIP":"1.2.3.4"}},
 {"id":"","upload":1,"download":1},
 {"id":"b","upload":0,"download":7,"chains":["直连","其他"],"metadata":{"sourceIP":"192.168.1.6","destinationIP":"9.9.9.9"}}]}`

func TestParseKernelConnections(t *testing.T) {
	s, err := parseKernelConnections(strings.NewReader(connsJSON))
	if err != nil {
		t.Fatal(err)
	}
	if s.UploadTotal != 1234 || s.DownloadTotal != 5000 || len(s.Conns) != 2 {
		t.Fatalf("%+v", s)
	}
	want := KernelConn{ID: "a", Upload: 10, Download: 20, Chains: []string{"节点A", "其他"}, Source: "192.168.1.5", Host: "example.com", DestIP: "1.2.3.4"}
	if !reflect.DeepEqual(s.Conns[0], want) {
		t.Errorf("%+v", s.Conns[0])
	}
	if s.Conns[1].Host != "" || s.Conns[1].DestIP != "9.9.9.9" {
		t.Errorf("%+v", s.Conns[1])
	}
	if _, err := parseKernelConnections(strings.NewReader("不是 json")); err == nil {
		t.Error("坏 JSON 该报错")
	}
}

func TestKernelConnections(t *testing.T) {
	var gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		_, _ = w.Write([]byte(connsJSON))
	}))
	defer srv.Close()
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.json")
	write := func(s string) {
		if err := os.WriteFile(cfgFile, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"outbounds":[{"type":"direct","tag":"直连"},{"type":"selector","tag":"其他"},{"type":"direct","tag":"d2"}],
	 "experimental":{"clash_api":{"external_controller":"` + strings.TrimPrefix(srv.URL, "http://") + `","secret":"s3"}}}`)
	snap, err := KernelConnections(context.Background(), cfgFile)
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer s3" || gotPath != "/connections" || len(snap.Conns) != 2 || !reflect.DeepEqual(snap.DirectTags, []string{"直连", "d2"}) {
		t.Errorf("auth=%q path=%q snap=%+v", gotAuth, gotPath, snap)
	}

	// 没开控制接口、配置不存在、控制接口连不上
	write(`{"outbounds":[]}`)
	if _, err := KernelConnections(context.Background(), cfgFile); err == nil || !strings.Contains(err.Error(), "控制接口") {
		t.Errorf("没开控制接口: %v", err)
	}
	if _, err := KernelConnections(context.Background(), filepath.Join(dir, "无")); err == nil {
		t.Error("配置不存在该报错")
	}
	write(`{"experimental":{"clash_api":{"external_controller":"127.0.0.1:1"}}}`)
	if _, err := KernelConnections(context.Background(), cfgFile); err == nil || !strings.Contains(err.Error(), "连不上") {
		t.Errorf("连不上: %v", err)
	}
}

func TestParseKernelConnectionsSourcePort(t *testing.T) {
	body := `{"uploadTotal":0,"downloadTotal":0,"connections":[
	 {"id":"1","chains":["n","g"],"metadata":{"sourceIP":"127.0.0.1","sourcePort":"54321"}},
	 {"id":"2","chains":["n"],"metadata":{"sourceIP":"127.0.0.1","sourcePort":8080}},
	 {"id":"3","chains":["n"],"metadata":{"sourceIP":"127.0.0.1"}}]}`
	snap, err := parseKernelConnections(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"54321", "8080", ""}
	for i, c := range snap.Conns {
		if c.SourcePort != want[i] {
			t.Errorf("第 %d 条来源端口 %q,想要 %q", i+1, c.SourcePort, want[i])
		}
	}
}

// route-test 要用连接命中的规则:Clash API 的 rule / rulePayload 原样取出,没有时为空。
func TestParseKernelConnectionsRule(t *testing.T) {
	body := `{"connections":[
 {"id":"a","chains":["hk-01","海外"],"rule":"rule_set=geosite-cn","rulePayload":"geosite-cn","metadata":{"sourceIP":"127.0.0.1","sourcePort":"5555","destinationIP":"1.2.3.4"}},
 {"id":"b","chains":["direct"],"metadata":{"sourceIP":"127.0.0.1","sourcePort":"5556"}}]}`
	s, err := parseKernelConnections(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Conns) != 2 || s.Conns[0].Rule != "rule_set=geosite-cn" || s.Conns[0].RulePayload != "geosite-cn" || s.Conns[0].SourcePort != "5555" {
		t.Errorf("%+v", s.Conns[0])
	}
	if s.Conns[1].Rule != "" || s.Conns[1].RulePayload != "" {
		t.Errorf("没有 rule 时应该为空: %+v", s.Conns[1])
	}
}

func TestParseKernelConnectionsKeepsInbound(t *testing.T) {
	snap, err := parseKernelConnections(strings.NewReader(`{"connections":[
 {"id":"a","chains":["n"],"metadata":{"sourceIP":"192.168.5.77","sourcePort":"40000","type":"redirect/redirect-in"}},
 {"id":"b","chains":["n"],"metadata":{"sourceIP":"192.168.5.77","sourcePort":"40001"}}]}`))
	if err != nil || len(snap.Conns) != 2 || snap.Conns[0].Inbound != "redirect/redirect-in" || snap.Conns[1].Inbound != "" {
		t.Fatalf("%+v %v", snap, err)
	}
}

// metadata 里的 sourceMAC / sourceMac / inboundName 要解出来:活跃终端按它们排掉面板与探针连接、
// 并把同一台设备的 IPv4 / IPv6 合成一台(mihomo 用小写 sourceMac,sing-box 用 sourceMAC,两种都认)。
func TestParseKernelConnectionsMetadataExtras(t *testing.T) {
	body := `{"connections":[
	 {"id":"a","metadata":{"sourceIP":"192.168.1.7","sourceMAC":"AA:BB:CC:DD:EE:0F","inboundName":"panel-in","type":"redirect"}},
	 {"id":"b","metadata":{"sourceIP":"192.168.1.8","sourceMac":"aa:bb:cc:dd:ee:10","inboundName":"openbox-probe-3"}}]}`
	s, err := parseKernelConnections(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if s.Conns[0].SourceMAC != "AA:BB:CC:DD:EE:0F" || s.Conns[0].InboundName != "panel-in" || s.Conns[0].Inbound != "redirect" {
		t.Fatalf("sing-box 形状没解出来: %+v", s.Conns[0])
	}
	if s.Conns[1].SourceMAC != "aa:bb:cc:dd:ee:10" || s.Conns[1].InboundName != "openbox-probe-3" {
		t.Fatalf("mihomo 形状没解出来: %+v", s.Conns[1])
	}
}
