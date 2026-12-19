package profile

import (
	"context"
	"testing"
)

func route(over map[string]any) map[string]any {
	m := map[string]any{"id": "r1", "name": "测试", "match": "ip", "sources": []any{"192.168.1.0/24"}, "outbound": "direct"}
	for k, v := range over {
		if v == nil {
			delete(m, k)
		} else {
			m[k] = v
		}
	}
	return m
}

func TestCheckClientRoutes(t *testing.T) {
	cases := []struct {
		name string
		val  any
		want string
	}{
		{"ok", []any{route(nil)}, ""},
		{"不是数组", "x", "clientRoutes must be an array"},
		{"非对象", []any{"x"}, "clientRoutes entries must be objects"},
		{"坏 id", []any{route(map[string]any{"id": "bad id"})}, "clientRoutes[].id must match /^[A-Za-z0-9_-]{1,40}$/"},
		{"重复 id", []any{route(nil), route(map[string]any{"name": "第二"})}, "clientRoutes[].id duplicated: r1"},
		{"空名称", []any{route(map[string]any{"name": " "})}, "clientRoutes[].name must be a non-empty string (<= 40 chars)"},
		{"长名称", []any{route(map[string]any{"name": string(make([]byte, 41))})}, "clientRoutes[].name must be a non-empty string (<= 40 chars)"},
		{"坏 enabled", []any{route(map[string]any{"enabled": "x"})}, "clientRoutes[].enabled must be a boolean"},
		{"坏 match", []any{route(map[string]any{"match": "domain"})}, "clientRoutes[].match must be ip or mac"},
		{"坏 sources 类型", []any{route(map[string]any{"sources": "192.168.1.0/24"})}, "clientRoutes[].sources must be an array of strings"},
		{"sources 非字符串", []any{route(map[string]any{"sources": []any{5}})}, "clientRoutes[].sources must be an array of strings"},
		{"坏 macs 类型", []any{route(map[string]any{"macs": "aa:bb:cc:dd:ee:ff"})}, "clientRoutes[].macs must be an array of strings"},
		{"坏 bypass", []any{route(map[string]any{"bypass": "x"})}, "clientRoutes[].bypass must be a boolean"},
		{"坏 admit", []any{route(map[string]any{"admit": "x"})}, "clientRoutes[].admit must be a boolean"},
		{"同时 bypass admit", []any{route(map[string]any{"bypass": true, "admit": true})}, "clientRoutes[] cannot be both bypass and admit"},
		{"坏 IP", []any{route(map[string]any{"sources": []any{"999.1.1.1"}})}, "clientRoutes[].sources contains an invalid IP/CIDR: 999.1.1.1"},
		{"前导零", []any{route(map[string]any{"sources": []any{"01.2.3.4"}})}, "clientRoutes[].sources contains an invalid IP/CIDR: 01.2.3.4"},
		{"IPv6 zone", []any{route(map[string]any{"sources": []any{"fe80::1%eth0"}})}, "clientRoutes[].sources contains an invalid IP/CIDR: fe80::1%eth0"},
		{"坏 CIDR", []any{route(map[string]any{"sources": []any{"1.2.3.4/33"}})}, "clientRoutes[].sources contains an invalid IP/CIDR: 1.2.3.4/33"},
		{"空 sources", []any{route(map[string]any{"sources": []any{}})}, "clientRoutes[].sources must be a non-empty array of strings"},
		{"坏 MAC", []any{route(map[string]any{"match": "mac", "macs": []any{"zz:zz:zz:zz:zz:zz"}})}, "clientRoutes[].macs contains an invalid MAC: zz:zz:zz:zz:zz:zz"},
		{"MAC 空", []any{route(map[string]any{"match": "mac", "macs": []any{}})}, "clientRoutes[].macs must be a non-empty array when matching by MAC"},
		{"缺 outbound", []any{route(map[string]any{"outbound": " "})}, "clientRoutes[].outbound must be a non-empty string"},
		{"MAC 横线合法", []any{route(map[string]any{"match": "mac", "macs": []any{"AA-BB-CC-DD-EE-FF"}, "outbound": nil})}, "clientRoutes[].outbound must be a non-empty string"},
	}
	_ = cases
	// 上面的 MAC 用例改为验证合法 MAC 只是不报 MAC 错(仍会报 outbound)。
	cases = cases[:len(cases)-1]
	cases = append(cases, struct {
		name string
		val  any
		want string
	}{"MAC 横线", []any{route(map[string]any{"match": "mac", "macs": []any{"AA-BB-CC-DD-EE-FF"}})}, ""})
	for _, c := range cases {
		err := Check(map[string]any{"clientRoutes": c.val})
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestCheckClientRoutesValidVariants(t *testing.T) {
	for name, routes := range map[string][]any{
		"bypass 无出站":  {route(map[string]any{"bypass": true, "outbound": nil})},
		"老档案按 MAC 推断": {map[string]any{"id": "r1", "name": "a", "bypass": true, "macs": []any{"aa:bb:cc:dd:ee:ff"}}},
		"老档案按 IP 推断":  {map[string]any{"id": "r1", "name": "a", "bypass": true, "sources": []any{"192.168.1.2"}}},
		"IPv6":        {route(map[string]any{"sources": []any{"2001:db8::/32"}})},
	} {
		if err := Check(map[string]any{"clientRoutes": routes}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPatchClientRoutesNullRejected(t *testing.T) {
	svc, _ := newSvc(t, nil)
	_, err := svc.Patch(context.Background(), map[string]any{"clientRoutes": nil})
	if err == nil || err.Error() != "clientRoutes must be an array" {
		t.Fatalf("err=%v", err)
	}
}
