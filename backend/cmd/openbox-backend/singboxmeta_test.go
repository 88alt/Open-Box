package main

import (
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

func TestBuildInputsSelectionsSelectorOnly(t *testing.T) {
	cfg := map[string]any{"outbounds": []any{
		map[string]any{"tag": "所有-自动", "type": "urltest"},
		map[string]any{"tag": "所有-手动", "type": "selector"},
		map[string]any{"tag": "节点A", "type": "anytls"},
	}}
	built := &singbox.Built{Config: cfg, Selections: map[string]any{
		"所有-自动": "节点A",
		"所有-手动": "节点A",
	}}
	bi := buildBuildInputs(map[string]any{}, built, map[string]any{}, nil, false)
	sel, _ := bi["selections"].(map[string]any)
	if len(sel) != 1 || sel["所有-手动"] != "节点A" {
		t.Fatalf("selections 应只保留 selector 组: %v", sel)
	}
}
