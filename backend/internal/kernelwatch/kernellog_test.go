package kernelwatch

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// 日志超过 4 KiB 时，标记之后的 FATAL 仍要能读到。
// 这条覆盖的是 KernelLogLines 走 RunLog（大缓冲），而不是 ExecRunner 的 4 KiB 截断。
func TestKernelLogLinesKeepsLateFatal(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&b, "Mon Dec 14 16:00:00 2026 daemon.info mihomo[100]: filler line %03d %s\n", i, strings.Repeat("x", 20))
	}
	b.WriteString("Mon Dec 14 16:00:01 2026 daemon.err mihomo[999]: time=\"2026-12-14T16:00:01+08:00\" level=fatal msg=\"mock: late crash after 3s\"\n")

	s := &system.Services{
		Kind: system.InitOpenWrt,
		Run: func(context.Context, string, ...string) (system.RunResult, error) {
			t.Fatal("KernelLogLines 应优先用 RunLog，不该退回 4 KiB 的 Run")
			return system.RunResult{}, nil
		},
		RunLog: func(context.Context, string, ...string) (system.RunResult, error) {
			return system.RunResult{Stdout: b.String()}, nil
		},
	}
	lines := s.KernelLogLines(context.Background(), "mihomo")
	if len(lines) < 300 {
		t.Fatalf("被截断了: %d 行", len(lines))
	}
	// 标记取最后一条 filler，晚于标记的 FATAL 必须还在。
	mark := MarkOf(lines[:300])
	if got := LastFatal(lines, mark, true); !strings.Contains(got, "late crash after 3s") {
		t.Fatalf("标记之后的 FATAL 没读到: %q", got)
	}
}
