package subs

import (
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

func TestBackfillUsageAtFromUpdatedAt(t *testing.T) {
	recs := []Record{
		{UpdatedAt: 1797573541021, Usage: &sub.Usage{}},
		{UpdatedAt: 5, Usage: &sub.Usage{At: 99}},
		{UpdatedAt: 7, Usage: nil},
	}
	backfillUsageAt(recs)
	if recs[0].Usage.At != 1797573541021 {
		t.Fatalf("缺 at 应按 UpdatedAt 回填: %+v", recs[0].Usage)
	}
	if recs[1].Usage.At != 99 {
		t.Fatalf("已有 at 不应被改: %+v", recs[1].Usage)
	}
}
