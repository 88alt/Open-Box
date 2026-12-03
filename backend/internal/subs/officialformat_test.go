package subs

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// 官方的落盘格式与 main 早期不同:subscriptions 是裸数组,nodes 是扁平数组
// (每个节点自带 subscriptionId)。这份测试证明 main 读得懂官方写的数据。
func TestReadsOfficialFormat(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// 照官方结构造数据
	subs := []any{
		map[string]any{"id": "s1", "name": "机场A", "enabled": true, "urls": []any{}},
		map[string]any{"id": "s2", "name": "机场B", "enabled": false, "urls": []any{}},
	}
	nodes := []any{
		map[string]any{"tag": "HK-1", "type": "trojan", "server": "1.1.1.1", "server_port": 443,
			"fields": map[string]any{}, "subscriptionId": "s1"},
		map[string]any{"tag": "JP-1", "type": "trojan", "server": "2.2.2.2", "server_port": 443,
			"fields": map[string]any{}, "subscriptionId": "s1"},
		map[string]any{"tag": "US-1", "type": "trojan", "server": "3.3.3.3", "server_port": 443,
			"fields": map[string]any{}, "subscriptionId": "s2"},
	}
	if err := st.Save("subscriptions", subs); err != nil {
		t.Fatal(err)
	}
	if err := st.Save("nodes", nodes); err != nil {
		t.Fatal(err)
	}

	s := &Service{st: st, now: func() time.Time { return time.UnixMilli(1000) }}
	recs, pool, err := s.loadAll()
	if err != nil {
		t.Fatalf("读官方格式失败: %v", err)
	}
	if len(recs) != 2 || recs[0].Name != "机场A" || recs[1].Name != "机场B" {
		t.Fatalf("订阅没读对: %+v", recs)
	}
	if len(pool["s1"]) != 2 || len(pool["s2"]) != 1 {
		t.Fatalf("节点分组不对: %d / %d", len(pool["s1"]), len(pool["s2"]))
	}
	if pool["s1"][0].Tag != "HK-1" || pool["s2"][0].Tag != "US-1" {
		t.Fatalf("节点归属不对: %+v %+v", pool["s1"], pool["s2"])
	}
	// 分组信息由 map 的 key 表达,节点上不该残留 subscriptionId
	// (否则和刚解析出来的节点比较时会误判成有变化)
	if pool["s1"][0].SubscriptionID != "" {
		t.Fatalf("内存里的节点不该带 subscriptionId: %q", pool["s1"][0].SubscriptionID)
	}

	// 写回去仍然要是官方格式:订阅是数组,nodes 是扁平数组且带 subscriptionId
	if err := s.persist(recs, pool); err != nil {
		t.Fatal(err)
	}
	var rawSubs, rawNodes []any
	if err := json.Unmarshal([]byte(store.RawValue(dir, "subscriptions")), &rawSubs); err != nil {
		t.Fatalf("subscriptions 应写成裸数组: %v", err)
	}
	if len(rawSubs) != 2 {
		t.Fatalf("subscriptions 条数不对: %d", len(rawSubs))
	}
	if err := json.Unmarshal([]byte(store.RawValue(dir, "nodes")), &rawNodes); err != nil {
		t.Fatalf("nodes 应写成扁平数组: %v", err)
	}
	if len(rawNodes) != 3 {
		t.Fatalf("nodes 应平铺成 3 条,实际 %d", len(rawNodes))
	}
	seen := map[string]string{}
	for _, n := range rawNodes {
		m := n.(map[string]any)
		seen[m["tag"].(string)] = m["subscriptionId"].(string)
	}
	if seen["HK-1"] != "s1" || seen["US-1"] != "s2" {
		t.Fatalf("subscriptionId 没写对: %v", seen)
	}
}

// main 早期的 {"subscriptions":[...]} / {"nodes":{...}} 也要还能读,
// 避免升级后读不回自己以前的数据。
func TestReadsLegacyWrapperFormat(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if err := store.PutRaw(dir, "subscriptions", `{"subscriptions":[{"id":"s1","name":"旧","enabled":true}]}`); err != nil {
		t.Fatal(err)
	}
	if err := store.PutRaw(dir, "nodes", `{"nodes":{"s1":[{"tag":"N1","type":"trojan","server":"1.1.1.1","server_port":443,"fields":{}}]}}`); err != nil {
		t.Fatal(err)
	}
	s := &Service{st: st, now: func() time.Time { return time.UnixMilli(1000) }}
	recs, pool, err := s.loadAll()
	if err != nil {
		t.Fatalf("读旧格式失败: %v", err)
	}
	if len(recs) != 1 || recs[0].Name != "旧" || len(pool["s1"]) != 1 || pool["s1"][0].Tag != "N1" {
		t.Fatalf("旧格式没读对: %+v %+v", recs, pool)
	}
}
