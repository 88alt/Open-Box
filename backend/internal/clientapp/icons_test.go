package clientapp

import "testing"

func TestIconIndexLoaded(t *testing.T) {
	if got := iconSVG("CN"); got == "" || got[:4] != "<svg" {
		t.Fatalf("CN 国旗 SVG 没加载: %q", got)
	}
	if got := iconSVG("globe:earth-asia"); got == "" {
		t.Fatalf("globe 图标没加载")
	}
	if got := iconSVG("no:such"); got != "" {
		t.Fatalf("不存在的图标应为空: %q", got)
	}
}
