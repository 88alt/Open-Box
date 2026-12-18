// Package kernelctl 按「当前路由器内核」选控制接口,读连接快照 / 代理列表 / 清 DNS 缓存 / 订阅日志。
//
// 为什么需要:sing-box 的控制地址在 <ConfigDir>/config.json,mihomo 的在 <ConfigDir>/mihomo.yaml,
// 但两个内核的 Clash API 形状一致。以前这几处都写死读 config.json,mihomo 下读到的是过期的 sing-box 配置,
// 于是概览的连接数 / 活跃终端恒为 0、路由测试与终端测试拿不到连接快照。
// 内核读不出来(文件不存在 / 内容不合法)时按 sing-box,与 system.ReadRouterKernel 的默认一致。
package kernelctl

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// Ctl 持有配置目录和「取当前内核」的函数(nil 按 sing-box)。
type Ctl struct {
	ConfigDir string
	Kernel    func() (string, error)
}

func (c Ctl) mihomo() bool {
	if c.Kernel == nil {
		return false
	}
	k, err := c.Kernel()
	return err == nil && k == system.KernelMihomo
}

// target 返回控制地址、secret;mihomo 没有 direct 出站 tag 的配置可读,DirectTags 固定 DIRECT。
func (c Ctl) target() (addr, secret string, direct []string, err error) {
	if c.mihomo() {
		a, s, err := mihomo.ControllerFromFile(filepath.Join(c.ConfigDir, "mihomo.yaml"))
		if err != nil {
			return "", "", nil, err
		}
		d := singbox.DialAddr(a)
		if d == "" {
			return "", "", nil, errors.New("mihomo 的控制接口不是 host:port 形式")
		}
		return d, s, []string{"DIRECT"}, nil
	}
	a, s, err := singbox.ControllerFromFile(filepath.Join(c.ConfigDir, "config.json"))
	return a, s, nil, err
}

// Target 返回当前内核 Clash API 的控制地址和 secret（后台探测 / 控制接口调用用）。
func (c Ctl) Target() (addr, secret string, err error) {
	a, s, _, err := c.target()
	return a, s, err
}

// Connections 读连接快照。sing-box 的 DirectTags 取自配置里的 direct 出站,mihomo 固定为 DIRECT。
func (c Ctl) Connections(ctx context.Context) (singbox.KernelSnapshot, error) {
	if !c.mihomo() {
		return singbox.KernelConnections(ctx, filepath.Join(c.ConfigDir, "config.json"))
	}
	addr, secret, direct, err := c.target()
	if err != nil {
		return singbox.KernelSnapshot{}, err
	}
	snap, err := singbox.KernelConnectionsAt(ctx, addr, secret)
	if err != nil {
		return singbox.KernelSnapshot{}, err
	}
	snap.DirectTags = direct
	return snap, nil
}

// Proxies 读代理列表。
func (c Ctl) Proxies(ctx context.Context) ([]singbox.KernelProxy, error) {
	if !c.mihomo() {
		return singbox.KernelProxies(ctx, filepath.Join(c.ConfigDir, "config.json"))
	}
	addr, secret, _, err := c.target()
	if err != nil {
		return nil, err
	}
	return singbox.KernelProxiesAt(ctx, addr, secret)
}

// FlushDNS 清内核 DNS 缓存。
func (c Ctl) FlushDNS(ctx context.Context) error {
	if !c.mihomo() {
		return singbox.KernelFlushDNS(ctx, filepath.Join(c.ConfigDir, "config.json"))
	}
	addr, secret, _, err := c.target()
	if err != nil {
		return err
	}
	return singbox.KernelFlushDNSAt(ctx, addr, secret)
}

// RecentRoutes 读内核记的最近拨号记录。只有 Open-Box 的 mihomo 补丁有 /openbox/recent-routes,
// 官方 mihomo 与 sing-box 都没有(route-test 用来补「被拒绝 / 解析失败」那两类连接,见 routetest/routehistory.go)。
func (c Ctl) RecentRoutes(ctx context.Context) ([]singbox.RecentRoute, error) {
	if !c.mihomo() {
		return nil, singbox.ErrRouteHistoryUnsupported
	}
	addr, secret, _, err := c.target()
	if err != nil {
		return nil, err
	}
	return singbox.KernelRecentRoutesAt(ctx, addr, secret)
}

// OpenLogs 订阅内核日志。
func (c Ctl) OpenLogs(ctx context.Context) (*singbox.LogTap, error) {
	if !c.mihomo() {
		return singbox.OpenKernelLogs(ctx, filepath.Join(c.ConfigDir, "config.json"))
	}
	addr, secret, _, err := c.target()
	if err != nil {
		return nil, err
	}
	return singbox.OpenKernelLogsAt(ctx, addr, secret)
}
