package sub

import (
	"fmt"
	"regexp"
	"strings"
)

// REALITY 公钥:内核按 base64url(不带 =)解码,必须正好 32 字节,即 43 位。
// 机场给成标准 base64(+ / 和末尾 =)的换过来再认;还不对就是坏的。
// 对应旧 Node 的 node-model.mjs checkedFields。
var realityPublicKeyRe = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

func normalizeRealityPublicKey(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	key := strings.TrimRight(strings.TrimSpace(s), "=")
	key = strings.ReplaceAll(key, "+", "-")
	key = strings.ReplaceAll(key, "/", "_")
	if !realityPublicKeyRe.MatchString(key) {
		return ""
	}
	return key
}

// checkReality 校验并就地规整节点的 reality.public_key。返回跳过原因;空串表示通过。
func checkReality(n *Node) string {
	tls, ok := n.Fields["tls"].(map[string]any)
	if !ok {
		return ""
	}
	if en, ok := tls["enabled"].(bool); ok && !en {
		return ""
	}
	reality, ok := tls["reality"].(map[string]any)
	if !ok {
		return ""
	}
	on, _ := reality["enabled"].(bool)
	if !on {
		return ""
	}
	raw, has := reality["public_key"]
	if !has || strings.TrimSpace(fmt.Sprint(raw)) == "" {
		return "missing reality public_key"
	}
	key := normalizeRealityPublicKey(raw)
	if key == "" {
		return "invalid reality public_key"
	}
	reality["public_key"] = key
	return ""
}
