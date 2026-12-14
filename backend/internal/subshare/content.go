package subshare

// 订阅分享的「原文优先」下发(对齐 v0.1.462,行为以 v0.1.511 实测为准)。
//
// 511 的规则:
//   - UA 命中 clash/mihomo,或 ?format=clash|mihomo:只返回最小 Clash proxies
//   - 其他:有本地原文就按原文格式返回,改写 groups/rules/dialer-proxy 等引用;
//     没有原文(URL 订阅)就用节点快照,返回 sing-box JSON
//   - 多订阅:全 Clash 合并 proxies;全 sing-box 合并 outbounds/endpoints;
//     全链接按行拼接;混合格式重建 sing-box JSON

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
	"gopkg.in/yaml.v3"
)

// Source 是一份订阅的原文(URL 订阅通常为空)。
type Source struct {
	ID      string
	Name    string
	Content string
	Error   string
}

// SourcesFor 返回分享所选订阅的原文;顺序应与 subscriptionIDs 一致。
type SourcesFor func(ctx context.Context, ids []string) ([]Source, error)

type contentPart struct {
	kind string // clash | singbox | links
	body string
}

func detectContentKind(s string) string {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "{") {
		var v any
		if json.Unmarshal([]byte(t), &v) == nil {
			return "singbox"
		}
	}
	if strings.Contains(t, "proxies:") || strings.Contains(t, "proxy-groups:") {
		return "clash"
	}
	return "links"
}

func mappingFor(nodes []sub.Node, subID string) map[string]string {
	m := map[string]string{}
	for _, n := range nodes {
		if n.SubscriptionID != "" && n.SubscriptionID != subID {
			continue
		}
		if n.OriginalTag != "" && n.Tag != "" && n.OriginalTag != n.Tag {
			m[n.OriginalTag] = n.Tag
		}
	}
	return m
}

// rewriteClash 按 511 的实际输出重写:解析成 map 后排序键、4 空格缩进,
// 与上游 YAML.stringify 的形态一致;保留原始协议字段,只改引用。
func rewriteClash(content string, names map[string]string) string {
	var doc map[string]any
	if yaml.Unmarshal([]byte(content), &doc) != nil {
		return content
	}
	rename := func(v any) any {
		s, ok := v.(string)
		if !ok {
			return v
		}
		if n, ok := names[s]; ok {
			return n
		}
		return s
	}
	renameRule := func(v any) any {
		s, ok := v.(string)
		if !ok {
			return v
		}
		fields := strings.Split(s, ",")
		idx := len(fields) - 1
		if idx >= 0 && strings.TrimSpace(fields[idx]) == "no-resolve" {
			idx--
		}
		if idx > 0 {
			fields[idx] = rename(fields[idx]).(string)
		}
		return strings.Join(fields, ",")
	}
	if proxies, ok := doc["proxies"].([]any); ok {
		for _, item := range proxies {
			if m, ok := item.(map[string]any); ok {
				if v, ok := m["name"]; ok {
					m["name"] = rename(v)
				}
				if v, ok := m["dialer-proxy"]; ok {
					m["dialer-proxy"] = rename(v)
				}
			}
		}
	}
	if groups, ok := doc["proxy-groups"].([]any); ok {
		for _, item := range groups {
			if m, ok := item.(map[string]any); ok {
				if arr, ok := m["proxies"].([]any); ok {
					for i, v := range arr {
						arr[i] = rename(v)
					}
				}
			}
		}
	}
	if rules, ok := doc["rules"].([]any); ok {
		for i, v := range rules {
			rules[i] = renameRule(v)
		}
	}
	if subs, ok := doc["sub-rules"].(map[string]any); ok {
		for k, v := range subs {
			if arr, ok := v.([]any); ok {
				for i, r := range arr {
					arr[i] = renameRule(r)
				}
				subs[k] = arr
			}
		}
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(4)
	if err := enc.Encode(doc); err != nil {
		return content
	}
	_ = enc.Close()
	return strings.TrimSuffix(b.String(), "\n")
}

func renameJSONRefs(v any, names map[string]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if s, ok := val.(string); ok && (k == "outbound" || k == "detour" || k == "default" || k == "final" || k == "tag") {
				if n, ok := names[s]; ok {
					x[k] = n
				}
				continue
			}
			if k == "outbounds" {
				if arr, ok := val.([]any); ok {
					for i, item := range arr {
						if s, ok := item.(string); ok {
							if n, ok := names[s]; ok {
								arr[i] = n
							}
						}
					}
					for _, item := range arr {
						renameJSONRefs(item, names)
					}
					continue
				}
			}
			renameJSONRefs(val, names)
		}
	case []any:
		for _, item := range x {
			renameJSONRefs(item, names)
		}
	}
}

func rewriteSingbox(content string, names map[string]string) string {
	var v any
	if json.Unmarshal([]byte(content), &v) != nil {
		return content
	}
	renameJSONRefs(v, names)
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return content
	}
	return string(out)
}

func renameLinkName(line string, names map[string]string) string {
	if strings.HasPrefix(line, "vmess://") {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(line, "vmess://"))
		if err != nil {
			return line
		}
		var cfg map[string]any
		if json.Unmarshal(raw, &cfg) != nil {
			return line
		}
		if ps, ok := cfg["ps"].(string); ok {
			if n, ok := names[ps]; ok {
				cfg["ps"] = n
				b, _ := json.Marshal(cfg)
				return "vmess://" + base64.StdEncoding.EncodeToString(b)
			}
		}
		return line
	}
	base, name, ok := strings.Cut(line, "#")
	if !ok {
		return line
	}
	if n, ok := names[name]; ok {
		return base + "#" + url.PathEscape(n)
	}
	return line
}

func rewriteLinks(content string, names map[string]string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			lines[i] = renameLinkName(strings.TrimSpace(line), names)
		}
	}
	return strings.TrimSuffix(strings.Join(lines, "\n"), "\n")
}

func rewritePart(p contentPart, names map[string]string) contentPart {
	switch p.kind {
	case "clash":
		p.body = rewriteClash(p.body, names)
	case "singbox":
		p.body = rewriteSingbox(p.body, names)
	case "links":
		p.body = rewriteLinks(p.body, names)
	}
	return p
}
func mergeClash(parts []contentPart) (string, error) {
	var proxies []*yaml.Node
	for _, p := range parts {
		var root yaml.Node
		if yaml.Unmarshal([]byte(p.body), &root) != nil || len(root.Content) == 0 {
			return "", fmt.Errorf("parse clash")
		}
		doc := root.Content[0]
		for i := 0; i+1 < len(doc.Content); i += 2 {
			if doc.Content[i].Value == "proxies" && doc.Content[i+1].Kind == yaml.SequenceNode {
				proxies = append(proxies, doc.Content[i+1].Content...)
			}
		}
	}
	node := &yaml.Node{Kind: yaml.MappingNode}
	node.Content = append(node.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: "proxies"},
		&yaml.Node{Kind: yaml.SequenceNode, Content: proxies},
	)
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(4)
	if err := enc.Encode(node); err != nil {
		return "", err
	}
	_ = enc.Close()
	return b.String(), nil
}

func mergeSingbox(parts []contentPart) (string, error) {
	var outbounds, endpoints []any
	for _, p := range parts {
		var v map[string]any
		if json.Unmarshal([]byte(p.body), &v) != nil {
			return "", fmt.Errorf("parse singbox")
		}
		if a, ok := v["outbounds"].([]any); ok {
			outbounds = append(outbounds, a...)
		}
		if a, ok := v["endpoints"].([]any); ok {
			endpoints = append(endpoints, a...)
		}
	}
	m := map[string]any{"outbounds": outbounds}
	if len(endpoints) > 0 {
		m["endpoints"] = endpoints
	}
	b, err := json.MarshalIndent(m, "", "  ")
	return string(b), err
}

func mergeParts(parts []contentPart) (string, string, error) {
	if len(parts) == 0 {
		return "", "", fmt.Errorf("empty")
	}
	if len(parts) == 1 {
		return parts[0].body, "text/plain; charset=utf-8", nil
	}
	all := func(k string) bool {
		for _, p := range parts {
			if p.kind != k {
				return false
			}
		}
		return true
	}
	if all("clash") {
		b, err := mergeClash(parts)
		return b, "text/yaml; charset=utf-8", err
	}
	if all("singbox") {
		b, err := mergeSingbox(parts)
		return b, "application/json; charset=utf-8", err
	}
	if all("links") {
		var b []string
		for _, p := range parts {
			if s := strings.TrimSpace(p.body); s != "" {
				b = append(b, s)
			}
		}
		return strings.Join(b, "\n"), "text/plain; charset=utf-8", nil
	}
	// 混合:把各段当节点解析后重建 sing-box JSON。
	var outbounds []any
	for _, p := range parts {
		var v map[string]any
		if json.Unmarshal([]byte(p.body), &v) == nil {
			if a, ok := v["outbounds"].([]any); ok {
				outbounds = append(outbounds, a...)
			}
		}
	}
	b, err := json.MarshalIndent(map[string]any{"outbounds": outbounds}, "", "  ")
	return string(b), "application/json; charset=utf-8", err
}
func (p *Public) upstreamError(ctx context.Context, sh Share) error {
	if p.Sources != nil {
		if srcs, err := p.Sources(ctx, sh.SubscriptionIDs); err == nil {
			for _, s := range srcs {
				if s.Error != "" {
					return fmt.Errorf("%w：%s", ErrUpstream, s.Error)
				}
			}
		}
	}
	return ErrUpstream
}

func (p *Public) sourceBody(ctx context.Context, sh Share, nodes []sub.Node) ([]byte, string, error) {
	var srcs []Source
	if p.Sources != nil {
		var err error
		srcs, err = p.Sources(ctx, sh.SubscriptionIDs)
		if err != nil {
			return nil, "", ErrUpstream
		}
	}
	byID := map[string]Source{}
	for _, s := range srcs {
		byID[s.ID] = s
	}
	parts := make([]contentPart, 0, len(sh.SubscriptionIDs))
	for _, id := range sh.SubscriptionIDs {
		s := byID[id]
		if s.Content != "" {
			content := s.Content
			kind := detectContentKind(content)
			if kind == "links" {
				if dec, err := base64.StdEncoding.DecodeString(strings.TrimSpace(content)); err == nil && strings.Contains(string(dec), "://") {
					content = string(dec)
				}
			}
			parts = append(parts, rewritePart(contentPart{kind: kind, body: content}, mappingFor(nodes, id)))
			continue
		}
		var subset []sub.Node
		for _, n := range nodes {
			if n.SubscriptionID == id {
				subset = append(subset, n)
			}
		}
		if len(subset) == 0 {
			continue
		}
		b, err := buildSingBox(subset)
		if err != nil {
			return nil, "", ErrUpstream
		}
		parts = append(parts, contentPart{kind: "singbox", body: string(b)})
	}
	if len(parts) == 0 {
		if len(nodes) == 0 {
			return nil, "", p.upstreamError(ctx, sh)
		}
		b, err := buildSingBox(nodes)
		if err != nil {
			return nil, "", ErrUpstream
		}
		return b, "text/plain; charset=utf-8", nil
	}
	// 混合格式:511 重新解析成节点后输出 sing-box JSON。
	kinds := map[string]bool{}
	for _, p := range parts {
		kinds[p.kind] = true
	}
	if len(kinds) > 1 {
		b, err := buildSingBox(nodes)
		if err != nil {
			return nil, "", ErrUpstream
		}
		return b, "application/json; charset=utf-8", nil
	}
	body, ctype, err := mergeParts(parts)
	if err != nil {
		return nil, "", ErrUpstream
	}
	return []byte(body), ctype, nil
}
