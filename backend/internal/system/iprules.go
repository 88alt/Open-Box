package system

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// 策略路由的悬空规则回收。
//
// 内核(sing-box 的 auto_redirect)按优先级 9000 上下往 ip rule 里插规则,并在 netfilter 表里放同号的表。
// 被 SIGKILL / 超时杀掉时,它来不及拆干净:表没了,但 `ip rule` 里还留着一条 `fwmark … goto 9010`。
// 内核把它标成 [unresolved](目标优先级不存在),每个包都要在规则链里空走一趟;等 9010 被下次启动
// 重新占用时,这条旧规则又可能突然生效,按旧标记把流量导到新表 —— 排障时最难解释的一类问题。
//
// 这些规则只活在本次开机里(重启就没了),所以清理点是「内核启动前 / 停止后」各扫一遍。
// 只动 8000–9999 这一段:内核自己用 9000 上下,历史版本也在这里;系统 / 其它软件的规则不碰。

const (
	ipRulePrefLow  = 8000
	ipRulePrefHigh = 9999
)

// StaleIPRules 从 `ip rule show` 的输出里挑出悬空规则(返回优先级,升序按出现顺序)。
// 判据要同时满足:带 [unresolved] 标记、是 goto 规则、优先级落在内核用的那一段。
func StaleIPRules(out string) []int {
	prefs := []int{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, "[unresolved]") || !strings.Contains(line, "goto") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pref, err := strconv.Atoi(strings.TrimSuffix(fields[0], ":"))
		if err != nil || pref < ipRulePrefLow || pref > ipRulePrefHigh {
			continue
		}
		prefs = append(prefs, pref)
	}
	return prefs
}

// SweepStaleIPRules 删掉 StaleIPRules 认出来的规则,返回真的删掉了哪些优先级。
// 单条删除失败不影响其它条目(规则可能正好被内核自己收走了),真正读不到规则表才返回 error。
func SweepStaleIPRules(ctx context.Context, run Runner) ([]int, error) {
	if run == nil {
		return nil, errors.New("没有可用的命令执行器")
	}
	res, err := run(ctx, "ip", "rule", "show")
	if err != nil {
		return nil, fmt.Errorf("读不到策略路由规则: %w", err)
	}
	if res.Code != 0 {
		return nil, fmt.Errorf("读策略路由规则失败(退出码 %d): %s", res.Code, strings.TrimSpace(res.Stderr))
	}
	deleted := []int{}
	for _, pref := range StaleIPRules(res.Stdout) {
		del, err := run(ctx, "ip", "rule", "del", "pref", strconv.Itoa(pref))
		if err != nil || del.Code != 0 {
			continue
		}
		deleted = append(deleted, pref)
	}
	return deleted, nil
}
