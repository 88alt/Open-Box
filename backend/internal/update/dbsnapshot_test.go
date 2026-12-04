package update

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

// 回滚要把快照里的 openbox.sqlite 放回数据目录(state 的上一级),并清掉旧库遗留的 -wal / -shm。
func TestRestoreStateRestoresDB(t *testing.T) {
	dir := t.TempDir()
	stateDir := filepath.Join(dir, "data", "state")
	dataDir := filepath.Dir(stateDir)
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	snap := filepath.Join(dir, "snap.tar.gz")
	f, err := os.Create(snap)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{"openbox.sqlite": "OLD-DB", "legacy.json": "{}"} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	// 升级后的库(带遗留日志)应被换回快照里的那份
	for name, body := range map[string]string{"openbox.sqlite": "NEW-DB", "openbox.sqlite-wal": "w", "openbox.sqlite-shm": "s"} {
		if err := os.WriteFile(filepath.Join(dataDir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := RestoreState(snap, stateDir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dataDir, "openbox.sqlite"))
	if err != nil || string(got) != "OLD-DB" {
		t.Fatalf("库没有还原: %q %v", got, err)
	}
	for _, name := range []string{"openbox.sqlite-wal", "openbox.sqlite-shm", "openbox.sqlite.restore"} {
		if _, err := os.Stat(filepath.Join(dataDir, name)); !os.IsNotExist(err) {
			t.Fatalf("%s 应该被清掉: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(stateDir, "openbox.sqlite")); !os.IsNotExist(err) {
		t.Fatal("库不应落进 state 目录")
	}
	if b, err := os.ReadFile(filepath.Join(stateDir, "legacy.json")); err != nil || string(b) != "{}" {
		t.Fatalf("state 里的 json 仍要还原: %q %v", b, err)
	}
}
