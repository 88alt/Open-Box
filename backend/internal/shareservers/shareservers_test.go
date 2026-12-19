package shareservers

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func parse(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

const u1 = "0b8e7c0a-3a1d-4f0e-9a52-6c1f2d3e4a5b"

func TestNormalizeValidFiveProtocols(t *testing.T) {
	in := parse(t, `[
	 {"id":"s1","enabled":true,"name":" 客厅 SS ","protocol":"shadowsocks","port":8388,"address":" 192.168.1.1 ","method":"aes-256-gcm","password":" pw ","icon":"x","iconSvg":"<svg/>"},
	 {"id":"s2","enabled":false,"name":"V","protocol":"vless","port":8443,"address":"","uuid":"`+u1+`","tls":true},
	 {"id":"s3","enabled":true,"name":"T","protocol":"tuic","port":8444,"uuid":"`+strings.ToUpper(u1)+`","password":"p","outbound":" 节点组 A "},
	 {"id":"s4","enabled":true,"name":"H","protocol":"hysteria2","port":8445,"password":"p","obfs":"  "},
	 {"id":"s5","enabled":true,"name":"M","protocol":"mixed","port":7080,"username":"","password":""}
	]`)
	got, err := Normalize(in)
	if err != nil {
		t.Fatal(err)
	}
	s1 := got[0].(map[string]any)
	if s1["name"] != " 客厅 SS " || s1["address"] != " 192.168.1.1 " || s1["password"] != " pw " || s1["port"] != 8388 {
		t.Errorf("511 原样保留字段: %v", s1)
	}
	if _, has := s1["icon"]; has {
		t.Errorf("icon 应去掉: %v", s1)
	}
	if s2 := got[1].(map[string]any); s2["address"] != "" {
		t.Errorf("空 address 也原样保留: %v", s2)
	}
	if got[2].(map[string]any)["outbound"] != " 节点组 A " {
		t.Errorf("outbound 原样保留: %v", got[2])
	}
	if got[4].(map[string]any)["username"] != "" {
		t.Errorf("mixed 字段原样保留: %v", got[4])
	}
}

func TestNormalizeDoesNotMutateInput(t *testing.T) {
	in := parse(t, `[{"id":"s1","name":" a ","protocol":"hysteria2","port":8445,"password":" p ","obfs":" "}]`)
	before := parse(t, `[{"id":"s1","name":" a ","protocol":"hysteria2","port":8445,"password":" p ","obfs":" "}]`)
	if _, err := Normalize(in); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, before) {
		t.Fatalf("入参被改了: %v", in)
	}
}

func TestNormalizeKeepsUnknownFields(t *testing.T) {
	got, err := Normalize(parse(t, `[{"id":"s1","name":"a","protocol":"mixed","port":7080,"future":{"x":1}}]`))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got[0].(map[string]any)["future"], map[string]any{"x": float64(1)}) {
		t.Fatalf("%v", got[0])
	}
}

func TestNormalizeEmptyAndNotArray(t *testing.T) {
	if got, err := Normalize([]any{}); err != nil || len(got) != 0 || got == nil {
		t.Fatalf("空数组合法: %v %v", got, err)
	}
	for _, v := range []any{map[string]any{}, "x", 5.0, true, nil} {
		if _, err := Normalize(v); err == nil || !strings.Contains(err.Error(), "must be an array") {
			t.Errorf("%v: %v", v, err)
		}
	}
}

func TestNormalizeRejects(t *testing.T) {
	ok := `{"id":"s1","name":"a","protocol":"shadowsocks","port":8388,"method":"aes-256-gcm","password":"p"}`
	uuid := `"uuid":"` + u1 + `"`
	cases := []struct{ name, json, want string }{
		{"不是对象", `["x"]`, "servers entries must be objects"},
		{"没有 id", `[{"name":"a","protocol":"mixed","port":7080}]`, "servers[].id must match"},
		{"id 含空格", `[{"id":"a b","name":"a","protocol":"mixed","port":7080}]`, "servers[].id must match"},
		{"id 太长", `[{"id":"` + strings.Repeat("a", 41) + `","name":"a","protocol":"mixed","port":7080}]`, "servers[].id must match"},
		{"id 重复", `[` + ok + `,{"id":"s1","name":"b","protocol":"mixed","port":7080}]`, "servers[].id duplicated: s1"},
		{"enabled 不是布尔", `[{"id":"a","enabled":"yes","name":"a","protocol":"mixed","port":7080}]`, "servers[].enabled must be a boolean"},
		{"没有名称", `[{"id":"a","protocol":"mixed","port":7080}]`, "servers[].name must be a non-empty string (<= 40 chars)"},
		{"名称太长", `[{"id":"a","name":"` + strings.Repeat("长", 41) + `","protocol":"mixed","port":7080}]`, "servers[].name must be a non-empty string (<= 40 chars)"},
		{"协议不认识", `[{"id":"a","name":"a","protocol":"trojan","port":7080}]`, "servers[].protocol must be one of shadowsocks, vless, tuic, hysteria2, mixed"},
		{"端口类型", `[{"id":"a","name":"a","protocol":"mixed","port":"80"}]`, "servers[].port must be an integer 1-65535"},
		{"端口范围", `[{"id":"a","name":"a","protocol":"mixed","port":65536}]`, "servers[].port must be an integer 1-65535"},
		{"端口保留", `[{"id":"a","name":"a","protocol":"mixed","port":9095}]`, "servers[].port 9095 is reserved"},
		{"端口重复", `[` + ok + `,{"id":"s2","name":"b","protocol":"mixed","port":8388}]`, "servers[].port duplicated: 8388"},
		{"地址不是字符串", `[{"id":"a","name":"a","protocol":"mixed","port":7080,"address":5}]`, "servers[].address must be a string"},
		{"tls 不是布尔", `[{"id":"a","name":"a","protocol":"vless","port":1,` + uuid + `,"tls":"yes"}]`, "servers[].tls must be a boolean"},
		{"obfs 不是字符串", `[{"id":"a","name":"a","protocol":"hysteria2","port":1,"password":"p","obfs":1}]`, "servers[].obfs must be a string"},
		{"用户名字不是字符串", `[{"id":"a","name":"a","protocol":"mixed","port":1,"username":5}]`, "servers[].username must be a string"},
		{"mixed 只有用户名", `[{"id":"a","name":"a","protocol":"mixed","port":1,"username":"u"}]`, "servers[].username and password must be set together for mixed"},
		{"mixed 只有密码", `[{"id":"a","name":"a","protocol":"mixed","port":1,"password":"p"}]`, "servers[].username and password must be set together for mixed"},
		{"SS 没密码", `[{"id":"a","name":"a","protocol":"shadowsocks","port":1,"method":"aes-256-gcm"}]`, "servers[].password is required for shadowsocks"},
		{"SS 加密方式不认识", `[{"id":"a","name":"a","protocol":"shadowsocks","port":1,"method":"rc4","password":"p"}]`, "servers[].method must be one of aes-256-gcm, aes-128-gcm, chacha20-ietf-poly1305, 2022-blake3-aes-256-gcm"},
		{"vless 没 uuid", `[{"id":"a","name":"a","protocol":"vless","port":1}]`, "servers[].uuid must be a UUID for vless"},
		{"vless uuid 不对", `[{"id":"a","name":"a","protocol":"vless","port":1,"uuid":"not-a-uuid"}]`, "servers[].uuid must be a UUID for vless"},
		{"tuic 没密码", `[{"id":"a","name":"a","protocol":"tuic","port":1,` + uuid + `}]`, "servers[].password is required for tuic"},
		{"tuic 没 uuid", `[{"id":"a","name":"a","protocol":"tuic","port":1,"password":"p"}]`, "servers[].uuid must be a UUID for tuic"},
		{"hy2 没密码", `[{"id":"a","name":"a","protocol":"hysteria2","port":1}]`, "servers[].password is required for hysteria2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Normalize(parse(t, c.json))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("想要含 %q 的错误,实际: %v", c.want, err)
			}
		})
	}
}

func TestNormalizeAccepts511Edges(t *testing.T) {
	for _, js := range []string{
		`[{"id":"a","name":"a","protocol":"mixed","port":1}]`,
		`[{"id":"a","name":"a","protocol":"mixed","port":65535}]`,
		`[{"id":"a","name":"a","protocol":"mixed","port":7080,"address":"x y/z:80"}]`,
		`[{"id":"a","name":"a","protocol":"mixed","port":7080,"outbound":"` + strings.Repeat("x", 500) + `"}]`,
		`[{"id":"a","name":"` + strings.Repeat("长", 40) + `","protocol":"mixed","port":7080}]`,
		`[{"id":"a","name":"a","protocol":"vless","port":7080,"uuid":"` + u1 + `"}]`,
		`[{"id":"a","name":"a","protocol":"shadowsocks","port":1,"method":"2022-blake3-aes-256-gcm","password":"abc"}]`,
	} {
		if _, err := Normalize(parse(t, js)); err != nil {
			t.Errorf("%s: %v", js, err)
		}
	}
	var sb strings.Builder
	sb.WriteString("[")
	for i := 0; i < 70; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(`{"id":"s` + itoa(i) + `","name":"a","protocol":"mixed","port":` + itoa(10000+i) + `}`)
	}
	sb.WriteString("]")
	if _, err := Normalize(parse(t, sb.String())); err != nil {
		t.Fatalf("511 不限制条数: %v", err)
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
