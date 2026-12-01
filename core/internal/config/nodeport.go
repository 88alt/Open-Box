// Package config:节点端口(sing-box 侧渲染)。
//
// 与 mihomo 侧同一个数据来源(档案 nodePorts),但 sing-box 没有 listeners 概念,
// 要写成「一条入站 + 一条 inbound 路由规则」:
//
//	入站 {type: mixed, tag: <节点名>_p, listen: ..., listen_port: 8001}
//	规则 {inbound: [<节点名>_p], action: route, outbound: <节点名>}
//
// 校验与默认值都在 backend 侧(nodeport 包)做过;这里只做「能不能渲染」的判断:
// 节点名在当前装配里找不到就跳过并记警告,不让整份配置失败。
package config

import (
	"fmt"
	"github.com/timeflysoon/Open-Box/core/internal/jsx"
)

// nodePortSuffix 与 mihomo 侧保持一致,便于两边对账。
const nodePortSuffix = "_p"

// nodePortSpec 是渲染需要的最小字段集。
type nodePortSpec struct {
	enabled bool
	listen  string
	typ     string
	udp     bool
	users   []map[string]any
	entries []nodePortEntry
}

type nodePortEntry struct {
	tag     string
	port    int
	enabled bool
}

// buildNodePortInbounds 把档案 nodePorts 渲染成入站列表 + 路由规则列表。
// 返回的两个列表都按用户条目的顺序排列;warnings 是「跳过了哪一条、为什么」。
//
// taken 是本机已被占用的端口(固定端口 + 共享网络入口),由调用方传入:
//   - 节点端口撞上它们时跳过该条并记警告,sing-box 会因为端口被占用整个起不来,
//     不能让一条失效的节点端口把整份配置拖垮;
//   - 只影响节点端口自己的入站,不碰其它入站的生成。
func buildNodePortInbounds(profile any, nodeExists func(string) bool, taken map[int]string) ([]any, []any, []string) {
	spec := parseNodePorts(jsx.Get(profile, "nodePorts"))
	if !spec.enabled {
		return nil, nil, nil
	}
	inbounds := make([]any, 0, len(spec.entries))
	rules := make([]any, 0, len(spec.entries))
	var warnings []string
	if taken == nil {
		taken = map[int]string{}
	}
	usedTag := map[string]bool{}
	for _, e := range spec.entries {
		if !e.enabled {
			continue
		}
		if !nodeExists(e.tag) {
			// 节点改名或被删:跳过,不让整份配置失败。不能静默——否则用户只看到端口凭空消失。
			warnings = append(warnings, fmt.Sprintf("节点端口:%s 在当前节点列表里找不到(可能已改名或被删),已跳过", e.tag))
			continue
		}
		tag := e.tag + nodePortSuffix
		if usedTag[tag] {
			continue
		}
		if use, bad := taken[e.port]; bad {
			warnings = append(warnings, fmt.Sprintf("节点端口:%s 的端口 %d 与%s冲突,已跳过", e.tag, e.port, use))
			continue
		}
		usedTag[tag] = true
		in := map[string]any{
			"type": spec.typ, "tag": tag,
			"listen": spec.listen, "listen_port": float64(e.port),
		}
		if len(spec.users) > 0 {
			us := make([]any, 0, len(spec.users))
			for _, u := range spec.users {
				us = append(us, u)
			}
			in["users"] = us
		}
		inbounds = append(inbounds, in)
		// sing-box 的 mixed / socks / http 入站没有 udp 开关,也没有 network 字段(写了会被 sing-box 1.13
		// 以 unknown field 拒绝);它总是同时处理 TCP / UDP。显式关掉 UDP 时,在转发规则前面加一条
		// 「该入站的 UDP 流量拒绝」,语义与 mihomo 的 udp:false 对齐。两条规则必须紧挨着、拒绝在前。
		if !spec.udp {
			rules = append(rules, map[string]any{
				"inbound": []any{tag},
				"network": "udp",
				"action":  "reject",
			})
		}
		rules = append(rules, map[string]any{
			"inbound":  []any{tag},
			"action":   "route",
			"outbound": e.tag,
		})
		// 占住端口:同批条目之间也不能重复
		taken[e.port] = "节点端口:" + e.tag
	}
	return inbounds, rules, warnings
}

// parseNodePorts 从档案里取字段。校验已在 backend 侧做过,这里对非法值只做保守回退:
// 类型不认识就当 mixed,监听地址空就当 127.0.0.1。
func parseNodePorts(raw any) nodePortSpec {
	spec := nodePortSpec{listen: "127.0.0.1", typ: "mixed", udp: true}
	m, ok := raw.(map[string]any)
	if !ok {
		return spec
	}
	spec.enabled = jsx.Truthy(m["enabled"])
	if v := jsx.ToString(m["listen"]); v != "" {
		spec.listen = v
	}
	switch v := jsx.ToString(m["type"]); v {
	case "mixed", "socks", "http":
		spec.typ = v
	}
	if v, has := m["udp"]; has {
		spec.udp = jsx.Truthy(v)
	}
	if list, ok := m["users"].([]any); ok {
		for _, it := range list {
			if u, ok := it.(map[string]any); ok {
				spec.users = append(spec.users, u)
			}
		}
	}
	if list, ok := m["entries"].([]any); ok {
		for _, it := range list {
			e, ok := it.(map[string]any)
			if !ok {
				continue
			}
			one := nodePortEntry{tag: jsx.ToString(e["tag"]), enabled: true}
			if p, ok := toIntStrict(e["port"]); ok {
				one.port = p
			}
			if _, has := e["enabled"]; has {
				one.enabled = jsx.Truthy(e["enabled"])
			}
			if one.tag == "" || one.port < 1 || one.port > 65535 {
				continue
			}
			spec.entries = append(spec.entries, one)
		}
	}
	return spec
}

// toIntStrict 把 JSON 数字转 int,小数与越界都算失败。
func toIntStrict(v any) (int, bool) {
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
