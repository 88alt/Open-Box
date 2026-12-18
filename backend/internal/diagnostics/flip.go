package diagnostics

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// BuildKernelFlip 生成 diagnostics.kernel.flip(上游 511 的 flip 诊断段):
// 配置元数据 config.meta.json 的 flip(部署时的开关/旁路状态)与本机 flip 目录里的规则集文件对照。
// mihomo / 老部署的元数据没有 flip 段时返回 {} (与 511 mihomo 下实测一致)。
func BuildKernelFlip(meta map[string]any, flipDir string) map[string]any {
	if meta == nil {
		return map[string]any{}
	}
	fm, ok := meta["flip"].(map[string]any)
	if !ok || fm == nil {
		return map[string]any{}
	}
	rawNames, _ := fm["names"].(map[string]any)
	flagsMeta, _ := fm["flags"].(map[string]any)
	bypassMeta, _ := fm["bypass"].(map[string]any)
	contentMeta, _ := fm["bypassContent"].(map[string]any)

	mismatched := []any{}
	flags := make([]any, 0, len(rawNames))
	for _, policy := range sortedKeys(rawNames) {
		tag, _ := rawNames[policy].(string)
		metaState := "off"
		if on, _ := flagsMeta[tag].(bool); on {
			metaState = "on"
		}
		fileState := flipFlagFileState(flipDir, tag)
		flags = append(flags, map[string]any{"file": fileState, "meta": metaState, "policy": policy, "tag": tag})
		if fileState != "" && fileState != metaState {
			mismatched = append(mismatched, map[string]any{"file": fileState, "kind": "flag", "meta": metaState, "policy": policy, "tag": tag})
		}
	}
	bypass := make([]any, 0, len(bypassMeta))
	for _, set := range sortedKeys(bypassMeta) {
		metaContent, _ := contentMeta[set].(string)
		exists := fileExists(filepath.Join(flipDir, "obflip-byp-"+set+".srs"))
		bypass = append(bypass, map[string]any{"fileExists": exists, "meta": metaContent, "set": set})
	}
	return map[string]any{
		"bypass":     bypass,
		"bypassMode": stringOf(fm["bypassMode"]),
		"entryMode":  "",
		"flags":      flags,
		"flippedAt":  "",
		"mismatched": mismatched,
		"mode":       stringOf(fm["mode"]),
		"need":       []any{},
	}
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func stringOf(v any) string {
	s, _ := v.(string)
	return s
}

// flipFlagFileState 读 flip 开关规则集文件,判断当前是开还是关(读不到 / 不认识返回空串)。
func flipFlagFileState(flipDir, tag string) string {
	for _, ext := range []string{".json", ".srs"} {
		b, err := os.ReadFile(filepath.Join(flipDir, tag+ext))
		if err != nil {
			continue
		}
		s := string(b)
		switch {
		case strings.Contains(s, "obflip-off.invalid"):
			return "off"
		case strings.Contains(s, `"network"`):
			return "on"
		}
	}
	return ""
}
