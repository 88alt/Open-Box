package terminaltest

import (
	"context"

	"github.com/timeflysoon/Open-Box/backend/internal/penetration"
)

// FirstLayer 对应前端 OpenboxTerminalTest.firstLayer:终端的流量到了本机,「进内核之前」那一层是怎么处理的。
// 字段与上游 api/terminal-test.mjs 的 out.firstLayer 一致:{ bypassEnabled, bypassSets, dnsMode, dnsForward }。
//   - bypassEnabled / bypassSets:入口原生旁路(目的地址落在这些 IP 集合里的流量不进内核)。取自**已部署的** config.json
//     里 tun 入站的 route_exclude_address_set:写的是集合原名就原样给,写的是 core 为热切换裁剪出来的 obflip-byp-<集合名>
//     就还原成 <集合名>。这样给的就是正在跑的那份配置的事实,不是「现在重新生成会怎样」;
//   - dnsMode:档案的 dns.mode;
//   - dnsForward:dns.mode 不是 dnsmasq 时 dnsmasq 不参与转发,给 "none";是 dnsmasq 且接管生效时给**此刻生效的**
//     转发计划(all / domains / none,取自接管状态文件);是 dnsmasq 但接管没生效时 dnsmasq 按它自己的配置转,
//     我们不知道,这个字段不带。
//
// 读不到已部署配置或档案模式时整个 firstLayer 不带,不猜。
type FirstLayer struct {
	BypassEnabled bool     `json:"bypassEnabled"`
	BypassSets    []string `json:"bypassSets"`
	DNSMode       string   `json:"dnsMode"`
	DNSForward    string   `json:"dnsForward,omitempty"`
	// AutoRedirect / TunDevice / InputMark 取自已部署配置的 tun 入站(上游 tunSettings 的三个值):
	// 入口判定要用它们——auto_redirect 决定「回复方被改写到本机地址」是不是内核干的,tun 设备名用来认
	// 「路由进 tun」,输入标记用来认「流被 tun 打了标记」。
	//
	// 这三个不写进响应:上游把 autoRedirect / tunDevice 放在 entry.evidence 里,firstLayer 仍然只有
	// 四个字段(bypassEnabled / bypassSets / dnsMode / dnsForward),前端契约不能多出来。
	AutoRedirect bool   `json:"-"`
	TunDevice    string `json:"-"`
	InputMark    uint32 `json:"-"`
}

// tun 默认值,与上游 TUN_INPUT_MARK / TUN_OUTPUT_MARK 一致。
const (
	defaultTunDevice    = "tun0"
	defaultTunInputMark = 0x2023
)

// tunSettings 从配置里找第一个 tun 入站,取设备名、auto_redirect、输入标记。
// 上游(lan-probe.mjs tunSettings)的取法:设备名缺省 tun0,标记缺省 0x2023。
func tunSettings(cfg map[string]any) (device string, autoRedirect bool, inputMark uint32) {
	device, inputMark = defaultTunDevice, defaultTunInputMark
	ins, _ := cfg["inbounds"].([]any)
	for _, in := range ins {
		m, _ := in.(map[string]any)
		if m == nil || m["type"] != "tun" {
			continue
		}
		if s, _ := m["interface_name"].(string); s != "" {
			device = s
		}
		autoRedirect, _ = m["auto_redirect"].(bool)
		if n, ok := numOf(m["auto_redirect_input_mark"]); ok && n != 0 {
			inputMark = uint32(n)
		}
		break
	}
	return device, autoRedirect, inputMark
}

// numOf 把配置里可能是 float64(json)/int/json.Number 的数值取成整数。
func numOf(v any) (int64, bool) {
	switch x := v.(type) {
	case float64:
		return int64(x), true
	case float32:
		return int64(x), true
	case int:
		return int64(x), true
	case int64:
		return x, true
	case uint32:
		return int64(x), true
	}
	return 0, false
}

// NativeBypassFromConfig 从已部署配置的第一个 tun 入站读入口原生旁路:route_exclude_address_set 里的字符串,
// obflip-byp- 前缀还原成集合原名;非字符串项跳过;没有 tun 入站或没有这个键就是未开、名单为空数组。
//
// 算法本身在 penetration.NativeBypassSets(「规则路由」页用的是同一份):上游两个接口读的是同一份部署记录,
// 两页必须说同一件事,不能各算一套。这里只做转接,不再自己判一遍。
func NativeBypassFromConfig(cfg map[string]any) (bool, []string) {
	return penetration.NativeBypassSets(cfg)
}

// NewFirstLayer 把三个来源接成 Deps.FirstLayer:config 读已部署配置,mode 读档案的 dns.mode,
// plan 是 dnsforward.Service.Plan(此刻生效的转发计划,拿不准 ok=false)。
func NewFirstLayer(config func() (map[string]any, error), mode func(context.Context) (string, error),
	plan func(context.Context) (string, bool)) func(context.Context) *FirstLayer {
	return func(ctx context.Context) *FirstLayer {
		cfg, err := config()
		if err != nil || cfg == nil {
			return nil
		}
		m, err := mode(ctx)
		if err != nil || m == "" {
			return nil
		}
		on, sets := NativeBypassFromConfig(cfg)
		dev, ar, mark := tunSettings(cfg)
		fl := &FirstLayer{BypassEnabled: on, BypassSets: sets, DNSMode: m, AutoRedirect: ar, TunDevice: dev, InputMark: mark}
		if m != "dnsmasq" {
			fl.DNSForward = "none"
		} else if plan != nil {
			if p, ok := plan(ctx); ok {
				fl.DNSForward = p
			}
		}
		return fl
	}
}
