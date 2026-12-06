package contentfilter

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// Default 是随包的一份默认规则。
//
// 对齐上游 v0.1.509 随包 panel/server/defaults/content-filter.json:那份文件是**已结构化**的
// (rules / hostnames / scripts / arguments / 各类跳过计数 / updatedAt 都在里面),不是只有原文。
// 恢复默认时直接照抄这些结构化结果,不重新解析、也不联网抓脚本 —— 这样恢复出来的行与官方面板
// 恢复默认写出来的行逐字段一致,App 拉到的内容过滤 sha256 也就一致。
//
// 老的「只有 text」的默认写法仍然认:Rules 与 Hostnames 都为空时才退回去解析 text。
type Default struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Dialect     Dialect           `json:"dialect"`
	SourceURL   string            `json:"sourceUrl"`
	Enabled     bool              `json:"enabled"`
	Text        string            `json:"text"`
	UpdatedAt   string            `json:"updatedAt"`
	Hostnames   []string          `json:"hostnames"`
	Arguments   *Arguments        `json:"arguments"`
	Rules       []Rule            `json:"rules"`
	Scripts     map[string]string `json:"scripts"`

	SkippedScripts         int `json:"skippedScripts"`
	SkippedUnsupported     int `json:"skippedUnsupported"`
	SkippedRouting         int `json:"skippedRouting"`
	SkippedUnrepresentable int `json:"skippedUnrepresentable"`
}

// structured 表示这份默认规则自带结构化结果,不用再解析原文。
func (d Default) structured() bool {
	return len(d.Rules) > 0 || len(d.Hostnames) > 0
}

// skipped 是四类跳过计数的和(与写库时的口径一致)。
func (d Default) skipped() int {
	return d.SkippedScripts + d.SkippedUnsupported + d.SkippedRouting + d.SkippedUnrepresentable
}

// 默认规则做成内嵌数据:以后只改 defaults.json,不改代码。
// 内容取自上游 v0.1.509 随包 panel/server/defaults/content-filter.json(三份:YouTube / 今日头条 / 知乎)。
//
//go:embed defaults.json
var defaultsJSON []byte

// BuiltinDefaults 解析内嵌的默认规则。
func BuiltinDefaults() ([]Default, error) {
	var f struct {
		Sets []Default `json:"sets"`
	}
	if err := json.Unmarshal(defaultsJSON, &f); err != nil {
		return nil, fmt.Errorf("内嵌的默认规则损坏: %w", err)
	}
	return f.Sets, nil
}
