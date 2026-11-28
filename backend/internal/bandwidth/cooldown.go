package bandwidth

import "time"

// cooldownDuration 是命中「站点限流」后自动测速暂缓多久。
// 取 30 分钟:Cloudflare 那类测速站的限流窗口通常是分钟级,太短会在窗口内反复撞墙,
// 太长又会让「其实已经解封」的设备白等一轮。
const cooldownDuration = 30 * time.Minute

// setCooldown 记下「测速目标限流,暂缓到」的时刻(毫秒时间戳)。
// 同一轮里多个节点各自命中限流时会反复调,取较晚的那个(暂缓期只延长、不缩短)。
func (s *Service) setCooldown() {
	until := s.now().Add(cooldownDuration).UnixMilli()
	s.mu.Lock()
	defer s.mu.Unlock()
	if until > s.cooldownUntil {
		s.cooldownUntil = until
	}
}

// CooldownUntil 返回仍然有效的暂缓时刻(毫秒);没有或已过期返回 0。
func (s *Service) CooldownUntil() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activeCooldownLocked()
}
