package store

import (
	"os"
	"path/filepath"
	"testing"
)

// 老版本的 data/state/*.json 收尾进库:
//   - 库里没有的,搬进去并删文件;
//   - 库里已有的(官方版写过的),不覆盖,直接删文件;
//   - 形状不同的按官方归一(groups 裸数组、sub-nodes → nodes 扁平数组)。
func TestMigrateLegacyState(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	stateDir := filepath.Join(dir, "state")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(stateDir, name+".json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// 1. 官方已经写好的:不能被老文件盖掉
	if err := s.Save("profile", map[string]any{"keep": "official"}); err != nil {
		t.Fatal(err)
	}
	write("profile", `{"keep":"stale"}`)

	// 2. 只有老版本有的:搬进去,形状按官方归一
	write("groups", `{"groups":[{"id":"g1","name":"自动","members":["HK"]}]}`)
	write("sub-nodes", `{"nodes":{"s1":[{"tag":"HK","type":"trojan","server":"1.1.1.1","server_port":443,"fields":{}}]}}`)
	write("web-settings", `{"theme":"dark"}`)

	// 3. 不该碰的:非 .json、坏 JSON
	write("broken", `{oops`)
	if err := os.WriteFile(filepath.Join(stateDir, "notes.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	res, err := s.MigrateLegacyState()
	if err == nil {
		t.Fatal("坏 JSON 要报出来,不能静默跳过")
	}
	if res.Removed != 4 { // profile / groups / sub-nodes / web-settings
		t.Fatalf("应删 4 个,实际 %d", res.Removed)
	}

	// 官方数据没被盖掉
	var prof map[string]any
	if _, err := s.Load("profile", &prof); err != nil {
		t.Fatal(err)
	}
	if prof["keep"] != "official" {
		t.Fatalf("库里的 profile 被老文件覆盖了: %v", prof)
	}

	// groups 搬成了裸数组
	var groups []any
	if _, err := s.Load("groups", &groups); err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("groups 应搬成数组: %#v", groups)
	}
	if g := groups[0].(map[string]any); g["id"] != "g1" {
		t.Fatalf("groups 内容不对: %v", g)
	}

	// sub-nodes 搬成了官方的 openbox/nodes(扁平数组,带 subscriptionId)
	var nodes []any
	if _, err := s.Load("nodes", &nodes); err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 {
		t.Fatalf("nodes 应有 1 条: %#v", nodes)
	}
	if n := nodes[0].(map[string]any); n["tag"] != "HK" || n["subscriptionId"] != "s1" {
		t.Fatalf("nodes 内容不对: %v", n)
	}

	// 普通 key 原样搬
	var ws map[string]any
	if _, err := s.Load("web-settings", &ws); err != nil {
		t.Fatal(err)
	}
	if ws["theme"] != "dark" {
		t.Fatalf("web-settings 没搬对: %v", ws)
	}

	// 搬过的文件都删了;坏的 JSON 和非 .json 留着
	if _, err := os.Stat(filepath.Join(stateDir, "profile.json")); !os.IsNotExist(err) {
		t.Fatal("profile.json 应已删除")
	}
	if _, err := os.Stat(filepath.Join(stateDir, "broken.json")); err != nil {
		t.Fatal("坏掉的 JSON 不该被删")
	}
	if _, err := os.Stat(filepath.Join(stateDir, "notes.txt")); err != nil {
		t.Fatal("非 .json 不该被删")
	}

	// 再跑一次:不会再搬也不会再删,但坏 JSON 依旧要报出来
	res2, err2 := s.MigrateLegacyState()
	if res2.Removed != 0 || len(res2.Adopted) != 0 {
		t.Fatalf("第二次不该再动: %+v", res2)
	}
	if err2 == nil {
		t.Fatal("坏 JSON 每次都该报出来")
	}
}

// 没有 state 目录时不应报错(全新安装)。
func TestMigrateLegacyStateNoDir(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	res, err := s.MigrateLegacyState()
	if err != nil || res.Removed != 0 || len(res.Adopted) != 0 {
		t.Fatalf("全新安装不该有动作: %+v %v", res, err)
	}
	// 库里也不该冒出多余的东西
	if names, err := sqlList(dir); err != nil || len(names) != 0 {
		t.Fatalf("库应为空: %v %v", names, err)
	}
}

// 库里已有官方写的数据时,老 .json 一律不能盖上去。
// 这条守的是「先查再写」那套实现的漏洞:查询失败会被当成「没有」,
// 然后拿旧文件覆盖官方数据。现在用 ON CONFLICT DO NOTHING,天然不会覆盖。
func TestMigrateNeverOverwritesExistingKey(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	// 官方写下的完整档案
	official := map[string]any{"mode": "tun", "dns": map[string]any{"mode": "fake-ip"}}
	if err := s.Save("profile", official); err != nil {
		t.Fatal(err)
	}
	// 老版本留下的小档案
	stateDir := filepath.Join(dir, "state")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "profile.json"), []byte(`{"mode":"hijack"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	res, err := s.MigrateLegacyState()
	if err != nil {
		t.Fatal(err)
	}
	// 没搬东西,但文件被清掉了
	if len(res.Adopted) != 0 {
		t.Fatalf("已有 key 不该被搬: %v", res.Adopted)
	}
	var got map[string]any
	if _, err := s.Load("profile", &got); err != nil {
		t.Fatal(err)
	}
	if got["mode"] != "tun" {
		t.Fatalf("官方数据被老文件覆盖了: %v", got)
	}
	if _, ok := got["dns"]; !ok {
		t.Fatalf("官方数据的其它字段也丢了: %v", got)
	}
}

// 库里没有那个 key 时,老 .json 正常搬进去。
func TestMigrateAdoptsWhenAbsent(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	stateDir := filepath.Join(dir, "state")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "web-settings.json"), []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := s.MigrateLegacyState()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Adopted) != 1 || res.Adopted[0] != "web-settings" {
		t.Fatalf("应搬进 web-settings: %+v", res)
	}
	var got map[string]any
	if _, err := s.Load("web-settings", &got); err != nil {
		t.Fatal(err)
	}
	if got["theme"] != "dark" {
		t.Fatalf("内容不对: %v", got)
	}
}
