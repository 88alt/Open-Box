package routetest

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// ReadDeployedConfig 按「当前路由器选中的内核」读已部署的配置,解成 map。
//
// 为什么需要它:自研装的是双内核,sing-box 写 <ConfigDir>/config.json,mihomo 写 <ConfigDir>/mihomo.yaml。
// 在这之前,penetration、route-test 的 DNS 预测、terminal-test 的 firstLayer 都写死读 config.json,
// 于是「内核已经切到 mihomo」的设备上会读到一份几天前的旧 sing-box 配置,按它去匹配当前流量自然对不上
// (2026-11-26 真机复现:config.json 是 11-18 的,mihomo.yaml 是 11-26 的,matched.viaIp 因此永远为空)。
//
// 现在的行为:
//   - 内核是 sing-box(或 router-kernel 文件不存在 / 读不出来,与 system.ReadRouterKernel 的默认一致):
//     读 config.json,与以前完全一样;
//   - 内核是 mihomo:返回 ErrKernelConfigUnsupported。**不**退回读 config.json——那正是错的来源,
//     宁可明确报「当前内核是 mihomo,这份推算还不支持」,也不给一个基于过期配置的结论。
//
// 为什么 mihomo 还不支持:mihomo 的规则是 `DOMAIN-SUFFIX,baidu.com,国内直连` 这种字符串,
// 而 routedecide / dnsdecide 认的是 sing-box 的结构化规则(route.rules 里的 map、route.rule_set 里的登记)。
// 要支持得先写一层「mihomo 规则 → sing-box 形状」的翻译(含 rule-providers → route.rule_set 的映射),
// 属于设计取舍,见 STATUS「推断点 / 待维护者复核」。
func ReadDeployedConfig(configDir string, kernel func() (string, error)) (map[string]any, error) {
	if k, err := currentKernel(configDir, kernel); err == nil && k == system.KernelMihomo {
		return nil, ErrKernelConfigUnsupported
	}
	return ReadConfig(filepath.Join(configDir, "config.json"))
}

// ErrKernelConfigUnsupported 表示当前内核的配置格式还没被推算层支持(现在只有 mihomo)。
var ErrKernelConfigUnsupported = errors.New("当前内核是 mihomo,还没有把 mihomo 配置翻译成推算用的形状;请在内核切到 sing-box 后重试")

// ReadSingBoxConfig 恒读 <configDir>/config.json(sing-box 形状),不看当前内核。
//
// 上游两版都是这么做的,2026-12-11 真机核过:
//   - v0.1.462 的 api/penetration.mjs 与 api/terminal-test.mjs 只读 paths.configPath(etc/config.json),
//     整个文件里没有一处 mihomo;
//   - v0.1.511 在内核切到 mihomo 的 .5 上,推算出来的 matched.index / matched.rule 仍与 etc/config.json
//     的规则一一对上(私网直连 6、geosite-google 29、speed.cloudflare.com 13、geoip 39),而不是
//     mihomo.yaml 的 198 条。
//
// 自研以前按内核切到 mihomo.yaml 的翻译形状,于是同一台机上「规则路由」和上游对不上:下标、规则形状不同,
// geosite-google / geosite-microsoft 这类 classical 规则集在翻译形状里匹配不上(google 落到了 geosite-gfw),
// 私网直连认不出 owner。规则路由推算与入口层改回读 config.json,与上游一致。
func ReadSingBoxConfig(configDir string) (map[string]any, error) {
	return ReadConfig(filepath.Join(configDir, "config.json"))
}

// currentKernel 取当前内核;kernel 为 nil 时读 <configDir>/router-kernel。
func currentKernel(configDir string, kernel func() (string, error)) (string, error) {
	if kernel != nil {
		return kernel()
	}
	return system.ReadRouterKernel(filepath.Join(configDir, "router-kernel"))
}

// ErrKernelDNSUnsupported 表示当前内核的 DNS 段还没被推算层支持(mihomo)。规则路由不受影响。
var ErrKernelDNSUnsupported = errors.New("当前内核是 mihomo,DNS 解析这一步的推算还没做(规则路由不受影响)")

// ReadDeployedConfigFor 与 ReadDeployedConfig 一样按当前内核取配置;区别是 mihomo 下不再拒绝,
// 而是读 <configDir>/mihomo.yaml,翻译成推算用的形状(见 mihomo.RouteShape):outbounds、route.rules、
// route.rule_set(provider 的载荷读成 inline 规则集)、route.final。mihomoHome 是 mihomo 的 -d 目录。
// 只有路由这一层;没有 dns 段(DNS 推算见 ErrKernelDNSUnsupported)。
func ReadDeployedConfigFor(configDir, mihomoHome string, kernel func() (string, error)) (map[string]any, error) {
	return ReadDeployedConfigForWithDecoder(context.Background(), configDir, mihomoHome, kernel, nil)
}

// ReadDeployedConfigForWithDecoder 同 ReadDeployedConfigFor,mrs 规则集用 decode 解码。
func ReadDeployedConfigForWithDecoder(ctx context.Context, configDir, mihomoHome string, kernel func() (string, error), decode mihomo.RulesetDecoder) (map[string]any, error) {
	cfg, err := readDeployedMihomo(ctx, configDir, mihomoHome, kernel)
	if cfg == nil && err == nil {
		return ReadConfig(filepath.Join(configDir, "config.json"))
	}
	if err != nil {
		return nil, err
	}
	return mihomo.RouteShapeWithDecoder(ctx, cfg, mihomoHome, decode)
}

// ReadDeployedConfigForWithGeo 在 WithDecoder 的基础上接规则库:mihomo 的 GEOIP / GEOSITE 规则
// 引用的 geoip-* / geosite-* 从随包规则库补登记,推算才能给出命中结论(见 mihomo.RouteShapeWithSets)。
func ReadDeployedConfigForWithGeo(ctx context.Context, configDir, mihomoHome string, kernel func() (string, error), decode mihomo.RulesetDecoder, geo mihomo.GeoSetResolver) (map[string]any, error) {
	cfg, err := readDeployedMihomo(ctx, configDir, mihomoHome, kernel)
	if cfg == nil && err == nil {
		return ReadConfig(filepath.Join(configDir, "config.json"))
	}
	if err != nil {
		return nil, err
	}
	return mihomo.RouteShapeWithSets(ctx, cfg, mihomoHome, decode, geo)
}

// ReadDNSConfigFor 按当前内核取推算 DNS 用的配置。sing-box 直接读 config.json;mihomo 读
// mihomo.yaml 的 DNS 段翻成 sing-box 形状(含 rule_set 登记),DNS 判定不再因为内核不同而未知。
//
// mihomo 下按 nameserver-policy 在配置文件里的先后给规则排序(上游 v0.1.511 的 ruleIndex 就是这个下标),
// 所以这里要把原文一起读出来,不能只拿解析后的 map。
func ReadDNSConfigFor(ctx context.Context, configDir, mihomoHome string, kernel func() (string, error), decode mihomo.RulesetDecoder) (map[string]any, error) {
	k, err := currentKernel(configDir, kernel)
	if err != nil || k != system.KernelMihomo {
		return ReadConfig(filepath.Join(configDir, "config.json"))
	}
	raw, err := os.ReadFile(filepath.Join(configDir, "mihomo.yaml"))
	if err != nil {
		return nil, errors.New("读不到 mihomo 配置(还没有部署过?)")
	}
	cfg, err := mihomo.ParseYAML(raw)
	if err != nil {
		return nil, err
	}
	return mihomo.DNSShapeWithOrder(ctx, cfg, mihomoHome, decode, mihomo.DNSPolicyKeyOrder(raw))
}

// readDeployedMihomo 当前内核是 mihomo 时返回解析后的配置;其它内核返回 (nil, nil),让调用方读 config.json。
func readDeployedMihomo(_ context.Context, configDir, mihomoHome string, kernel func() (string, error)) (map[string]any, error) {
	k, err := currentKernel(configDir, kernel)
	if err != nil || k != system.KernelMihomo {
		return nil, nil
	}
	raw, err := os.ReadFile(filepath.Join(configDir, "mihomo.yaml"))
	if err != nil {
		return nil, errors.New("读不到 mihomo 配置(还没有部署过?)")
	}
	return mihomo.ParseYAML(raw)
}
