package singbox

import (
	"context"
	"strings"
)

// KernelSelections 读正在运行的 sing-box 里每个 selector 组此刻选中的出站,
// 形状是 core 装配用的 selections:{组 tag: 选中的出站 tag}。
//
// 只收 Selector:urltest / fallback 组的当前项由内核自己决定、会随测速频繁变化,
// core 顺着 selector 的选择一路下钻到叶子,到 urltest 组就不再是直连,方向不受影响。
// 内核没在跑、没开控制接口、鉴权失败都返回 error,调用方退回档案里的默认。
func KernelSelections(ctx context.Context, configFile string) (map[string]any, error) {
	proxies, err := KernelProxies(ctx, configFile)
	if err != nil {
		return nil, err
	}
	return selectionsOf(proxies), nil
}

func selectionsOf(proxies []KernelProxy) map[string]any {
	out := map[string]any{}
	for _, p := range proxies {
		if strings.EqualFold(p.Type, "selector") && p.Now != "" {
			out[p.Name] = p.Now
		}
	}
	return out
}
