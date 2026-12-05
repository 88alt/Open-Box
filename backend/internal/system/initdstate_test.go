package system

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 分流指纹(routingHash)与别的键共存:读改写不能把 firstLayer / dnsMode 抹掉,读侧拿到的就是写进去的那份。
func TestRoutingHashRecordAndRead(t *testing.T) {
	dir := t.TempDir()
	s := &InitdDNSState{ConfigDir: dir, DataDir: t.TempDir()}
	ctx := context.Background()
	// 没有元数据:读不到(不猜)
	if _, ok := ReadRoutingHash(dir); ok {
		t.Fatal("没有元数据不该拿到指纹")
	}
	if err := s.Prepare(ctx, "dnsmasq"); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordForward(ctx, "dnsmasq", TakeoverPlan{Mode: PlanDomains}, TakeoverPlan{Mode: PlanDomains}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordRoutingHash(ctx, "abc123"); err != nil {
		t.Fatal(err)
	}
	meta := readMeta(t, dir)
	if meta["routingHash"] != "abc123" {
		t.Fatalf("routingHash = %v", meta["routingHash"])
	}
	// 别处的键都还在(读改写)
	if meta["dnsMode"] != "dnsmasq" {
		t.Fatalf("dnsMode 被抹掉了:%v", meta)
	}
	if fl, _ := meta["firstLayer"].(map[string]any); fl == nil || fl["dnsForward"] != "domains" {
		t.Fatalf("firstLayer 被抹掉了:%v", meta["firstLayer"])
	}
	// 再记一次:覆盖成新的
	if err := s.RecordRoutingHash(ctx, "def456"); err != nil {
		t.Fatal(err)
	}
	if got, ok := ReadRoutingHash(dir); !ok || got != "def456" {
		t.Fatalf("ReadRoutingHash = %q, %v", got, ok)
	}
	// 空串:读不到(调用方按「没有记录」处理,不拦)
	if err := s.RecordRoutingHash(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := ReadRoutingHash(dir); ok {
		t.Fatal("空指纹不该算「有记录」")
	}
	// 坏 JSON:读不到
	if err := os.WriteFile(filepath.Join(dir, initdMetaFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := ReadRoutingHash(dir); ok {
		t.Fatal("坏 JSON 不该拿到指纹")
	}
}

// 只写 config.meta.json:三个接管状态文件归 DNSTakeover 管,这里不能删(删了开机就重放不出来)。
func TestInitdDNSStatePrepareKeepsTakeoverFiles(t *testing.T) {
	etc, data := t.TempDir(), t.TempDir()
	s := &InitdDNSState{ConfigDir: etc, DataDir: data}
	for _, n := range []string{"dnsmasq-takeover.txt", "dnsmasq-forward.conf", "dnsmasq-backup.txt"} {
		if err := os.WriteFile(filepath.Join(data, n), []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, mode := range []string{"dnsmasq", "hijack"} {
		if err := s.Prepare(context.Background(), mode); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		b, _ := os.ReadFile(filepath.Join(etc, initdMetaFile))
		// 元数据按上游的 JSON.stringify(…, null, 2) 缩进写;init 脚本用 `"dnsMode": *"…"` 匹配,两种都认
		var meta map[string]any
		if err := json.Unmarshal(b, &meta); err != nil {
			t.Fatalf("config.meta.json 不是合法 JSON:%v(%s)", err, b)
		}
		if meta["dnsMode"] != mode {
			t.Errorf("config.meta.json = %s", b)
		}
		if !strings.Contains(string(b), `"dnsMode": "`+mode+`"`) {
			t.Errorf("init 脚本按 `\"dnsMode\": *\"…\"` 匹配,这份写法它认不出来:%s", b)
		}
		for _, n := range []string{"dnsmasq-takeover.txt", "dnsmasq-forward.conf", "dnsmasq-backup.txt"} {
			if _, err := os.Stat(filepath.Join(data, n)); err != nil {
				t.Errorf("%s 模式不该动 %s: %v", mode, n, err)
			}
		}
	}
}
