package kernelgen

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
	"github.com/timeflysoon/Open-Box/backend/internal/subs"
)

// 上游 DNS 的写法规整:裸 IP 补 53、udp:// / tcp:// 去 scheme、带 zone 与不认得的写法跳过。
func TestResolverServers(t *testing.T) {
	got := resolverServers([]any{"223.5.5.5", "udp://1.1.1.1:53", "tcp://8.8.8.8", "[2001:4860:4860::8888]:53",
		"fe80::1%wan6", "", "not-an-ip", 42, "223.5.5.5:53"})
	want := []string{"223.5.5.5:53", "1.1.1.1:53", "8.8.8.8:53", "[2001:4860:4860::8888]:53"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

// 一个域名都解析不出来时不报错、不给空网段(部署不能因为节点域名查不动而失败)。
func TestLookupDirectHostsBadHost(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立刻超时:模拟上游全查不动
	cidrs, err := lookupDirectHosts(ctx, []string{"node.example.com", ""}, []any{"223.5.5.5"})
	if err != nil || len(cidrs) != 0 {
		t.Fatalf("cidrs=%v err=%v", cidrs, err)
	}
	if got := resolverServers(nil); len(got) != 0 {
		t.Fatalf("没有上游时不该造出地址: %v", got)
	}
}

// 装配时把节点域名解析成 IP 并进直连规则(上游 di 的 resolveDirectHosts):
// 结果写进 nodeDirectResolution(给规则路由内联用),域名列表 + 直连上游组成它的 key;
// 同一个 key 复用上次的解析结果,不重复查。
type directHostCatalog struct{}

func (directHostCatalog) Catalog(context.Context) ([]subs.Record, []subs.CatalogNode, error) {
	return []subs.Record{}, []subs.CatalogNode{{Node: sub.Node{Tag: "n1", Type: "ss", Server: "node.example.com", ServerPort: 8388}}}, nil
}

func TestMihomoBuildResolvesDirectHosts(t *testing.T) {
	fs := newMemFS()
	d := minimalDeps(t, fs, fakeLists{})
	d.Catalog = directHostCatalog{}
	d.Profiles = fakeProfiles{p: map[string]any{
		"ipv6": false, "directForNodes": true,
		"tun":     map[string]any{"stack": "mixed", "autoRedirect": false},
		"dns":     map[string]any{"mode": "hijack", "split": false, "direct": "223.5.5.5"},
		"servers": []any{}, "clientRoutes": []any{},
	}}
	calls := 0
	d.LookupHost = func(_ context.Context, hosts []string, servers []any) ([]string, error) {
		calls++
		if !reflect.DeepEqual(hosts, []string{"node.example.com"}) || !reflect.DeepEqual(servers, []any{"223.5.5.5"}) {
			t.Fatalf("hosts=%v servers=%v", hosts, servers)
		}
		return []string{"203.0.113.7/32"}, nil
	}
	res, err := New(d).MihomoBuild(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	m, _ := res.NodeDirectResolution.(map[string]any)
	if m == nil || !reflect.DeepEqual(m["cidrs"], []string{"203.0.113.7/32"}) || calls != 1 {
		t.Fatalf("nodeDirectResolution=%v calls=%d", res.NodeDirectResolution, calls)
	}
	if key, _ := m["key"].(string); key == "" || !strings.Contains(key, "node.example.com") {
		t.Fatalf("key=%q", key)
	}
}
