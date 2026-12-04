package routetest

import (
	"context"
	"sort"

	"github.com/timeflysoon/Open-Box/backend/internal/geodata"
	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
)

// GeoSetResolver 把随包规则库(<geo-dir>/<tag>.srs)包成 mihomo.GeoSetResolver,
// 供 mihomo 的 GEOIP / GEOSITE 规则换算命中结果。
//
// 没有规则库、没有这个分类、解码失败都返回 nil:推算会明确报「配置里没有规则集 <名字>」,
// 与「规则库缺这个分类」是同一件事,不猜成没命中。
func GeoSetResolver(lib *geodata.Library) mihomo.GeoSetResolver {
	if lib == nil {
		return nil
	}
	return func(ctx context.Context, tag string) []any {
		if !lib.Has(tag) {
			return nil
		}
		res, err := lib.Entries(ctx, tag)
		if err != nil || res == nil || len(res.Entries) == 0 {
			return nil
		}
		byType := make(map[string][]any, 5)
		for _, e := range res.Entries {
			if e.Value == "" {
				continue
			}
			byType[e.Type] = append(byType[e.Type], e.Value)
		}
		// 类型顺序固定:同一份规则库每次翻出来的形状一致,便于比对与缓存。
		types := make([]string, 0, len(byType))
		for t := range byType {
			types = append(types, t)
		}
		sort.Strings(types)
		rules := make([]any, 0, len(types))
		for _, t := range types {
			rules = append(rules, map[string]any{t: byType[t]})
		}
		return rules
	}
}
