package clientapp

import (
	"errors"
	"sync"
	"time"
)

// App 公开接口共用的错误与按来源 IP 的限速。
//
// 上游 v0.1.462 没有 GET /client/v1/config?p=<nonce> 这个口(客户端配置只走
// GET /client/v1/:routerId/config/:token 和导出文件),main 里那份旧同步口已删除;
// 剩下的公开取回口 GET /client/v1/share?sid=&g=(共享网络服务器的 App 码)沿用原来的口径:
//
//	开关关着 → ErrDisabled(只读状态文件,不进任何密码运算);
//	来源 IP 被锁 → *LimitedError;
//	sid / 代数对不上 → ErrSyncNotFound。

var (
	// ErrDisabled:同步开关关着。
	ErrDisabled = errors.New("同步开关关着")
	// ErrSyncNotFound:没有这个配对 / 取回凭据对不上。
	ErrSyncNotFound = errors.New("没有这个配对")
)

// LimitedError:来源 IP 被限速,After 是还要等多久。
type LimitedError struct{ After time.Duration }

func (e *LimitedError) Error() string { return "尝试太频繁,请稍后再试" }

// syncLimiter 按来源 IP 限制连续失败的取回:连续失败 10 次后锁定,从 1 分钟起逐次翻倍、封顶 15 分钟;
// 15 分钟内没有新的失败则清零。
type syncLimiter struct {
	mu      sync.Mutex
	entries map[string]*syncAttempt
}

type syncAttempt struct {
	fails       int
	last        time.Time
	lockedUntil time.Time
}

const (
	syncMaxTracked = 1024
	syncFreeFails  = 10
	syncBaseLock   = time.Minute
	syncMaxLock    = 15 * time.Minute
	syncForget     = 15 * time.Minute
)

func (l *syncLimiter) blocked(ip string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if a, ok := l.entries[ip]; ok {
		if d := a.lockedUntil.Sub(now); d > 0 {
			return d
		}
	}
	return 0
}

func (l *syncLimiter) fail(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.entries == nil {
		l.entries = map[string]*syncAttempt{}
	}
	a, ok := l.entries[ip]
	if !ok {
		if len(l.entries) >= syncMaxTracked {
			for k, v := range l.entries {
				if now.After(v.lockedUntil) && now.Sub(v.last) > syncForget {
					delete(l.entries, k)
				}
			}
			if len(l.entries) >= syncMaxTracked { // 仍然满了:宁可放松一次,也不让表无限增长
				l.entries = map[string]*syncAttempt{}
			}
		}
		a = &syncAttempt{}
		l.entries[ip] = a
	}
	if now.Sub(a.last) > syncForget {
		a.fails = 0
	}
	a.fails++
	a.last = now
	if a.fails >= syncFreeFails {
		shift := min(a.fails-syncFreeFails, 5)
		a.lockedUntil = now.Add(min(syncBaseLock<<shift, syncMaxLock))
	}
}
