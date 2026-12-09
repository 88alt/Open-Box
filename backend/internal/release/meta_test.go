package release

import (
	"os"
	"path/filepath"
	"testing"
)

func writeMeta(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// 正常包:版本与构建时间都从 meta.json 读,和二进制里注入的值无关。
func TestReadMetaFromInstallRoot(t *testing.T) {
	dir := t.TempDir()
	writeMeta(t, dir, `{"version":"v1.1.524","builtAt":"2026-12-09T08:26:38Z","arch":"x64"}`)

	m, ok := ReadMeta(dir)
	if !ok {
		t.Fatal("应当读到 meta.json")
	}
	if m.Version != "v1.1.524" || m.BuiltAt != "2026-12-09T08:26:38Z" {
		t.Fatalf("读到的版本不对:%+v", m)
	}
}

// 版本号两侧的空白、以及字段缺失:版本有值就认,构建时间空着也行。
func TestReadMetaTrimsAndToleratesMissingBuiltAt(t *testing.T) {
	dir := t.TempDir()
	writeMeta(t, dir, `{"version":"  v1.1.524\n"}`)

	m, ok := ReadMeta(dir)
	if !ok || m.Version != "v1.1.524" || m.BuiltAt != "" {
		t.Fatalf("应当读到并去掉空白:%+v ok=%v", m, ok)
	}
}

// 没有文件 / 没有安装根 / JSON 坏了 / 版本是空的:全部 ok = false,调用方回落编译注入值。
func TestReadMetaFallbacks(t *testing.T) {
	dir := t.TempDir()

	if _, ok := ReadMeta(dir); ok {
		t.Error("没有 meta.json 时不该认")
	}
	if _, ok := ReadMeta(""); ok {
		t.Error("没有安装根时不该认")
	}

	writeMeta(t, dir, `{"version":`)
	if _, ok := ReadMeta(dir); ok {
		t.Error("JSON 坏了时不该认")
	}

	writeMeta(t, dir, `{"version":"   ","builtAt":"2026-12-09T08:26:38Z"}`)
	if _, ok := ReadMeta(dir); ok {
		t.Error("版本号为空时不该认")
	}
}
