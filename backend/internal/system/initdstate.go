package system

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// OpenWrt 的内核服务脚本(openwrt/initd/openbox,与上游同步)在拉起内核时按几个文件决定怎么处理 dnsmasq:
//
//   - <配置目录>/config.meta.json 的 dnsMode(sing-box)、<配置目录>/mihomo-dnsmasq(mihomo,部署时写):
//     是 dnsmasq 模式就照 <数据目录> 里的状态文件把 dnsmasq 的上游换成内核,stop 时按备份还原;
//     状态文件不在(部署失败回滚时会被删掉)而元数据写着 `"dnsForward": "none"` 时什么都不动;
//   - <数据目录>/dnsmasq-backup.txt、dnsmasq-takeover.txt、dnsmasq-forward.conf:接管写了什么、用户基线是什么。
//
// 这三个文件由 DNSTakeover 自己维护(对齐上游 system/dns-takeover.mjs:接管在重启内核**之前**做完,
// 开机时服务脚本照抄状态文件重新接管,否则 dnsmasq 走运营商上游又被 nft 劫回内核,打环到全 LAN 无解析)。
// 这里只负责写 config.meta.json —— 部署第 4 步「落盘」里服务脚本要的那份,加上 firstLayer 的 DNS 转发判定
// (上游 system/deploy.mjs 的 dnsForwardMeta,见 dnsmeta.go)。
const initdMetaFile = "config.meta.json"

// InitdDNSState 维护服务脚本读的 DNS 状态文件。
type InitdDNSState struct {
	ConfigDir, DataDir string
}

func (s *InitdDNSState) metaPath() string { return filepath.Join(s.ConfigDir, initdMetaFile) }

// update 读改写 config.meta.json:已有的键原样留着,只改 mut 动过的那几个。
// 以前这里是整份覆盖成 {"dnsMode": …},于是先写的 firstLayer 会被后写的 Prepare 抹掉。
func (s *InitdDNSState) update(mut func(meta map[string]any)) error {
	meta := map[string]any{}
	if raw, err := os.ReadFile(s.metaPath()); err == nil {
		// 读不懂(老版本写的 / 被人手改坏了)就当空的:下面会整份重写,服务脚本要的 dnsMode 不会丢
		_ = json.Unmarshal(raw, &meta)
	}
	if meta == nil {
		meta = map[string]any{}
	}
	mut(meta)
	text, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	if err := store.WriteFileAtomic(s.metaPath(), append(text, '\n'), 0o600); err != nil {
		return fmt.Errorf("写 %s 失败: %w", initdMetaFile, err)
	}
	return nil
}

// Prepare 在动内核之前按此刻的 dns.mode 写 config.meta.json。dnsmasq 的接管 / 还原由 DNSTakeover 做,
// 这里一个字都不碰那三个文件(以前在这里删过,会把刚写好的接管状态删掉,开机就重放不出来)。
func (s *InitdDNSState) Prepare(_ context.Context, mode string) error {
	return s.update(func(meta map[string]any) { meta["dnsMode"] = mode })
}

// RecordForward 把这次部署的 DNS 转发判定写进元数据的 firstLayer(上游 writeConfigAndMeta 里的
// firstLayer.dnsMode + dnsForwardMeta)。在接管应用**之后**写:应用阶段可能把计划降级(名单写不进 dnsmasq、
// 路由器自己没有可用上游),元数据必须记实际执行的那份(上游 deploy.mjs 第 5 步之后那次重写)。
func (s *InitdDNSState) RecordForward(_ context.Context, mode string, planned, applied TakeoverPlan) error {
	return s.update(func(meta map[string]any) {
		fl, _ := meta["firstLayer"].(map[string]any)
		if fl == nil {
			fl = map[string]any{}
		}
		fl["dnsMode"] = mode
		for k, v := range DNSForwardMeta(mode, applied, planned) {
			fl[k] = v
		}
		meta["firstLayer"] = fl
	})
}

// RecordRoutingHash 把「这份配置是按哪份分流设置生成的」记进元数据的 routingHash(上游 system/deploy.mjs
// 第 329 行的 `routingHash: routingFingerprint(profile.routing)`)。
//
// 部署成功 / 内核启动时写。热切换(FlipeSyncer)写开关文件之前拿它和此刻的档案比:分流改过而内核还在跑
// 旧配置时,按新设置算开关会写错文件(上游 api/deploy-runner.mjs 的 applyHotFlip 第 262 行那道闸)。
// 用同一份 config.meta.json,不另建存储;hash 为空串时等于「没有记录」,调用方不拦。
func (s *InitdDNSState) RecordRoutingHash(_ context.Context, hash string) error {
	return s.update(func(meta map[string]any) { meta["routingHash"] = hash })
}

// ReadRoutingHash 读 <configDir>/config.meta.json 里记下的分流指纹。
// 没有元数据、读不懂、或者里面没有这个键 / 是空串,都返回 ok=false —— 调用方按「没有记录」处理,
// 不猜「分流改过」(与 pending.go「没有记录 = 不判断」同一个口径)。
func ReadRoutingHash(configDir string) (string, bool) {
	raw, err := os.ReadFile(filepath.Join(configDir, initdMetaFile))
	if err != nil {
		return "", false
	}
	var doc struct {
		RoutingHash string `json:"routingHash"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil || doc.RoutingHash == "" {
		return "", false
	}
	return doc.RoutingHash, true
}
