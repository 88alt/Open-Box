package contentfilter

import (
	"os"
	"testing"
)

// 官方的 openbox/content-filter 是裸数组、文本随集合存在 text 里(真机:面板报
// 「cannot unmarshal array into Go value of type contentfilter.file」)。
// 这里按官方形状写进库,确认能读、文本落成文本文件、之后写回仍是官方形状。
func TestLoadOfficialArrayFormat(t *testing.T) {
	e := newEnv(t)
	official := []map[string]any{{
		"id": "off1", "name": "官方甲", "dialect": "surge", "enabled": true,
		"text": "[URL Rewrite]\n^https://a\\.com/ reject\n",
	}, {
		"id": "off2", "name": "官方乙", "dialect": "surge", "enabled": false,
	}}
	if err := e.st.Save(fileName, official); err != nil {
		t.Fatal(err)
	}
	l, err := e.svc.List(ctx())
	if err != nil || len(l.Sets) != 2 || l.Sets[0].ID != "off1" || !l.Sets[0].Enabled {
		t.Fatalf("读官方数组失败: %+v %v", l, err)
	}
	src, err := e.svc.Source(ctx(), "off1")
	if err != nil || src != "[URL Rewrite]\n^https://a\\.com/ reject\n" {
		t.Fatalf("官方集合里的文本没有落成文本文件: %q %v", src, err)
	}
	// 改动一次后仍能读,而且库里是裸数组
	if _, err := e.svc.SetEnabled(ctx(), "off2", true); err != nil {
		t.Fatal(err)
	}
	var back []map[string]any
	if ok, err := e.st.Load(fileName, &back); err != nil || !ok || len(back) != 2 {
		t.Fatalf("写回的不是官方的裸数组: %v %v %v", back, ok, err)
	}
	if _, err := os.Stat(e.svc.textPath("off1")); err != nil {
		t.Fatal(err)
	}
}

// main 早期写的对象格式 {"sets":[...]} 仍然要能读。
func TestLoadLegacyObjectFormat(t *testing.T) {
	e := newEnv(t)
	legacy := map[string]any{"sets": []map[string]any{{"id": "old1", "name": "旧", "dialect": "surge", "enabled": true}}}
	if err := e.st.Save(fileName, legacy); err != nil {
		t.Fatal(err)
	}
	l, err := e.svc.List(ctx())
	if err != nil || len(l.Sets) != 1 || l.Sets[0].ID != "old1" {
		t.Fatalf("读旧对象格式失败: %+v %v", l, err)
	}
}
