package store

import (
	"reflect"
	"testing"
)

// 官方面板设置一键一行(config/xxx,不带 openbox/ 前缀):整体替换,名字由 keep 保护的行不动。
func TestReplaceRawPrefix(t *testing.T) {
	s := newStore(t)
	if err := s.Save("profile", doc{N: 1}); err != nil {
		t.Fatal(err)
	}
	if err := s.ReplaceRawPrefix("config/", map[string]string{
		"config/a": "1", "config/b": "2", "config/access-password": "pw",
	}, nil); err != nil {
		t.Fatal(err)
	}
	keep := func(k string) bool { return k == "config/access-password" }
	if err := s.ReplaceRawPrefix("config/", map[string]string{"config/a": "11", "config/c": "3"}, keep); err != nil {
		t.Fatal(err)
	}
	rows, err := s.RawList("config/")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"config/a": "11", "config/c": "3", "config/access-password": "pw"}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("替换后得到 %v,想要 %v", rows, want)
	}
	var d doc
	if ok, err := s.Load("profile", &d); !ok || err != nil || d.N != 1 {
		t.Fatalf("别的行不该被动: %v %v %+v", ok, err, d)
	}
	if err := s.ReplaceRawPrefix("config/", map[string]string{"other/x": "1"}, nil); err == nil {
		t.Fatal("key 不以 prefix 开头应报错")
	}
}

// 恢复出厂设置:config/* 面板设置行一并清掉(名字带 password 的除外)。
func TestClearAlsoRemovesSettingRows(t *testing.T) {
	s := newStore(t)
	if err := s.ReplaceRawPrefix("config/", map[string]string{"config/theme": "dark", "config/access-password": "pw"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Clear(); err != nil {
		t.Fatal(err)
	}
	rows, _ := s.RawList("config/")
	if len(rows) != 1 || rows["config/access-password"] != "pw" {
		t.Fatalf("应只剩 password 行: %v", rows)
	}
}
