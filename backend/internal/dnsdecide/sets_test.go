package dnsdecide

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// resetSetCache 清掉包级共享的解码缓存(测试之间互不影响)。
func resetSetCache(t *testing.T) {
	t.Helper()
	setCacheMu.Lock()
	setCacheItems = nil
	setCacheBytes = 0
	setInflight = nil
	setSweepGen++
	if setSweepTimer != nil {
		setSweepTimer.Stop()
		setSweepTimer = nil
	}
	setCacheMu.Unlock()
}

// setTestCacheTTL 在测试里改 TTL:和 sweep 回调读 setCacheTTL 一样在 setCacheMu 下,
// 免得 -race 把定时器回调和测试里的赋值判成数据竞争。
func setTestCacheTTL(t *testing.T, d time.Duration) {
	t.Helper()
	setCacheMu.Lock()
	old := setCacheTTL
	setCacheTTL = d
	setCacheMu.Unlock()
	t.Cleanup(func() {
		setCacheMu.Lock()
		setCacheTTL = old
		setCacheMu.Unlock()
	})
}

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFileSetsSourceAndInline(t *testing.T) {
	dir := t.TempDir()
	src := write(t, dir, "a.json", `{"version":3,"rules":[
	  {"domain":["exact.test"],"domain_suffix":["suffix.test"],"domain_keyword":["kw"],"domain_regex":["^re-\\d+\\.test$"]},
	  {"domain_suffix":[".dot.test"]}
	]}`)
	f := &FileSets{Defs: map[string]SetDef{
		"src":    {Type: "local", Format: "source", Path: src},
		"inline": {Type: "inline", Rules: []any{map[string]any{"domain_suffix": []any{"in.test"}}}},
	}}
	ctx := context.Background()
	for _, c := range []struct {
		tag, d string
		want   bool
	}{
		{"src", "exact.test", true}, {"src", "x.exact.test", false}, {"src", "a.suffix.test", true}, {"src", "suffix.test", true},
		{"src", "myKW.example", false /* 关键字按小写比,d 已是小写才会传进来 */}, {"src", "mykw.example", true},
		{"src", "re-42.test", true}, {"src", "re-x.test", false}, {"src", "dot.test", false}, {"src", "a.dot.test", true},
		{"inline", "a.in.test", true}, {"inline", "out.test", false},
	} {
		got, err := f.Match(ctx, c.tag, c.d)
		if err != nil || got != c.want {
			t.Errorf("%s %s = %v, %v; want %v", c.tag, c.d, got, err, c.want)
		}
	}
}

func TestFileSetsPartialRules(t *testing.T) {
	dir := t.TempDir()
	// geoip 一类:只有 IP 条件 → 对只有域名的查询判断不了
	ip := write(t, dir, "ip.json", `{"version":3,"rules":[{"ip_cidr":["1.0.0.0/8"]}]}`)
	// 域名和 IP 条件同时出现(「且」):域名命中也不能说整条命中
	mixed := write(t, dir, "mixed.json", `{"version":3,"rules":[{"domain":["a.test"],"ip_cidr":["1.0.0.0/8"]},{"domain":["b.test"]}]}`)
	logical := write(t, dir, "logical.json", `{"version":3,"rules":[{"type":"logical","mode":"and","rules":[{"domain":["a.test"]}]}]}`)
	f := &FileSets{Defs: map[string]SetDef{
		"ip": {Type: "local", Format: "source", Path: ip}, "mixed": {Type: "local", Format: "source", Path: mixed},
		"logical": {Type: "local", Format: "source", Path: logical},
	}}
	ctx := context.Background()
	if _, err := f.Match(ctx, "ip", "a.test"); !errors.Is(err, ErrUnknownSet) {
		t.Errorf("只有 IP 条件应该判断不了: %v", err)
	}
	if ok, err := f.Match(ctx, "mixed", "b.test"); err != nil || !ok { // 纯域名那条命中就是命中
		t.Errorf("纯域名规则命中应该直接算命中: %v %v", ok, err)
	}
	if _, err := f.Match(ctx, "mixed", "a.test"); !errors.Is(err, ErrUnknownSet) {
		t.Errorf("带 IP 条件的规则里的域名不能当命中: %v", err)
	}
	if _, err := f.Match(ctx, "logical", "a.test"); !errors.Is(err, ErrUnknownSet) {
		t.Errorf("逻辑规则判断不了: %v", err)
	}
}

func TestFileSetsFailureModes(t *testing.T) {
	dir := t.TempDir()
	bad := write(t, dir, "bad.json", "{坏了")
	f := &FileSets{Defs: map[string]SetDef{
		"missing": {Type: "local", Format: "source", Path: filepath.Join(dir, "nope.json")},
		"bad":     {Type: "local", Format: "source", Path: bad},
		"remote":  {Type: "remote", Path: "https://x"},
		"nopath":  {Type: "local"},
		"dir":     {Type: "local", Format: "source", Path: dir},
	}}
	for _, tag := range []string{"missing", "bad", "remote", "nopath", "dir", "not-in-config"} {
		_, err := f.Match(context.Background(), tag, "a.test")
		if !errors.Is(err, ErrUnknownSet) {
			t.Errorf("%s 应该是 ErrUnknownSet: %v", tag, err)
		}
	}
}

func TestFileSetsCacheFollowsFileChanges(t *testing.T) {
	resetSetCache(t)
	dir := t.TempDir()
	p := write(t, dir, "s.json", `{"rules":[{"domain":["old.test"]}]}`)
	f := &FileSets{Defs: map[string]SetDef{"s": {Type: "local", Format: "source", Path: p}}}
	ctx := context.Background()
	if ok, _ := f.Match(ctx, "s", "old.test"); !ok {
		t.Fatal("old 应该命中")
	}
	// 改写文件(大小和时间都变)后下一次要读到新内容
	write(t, dir, "s.json", `{"rules":[{"domain":["new-domain.test"]}]}`)
	later := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(p, later, later)
	if ok, _ := f.Match(ctx, "s", "old.test"); ok {
		t.Error("文件变了,旧内容不该还在")
	}
	if ok, _ := f.Match(ctx, "s", "new-domain.test"); !ok {
		t.Error("应该读到新内容")
	}
	if n := f.cacheLen(); n != 1 {
		t.Errorf("同一个文件只留一份缓存: %d", n)
	}
}

func TestFileSetsCacheNoCountLimit(t *testing.T) {
	resetSetCache(t)
	dir := t.TempDir()
	defs := map[string]SetDef{}
	for i := 0; i < 10; i++ {
		name := string(rune('a'+i)) + ".json"
		defs[name] = SetDef{Type: "local", Format: "source", Path: write(t, dir, name, `{"rules":[]}`)}
	}
	f := &FileSets{Defs: defs}
	for tag := range defs {
		_, _ = f.Match(context.Background(), tag, "x.test")
	}
	if n := f.cacheLen(); n != 10 {
		t.Errorf("缓存不应有条数上限(对齐 462 的 Map): %d", n)
	}
	if !f.sweepTimerActive() {
		t.Error("有缓存时应挂 TTL sweep 定时器")
	}
}

// 内存封顶只是保险:超过时丢最久没用到的,不是按条数丢。
func TestFileSetsCacheMemoryCapEvicts(t *testing.T) {
	resetSetCache(t)
	dir := t.TempDir()
	defs := map[string]SetDef{}
	for i := 0; i < 5; i++ {
		name := string(rune('a'+i)) + ".json"
		defs[name] = SetDef{Type: "local", Format: "source", Path: write(t, dir, name, `{"rules":[{"domain":["x.test"]}]}`)}
	}
	f := &FileSets{Defs: defs, CacheBytes: 100}
	for tag := range defs {
		_, _ = f.Match(context.Background(), tag, "x.test")
	}
	if b := f.cacheBytesUsed(); b > 100 {
		t.Errorf("缓存字节应受上限约束: %d", b)
	}
	if n := f.cacheLen(); n == 0 || n >= 5 {
		t.Errorf("应只保留上限内的几份: %d", n)
	}
}

// 10 分钟 TTL:到点 sweep 清掉,之后重新读文件。
func TestFileSetsCacheTTLExpires(t *testing.T) {
	resetSetCache(t)
	setTestCacheTTL(t, 20*time.Millisecond)
	dir := t.TempDir()
	p := write(t, dir, "s.json", `{"rules":[{"domain":["a.test"]}]}`)
	f := &FileSets{Defs: map[string]SetDef{"s": {Type: "local", Format: "source", Path: p}}}
	if ok, _ := f.Match(context.Background(), "s", "a.test"); !ok {
		t.Fatal("应命中")
	}
	time.Sleep(30 * time.Millisecond)
	if n := f.sweepExpired(); n != 0 {
		t.Errorf("过期条目应被清掉: %d", n)
	}
	write(t, dir, "s.json", `{"rules":[{"domain":["b.test"]}]}`)
	if ok, _ := f.Match(context.Background(), "s", "b.test"); !ok {
		t.Error("过期后应重新读文件")
	}
}

// 用假的 sing-box(一个 shell 脚本)检验解码二进制规则集时的调用方式:rule-set decompile --output <文件> <规则集>。
func TestFileSetsBinaryViaFakeSingBox(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本当假 sing-box,Windows 上跳过")
	}
	resetSetCache(t)
	t.Cleanup(func() { resetSetCache(t) })
	dir := t.TempDir()
	srs := write(t, dir, "geosite-x.srs", "SRS-binary-placeholder")
	script := write(t, dir, "fake-sing-box", `#!/bin/sh
[ "$1" = rule-set ] && [ "$2" = decompile ] && [ "$3" = --output ] || { echo "bad args: $*" >&2; exit 2; }
grep -q SRS-binary-placeholder "$5" || { echo "bad input" >&2; exit 3; }
printf '{"version":3,"rules":[{"domain_suffix":["from-binary.test"]}]}' > "$4"
`)
	if err := os.Chmod(script, 0o700); err != nil {
		t.Fatal(err)
	}
	f := &FileSets{SingBox: script, TmpDir: dir, Defs: map[string]SetDef{"x": {Type: "local", Format: "binary", Path: srs}}}
	if ok, err := f.Match(context.Background(), "x", "a.from-binary.test"); err != nil || !ok {
		t.Fatalf("%v %v", ok, err)
	}
	// 解码用的临时目录用完要清掉
	left, _ := filepath.Glob(filepath.Join(dir, "dnsdecide-*"))
	if len(left) != 0 {
		t.Errorf("临时目录没清: %v", left)
	}
	// 解码缓存是包级共享的(按规则集文件 path+size+mtime 认,不认 sing-box 路径):
	// 换一套假 sing-box 之前先清掉上一段写进去的成功缓存,否则这里直接命中缓存、测不到失败分支。
	resetSetCache(t)
	// sing-box 解码失败:判断不了,错误信息里不带路径
	f2 := &FileSets{SingBox: write(t, dir, "failing", "#!/bin/sh\necho boom >&2\nexit 1\n"), Defs: f.Defs}
	_ = os.Chmod(f2.SingBox, 0o700)
	_, err := f2.Match(context.Background(), "x", "a.test")
	if !errors.Is(err, ErrUnknownSet) || strings.Contains(err.Error(), dir) {
		t.Errorf("解码失败应该是 ErrUnknownSet 且不带路径: %v", err)
	}
	// 没有 sing-box
	resetSetCache(t)
	f3 := &FileSets{SingBox: filepath.Join(dir, "does-not-exist"), Defs: f.Defs}
	if _, err := f3.Match(context.Background(), "x", "a.test"); !errors.Is(err, ErrUnknownSet) {
		t.Errorf("没有 sing-box: %v", err)
	}
}

func TestSetDefsFromConfig(t *testing.T) {
	defs := SetDefsFromConfig(map[string]any{"route": map[string]any{"rule_set": []any{
		map[string]any{"tag": "a", "type": "local", "format": "binary", "path": "/r/a.srs"},
		map[string]any{"tag": "b", "type": "inline", "rules": []any{map[string]any{"domain": []any{"x"}}}},
		map[string]any{"type": "local"}, // 没有 tag:忽略
	}}})
	if len(defs) != 2 || defs["a"].Path != "/r/a.srs" || defs["a"].Format != "binary" || len(defs["b"].Rules) != 1 {
		t.Errorf("%+v", defs)
	}
	if len(SetDefsFromConfig(map[string]any{})) != 0 {
		t.Error("没有 route 应该是空")
	}
}

// 热切换开关「开」时落盘的规则集只写了 network: [tcp, udp](singbox 的 flipFlagOnSource),它对任何 TCP / UDP 连接都成立;
// 「关」时写一个永不命中的域名。两种都要能被正确判断,而不是报「判断不了」。
func TestFileSetsMatchAll(t *testing.T) {
	dir := t.TempDir()
	on := write(t, dir, "on.json", `{"version":3,"rules":[{"network":["tcp","udp"]}]}`)
	off := write(t, dir, "off.json", `{"version":3,"rules":[{"domain":["obflip-off.invalid"]}]}`)
	f := &FileSets{Defs: map[string]SetDef{
		"on":  {Type: "local", Format: "source", Path: on},
		"off": {Type: "local", Format: "source", Path: off},
	}}
	ctx := context.Background()
	b := f.Bind(f.Defs)
	for _, d := range []string{"example.com", "a.b.test", "xn--abc.test"} {
		if ok, err := f.Match(ctx, "on", d); err != nil || !ok {
			t.Errorf("开:%s 应命中: ok=%v err=%v", d, ok, err)
		}
		if ok, err := f.Match(ctx, "off", d); err != nil || ok {
			t.Errorf("关:%s 不该命中也不该报错: ok=%v err=%v", d, ok, err)
		}
	}
	if ok, err := b.MatchIP(ctx, "on", netip.MustParseAddr("203.0.113.9")); err != nil || !ok {
		t.Errorf("开:IP 应命中: ok=%v err=%v", ok, err)
	}
	if ok, err := b.MatchIP(ctx, "on", netip.MustParseAddr("2001:db8::1")); err != nil || !ok {
		t.Errorf("开:IPv6 应命中: ok=%v err=%v", ok, err)
	}
	if ok, err := b.MatchIP(ctx, "off", netip.MustParseAddr("203.0.113.9")); err != nil || ok {
		t.Errorf("关:IP 不该命中也不该报错: ok=%v err=%v", ok, err)
	}
}

func TestIsMatchAllShapes(t *testing.T) {
	cases := []struct {
		name string
		rule map[string]any
		want bool
	}{
		{"tcp+udp", map[string]any{"network": []any{"tcp", "udp"}}, true},
		{"顺序和大小写不论", map[string]any{"network": []any{"UDP", "Tcp"}}, true},
		{"带空条件键也算只有 network", map[string]any{"network": []any{"tcp", "udp"}, "domain": []any{}}, true},
		{"只列 tcp:取决于连接,不算", map[string]any{"network": []any{"tcp"}}, false},
		{"只列 udp:不算", map[string]any{"network": []any{"udp"}}, false},
		{"network 是单个字符串:不算", map[string]any{"network": "tcp"}, false},
		{"还带别的条件:不算", map[string]any{"network": []any{"tcp", "udp"}, "domain": []any{"a.test"}}, false},
		{"带端口:不算", map[string]any{"network": []any{"tcp", "udp"}, "port": []any{443.0}}, false},
		{"没有 network:不算", map[string]any{"domain": []any{"a.test"}}, false},
		{"空规则:不算", map[string]any{}, false},
	}
	for _, c := range cases {
		if got := isMatchAll(c.rule); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}

	// 不算「匹配一切」的 network 规则仍按原来的办法:对域名判断不了
	m := compile([]any{map[string]any{"network": []any{"udp"}}})
	if m.all || !m.partial {
		t.Errorf("只有 udp 应是 partial 而不是 all: %+v", m)
	}
	// invert 的优先:反过来写的 network 规则不是「匹配一切」
	m = compile([]any{map[string]any{"network": []any{"tcp", "udp"}, "invert": true}})
	if m.all || !m.partial {
		t.Errorf("invert 不该算 all: %+v", m)
	}
	// 与别的规则并存:all 为真,别的规则照常收集
	m = compile([]any{map[string]any{"domain": []any{"a.test"}}, map[string]any{"network": []any{"tcp", "udp"}}})
	if !m.all || !m.has("a.test") || !m.has("whatever.test") {
		t.Errorf("并存: %+v", m)
	}
}

// 解码失败也缓存(462 index===null 也记下):同一份文件没变就不再重复起 sing-box。
func TestFileSetsCachesFailure(t *testing.T) {
	resetSetCache(t)
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本当假 sing-box,Windows 上跳过")
	}
	dir := t.TempDir()
	srs := write(t, dir, "x.srs", "SRS")
	counter := filepath.Join(dir, "count")
	script := write(t, dir, "fake-fail", "#!/bin/sh\necho x >> "+counter+"\nexit 1\n")
	if err := os.Chmod(script, 0o700); err != nil {
		t.Fatal(err)
	}
	f := &FileSets{SingBox: script, TmpDir: dir, Defs: map[string]SetDef{"x": {Type: "local", Format: "binary", Path: srs}}}
	for i := 0; i < 3; i++ {
		if _, err := f.Match(context.Background(), "x", "a.test"); !errors.Is(err, ErrUnknownSet) {
			t.Fatalf("应报 ErrUnknownSet: %v", err)
		}
	}
	b, _ := os.ReadFile(counter)
	if got := strings.Count(strings.TrimSpace(string(b)), "x"); got != 1 {
		t.Errorf("失败结果也应缓存,decompile 只应起 1 次: %d", got)
	}
}

// 同一份文件并发查询只解一次(singleflight)。
func TestFileSetsSingleflight(t *testing.T) {
	resetSetCache(t)
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本当假 sing-box,Windows 上跳过")
	}
	dir := t.TempDir()
	srs := write(t, dir, "x.srs", "SRS")
	counter := filepath.Join(dir, "count")
	script := write(t, dir, "fake-sb", "#!/bin/sh\necho x >> "+counter+"\nsleep 0.3\nprintf '{\"version\":3,\"rules\":[{\"domain_suffix\":[\"sf.test\"]}]}' > \"$4\"\n")
	if err := os.Chmod(script, 0o700); err != nil {
		t.Fatal(err)
	}
	f := &FileSets{SingBox: script, TmpDir: dir, Defs: map[string]SetDef{"x": {Type: "local", Format: "binary", Path: srs}}}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, err := f.Match(context.Background(), "x", "a.sf.test"); err != nil || !ok {
				t.Errorf("应命中: %v %v", ok, err)
			}
		}()
	}
	wg.Wait()
	b, _ := os.ReadFile(counter)
	if got := strings.Count(strings.TrimSpace(string(b)), "x"); got != 1 {
		t.Errorf("并发 8 次只应解 1 次: %d", got)
	}
}

// 规则集重编后(文件大小/时间变了)查询要拿到新内容。
func TestFileSetsRecompiledRuleSetGetsNewContent(t *testing.T) {
	resetSetCache(t)
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本当假 sing-box,Windows 上跳过")
	}
	dir := t.TempDir()
	srs := write(t, dir, "x.srs", "SRS-OLD")
	script := write(t, dir, "fake-sb", `#!/bin/sh
if grep -q SRS-OLD "$5"; then
  printf '{"version":3,"rules":[{"domain_suffix":["old-domain.test"]}]}' > "$4"
else
  printf '{"version":3,"rules":[{"domain_suffix":["new-domain.test"]}]}' > "$4"
fi
`)
	if err := os.Chmod(script, 0o700); err != nil {
		t.Fatal(err)
	}
	f := &FileSets{SingBox: script, TmpDir: dir, Defs: map[string]SetDef{"x": {Type: "local", Format: "binary", Path: srs}}}
	ctx := context.Background()
	if ok, _ := f.Match(ctx, "x", "a.old-domain.test"); !ok {
		t.Fatal("旧内容应命中")
	}
	write(t, dir, "x.srs", "SRS-NEW-CONTENT")
	later := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(srs, later, later)
	if ok, _ := f.Match(ctx, "x", "a.old-domain.test"); ok {
		t.Error("重编后旧内容不该还在")
	}
	if ok, _ := f.Match(ctx, "x", "a.new-domain.test"); !ok {
		t.Error("重编后应读到新内容")
	}
}
