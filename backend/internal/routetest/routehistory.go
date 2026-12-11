package routetest

import (
	"context"
	"strings"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

// 连接表里查不到这条探测时(mihomo 下被规则拒绝的目标、解析不出地址的域名),用内核自己记的
// 「最近拨号」记录补上「命中了哪条规则、准备走哪条线」。
//
// 为什么是这么补的:这两类连接在内核里根本不成连接 —— REJECT 直接把连接关掉,解析失败也立即收尾,
// `/connections` 里一条都不会出现(2026-12-11 真机:探测被拒目标期间 220 帧快照全空)。上游 v0.1.511
// 在同一个位置却给得出内容,来源是 mihomo 补丁的 `GET /openbox/recent-routes`:那里面每次拨号都记着
// chains / rule / rulePayload / dialState,被拒的带 `dialState:"rejected"`,解析失败的带
// `dialState:"failed"`。v0.1.462 的 Node 后端没有这个接口(474 的 api/route-test.mjs 只读连接表),
// 所以那边同位置是 notSeen —— 这条补法只对 mihomo 生效。

// probeSlack 比对记录时间时允许的回退量。探测开始与内核记 start 的先后差不了几百毫秒,
// 留 2 秒只是为了不受两端时钟抖动影响;记录本身是环形的、只留最近若干条。
const probeSlack = 2 * time.Second

// pickRecentRoute 从最近拨号记录里挑出这次探测的那一条。
// 首选「来源端口就是探测自己的本地端口」的(同端口撞车的概率可以忽略),其次才按目标地址认。
func pickRecentRoute(routes []singbox.RecentRoute, target, port string, since time.Time) (singbox.RecentRoute, bool) {
	var byPort, byTarget *singbox.RecentRoute
	cut := since.Add(-probeSlack)
	for i := range routes {
		r := &routes[i]
		if r.Network != "" && !strings.EqualFold(r.Network, "tcp") {
			continue // 面板的探测全是 TCP,UDP 记录不动它
		}
		if !r.Start.IsZero() && r.Start.Before(cut) {
			continue
		}
		if len(r.Chains) == 0 {
			continue
		}
		if port != "" && r.SourcePort == port {
			if byPort == nil || r.Start.After(byPort.Start) {
				byPort = r
			}
			continue
		}
		if target != "" && routeTargetMatches(*r, target) {
			if byTarget == nil || r.Start.After(byTarget.Start) {
				byTarget = r
			}
		}
	}
	if byPort != nil {
		return *byPort, true
	}
	if byTarget != nil {
		return *byTarget, true
	}
	return singbox.RecentRoute{}, false
}

// routeTargetMatches 判断一条记录是不是这次探测的目标:域名看 host,IP 目标看目标地址
// (走 fake-ip 时客户端发起的占位地址在 originDestinationIP)。
func routeTargetMatches(r singbox.RecentRoute, target string) bool {
	if r.Host != "" && strings.EqualFold(r.Host, target) {
		return true
	}
	for _, ip := range []string{r.DestIP, r.OriginDestIP, r.RemoteDestIP} {
		if ip != "" && ip == target {
			return true
		}
	}
	return false
}

// recentRoute 取这次探测在内核那边的那条记录(没有就返回 false)。
//
// 记录在拨号结束前是 dialState:"dialing",结束才带上 dialError;waitFinal 为真时(TCP 方式)
// 一直读到它不再是 dialing 为止——上游 v0.1.511 的 TCP 探测就是等内核把这次拨号跑完,
// 再按记录给结论与错误原文(2026-12-11 真机:黑洞地址要等约 5 秒才有 `i/o timeout`)。
// 预算 6 秒,免得内核一直不结束把我们拖住。
func (s *Service) recentRoute(ctx context.Context, in Input, port string, since time.Time, waitFinal bool) (singbox.RecentRoute, bool) {
	if s.RecentRoutes == nil {
		return singbox.RecentRoute{}, false
	}
	deadline := time.Now().Add(6 * time.Second)
	for {
		rctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		routes, err := s.RecentRoutes(rctx)
		cancel()
		if err != nil || len(routes) == 0 {
			return singbox.RecentRoute{}, false
		}
		rec, ok := pickRecentRoute(routes, in.Target, port, since)
		if !ok {
			return singbox.RecentRoute{}, false
		}
		if !waitFinal || rec.DialState != "dialing" || time.Now().After(deadline) {
			return rec, true
		}
		select {
		case <-ctx.Done():
			return rec, true
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// fillFromRecent 用最近拨号记录补上规则与线路。补上了返回 true。
func fillFromRecent(ex *Exit, rec singbox.RecentRoute, cfg ViewConfig) bool {
	// 记录和连接表的一条同形,交给同一套解释:链反序、DIRECT / REJECT 换成配置里的名字、
	// mihomo 的 `类型(内容)` 拼装、无域名前提摘掉、destinationIP 退回 remoteDestination。
	conn := rec.Conn()
	v, ok := ViewOf(&conn, nil, cfg)
	if !ok {
		return false
	}
	ex.Rule, ex.RulePayload = v.Rule, v.RulePayload
	ex.Chains = v.Chains
	ex.DestinationIP = v.DestinationIP
	ex.NoDomain = v.NoDomain
	ex.Owner = v.Owner
	via := v.ViaProxy
	ex.ViaProxy = &via
	ex.NotSeen = false
	ex.seen = true
	return true
}
