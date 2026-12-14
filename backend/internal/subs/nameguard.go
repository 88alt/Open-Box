package subs

import (
	"fmt"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

// nameConflict 对应旧 Node engine/name-guard.mjs 的 subscriptionNameError:
// 节点之间重名会自动加 -2,不算冲突;节点名和链式代理 / 节点组 / 站点集 / 兜底同名则拒绝
// 保存或刷新。只在能读到档案/节点组时检查,读不到就放行(不因为读失败挡住保存)。
func (s *Service) nameConflict(nodes []sub.Node, subName, action string) error {
	owners := map[string]string{} // 出站名 -> 类别说明
	if prof := s.loadMap("profile"); prof != nil {
		if list, ok := prof["chainProxies"].([]any); ok {
			for _, it := range list {
				if m, ok := it.(map[string]any); ok {
					if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
						owners[strings.TrimSpace(name)] = "链式代理"
					}
				}
			}
		}
		if routing, ok := prof["routing"].(map[string]any); ok {
			if list, ok := routing["policies"].([]any); ok {
				for _, it := range list {
					if m, ok := it.(map[string]any); ok {
						if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
							owners[strings.TrimSpace(name)] = "站点集"
						}
					}
				}
			}
			if fb, _ := routing["fallbackName"].(string); strings.TrimSpace(fb) != "" {
				owners[strings.TrimSpace(fb)] = "站点集"
			} else {
				owners["其他"] = "站点集"
			}
		}
	}
	if raw := s.loadAny("groups"); raw != nil {
		var list []any
		switch v := raw.(type) {
		case []any:
			list = v
		case map[string]any:
			list, _ = v["groups"].([]any)
		}
		for _, it := range list {
			if m, ok := it.(map[string]any); ok {
				if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
					owners[strings.TrimSpace(name)] = "节点组"
				}
			}
		}
	}
	for _, n := range nodes {
		kind, hit := owners[n.Tag]
		if !hit {
			continue
		}
		label := "订阅"
		if subName != "" {
			label = fmt.Sprintf("订阅「%s」", subName)
		}
		if action == "refresh" {
			return bad("%s的节点「%s」和%s「%s」同名,本次更新没有保存,旧节点照用。请换一个名字后重试", label, n.Tag, kind, n.Tag)
		}
		return bad("%s的节点「%s」和%s「%s」同名,不能保存。请换一个名字", label, n.Tag, kind, n.Tag)
	}
	return nil
}

func (s *Service) loadMap(name string) map[string]any {
	var raw any
	if _, err := s.st.Load(name, &raw); err != nil {
		return nil
	}
	m, _ := raw.(map[string]any)
	return m
}

func (s *Service) loadAny(name string) any {
	var raw any
	if _, err := s.st.Load(name, &raw); err != nil {
		return nil
	}
	return raw
}
