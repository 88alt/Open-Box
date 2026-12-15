package singbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/kernelhttp"
)

// ErrRouteHistoryUnsupported 表示这个内核没有 /openbox/recent-routes。
// 官方 mihomo、sing-box 的控制接口都没有它,只有 Open-Box 的 mihomo 补丁有。
var ErrRouteHistoryUnsupported = errors.New("内核没有最近拨号记录接口")

// RecentRoute 是 Open-Box mihomo 补丁 `GET /openbox/recent-routes` 返回的一次拨号记录。
//
// 为什么需要:被规则拒绝(REJECT)、解析不出目标地址的连接,内核根本不建连接表条目,
// `/connections` 里查不到(2026-12-11 真机:探测被拒目标期间 220 帧快照全空)。上游 v0.1.511
// 的「真实路由」在这个位置照样给出命中的规则和线路,数据就来自这个接口 —— 拒绝的那次记录带
// `dialState:"rejected"`、`chains:["REJECT"]`,解析失败的那次带 `dialState:"failed"`、
// `chains:["DIRECT","其他"]`。v0.1.462 的 Node 后端没有这个接口,所以那边同位置是 notSeen。
//
// 记录与 `/connections` 的一条连接形状一致(链的顺序也一样:第一个是实际出口),整理成 KernelConn
// 后可以共用同一套解释(见 routetest.ViewOf)。
type RecentRoute struct {
	ID string
	// Network 是 tcp / udp;route-test 只认 tcp。
	Network string
	// InboundName 是入站名字(内核元数据里的 inboundName),面板自己的探测走面板入站。
	InboundName string
	SourceIP    string
	// SourcePort 是发起方的本地端口(十进制字符串);探测拿它和自己的本地端口对上号,
	// 比按目标地址猜准得多。
	SourcePort string
	// DestIP 是 metadata.destinationIP(fake-ip 时为空),RemoteDestIP 是实际连出去的地址。
	DestIP       string
	OriginDestIP string
	RemoteDestIP string
	DestPort     string
	// Host 是嗅探 / 解析出来的域名,IP 目标时为空。
	Host    string
	DNSMode string
	// Type 是入站类型(HTTPS / SOCKS / TUN ...),只作参考。
	Type string
	// Start 是这次拨号开始的时间;调用方按「探测开始之后」筛掉旧记录。
	Start       time.Time
	Chains      []string
	Rule        string
	RulePayload string
	// DialState 是这一跳的结果:established / failed / rejected。
	DialState string
	// DialError 是内核拨号失败的原因原文(拨号结束才出现;被规则拒绝时没有)。
	// 上游 v0.1.511 的「真实路由」在 TCP 方式下就是拿它当 exit.error 的。
	DialError string
	DialMS    int
}

// Conn 把记录整理成连接表里的一条,好和 /connections 的条目共用同一套解释。
func (r RecentRoute) Conn() KernelConn {
	return KernelConn{
		ID: r.ID, Chains: r.Chains,
		Source: r.SourceIP, SourcePort: r.SourcePort,
		Host: r.Host, DestIP: r.DestIP, RemoteDestIP: r.RemoteDestIP,
		Rule: r.Rule, RulePayload: r.RulePayload,
		Inbound: r.Type, InboundName: r.InboundName,
	}
}

// KernelRecentRoutes 读正在运行的内核记的最近拨号记录(控制地址取自它的配置)。
func KernelRecentRoutes(ctx context.Context, configFile string) ([]RecentRoute, error) {
	addr, secret, err := ControllerFromFile(configFile)
	if err != nil {
		return nil, err
	}
	return KernelRecentRoutesAt(ctx, addr, secret)
}

// KernelRecentRoutesAt 按控制地址和 secret 读最近拨号记录。接口不存在时返回 ErrRouteHistoryUnsupported。
func KernelRecentRoutesAt(ctx context.Context, addr, secret string) ([]RecentRoute, error) {
	cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	u := url.URL{Scheme: "http", Host: addr, Path: "/openbox/recent-routes"}
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	resp, err := kernelhttp.Do(req)
	if err != nil {
		return nil, errors.New("控制接口连不上(内核没在运行?)")
	}
	body, rerr := kernelhttp.ReadBody(resp, 8<<20)
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrRouteHistoryUnsupported
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("控制接口返回 %d", resp.StatusCode)
	}
	if rerr != nil {
		return nil, errors.New("最近拨号记录不是合法 JSON")
	}
	return parseRecentRoutes(bytes.NewReader(body))
}

func parseRecentRoutes(r io.Reader) ([]RecentRoute, error) {
	var doc struct {
		Routes []struct {
			ID        string   `json:"id"`
			Start     string   `json:"start"`
			Chains    []string `json:"chains"`
			Rule      string   `json:"rule"`
			Payload   string   `json:"rulePayload"`
			DialState string   `json:"dialState"`
			DialError string   `json:"dialError"`
			DialMS    int      `json:"dialMs"`
			Metadata  struct {
				Network       string `json:"network"`
				Type          string `json:"type"`
				SourceIP      string `json:"sourceIP"`
				SourcePort    any    `json:"sourcePort"`
				DestinationIP string `json:"destinationIP"`
				// OriginDestinationIP 是 fake-ip 场景下客户端原本要去的占位地址。
				OriginDestinationIP string `json:"originDestinationIP"`
				RemoteDestination   string `json:"remoteDestination"`
				DestinationPort     any    `json:"destinationPort"`
				InboundName         string `json:"inboundName"`
				Host                string `json:"host"`
				DNSMode             string `json:"dnsMode"`
			} `json:"metadata"`
		} `json:"routes"`
	}
	if err := json.NewDecoder(r).Decode(&doc); err != nil {
		return nil, errors.New("控制接口返回的最近路由不是合法 JSON")
	}
	out := make([]RecentRoute, 0, len(doc.Routes))
	for _, x := range doc.Routes {
		var start time.Time
		if x.Start != "" {
			if t, err := time.Parse(time.RFC3339Nano, x.Start); err == nil {
				start = t
			}
		}
		out = append(out, RecentRoute{
			ID: x.ID, Network: x.Metadata.Network, InboundName: x.Metadata.InboundName,
			SourceIP: x.Metadata.SourceIP, SourcePort: portText(x.Metadata.SourcePort),
			DestIP: x.Metadata.DestinationIP, OriginDestIP: x.Metadata.OriginDestinationIP,
			RemoteDestIP: x.Metadata.RemoteDestination, DestPort: portText(x.Metadata.DestinationPort),
			Host: x.Metadata.Host, DNSMode: x.Metadata.DNSMode, Type: x.Metadata.Type,
			Start: start, Chains: x.Chains, Rule: x.Rule, RulePayload: x.Payload,
			DialState: x.DialState, DialError: x.DialError, DialMS: x.DialMS,
		})
	}
	return out, nil
}

// portText 把端口字段统一成十进制字符串(内核有的版本给数字,有的给字符串)。
func portText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t > 0 {
			return fmt.Sprintf("%.0f", t)
		}
	case json.Number:
		return t.String()
	}
	return ""
}
