package mihomo

// 校验失败时把内核的报错归因到节点。
//
// 上游 v0.1.462 只有 sing-box 内核(system/validate.mjs 的 describeConfigError / attributeBadNodes),
// mihomo 这条按同样的两步来做(报错格式取自 mihomo 的 config/config.go 与 config/utils.go):
//
//  1. DescribeConfigError:先按**完整配置**定位——内核编号是 YAML 里 proxies / proxy-groups 的零基索引,
//     不是订阅里的节点序号;带 dialer-proxy 的节点单独校验会误报成坏节点,所以先按编号 / 名字在整份配置里找;
//  2. 定位不到才 AttributeBadNodes:逐个节点写一份最小配置跑 `mihomo -t`,把坏节点名字塞进 badTags,
//     再走一遍 DescribeConfigError 把名字说给用户。
//
// mihomo 的报错格式(config/config.go 的 parseProxies):
//
//	proxy %d: %w                                   某个节点解析失败(零基索引)
//	proxy %s is the duplicate name                  节点重名
//	proxy group[%d]: %w                             某个组解析失败
//	proxy group %s: the duplicate name              组重名
//	proxy [%s] dialer-proxy [%s] not found          链式代理指向的节点不存在(config/utils.go)
//	proxy [%s] has circular dialer-proxy dependency 链式代理成环

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// nonNodeProxyTypes 是「不是节点」的出站类型:它们不会被单独探测,也不会被当成坏节点。
// mihomo 的 proxies 里按构造只有节点(core 的 mihomoProxies 一节点一条),这里只是保险。
var nonNodeProxyTypes = map[string]bool{
	"direct": true, "reject": true, "dns": true, "selector": true, "urltest": true,
	"fallback": true, "load-balance": true, "relay": true, "compatible": true, "pass": true,
}

var (
	ansiRe  = regexp.MustCompile("\x1b\\[[0-9;]*m")
	fatalRe = regexp.MustCompile(`\bFATA(?:L)?\b`) // mihomo 用 log.Fatalln,前缀是 FATA[0000];sing-box 那种 FATAL 也认
	// 组要先判:`proxy group[2]` / `proxy group X is the duplicate name` 里也有 proxy
	groupIndexRe = regexp.MustCompile(`\bproxy group\[(\d+)\]`)
	groupDupRe   = regexp.MustCompile(`\bproxy group\s+(\S+)\s+is the duplicate name`)
	proxyIndexRe = regexp.MustCompile(`\bproxy\s+(\d+)\s*:`)
	proxyDupRe   = regexp.MustCompile(`\bproxy\s+(\S+)\s+is the duplicate name`)
	proxyNameRe  = regexp.MustCompile(`\bproxy\s+\[([^\]]+)\]`)
)

// cleanMessage 去掉终端色码(与 sing-box 那条同义)。
func cleanMessage(text string) string { return ansiRe.ReplaceAllString(text, "") }

// FirstLine 取报错里第一行有内容的;有 FATAL 那行就取那一行(mihomo 用 log.Fatalln 报配置错,带 FATA 前缀)。
func FirstLine(text string) string {
	first := ""
	for _, l := range strings.Split(cleanMessage(text), "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if first == "" {
			first = l
		}
		if fatalRe.MatchString(l) {
			return l
		}
	}
	return first
}

// Described 是 DescribeConfigError 的返回(与 singbox.Described 同形)。
type Described struct {
	// Message 是给用户看的文案:定位到节点时是「节点「X」，订阅「Y」：<内核原话>」,否则就是原话。
	Message string
	// BadTags 是要标成「有问题的节点」的名字。
	BadTags []string
	// Located 表示内核的报错本身就能定位到具体出站 / 组(不需要逐节点探测)。
	Located bool
}

// DescribeConfigError 先按完整配置定位内核报错说的是哪个出站 / 组。
//
// nodes / subs 是这次生成用到的节点与订阅(BuildResult.Nodes / Subscriptions):定位到名字之后
// 用它们把「内核编号」说成「节点「HK-01」，订阅「机场」，原名「HK 01」」。
func DescribeConfigError(message string, config map[string]any, nodes, subs []map[string]any, badTags []string) Described {
	text := cleanMessage(message)
	var matched map[string]any
	isGroup := false
	switch {
	case groupIndexRe.MatchString(text):
		matched, isGroup = at(config, "proxy-groups", groupIndexRe.FindStringSubmatch(text)[1]), true
	case groupDupRe.MatchString(text):
		matched, isGroup = findByName(config["proxy-groups"], groupDupRe.FindStringSubmatch(text)[1]), true
	case proxyIndexRe.MatchString(text):
		matched = at(config, "proxies", proxyIndexRe.FindStringSubmatch(text)[1])
	case proxyDupRe.MatchString(text):
		matched = findByName(config["proxies"], proxyDupRe.FindStringSubmatch(text)[1])
	case proxyNameRe.MatchString(text):
		matched = findByName(config["proxies"], proxyNameRe.FindStringSubmatch(text)[1])
	}
	var tags []string
	if matched != nil {
		if n, _ := matched["name"].(string); n != "" {
			tags = []string{n}
		}
	}
	if len(tags) == 0 {
		seen := map[string]bool{}
		for _, t := range badTags {
			if t != "" && !seen[t] {
				seen[t] = true
				tags = append(tags, t)
			}
		}
	}
	details := make([]string, 0, len(tags))
	for _, tag := range tags {
		node := findNodeByTag(nodes, tag)
		kind := "出站"
		if isGroup {
			kind = "组"
		}
		d := ""
		if node != nil {
			kind = "节点"
			if id, _ := node["subscriptionId"].(string); id != "" {
				if sub := findByKey(subs, "id", id); sub != nil {
					if name, _ := sub["name"].(string); name != "" {
						d += "，订阅「" + name + "」"
					}
				}
			}
			if ot, _ := node["originalTag"].(string); ot != "" && ot != tag {
				d += "，原名「" + ot + "」"
			}
		}
		details = append(details, kind+"「"+tag+"」"+d)
	}
	out := Described{Located: matched != nil, BadTags: []string{}}
	if len(details) > 0 {
		out.Message = strings.Join(details, "；") + "：" + text
	} else {
		out.Message = text
	}
	matchedType := ""
	if matched != nil {
		matchedType, _ = matched["type"].(string)
	}
	for _, tag := range tags {
		if isGroup {
			continue // 组不是节点:定位到了(不必逐节点探测),但没有坏节点可言
		}
		// 节点一定算;不是节点的那些(直连 / 拒绝 …)只有在定位不到具体类型时才保留
		if findNodeByTag(nodes, tag) != nil || !nonNodeProxyTypes[matchedType] {
			out.BadTags = append(out.BadTags, tag)
		}
	}
	return out
}

// AttributeBadNodes 把配置按节点逐个探测,返回内核不认的那些名字。
//
// 每个节点写一份只含它自己的最小配置(带 dialer-proxy 的把它指向的节点一并带上,不然链式节点会被
// 误报成坏节点),跑一次 `mihomo -t`。checked 是探测了几个;遇到「不是校验不通过」的错(找不到 mihomo、
// 超时)就停下,不再把剩下的一律算成坏节点——那会把一次环境问题报成「所有节点都坏了」。
func AttributeBadNodes(ctx context.Context, exe, home, dir string, config map[string]any) (badTags []string, checked int) {
	return attributeBadNodes(ctx, config, func(ctx context.Context, cfg []byte) error {
		f, err := os.CreateTemp(dir, "check-*.yaml")
		if err != nil {
			return fmt.Errorf("创建临时配置失败: %w", err)
		}
		name := f.Name()
		defer os.Remove(name)
		if err := f.Chmod(0o600); err != nil {
			f.Close()
			return err
		}
		if _, err := f.Write(cfg); err != nil {
			f.Close()
			return fmt.Errorf("写临时配置失败: %w", err)
		}
		if err := f.Close(); err != nil {
			return err
		}
		return Check(ctx, exe, name, home, 0)
	})
}

// attributeBadNodes 是 AttributeBadNodes 的可注入形式(测试里换掉 mihomo -t)。
func attributeBadNodes(ctx context.Context, config map[string]any, check func(context.Context, []byte) error) (badTags []string, checked int) {
	proxies, _ := config["proxies"].([]any)
	byName := map[string]map[string]any{}
	for _, e := range proxies {
		if m, _ := e.(map[string]any); m != nil {
			if n, _ := m["name"].(string); n != "" {
				byName[n] = m
			}
		}
	}
	for _, e := range proxies {
		o, _ := e.(map[string]any)
		if o == nil {
			continue
		}
		if typ, _ := o["type"].(string); nonNodeProxyTypes[typ] {
			continue
		}
		checked++
		switch probeNode(ctx, check, map[string]any{"proxies": withDialerChain(o, byName)}) {
		case probeBad:
			if n, _ := o["name"].(string); n != "" {
				badTags = append(badTags, n)
			}
		case probeStop:
			return badTags, checked
		}
	}
	return badTags, checked
}

// withDialerChain 返回探测这个节点要用的 proxies 列表:它自己 + 它通过 dialer-proxy 指向的节点
// (一路跟到底,成环就停)。缺了后面这些,链式节点单独校验会因为找不到前跳而报「不是坏节点也是坏节点」。
func withDialerChain(node map[string]any, byName map[string]map[string]any) []any {
	out := []any{node}
	seen := map[string]bool{}
	if n, _ := node["name"].(string); n != "" {
		seen[n] = true
	}
	for cur := node; ; {
		next, _ := cur["dialer-proxy"].(string)
		if next == "" || seen[next] {
			return out
		}
		up, ok := byName[next]
		if !ok {
			return out // 指向的节点不在配置里:让它照实报,后面本来就该报「dialer-proxy not found」
		}
		seen[next] = true
		out = append(out, up)
		cur = up
	}
}

type probeResult int

const (
	probeOK probeResult = iota
	probeBad
	probeStop
)

func probeNode(ctx context.Context, check func(context.Context, []byte) error, v map[string]any) probeResult {
	data, err := MarshalYAML(v)
	if err != nil {
		return probeStop
	}
	err = check(ctx, data)
	if err == nil {
		return probeOK
	}
	var ce *CheckError
	if errors.As(err, &ce) {
		return probeBad
	}
	return probeStop
}

// ---- 小工具 ----

// at 按零基索引取 config[key][i]。
func at(config map[string]any, key, idx string) map[string]any {
	n, err := strconv.Atoi(idx)
	if err != nil || n < 0 {
		return nil
	}
	list, _ := config[key].([]any)
	if n >= len(list) {
		return nil
	}
	m, _ := list[n].(map[string]any)
	return m
}

// findByName 在配置列表里按 name 找一项(proxies / proxy-groups 都是这个键)。
func findByName(list any, name string) map[string]any {
	items, _ := list.([]any)
	for _, e := range items {
		m, _ := e.(map[string]any)
		if m == nil {
			continue
		}
		if v, _ := m["name"].(string); v == name {
			return m
		}
	}
	return nil
}

// findNodeByTag 在这次生成用到的节点里按 tag 找(节点的键是 tag,配置里的键是 name)。
func findNodeByTag(nodes []map[string]any, tag string) map[string]any {
	return findByKey(nodes, "tag", tag)
}

func findByKey(list []map[string]any, key, value string) map[string]any {
	for _, m := range list {
		if m == nil {
			continue
		}
		if v, _ := m[key].(string); v == value {
			return m
		}
	}
	return nil
}
