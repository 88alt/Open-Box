package profile

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

var chainIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// checkChainProxies 对应旧 Node engine/chain-proxy.mjs 的 validateChainProxies 里
// 不依赖解析节点的部分:形状、id、名称、上游、链接长度。链接能不能解析在部署时再判。
func checkChainProxies(p map[string]any) error {
	raw, ok := p["chainProxies"]
	if !ok || raw == nil {
		return nil
	}
	list, ok := raw.([]any)
	if !ok {
		return fmt.Errorf("chainProxies 必须是数组")
	}
	if len(list) > 64 {
		return fmt.Errorf("链式代理最多 64 条")
	}
	ids := map[string]bool{}
	names := map[string]bool{}
	for i, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			return fmt.Errorf("第 %d 条链式代理必须是对象", i+1)
		}
		id, _ := m["id"].(string)
		if id == "" || !chainIDRe.MatchString(id) {
			return fmt.Errorf("第 %d 条链式代理的 id 不合法", i+1)
		}
		if ids[id] {
			return fmt.Errorf("链式代理 id 重复:%s", id)
		}
		ids[id] = true
		name, _ := m["name"].(string)
		name = strings.TrimSpace(name)
		if name == "" {
			return fmt.Errorf("第 %d 条链式代理没有名称", i+1)
		}
		if utf8.RuneCountInString(name) > 64 {
			return fmt.Errorf("第 %d 条链式代理的名称太长(最多 64 个字)", i+1)
		}
		if names[name] {
			return fmt.Errorf("链式代理名称重复:%s", name)
		}
		names[name] = true
		up, _ := m["upstream"].(string)
		up = strings.TrimSpace(up)
		if up == "" {
			return fmt.Errorf("链式代理「%s」还没有选上游", name)
		}
		if up == name {
			return fmt.Errorf("链式代理「%s」的上游不能是它自己", name)
		}
		link, _ := m["link"].(string)
		if strings.TrimSpace(link) == "" || len(link) > 16384 {
			return fmt.Errorf("链式代理「%s」的节点内容为空或太长", name)
		}
		parsed := strings.TrimSpace(link)
		if converted := sub.ResidentialToShareLink(parsed); converted != "" {
			parsed = converted
		}
		if res, err := sub.Parse([]byte(parsed)); err != nil || len(res.Nodes) != 1 {
			return fmt.Errorf("链式代理「%s」的节点内容解析失败", name)
		}
		if en, has := m["enabled"]; has {
			if _, ok := en.(bool); !ok {
				return fmt.Errorf("链式代理「%s」的 enabled 必须是布尔值", name)
			}
		}
	}
	return nil
}
