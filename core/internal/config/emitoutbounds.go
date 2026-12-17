package config

import (
	"encoding/json"

	"github.com/timeflysoon/Open-Box/core/internal/emit"
	"github.com/timeflysoon/Open-Box/core/internal/protocol"
)

// hEmitOutbounds 是后端做内核节点校验用的内部方法：只把节点翻译成
// sing-box outbounds / endpoints，不做整份配置装配，避免依赖档案/规则集。
func hEmitOutbounds(_ *protocol.Context, args []json.RawMessage) (any, error) {
	var nodes []map[string]any
	if ok, err := protocol.Arg(args, 0, &nodes); err != nil {
		return nil, err
	} else if !ok {
		nodes = nil
	}
	outbounds := []any{}
	endpoints := []any{}
	rejected := []any{}
	for _, n := range nodes {
		typ, _ := n["type"].(string)
		tag, _ := n["tag"].(string)
		var (
			o   map[string]any
			err error
		)
		if typ == "wireguard" {
			o, err = emit.EmitEndpoint(n)
		} else {
			o, err = emit.EmitOutbound(n)
		}
		if err != nil {
			rejected = append(rejected, map[string]any{"tag": tag, "error": err.Error()})
			continue
		}
		if typ == "wireguard" {
			endpoints = append(endpoints, o)
		} else {
			outbounds = append(outbounds, o)
		}
	}
	return map[string]any{"outbounds": outbounds, "endpoints": endpoints, "rejected": rejected}, nil
}
