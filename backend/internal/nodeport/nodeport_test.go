package nodeport

import (
	"strings"
	"testing"
)

// obj 是测试里拼 map[string]any 的简写。
func obj(kv ...any) map[string]any {
	m := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	return m
}

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse(obj("enabled", true))
	if err != nil {
		t.Fatalf("不该报错:%v", err)
	}
	if cfg.Listen != ListenLocal {
		t.Errorf("默认监听 = %q,应为 %q", cfg.Listen, ListenLocal)
	}
	if cfg.Type != TypeMixed {
		t.Errorf("默认类型 = %q,应为 mixed", cfg.Type)
	}
	if !cfg.UDP {
		t.Error("默认 UDP 应为开")
	}
	if len(cfg.Entries) != 0 {
		t.Errorf("默认不该有条目:%v", cfg.Entries)
	}
}

// 监听 0.0.0.0 又不设认证必须拒绝:等于把节点开放给整个局域网。
func TestParseAnyListenRequiresAuth(t *testing.T) {
	_, err := Parse(obj("enabled", true, "listen", "0.0.0.0"))
	if err == nil {
		t.Fatal("0.0.0.0 没认证应该报错")
	}
	if !strings.Contains(err.Error(), "认证") {
		t.Errorf("错误信息应说明认证:%v", err)
	}

	// 设了认证就能过
	_, err = Parse(obj("enabled", true, "listen", "0.0.0.0",
		"users", []any{obj("username", "u", "password", "p")}))
	if err != nil {
		t.Fatalf("带认证不该报错:%v", err)
	}
}

func TestParseAnyListenEmptyAuthRejected(t *testing.T) {
	_, err := Parse(obj("listen", "0.0.0.0",
		"users", []any{obj("username", "", "password", "p")}))
	if err == nil {
		t.Fatal("空用户名应该报错")
	}
}

func TestParsePortRange(t *testing.T) {
	for _, p := range []any{0.0, 65536.0, -1.0} {
		_, err := Parse(obj("entries", []any{obj("tag", "n1", "port", p)}))
		if err == nil {
			t.Errorf("端口 %v 应该被拒绝", p)
		}
	}
	if _, err := Parse(obj("entries", []any{obj("tag", "n1", "port", 8001.0)})); err != nil {
		t.Errorf("端口 8001 应该合法:%v", err)
	}
	// 小数端口不行
	if _, err := Parse(obj("entries", []any{obj("tag", "n1", "port", 8001.5)})); err == nil {
		t.Error("小数端口应该被拒绝")
	}
}

func TestParseDuplicateTag(t *testing.T) {
	_, err := Parse(obj("entries", []any{
		obj("tag", "n1", "port", 8001.0),
		obj("tag", "n1", "port", 8002.0),
	}))
	if err == nil {
		t.Fatal("同一节点两个条目应该报错")
	}
	if !strings.Contains(err.Error(), "同一个节点") {
		t.Errorf("错误信息不对:%v", err)
	}
}

func TestParseDuplicatePort(t *testing.T) {
	_, err := Parse(obj("entries", []any{
		obj("tag", "n1", "port", 8001.0),
		obj("tag", "n2", "port", 8001.0),
	}))
	if err == nil {
		t.Fatal("两个启用条目同端口应该报错")
	}
	if !strings.Contains(err.Error(), "重复") {
		t.Errorf("错误信息不对:%v", err)
	}
}

// 停用的条目保留端口号但不监听,不该参与端口冲突判断。
func TestParseDisabledEntryDoesNotOccupyPort(t *testing.T) {
	_, err := Parse(obj("entries", []any{
		obj("tag", "n1", "port", 8001.0, "enabled", false),
		obj("tag", "n2", "port", 8001.0),
	}))
	if err != nil {
		t.Fatalf("停用条目不占端口,不该报错:%v", err)
	}
}

func TestParseTagRejectsBadChars(t *testing.T) {
	for _, tag := range []string{"a,b", "a:b", "a\"b", "a{b}"} {
		_, err := Parse(obj("entries", []any{obj("tag", tag, "port", 8001.0)}))
		if err == nil {
			t.Errorf("节点名 %q 应该被拒绝", tag)
		}
	}
}

func TestParseMaxEntries(t *testing.T) {
	items := make([]any, 0, MaxEntries+1)
	for i := 0; i <= MaxEntries; i++ {
		items = append(items, obj("tag", "n"+string(rune('a'+i%26))+string(rune('a'+i/26)), "port", 8001+i))
	}
	_, err := Parse(obj("entries", items))
	if err == nil {
		t.Fatalf("%d 个条目应该被拒绝", MaxEntries+1)
	}
	if !strings.Contains(err.Error(), "最多 500 个") {
		t.Errorf("错误信息应写明上限:%v", err)
	}
}

func TestNextPort(t *testing.T) {
	cfg, _ := Parse(obj("entries", []any{
		obj("tag", "n1", "port", 8001.0),
		obj("tag", "n2", "port", 8003.0),
	}))
	if got := cfg.NextPort(); got != 8002 {
		t.Errorf("NextPort = %d,应为 8002(补空号)", got)
	}

	// 空配置从起点开始
	empty, _ := Parse(obj("enabled", true))
	if got := empty.NextPort(); got != StartPort {
		t.Errorf("空配置 NextPort = %d,应为 %d", got, StartPort)
	}
}

// 端口一旦分配就持久保存:重复调用不会因为条目顺序变化而给出不同结果。
func TestNextPortStable(t *testing.T) {
	cfg, _ := Parse(obj("entries", []any{
		obj("tag", "n1", "port", 8001.0),
	}))
	first := cfg.NextPort()
	second := cfg.NextPort()
	if first != second {
		t.Errorf("NextPort 不稳定:%d != %d", first, second)
	}
}

func TestCheckPortsAgainst(t *testing.T) {
	cfg, _ := Parse(obj("entries", []any{
		obj("tag", "n1", "port", 7853.0),
		obj("tag", "n2", "port", 8001.0),
	}))
	msgs := cfg.CheckPortsAgainst(map[int]string{7853: "DNS 入站"})
	if len(msgs) != 1 {
		t.Fatalf("应该只有 1 条冲突:%v", msgs)
	}
	if !strings.Contains(msgs[0], "7853") || !strings.Contains(msgs[0], "DNS 入站") {
		t.Errorf("冲突描述不对:%v", msgs[0])
	}
}

func TestEnabledEntries(t *testing.T) {
	cfg, _ := Parse(obj("entries", []any{
		obj("tag", "n1", "port", 8001.0),
		obj("tag", "n2", "port", 8002.0, "enabled", false),
	}))
	on := cfg.EnabledEntries()
	if len(on) != 1 || on[0].Tag != "n1" {
		t.Errorf("启用条目 = %v", on)
	}
}

func TestNilConfig(t *testing.T) {
	cfg, err := Parse(nil)
	if err != nil {
		t.Fatalf("nil 不该报错:%v", err)
	}
	if cfg.Enabled || len(cfg.Entries) != 0 {
		t.Errorf("nil 应该得到空配置:%+v", cfg)
	}
}

// 固定端口不能被节点端口占用。
func TestReservedPortsFixed(t *testing.T) {
	r := FixedPorts()
	for _, p := range []int{53, 3036, 7853, 7854, 7855, 7891, 9095} {
		if _, has := r[p]; !has {
			t.Errorf("固定端口 %d 应在占用表里", p)
		}
	}
}

// 共享网络入口的端口也要算进来;停用的入口不算。
func TestReservedPortsWithServers(t *testing.T) {
	servers := []map[string]any{
		{"port": float64(1080), "enabled": true},
		{"port": float64(1081), "enabled": false},
		{"port": float64(1082)},
	}
	r := ReservedPorts(servers)
	if use, has := r[1080]; !has || use != "共享网络入口" {
		t.Errorf("启用的入口端口应占用:%v", r[1080])
	}
	if _, has := r[1081]; has {
		t.Error("停用的入口不该占用端口")
	}
	if _, has := r[1082]; !has {
		t.Error("没写 enabled 的入口按启用算")
	}
}

// 端到端:节点端口撞固定端口,CheckPortsAgainst 要报出来。
func TestCheckPortsAgainstFixedPort(t *testing.T) {
	cfg, err := Parse(obj("enabled", true, "entries", []any{
		obj("tag", "n1", "port", 7853.0),
	}))
	if err != nil {
		t.Fatal(err)
	}
	msgs := cfg.CheckPortsAgainst(FixedPorts())
	if len(msgs) != 1 || !strings.Contains(msgs[0], "7853") {
		t.Errorf("应报端口冲突:%v", msgs)
	}
}
