package singbox

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// 校验失败时把内核的报错归因到节点(上游 system/validate.mjs 的 describeConfigError / attributeBadNodes)。
//
// 上游的两步:
//  1. describeConfigError:先按**完整配置**定位——内核编号是生成配置的零基索引,不是订阅里的节点序号,
//     带 detour / DNS 依赖的正常节点单独校验会误报成坏节点,所以先按编号 / 名字在整份配置里找;
//  2. 定位不到才 attributeBadNodes:把配置按节点逐个探测(每个出站 / endpoint 单独起一次
//     `sing-box check`),把坏节点 tag 塞进 badTags,再走一遍 describeConfigError 把名字说给用户。

// nonNodeTypes 是「不是节点」的出站类型(上游 NON_NODE_TYPES):它们不会被单独探测,也不会被当成坏节点。
var nonNodeTypes = map[string]bool{"direct": true, "block": true, "dns": true, "selector": true, "urltest": true}

var (
	ansiRe  = regexp.MustCompile("\x1b\\[[0-9;]*m")
	fatalRe = regexp.MustCompile(`\bFATAL\b`)
	// 内核按编号报错:initialize outbound[3] / outbound.3:
	indexedRe = regexp.MustCompile(`(?i)\b(outbound|endpoint)s?\s*(?:\[\s*(\d+)\s*\]|\.(\d+)[.:\s])`)
	// 内核按名字报错:outbound/vless[HK-01]
	taggedRe = regexp.MustCompile(`(?i)\b(outbound|endpoint)/[^\s\[]+\[([^\]]+)\]`)
)

// cleanMessage 去掉终端色码(上游 cleanMessage)。
func cleanMessage(text string) string { return ansiRe.ReplaceAllString(text, "") }

// FirstLine 取报错里第一行有内容的;有 FATAL 那行就取那一行(上游 firstLine)。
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

// Described 是 describeConfigError 的返回。
type Described struct {
	// Message 是给用户看的文案:定位到节点时是「节点「X」，订阅「Y」：<内核原话>」,否则就是原话。
	Message string
	// BadTags 是要标成「有问题的节点」的 tag(上游 badTags)。
	BadTags []string
	// Located 表示内核的报错本身就能定位到具体出站 / endpoint(不需要逐节点探测)。
	Located bool
}

// DescribeConfigError 对应上游 describeConfigError。
//
// nodes / subs 是这次生成用到的节点与订阅(Built.Nodes / Built.Subscriptions):定位到 tag 之后
// 用它们把「内核编号」说成「节点「HK-01」，订阅「机场」，原名「HK 01」」。
func DescribeConfigError(message string, config map[string]any, nodes, subs []any, badTags []string) Described {
	text := cleanMessage(message)
	var matched map[string]any
	if m := indexedRe.FindStringSubmatch(text); m != nil {
		matched = at(config, strings.ToLower(m[1])+"s", firstNonEmpty(m[2], m[3]))
	} else if m := taggedRe.FindStringSubmatch(text); m != nil {
		list, _ := config[strings.ToLower(m[1])+"s"].([]any)
		for _, e := range list {
			o, _ := e.(map[string]any)
			if o == nil {
				continue
			}
			if tag, _ := o["tag"].(string); tag == m[2] {
				matched = o
				break
			}
		}
	}
	var tags []string
	if matched != nil {
		if t, _ := matched["tag"].(string); t != "" {
			tags = []string{t}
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
		node := findByTag(nodes, tag)
		kind := "出站"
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
		// 节点一定算;不是节点的那些(直连 / 拒绝 / selector …)只有在定位不到具体类型时才保留
		if findByTag(nodes, tag) != nil || !nonNodeTypes[matchedType] {
			out.BadTags = append(out.BadTags, tag)
		}
	}
	return out
}

// AttributeBadNodes 对应上游 attributeBadNodes:把配置按节点逐个探测,返回内核不认的那些 tag。
//
// 每个出站 / endpoint 单独起一次 `sing-box check`(探测配置里只放一个 direct 出站作陪)。
// checked 是探测了几个;遇到「不是校验不通过」的错(找不到 sing-box、超时)就停下,不再把剩下的
// 一律算成坏节点——那会把一次环境问题报成「所有节点都坏了」。
func AttributeBadNodes(ctx context.Context, bin, dir string, config map[string]any) (badTags []string, checked int) {
	return attributeBadNodes(ctx, config, func(ctx context.Context, cfg []byte) error {
		return Check(ctx, bin, dir, cfg)
	})
}

// attributeBadNodes 是 AttributeBadNodes 的可注入形式(测试里换掉 sing-box check)。
func attributeBadNodes(ctx context.Context, config map[string]any, check func(context.Context, []byte) error) (badTags []string, checked int) {
	direct := map[string]any{"type": "direct", "tag": "direct"}
	outbounds, _ := config["outbounds"].([]any)
	for _, e := range outbounds {
		o, _ := e.(map[string]any)
		if o == nil {
			continue
		}
		if typ, _ := o["type"].(string); nonNodeTypes[typ] {
			continue
		}
		checked++
		switch probeNode(ctx, check, map[string]any{
			"log":       map[string]any{"level": "warn"},
			"outbounds": []any{direct, o},
		}) {
		case probeBad:
			if tag, _ := o["tag"].(string); tag != "" {
				badTags = append(badTags, tag)
			}
		case probeStop:
			return badTags, checked
		}
	}
	endpoints, _ := config["endpoints"].([]any)
	for _, e := range endpoints {
		ep, _ := e.(map[string]any)
		if ep == nil {
			continue
		}
		checked++
		switch probeNode(ctx, check, map[string]any{
			"log":       map[string]any{"level": "warn"},
			"endpoints": []any{ep},
			"outbounds": []any{direct},
		}) {
		case probeBad:
			if tag, _ := ep["tag"].(string); tag != "" {
				badTags = append(badTags, tag)
			}
		case probeStop:
			return badTags, checked
		}
	}
	return badTags, checked
}

type probeResult int

const (
	probeOK probeResult = iota
	probeBad
	probeStop
)

func probeNode(ctx context.Context, check func(context.Context, []byte) error, v map[string]any) probeResult {
	data, err := json.Marshal(v)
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

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// at 按零基索引取 config[kind][i](上游 `(config[kind])[Number(...)]`)。
func at(config map[string]any, key, idx string) map[string]any {
	if idx == "" {
		return nil
	}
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

func findByTag(list []any, tag string) map[string]any { return findByKey(list, "tag", tag) }

func findByKey(list []any, key, value string) map[string]any {
	for _, e := range list {
		m, _ := e.(map[string]any)
		if m == nil {
			continue
		}
		if v, _ := m[key].(string); v == value {
			return m
		}
	}
	return nil
}
