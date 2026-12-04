package singbox

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// obflip-byp-<geoip> 是 tun 的 route_exclude_address_set,决定「直连目标不進内核」。
// 以前没人填,只有占位地址,于是 auto_redirect 下直连照样進内核。这里用真实规则库验:
// 部署时按 geoip 的网段重写,而不是保留占位。
func TestFlipBypassFilledFromGeoLibrary(t *testing.T) {
	bin, err := exec.LookPath("sing-box")
	if err != nil {
		t.Skip("没有 sing-box,跳过")
	}
	geo := t.TempDir()
	// 造一份「规则库」:geoip-testfx.srs
	src := filepath.Join(t.TempDir(), "src.json")
	if err := os.WriteFile(src, []byte(`{"version":3,"rules":[{"ip_cidr":["1.2.3.0/24"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(bin, "rule-set", "compile", "--output", filepath.Join(geo, "geoip-testfx.srs"), src).CombinedOutput(); err != nil {
		t.Fatalf("compile: %v %s", err, out)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "flip", "obflip-byp-geoip-testfx.srs")
	cfg := cfgWith(local("obflip-byp-geoip-testfx", "binary", path))

	rep, err := (Files{SingBox: bin, GeoDir: geo}).WriteLocalSetsFlip(context.Background(), cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Missing) != 0 {
		t.Fatalf("不该有缺失: %+v", rep.Missing)
	}
	got := decompile(t, bin, path)
	if !strings.Contains(got, "1.2.3.0/24") {
		t.Errorf("没有写入真实网段: %s", got)
	}
	if strings.Contains(got, "192.0.2.255") {
		t.Errorf("还在用占位: %s", got)
	}
}

// 规则库里没有这个分类时(自定义 / 只在远端有的集合)不能让整次部署失败:
// 写一份占位让内核能起来,面板的入口诊断会如实显示「集合还是空占位」。
func TestFlipBypassMissingTagFallsBackToPlaceholder(t *testing.T) {
	bin, err := exec.LookPath("sing-box")
	if err != nil {
		t.Skip("没有 sing-box,跳过")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "flip", "x.srs")
	cfg := cfgWith(local("obflip-byp-geoip-nothere", "binary", path))
	rep, err := (Files{SingBox: bin, GeoDir: t.TempDir()}).WriteLocalSetsFlip(context.Background(), cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Missing) != 0 {
		t.Fatalf("不该因为缺少可选集合卡住部署: %+v", rep.Missing)
	}
	if got := decompile(t, bin, path); !strings.Contains(got, "192.0.2.255") {
		t.Errorf("没有退回占位: %s", got)
	}
}
