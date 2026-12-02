package system

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestReadRouterKernel(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "router-kernel")

	// 文件不存在、路径为空:都是 sing-box
	for _, path := range []string{p, ""} {
		if k, err := ReadRouterKernel(path); err != nil || k != KernelSingBox {
			t.Fatalf("%q: %q %v", path, k, err)
		}
	}
	// 合法内容(含结尾换行和空白)
	for in, want := range map[string]string{"sing-box": KernelSingBox, "mihomo\n": KernelMihomo, "  mihomo \r\n": KernelMihomo} {
		if err := os.WriteFile(p, []byte(in), 0o600); err != nil {
			t.Fatal(err)
		}
		if k, err := ReadRouterKernel(p); err != nil || k != want {
			t.Fatalf("%q: %q %v", in, k, err)
		}
	}
	// 无效内容(包括空文件)
	for _, in := range []string{"", "clash", "Mihomo", "sing-box mihomo"} {
		if err := os.WriteFile(p, []byte(in), 0o600); err != nil {
			t.Fatal(err)
		}
		if k, err := ReadRouterKernel(p); !errors.Is(err, ErrInvalidRouterKernel) || k != "" {
			t.Fatalf("%q 应无效: %q %v", in, k, err)
		}
	}
	// 其它读错误(路径是目录)不能当成「没有选择」
	if _, err := ReadRouterKernel(dir); err == nil || errors.Is(err, ErrInvalidRouterKernel) {
		t.Fatalf("目录应报读取错误: %v", err)
	}
}

func TestKernelPaths(t *testing.T) {
	p := Paths{ConfigDir: filepath.Join("etc", "ob"), DataDir: filepath.Join("var", "ob")}
	for got, want := range map[string]string{
		p.RouterKernelFile():      filepath.Join("etc", "ob", "router-kernel"),
		p.SingBoxConfigFile():     filepath.Join("etc", "ob", "config.json"),
		p.MihomoConfigFile():      filepath.Join("etc", "ob", "mihomo.yaml"),
		p.MihomoEntryBypassFile(): filepath.Join("etc", "ob", "mihomo-entry-bypass.nft"),
		p.MihomoDnsmasqFile():     filepath.Join("etc", "ob", "mihomo-dnsmasq"),
		p.MihomoInputsFile():      filepath.Join("etc", "ob", "mihomo.inputs"),
		p.MihomoHome():            filepath.Join("var", "ob", "mihomo"),
	} {
		if got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

// KernelConfigFile 要跟着 router-kernel 走:设备跑 mihomo 时去读 config.json 是读不到的
// (真机现象:每日流量采样每天报一次 WARN)。
func TestKernelConfigFile(t *testing.T) {
	dir := t.TempDir()
	p := Paths{ConfigDir: dir, DataDir: filepath.Join(dir, "data")}
	write := func(kernel string) {
		if err := os.WriteFile(p.RouterKernelFile(), []byte(kernel), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// 没有 router-kernel 文件 = 默认 sing-box
	if got := p.KernelConfigFile(); got != p.SingBoxConfigFile() {
		t.Fatalf("默认应为 sing-box 的 config.json,实际 %q", got)
	}

	write(KernelSingBox)
	if got := p.KernelConfigFile(); got != p.SingBoxConfigFile() {
		t.Fatalf("选 sing-box 时应为 config.json,实际 %q", got)
	}

	write(KernelMihomo)
	if got := p.KernelConfigFile(); got != p.MihomoConfigFile() {
		t.Fatalf("选 mihomo 时应为 mihomo.yaml,实际 %q", got)
	}

	// 内容非法:与 ReadRouterKernel 的口径一致,退回 sing-box 而不是报错
	write("clash")
	if got := p.KernelConfigFile(); got != p.SingBoxConfigFile() {
		t.Fatalf("内核选择无效时应退回 config.json,实际 %q", got)
	}
}

func TestLoadConfigMihomo(t *testing.T) {
	cfg, err := LoadConfig(nil, noEnv, io.Discard)
	if err != nil || cfg.Mihomo != "mihomo" {
		t.Fatalf("默认值: %q %v", cfg.Mihomo, err)
	}
	cfg, err = LoadConfig(nil, func(k string) string {
		if k == EnvMihomo {
			return "/env/mihomo"
		}
		return ""
	}, io.Discard)
	if err != nil || cfg.Mihomo != "/env/mihomo" {
		t.Fatalf("环境变量: %q %v", cfg.Mihomo, err)
	}
	cfg, err = LoadConfig([]string{"-mihomo", "/flag/mihomo"}, noEnv, io.Discard)
	if err != nil || cfg.Mihomo != "/flag/mihomo" {
		t.Fatalf("命令行: %q %v", cfg.Mihomo, err)
	}
	if _, err = LoadConfig([]string{"-mihomo", " "}, noEnv, io.Discard); err == nil {
		t.Fatal("空的 -mihomo 应报错")
	}
}
