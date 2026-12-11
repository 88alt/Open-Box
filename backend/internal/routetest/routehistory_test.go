package routetest

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

func recentAt(offset time.Duration) time.Time { return time.Now().Add(offset) }

// fillRecent 走一遍「取记录 → 补到响应上」,和 Run 里的顺序一样。
func fillRecent(s *Service, ex *Exit, in Input, port string, since time.Time, cfg ViewConfig) bool {
	rec, ok := s.recentRoute(context.Background(), in, port, since, false)
	if !ok {
		return false
	}
	return fillFromRecent(ex, rec, cfg)
}

// 首选「来源端口就是探测自己的本地端口」的那条;端口对不上才按目标地址认;超时窗外的旧记录不算。
func TestPickRecentRoute(t *testing.T) {
	now := recentAt(0)
	base := []singbox.RecentRoute{
		{
			ID: "old", Network: "tcp", SourcePort: "5000", Host: "old.example",
			Start: now.Add(-5 * time.Minute), Chains: []string{"node", "Google"},
		},
		{
			// 同端口、时间在窗口内:就是这次探测
			ID: "mine", Network: "tcp", SourcePort: "40001", Host: "",
			DestIP: "198.19.0.1", Start: now.Add(-300 * time.Millisecond), Chains: []string{"REJECT"},
			Rule: "IPCIDR", RulePayload: "198.19.0.0/16", DialState: "rejected",
		},
		{
			// 别的终端访问同一目标(端口不同、时间在窗口内):不该被当成这次探测
			ID: "other", Network: "tcp", SourcePort: "40002", Host: "www.google.com",
			Start: now.Add(-100 * time.Millisecond), Chains: []string{"node", "Google"},
		},
		{
			ID: "udp", Network: "udp", SourcePort: "40001", DestIP: "198.19.0.1",
			Start: now.Add(-100 * time.Millisecond), Chains: []string{"REJECT"},
		},
	}
	got, ok := pickRecentRoute(base, "198.19.0.1", "40001", now.Add(-2*time.Second))
	if !ok || got.ID != "mine" {
		t.Fatalf("按端口认:%v %q", ok, got.ID)
	}
	// 没有端口(探测没连上)时按目标地址认,并且只在窗口内挑
	got, ok = pickRecentRoute(base, "198.19.0.1", "", now.Add(-2*time.Second))
	if !ok || got.ID != "mine" {
		t.Fatalf("按目标认:%v %q", ok, got.ID)
	}
	// 窗口外的旧记录不算
	if _, ok := pickRecentRoute(base, "old.example", "", now.Add(-1*time.Second)); ok {
		t.Fatal("5 分钟前的记录不该被当成这次探测")
	}
	// 端口命中优先于目标命中
	if got, ok := pickRecentRoute(base, "www.google.com", "40001", now.Add(-2*time.Second)); !ok || got.ID != "mine" {
		t.Fatalf("端口优先:%v %q", ok, got.ID)
	}
	// 没有链的记录跳过(还没选出口)
	if _, ok := pickRecentRoute([]singbox.RecentRoute{{ID: "x", Network: "tcp", SourcePort: "1", Start: now}}, "", "1", now); ok {
		t.Fatal("没有链的记录不该算")
	}
}

// 被拒绝的目标:记录里是 REJECT,界面要看到「拒绝」+ 规则原文。
func TestFillFromRecentRejected(t *testing.T) {
	now := time.Now()
	s := &Service{RecentRoutes: func(context.Context) ([]singbox.RecentRoute, error) {
		return []singbox.RecentRoute{{
			ID: "r1", Network: "tcp", SourcePort: "40001", DestIP: "198.19.0.1",
			Start: now, Chains: []string{"REJECT"}, Rule: "IPCIDR", RulePayload: "198.19.0.0/16",
			DialState: "rejected",
		}}, nil
	}}
	ex := Exit{NotSeen: true}
	cfg := ViewConfig{Mihomo: true, Direct: "直连", Block: "拒绝"}
	if !fillRecent(s, &ex, Input{Target: "198.19.0.1", Method: MethodTLS}, "40001", now.Add(-time.Second), cfg) {
		t.Fatal("应当补上")
	}
	if ex.NotSeen || ex.Rule != "IPCIDR(198.19.0.0/16)" || ex.RulePayload != "198.19.0.0/16" {
		t.Fatalf("规则:%+v", ex)
	}
	if len(ex.Chains) != 1 || ex.Chains[0] != "拒绝" || ex.DestinationIP != "198.19.0.1" {
		t.Fatalf("线路:%+v", ex)
	}
	if ex.ViaProxy == nil || *ex.ViaProxy || ex.NoDomain {
		t.Fatalf("拒绝不该算走代理,也不该标 noDomain:%+v", ex)
	}
	if ex.Owner == nil || ex.Owner.Kind != "builtin" || ex.Owner.Name != "kernel" {
		t.Fatalf("拒绝的归属应是内置 kernel:%+v", ex.Owner)
	}
}

// 解析不出地址的域名:兜底 Match,线路是「其他 → 直连」,目标 IP 留空(与上游一致)。
func TestFillFromRecentFailedDial(t *testing.T) {
	now := time.Now()
	s := &Service{RecentRoutes: func(context.Context) ([]singbox.RecentRoute, error) {
		return []singbox.RecentRoute{{
			ID: "r2", Network: "tcp", SourcePort: "40002", Host: "nonexistent-xyz123abc.com",
			Start: now, Chains: []string{"DIRECT", "其他"}, Rule: "Match", DialState: "failed",
		}}, nil
	}}
	ex := Exit{NotSeen: true}
	cfg := ViewConfig{Mihomo: true, Direct: "直连", Block: "拒绝"}
	if !fillRecent(s, &ex, Input{Target: "nonexistent-xyz123abc.com"}, "40002", now.Add(-time.Second), cfg) {
		t.Fatal("应当补上")
	}
	if ex.Rule != "Match" || ex.RulePayload != "" || ex.DestinationIP != "" || ex.NoDomain {
		t.Fatalf("规则:%+v", ex)
	}
	if strings.Join(ex.Chains, ",") != "其他,直连" {
		t.Fatalf("线路:%v", ex.Chains)
	}
	if ex.ViaProxy == nil || *ex.ViaProxy {
		t.Fatal("末尾是直连,不算走代理")
	}
	if ex.Owner == nil || ex.Owner.Kind != "policy" || ex.Owner.Name != "其他" {
		t.Fatalf("第一跳是站点集,归属应是 policy 其他:%+v", ex.Owner)
	}
}

// 接口不存在(sing-box / 官方 mihomo)或没有对得上的记录时,保持 notSeen 不动。
func TestFillFromRecentNoData(t *testing.T) {
	now := time.Now()
	cfg := ViewConfig{Mihomo: true}
	for _, s := range []*Service{
		{},
		{RecentRoutes: func(context.Context) ([]singbox.RecentRoute, error) {
			return nil, singbox.ErrRouteHistoryUnsupported
		}},
		{RecentRoutes: func(context.Context) ([]singbox.RecentRoute, error) { return nil, nil }},
		{RecentRoutes: func(context.Context) ([]singbox.RecentRoute, error) {
			return []singbox.RecentRoute{{
				ID: "x", Network: "tcp", SourcePort: "1", Start: now, Chains: []string{"REJECT"},
			}}, nil
		}},
	} {
		ex := Exit{NotSeen: true}
		if fillRecent(s, &ex, Input{Target: "198.19.0.1"}, "40001", now.Add(-time.Second), cfg) {
			t.Fatal("不该补上")
		}
		if !ex.NotSeen {
			t.Fatal("notSeen 不该被清掉")
		}
	}
}

// 内核记的 dialError 原样取出来(TCP 方式的 exit.error 就用它)。
func TestRecentRouteCarriesDialError(t *testing.T) {
	now := time.Now()
	s := &Service{RecentRoutes: func(context.Context) ([]singbox.RecentRoute, error) {
		return []singbox.RecentRoute{{
			ID: "r3", Network: "tcp", SourcePort: "40003", Host: "www.baidu.com", DestPort: "81",
			Start: now, Chains: []string{"DIRECT", "国内"}, Rule: "RuleSet", RulePayload: "geosite-cn",
			DialState: "failed", DialError: "dial tcp 223.109.82.16:81: i/o timeout",
		}}, nil
	}}
	rec, ok := s.recentRoute(context.Background(), Input{Target: "www.baidu.com"}, "40003", now.Add(-time.Second), false)
	if !ok || rec.DialError != "dial tcp 223.109.82.16:81: i/o timeout" || rec.DialState != "failed" {
		t.Fatalf("记录:%+v ok=%v", rec, ok)
	}
}
