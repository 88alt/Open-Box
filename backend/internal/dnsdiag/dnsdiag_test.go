package dnsdiag

import (
	"encoding/json"
	"testing"
)

func TestInputTypeErrorNamesMatch511(t *testing.T) {
	var ti TerminalTestInput
	if err := json.Unmarshal([]byte("[]"), &ti); err == nil || err.Error() != "json: cannot unmarshal array into Go value of type dnsdiag.TerminalTestInput" {
		t.Fatalf("terminal 顶层数组错误: %v", err)
	}
	var ri RouteTestInput
	if err := json.Unmarshal([]byte(`{"target":1}`), &ri); err == nil || err.Error() != "json: cannot unmarshal number into Go struct field RouteTestInput.target of type string" {
		t.Fatalf("route 字段类型错误: %v", err)
	}
	if got := (TerminalTestInput{Target: "Example.COM", Port: "443", Method: "HEAD"}).Input(); got.Target != "Example.COM" || got.Port != 443 || got.Method != "HEAD" {
		t.Fatalf("转换结果: %+v", got)
	}
}

func TestPredictRouteInputTypeErrorMatches511(t *testing.T) {
	var in PredictRouteInput
	if err := json.Unmarshal([]byte("[]"), &in); err == nil || err.Error() != "json: cannot unmarshal array into Go value of type dnsdiag.PredictRouteInput" {
		t.Fatalf("penetration 顶层数组错误: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"target":1}`), &in); err == nil || err.Error() != "json: cannot unmarshal number into Go struct field PredictRouteInput.target of type string" {
		t.Fatalf("penetration 字段类型错误: %v", err)
	}
}
