package system

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// procd 里残留服务的清理。
//
// 背景(真机 2026-12-04):做隔离验证时临时注册过一个 procd 服务(名字 obxkd,跑的是
// /opt/open-box/bin/sing-box,配置在 /tmp/obx-kd)。验完删了临时 init 脚本和 /tmp/obx-kd,
// 但 procd 内存里那条注册还在:它按旧参数无限 respawn,配置文件早没了,sing-box 起来就秒退,
// 于是 `read config at /tmp/obx-kd/etc/config.json: no such file or directory` 每 5 秒刷一行,
// 白吃 CPU、写满日志,直到重启或显式 `ubus call service delete` 才停。
//
// 正式服务不会这样:openwrt/initd/openbox 的 start_service 开头先检查配置在不在,配置没有根本不注册
// 实例;respawn 也有「120 秒内崩 5 次」的熔断。所以这里只处理残留——procd 里注册着、跑的是我们
// <安装根>/bin 下的程序、服务名却不是我们自己的(openbox / openbox-panel):
//
//   - /etc/init.d/<名字> 已经不在了:没人管得着它,procd 会一直按旧参数拉起 → 注销掉;
//   - 脚本还在:可能是用户有意再挂一个实例,不替用户删,只报上来让人自己看。
//
// 只调 `ubus call service list` / `ubus call service delete`,不删任何文件、不碰进程本身
// (注销后 procd 会自己收掉实例)。没有 ubus(开发机、systemd)时什么都不做。

// procdService 是 `ubus call service list` 里一个服务的形状(只取判断需要的字段)。
type procdService struct {
	Instances map[string]struct {
		Running bool     `json:"running"`
		Command []string `json:"command"`
	} `json:"instances"`
}

// ProcdService 是解析后的一个服务:名字 + 每条实例的命令行。
type ProcdService struct {
	Name     string
	Commands [][]string
}

// ParseProcdServices 解析 `ubus call service list` 的输出。输出不是 JSON 或结构不认识就报错(不猜)。
func ParseProcdServices(out string) ([]ProcdService, error) {
	var raw map[string]procdService
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return nil, fmt.Errorf("看不懂 ubus 的服务清单:%w", err)
	}
	list := make([]ProcdService, 0, len(raw))
	for name, svc := range raw {
		cmds := make([][]string, 0, len(svc.Instances))
		for _, inst := range svc.Instances {
			if len(inst.Command) > 0 {
				cmds = append(cmds, inst.Command)
			}
		}
		list = append(list, ProcdService{Name: name, Commands: cmds})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// ProcdLeftover 是一条跑着我们程序的 procd 服务。
type ProcdLeftover struct {
	Name    string // 服务名
	Command string // 实例命令行的头两个词,给日志看(不打印完整参数:里面可能有节点地址)
}

// FindProcdLeftovers 找出「跑着 <binDir> 下的程序、但服务名不在 known 里」的服务,按有没有 init 脚本分成两类:
// stale 是脚本已经不在、需要注销的;kept 是脚本还在、交给调用方只记日志的。
func FindProcdLeftovers(list []ProcdService, binDir string, known map[string]bool, hasScript func(string) bool) (stale, kept []ProcdLeftover) {
	dir := filepath.Clean(binDir)
	if dir == "" || dir == "." {
		return nil, nil
	}
	prefix := dir + string(filepath.Separator)
	for _, svc := range list {
		if known[svc.Name] || len(svc.Commands) == 0 {
			continue
		}
		ours := true
		for _, cmd := range svc.Commands {
			if !strings.HasPrefix(filepath.Clean(cmd[0]), prefix) {
				ours = false
				break
			}
		}
		if !ours {
			continue
		}
		item := ProcdLeftover{Name: svc.Name, Command: strings.Join(svc.Commands[0][:min(2, len(svc.Commands[0]))], " ")}
		if hasScript != nil && hasScript(svc.Name) {
			kept = append(kept, item)
			continue
		}
		stale = append(stale, item)
	}
	return stale, kept
}

// ReapProcdLeftovers 注销上面那类残留,返回注销掉的名字。只有 OpenWrt 的 procd 才有 ubus;
// 调不通(没有 ubus、没有权限)就返回错误,调用方记日志即可,不影响其它功能。
func ReapProcdLeftovers(ctx context.Context, run Runner, hasScript func(string) bool, binDir string, known ...string) (deleted, kept []string, err error) {
	if run == nil {
		run = ExecRunnerCap(1 << 20)
	}
	res, err := run(ctx, "ubus", "call", "service", "list")
	if err != nil {
		return nil, nil, fmt.Errorf("列 procd 服务失败:%w", err)
	}
	if res.Code != 0 {
		return nil, nil, fmt.Errorf("列 procd 服务失败(退出码 %d):%s", res.Code, strings.TrimSpace(res.Stderr))
	}
	list, err := ParseProcdServices(res.Stdout)
	if err != nil {
		return nil, nil, err
	}
	knownSet := make(map[string]bool, len(known))
	for _, n := range known {
		if n != "" {
			knownSet[n] = true
		}
	}
	stale, left := FindProcdLeftovers(list, binDir, knownSet, hasScript)
	for _, svc := range stale {
		// 名字要拼进 ubus 的 JSON 参数,再挡一道(清单来自系统,但多一道不亏)。
		if err := ValidServiceName(svc.Name); err != nil {
			continue
		}
		r, err := run(ctx, "ubus", "call", "service", "delete", `{"name":"`+svc.Name+`"}`)
		if err != nil || r.Code != 0 {
			continue // 一条失败不影响其余的;调用方看到的就是没被清掉
		}
		deleted = append(deleted, svc.Name)
	}
	for _, svc := range left {
		kept = append(kept, svc.Name)
	}
	return deleted, kept, nil
}
