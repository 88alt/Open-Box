package system

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// IPv6 泄漏拦截(对齐上游 v0.1.462 system/firewall.mjs 的 applyIpv6Block)。
//
// 「IPv6」关着时,内核不给 tun 分 v6 地址、DNS 也只查 A;但局域网的 v6 仍按系统路由直接从
// WAN 出去——等于绕开隧道裸奔(而且终端拿到的还是运营商分配的全局地址)。上游因此在 fw4
// 里加一条具名规则:lan → wan、family ipv6、target REJECT。main 以前完全没有防火墙这一层,
// 这条规则也就跟着缺了。
//
// 与上游同一套写法:uci 里一条 firewall.openbox_v6block 段,按目标状态对齐;只有真的变了才
// commit + reload(fw4 reload 在规则多的机器上要几秒)。Debian / Docker 没有 fw4,直接跳过
// (上游同样按 platform === 'systemd' 一条都不写)。
const ipv6BlockSection = "firewall.openbox_v6block"

// ipv6BlockOptions 是这条规则的 uci 选项;顺序固定,便于比对。
var ipv6BlockOptions = [][2]string{
	{"name", "Open-Box Block IPv6 Leak"},
	{"src", "lan"},
	{"dest", "wan"},
	{"family", "ipv6"},
	{"target", "REJECT"},
}

// EnsureIPv6Block 把 fw4 里的 v6 拦截规则对齐到 enabled,返回是否真的改过 uci。
// 出错时调用方只记日志:防火墙不是内核能否启动的前提,不该因为它挡住部署。
func (s *Services) EnsureIPv6Block(ctx context.Context, enabled bool) (bool, error) {
	if s == nil || s.Run == nil || s.Kind != InitOpenWrt {
		return false, nil
	}
	exists, same, err := s.ipv6BlockState(ctx)
	if err != nil {
		return false, err
	}
	if !enabled {
		if !exists {
			return false, nil
		}
		if _, err := s.run(ctx, 10*time.Second, "uci", "-q", "delete", ipv6BlockSection); err != nil {
			return false, err
		}
		return true, s.commitFirewall(ctx)
	}
	if same {
		return false, nil
	}
	if exists {
		if _, err := s.run(ctx, 10*time.Second, "uci", "-q", "delete", ipv6BlockSection); err != nil {
			return false, err
		}
	}
	if _, err := s.run(ctx, 10*time.Second, "uci", "set", ipv6BlockSection+"=rule"); err != nil {
		return false, err
	}
	for _, kv := range ipv6BlockOptions {
		if _, err := s.run(ctx, 10*time.Second, "uci", "set", ipv6BlockSection+"."+kv[0]+"="+kv[1]); err != nil {
			return false, err
		}
	}
	return true, s.commitFirewall(ctx)
}

// ipv6BlockState 读这一段现在是什么样:exists 表示段存在,same 表示与目标完全一致。
func (s *Services) ipv6BlockState(ctx context.Context) (exists, same bool, err error) {
	r, err := s.run(ctx, 10*time.Second, "uci", "-q", "get", ipv6BlockSection)
	if err != nil {
		return false, false, err
	}
	if r.Code != 0 {
		// 段不存在(或读不到):按「要新建」处理。
		return false, false, nil
	}
	exists = true
	if strings.TrimSpace(r.Stdout) != "rule" {
		return true, false, nil
	}
	for _, kv := range ipv6BlockOptions {
		got, err := s.run(ctx, 10*time.Second, "uci", "-q", "get", ipv6BlockSection+"."+kv[0])
		if err != nil {
			return true, false, err
		}
		if got.Code != 0 || strings.TrimSpace(got.Stdout) != kv[1] {
			return true, false, nil
		}
	}
	return true, true, nil
}

// commitFirewall 提交 uci 并 reload fw4。reload 失败只报错,不回滚:规则已经写进 uci,
// 下次 reload 仍会生效;把它当致命错误会让部署在防火墙这一步卡死(上游同样只记警告)。
func (s *Services) commitFirewall(ctx context.Context) error {
	if _, err := s.run(ctx, 15*time.Second, "uci", "commit", "firewall"); err != nil {
		return err
	}
	if _, err := s.run(ctx, 30*time.Second, "/etc/init.d/firewall", "reload"); err != nil {
		return fmt.Errorf("防火墙规则已写入,但 reload 失败: %w", err)
	}
	return nil
}
