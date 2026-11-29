package bandwidth

import (
	"context"
	"testing"
	"time"
)

// 切换测速站点后重新累计并立刻到期重测;切回原站点沿用此前样本。
func TestSamplesIsolatedByEndpoint(t *testing.T) {
	bw := map[string]any{"endpoint": "cloudflare"}
	now := time.Unix(1_800_000_000, 0)
	mbps := 10.0
	s := &Service{
		Now:     func() time.Time { return now },
		Profile: func(context.Context) (map[string]any, error) { return map[string]any{"bandwidth": bw}, nil },
		Nodes: func(context.Context) ([]NodeRef, error) {
			return []NodeRef{{Name: "a", Enabled: true}}, nil
		},
		Measure: func(context.Context, string, int64) MeasureResult { return MeasureResult{Mbps: mbps} },
	}
	ctx := context.Background()
	run := func(want int) {
		t.Helper()
		n, err := s.EnqueueDue(ctx)
		if err != nil || n != want {
			t.Fatalf("到期节点数应为 %d,得到 %d %v", want, n, err)
		}
		s.RunOnce(ctx)
	}
	view := func() Measurement {
		t.Helper()
		st, err := s.Status(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return st.Measurements["a"]
	}

	run(1)
	now = now.Add(time.Minute)
	bw["endpoint"] = "apple"
	if m := view(); len(m.History) != 0 || m.Mbps != 0 {
		t.Fatalf("换站点后不该看到旧样本: %+v", m)
	}
	mbps = 20
	run(1)
	if m := view(); len(m.History) != 1 || m.Mbps != 20 {
		t.Fatalf("应只有新站点的样本: %+v", m)
	}
	bw["endpoint"] = "cloudflare"
	if m := view(); len(m.History) != 1 || m.Mbps != 10 {
		t.Fatalf("切回原站点应沿用旧样本: %+v", m)
	}
	if got := s.Samples("a"); len(got) != 1 || got[0].Mbps != 10 {
		t.Fatalf("Samples 应按当前站点过滤: %+v", got)
	}
	run(0) // 原站点上次测完还没到周期
}

func TestCapPerBasis(t *testing.T) {
	var h []Sample
	for i := range 60 {
		h = append(h, Sample{At: int64(i), Basis: "apple"}, Sample{At: int64(i)})
	}
	if got := capPerBasis(h); len(got) != 2*maxSamplesPerBasis || got[0].At != 12 {
		t.Fatalf("每个站点各留 %d 条: %d", maxSamplesPerBasis, len(got))
	}
}
