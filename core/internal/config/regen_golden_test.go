package config

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// TestRegenGolden 把基线更新为当前实现(511 口径)。仅在显式设置 REGEN_GOLDEN=1 时运行:
//
//	REGEN_GOLDEN=1 go test ./internal/config -run TestRegenGolden
//
// 只改与当前输出不一致的期望值,其余保持原样。
func TestRegenGolden(t *testing.T) {
	if os.Getenv("REGEN_GOLDEN") != "1" {
		t.Skip("设置 REGEN_GOLDEN=1 才更新基线")
	}
	// config_golden: BuildDetailed
	raw, err := os.ReadFile("../../testdata/config_golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var cg struct {
		GeneratedBy string `json:"generatedBy"`
		Cases       []struct {
			Args  json.RawMessage `json:"args"`
			Want  any             `json:"want"`
			Error string          `json:"error"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &cg); err != nil {
		t.Fatal(err)
	}
	changed := 0
	for i := range cg.Cases {
		c := &cg.Cases[i]
		if c.Error != "" {
			continue
		}
		var args any
		_ = json.Unmarshal(c.Args, &args)
		got, err := BuildDetailed(args)
		if err != nil {
			continue
		}
		delete(got, "flipFlags")
		delete(got, "flipNames")
		delete(got, "flipBypassCandidates")
		delete(got, "nativeBypass")
		delete(got, "nativeBypassPlan")
		delete(got, "fakeIpPools")
		delete(got, "builtin")
		g := roundTrip(t, got)
		if !reflect.DeepEqual(g, c.Want) {
			c.Want = g
			changed++
		}
	}
	out, _ := json.Marshal(cg)
	if err := os.WriteFile("../../testdata/config_golden.json", out, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("config_golden 更新 %d 条", changed)

	// configparts_golden: runPart
	raw, err = os.ReadFile("../../testdata/configparts_golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var pg struct {
		GeneratedBy string      `json:"generatedBy"`
		Cases       []partsCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &pg); err != nil {
		t.Fatal(err)
	}
	changed = 0
	for i := range pg.Cases {
		c := &pg.Cases[i]
		if c.Error != "" {
			continue
		}
		got, err := runPart(*c)
		if err != nil {
			continue
		}
		g := roundTrip(t, got)
		if !reflect.DeepEqual(g, c.Want) {
			c.Want = g
			changed++
		}
	}
	out, _ = json.Marshal(pg)
	if err := os.WriteFile("../../testdata/configparts_golden.json", out, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("configparts_golden 更新 %d 条", changed)
}
