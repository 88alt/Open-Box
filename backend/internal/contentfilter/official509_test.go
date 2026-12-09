package contentfilter

// 与上游 v0.1.509 的「内容过滤」对齐的两件事,用上游自己写出来的数据验:
//
//  1. 官方 v0.1.509 写的 openbox/content-filter 行,自研必须原样读得出来(不是「格式变了」);
//  2. 全新安装时随包默认就是官方那三份(YouTube / 今日头条 / 知乎),恢复默认写出来的行与
//     官方面板恢复默认写出来的一致(id / 规则数 / 主机名 / 参数 / updatedAt 都对得上)。

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// load509Fixture 读出官方 v0.1.509 在路由器上真实写下的那一行。
func load509Fixture(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "content-filter-509.json"))
	if err != nil {
		t.Fatalf("读 509 夹具失败: %v", err)
	}
	return b
}

// TestReadsOfficial509Row: 把官方写的那一行原样放进库里,自研必须读出三份、字段一个不少。
func TestReadsOfficial509Row(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.PutSettingRaw("openbox/content-filter", string(load509Fixture(t))); err != nil {
		t.Fatal(err)
	}
	svc := &Service{Store: st, Now: func() time.Time { return time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC) }}
	l, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("读官方 509 的行失败: %v", err)
	}
	if len(l.Sets) != 3 {
		t.Fatalf("应读出 3 份,得到 %d: %+v", len(l.Sets), l.Sets)
	}
	want := []struct {
		id, name      string
		rules, script int
		updated       string
	}{
		{"7f19db176d8f1d7b", "YouTube", 4, 4, "2026-10-19T05:26:00Z"},
		{"45aa5bb3e0b99a27", "今日头条", 2, 2, "2026-10-16T00:00:00.000Z"},
		{"5b7bc32fef9c65ac", "知乎", 30, 3, "2026-10-21T04:21:14.260Z"},
	}
	for i, w := range want {
		s := l.Sets[i]
		if s.ID != w.id || s.Name != w.name || s.RuleCount != w.rules || s.ScriptCount != w.script || s.UpdatedAt != w.updated {
			t.Errorf("第 %d 份不对:%+v,期望 %+v", i+1, s, w)
		}
		if !s.Enabled || len(s.Hostnames) == 0 || s.Arguments == nil {
			t.Errorf("%s 少了启用状态 / 主机名 / 参数:%+v", s.Name, s)
		}
	}
	if l.Version != DocVersion || len(l.Hostnames) == 0 || l.Size <= 0 || len(l.SHA256) != 64 {
		t.Errorf("列表摘要不对:version=%d hostnames=%d size=%d sha=%q", l.Version, len(l.Hostnames), l.Size, l.SHA256)
	}
	// 改一下启用状态再读:写回时不能把官方行里我们不认识的键弄丢(比如 coveredQuicRules)。
	if _, err := svc.SetEnabled(context.Background(), "7f19db176d8f1d7b", false); err != nil {
		t.Fatal(err)
	}
	raw, ok, err := st.SettingRaw("openbox/content-filter")
	if err != nil || !ok {
		t.Fatalf("回写后读不到这一行: %v", err)
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		t.Fatalf("回写后不是官方那种裸数组: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("回写后应有 3 份,得到 %d", len(rows))
	}
	for _, r := range rows {
		for _, k := range []string{"id", "name", "dialect", "text", "rules", "hostnames", "arguments", "scripts", "enabled", "updatedAt", "skippedScripts"} {
			if _, ok := r[k]; !ok {
				t.Errorf("回写后少了键 %q: %s", k, raw[:80])
			}
		}
	}
}

// TestFreshInstallSeedsOfficialDefaults: 全新安装(库里还没有这一行)时,面板直接就是官方那三份。
func TestFreshInstallSeedsOfficialDefaults(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := &Service{Store: st, Now: func() time.Time { return time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC) }}

	l, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Sets) != 3 {
		t.Fatalf("全新安装应有 3 份默认规则,得到 %d: %+v", len(l.Sets), l.Sets)
	}
	names := []string{l.Sets[0].Name, l.Sets[1].Name, l.Sets[2].Name}
	if !reflect.DeepEqual(names, []string{"YouTube", "今日头条", "知乎"}) {
		t.Fatalf("默认规则集应与 v0.1.509 一致,得到 %v", names)
	}
	// 默认要落库:不落库的话「启停某一份」会找不到 id。
	if _, ok, err := st.SettingRaw("openbox/content-filter"); err != nil || !ok {
		t.Fatalf("默认没有落库: %v", err)
	}
}

// TestRestoreDefaultsMatchesOfficialRow: 恢复默认写出来的行,与官方 v0.1.509 写出来的行逐字段一致。
func TestRestoreDefaultsMatchesOfficialRow(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := &Service{Store: st, Now: func() time.Time { return time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC) }}
	if _, err := svc.RestoreDefaults(context.Background()); err != nil {
		t.Fatal(err)
	}
	raw, ok, err := st.SettingRaw("openbox/content-filter")
	if err != nil || !ok {
		t.Fatalf("恢复默认没有落库: %v", err)
	}
	var got, want []map[string]any
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(load509Fixture(t), &want); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("份数不同:我们 %d 份 / 官方 %d 份", len(got), len(want))
	}
	for i := range want {
		if got[i]["id"] != want[i]["id"] || got[i]["name"] != want[i]["name"] || got[i]["dialect"] != want[i]["dialect"] {
			t.Errorf("第 %d 份 id/名字/方言不同: %v vs %v", i+1, got[i]["id"], want[i]["id"])
			continue
		}
		for _, k := range []string{"updatedAt", "hostnames", "arguments", "enabled", "text"} {
			if !reflect.DeepEqual(got[i][k], want[i][k]) {
				t.Errorf("%s 的 %s 与官方不同", got[i]["name"], k)
			}
		}
		gr, _ := got[i]["rules"].([]any)
		wr, _ := want[i]["rules"].([]any)
		if len(gr) != len(wr) {
			t.Errorf("%s 的规则条数不同:我们 %d / 官方 %d", got[i]["name"], len(gr), len(wr))
			continue
		}
		for j := range wr {
			gm, _ := gr[j].(map[string]any)
			wm, _ := wr[j].(map[string]any)
			if !reflect.DeepEqual(gm, wm) {
				t.Errorf("%s 第 %d 条规则不同:\n我们 %v\n官方 %v", got[i]["name"], j+1, gm, wm)
				break
			}
		}
		gs, _ := got[i]["scripts"].(map[string]any)
		ws, _ := want[i]["scripts"].(map[string]any)
		if len(gs) != len(ws) {
			t.Errorf("%s 的脚本数不同:我们 %d / 官方 %d", got[i]["name"], len(gs), len(ws))
		}
	}
}

// TestSnapshotBytesMatchOfficial509:同一份规则集(官方 509 在路由器上真实写下的那一行),
// 自研合并出来的文档正文必须与官方的 sha256 / size 一字不差。
//
// 这三个值是从上游 v0.1.509 实机(192.168.2.5)拉下来的:配对后取
// GET /client/v1/{routerId}/config/{token}/content-filter 解封,meta 里
// sha256=3efc2cd3…、size=227615,正文再算一次 sha256 也是它。
//
// 差异只可能来自序列化口径,别去改规则解析:
//   - Go encoding/json 默认把 < > & 转成 \u003c/\u003e/\u0026,上游没关(关掉会少 12415 字节);
//   - 集合按库里存的顺序合并,不要按 id 重排(重排会改 hostnames 与 rules 的先后)。
func TestSnapshotBytesMatchOfficial509(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.PutSettingRaw("openbox/content-filter", string(load509Fixture(t))); err != nil {
		t.Fatal(err)
	}
	svc := &Service{Store: st, Now: func() time.Time { return time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC) }}
	built, err := svc.BuiltSnapshot(context.Background(), 0)
	if err != nil {
		t.Fatalf("生成快照失败: %v", err)
	}
	const wantSHA = "3efc2cd37efe29273bc80174e7b8d5abd00c46a17bd7329e945644e71caf172e"
	const wantSize = 227615
	if built.Metadata.SHA256 != wantSHA || built.Metadata.Size != wantSize {
		t.Fatalf("文档正文与上游 509 不一致:sha=%s size=%d,想要 sha=%s size=%d",
			built.Metadata.SHA256, built.Metadata.Size, wantSHA, wantSize)
	}
}
