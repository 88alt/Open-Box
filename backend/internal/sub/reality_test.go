package sub

import "testing"

const validRealityKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func TestRealityPublicKey(t *testing.T) {
	// 标准 base64 的 + / 与末尾 = 会被换成 base64url 再认。
	raw := validRealityKey + "="
	if got := normalizeRealityPublicKey(raw); got != validRealityKey {
		t.Fatalf("normalize = %q", got)
	}
	for _, bad := range []any{"", "dfsdfI", 42, nil, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"} {
		if got := normalizeRealityPublicKey(bad); got != "" {
			t.Errorf("%v 应为空,得到 %q", bad, got)
		}
	}
}

func TestParseRejectsBadReality(t *testing.T) {
	cases := map[string]string{
		"missing": "vless://u@a.example.com:443?security=reality&pbk=#x",
		"invalid": "vless://u@a.example.com:443?security=reality&pbk=dfsdfI#x",
	}
	for name, link := range cases {
		res, err := Parse([]byte(link))
		if err == nil && len(res.Nodes) != 0 {
			t.Errorf("%s: 坏公钥不该收: %+v", name, res.Nodes)
		}
	}
	// 好的照收,且标准 base64 被规整。
	res, err := Parse([]byte("vless://u@a.example.com:443?security=reality&pbk=" + validRealityKey + "#x"))
	if err != nil || len(res.Nodes) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	tls := res.Nodes[0].Fields["tls"].(map[string]any)
	if got := tls["reality"].(map[string]any)["public_key"]; got != validRealityKey {
		t.Fatalf("public_key = %v", got)
	}
}
