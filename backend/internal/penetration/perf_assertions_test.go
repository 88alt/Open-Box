package penetration

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/dnsdecide"
	"github.com/timeflysoon/Open-Box/backend/internal/routedecide"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

// TestPerfPenetrationDecompileBudget 对应第二期第 6 条性能回归的第①项：
// 固定配置跑一次 penetration，断言 decompile 子进程数与总耗时上限。
// 用假 sing-box 做固定 .srs fixture，不依赖真机；CI Linux 必跑，Windows 跳过。
func TestPerfPenetrationDecompileBudget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本当假 sing-box，Windows 上跳过；CI Linux 必跑")
	}
	dir := t.TempDir()
	srs := filepath.Join(dir, "geosite-cn.srs")
	if err := os.WriteFile(srs, []byte("SRS-BINARY-FIXTURE"), 0o600); err != nil {
		t.Fatal(err)
	}
	counter := filepath.Join(dir, "decompile-count")
	script := filepath.Join(dir, "fake-sing-box")
	counterQ := strings.ReplaceAll(counter, "\\", "\\\\")
	scriptBody := `#!/bin/sh
[ "$1" = rule-set ] && [ "$2" = decompile ] && [ "$3" = --output ] || exit 2
printf x >> ` + counterQ + `
sleep 0.02
printf '{"version":3,"rules":[{"domain_suffix":["openai.com","chat.openai.com"]}]}' > "$4"
`
	if err := os.WriteFile(script, []byte(scriptBody), 0o700); err != nil {
		t.Fatal(err)
	}

	cfgJSON := `{
 "route": {"final":"其他","rule_set":[
   {"tag":"geosite-cn","type":"local","format":"binary","path":` + string(mustJSONPath(srs)) + `}
 ],"rules":[{"rule_set":["geosite-cn"],"outbound":"AI"}]},
 "outbounds":[{"tag":"direct","type":"direct"},{"tag":"AI","type":"selector"},{"tag":"其他","type":"selector"}]
}`
	s := &Service{
		Config: func() (map[string]any, error) { return mustJSONMap(t, cfgJSON), nil },
		Sets: func(map[string]any) routedecide.Sets {
			return (&dnsdecide.FileSets{SingBox: script, TmpDir: dir}).Bind(dnsdecide.SetDefsFromConfig(mustJSONMap(t, cfgJSON)))
		},
		Proxies: func(context.Context) ([]singbox.KernelProxy, error) {
			return []singbox.KernelProxy{{Name: "其他", Now: "direct"}, {Name: "direct"}}, nil
		},
	}

	maxDecompiles := perfEnvInt("PERF_PENETRATION_MAX_DECOMPILES", 1)
	limit := time.Duration(perfEnvInt("PERF_PENETRATION_MAX_MS", 5000)) * time.Millisecond

	start := time.Now()
	first, err := s.Query(context.Background(), "chat.openai.com")
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("penetration 查询失败: %v", err)
	}
	if first.Matched == nil || first.Matched.Outbound != "AI" {
		t.Fatalf("固定配置应命中 geosite-cn→AI: %+v", first.Matched)
	}
	firstCount := countFileLines(counter)
	if firstCount < 1 {
		t.Fatalf("penetration 固定配置没有触发规则集 decompile: count=%d", firstCount)
	}
	if firstCount > maxDecompiles {
		t.Fatalf("penetration 固定配置 decompile 子进程数=%d，超过上限 %d（计数文件 %s）", firstCount, maxDecompiles, counter)
	}
	if elapsed > limit {
		t.Fatalf("penetration 固定配置耗时 %s，超过上限 %s（decompile 子进程=%d）", elapsed, limit, firstCount)
	}

	if _, err := s.Query(context.Background(), "chat.openai.com"); err != nil {
		t.Fatalf("第二次 penetration 查询失败: %v", err)
	}
	if got := countFileLines(counter); got != firstCount {
		t.Fatalf("第二次查询应命中规则集解码缓存，decompile 共 %d 次，首次 %d 次", got, firstCount)
	}
	t.Logf("penetration perf: decompile=%d elapsed=%s limit=%s", countFileLines(counter), elapsed, limit)
}

func perfEnvInt(name string, def int) int {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func countFileLines(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	return len(strings.TrimSpace(string(b)))
}

func mustJSONPath(p string) []byte {
	b, _ := json.Marshal(p)
	return b
}

func mustJSONMap(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}
