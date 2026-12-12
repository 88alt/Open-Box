package nodequality

import (
	"context"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/scoreweights"
)

// 节点级历史:每个 condition 留最近 60 条;接口默认 10 条,升序,失败点 score=null。
func TestNodeScoreHistoryTrimAndRead(t *testing.T) {
	s, c := newSvc(t, oneSub("节点A"))
	ctx := context.Background()
	cond := nodeCondition((12 * time.Hour).Milliseconds(), scoreweights.Default())
	score := 80
	s.mu.Lock()
	s.loadLocked()
	for i := 0; i < 70; i++ {
		at := c.t.Add(time.Duration(i) * 30 * time.Second).UnixMilli()
		if i%10 == 9 {
			s.pushNodeScoreHistoryLocked("节点A", cond, NodeScorePoint{At: at, Failed: true})
			continue
		}
		sc := score + i
		s.pushNodeScoreHistoryLocked("节点A", cond, NodeScorePoint{At: at, Score: &sc, Provisional: true})
	}
	s.mu.Unlock()

	got := s.ScoreHistory(ctx, "节点A", 0)
	if len(got.History) != 10 {
		t.Fatalf("默认应返回 10 条,得到 %d", len(got.History))
	}
	if got.History[0].At >= got.History[len(got.History)-1].At {
		t.Fatalf("应按 at 升序: %+v", got.History)
	}
	last := got.History[len(got.History)-1]
	if !last.Failed || last.Score != nil {
		t.Fatalf("最后一条应是失败点(score=null): %+v", last)
	}

	all := s.ScoreHistory(ctx, "节点A", 100)
	if len(all.History) != maxNodeHistory {
		t.Fatalf("limit 应夹到 %d,得到 %d", maxNodeHistory, len(all.History))
	}
	if all.History[0].At != c.t.Add(10*30*time.Second).UnixMilli() {
		t.Fatalf("裁剪后应从第 10 条开始: %+v", all.History[0])
	}
	for _, p := range all.History {
		if p.Failed && p.Score != nil {
			t.Fatalf("失败点 score 必须是 null: %+v", p)
		}
	}

	empty := s.ScoreHistory(ctx, "不存在", 0)
	if empty.Tag != "不存在" || empty.History == nil || len(empty.History) != 0 {
		t.Fatalf("未知 tag 应返回空数组: %+v", empty)
	}
}

// 同一个 at 重复上报只留一条(30 秒轮询会反复报到同一时刻)。
func TestNodeScoreHistoryDedupe(t *testing.T) {
	s, _ := newSvc(t, oneSub("节点A"))
	cond := "c"
	score := 70
	s.mu.Lock()
	s.loadLocked()
	s.pushNodeScoreHistoryLocked("节点A", cond, NodeScorePoint{At: 100, Score: &score})
	s.pushNodeScoreHistoryLocked("节点A", cond, NodeScorePoint{At: 100, Score: &score})
	s.pushNodeScoreHistoryLocked("节点A", cond, NodeScorePoint{At: 99, Score: &score})
	s.mu.Unlock()
	if n := len(s.data.NodeHist[scoreKey("node-history", "节点A", cond)]); n != 1 {
		t.Fatalf("同一时刻应只留一条,得到 %d", n)
	}
}
