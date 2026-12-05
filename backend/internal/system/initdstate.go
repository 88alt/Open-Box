package system

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// OpenWrt 的内核服务脚本(openwrt/initd/openbox,与上游同步)在拉起内核时按几个文件决定怎么处理 dnsmasq:
//
//   - <配置目录>/config.meta.json 的 dnsMode(sing-box)、<配置目录>/mihomo-dnsmasq(mihomo,部署时写):
//     是 dnsmasq 模式就把 dnsmasq 的上游整组换成内核(uci),原值备份到 <数据目录>/dnsmasq-backup.txt,stop 时按备份还原;
//   - <数据目录>/dnsmasq-takeover.txt、dnsmasq-forward.conf:官方面板留下的转发清单,有就照抄。
//
// 只靠后端往 conf-dir 放 openbox-dns.conf 盖不掉 uci 里用户自己配的全局上游(旁路由上常见),dnsmasq 会挑应答快的那台,
// 走代理的域名就拿到被污染的真实地址。所以要把脚本认的这几个文件按本后端的实际情况维护好。
const (
	initdMetaFile     = "config.meta.json"
	initdBackupFile   = "dnsmasq-backup.txt"
	initdTakeoverFile = "dnsmasq-takeover.txt"
	initdForwardFile  = "dnsmasq-forward.conf"
)

// InitdDNSState 维护服务脚本读的 DNS 状态文件。
type InitdDNSState struct {
	ConfigDir, DataDir string
	// StopKernel 停内核服务(服务脚本的 stop 会按备份把 dnsmasq 还原)。
	StopKernel func(ctx context.Context) error
}

// Prepare 在停 / 重启 / 启动内核之前按此刻的 dns.mode 调整:
//   - 写 config.meta.json;
//   - dnsmasq 模式:删掉官方面板遗留的转发清单(本后端是全量接管,照抄旧清单会让一部分域名绕过内核);
//   - 别的模式、而脚本还留着接管备份(上次是 dnsmasq 模式,restart 不做清理):先停一次内核,让脚本把 dnsmasq 还原。
func (s *InitdDNSState) Prepare(ctx context.Context, mode string) error {
	meta, err := json.Marshal(map[string]string{"dnsMode": mode})
	if err != nil {
		return err
	}
	if err := store.WriteFileAtomic(filepath.Join(s.ConfigDir, initdMetaFile), append(meta, '\n'), 0o600); err != nil {
		return fmt.Errorf("写 %s 失败: %w", initdMetaFile, err)
	}
	if mode == "dnsmasq" {
		for _, name := range []string{initdTakeoverFile, initdForwardFile} {
			if err := os.Remove(filepath.Join(s.DataDir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("删除遗留的 %s 失败: %w", name, err)
			}
		}
		return nil
	}
	if _, err := os.Stat(filepath.Join(s.DataDir, initdBackupFile)); err != nil || s.StopKernel == nil {
		return nil
	}
	return s.StopKernel(ctx)
}
