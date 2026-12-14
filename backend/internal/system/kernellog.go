package system

// 读内核最近的日志行(对齐上游 v0.1.462 system/deploy.mjs 的 kernelLogLines)。
//
// 部署重启内核之后,「起不来」的真实原因只在内核自己的 FATAL 那一行里;`sing-box check` 查不出来的错
// (tun 撞上旧状态、nft 提交被拒之类)进程起来之后才报。部署据此认原因、决定要不要再起一次。
// 只在 OpenWrt 上读 logread;别的平台返回空(不猜,不报错)。

import (
	"context"
	"strings"
	"time"
)

// KernelLogLines 返回 `logread -e <comm>` 的全部行(整份环形缓冲,调用方自己按标记截取)。
// 读不到、不是 OpenWrt、comm 为空都返回 nil —— 这是辅助信息,不能让部署因此失败。
func (s *Services) KernelLogLines(ctx context.Context, comm string) []string {
	if s == nil || (s.Run == nil && s.RunLog == nil) || s.Kind != InitOpenWrt || strings.TrimSpace(comm) == "" {
		return nil
	}
	run := s.RunLog
	if run == nil {
		run = s.Run
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	res, err := run(cctx, "logread", "-e", comm)
	if err != nil && cctx.Err() != nil {
		return nil
	}
	if err != nil || res.Code != 0 || res.Stdout == "" {
		return nil
	}
	out := []string{}
	for _, line := range strings.Split(res.Stdout, "\n") {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
