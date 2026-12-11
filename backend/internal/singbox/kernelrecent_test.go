package singbox

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Open-Box 的 mihomo 补丁返回的形状:被拒绝的那次带 dialState:"rejected"、chains:["REJECT"]。
func TestParseRecentRoutes(t *testing.T) {
	const body = `{"routes":[
	  {"id":"a","metadata":{"network":"tcp","type":"HTTPS","sourceIP":"127.0.0.1","sourcePort":"56572",
	    "destinationIP":"198.19.0.1","originDestinationIP":"198.19.0.1","sourcePort2":"","destinationPort":"80",
	    "inboundName":"DEFAULT-MIXED","host":"","dnsMode":"normal","remoteDestination":""},
	   "start":"2026-12-11T04:17:40.593435338Z","chains":["REJECT"],"rule":"IPCIDR",
	   "rulePayload":"198.19.0.0/16","dialState":"rejected","dialMs":0},
	  {"id":"b","metadata":{"network":"tcp","type":"HTTPS","sourceIP":"127.0.0.1","sourcePort":33154,
	    "destinationIP":"","destinationPort":443,"inboundName":"DEFAULT-MIXED","host":"www.google.com",
	    "dnsMode":"fake-ip","originDestinationIP":"198.18.0.8","remoteDestination":"16.106.42.22"},
	   "start":"2026-12-11T04:18:08.476657537Z","chains":["🇺🇸美国05-拉斯维加斯","所有-手动","Google"],
	   "rule":"RuleSet","rulePayload":"geosite-google","dialState":"established","dialMs":451}
	]}`
	got, err := parseRecentRoutes(strings.NewReader(body))
	if err != nil {
		t.Fatalf("解析失败:%v", err)
	}
	if len(got) != 2 {
		t.Fatalf("条数:%d", len(got))
	}
	r := got[0]
	if r.ID != "a" || r.Network != "tcp" || r.SourcePort != "56572" || r.DestPort != "80" ||
		r.DestIP != "198.19.0.1" || r.Host != "" || r.Rule != "IPCIDR" ||
		r.RulePayload != "198.19.0.0/16" || r.DialState != "rejected" {
		t.Fatalf("第一条:%+v", r)
	}
	if !r.Start.Equal(time.Date(2026, 12, 11, 4, 17, 40, 593435338, time.UTC)) {
		t.Fatalf("start:%v", r.Start)
	}
	// 端口数字写法(有的版本给数字)也要认
	if g := got[1]; g.SourcePort != "33154" || g.DestPort != "443" || g.RemoteDestIP != "16.106.42.22" ||
		g.OriginDestIP != "198.18.0.8" || g.DNSMode != "fake-ip" || len(g.Chains) != 3 {
		t.Fatalf("第二条:%+v", g)
	}

	// 记录要能整理成连接表里的一条:链与字段原样搬过去
	c := got[1].Conn()
	if len(c.Chains) != 3 || c.Chains[0] != "🇺🇸美国05-拉斯维加斯" || c.Host != "www.google.com" ||
		c.RemoteDestIP != "16.106.42.22" || c.SourcePort != "33154" || c.RulePayload != "geosite-google" ||
		c.InboundName != "DEFAULT-MIXED" {
		t.Fatalf("Conn:%+v", c)
	}
}

// 接口不存在(官方 mihomo / sing-box)时要有可辨认的错误,调用方据此安静地跳过。
func TestKernelRecentRoutesUnsupported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openbox/recent-routes" {
			t.Errorf("请求路径:%s", r.URL.Path)
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	addr := strings.TrimPrefix(srv.URL, "http://")
	_, err := KernelRecentRoutesAt(context.Background(), addr, "")
	if !errors.Is(err, ErrRouteHistoryUnsupported) {
		t.Fatalf("错误:%v", err)
	}
}

// 正常返回时按 secret 带上 Authorization。
func TestKernelRecentRoutesAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer s3cret" {
			t.Errorf("Authorization:%q", got)
		}
		_, _ = w.Write([]byte(`{"routes":[{"id":"x","chains":["DIRECT"],"rule":"Match","dialState":"failed"}]}`))
	}))
	defer srv.Close()
	addr := strings.TrimPrefix(srv.URL, "http://")
	got, err := KernelRecentRoutesAt(context.Background(), addr, "s3cret")
	if err != nil || len(got) != 1 || got[0].DialState != "failed" {
		t.Fatalf("结果:%v %v", got, err)
	}
	if got[0].Start.IsZero() != true {
		t.Fatal("没有 start 时应当是零值")
	}
}
