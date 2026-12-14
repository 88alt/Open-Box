package subs

import (
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

// groupNodesByRegion 对应旧 Node engine/groups.mjs:
// 按节点名的地区首段聚合,保持首次出现顺序;认不出国别的「其他」组改名「其他地区」,
// 避免和兜底站点集的出站 tag 撞名。
func groupNodesByRegion(nodes []sub.Node, groupType string) []map[string]any {
	if groupType == "" {
		groupType = "urltest"
	}
	order := []string{}
	by := map[string][]string{}
	for _, n := range nodes {
		name := n.Tag
		if i := strings.LastIndex(name, " | "); i >= 0 {
			name = name[i+3:]
		}
		region := strings.SplitN(name, "-", 2)[0]
		if _, ok := by[region]; !ok {
			order = append(order, region)
		}
		by[region] = append(by[region], n.Tag)
	}
	out := make([]map[string]any, 0, len(order))
	for _, region := range order {
		name := region
		if name == "其他" {
			name = "其他地区"
		}
		out = append(out, map[string]any{"name": name, "type": groupType, "nodeTags": by[region]})
	}
	return out
}
