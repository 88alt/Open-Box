// Package corewatch 是面板运行期的内核看门狗(对齐上游 v0.1.495)。
//
// 要解决的问题:内核(sing-box / mihomo)因为配置或资源问题反复异常退出时,服务管理器
// (procd / systemd)的重启限流可能已经放弃,或它在「起来→崩→起来」之间空转,
// 用户只看到网络断了却不知道原因。看门狗在面板侧独立观察:短时间内连续崩溃达到阈值,
// 就**停止无意义的重启尝试**并留下一条可读的原因,由面板提示「内核反复退出,已暂停自动回收」。
//
// 与上游的差异说明:上游是闭源实现,这里按 release note 的描述自行实现——判定口径是
// 「窗口内连续崩溃次数」,不猜它的内部阈值细节。默认值是保守的:
// 5 分钟内连续 3 次启动失败(或起来不到 30 秒又退出)才判定为「反复崩溃」。
package corewatch

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Status 是看门狗对外的可读状态。
type Status struct {
	// Tripped 表示已经判定「内核反复退出」并暂停自动回收。
	Tripped bool
	// Crashes 是当前窗口内的连续崩溃次数。
	Crashes int
	// Since 是本次窗口内第一次崩溃的时刻(RFC3339);没有崩溃时为空。
	Since string
	// LastError 是触发判定时的原因说明,可直接展示给用户。
	LastError string
}

// Options 是看门狗的判定参数,零值用默认值。
type Options struct {
	// Window 是「连续崩溃」的统计窗口,默认 5 分钟。
	Window time.Duration
	// Threshold 是窗口内触发暂停的崩溃次数,默认 3。
	Threshold int
	// ShortRun 是「起来没多久就退出」的判定线,默认 30 秒。
	ShortRun time.Duration
	// Interval 是检查间隔,默认 15 秒。
	Interval time.Duration
	// Log 可为空。
	Log *slog.Logger
}

func (o *Options) fill() {
	if o.Window <= 0 {
		o.Window = 5 * time.Minute
	}
	if o.Threshold <= 0 {
		o.Threshold = 3
	}
	if o.ShortRun <= 0 {
		o.ShortRun = 30 * time.Second
	}
	if o.Interval <= 0 {
		o.Interval = 15 * time.Second
	}
}

// Controller 是看门狗看到的内核服务(测试里换假的)。
type Controller interface {
	// Running 返回内核此刻是否在运行,以及它已经运行了多久(拿不到时长时返回 nil)。
	Running(ctx context.Context) (running bool, uptime *time.Duration, err error)
}

// Service 是看门狗本体。并发安全。
type Service struct {
	ctl  Controller
	opts Options
	now  func() time.Time

	mu       sync.Mutex
	tripped  bool
	crashes  int
	firstAt  time.Time
	lastErr  string
	lastSeen bool // 上一次观察时是否在运行
}

// New 创建看门狗。ctl 为空时 Run 直接返回(不观察)。
func New(ctl Controller, opts Options) *Service {
	opts.fill()
	return &Service{ctl: ctl, opts: opts, now: time.Now}
}

// Status 返回当前状态。
func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := Status{Tripped: s.tripped, Crashes: s.crashes, LastError: s.lastErr}
	if !s.firstAt.IsZero() {
		st.Since = s.firstAt.Format(time.RFC3339)
	}
	return st
}

// Reset 清掉判定,允许重新观察(用户在面板里点「重新启动内核」后调用)。
func (s *Service) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tripped = false
	s.crashes = 0
	s.firstAt = time.Time{}
	s.lastErr = ""
}

// Run 是后台循环,ctx 取消时退出。
func (s *Service) Run(ctx context.Context) {
	if s.ctl == nil {
		return
	}
	t := time.NewTicker(s.opts.Interval)
	defer t.Stop()
	for {
		s.check(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// check 观察一次。判定规则:
//   - 上次在跑、这次不在了 → 记一次崩溃;
//   - 窗口内累计到 Threshold → 判定反复崩溃,tripped = true 并写明原因;
//   - 一直跑着(且已跑过 ShortRun)→ 清空计数(稳定运行即视为恢复)。
func (s *Service) check(ctx context.Context) {
	running, uptime, err := s.ctl.Running(ctx)
	if err != nil {
		// 查不到状态不算崩溃,也不清计数(避免把偶发的查询失败当成恢复)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()

	if running {
		// 稳定运行够久 → 视为恢复,清零
		if uptime != nil && *uptime >= s.opts.ShortRun {
			s.crashes = 0
			s.firstAt = time.Time{}
			if s.tripped {
				s.tripped = false
				s.lastErr = ""
			}
		}
		s.lastSeen = true
		return
	}

	// 不在运行:只有「上次在跑」才算一次崩溃(避免停着不动时一直累加)
	if s.lastSeen {
		if s.crashes == 0 {
			s.firstAt = now
		}
		// 窗口过期则重新计数
		if !s.firstAt.IsZero() && now.Sub(s.firstAt) > s.opts.Window {
			s.crashes = 0
			s.firstAt = now
		}
		s.crashes++
		if s.crashes >= s.opts.Threshold && !s.tripped {
			s.tripped = true
			s.lastErr = "内核在短时间内反复退出(窗口内 " + itoa(s.crashes) + " 次),已暂停自动回收,请检查配置或资源后手动启动"
			if s.opts.Log != nil {
				s.opts.Log.Warn("内核反复退出,看门狗已暂停自动回收", "crashes", s.crashes, "window", s.opts.Window.String())
			}
		}
	}
	s.lastSeen = false
}

// itoa 是避免引入 strconv 的小工具(只为拼一条提示)。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
