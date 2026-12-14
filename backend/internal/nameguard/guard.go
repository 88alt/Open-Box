// Package nameguard 检查出站名冲突:节点、链式代理、节点组、站点集、兜底在
// sing-box / mihomo 里是同一个命名空间,重名会让内核直接 FATAL。
//
// 订阅保存/刷新和节点组保存各自已有检查;这里补「单独保存站点集 / 链式代理」这条路径。
package nameguard

import (
	"fmt"
	"strings"
)

type owner struct {
	name string
	kind string
}

// Check 检查档案里这次要保存的链式代理和站点集,是否与节点名、节点组名或彼此重名。
// nodes / groups 读不到时传空即可,只做档案内部的检查。
func Check(profile map[string]any, nodeTags []string, groups []any) error {
	nodes := map[string]bool{}
	for _, t := range nodeTags {
		if t = strings.TrimSpace(t); t != "" {
			nodes[t] = true
		}
	}
	groupNames := map[string]bool{}
	for _, it := range groups {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
			groupNames[strings.TrimSpace(name)] = true
		}
	}

	chains := []owner{}
	if list, ok := profile["chainProxies"].([]any); ok {
		for _, it := range list {
			m, ok := it.(map[string]any)
			if !ok {
				continue
			}
			if en, has := m["enabled"].(bool); has && !en {
				continue
			}
			if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
				chains = append(chains, owner{strings.TrimSpace(name), "链式代理"})
			}
		}
	}
	policies := []owner{}
	fallback := "其他"
	if routing, ok := profile["routing"].(map[string]any); ok {
		if list, ok := routing["policies"].([]any); ok {
			for _, it := range list {
				m, ok := it.(map[string]any)
				if !ok {
					continue
				}
				if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
					policies = append(policies, owner{strings.TrimSpace(name), "站点集"})
				}
			}
		}
		if name, _ := routing["fallbackName"].(string); strings.TrimSpace(name) != "" {
			fallback = strings.TrimSpace(name)
		}
	}

	// 链式代理:不能撞节点、节点组、站点集/兜底。
	for _, c := range chains {
		if nodes[c.name] {
			return fmt.Errorf("链式代理「%s」和节点同名,不能保存。请换一个名字", c.name)
		}
		if groupNames[c.name] {
			return fmt.Errorf("链式代理「%s」和节点组同名,不能保存。请换一个名字", c.name)
		}
		for _, p := range policies {
			if p.name == c.name {
				return fmt.Errorf("链式代理「%s」和站点集「%s」同名,不能保存。请换一个名字", c.name, p.name)
			}
		}
		if fallback == c.name {
			return fmt.Errorf("链式代理「%s」和兜底站点集同名,不能保存。请换一个名字", c.name)
		}
	}

	// 站点集:511 只拦节点组 / 内置出口 / 兜底 / 链式代理,不拦订阅节点名(节点撞名在部署生成配置时才报)。
	for _, p := range policies {
		if groupNames[p.name] {
			return fmt.Errorf("站点集「%s」和节点组或内置出口同名,不能保存。请换一个名字", p.name)
		}
		for _, c := range chains {
			if c.name == p.name {
				return fmt.Errorf("站点集「%s」和链式代理「%s」同名,不能保存。请换一个名字", p.name, c.name)
			}
		}
		if fallback == p.name {
			return fmt.Errorf("站点集「%s」和兜底站点集同名,不能保存。请换一个名字", p.name)
		}
	}
	return nil
}
