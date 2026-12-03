package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type doc struct {
	N    int      `json:"n"`
	Tags []string `json:"tags,omitempty"`
}

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	// 连接是进程内共享的:不关掉的话 Windows 上 TempDir 清理会报「文件被占用」。
	// Close 放在 Cleanup 里,保证在该测试的所有子测试之后执行。
	t.Cleanup(func() { _ = Close() })
	return s
}

func TestSaveLoadRoundTrip(t *testing.T) {
	s := newStore(t)
	var got doc
	if ok, err := s.Load("a", &got); ok || err != nil {
		t.Fatalf("不存在应返回 (false, nil): %v %v", ok, err)
	}
	if err := s.Save("a", doc{N: 3, Tags: []string{"x"}}); err != nil {
		t.Fatal(err)
	}
	ok, err := s.Load("a", &got)
	if !ok || err != nil || got.N != 3 || len(got.Tags) != 1 {
		t.Fatalf("%v %v %+v", ok, err, got)
	}
}

func TestPermissionsAndNoTempLeft(t *testing.T) {
	s := newStore(t)
	for i := 0; i < 5; i++ {
		if err := s.Save("a", doc{N: i}); err != nil {
			t.Fatal(err)
		}
	}
	// 换成 SQLite 后不再有 a.json:数据在 openbox.sqlite 的 app_storage 里。
	// 这里改为断言「库文件存在、目录权限仅属主可访问」。
	if _, err := os.Stat(filepath.Join(s.dir, DBFileName)); err != nil {
		t.Fatalf("库文件应存在: %v", err)
	}
	if info, _ := os.Stat(s.dir); info != nil && info.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/' {
		t.Fatalf("目录权限应仅属主可访问: %v", info.Mode())
	}
}

func TestInvalidNames(t *testing.T) {
	s := newStore(t)
	for _, name := range []string{"", "../x", "a/b", `a\b`, ".hidden", "a.json", strings.Repeat("x", 65)} {
		if err := s.Save(name, doc{}); !errors.Is(err, ErrInvalidName) {
			t.Errorf("%q 应被拒绝, 得到 %v", name, err)
		}
		if _, err := s.Load(name, &doc{}); !errors.Is(err, ErrInvalidName) {
			t.Errorf("%q Load 应被拒绝", name)
		}
	}
}

func TestCorruptFileIsAnErrorNotDefault(t *testing.T) {
	s := newStore(t)
	// 直接往库里塞一段坏 JSON,模拟「数据被外部写坏」
	db, err := sdb(s.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO app_storage(key,value) VALUES('openbox/bad','{oops')`); err != nil {
		t.Fatal(err)
	}
	var d doc
	// SQLite 版里「有这条 key 但内容坏了」返回 (true, error):
	// ok 表示「记录存在」,err 表示「解析不了」。调用方据 err 报错,不会拿默认值覆盖。
	if _, err := s.Load("bad", &d); err == nil {
		t.Fatal("损坏的数据必须报错")
	}
	// Update 遇到损坏数据也不能覆盖它
	if err := s.Update("bad", &d, func() error { d.N = 1; return nil }); err == nil {
		t.Fatal("Update 不应覆盖损坏数据")
	}
	var raw string
	if err := db.QueryRow(`SELECT value FROM app_storage WHERE key='openbox/bad'`).Scan(&raw); err != nil || raw != "{oops" {
		t.Fatalf("损坏的数据被改动: %q err=%v", raw, err)
	}
}

func TestUpdateErrorKeepsOldContent(t *testing.T) {
	s := newStore(t)
	_ = s.Save("a", doc{N: 1})
	var d doc
	boom := errors.New("boom")
	if err := s.Update("a", &d, func() error { d.N = 99; return boom }); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	var again doc
	_, _ = s.Load("a", &again)
	if again.N != 1 {
		t.Fatalf("fn 失败时不应写回: %+v", again)
	}
}

func TestDelete(t *testing.T) {
	s := newStore(t)
	_ = s.Save("a", doc{N: 1})
	if err := s.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("a"); err != nil {
		t.Fatalf("重复删除不应报错: %v", err)
	}
	if ok, _ := s.Load("a", &doc{}); ok {
		t.Fatal("删除后不应存在")
	}
}

// 并发读改写:50 个 goroutine 各加 20 次,结果必须正好是 1000。
func TestConcurrentUpdate(t *testing.T) {
	s := newStore(t)
	const workers, perWorker = 50, 20
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				var d doc
				if err := s.Update("counter", &d, func() error { d.N++; return nil }); err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	var d doc
	if ok, err := s.Load("counter", &d); !ok || err != nil || d.N != workers*perWorker {
		t.Fatalf("计数应为 %d: %v %v %+v", workers*perWorker, ok, err, d)
	}
	// 换成 SQLite 之后不再有「每个 name 一个 .json + 临时文件」,
	// 目录里只有库文件(以及 WAL 模式下的 -wal / -shm)。这里改成断言
	// 「没有 .tmp 之类的残留」,而不是数文件个数。
	entries, _ := os.ReadDir(s.dir)
	for _, e := range entries {
		name := e.Name()
		if strings.Contains(name, ".tmp") {
			t.Fatalf("不应残留临时文件: %v", entries)
		}
	}
}

// 并发读写不同文件互不阻塞也不串数据。
func TestConcurrentDifferentFiles(t *testing.T) {
	s := newStore(t)
	var wg sync.WaitGroup
	for _, name := range []string{"a", "b", "c", "d"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				_ = s.Save(name, doc{N: i, Tags: []string{name}})
				var d doc
				if ok, err := s.Load(name, &d); err != nil || !ok || d.Tags[0] != name {
					t.Errorf("%s 读到了别的数据: %v %v %+v", name, ok, err, d)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestWriteFileAtomicOverwrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	for _, content := range []string{"one", "two-longer", "3"} {
		if err := WriteFileAtomic(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(p); string(data) != content {
			t.Fatalf("得到 %q, 期望 %q", data, content)
		}
	}
}
