package system

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// OpenWrt 的内核服务脚本(openwrt/initd/openbox,与上游同步)在拉起内核时按几个文件决定怎么处理 dnsmasq:
//
//   - <配置目录>/config.meta.json 的 dnsMode(sing-box)、<配置目录>/mihomo-dnsmasq(mihomo,部署时写):
//     是 dnsmasq 模式就照 <数据目录> 里的状态文件把 dnsmasq 的上游换成内核,stop 时按备份还原;
//   - <数据目录>/dnsmasq-backup.txt、dnsmasq-takeover.txt、dnsmasq-forward.conf:接管写了什么、用户基线是什么。
//
// 这三个文件由 DNSTakeover 自己维护(对齐上游 system/dns-takeover.mjs:接管在重启内核**之前**做完,
// 开机时服务脚本照抄状态文件重新接管,否则 dnsmasq 走运营商上游又被 nft 劫回内核,打环到全 LAN 无解析)。
// 这里只负责写 config.meta.json —— 部署第 4 步「落盘」里服务脚本唯一需要的那份。
const initdMetaFile = "config.meta.json"

// InitdDNSState 维护服务脚本读的 DNS 状态文件。
type InitdDNSState struct {
	ConfigDir, DataDir string
}

// Prepare 在动内核之前按此刻的 dns.mode 写 config.meta.json。dnsmasq 的接管 / 还原由 DNSTakeover 做,
// 这里一个字都不碰那三个文件(以前在这里删过,会把刚写好的接管状态删掉,开机就重放不出来)。
func (s *InitdDNSState) Prepare(_ context.Context, mode string) error {
	meta, err := json.Marshal(map[string]string{"dnsMode": mode})
	if err != nil {
		return err
	}
	if err := store.WriteFileAtomic(filepath.Join(s.ConfigDir, initdMetaFile), append(meta, '\n'), 0o600); err != nil {
		return fmt.Errorf("写 %s 失败: %w", initdMetaFile, err)
	}
	return nil
}
