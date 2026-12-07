package clientapp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

// 本地分流(客户端配置)的同步状态:同步开关、配对码、nonce、最后同步时刻。
// 本文件只管「状态」:读、开关、更换配对码。配置怎么用配对码封起来、App 按 token 取配置,
// 前端没有规定,见 STATUS.md「client-config/file」条目,这里不涉及。对齐上游 v0.1.402 配对码长度与字母表(维护者授权参考上游)。
//
// 配对码属于凭据:只回给已登录的面板,不写日志,响应带 no-store。

const (
	// pairCodeAlphabet 对齐上游 v0.1.402:A-Z 与 0-9 共 36 个字符。
	pairCodeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	pairCodeLen      = 4  // 上游 cS:4 个字符
	nonceBytes       = 12 // 上游 nP:12 字节 → 24 位十六进制
	maxRotateTries   = 16 // 换码时最多重抽几次,保证新旧不同(随机源坏了才会用尽)

	// configEnabledKey 是本地分流同步开关的存储键,与上游同一个 key、同一套语义:
	// 单独一行裸字符串,只有明确写了 "0" 才算关,**没设过 = 开着**(上游 v0.1.462 起如此,
	// v0.1.509 的二进制里仍是这个键)。不带 openbox/ 前缀进导出的那套约定,它自己带前缀、不进导出。
	configEnabledKey = "openbox/client-config-enabled"
	configEnabledOn  = "1"
	configEnabledOff = "0"
)

// configState 只放配对码这一套凭据;同步开关见 configEnabledKey(单独一行)。
// 老版本把 enabled 写在 clientConfig 里,现在不再读也不再写:结构体里没有这个字段,
// 下一次落盘时旧的 "enabled" 就自然消失了。
type configState struct {
	PairCode   string `json:"pairCode"`
	Nonce      string `json:"nonce"`
	LastSyncAt int64  `json:"lastSyncAt,omitempty"` // 毫秒;从没同步过是 0
}

// ClientConfigEnabled 读同步开关。没设过 = 开着(对齐上游:老设备照旧能同步,
// 只有用户在面板上明确点过电源图标才关)。读库失败照实报错,不猜。
func (s *Service) ClientConfigEnabled() (bool, error) {
	v, ok, err := s.Store.SettingRaw(configEnabledKey)
	if err != nil {
		return false, fmt.Errorf("读取本地分流同步开关失败: %w", err)
	}
	return !ok || v != configEnabledOff, nil
}

// Issue 是 GET /api/openbox/client-config 的响应,字段与前端 OpenboxClientConfigIssue 一一对应。
// Token / Key / Device 是「统一的那一个码」用的凭据(对齐上游 v0.1.462 的 issued):码里带 token + 密钥,
// App 拿 token 到 /client/v1/:routerId/config/:token 取配置、用密钥解密,之后还能再同步。
// 它们和配对码一样是凭据:只回给已登录的面板,响应带 no-store。
type Issue struct {
	Enabled      bool     `json:"enabled"`
	PairCode     string   `json:"pairCode"`
	Nonce        string   `json:"nonce"`
	LastSyncAt   int64    `json:"lastSyncAt"`
	RouterID     string   `json:"routerId"`
	RouterName   string   `json:"routerName"`
	LanAddresses []string `json:"lanAddresses"`
	PanelPort    int      `json:"panelPort"`
	Token        string   `json:"token"`
	Key          string   `json:"key"`
	Device       Device   `json:"device"`
}

// Device 是界面上要看的设备信息(不带 token 和密钥)。
type Device struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	CreatedAt    int64  `json:"createdAt"`
	LastSyncAt   int64  `json:"lastSyncAt"`
	LastSyncFrom string `json:"lastSyncFrom"`
}

// ClientConfig 返回当前状态。第一次读时生成配对码和 nonce 并保存。
// 同步开关默认开着(对齐上游:没设过 = 开着),要关得用户自己点电源图标。
func (s *Service) ClientConfig(ctx context.Context) (Issue, error) {
	return s.configChange(ctx, nil)
}

// SetClientConfigEnabled 打开或关闭同步开关,返回新值。不动配对码和最后同步时刻。
// 先把状态读齐(读不到档案就报错、什么都不写,和读配对码一样),再写开关那一行。
func (s *Service) SetClientConfigEnabled(ctx context.Context, enabled bool) (bool, error) {
	if _, err := s.configChange(ctx, nil); err != nil {
		return false, err
	}
	v := configEnabledOff
	if enabled {
		v = configEnabledOn
	}
	if err := s.Store.PutSettingRaw(configEnabledKey, v); err != nil {
		return false, fmt.Errorf("保存本地分流同步开关失败: %w", err)
	}
	return enabled, nil
}

// RotateClientConfig 更换配对码和 nonce(之前导入的设备、导出的文件随之失效),
// 最后同步时刻清零(那是旧配对的记录),开关保持原样。返回换完的整份。
func (s *Service) RotateClientConfig(ctx context.Context) (Issue, error) {
	is, err := s.configChange(ctx, func(c *configState) error {
		old := c.PairCode
		code := old
		for i := 0; i < maxRotateTries && code == old; i++ {
			var err error
			if code, err = newPairCode(s.Rand); err != nil {
				return err
			}
		}
		if code == old {
			return errors.New("没能抽出和旧配对码不同的新码")
		}
		n, err := newNonce(s.Rand)
		if err != nil {
			return err
		}
		c.PairCode, c.Nonce, c.LastSyncAt = code, n, 0
		return nil
	})
	if err != nil {
		return is, err
	}
	var st state
	_ = s.Store.Update(stateFile, &st, func() error {
		clearDevices(&st)
		return nil
	})
	return is, nil
}

// configChange 先把路由器标识等不会变的部分读出来(读不到就什么都不改),再在一次 store.Update 里
// 补齐缺的 / 坏的配对码和 nonce,然后应用 mutate。mutate 为 nil 就是只读(必要时补齐)。
func (s *Service) configChange(ctx context.Context, mutate func(*configState) error) (Issue, error) {
	info, err := s.Info(ctx)
	if err != nil {
		return Issue{}, err
	}
	var st state
	err = s.Store.Update(stateFile, &st, func() error {
		if st.Config == nil {
			st.Config = &configState{}
		}
		changed := false
		if !validPairCode(st.Config.PairCode) {
			code, err := newPairCode(s.Rand)
			if err != nil {
				return err
			}
			st.Config.PairCode, changed = code, true
		}
		if !validNonce(st.Config.Nonce) {
			n, err := newNonce(s.Rand)
			if err != nil {
				return err
			}
			st.Config.Nonce, changed = n, true
		}
		if mutate != nil {
			before := *st.Config
			if err := mutate(st.Config); err != nil {
				return err
			}
			if *st.Config != before {
				changed = true
			}
		}
		if !changed {
			return errNoChange
		}
		return nil
	})
	if err != nil && !errors.Is(err, errNoChange) {
		return Issue{}, fmt.Errorf("读写客户端配置状态失败: %w", err)
	}
	// 开关是单独一行,和配对码不是一个文件;读它失败就照实报错,不把状态当成关
	enabled, err := s.ClientConfigEnabled()
	if err != nil {
		return Issue{}, err
	}
	c := st.Config
	return Issue{
		Enabled: enabled, PairCode: c.PairCode, Nonce: c.Nonce, LastSyncAt: c.LastSyncAt,
		RouterID: info.RouterID, RouterName: info.RouterName, LanAddresses: info.LanAddresses, PanelPort: info.PanelPort,
	}, nil
}

// Issued 是面板「本地分流」卡片要的整份:在 ClientConfig 之上再带上统一的那套凭据(token / 密钥 / 设备),
// 对齐上游 v0.1.462 的 issued。只有登录后的 GET /client-config 用它 —— 公开接口那边认设备,
// 不能顺手把别的设备收掉。
func (s *Service) Issued(ctx context.Context) (Issue, error) {
	is, err := s.ClientConfig(ctx)
	if err != nil {
		return Issue{}, err
	}
	dev, err := s.unifiedDevice(ctx)
	if err != nil {
		return Issue{}, err
	}
	is.Token, is.Key = dev.Token, dev.Key
	is.Device = Device{ID: dev.ID, Name: dev.Name, CreatedAt: dev.CreatedAt, LastSyncAt: dev.LastSyncAt, LastSyncFrom: dev.LastSyncFrom}
	return is, nil
}

func validPairCode(s string) bool {
	if len(s) != pairCodeLen {
		return false
	}
	for _, c := range s {
		ok := false
		for _, a := range pairCodeAlphabet {
			if c == a {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func validNonce(s string) bool {
	if len(s) != nonceBytes*2 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func newPairCode(r io.Reader) (string, error) {
	if r == nil {
		r = rand.Reader
	}
	// 拒绝采样,字母表 36 个字符不能用取模偏差。
	out := make([]byte, 0, pairCodeLen)
	for len(out) < pairCodeLen {
		var b [1]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return "", fmt.Errorf("生成随机数失败: %w", err)
		}
		if int(b[0]) >= 252 { // 252 = 7*36,丢掉尾巴保持均匀
			continue
		}
		out = append(out, pairCodeAlphabet[int(b[0])%len(pairCodeAlphabet)])
	}
	return string(out), nil
}

func newNonce(r io.Reader) (string, error) {
	if r == nil {
		r = rand.Reader
	}
	b := make([]byte, nonceBytes)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", fmt.Errorf("生成随机数失败: %w", err)
	}
	return hex.EncodeToString(b), nil
}
