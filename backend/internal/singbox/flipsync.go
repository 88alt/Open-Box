package singbox

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

// FlipSyncer 让 DNS 解析的方向(热切换开关 obflip-*)跟着内核此刻的节点选择走。
//
// 为什么需要:每个站点集在 DNS 里有「走代理(FakeIP / 代理侧解析)」和「走直连」两支,由开关文件决定此刻哪支生效。
// 开关只在部署时写一次,按当时的选择算;用户随后在代理页(或故障转移)改了选择,连接方向变了,
// 开关却没人翻面——于是连接走代理、域名却仍由直连 DNS 解析,境外域名拿到被污染的真实地址,
// 终端连过去超时。上游由 Node 端在选择变化时重写开关文件,自研版此前只在部署时写。
//
// 做法:每隔 Interval 读一次内核各 selector 组的当前选择(一次本机 GET /proxies,很轻),
// 只在选择和上次不同(或刚启动、内核刚起来)时才重新装配,把新的开关状态写回已部署配置引用的开关文件;
// 有文件真的变了,再清一次 DNS 缓存,免得之前按旧方向解析的答案继续被用。
type FlipSyncer struct {
	// Selections 读内核此刻的选择;内核没在跑返回 error。
	Selections func(ctx context.Context) (map[string]any, error)
	// Build 按当前档案和内核此刻的选择装配(*Generator.Build,已接 WithSelections)。
	Build func(ctx context.Context) (*Built, error)
	// Config 读已部署的配置(开关文件路径取自它,和内核实际引用的一致)。
	Config func() (map[string]any, error)
	Files  Files
	// Active 为假(例如当前内核是 mihomo)时什么也不做;nil = 总是启用。
	Active func() bool
	// AfterChange 在有开关文件被改写之后调用(清 DNS 缓存);可为 nil。
	AfterChange func(ctx context.Context)
	// Interval 是检查间隔,默认 3 秒;失败后退避 Backoff,默认 30 秒。
	Interval time.Duration
	Backoff  time.Duration
	Log      *slog.Logger

	last      string
	holdUntil time.Time
	now       func() time.Time // 测试用
}

func (s *FlipSyncer) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// Run 一直运行到 ctx 取消。
func (s *FlipSyncer) Run(ctx context.Context) {
	iv := s.Interval
	if iv <= 0 {
		iv = 3 * time.Second
	}
	t := time.NewTicker(iv)
	defer t.Stop()
	for {
		s.Tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Tick 做一次检查,选择没变就什么也不做。
func (s *FlipSyncer) Tick(ctx context.Context) {
	if s.Active != nil && !s.Active() {
		s.last = ""
		return
	}
	sel, err := s.Selections(ctx)
	if err != nil {
		s.last = "" // 内核没在跑:等它起来之后重新对一次
		return
	}
	key := selectionKey(sel)
	if key == s.last || s.clock().Before(s.holdUntil) {
		return
	}
	changed, err := s.SyncOnce(ctx)
	if err != nil {
		b := s.Backoff
		if b <= 0 {
			b = 30 * time.Second
		}
		s.holdUntil = s.clock().Add(b)
		if s.Log != nil {
			s.Log.Warn("热切换开关没能跟上内核当前的节点选择,稍后重试", "error", err)
		}
		return
	}
	s.last = key
	if len(changed) > 0 {
		if s.Log != nil {
			s.Log.Info("热切换开关已按内核当前的节点选择重写", "files", len(changed))
		}
		if s.AfterChange != nil {
			s.AfterChange(ctx)
		}
	}
}

// SyncOnce 装配一次并把开关状态写回,返回被改写的文件。core 没给 flipFlags(旧版本)时什么也不做。
func (s *FlipSyncer) SyncOnce(ctx context.Context) ([]string, error) {
	built, err := s.Build(ctx)
	if err != nil {
		return nil, err
	}
	if built == nil || built.FlipFlags == nil {
		return nil, nil
	}
	cfg, err := s.Config()
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, errors.New("没有已部署的配置")
	}
	return s.Files.WriteFlipFlags(cfg, built.FlipFlags)
}

// selectionKey 是选择的规范化表示(map 序列化按键排序,同样的选择得到同样的串)。
func selectionKey(sel map[string]any) string {
	b, err := json.Marshal(sel)
	if err != nil {
		return ""
	}
	return string(b)
}
