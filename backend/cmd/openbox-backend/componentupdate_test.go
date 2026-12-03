package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func shaOf(t *testing.T, b []byte) string {
	t.Helper()
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// 组件内容与清单一致 → reuse;不一致或缺失 → download。
// 这个判断决定 update.sh 升级时要不要重新下载 mihomo 内核:
// 判错成 reuse 会让新版本带着旧内核跑,判错成 download 只是多下一次。
func TestComponentUpToDate(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := []byte("mihomo-binary")
	if err := os.WriteFile(filepath.Join(root, "bin", "mihomo"), content, 0o755); err != nil {
		t.Fatal(err)
	}
	good := shaOf(t, content)

	if !componentUpToDate(root, componentRef{Files: map[string]string{"bin/mihomo": good}}) {
		t.Fatal("内容一致时应判 up-to-date")
	}
	if componentUpToDate(root, componentRef{Files: map[string]string{"bin/mihomo": good + "0"}}) {
		t.Fatal("sha 不一致时应判需要下载")
	}
	if componentUpToDate(root, componentRef{Files: map[string]string{"bin/sing-box": good}}) {
		t.Fatal("文件不存在时应判需要下载")
	}
	// 清单没写 files:不猜,一律按需要下载处理
	if componentUpToDate(root, componentRef{}) {
		t.Fatal("清单没列文件时不该判 up-to-date")
	}
}

// 上游清单写 x64 / arm64,本程序内部用 amd64 / arm64,要能对上。
func TestArchMatches(t *testing.T) {
	yes := [][2]string{
		{"x64", "amd64"}, {"x86_64", "amd64"}, {"arm64", "arm64"},
		{"aarch64", "arm64"}, {"amd64", "amd64"},
	}
	for _, c := range yes {
		if !archMatches(c[0], c[1]) {
			t.Errorf("%q 与 %q 应视为同一架构", c[0], c[1])
		}
	}
	if archMatches("x64", "arm64") {
		t.Error("x64 与 arm64 不该视为同一架构")
	}
}
