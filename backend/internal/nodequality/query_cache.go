package nodequality

import (
	"strconv"
	"strings"
	"time"
)

// defaultQueryTTL 是查询结果缓存的有效期。
// 取 15 秒:面板上「节点评分」卡、节点悬浮窗、代理页评分表可能在同一屏刷新里各问一次,
// 15 秒足够把这些重复请求合并;又不会让刚测完的节点评分看起来「没更新」
// (前端 store 自己是 30 秒 TTL,后端比它短,保证用户点「刷新评分」时能拿到新值)。
const defaultQueryTTL = 15 * time.Second

// queryTTL 返回生效的 TTL;负数表示关闭缓存。
func (s *Service) queryTTL() (time.Duration, bool) {
	if s.QueryTTL < 0 {
		return 0, false
	}
	if s.QueryTTL == 0 {
		return defaultQueryTTL, true
	}
	return s.QueryTTL, true
}

// queryKey 把一次查询的全部参数拼成键。参数全等才算同一次查询,避免把翻页 / 搜索 /
// 展开不同订阅的结果串味。
func queryKey(q Query) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(q.Page))
	b.WriteByte('|')
	b.WriteString(strconv.Itoa(q.PageSize))
	b.WriteByte('|')
	if q.AllSubscriptions {
		b.WriteByte('1')
	}
	b.WriteByte('|')
	b.WriteString(q.Search)
	b.WriteByte('|')
	b.WriteString(q.Details)
	b.WriteByte('|')
	b.WriteString(strconv.Itoa(q.NodePage))
	b.WriteByte('|')
	b.WriteString(strconv.Itoa(q.NodePageSize))
	b.WriteByte('|')
	if q.AllNodes {
		b.WriteByte('1')
	}
	b.WriteByte('|')
	b.WriteString(q.Node)
	return b.String()
}

// cachedQuery 取缓存;没有、过期或缓存关闭时返回 false。
func (s *Service) getCachedQuery(q Query) (Result, bool) {
	ttl, on := s.queryTTL()
	if !on {
		return Result{}, false
	}
	key := queryKey(q)
	// 数据版本要在这里读:s.version 由 s.mu 保护,所以先取版本再进 qmu,
	// 避免两把锁交叉(写入路径只拿 s.mu,不会反过来拿 qmu)。
	s.mu.Lock()
	ver := s.version
	s.mu.Unlock()

	s.qmu.Lock()
	defer s.qmu.Unlock()
	c, ok := s.qcache[key]
	if !ok {
		return Result{}, false
	}
	// 有新的探测/流量写入 → 这份缓存已过期
	if c.ver != ver || time.Since(c.at) >= ttl {
		delete(s.qcache, key)
		return Result{}, false
	}
	return c.res, true
}

// storeCachedQuery 记下这次结果。缓存关闭或结果带错误时不记。
func (s *Service) storeCachedQuery(q Query, res Result) {
	if _, on := s.queryTTL(); !on {
		return
	}
	s.mu.Lock()
	ver := s.version
	s.mu.Unlock()

	s.qmu.Lock()
	defer s.qmu.Unlock()
	if s.qcache == nil {
		s.qcache = map[string]cachedQuery{}
	}
	s.qcache[queryKey(q)] = cachedQuery{res: res, at: time.Now(), ver: ver}
}

// invalidateQueryCache 清掉全部查询缓存。有新探测结果 / 新流量写入时调用,
// 否则用户会看到 15 秒前的旧评分。
func (s *Service) invalidateQueryCache() {
	s.qmu.Lock()
	defer s.qmu.Unlock()
	s.qcache = nil
}

// CachedQueryCount 返回当前缓存的条目数(测试与诊断用)。
func (s *Service) CachedQueryCount() int {
	s.qmu.Lock()
	defer s.qmu.Unlock()
	return len(s.qcache)
}
