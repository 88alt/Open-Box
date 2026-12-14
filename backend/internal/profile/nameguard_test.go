package profile

import (
	"context"
	"errors"
	"testing"
)

func TestPatchCallsNameGuardForRoutingAndChain(t *testing.T) {
	svc, _ := newSvc(t, nil)
	calls := 0
	svc.SetNameGuard(func(_ context.Context, next map[string]any) error {
		calls++
		return errors.New("撞名")
	})
	if _, err := svc.Patch(context.Background(), map[string]any{"routing": map[string]any{"fallbackName": "其他"}}); err == nil {
		t.Fatal("routing 保存应调用 nameGuard 并报错")
	}
	if _, err := svc.Patch(context.Background(), map[string]any{"chainProxies": []any{}}); err == nil {
		t.Fatal("chainProxies 保存应调用 nameGuard 并报错")
	}
	if calls != 2 {
		t.Fatalf("calls=%d", calls)
	}
	// 不相关的 patch 不调用。
	if _, err := svc.Patch(context.Background(), map[string]any{"ipv6": true}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("无关 patch 不该调用, calls=%d", calls)
	}
}
