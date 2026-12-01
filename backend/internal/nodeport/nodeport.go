// Package nodeport 解析、校验「节点端口」(档案 nodePorts)。
//
// 一个节点一个本地监听端口,流量直连该节点、绕过所有分流规则。与「共享网络」不是一回事:
// 共享网络的数据是 profile.servers、流量还要过分流和策略;这里绑定具体节点,不看分流。
//
// 数据是中性的一份,两个内核各自渲染:
//   - mihomo:listeners 的每一项带 proxy 字段指向节点 tag;
//   - sing-box:一条入站 + 一条 inbound 路由规则。
//
// 本包只依赖标准库,档案校验(profile)与两侧配置渲染共用同一份口径。
package nodeport

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	// StartPort 是分配端口时的起点。新节点从这里往后找第一个空闲端口。
	StartPort = 8001
	// MaxEntries 是条目上限。每个条目一个监听器,几百个就是几百个端口和防火墙规则,
	// 再多没有实际意义,端口和内存都吃不消。
	MaxEntries = 500
	// MaxTagBytes 是节点名(tag)的上限,与订阅重命名那边的口径一致。
	MaxTagBytes = 200

	// ListenLocal 只监听本机。
	ListenLocal = "127.0.0.1"
	// ListenAny 监听所有地址(局域网可访问)。
	ListenAny = "0.0.0.0"

	TypeMixed = "mixed"
	TypeSocks = "socks"
	TypeHTTP  = "http"
)

// listenValues 是监听地址的可选值。只给这两个:再多的写法(具体网卡地址)面板不提供,
// 也让「非本机必须认证」这条判断保持简单。
var listenValues = []string{ListenLocal, ListenAny}

// typeValues 是监听类型的可选值。
var typeValues = []string{TypeMixed, TypeSocks, TypeHTTP}

// Config 是 nodePorts 校验后的结果。
type Config struct {
	Enabled bool
	Listen  string
	Type    string
	UDP     bool
	Users   []User
	Entries []Entry
}

// User 是一条认证。
type User struct {
	Username string
	Password string
}

// Entry 是一个节点端口条目。Tag 是节点名(内核出站名,全局唯一),Port 是本地监听端口。
type Entry struct {
	Tag     string
	Port    int
	Enabled bool
}

// tagRe:节点名允许的字符。内核里它是 YAML 的 proxy 引用,带逗号、冒号、空白都会让解析出问题,
// 这里只挡明显不合法的,其余交给「这个名字在不在当前节点列表里」那条检查。
var tagRe = regexp.MustCompile(`^[^\x00-\x1f,:{}\[\]"]+$`)

// Parse 校验整个 nodePorts 对象。返回的错误里带字段路径,直接可以显示给用户。
// 它不检查节点名是否真实存在——那取决于本次装配用到的节点列表,渲染时才知道。
func Parse(raw any) (Config, error) {
	var cfg Config
	if raw == nil {
		return cfg, nil
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return cfg, fmt.Errorf("nodePorts 必须是对象")
	}

	if v, has := m["enabled"]; has && v != nil {
		b, isBool := v.(bool)
		if !isBool {
			return cfg, fmt.Errorf("nodePorts.enabled 必须是布尔值")
		}
		cfg.Enabled = b
	}

	// 监听地址:默认只监听本机。
	cfg.Listen = ListenLocal
	if v, has := m["listen"]; has && v != nil {
		s, isStr := v.(string)
		if !isStr {
			return cfg, fmt.Errorf("nodePorts.listen 必须是字符串")
		}
		cfg.Listen = strings.TrimSpace(s)
		if !contains(listenValues, cfg.Listen) {
			return cfg, fmt.Errorf("nodePorts.listen 只能是 %s", strings.Join(listenValues, " / "))
		}
	}

	// 类型:默认 mixed。
	cfg.Type = TypeMixed
	if v, has := m["type"]; has && v != nil {
		s, isStr := v.(string)
		if !isStr {
			return cfg, fmt.Errorf("nodePorts.type 必须是字符串")
		}
		cfg.Type = strings.ToLower(strings.TrimSpace(s))
		if !contains(typeValues, cfg.Type) {
			return cfg, fmt.Errorf("nodePorts.type 只能是 %s", strings.Join(typeValues, " / "))
		}
	}

	// UDP:默认开。
	cfg.UDP = true
	if v, has := m["udp"]; has && v != nil {
		b, isBool := v.(bool)
		if !isBool {
			return cfg, fmt.Errorf("nodePorts.udp 必须是布尔值")
		}
		cfg.UDP = b
	}

	// 认证:监听非本机时必填。mihomo 的 listener 没有按来源 IP 限制的字段,
	// 开放到局域网又不设认证,等于把节点给整个网段用;这里直接拒绝保存,不提供绕过开关。
	if v, has := m["users"]; has && v != nil {
		list, isList := v.([]any)
		if !isList {
			return cfg, fmt.Errorf("nodePorts.users 必须是数组")
		}
		for i, it := range list {
			u, isObj := it.(map[string]any)
			if !isObj {
				return cfg, fmt.Errorf("nodePorts.users 第 %d 项必须是对象", i+1)
			}
			var one User
			if s, has := u["username"]; has && s != nil {
				str, isStr := s.(string)
				if !isStr {
					return cfg, fmt.Errorf("nodePorts.users 第 %d 项 username 必须是字符串", i+1)
				}
				one.Username = strings.TrimSpace(str)
			}
			if s, has := u["password"]; has && s != nil {
				str, isStr := s.(string)
				if !isStr {
					return cfg, fmt.Errorf("nodePorts.users 第 %d 项 password 必须是字符串", i+1)
				}
				one.Password = str
			}
			if one.Username == "" || one.Password == "" {
				return cfg, fmt.Errorf("nodePorts.users 第 %d 项的用户名和密码都不能为空", i+1)
			}
			cfg.Users = append(cfg.Users, one)
		}
	}
	if cfg.Listen != ListenLocal && len(cfg.Users) == 0 {
		return cfg, fmt.Errorf("监听 %s 时必须设置认证:mihomo 的监听器没有来源限制,不设认证等于开放代理", ListenAny)
	}

	// 条目
	if v, has := m["entries"]; has && v != nil {
		list, isList := v.([]any)
		if !isList {
			return cfg, fmt.Errorf("nodePorts.entries 必须是数组")
		}
		if len(list) > MaxEntries {
			return cfg, fmt.Errorf("nodePorts.entries 最多 %d 个", MaxEntries)
		}
		seenTag := map[string]int{}
		seenPort := map[int]string{}
		for i, it := range list {
			o, isObj := it.(map[string]any)
			if !isObj {
				return cfg, fmt.Errorf("nodePorts.entries 第 %d 项必须是对象", i+1)
			}
			var e Entry
			if s, has := o["tag"]; has && s != nil {
				str, isStr := s.(string)
				if !isStr {
					return cfg, fmt.Errorf("nodePorts.entries 第 %d 项的节点名必须是字符串", i+1)
				}
				e.Tag = strings.TrimSpace(str)
			}
			if e.Tag == "" {
				return cfg, fmt.Errorf("nodePorts.entries 第 %d 项没有节点名", i+1)
			}
			if len(e.Tag) > MaxTagBytes {
				return cfg, fmt.Errorf("nodePorts.entries 第 %d 项的节点名过长(最多 %d 字节)", i+1, MaxTagBytes)
			}
			if !tagRe.MatchString(e.Tag) {
				return cfg, fmt.Errorf("nodePorts.entries 第 %d 项的节点名不能包含逗号、冒号、引号或花括号", i+1)
			}
			if p, has := o["port"]; has && p != nil {
				n, isNum := toInt(p)
				if !isNum {
					return cfg, fmt.Errorf("nodePorts.entries 第 %d 项的端口必须是整数", i+1)
				}
				e.Port = n
			}
			if e.Port < 1 || e.Port > 65535 {
				return cfg, fmt.Errorf("nodePorts.entries 第 %d 项的端口必须在 1~65535", i+1)
			}
			e.Enabled = true
			if b, has := o["enabled"]; has && b != nil {
				bb, isBool := b.(bool)
				if !isBool {
					return cfg, fmt.Errorf("nodePorts.entries 第 %d 项的 enabled 必须是布尔值", i+1)
				}
				e.Enabled = bb
			}
			if prev, dup := seenTag[e.Tag]; dup {
				return cfg, fmt.Errorf("nodePorts.entries 第 %d 项与第 %d 项是同一个节点", i+1, prev)
			}
			seenTag[e.Tag] = i + 1
			// 端口只在条目启用时占坑:停用的条目留着端口号但不监听,不参与冲突。
			if e.Enabled {
				if owner, dup := seenPort[e.Port]; dup {
					return cfg, fmt.Errorf("nodePorts.entries 第 %d 项与「%s」的端口 %d 重复", i+1, owner, e.Port)
				}
				seenPort[e.Port] = e.Tag
			}
			cfg.Entries = append(cfg.Entries, e)
		}
	}
	return cfg, nil
}

// EnabledEntries 返回启用中的条目(渲染用)。
func (c Config) EnabledEntries() []Entry {
	out := make([]Entry, 0, len(c.Entries))
	for _, e := range c.Entries {
		if e.Enabled {
			out = append(out, e)
		}
	}
	return out
}

// NextPort 按当前已占用的端口,从 StartPort 起找下一个空闲端口。
// 端口一旦分配就持久保存,不按列表序号重算——否则新节点插到最前面会让所有端口整体错位,
// 客户端那边配好的地址全部失效。
func (c Config) NextPort() int {
	used := map[int]bool{}
	for _, e := range c.Entries {
		used[e.Port] = true
	}
	for p := StartPort; p <= 65535; p++ {
		if !used[p] {
			return p
		}
	}
	return 0
}

// CheckPortsAgainst 检查节点端口与本机其它固定端口、共享网络端口是否冲突。
// reserved 是「端口 → 用途」,由调用方按当前档案与仓库常量拼出来。
// 只查配置内的冲突;端口被别的进程真占用属于运行期错误,交给内核报错。
func (c Config) CheckPortsAgainst(reserved map[int]string) []string {
	var out []string
	seen := map[int]string{}
	taken := make([]int, 0, len(c.Entries))
	for _, e := range c.Entries {
		if !e.Enabled {
			continue
		}
		if use, bad := reserved[e.Port]; bad {
			out = append(out, fmt.Sprintf("节点「%s」的端口 %d 与%s冲突", e.Tag, e.Port, use))
			continue
		}
		if owner, dup := seen[e.Port]; dup {
			out = append(out, fmt.Sprintf("节点「%s」与「%s」的端口都是 %d", e.Tag, owner, e.Port))
			continue
		}
		seen[e.Port] = e.Tag
		taken = append(taken, e.Port)
	}
	sort.Ints(taken)
	_ = taken
	return out
}

// ListenAddr 拼出给用户复制的地址前缀。
func (c Config) ListenAddr() string {
	return fmt.Sprintf("%s://%s", schemeOf(c.Type), c.Listen)
}

func schemeOf(t string) string {
	switch t {
	case TypeSocks:
		return "socks5"
	case TypeHTTP:
		return "http"
	default:
		return "socks5" // mixed 同时支持 socks5 与 http,给 socks5 更通用
	}
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// toInt 把 JSON 解出来的数字转成 int。encoding/json 默认给 float64。
func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		if n != float64(int(n)) {
			return 0, false
		}
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	}
	return 0, false
}

// FixedPorts 是本机固定占用端口 → 用途。与 core 的 consts.go、mihomo 的 DNS 段常量、后端面板端口一致。
// 放在本包是为了让保存校验不依赖 mihomo / core 的内部常量(那两个包各有自己的命名与用途)。
// 共享网络入口的端口由调用方另行追加(它是用户数据,不是固定值)。
func FixedPorts() map[int]string {
	return map[int]string{
		53:   "DNS",
		3036: "面板后端",
		7853: "DNS 入站",
		7854: "DNS 重写",
		7855: "白名单终端 DNS",
		7891: "面板/内核混合入站",
		9095: "内核控制接口",
	}
}

// ReservedPorts 拼出「固定端口 + 共享网络入口」的占用表,给 CheckPortsAgainst 用。
// servers 是档案里的 profile.servers(共享网络入口),端口撞上就是要拦的。
func ReservedPorts(servers []map[string]any) map[int]string {
	out := FixedPorts()
	for _, s := range servers {
		en, hasEnabled := s["enabled"].(bool)
		if hasEnabled && !en {
			continue
		}
		port, ok := toInt(s["port"])
		if !ok || port < 1 {
			continue
		}
		out[port] = "共享网络入口"
	}
	return out
}
