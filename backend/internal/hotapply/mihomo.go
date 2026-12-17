package hotapply

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"sort"

	"github.com/timeflysoon/Open-Box/backend/internal/hotswap"
	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
)

// MihomoSwap 是 mihomo 的在线更新流程。
//
// 与 sing-box 那条的差别:mihomo 的 Clash API 只有「整份配置重载」(PUT /configs),没有按 tag
// 换出站的接口。整份重载会把规则、DNS、入站也一起应用 —— 那些按上游口径是要重启内核才生效的,
// 热应用就成了「该重启的也默默生效」。所以这里只在**差异恰好限于 proxies / proxy-groups**
// (也就是只有节点变了)时才重载,别的段落一变就交给重启。
type MihomoSwap struct {
	ConfigFile string // mihomo.yaml
	// HotFile 是给内核读的那份临时配置;必须位于 mihomo 的 -d 工作目录(<DataDir>/mihomo)或其允许路径内,
	// 否则 PUT /configs 会被 mihomo 的路径校验以 400 拒绝(上游 v0.1.511 同样放在它的工作目录里)。
	HotFile string
	// Build 按此刻的设置现算一份配置。
	Build func(ctx context.Context) (*mihomo.BuildResult, error)
	// Parse 把已部署的 mihomo.yaml 读回 map(mihomo.ParseYAML)。
	Parse func(raw []byte) (map[string]any, error)
	// Marshal 把装配结果写成 YAML(mihomo.MarshalYAML)。
	Marshal func(v any) ([]byte, error)
	// WriteConfig 原子写 mihomo.yaml;WriteHot 写临时文件。都是 0600。
	WriteConfig func(data []byte) error
	WriteHot    func(data []byte) error
	// Controller 从 mihomo.yaml 里读控制地址和 secret。
	Controller func() (addr, secret string, err error)
	Do         Doer
	// SyncPlan 非 nil:重载成功之后把新的故障转移计划交给调用方(见 SingBoxSwap.SyncPlan)。
	SyncPlan func(ctx context.Context, plan any)
}

// mihomo 里「节点」落在这两段:proxies 是节点本身,proxy-groups 是组的成员列表。
var mihomoNodeSections = []string{"proxies", "proxy-groups"}

// Apply 跑一次。失败时 mihomo.yaml 一个字节都不动。
func (s *MihomoSwap) Apply(ctx context.Context, track NodeTracker, deploying func() bool) Result {
	raw, err := os.ReadFile(s.ConfigFile)
	if err != nil {
		return Result{OK: true, Skipped: "not-deployed"}
	}
	deployed, err := s.Parse(raw)
	if err != nil {
		return Result{OK: true, Skipped: "not-deployed"}
	}
	built, err := s.Build(ctx)
	if err != nil {
		return Result{OK: false, Reason: "generate", Message: err.Error()}
	}
	if built == nil || built.Config == nil {
		return Result{OK: false, Reason: "generate", Message: "没有生成出配置"}
	}
	// OrderedMap → map(两边都用 JSON 的规范形态比,数字、嵌套对象的口径才一致)
	jsonBytes, err := json.Marshal(built.Config)
	if err != nil {
		return Result{OK: false, Reason: "generate", Message: "序列化配置失败:" + err.Error()}
	}
	var fresh map[string]any
	if err := json.Unmarshal(jsonBytes, &fresh); err != nil {
		return Result{OK: false, Reason: "generate", Message: "序列化配置失败:" + err.Error()}
	}

	// 先看「节点之外的段落」有没有变:变了就不能热重载(会顺带把该重启的东西应用了)
	var restart []string
	for _, key := range unionKeys(deployed, fresh) {
		if isNodeSection(key) {
			continue
		}
		if hotswap.Canonical(deployed[key]) != hotswap.Canonical(fresh[key]) {
			restart = append(restart, key)
		}
	}
	if len(restart) > 0 {
		// 不算失败:交给「待重启」提示,由用户在合适的时候重启
		return Result{OK: true, Reason: "restart-required", Message: "配置里除节点以外的段落变了(" + joinComma(restart) + "),要重启内核"}
	}

	changed := 0
	for _, key := range mihomoNodeSections {
		changed += listDiffCount(deployed[key], fresh[key], "name")
	}
	if changed == 0 {
		return Result{OK: true}
	}

	text, err := s.Marshal(built.Config)
	if err != nil {
		return Result{OK: false, Reason: "generate", Message: "生成 mihomo 配置失败:" + err.Error()}
	}
	if err := s.WriteHot(text); err != nil {
		return Result{OK: false, Reason: "error", Message: "写临时配置失败:" + err.Error()}
	}
	defer func() { _ = os.Remove(s.HotFile) }()

	addr, secret, err := s.Controller()
	if err != nil {
		return Result{OK: false, Reason: "kernel", Message: err.Error()}
	}
	do := s.Do
	if do == nil {
		do = DoHTTP(addr, secret)
	}
	body, _ := json.Marshal(map[string]any{"path": s.HotFile})
	// force=true:同一路径的文件内容变了,不让内核按「路径没变」当缓存
	status, resp, err := do(ctx, http.MethodPut, "/configs?force=true", body, secret)
	if err != nil {
		return Result{OK: false, Reason: "kernel", Message: "内核接口不通:" + err.Error()}
	}
	if status < 200 || status >= 300 {
		return Result{OK: false, Reason: "kernel-error", Message: kernelMessage(resp, status)}
	}
	if deploying != nil && deploying() {
		// 部署刚好开始了:盘上那份交给它,这次不写
		return Result{OK: true, Changed: changed}
	}
	// 内核已按新配置跑起来了:盘上那份也换成新的(两者始终一致)
	if err := s.WriteConfig(text); err != nil {
		return Result{OK: false, Reason: "error", Message: "配置文件写不回去:" + err.Error()}
	}
	if track != nil {
		// 记不上只影响右上角提示(会多报一次重启),不影响这次换的结果
		_ = track.RecordNodes(ctx)
	}
	if s.SyncPlan != nil {
		s.SyncPlan(ctx, built.Failover)
	}
	return Result{OK: true, Changed: changed}
}

func isNodeSection(key string) bool {
	for _, s := range mihomoNodeSections {
		if s == key {
			return true
		}
	}
	return false
}

func unionKeys(a, b map[string]any) []string {
	seen := map[string]bool{}
	for k := range a {
		seen[k] = true
	}
	for k := range b {
		seen[k] = true
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// listDiffCount 数两份列表按 keyField 对齐之后,新增 / 删掉 / 变了的有多少条。
func listDiffCount(before, after any, keyField string) int {
	b := byField(before, keyField)
	a := byField(after, keyField)
	n := 0
	for k, v := range a {
		if old, ok := b[k]; !ok || hotswap.Canonical(old) != hotswap.Canonical(v) {
			n++
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			n++
		}
	}
	return n
}

func byField(list any, field string) map[string]any {
	out := map[string]any{}
	items, _ := list.([]any)
	for _, it := range items {
		m, _ := it.(map[string]any)
		if m == nil {
			continue
		}
		name, _ := m[field].(string)
		if name == "" {
			continue
		}
		out[name] = m
	}
	return out
}

func joinComma(list []string) string {
	s := ""
	for i, v := range list {
		if i > 0 {
			s += "、"
		}
		s += v
	}
	return s
}
