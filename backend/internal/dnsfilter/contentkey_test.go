package dnsfilter

import "testing"

func TestContentKeyChangesWithBody(t *testing.T) {
	s := Settings{Enabled: true, Lists: []List{{ID: "x", URL: "https://x/list", Enabled: true}}}
	a := Compile(s, map[string]*Parsed{"x": {Entries: []Entry{{Type: TypeDomain, Value: "a.com", Action: ActionBlock}}}})
	b := Compile(s, map[string]*Parsed{"x": {Entries: []Entry{{Type: TypeDomain, Value: "b.com", Action: ActionBlock}}}})
	if a.ContentKey == "" || a.ContentKey == b.ContentKey {
		t.Fatalf("内容变了 key 应变化: %q / %q", a.ContentKey, b.ContentKey)
	}
	if a.Key != b.Key {
		t.Fatal("设置没变,SettingsKey 不应变")
	}
	if a.ForCore("/r")["contentKey"] != a.ContentKey {
		t.Fatal("ForCore 应带 contentKey")
	}
}
