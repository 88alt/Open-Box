package system

// 重启内核之前的设备核对(对齐上游 v0.1.462 system/deploy.mjs 第 7 步的 tun 部分)。
//
// 有的固件没装 / 没加载 tun 模块,内核起来就 FATAL:open /dev/net/tun: no such file or directory
// (上游 GitHub #12)。先试着 modprobe 一次,还没有就明说要装 kmod-tun,别让用户对着内核的英文
// 报错猜。

import (
	"context"
	"fmt"
	"os"
	"time"
)

// TunDevice 是内核 tun 入站要的设备文件。
const TunDevice = "/dev/net/tun"

// EnsureTunDevice 确认 tun 设备在;不在时先 modprobe tun,再不行返回一句能照做的错误。
func (s *Services) EnsureTunDevice(ctx context.Context) error {
	if _, err := os.Stat(TunDevice); err == nil {
		return nil
	}
	if s != nil && s.Run != nil {
		_, _ = s.run(ctx, 20*time.Second, "modprobe", "tun")
	}
	if _, err := os.Stat(TunDevice); err == nil {
		return nil
	}
	hint := "请安装 kmod-tun（opkg install kmod-tun）"
	if s != nil && (s.Kind == InitSystemd || s.Kind == InitNone) {
		hint = "请确认系统内核带 tun 模块（modprobe tun）"
	}
	return fmt.Errorf("系统没有 tun 设备（%s 不存在）,内核起不来。%s后重试", TunDevice, hint)
}
