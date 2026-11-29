package nodequality

import (
	"context"
	"testing"
	"time"
)

// countingSvc 建一个带目录计数的 Service,用来验证「缓存期内 Catalog 只被调一次」。
func countingSvc(t *testing.T, subs []Subscription, ttl time.Duration) (*Service, *clock, *int) {
	t.Helper()
	c := &clock{t: t0}
	calls := 0
	s := &Service{
		Now:      c.now,
		QueryTTL: ttl,
		Catalog: func(context.Context) ([]Subscription, error) {
			calls++
			return subs, nil
		},
	}
	return s, c, &calls
}

// 缓存期内重复查询不应再拉目录。
func TestQueryCacheDedup(t *testing.T) {
	s, _, calls := countingSvc(t, oneSub("a"), time.Minute)
	ctx := context.Background()
	if _, err := s.Query(ctx, Query{}); err != nil {
		t.Fatal(err)
	}
	first := *calls
	if first == 0 {
		t.Fatal("首次查询应真的拉一次目录")
	}
	for i := 0; i < 5; i++ {
		if _, err := s.Query(ctx, Query{}); err != nil {
			t.Fatal(err)
		}
	}
	if *calls != first {
		t.Fatalf("缓存期内不该再拉目录: 首次 %d 次, 现在 %d 次", first, *calls)
	}
	if got := s.CachedQueryCount(); got != 1 {
		t.Fatalf("应该只有一个缓存条目: %d", got)
	}
}

// 参数不同就是不同查询,不能串味。
func TestQueryCacheKeyedByParams(t *testing.T) {
	s, _, calls := countingSvc(t, oneSub("a"), time.Minute)
	ctx := context.Background()
	_, _ = s.Query(ctx, Query{})
	n := *calls
	_, _ = s.Query(ctx, Query{Search: "别的"})
	if *calls == n {
		t.Fatal("不同搜索词应各自查询,不能命中同一份缓存")
	}
	if got := s.CachedQueryCount(); got != 2 {
		t.Fatalf("应该有两个缓存条目: %d", got)
	}
}

// 新增探测结果后,缓存必须失效(否则用户看到旧评分)。
func TestQueryCacheInvalidatedByProbe(t *testing.T) {
	s, c, calls := countingSvc(t, oneSub("a"), time.Minute)
	ctx := context.Background()
	_, _ = s.Query(ctx, Query{})
	n := *calls
	// 记一条延迟:version++
	s.ObserveLatency("a", c.t, 90)
	_, _ = s.Query(ctx, Query{})
	if *calls == n {
		t.Fatal("有新探测后缓存应失效,应重新拉目录")
	}
}

// TTL 过期后重新查询。
func TestQueryCacheExpires(t *testing.T) {
	s, c, calls := countingSvc(t, oneSub("a"), 30*time.Millisecond)
	ctx := context.Background()
	_, _ = s.Query(ctx, Query{})
	n := *calls
	time.Sleep(60 * time.Millisecond)
	c.t = c.t.Add(time.Minute)
	_, _ = s.Query(ctx, Query{})
	if *calls == n {
		t.Fatal("TTL 过期后应重新查询")
	}
}

// 关闭缓存(负数)时每次都要真算。
func TestQueryCacheDisabled(t *testing.T) {
	s, _, calls := countingSvc(t, oneSub("a"), -1)
	ctx := context.Background()
	_, _ = s.Query(ctx, Query{})
	_, _ = s.Query(ctx, Query{})
	if *calls < 2 {
		t.Fatalf("关闭缓存后应每次都查: %d", *calls)
	}
	if got := s.CachedQueryCount(); got != 0 {
		t.Fatalf("关闭缓存时不该有条目: %d", got)
	}
}
